package teams

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/db/sqlc"
)

func TestInviteRedeemsOnceConcurrently(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	q := sqlc.New(pool)
	owner := dbtest.User(t, q, "owner@example.com")
	first := dbtest.User(t, q, "first@example.com")
	second := dbtest.User(t, q, "second@example.com")
	service := NewService(pool, nil, "")
	team, err := service.Create(ctx, owner, api.TeamCreate{Name: "تیم"})
	if err != nil {
		t.Fatal(err)
	}
	invite, err := service.CreateInvite(ctx, team.Id, owner, api.TeamInviteCreate{Role: api.Member})
	if err != nil {
		t.Fatal(err)
	}
	token, ok := strings.CutPrefix(*invite.Url, "http://localhost:8088/invites/")
	if !ok {
		t.Fatalf("unexpected default base URL: %s", *invite.Url)
	}
	start := make(chan struct{})
	results := make(chan error, 2)
	for _, userID := range []uuid.UUID{first, second} {
		go func() {
			<-start
			_, err := service.AcceptInvite(ctx, userID, token)
			results <- err
		}()
	}
	close(start)
	var accepted, used int
	for range 2 {
		err := <-results
		switch {
		case err == nil:
			accepted++
		case errors.Is(err, errInviteUsed):
			used++
		default:
			t.Fatalf("unexpected redemption error: %v", err)
		}
	}
	view, err := service.Get(ctx, team.Id, owner)
	if err != nil {
		t.Fatal(err)
	}
	if accepted != 1 || used != 1 || len(view.Members) != 2 {
		t.Fatalf("accepted %d, already used %d, members %d", accepted, used, len(view.Members))
	}
}
