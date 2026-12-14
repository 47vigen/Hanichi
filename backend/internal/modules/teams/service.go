// Package teams manages team membership and shared learning projects.
package teams

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/jobs"
)

type lessonEnqueuer interface {
	EnqueueLesson(context.Context, pgx.Tx, jobs.LessonGenerateArgs) error
}

type Service struct {
	pool          *pgxpool.Pool
	q             *sqlc.Queries
	jobs          lessonEnqueuer
	publicBaseURL string
}

func NewService(pool *pgxpool.Pool, enqueuer lessonEnqueuer, publicBaseURL string) *Service {
	if publicBaseURL == "" {
		publicBaseURL = "http://localhost:8088"
	}
	return &Service{pool: pool, q: sqlc.New(pool), jobs: enqueuer, publicBaseURL: strings.TrimRight(publicBaseURL, "/")}
}

type teamError struct {
	status        int
	code, message string
}

func (e *teamError) Error() string { return e.message }

var (
	errNotFound   = &teamError{404, "team_not_found", "تیم پیدا نشد."}
	errMember     = &teamError{404, "member_not_found", "عضو تیم پیدا نشد."}
	errProject    = &teamError{404, "project_not_found", "پروژه پیدا نشد."}
	errInvite     = &teamError{404, "invite_not_found", "دعوت‌نامه پیدا نشد."}
	errForbidden  = &teamError{403, "forbidden", "برای این کار دسترسی کافی ندارید."}
	errName       = &teamError{400, "invalid_name", "نام تیم باید بین ۱ تا ۸۰ نویسه باشد."}
	errRole       = &teamError{400, "invalid_role", "نقش تیم معتبر نیست."}
	errVisibility = &teamError{400, "invalid_visibility", "تنظیم نمایش پیشرفت معتبر نیست."}
	errLastOwner  = &teamError{409, "last_owner", "تیم باید دست‌کم یک مالک داشته باشد."}
)

func noRows(err error, replacement *teamError) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return replacement
	}
	return err
}

func hasManagementRole(role string) bool {
	return role == string(api.Owner) || role == string(api.Manager)
}

func textValue(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
}

func textPtr(v pgtype.Text) *string {
	if v.Valid {
		return &v.String
	}
	return nil
}

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 80 || strings.ContainsRune(name, 0) {
		return "", errName
	}
	return name, nil
}

func (s *Service) snapshot(ctx context.Context, fn func(*sqlc.Queries) error) error {
	return pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly,
	}, func(tx pgx.Tx) error {
		return fn(s.q.WithTx(tx))
	})
}

// Serialize membership and sharing mutations, including invite redemption, per team.
func (s *Service) change(ctx context.Context, teamID, userID uuid.UUID, fn func(pgx.Tx, *sqlc.Queries, string) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.LockTeam(ctx, teamID); err != nil {
			return noRows(err, errNotFound)
		}
		member, err := q.GetTeamMember(ctx, sqlc.GetTeamMemberParams{TeamID: teamID, UserID: userID})
		if err != nil {
			return noRows(err, errNotFound)
		}
		return fn(tx, q, member.Role)
	})
}

// TeamSummary includes the group fields absent from the generated list model.
type TeamSummary struct {
	api.TeamSummary
	Description         *string  `json:"description"`
	RatingAvg           *float32 `json:"ratingAvg"`
	RatingCount         int      `json:"ratingCount"`
	PendingRequestCount *int     `json:"pendingRequestCount"`
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]TeamSummary, error) {
	rows, err := s.q.ListUserTeams(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]TeamSummary, len(rows))
	for i, row := range rows {
		team := row.Team
		out[i] = TeamSummary{
			TeamSummary: api.TeamSummary{Id: team.ID, Name: team.Name, MyRole: api.TeamRole(row.Role),
				MemberCount: int(row.MemberCount), ProjectCount: int(row.ProjectCount), Code: team.Code,
				Category: api.GroupCategory(team.Category), Access: api.GroupAccess(team.Access)},
			Description: textPtr(team.Description), RatingCount: int(row.RatingCount),
			RatingAvg: ratingAverage(row.RatingAvg, row.RatingCount),
		}
		if hasManagementRole(row.Role) {
			count := int(row.PendingCount)
			out[i].PendingRequestCount = &count
		}
	}
	return out, nil
}

func (s *Service) Create(ctx context.Context, userID uuid.UUID, in api.TeamCreate) (api.Team, error) {
	var out api.Team
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		team, err := createTeam(ctx, q, userID, in)
		if err != nil {
			return err
		}
		out, err = loadTeam(ctx, q, team.ID, userID)
		return err
	})
	return out, err
}

