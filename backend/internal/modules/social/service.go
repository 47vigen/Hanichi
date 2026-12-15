// Package social manages public learning profiles and their sharing settings.
package social

import (
	"cmp"
	"context"
	"errors"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	openapi "github.com/oapi-codegen/runtime/types"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/progress"
)

var (
	handlePattern       = regexp.MustCompile(`^[a-z0-9_]{3,30}$`)
	lookupHandlePattern = regexp.MustCompile(`^[A-Za-z0-9_]{3,30}$`)
	avatarPattern       = regexp.MustCompile(`^avatar-(0[1-9]|10)$`)

	errHandleTaken     = errors.New("این نام کاربری قبلاً گرفته شده است.")
	errProfileNotFound = errors.New("نمایهٔ عمومی پیدا نشد.")
)

var reservedHandles = []string{
	"admin", "api", "assets", "auth", "avatars", "badges", "dashboard", "docs",
	"help", "invite", "invites", "login", "logout", "mcp", "me", "onboarding",
	"podcast", "profile", "progress", "projects", "register", "settings", "signup",
	"static", "support", "teams", "u",
}

type inputError string

func (e inputError) Error() string { return string(e) }

type Service struct {
	pool     *pgxpool.Pool
	q        *sqlc.Queries
	progress *progress.Service
}

func NewService(pool *pgxpool.Pool, progress *progress.Service) *Service {
	return &Service{pool: pool, q: sqlc.New(pool), progress: progress}
}

func (s *Service) GetMine(ctx context.Context, userID uuid.UUID) (api.MyPublicProfile, error) {
	row, err := s.q.GetMyPublicProfile(ctx, userID)
	return myProfile(row), err
}

func (s *Service) Update(ctx context.Context, userID uuid.UUID, input api.MyPublicProfileInput) (api.MyPublicProfile, error) {
	params, err := profileParams(userID, input)
	if err != nil {
		return api.MyPublicProfile{}, err
	}

	var saved sqlc.UpdateMyPublicProfileRow
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if len(params.FeaturedBadges) > 0 {
			unlocked, err := progress.ListPublicBadges(ctx, q, userID)
			if err != nil {
				return err
			}
			for _, key := range params.FeaturedBadges {
				if !slices.ContainsFunc(unlocked, func(b api.PublicBadge) bool { return b.Key == key }) {
					return inputError("فقط نشان‌های بازشده را می‌توانید برگزینید.")
				}
			}
		}
		var err error
		saved, err = q.UpdateMyPublicProfile(ctx, params)
		return err
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_handle_lower_idx" {
			return api.MyPublicProfile{}, errHandleTaken
		}
		return api.MyPublicProfile{}, err
	}
	return myProfile(sqlc.GetMyPublicProfileRow(saved)), nil
}

func profileParams(userID uuid.UUID, input api.MyPublicProfileInput) (sqlc.UpdateMyPublicProfileParams, error) {
	if input.Handle == nil && input.Shared {
		return sqlc.UpdateMyPublicProfileParams{}, inputError("برای اشتراک‌گذاری نمایه، نام کاربری انتخاب کنید.")
	}
	if input.Handle != nil && (!handlePattern.MatchString(*input.Handle) || slices.Contains(reservedHandles, *input.Handle)) {
		return sqlc.UpdateMyPublicProfileParams{}, inputError("نام کاربری معتبر نیست یا رزرو شده است. از ۳ تا ۳۰ حرف کوچک انگلیسی، عدد یا زیرخط استفاده کنید.")
	}
	if isCreator(userID) {
		// The creator always wears the hidden creator avatar, whatever the client sends.
		key := creatorAvatarKey
		input.AvatarKey = &key
	} else if input.AvatarKey != nil && !avatarPattern.MatchString(*input.AvatarKey) {
		return sqlc.UpdateMyPublicProfileParams{}, inputError("تصویر نمایه معتبر نیست.")
	}

	name, bio := cleanText(input.DisplayName), cleanText(input.Bio)
	if name == "" || utf8.RuneCountInString(name) > 60 {
		return sqlc.UpdateMyPublicProfileParams{}, inputError("نام نمایشی باید بین ۱ تا ۶۰ نویسه باشد.")
	}
	if utf8.RuneCountInString(bio) > 160 {
		return sqlc.UpdateMyPublicProfileParams{}, inputError("دربارهٔ من حداکثر می‌تواند ۱۶۰ نویسه باشد.")
	}
	if len(input.FeaturedBadges) > 6 {
		return sqlc.UpdateMyPublicProfileParams{}, inputError("حداکثر ۶ نشان را می‌توانید برگزینید.")
	}
	featured := make([]string, 0, len(input.FeaturedBadges))
	for _, key := range input.FeaturedBadges {
		if slices.Contains(featured, key) {
			return sqlc.UpdateMyPublicProfileParams{}, inputError("هر نشان را فقط یک بار می‌توانید برگزینید.")
		}
		featured = append(featured, key)
	}

	return sqlc.UpdateMyPublicProfileParams{
		UserID: userID, Handle: dbText(input.Handle), DisplayName: name,
		AvatarKey: dbText(input.AvatarKey), Bio: bio, ProfileShared: input.Shared,
		ShowBadges: input.Show.Badges, ShowStreak: input.Show.Streak,
		ShowHeatmap: input.Show.Heatmap, ShowProjects: input.Show.Projects,
		FeaturedBadges: featured,
	}, nil
}

