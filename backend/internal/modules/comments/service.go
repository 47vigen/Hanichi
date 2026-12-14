// Package comments implements comments and questions on plan steps.
//
// In a group project every member's copy of a step links (plan_steps.team_step_id) to the
// manager's step, which is the canonical "anchor" the comments hang on. On a personal project
// comments are private notes of the owner.
package comments

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/notifications"
	"github.com/mahtifarahani/hanichi/backend/internal/userref"
)

const (
	maxText          = 2000
	commentsPerMin   = 20
	snippetRunes     = 140
	kindQuestion     = "question"
	visibilityAll    = "everyone"
	visibilityManage = "managers"
)

type Service struct{ pool *pgxpool.Pool }

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

type commentError struct {
	status        int
	code, message string
}

func (e *commentError) Error() string { return e.message }

var (
	errStep         = &commentError{404, "step_not_found", "قدم پیدا نشد."}
	errProject      = &commentError{404, "project_not_found", "پروژه پیدا نشد."}
	errNotFound     = &commentError{404, "comment_not_found", "نظر پیدا نشد."}
	errForbidden    = &commentError{403, "forbidden", "برای این کار دسترسی کافی ندارید."}
	errText         = &commentError{400, "invalid_comment", "متن نظر باید بین ۱ تا ۲۰۰۰ نویسه باشد."}
	errKind         = &commentError{400, "invalid_kind", "نوع نظر معتبر نیست."}
	errVisibility   = &commentError{400, "invalid_visibility", "سطح نمایش نظر معتبر نیست."}
	errNotQuestion  = &commentError{400, "not_a_question", "فقط پرسش‌ها را می‌توان حل‌شده علامت زد."}
	errEmptyUpdate  = &commentError{400, "invalid_request", "متن یا وضعیت حل‌شده لازم است."}
	errRate         = &commentError{429, "quota_exceeded", "در هر دقیقه حداکثر ۲۰ نظر می‌توانید بنویسید."}
	errReplyToReply = &commentError{400, "invalid_parent", "به پاسخ‌ها نمی‌توان پاسخ داد."}
)

type db interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func isManagerRole(role string) bool { return role == "owner" || role == "manager" }

// teamCtx is a group a step belongs to, with the caller's role in it.
type teamCtx struct {
	teamID uuid.UUID
	role   string
}

type stepInfo struct {
	id, projectID, anchor uuid.UUID
	title                 string
	teams                 []teamCtx
}

// resolveStep finds a step in one of the caller's own projects and the groups it is shared in.
// A member's linked copy belongs to the group it was copied for; the manager's source step
// belongs to every group the project is shared with.
func resolveStep(ctx context.Context, q db, userID, stepID uuid.UUID) (stepInfo, error) {
	info := stepInfo{id: stepID}
	var linked *uuid.UUID
	err := q.QueryRow(ctx, `
		SELECT pl.project_id, s.team_step_id, s.title
		FROM plan_steps s JOIN plans pl ON pl.id = s.plan_id JOIN projects p ON p.id = pl.project_id
		WHERE s.id = $1 AND p.user_id = $2`, stepID, userID).Scan(&info.projectID, &linked, &info.title)
	if errors.Is(err, pgx.ErrNoRows) {
		return info, errStep
	}
	if err != nil {
		return info, err
	}
	info.anchor = stepID
	if linked != nil {
		info.anchor = *linked
	}
	info.teams, err = projectTeams(ctx, q, userID, info.projectID, linked != nil)
	return info, err
}