func createTeam(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, in api.TeamCreate) (sqlc.Team, error) {
	name, err := cleanName(in.Name)
	if err != nil {
		return sqlc.Team{}, err
	}
	if err := validateGroupSettings(in.Description, in.Category, in.Access); err != nil {
		return sqlc.Team{}, err
	}
	args := sqlc.InsertTeamParams{Name: name, Description: textValue(in.Description),
		Category: string(api.GroupCategoryOther), Access: string(api.Private)}
	if in.Category != nil {
		args.Category = string(*in.Category)
	}
	if in.Access != nil {
		args.Access = string(*in.Access)
	}
	var team sqlc.Team
	// An empty RETURNING result means the generated code collided.
	for range 5 {
		team, err = q.InsertTeam(ctx, args)
		if !errors.Is(err, pgx.ErrNoRows) {
			break
		}
	}
	if err != nil {
		return sqlc.Team{}, err
	}
	err = q.InsertTeamMember(ctx, sqlc.InsertTeamMemberParams{
		TeamID: team.ID, UserID: userID, Role: string(api.Owner),
	})
	return team, err
}

func (s *Service) Get(ctx context.Context, teamID, userID uuid.UUID) (api.Team, error) {
	var out api.Team
	err := s.snapshot(ctx, func(q *sqlc.Queries) error {
		var err error
		out, err = loadTeam(ctx, q, teamID, userID)
		return err
	})
	return out, err
}

func loadTeam(ctx context.Context, q *sqlc.Queries, teamID, userID uuid.UUID) (api.Team, error) {
	membership, err := q.GetTeamMembership(ctx, sqlc.GetTeamMembershipParams{ID: teamID, UserID: userID})
	if err != nil {
		return api.Team{}, noRows(err, errNotFound)
	}
	team := membership.Team
	out := api.Team{Id: team.ID, Name: team.Name, CreatedAt: team.CreatedAt,
		Visibility: api.TeamVisibility(team.Visibility), MyRole: api.TeamRole(membership.Role),
		Code: team.Code, Description: textPtr(team.Description), Category: api.GroupCategory(team.Category),
		Access: api.GroupAccess(team.Access)}
	stats, err := q.GetGroupStats(ctx, teamID)
	if err != nil {
		return api.Team{}, err
	}
	out.RatingAvg = ratingAverage(stats.RatingAvg, stats.RatingCount)
	out.RatingCount = int(stats.RatingCount)
	members, err := q.ListTeamMembers(ctx, teamID)
	if err != nil {
		return api.Team{}, err
	}
	isManager := hasManagementRole(membership.Role)
	out.Members = make([]api.TeamMember, len(members))
	for i, row := range members {
		out.Members[i] = api.TeamMember{UserId: row.UserID, Name: row.Name, AvatarKey: textPtr(row.AvatarKey),
			Role: api.TeamRole(row.Role), JoinedAt: row.JoinedAt}
		if isManager {
			out.Members[i].Email = &row.Email
		}
	}
	if isManager {
		count := int(stats.PendingCount)
		out.PendingRequestCount = &count
		invites, err := q.ListTeamInvites(ctx, teamID)
		if err != nil {
			return api.Team{}, err
		}
		list := make([]api.TeamInvite, len(invites))
		for i, row := range invites {
			list[i] = api.TeamInvite{Id: row.ID, Role: api.TeamRole(row.Role), Label: textPtr(row.Label),
				CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt, UsedAt: row.UsedAt}
		}
		out.Invites = &list
	}
	rows, err := q.ListTeamProjects(ctx, sqlc.ListTeamProjectsParams{TeamID: teamID, UserID: userID})
	if err != nil {
		return api.Team{}, err
	}
	out.Projects = make([]api.TeamProject, len(rows))
	for i, row := range rows {
		out.Projects[i] = api.TeamProject{Id: row.ID, ManagerProjectId: row.ManagerProjectID, Title: row.Title,
			CreatedAt: row.CreatedAt, TotalSteps: int(row.TotalSteps)}
		if row.MyProjectID != "" {
			id, err := uuid.Parse(row.MyProjectID)
			if err != nil {
				return api.Team{}, err
			}
			out.Projects[i].MyProjectId = &id
		}
	}
	return out, nil
}

