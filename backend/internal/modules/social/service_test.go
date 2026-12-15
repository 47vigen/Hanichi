package social

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichi/backend/internal/modules/progress"
)

func TestCreatorAvatarIsReserved(t *testing.T) {
	creatorID := uuid.New()
	t.Setenv("CREATOR_USER_ID", creatorID.String())

	ordinaryAvatar := "avatar-01"
	input := api.MyPublicProfileInput{DisplayName: "Creator", AvatarKey: &ordinaryAvatar}
	params, err := profileParams(creatorID, input)
	if err != nil || !params.AvatarKey.Valid || params.AvatarKey.String != creatorAvatarKey {
		t.Fatalf("creator avatar: %+v, %v", params.AvatarKey, err)
	}

	reservedAvatar := creatorAvatarKey
	input.AvatarKey = &reservedAvatar
	if _, err := profileParams(uuid.New(), input); err == nil {
		t.Fatal("ordinary account could select the creator avatar")
	}
}

func TestConcurrentHandleClaim(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	q := sqlc.New(pool)
	svc := NewService(pool, progress.NewService(pool))
	users := []uuid.UUID{
		dbtest.User(t, q, "claim-a@example.com"),
		dbtest.User(t, q, "claim-b@example.com"),
	}
	handle := "shared_handle"
	input := api.MyPublicProfileInput{
		Handle: &handle, DisplayName: "Updated", Shared: true,
		Show: api.ProfileShareSwitches{Badges: true, Projects: true},
	}
	start := make(chan struct{})
	type claim struct {
		userID uuid.UUID
		err    error
	}
	results := make(chan claim, len(users))
	for _, userID := range users {
		go func() {
			<-start
			_, err := svc.Update(ctx, userID, input)
			results <- claim{userID: userID, err: err}
		}()
	}
	close(start)
	var success, conflicts int
	for range users {
		result := <-results
		switch {
		case result.err == nil:
			success++
		case errors.Is(result.err, errHandleTaken):
			conflicts++
			loser, err := svc.GetMine(ctx, result.userID)
			if err != nil || loser.Handle != nil || loser.Shared || loser.DisplayName != "Test" {
				t.Fatalf("conflicting update changed profile: %+v, %v", loser, err)
			}
		default:
			t.Fatal(result.err)
		}
	}
	if success != 1 || conflicts != 1 {
		t.Fatalf("got %d successful claims and %d conflicts", success, conflicts)
	}
	out, err := svc.GetPublic(ctx, "SHARED_HANDLE")
	if err != nil || out.Handle != handle || out.DisplayName != input.DisplayName {
		t.Fatalf("case-insensitive lookup: %+v, %v", out, err)
	}
	if out.Badges == nil || len(*out.Badges) != 0 || out.Projects == nil || len(*out.Projects) != 0 {
		t.Fatalf("enabled empty collections: %+v", out)
	}
}

func TestPublicProjectCompletionFromTasks(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	q := sqlc.New(pool)
	userID := dbtest.User(t, q, "project-owner@example.com")
	svc := NewService(pool, progress.NewService(pool))

	var stepID, planID uuid.UUID
	err := pool.QueryRow(ctx, `
		WITH project AS (
			INSERT INTO projects (user_id, title, goal) VALUES ($1, 'Project', 'Private goal') RETURNING id
		), plan AS (
			INSERT INTO plans (user_id, project_id, status) SELECT $1, id, 'ready' FROM project RETURNING id
		)
		INSERT INTO plan_steps (user_id, plan_id, position, title, summary)
		SELECT $1, id, 1, 'Step', 'Private summary' FROM plan RETURNING id, plan_id
	`, userID).Scan(&stepID, &planID)
	if err != nil {
		t.Fatal(err)
	}
	completedAt := time.Date(2026, time.April, 3, 12, 0, 0, 0, time.UTC)
	_, err = pool.Exec(ctx, `
		INSERT INTO plan_tasks (user_id, step_id, plan_id, position, kind, title, minutes, done_at)
		VALUES ($1, $2, $3, 1, 'read', 'First task', 15, $4),
		       ($1, $2, $3, 2, 'recap', 'Second task', 5, NULL)
	`, userID, stepID, planID, completedAt.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	handle := "project_owner"
	_, err = svc.Update(ctx, userID, api.MyPublicProfileInput{
		Handle: &handle, DisplayName: "Project owner", Shared: true, Show: api.ProfileShareSwitches{Projects: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	getProject := func() api.PublicProject {
		t.Helper()
		out, err := svc.GetPublic(ctx, handle)
		if err != nil || out.Projects == nil || len(*out.Projects) != 1 {
			t.Fatalf("public projects: %+v, %v", out.Projects, err)
		}
		return (*out.Projects)[0]
	}

	before := getProject()
	if before.TotalSteps != 1 || before.CompletedSteps != 0 || before.CompletedAt != nil {
		t.Fatalf("before completion: %+v", before)
	}
	// Older plans may have task completion timestamps without a persisted step timestamp.
	_, err = pool.Exec(ctx, "UPDATE plan_tasks SET done_at = $1 WHERE user_id = $2 AND step_id = $3 AND position = 2", completedAt, userID, stepID)
	if err != nil {
		t.Fatal(err)
	}
	after := getProject()
	if after.TotalSteps != 1 || after.CompletedSteps != 1 || after.CompletedAt == nil || !after.CompletedAt.Equal(completedAt) {
		t.Fatalf("after completion: %+v", after)
	}
}