func projectTeams(ctx context.Context, q db, userID, projectID uuid.UUID, linked bool) ([]teamCtx, error) {
	var sql string
	if linked {
		sql = `SELECT c.team_id, tm.role FROM team_project_copies c
			JOIN team_members tm ON tm.team_id = c.team_id AND tm.user_id = c.user_id
			WHERE c.project_id = $1 AND c.user_id = $2`
	} else {
		sql = `SELECT tp.team_id, tm.role FROM team_projects tp
			JOIN team_members tm ON tm.team_id = tp.team_id AND tm.user_id = $2
			WHERE tp.manager_project_id = $1 ORDER BY tp.created_at, tp.team_id`
	}
	rows, err := q.Query(ctx, sql, projectID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []teamCtx
	for rows.Next() {
		var t teamCtx
		if err := rows.Scan(&t.teamID, &t.role); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

type row struct {
	id, anchor, authorID uuid.UUID
	teamID, parentID     *uuid.UUID
	kind, visibility     string
	parentAuthorID       *uuid.UUID
	text                 string
	resolved             bool
	createdAt            time.Time
	editedAt             *time.Time
	author               userref.Row
}

const rowColumns = `c.id, c.anchor_step_id, c.author_id, c.team_id, c.parent_id, c.kind, c.visibility, pc.author_id, c.text,
	c.resolved, c.created_at, c.edited_at, ` + userref.Columns

// rowFrom joins the author and the parent comment (whose author may follow a managers-only thread).
const rowFrom = ` FROM step_comments c JOIN users u ON u.id = c.author_id LEFT JOIN step_comments pc ON pc.id = c.parent_id `

func (r *row) dest() []any {
	return append([]any{&r.id, &r.anchor, &r.authorID, &r.teamID, &r.parentID, &r.kind, &r.visibility, &r.parentAuthorID, &r.text,
		&r.resolved, &r.createdAt, &r.editedAt}, r.author.Dest()...)
}

func roleIn(teams []teamCtx, teamID *uuid.UUID) (string, bool) {
	if teamID == nil {
		return "", false
	}
	for _, t := range teams {
		if t.teamID == *teamID {
			return t.role, true
		}
	}
	return "", false
}

// visibleTo applies the visibility matrix for the caller's groups on this step.
func (r row) visibleTo(userID uuid.UUID, teams []teamCtx) bool {
	if r.teamID == nil {
		return r.authorID == userID
	}
	role, ok := roleIn(teams, r.teamID)
	// In a managers-only thread the person who started it also sees the managers' replies.
	startedThread := r.parentAuthorID != nil && *r.parentAuthorID == userID
	return ok && (r.visibility == visibilityAll || r.authorID == userID || startedThread || isManagerRole(role))
}

func (r row) moderatedBy(userID uuid.UUID, teams []teamCtx) bool {
	if r.authorID == userID {
		return true
	}
	role, _ := roleIn(teams, r.teamID)
	return isManagerRole(role)
}

func fetchRows(ctx context.Context, q db, userID uuid.UUID, anchors []uuid.UUID, teams []teamCtx) ([]row, error) {
	ids := make([]uuid.UUID, len(teams))
	for i, t := range teams {
		ids[i] = t.teamID
	}
	rows, err := q.Query(ctx, `SELECT `+rowColumns+rowFrom+`
		WHERE c.deleted_at IS NULL AND c.anchor_step_id = ANY($1)
		  AND ((c.team_id IS NULL AND c.author_id = $2) OR c.team_id = ANY($3))
		ORDER BY c.created_at, c.id`, anchors, userID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []row
	for rows.Next() {
		var r row
		if err := rows.Scan(r.dest()...); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func toAPI(r row, stepID, userID uuid.UUID, teams []teamCtx) api.StepComment {
	return api.StepComment{
		Id: r.id, StepId: stepID, ParentId: r.parentID, Kind: api.CommentKind(r.kind),
		Visibility: api.CommentVisibility(r.visibility), Text: r.text, Author: r.author.Ref(),
		Mine: r.authorID == userID, CanModerate: r.moderatedBy(userID, teams), Resolved: r.resolved,
		CreatedAt: r.createdAt, EditedAt: r.editedAt,
	}
}

func (s *Service) List(ctx context.Context, userID, stepID uuid.UUID) ([]api.StepComment, error) {
	info, err := resolveStep(ctx, s.pool, userID, stepID)
	if err != nil {
		return nil, err
	}
	rows, err := fetchRows(ctx, s.pool, userID, []uuid.UUID{info.anchor}, info.teams)
	if err != nil {
		return nil, err
	}
	out := []api.StepComment{}
	for _, r := range rows {
		if r.visibleTo(userID, info.teams) {
			out = append(out, toAPI(r, info.id, userID, info.teams))
		}
	}
	return out, nil
}

func (s *Service) Counts(ctx context.Context, userID, projectID uuid.UUID) ([]api.StepCommentCount, error) {
	var out []api.StepCommentCount
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		var owned bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM projects WHERE id = $1 AND user_id = $2)", projectID, userID).Scan(&owned); err != nil {
			return err
		}
		if !owned {
			return errProject
		}
		linkedTeams, err := projectTeams(ctx, tx, userID, projectID, true)
		if err != nil {
			return err
		}
		sourceTeams, err := projectTeams(ctx, tx, userID, projectID, false)
		if err != nil {
			return err
		}
		stepRows, err := tx.Query(ctx, `SELECT s.id, s.team_step_id FROM plan_steps s JOIN plans pl ON pl.id = s.plan_id
			WHERE pl.project_id = $1 ORDER BY s.position`, projectID)
		if err != nil {
			return err
		}
		type step struct {
			id, anchor uuid.UUID
			teams      []teamCtx
		}
		var steps []step
		var anchors []uuid.UUID
		for stepRows.Next() {
			var id uuid.UUID
			var linked *uuid.UUID
			if err := stepRows.Scan(&id, &linked); err != nil {
				stepRows.Close()
				return err
			}
			st := step{id: id, anchor: id, teams: sourceTeams}
			if linked != nil {
				st.anchor, st.teams = *linked, linkedTeams
			}
			steps = append(steps, st)
			anchors = append(anchors, st.anchor)
		}
		stepRows.Close()
		if err := stepRows.Err(); err != nil {
			return err
		}
		all, err := fetchRows(ctx, tx, userID, anchors, append(append([]teamCtx{}, linkedTeams...), sourceTeams...))
		if err != nil {
			return err
		}
		byAnchor := map[uuid.UUID][]row{}
		for _, r := range all {
			byAnchor[r.anchor] = append(byAnchor[r.anchor], r)
		}
		out = []api.StepCommentCount{}
		for _, st := range steps {
			var count, open int
			for _, r := range byAnchor[st.anchor] {
				if !r.visibleTo(userID, st.teams) {
					continue
				}
				count++
				if r.kind == kindQuestion && r.parentID == nil && !r.resolved {
					open++
				}
			}
			if count > 0 {
				out = append(out, api.StepCommentCount{StepId: st.id, Count: count, OpenQuestions: open})
			}
		}
		return nil
	})
	return out, err
}

func cleanText(text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" || utf8.RuneCountInString(text) > maxText || strings.ContainsRune(text, 0) {
		return "", errText
	}
	return text, nil
}

func snippet(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	if utf8.RuneCountInString(text) <= snippetRunes {
		return text
	}
	return string([]rune(text)[:snippetRunes-1]) + "…"
}

func (s *Service) Create(ctx context.Context, userID, stepID uuid.UUID, in api.StepCommentInput) (api.StepComment, error) {
	text, err := cleanText(in.Text)
	if err != nil {
		return api.StepComment{}, err
	}
	kind, visibility := "comment", visibilityAll
	if in.Kind != nil {
		if !in.Kind.Valid() {
			return api.StepComment{}, errKind
		}
		kind = string(*in.Kind)
	}
	if in.Visibility != nil {
		if !in.Visibility.Valid() {
			return api.StepComment{}, errVisibility
		}
		visibility = string(*in.Visibility)
	}
	var out api.StepComment
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		info, err := resolveStep(ctx, tx, userID, stepID)
		if err != nil {
			return err
		}
		var teamID *uuid.UUID
		var parent *row
		if in.ParentId != nil {
			p, err := loadRow(ctx, tx, *in.ParentId)
			if err != nil || p.anchor != info.anchor || !p.visibleTo(userID, info.teams) {
				return errors.Join(err, errNotFound)
			}
			if p.parentID != nil {
				return errReplyToReply
			}
			parent = &p
			// Replies inherit the parent's group, visibility and kind.
			teamID, visibility, kind = p.teamID, p.visibility, "comment"
		} else if len(info.teams) > 0 {
			teamID = &info.teams[0].teamID
		}
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('comment_rate:' || $1::text, 0))", userID); err != nil {
			return err
		}
		var recent int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM step_comments WHERE author_id = $1 AND created_at > clock_timestamp() - interval '1 minute'`,
			userID).Scan(&recent); err != nil {
			return err
		}
		if recent >= commentsPerMin {
			return errRate
		}
		var id uuid.UUID
		if err := tx.QueryRow(ctx, `INSERT INTO step_comments (anchor_step_id, team_id, author_id, parent_id, kind, visibility, text)
			VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			info.anchor, teamID, userID, in.ParentId, kind, visibility, text).Scan(&id); err != nil {
			return err
		}
		created, err := loadRow(ctx, tx, id)
		if err != nil {
			return err
		}
		if teamID != nil {
			if err := notifyCreated(ctx, tx, info, created, parent); err != nil {
				return err
			}
		}
		out = toAPI(created, info.id, userID, info.teams)
		return nil
	})
	return out, err
}