func (s *Service) Update(ctx context.Context, teamID, userID uuid.UUID, in api.TeamUpdate) (api.Team, error) {
	var out api.Team
	err := s.change(ctx, teamID, userID, func(_ pgx.Tx, q *sqlc.Queries, role string) error {
		if !hasManagementRole(role) {
			return errForbidden
		}
		if err := validateGroupSettings(in.Description, in.Category, in.Access); err != nil {
			return err
		}
		hasDescription, _ := ctx.Value(teamDescriptionKey{}).(bool)
		args := sqlc.UpdateTeamSettingsParams{
			ID: teamID, SetDescription: hasDescription || in.Description != nil, Description: textValue(in.Description),
		}
		if in.Category != nil {
			args.Category = pgtype.Text{String: string(*in.Category), Valid: true}
		}
		if in.Access != nil {
			args.Access = pgtype.Text{String: string(*in.Access), Valid: true}
		}
		if in.Name != nil {
			name, err := cleanName(*in.Name)
			if err != nil {
				return err
			}
			args.Name = textValue(&name)
		}
		if in.Visibility != nil {
			if !in.Visibility.Valid() {
				return errVisibility
			}
			visibility := string(*in.Visibility)
			args.Visibility = textValue(&visibility)
		}
		if err := q.UpdateTeamSettings(ctx, args); err != nil {
			return err
		}
		var err error
		out, err = loadTeam(ctx, q, teamID, userID)
		return err
	})
	return out, err
}

func (s *Service) Delete(ctx context.Context, teamID, userID uuid.UUID) error {
	return s.change(ctx, teamID, userID, func(_ pgx.Tx, q *sqlc.Queries, role string) error {
		if role != string(api.Owner) {
			return errForbidden
		}
		return q.DeleteTeam(ctx, teamID)
	})
}

func (s *Service) UpdateMember(ctx context.Context, teamID, userID, targetID uuid.UUID, in api.TeamMemberUpdate) (api.Team, error) {
	var out api.Team
	err := s.change(ctx, teamID, userID, func(_ pgx.Tx, q *sqlc.Queries, role string) error {
		if !hasManagementRole(role) || (in.Role == api.Owner && role != string(api.Owner)) {
			return errForbidden
		}
		if !in.Role.Valid() {
			return errRole
		}
		member, err := q.GetTeamMember(ctx, sqlc.GetTeamMemberParams{TeamID: teamID, UserID: targetID})
		if err != nil {
			return noRows(err, errMember)
		}
		if member.Role == string(api.Owner) && in.Role != api.Owner {
			if role != string(api.Owner) {
				return errForbidden
			}
			if err := ensureOtherOwner(ctx, q, teamID); err != nil {
				return err
			}
		}
		if (member.Role == string(api.Owner) && in.Role != api.Owner) ||
			(member.Role == string(api.Manager) && in.Role == api.Member) {
			if err := revokeOutstandingInvites(ctx, q, teamID, targetID); err != nil {
				return err
			}
		}
		if err := q.SetTeamMemberRole(ctx, sqlc.SetTeamMemberRoleParams{
			TeamID: teamID, UserID: targetID, Role: string(in.Role),
		}); err != nil {
			return err
		}
		out, err = loadTeam(ctx, q, teamID, userID)
		return err
	})
	return out, err
}

func (s *Service) RemoveMember(ctx context.Context, teamID, userID, targetID uuid.UUID) error {
	return s.change(ctx, teamID, userID, func(_ pgx.Tx, q *sqlc.Queries, role string) error {
		if userID != targetID && !hasManagementRole(role) {
			return errForbidden
		}
		member, err := q.GetTeamMember(ctx, sqlc.GetTeamMemberParams{TeamID: teamID, UserID: targetID})
		if err != nil {
			return noRows(err, errMember)
		}
		if member.Role == string(api.Owner) {
			if role != string(api.Owner) {
				return errForbidden
			}
			if err := ensureOtherOwner(ctx, q, teamID); err != nil {
				return err
			}
		}
		if err := revokeOutstandingInvites(ctx, q, teamID, targetID); err != nil {
			return err
		}
		return q.DeleteTeamMember(ctx, sqlc.DeleteTeamMemberParams{TeamID: teamID, UserID: targetID})
	})
}

func ensureOtherOwner(ctx context.Context, q *sqlc.Queries, teamID uuid.UUID) error {
	count, err := q.CountTeamOwners(ctx, teamID)
	if err == nil && count <= 1 {
		return errLastOwner
	}
	return err
}

func revokeOutstandingInvites(ctx context.Context, q *sqlc.Queries, teamID, inviterID uuid.UUID) error {
	return q.DeleteOutstandingInvitesByInviter(ctx, sqlc.DeleteOutstandingInvitesByInviterParams{
		TeamID: teamID, InviterID: pgtype.UUID{Bytes: inviterID, Valid: true},
	})
}
