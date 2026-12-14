package server_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/mahtifarahani/hanichishi/backend/internal/api"
	"github.com/mahtifarahani/hanichishi/backend/internal/config"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichishi/backend/internal/server"
)

func TestAiPersonasAPI(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	srv, err := server.New(config.Config{
		AIMasterKey: base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32))),
		UploadDir:   t.TempDir(), SessionTTL: time.Hour,
	}, pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	alice, bob, anon := newClient(t, srv.Handler), newClient(t, srv.Handler), newClient(t, srv.Handler)
	alice.register("personas-alice@example.com")
	bob.register("personas-bob@example.com")
	const path = "/api/settings/ai/personas"

	do := func(c *client, method, suffix string, body any, want int, out any) {
		t.Helper()
		var rec *httptest.ResponseRecorder
		if body == nil {
			rec, _ = c.do(method, path+suffix, "", nil)
		} else {
			rec, _ = c.json(method, path+suffix, body)
		}
		if rec.Code != want {
			t.Fatalf("%s %s = %d %s, want %d", method, path+suffix, rec.Code, rec.Body, want)
		}
		if out != nil {
			if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
				t.Fatal(err)
			}
		}
	}
	selectPersona := func(c *client, id string, status int) api.AiPersonasResponse {
		t.Helper()
		var out api.AiPersonasResponse
		var response any
		if status == 200 {
			response = &out
		}
		do(c, "PUT", "/active", api.SetActivePersonaInput{PersonaId: id}, status, response)
		return out
	}

	valid := map[string]any{"name": "Coach", "tone": "friendly"}
	do(anon, "GET", "", nil, 401, nil)
	do(anon, "POST", "", valid, 401, nil)
	do(anon, "PATCH", "/strict", valid, 401, nil)
	do(anon, "DELETE", "/strict", nil, 401, nil)
	selectPersona(anon, "strict", 401)

	var list api.AiPersonasResponse
	do(alice, "GET", "", nil, 200, &list)
	if list.ActivePersonaId != "balanced" || len(list.Personas) != 5 {
		t.Fatalf("initial list = %+v", list)
	}
	for i, id := range []string{"balanced", "strict", "coder_friend", "socratic", "storyteller"} {
		p := list.Personas[i]
		if p.Id != id || !p.BuiltIn || len(p.Traits) != 3 || p.Instructions == "" {
			t.Errorf("preset %d = %+v, want %s", i, p, id)
		}
	}
	if got := selectPersona(alice, "strict", 200); got.ActivePersonaId != "strict" {
		t.Fatalf("select preset = %+v", got)
	}
	do(alice, "PATCH", "/strict", valid, 400, nil)
	do(alice, "DELETE", "/strict", nil, 400, nil)
	selectPersona(alice, "unknown", 404)

	for _, bad := range []map[string]any{
		{"name": "    ", "tone": "balanced"},
		{"name": strings.Repeat("م", 61), "tone": "balanced"},
		{"name": "Coach", "tone": "mysterious"},
		{"name": "Coach", "tone": "casual", "tagline": strings.Repeat("م", 161)},
		{"name": "Coach", "tone": "casual", "avatar": strings.Repeat("x", 33)},
		{"name": "Coach", "tone": "casual", "traits": []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"}},
		{"name": "Coach", "tone": "casual", "traits": []string{strings.Repeat("م", 41)}},
		{"name": "Coach", "tone": "casual", "instructions": strings.Repeat("م", 1501)},
	} {
		do(alice, "POST", "", bad, 400, nil)
	}
	var custom, another api.AiPersona
	do(alice, "POST", "", map[string]any{
		"name": "  مربی من  ", "tone": "concise", "traits": []string{"  کاربردی  "},
		"tagline": "کوتاه", "instructions": "مثال بزن.",
	}, 201, &custom)
	if custom.Name != "مربی من" || custom.Tone != api.Concise || custom.Avatar != "sparkles" ||
		custom.Tagline != "کوتاه" || custom.Instructions != "مثال بزن." || custom.BuiltIn ||
		!reflect.DeepEqual(custom.Traits, []string{"کاربردی"}) {
		t.Fatalf("created persona = %+v", custom)
	}
	do(alice, "POST", "", valid, 201, &another)
	if another.Traits == nil || len(another.Traits) != 0 {
		t.Fatalf("empty traits = %#v", another.Traits)
	}
	if got := selectPersona(alice, custom.Id, 200); got.ActivePersonaId != custom.Id ||
		len(got.Personas) != 7 || got.Personas[5].Id != custom.Id || got.Personas[6].Id != another.Id {
		t.Fatalf("select custom = %+v", got)
	}
	do(bob, "GET", "", nil, 200, &list)
	if list.ActivePersonaId != "balanced" || len(list.Personas) != 5 {
		t.Fatalf("other user's personas = %+v", list)
	}
	selectPersona(bob, custom.Id, 404)
	do(bob, "PATCH", "/"+custom.Id, valid, 404, nil)
	do(bob, "DELETE", "/"+custom.Id, nil, 404, nil)

	var updated api.AiPersona
	do(alice, "PATCH", "/"+custom.Id, map[string]any{
		"name": "  ویرایش  ", "tone": "friendly", "avatar": "book", "tagline": "", "traits": []string{},
	}, 200, &updated)
	if updated.Id != custom.Id || updated.Name != "ویرایش" || updated.Tone != api.Friendly ||
		updated.Avatar != "book" || updated.Tagline != "" || updated.Instructions != custom.Instructions ||
		updated.Traits == nil || len(updated.Traits) != 0 {
		t.Fatalf("updated persona = %+v", updated)
	}
	do(alice, "DELETE", "/"+another.Id, nil, 204, nil)
	do(alice, "GET", "", nil, 200, &list)
	if list.ActivePersonaId != custom.Id || len(list.Personas) != 6 {
		t.Fatalf("after deleting inactive persona = %+v", list)
	}
	do(alice, "DELETE", "/"+custom.Id, nil, 204, nil)
	do(alice, "DELETE", "/"+custom.Id, nil, 404, nil)
	do(alice, "GET", "", nil, 200, &list)
	if list.ActivePersonaId != "balanced" || len(list.Personas) != 5 {
		t.Fatalf("after deleting active persona = %+v", list)
	}

	q := sqlc.New(pool)
	u, err := q.GetUserByEmail(ctx, "personas-alice@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if active, err := q.GetActiveAIPersonaID(ctx, u.ID); err != nil || active != "balanced" {
		t.Fatalf("stored preference after delete = %q, %v", active, err)
	}
	if err := q.SetActiveAIPersonaID(ctx, sqlc.SetActiveAIPersonaIDParams{UserID: u.ID, ActivePersonaID: custom.Id}); err != nil {
		t.Fatal(err)
	}
	do(alice, "GET", "", nil, 200, &list)
	if list.ActivePersonaId != "balanced" {
		t.Fatalf("dangling active persona = %s", list.ActivePersonaId)
	}
}