func (s *Service) GetPublic(ctx context.Context, handle string) (api.PublicProfile, error) {
	if !lookupHandlePattern.MatchString(handle) {
		return api.PublicProfile{}, errProfileNotFound
	}

	var out api.PublicProfile
	err := pgx.BeginTxFunc(ctx, s.pool, pgx.TxOptions{
		IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly,
	}, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		row, err := q.GetSharedProfileByHandle(ctx, strings.ToLower(handle))
		if errors.Is(err, pgx.ErrNoRows) {
			return errProfileNotFound
		}
		if err != nil {
			return err
		}
		out = api.PublicProfile{
			Handle: row.Handle.String, DisplayName: row.Name, AvatarKey: stringPtr(row.AvatarKey),
			Bio: row.Bio, MemberSince: openapi.Date{Time: row.CreatedAt.UTC()},
		}
		if row.ShowBadges {
			badges, err := progress.ListPublicBadges(ctx, q, row.UserID)
			if err != nil {
				return err
			}
			orderFeatured(badges, row.FeaturedBadges)
			count := len(badges)
			out.Badges, out.BadgeCount = &badges, &count
		}
		if row.ShowStreak || row.ShowHeatmap {
			streak, days, err := s.progress.PublicActivity(ctx, q, row.UserID, row.ShowHeatmap)
			if err != nil {
				return err
			}
			if row.ShowStreak {
				out.Streak = &struct {
					Current int `json:"current"`
					Longest int `json:"longest"`
				}{Current: streak.Current, Longest: streak.Longest}
			}
			if row.ShowHeatmap {
				out.Heatmap = &days
			}
		}
		if row.ShowProjects {
			projects, err := q.ListPublicProjects(ctx, row.UserID)
			if err != nil {
				return err
			}
			list := make([]api.PublicProject, 0, len(projects))
			for _, project := range projects {
				item := api.PublicProject{
					Title: project.Title, CompletedSteps: int(project.CompletedSteps), TotalSteps: int(project.TotalSteps),
				}
				// The query supplies a fallback timestamp for projects with unfinished or no steps.
				if project.TotalSteps > 0 && project.CompletedSteps == project.TotalSteps {
					item.CompletedAt = &project.CompletedAt
				}
				list = append(list, item)
			}
			out.Projects = &list
		}
		return nil
	})
	return out, err
}

func orderFeatured(badges []api.PublicBadge, featured []string) {
	rank := func(key string) int {
		if i := slices.Index(featured, key); i >= 0 {
			return i
		}
		return len(featured)
	}
	slices.SortStableFunc(badges, func(a, b api.PublicBadge) int {
		return cmp.Compare(rank(a.Key), rank(b.Key))
	})
}

func myProfile(row sqlc.GetMyPublicProfileRow) api.MyPublicProfile {
	out := api.MyPublicProfile{
		Handle: stringPtr(row.Handle), DisplayName: row.Name, AvatarKey: stringPtr(row.AvatarKey),
		Bio: row.Bio, Shared: row.ProfileShared, FeaturedBadges: row.FeaturedBadges,
		Show: api.ProfileShareSwitches{
			Badges: row.ShowBadges, Streak: row.ShowStreak, Heatmap: row.ShowHeatmap, Projects: row.ShowProjects,
		},
	}
	if row.Handle.Valid {
		url := "/u/" + row.Handle.String
		out.Url = &url
	}
	return out
}

func cleanText(value string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, value))
}

func dbText(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *value, Valid: true}
}

func stringPtr(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	return &value.String
}

// creatorAvatarKey is a hidden avatar reserved for the app's creator. It is never
// offered in the picker; the account whose id is CREATOR_USER_ID always uses it.
const creatorAvatarKey = "avatar-creator"

func isCreator(userID uuid.UUID) bool {
	creator, err := uuid.Parse(strings.TrimSpace(os.Getenv("CREATOR_USER_ID")))
	return err == nil && creator == userID
}
