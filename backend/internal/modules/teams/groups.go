package teams

import (
	"context"
	"encoding/base64"
	"strconv"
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
	errDescription = &teamError{400, "invalid_description", "توضیحات باید حداکثر ۶۰۰ نویسه باشد."}
	errCategory    = &teamError{400, "invalid_category", "دسته‌بندی گروه معتبر نیست."}
	errAccess      = &teamError{400, "invalid_access", "نوع دسترسی گروه معتبر نیست."}
	errSearch      = &teamError{400, "invalid_search", "عبارت جست‌وجو باید حداکثر ۸۰ نویسه باشد."}
	errSort        = &teamError{400, "invalid_sort", "ترتیب نمایش گروه‌ها معتبر نیست."}
	errCursor      = &teamError{400, "invalid_cursor", "نشانگر صفحه معتبر نیست."}
	errLimit       = &teamError{400, "invalid_limit", "تعداد گروه‌ها در هر صفحه باید بین ۱ تا ۵۰ باشد."}
	errPrivate     = &teamError{409, "private_group", "برای پیوستن به این گروه خصوصی درخواست بفرستید."}
	errPublic      = &teamError{409, "public_group", "برای پیوستن به این گروه عمومی نیازی به درخواست نیست."}
	errRating      = &teamError{400, "invalid_rating", "امتیاز باید بین ۱ تا ۵ باشد."}
	errComment     = &teamError{400, "invalid_comment", "نظر باید حداکثر ۳۰۰ نویسه باشد."}
	errCloneQuota  = &teamError{429, "quota_exceeded", "در هر ۲۴ ساعت می‌توانید حداکثر ۲۰ پروژه را کپی کنید."}
)

const groupActionLimit = 20

func validText(value *string, limit int) bool {
	return value == nil || (!strings.ContainsRune(*value, 0) && utf8.RuneCountInString(*value) <= limit)
}

func validateGroupSettings(description *string, category *api.GroupCategory, access *api.GroupAccess) error {
	switch {
	case !validText(description, 600):
		return errDescription
	case category != nil && !category.Valid():
		return errCategory
	case access != nil && !access.Valid():
		return errAccess
	default:
		return nil
	}
}

func ratingAverage(avg float32, count int32) *float32 {
	if count == 0 {
		return nil
	}
	return &avg
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func exploreQueryParams(userID uuid.UUID, in api.ExploreGroupsParams) (sqlc.ExploreGroupsParams, error) {
	args := sqlc.ExploreGroupsParams{UserID: userID, SortOrder: string(api.GroupSortPopular), PageSize: 20}
	if err := validateGroupSettings(nil, in.Category, in.Access); err != nil {
		return args, err
	}
	if in.Category != nil {
		args.Category = pgtype.Text{String: string(*in.Category), Valid: true}
	}
	if in.Access != nil {
		args.Access = pgtype.Text{String: string(*in.Access), Valid: true}
	}
	if in.Q != nil {
		if !validText(in.Q, 80) {
			return args, errSearch
		}
		args.Search = strings.TrimSpace(*in.Q)
		args.Pattern = "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(args.Search) + "%"
	}
	if in.Sort != nil {
		if !in.Sort.Valid() {
			return args, errSort
		}
		args.SortOrder = string(*in.Sort)
	}
	if in.Limit != nil {
		if *in.Limit < 1 || *in.Limit > 50 {
			return args, errLimit
		}
		args.PageSize = int32(*in.Limit)
	}
	if in.Cursor != nil {
		if len(*in.Cursor) > 26 {
			return args, errCursor
		}
		raw, err := base64.RawURLEncoding.Strict().DecodeString(*in.Cursor)
		if err != nil {
			return args, errCursor
		}
		offset, err := strconv.ParseUint(string(raw), 10, 63)
		if err != nil {
			return args, errCursor
		}
		args.PageOffset = int64(offset)
	}
	return args, nil
}

func (s *Service) Explore(ctx context.Context, userID uuid.UUID, in api.ExploreGroupsParams) (api.GroupPage, error) {
	args, err := exploreQueryParams(userID, in)
	if err != nil {
		return api.GroupPage{}, err
	}
	var page api.GroupPage
	err = s.snapshot(ctx, func(q *sqlc.Queries) error {
		args.PageSize++
		rows, err := q.ExploreGroups(ctx, args)
		if err != nil {
			return err
		}
		if len(rows) == int(args.PageSize) {
			rows = rows[:len(rows)-1]
			cursor := base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(args.PageOffset+int64(len(rows)), 10)))
			page.NextCursor = &cursor
		}
		page.Items, err = groupCards(ctx, q, rows)
		return err
	})
	return page, err
}

func (s *Service) Group(ctx context.Context, teamID, userID uuid.UUID) (api.GroupCard, error) {
	var out api.GroupCard
	err := s.snapshot(ctx, func(q *sqlc.Queries) error {
		var err error
		out, err = loadGroup(ctx, q, teamID, userID)
		return err
	})
	return out, err
}

