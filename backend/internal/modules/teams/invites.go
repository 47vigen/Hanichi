package teams

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/notifications"
)

var (
	errInviteDays    = &teamError{400, "invalid_expiry", "اعتبار دعوت‌نامه باید بین ۱ تا ۳۰ روز باشد."}
	errInviteLabel   = &teamError{400, "invalid_label", "برچسب دعوت‌نامه باید حداکثر ۱۲۰ نویسه باشد."}
	errInviteExpired = &teamError{409, "invite_expired", "اعتبار این دعوت‌نامه تمام شده است."}
	errInviteUsed    = &teamError{409, "invite_used", "این دعوت‌نامه قبلاً استفاده شده است."}
	errAlreadyMember = &teamError{409, "already_member", "شما از قبل عضو این تیم هستید."}
)

func (s *Service) CreateInvite(ctx context.Context, teamID, userID uuid.UUID, in api.TeamInviteCreate) (api.TeamInvite, error) {
	var out api.TeamInvite
	err := s.change(ctx, teamID, userID, func(_ pgx.Tx, q *sqlc.Queries, role string) error {
		if !hasManagementRole(role) || (in.Role == api.Owner && role != string(api.Owner)) {
			return errForbidden
		}
		if !in.Role.Valid() {
			return errRole
		}
		days := 7
		if in.ExpiresInDays != nil {
			days = *in.ExpiresInDays
		}
		if days < 1 || days > 30 {
			return errInviteDays
		}
		if in.Label != nil && (utf8.RuneCountInString(*in.Label) > 120 || strings.ContainsRune(*in.Label, 0)) {
			return errInviteLabel
		}
		var random [32]byte
		if _, err := rand.Read(random[:]); err != nil {
			return err
		}
		token := base64.RawURLEncoding.EncodeToString(random[:])
		hash := sha256.Sum256(random[:])
		row, err := q.InsertTeamInvite(ctx, sqlc.InsertTeamInviteParams{
			TeamID: teamID, InviterID: pgtype.UUID{Bytes: userID, Valid: true}, TokenHash: hash[:],
			Role: string(in.Role), Label: textValue(in.Label), Days: int32(days),
		})
		if err != nil {
			return err
		}
		url := s.publicBaseURL + "/invites/" + token
		out = api.TeamInvite{Id: row.ID, Label: textPtr(row.Label), Role: api.TeamRole(row.Role), Url: &url,
			CreatedAt: row.CreatedAt, ExpiresAt: row.ExpiresAt, UsedAt: row.UsedAt}
		return nil
	})
	return out, err
}

func (s *Service) RevokeInvite(ctx context.Context, teamID, userID, inviteID uuid.UUID) error {
	return s.change(ctx, teamID, userID, func(_ pgx.Tx, q *sqlc.Queries, role string) error {
		if !hasManagementRole(role) {
			return errForbidden
		}
		deleted, err := q.DeleteTeamInvite(ctx, sqlc.DeleteTeamInviteParams{TeamID: teamID, ID: inviteID})
		if err == nil && deleted == 0 {
			return errInvite
		}
		return err
	})
}

func inviteHash(token string) ([]byte, error) {
	if len(token) != base64.RawURLEncoding.EncodedLen(32) {
		return nil, errInvite
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(raw) != 32 {
		return nil, errInvite
	}
	hash := sha256.Sum256(raw)
	return hash[:], nil
}

func (s *Service) PreviewInvite(ctx context.Context, userID uuid.UUID, token string) (api.InvitePreview, error) {
	hash, err := inviteHash(token)
	if err != nil {
		return api.InvitePreview{}, err
	}
	row, err := s.q.PreviewTeamInvite(ctx, sqlc.PreviewTeamInviteParams{TokenHash: hash, UserID: userID})
	if err != nil {
		return api.InvitePreview{}, noRows(err, errInvite)
	}
	return api.InvitePreview{TeamName: row.TeamName, InviterName: row.InviterName, Role: api.TeamRole(row.Role),
		ExpiresAt: row.ExpiresAt, AlreadyMember: &row.AlreadyMember}, nil
}

func (s *Service) AcceptInvite(ctx context.Context, userID uuid.UUID, token string) (api.Team, error) {
	hash, err := inviteHash(token)
	if err != nil {
		return api.Team{}, err
	}
	var out api.Team
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		teamID, err := q.FindInviteTeam(ctx, hash)
		if err != nil {
			return noRows(err, errInvite)
		}
		if _, err := q.LockTeam(ctx, teamID); err != nil {
			return noRows(err, errInvite)
		}
		invite, err := q.RedeemableTeamInvite(ctx, sqlc.RedeemableTeamInviteParams{TeamID: teamID, TokenHash: hash})
		if err != nil {
			return noRows(err, errInvite)
		}
		switch {
		case invite.Used:
			return errInviteUsed
		case invite.Expired:
			return errInviteExpired
		}
		if err := s.addMember(ctx, tx, q, teamID, userID, invite.Role); err != nil {
			return err
		}
		if err := q.MarkTeamInviteUsed(ctx, invite.ID); err != nil {
			return err
		}
		out, err = loadTeam(ctx, q, teamID, userID)
		if err != nil {
			return err
		}
		return notifyInviteAccepted(ctx, tx, invite.ID, userID, out.Name, teamID)
	})
	return out, err
}

// addMember is called under the team lock and creates links to all shared projects.
func (s *Service) addMember(ctx context.Context, tx pgx.Tx, q *sqlc.Queries, teamID, userID uuid.UUID, role string) error {
	_, err := q.GetTeamMember(ctx, sqlc.GetTeamMemberParams{TeamID: teamID, UserID: userID})
	if err == nil {
		return errAlreadyMember
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err := q.InsertTeamMember(ctx, sqlc.InsertTeamMemberParams{TeamID: teamID, UserID: userID, Role: role}); err != nil {
		return err
	}
	projects, err := q.LockTeamSourceProjects(ctx, teamID)
	if err != nil {
		return err
	}
	for _, row := range projects {
		if _, err := s.copyProject(ctx, tx, q, row.TeamProject, userID, true); err != nil {
			return err
		}
	}
	return nil
}

// notifyInviteAccepted tells the inviter (when the account still exists) that their invite was used.
func notifyInviteAccepted(ctx context.Context, tx pgx.Tx, inviteID, userID uuid.UUID, teamName string, teamID uuid.UUID) error {
	var inviter pgtype.UUID
	var name string
	if err := tx.QueryRow(ctx, `SELECT i.inviter_id, (SELECT name FROM users WHERE id = $2)
		FROM team_invites i WHERE i.id = $1`, inviteID, userID).Scan(&inviter, &name); err != nil || !inviter.Valid {
		return err
	}
	return notifications.Notify(ctx, tx, uuid.UUID(inviter.Bytes), api.NotificationKindInviteAccepted,
		"دعوت‌نامه‌ی شما پذیرفته شد", name+" با دعوت‌نامه‌ی شما به «"+teamName+"» پیوست.",
		"/teams/"+teamID.String(), userID)
}
