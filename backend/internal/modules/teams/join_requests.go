package teams

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/notifications"
)

var (
	errMessage          = &teamError{400, "invalid_message", "پیام باید حداکثر ۳۰۰ نویسه باشد."}
	errRequestNotFound  = &teamError{404, "request_not_found", "درخواست عضویت پیدا نشد."}
	errAlreadyRequested = &teamError{409, "already_requested", "درخواست عضویت شما در حال بررسی است."}
	errNotPending       = &teamError{409, "not_pending", "این درخواست دیگر در انتظار بررسی نیست."}
	errRequestQuota     = &teamError{429, "quota_exceeded", "در هر ۲۴ ساعت می‌توانید حداکثر ۲۰ درخواست عضویت بفرستید."}
)

func (s *Service) RequestToJoinGroup(ctx context.Context, teamID, userID uuid.UUID, in api.JoinRequestCreate) (api.JoinRequest, error) {
	if !validText(in.Message, 300) {
		return api.JoinRequest{}, errMessage
	}
	var out api.JoinRequest
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.LockTeam(ctx, teamID); err != nil {
			return noRows(err, errNotFound)
		}
		group, err := getGroupAccess(ctx, q, teamID, userID)
		if err != nil {
			return err
		}
		if group.Access != string(api.Private) {
			return errPublic
		}
		if group.Role != "" {
			return errAlreadyMember
		}
		pending, err := q.HasPendingGroupRequest(ctx, sqlc.HasPendingGroupRequestParams{TeamID: teamID, UserID: userID})
		if err != nil {
			return err
		}
		if pending {
			return errAlreadyRequested
		}
		if err := takeGroupQuota(ctx, q, userID, "request", errRequestQuota); err != nil {
			return err
		}
		id, err := q.InsertGroupJoinRequest(ctx, sqlc.InsertGroupJoinRequestParams{
			TeamID: teamID, UserID: userID, Message: textValue(in.Message),
		})
		if err != nil {
			return err
		}
		out, err = loadJoinRequest(ctx, q, id)
		if err != nil {
			return err
		}
		return notifications.NotifyTeamManagers(ctx, tx, teamID, userID, api.NotificationKindJoinRequest,
			"درخواست عضویت جدید", out.User.DisplayName+" می‌خواهد به گروه «"+out.TeamName+"» بپیوندد.",
			"/teams/"+teamID.String(), userID, false)
	})
	return out, err
}

func loadJoinRequest(ctx context.Context, q *sqlc.Queries, requestID uuid.UUID) (api.JoinRequest, error) {
	row, err := q.GetGroupJoinRequestView(ctx, requestID)
	if err != nil {
		return api.JoinRequest{}, err
	}
	return joinRequestView(row.TeamJoinRequest, row.TeamName, row.UserName, row.Handle, row.AvatarKey), nil
}

func joinRequestView(row sqlc.TeamJoinRequest, teamName, userName, handle string, avatarKey pgtype.Text) api.JoinRequest {
	return api.JoinRequest{Id: row.ID, TeamId: row.TeamID, TeamName: teamName,
		Status: api.JoinRequestStatus(row.Status), Message: textPtr(row.Message),
		CreatedAt: row.CreatedAt, DecidedAt: row.DecidedAt,
		User: api.TeamMemberRef{UserId: row.UserID, DisplayName: userName,
			Handle: optionalString(handle), AvatarKey: textPtr(avatarKey)},
	}
}

func (s *Service) TeamJoinRequests(ctx context.Context, teamID, userID uuid.UUID) ([]api.JoinRequest, error) {
	var out []api.JoinRequest
	err := s.snapshot(ctx, func(q *sqlc.Queries) error {
		group, err := getGroupAccess(ctx, q, teamID, userID)
		if err != nil {
			return err
		}
		if !hasManagementRole(group.Role) {
			return errForbidden
		}
		rows, err := q.ListPendingGroupJoinRequests(ctx, teamID)
		if err != nil {
			return err
		}
		out = make([]api.JoinRequest, len(rows))
		for i, row := range rows {
			out[i] = joinRequestView(row.TeamJoinRequest, row.TeamName, row.UserName, row.Handle, row.AvatarKey)
		}
		return nil
	})
	return out, err
}

func (s *Service) DecideJoinRequest(ctx context.Context, teamID, userID, requestID uuid.UUID, status api.JoinRequestStatus) (api.JoinRequest, error) {
	var out api.JoinRequest
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.LockTeam(ctx, teamID); err != nil {
			return noRows(err, errNotFound)
		}
		group, err := getGroupAccess(ctx, q, teamID, userID)
		if err != nil {
			return err
		}
		if !hasManagementRole(group.Role) {
			return errForbidden
		}
		row, err := q.GetGroupJoinRequest(ctx, sqlc.GetGroupJoinRequestParams{TeamID: teamID, ID: requestID})
		if err != nil {
			return noRows(err, errRequestNotFound)
		}
		if row.Status != string(api.JoinRequestStatusPending) {
			return errNotPending
		}
		if status == api.JoinRequestStatusApproved {
			err := s.addMember(ctx, tx, q, teamID, row.UserID, string(api.Member))
			if err != nil && !errors.Is(err, errAlreadyMember) {
				return err
			}
		}
		if err := q.DecideGroupJoinRequest(ctx, sqlc.DecideGroupJoinRequestParams{
			ID: requestID, Status: string(status), DecidedBy: pgtype.UUID{Bytes: userID, Valid: true},
		}); err != nil {
			return err
		}
		out, err = loadJoinRequest(ctx, q, requestID)
		if err != nil {
			return err
		}
		if status == api.JoinRequestStatusApproved {
			return notifications.Notify(ctx, tx, row.UserID, api.NotificationKindJoinApproved,
				"درخواست عضویت شما پذیرفته شد", "اکنون عضو گروه «"+out.TeamName+"» هستید.",
				"/teams/"+teamID.String(), userID)
		}
		return notifications.Notify(ctx, tx, row.UserID, api.NotificationKindJoinRejected,
			"درخواست عضویت شما رد شد", "درخواست شما برای گروه «"+out.TeamName+"» پذیرفته نشد.",
			"/groups", userID)
	})
	return out, err
}

func (s *Service) MyJoinRequests(ctx context.Context, userID uuid.UUID) ([]api.JoinRequest, error) {
	rows, err := s.q.ListUserGroupJoinRequests(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]api.JoinRequest, len(rows))
	for i, row := range rows {
		out[i] = joinRequestView(row.TeamJoinRequest, row.TeamName, row.UserName, row.Handle, row.AvatarKey)
	}
	return out, nil
}

func (s *Service) CancelJoinRequest(ctx context.Context, requestID, userID uuid.UUID) error {
	n, err := s.q.CancelGroupJoinRequest(ctx, sqlc.CancelGroupJoinRequestParams{ID: requestID, UserID: userID})
	if err == nil && n == 0 {
		return errRequestNotFound
	}
	return err
}