func loadGroup(ctx context.Context, q *sqlc.Queries, teamID, userID uuid.UUID) (api.GroupCard, error) {
	rows, err := q.ExploreGroups(ctx, sqlc.ExploreGroupsParams{
		UserID: userID, TeamID: pgtype.UUID{Bytes: teamID, Valid: true}, PageSize: 1,
	})
	if err != nil {
		return api.GroupCard{}, err
	}
	if len(rows) == 0 {
		return api.GroupCard{}, errNotFound
	}
	cards, err := groupCards(ctx, q, rows)
	if err != nil {
		return api.GroupCard{}, err
	}
	return cards[0], nil
}

func groupCards(ctx context.Context, q *sqlc.Queries, rows []sqlc.ExploreGroupsRow) ([]api.GroupCard, error) {
	out := make([]api.GroupCard, len(rows))
	visible := make(map[uuid.UUID]*[]api.GroupProjectPreview)
	projectTeams := make([]uuid.UUID, 0, len(rows))
	for i, row := range rows {
		team := row.Team
		card := &out[i]
		*card = api.GroupCard{Id: team.ID, Code: team.Code, Name: team.Name, CreatedAt: team.CreatedAt,
			Category: api.GroupCategory(team.Category), Access: api.GroupAccess(team.Access),
			MemberCount: int(row.MemberCount), ProjectCount: int(row.ProjectCount),
			RatingCount: int(row.RatingCount), RatingAvg: ratingAverage(row.RatingAvg, row.RatingCount),
			MyStatus: api.GroupMemberStatusNone,
		}
		switch {
		case row.MyRole != "":
			role := api.TeamRole(row.MyRole)
			card.MyStatus, card.MyRole = api.GroupMemberStatusJoined, &role
		case row.MyRequestID.Valid:
			id := uuid.UUID(row.MyRequestID.Bytes)
			card.MyStatus, card.MyRequestId = api.GroupMemberStatusRequested, &id
		}
		if row.MyStars != 0 {
			stars := int(row.MyStars)
			card.MyRating = &stars
		}
		if row.OwnerName.Valid {
			card.Owner = &api.GroupOwner{DisplayName: row.OwnerName.String,
				Handle: optionalString(row.OwnerHandle), AvatarKey: textPtr(row.OwnerAvatarKey)}
		}
		if card.Access == api.Public || card.MyRole != nil {
			card.Description = textPtr(team.Description)
			previews := make([]api.GroupProjectPreview, 0, row.ProjectCount)
			card.Projects = &previews
			visible[team.ID] = card.Projects
			projectTeams = append(projectTeams, team.ID)
		}
	}
	if len(projectTeams) > 0 {
		previews, err := q.ListGroupProjectPreviews(ctx, projectTeams)
		if err != nil {
			return nil, err
		}
		for _, row := range previews {
			list := visible[row.TeamID]
			*list = append(*list, api.GroupProjectPreview{Id: row.ID, Title: row.Title, TotalSteps: int(row.TotalSteps)})
		}
	}
	return out, nil
}

func (s *Service) GroupCategories(ctx context.Context) ([]api.GroupCategoryCount, error) {
	rows, err := s.q.ListGroupCategoryCounts(ctx)
	if err != nil {
		return nil, err
	}
	counts := make(map[api.GroupCategory]int, len(rows))
	for _, row := range rows {
		counts[api.GroupCategory(row.Category)] = int(row.Total)
	}
	categories := []api.GroupCategory{
		api.GroupCategoryLanguage, api.GroupCategoryProgramming, api.GroupCategoryScience, api.GroupCategoryMath,
		api.GroupCategoryArt, api.GroupCategoryBusiness, api.GroupCategoryPersonalGrowth, api.GroupCategoryExam, api.GroupCategoryOther,
	}
	out := make([]api.GroupCategoryCount, len(categories))
	for i, category := range categories {
		out[i] = api.GroupCategoryCount{Category: category, Count: counts[category]}
	}
	return out, nil
}

func (s *Service) JoinGroup(ctx context.Context, teamID, userID uuid.UUID) (api.Team, error) {
	var out api.Team
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		team, err := q.LockTeam(ctx, teamID)
		if err != nil {
			return noRows(err, errNotFound)
		}
		if team.Access != string(api.Public) {
			return errPrivate
		}
		if err := s.addMember(ctx, tx, q, teamID, userID, string(api.Member)); err != nil {
			return err
		}
		out, err = loadTeam(ctx, q, teamID, userID)
		if err != nil {
			return err
		}
		var name string
		if err := tx.QueryRow(ctx, "SELECT name FROM users WHERE id = $1", userID).Scan(&name); err != nil {
			return err
		}
		return notifications.NotifyTeamManagers(ctx, tx, teamID, userID, api.NotificationKindGroupJoined,
			"عضو جدید در گروه", name+" به گروه «"+out.Name+"» پیوست.", "/teams/"+teamID.String(), userID, true)
	})
	return out, err
}