func loadRow(ctx context.Context, q db, id uuid.UUID) (row, error) {
	var r row
	err := q.QueryRow(ctx, `SELECT `+rowColumns+rowFrom+`
		WHERE c.id = $1 AND c.deleted_at IS NULL`, id).Scan(r.dest()...)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, errNotFound
	}
	return r, err
}

// stepLink is the in-app path of the recipient's own copy of the anchor step.
func stepLink(ctx context.Context, q db, recipient, anchor uuid.UUID, teamID *uuid.UUID) (string, error) {
	var stepID, projectID uuid.UUID
	err := q.QueryRow(ctx, `
		SELECT s.id, pl.project_id FROM plan_steps s JOIN plans pl ON pl.id = s.plan_id JOIN projects p ON p.id = pl.project_id
		WHERE p.user_id = $1 AND (s.id = $2 OR s.team_step_id = $2)
		ORDER BY (s.id = $2) DESC, s.id LIMIT 1`, recipient, anchor).Scan(&stepID, &projectID)
	if errors.Is(err, pgx.ErrNoRows) {
		if teamID != nil {
			return "/teams/" + teamID.String(), nil
		}
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("/projects/%s?step=%s", projectID, stepID), nil
}

func notifyCreated(ctx context.Context, tx pgx.Tx, info stepInfo, c row, parent *row) error {
	title := info.title
	if parent != nil {
		if parent.authorID == c.authorID {
			return nil
		}
		link, err := stepLink(ctx, tx, parent.authorID, c.anchor, c.teamID)
		if err != nil {
			return err
		}
		return notifications.Notify(ctx, tx, parent.authorID, api.NotificationKindCommentReply,
			fmt.Sprintf("پاسخ جدید در گام «%s»", title), c.author.Name+": "+snippet(c.text), link, c.authorID)
	}
	heading := "نظر جدید"
	if c.kind == kindQuestion {
		heading = "پرسش جدید"
	}
	rows, err := tx.Query(ctx, "SELECT user_id FROM team_members WHERE team_id = $1 AND role IN ('owner', 'manager') AND user_id <> $2 ORDER BY user_id",
		c.teamID, c.authorID)
	if err != nil {
		return err
	}
	managers, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return err
	}
	for _, id := range managers {
		link, err := stepLink(ctx, tx, id, c.anchor, c.teamID)
		if err != nil {
			return err
		}
		if err := notifications.Notify(ctx, tx, id, api.NotificationKindStepComment,
			fmt.Sprintf("%s در گام «%s»", heading, title), c.author.Name+": "+snippet(c.text), link, c.authorID); err != nil {
			return err
		}
	}
	return nil
}