func (s *Service) RateGroup(ctx context.Context, teamID, userID uuid.UUID, in api.GroupRatingInput) (api.GroupCard, error) {
	var out api.GroupCard
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.LockTeam(ctx, teamID); err != nil {
			return noRows(err, errNotFound)
		}
		group, err := getGroupAccess(ctx, q, teamID, userID)
		if err != nil {
			return err
		}
		if group.Role == "" || group.Role == string(api.Owner) {
			return errForbidden
		}
		if in.Stars < 1 || in.Stars > 5 {
			return errRating
		}
		if !validText(in.Comment, 300) {
			return errComment
		}
		if err := q.UpsertGroupRating(ctx, sqlc.UpsertGroupRatingParams{
			TeamID: teamID, UserID: userID, Stars: int32(in.Stars), Comment: textValue(in.Comment),
		}); err != nil {
			return err
		}
		out, err = loadGroup(ctx, q, teamID, userID)
		return err
	})
	return out, err
}

func (s *Service) DeleteGroupRating(ctx context.Context, teamID, userID uuid.UUID) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.LockTeam(ctx, teamID); err != nil {
			return noRows(err, errNotFound)
		}
		return q.DeleteGroupRating(ctx, sqlc.DeleteGroupRatingParams{TeamID: teamID, UserID: userID})
	})
}

func getGroupAccess(ctx context.Context, q *sqlc.Queries, teamID, userID uuid.UUID) (sqlc.GetGroupAccessRow, error) {
	group, err := q.GetGroupAccess(ctx, sqlc.GetGroupAccessParams{TeamID: teamID, UserID: userID})
	return group, noRows(err, errNotFound)
}

func (s *Service) GroupRatings(ctx context.Context, teamID, userID uuid.UUID) ([]api.GroupReview, error) {
	var out []api.GroupReview
	err := s.snapshot(ctx, func(q *sqlc.Queries) error {
		group, err := getGroupAccess(ctx, q, teamID, userID)
		if err != nil {
			return err
		}
		if group.Access == string(api.Private) && group.Role == "" {
			return errForbidden
		}
		rows, err := q.ListGroupReviews(ctx, teamID)
		if err != nil {
			return err
		}
		out = make([]api.GroupReview, len(rows))
		for i, row := range rows {
			out[i] = api.GroupReview{Stars: int(row.Stars), Comment: textPtr(row.Comment), UpdatedAt: row.UpdatedAt,
				Mine: row.UserID == userID,
				Author: api.GroupReviewAuthor{DisplayName: row.Name,
					Handle: optionalString(row.Handle), AvatarKey: textPtr(row.AvatarKey)}}
		}
		return nil
	})
	return out, err
}

func (s *Service) CloneGroupProject(ctx context.Context, teamID, teamProjectID, userID uuid.UUID) (api.ProjectCloneResult, error) {
	var out api.ProjectCloneResult
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.LockTeam(ctx, teamID); err != nil {
			return noRows(err, errNotFound)
		}
		group, err := getGroupAccess(ctx, q, teamID, userID)
		if err != nil {
			return err
		}
		if group.Access == string(api.Private) && group.Role == "" {
			return errForbidden
		}
		project, err := q.GetGroupProjectForClone(ctx, sqlc.GetGroupProjectForCloneParams{TeamID: teamID, ID: teamProjectID})
		if err != nil {
			return noRows(err, errProject)
		}
		if err := takeGroupQuota(ctx, q, userID, "clone", errCloneQuota); err != nil {
			return err
		}
		out.ProjectId, err = s.copyProject(ctx, tx, q, project.TeamProject, userID, false)
		return err
	})
	return out, err
}

func (s *Service) ConvertProjectToGroup(ctx context.Context, projectID, userID uuid.UUID, in api.ProjectToGroupInput) (api.Team, error) {
	var out api.Team
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		team, err := createTeam(ctx, q, userID, api.TeamCreate{
			Name: in.Name, Description: in.Description, Access: &in.Access, Category: &in.Category,
		})
		if err != nil {
			return err
		}
		if _, err := s.shareProject(ctx, tx, q, team.ID, userID, projectID); err != nil {
			return err
		}
		out, err = loadTeam(ctx, q, team.ID, userID)
		return err
	})
	return out, err
}

func takeGroupQuota(ctx context.Context, q *sqlc.Queries, userID uuid.UUID, action string, quotaError *teamError) error {
	if err := q.LockGroupActionQuota(ctx, sqlc.LockGroupActionQuotaParams{Action: action, UserKey: userID.String()}); err != nil {
		return err
	}
	if err := q.PruneGroupActionEvents(ctx, sqlc.PruneGroupActionEventsParams{Action: action, UserID: userID}); err != nil {
		return err
	}
	count, err := q.CountGroupActionEvents(ctx, sqlc.CountGroupActionEventsParams{Action: action, UserID: userID})
	if err != nil {
		return err
	}
	if count >= groupActionLimit {
		return quotaError
	}
	return q.InsertGroupActionEvent(ctx, sqlc.InsertGroupActionEventParams{Action: action, UserID: userID})
}