// loadForUser loads a comment the user may see, with their role in its group.
func loadForUser(ctx context.Context, q db, userID, id uuid.UUID) (row, []teamCtx, error) {
	r, err := loadRow(ctx, q, id)
	if err != nil {
		return r, nil, err
	}
	if r.teamID == nil {
		if r.authorID != userID {
			return r, nil, errNotFound
		}
		return r, nil, nil
	}
	var role string
	var hasStep bool
	err = q.QueryRow(ctx, `SELECT COALESCE((SELECT role FROM team_members WHERE team_id = $1 AND user_id = $2), ''),
		EXISTS (SELECT 1 FROM plan_steps s JOIN plans pl ON pl.id = s.plan_id JOIN projects p ON p.id = pl.project_id
		        WHERE p.user_id = $2 AND (s.id = $3 OR s.team_step_id = $3))`, r.teamID, userID, r.anchor).Scan(&role, &hasStep)
	if err != nil {
		return r, nil, err
	}
	teams := []teamCtx{{teamID: *r.teamID, role: role}}
	if role == "" || !hasStep || !r.visibleTo(userID, teams) {
		return r, nil, errNotFound
	}
	return r, teams, nil
}

func callerStep(ctx context.Context, q db, userID uuid.UUID, r row) (uuid.UUID, error) {
	var id uuid.UUID
	err := q.QueryRow(ctx, `
		SELECT s.id FROM plan_steps s JOIN plans pl ON pl.id = s.plan_id JOIN projects p ON p.id = pl.project_id
		LEFT JOIN team_project_copies c ON c.project_id = p.id
		WHERE p.user_id = $1 AND (s.id = $2 OR s.team_step_id = $2)
		ORDER BY (c.team_id IS NOT DISTINCT FROM $3) DESC, (s.id = $2) DESC, s.id LIMIT 1`,
		userID, r.anchor, r.teamID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return r.anchor, nil
	}
	return id, err
}

func (s *Service) Update(ctx context.Context, userID, commentID uuid.UUID, in api.StepCommentUpdate) (api.StepComment, error) {
	if in.Text == nil && in.Resolved == nil {
		return api.StepComment{}, errEmptyUpdate
	}
	var text string
	if in.Text != nil {
		var err error
		if text, err = cleanText(*in.Text); err != nil {
			return api.StepComment{}, err
		}
	}
	var out api.StepComment
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT 1 FROM step_comments WHERE id = $1 FOR UPDATE", commentID); err != nil {
			return err
		}
		r, teams, err := loadForUser(ctx, tx, userID, commentID)
		if err != nil {
			return err
		}
		if in.Text != nil && r.authorID != userID {
			return errForbidden
		}
		becameResolved := false
		if in.Resolved != nil {
			if r.kind != kindQuestion || r.parentID != nil {
				return errNotQuestion
			}
			if !r.moderatedBy(userID, teams) {
				return errForbidden
			}
			becameResolved = *in.Resolved && !r.resolved
			r.resolved = *in.Resolved
		}
		if in.Text != nil {
			r.text = text
		}
		if err := tx.QueryRow(ctx, `UPDATE step_comments SET text = $2, resolved = $3,
			edited_at = CASE WHEN $4 THEN clock_timestamp() ELSE edited_at END WHERE id = $1 RETURNING edited_at`,
			commentID, r.text, r.resolved, in.Text != nil).Scan(&r.editedAt); err != nil {
			return err
		}
		if becameResolved && r.teamID != nil && r.authorID != userID {
			if err := notifyResolved(ctx, tx, userID, r); err != nil {
				return err
			}
		}
		stepID, err := callerStep(ctx, tx, userID, r)
		if err != nil {
			return err
		}
		out = toAPI(r, stepID, userID, teams)
		return nil
	})
	return out, err
}

func notifyResolved(ctx context.Context, tx pgx.Tx, resolver uuid.UUID, r row) error {
	var title string
	if err := tx.QueryRow(ctx, "SELECT title FROM plan_steps WHERE id = $1", r.anchor).Scan(&title); err != nil {
		return err
	}
	link, err := stepLink(ctx, tx, r.authorID, r.anchor, r.teamID)
	if err != nil {
		return err
	}
	return notifications.Notify(ctx, tx, r.authorID, api.NotificationKindQuestionResolved,
		fmt.Sprintf("پرسش شما در گام «%s» حل‌شده علامت خورد", title), snippet(r.text), link, resolver)
}

func (s *Service) Delete(ctx context.Context, userID, commentID uuid.UUID) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		r, teams, err := loadForUser(ctx, tx, userID, commentID)
		if err != nil {
			return err
		}
		if !r.moderatedBy(userID, teams) {
			return errForbidden
		}
		_, err = tx.Exec(ctx, "UPDATE step_comments SET deleted_at = clock_timestamp() WHERE (id = $1 OR parent_id = $1) AND deleted_at IS NULL", commentID)
		return err
	})
}

// StatusOf returns the HTTP status and error code of a comments error, or 0 for any other error.
func StatusOf(err error) (int, string) {
	var e *commentError
	if errors.As(err, &e) {
		return e.status, e.code
	}
	return 0, ""
}
