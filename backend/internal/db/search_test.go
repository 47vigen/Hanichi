package db_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/mahtifarahani/hanichishi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
)

type seeded struct{ project, document uuid.UUID }

// seed stores one project with one document holding the given chunks (heading path, content).
func seed(t *testing.T, q *sqlc.Queries, user uuid.UUID, chunks [][2]string) seeded {
	t.Helper()
	ctx := context.Background()
	p, err := q.CreateProject(ctx, sqlc.CreateProjectParams{UserID: user, Title: "t", Goal: "g"})
	if err != nil {
		t.Fatal(err)
	}
	src, err := q.CreateSource(ctx, sqlc.CreateSourceParams{ProjectID: p.ID, UserID: user, Kind: "text", Title: "s",
		RawText: pgtype.Text{String: "x", Valid: true}})
	if err != nil {
		t.Fatal(err)
	}
	doc, err := q.InsertDocument(ctx, sqlc.InsertDocumentParams{SourceID: src, ProjectID: p.ID, UserID: user, Title: "Doc", Content: "x", CharCount: 1})
	if err != nil {
		t.Fatal(err)
	}
	rows := make([]sqlc.InsertChunksParams, len(chunks))
	for i, c := range chunks {
		rows[i] = sqlc.InsertChunksParams{DocumentID: doc, ProjectID: p.ID, UserID: user, Ord: int32(i), HeadingPath: c[0], Content: c[1]}
	}
	if _, err := q.InsertChunks(ctx, rows); err != nil {
		t.Fatal(err)
	}
	return seeded{project: p.ID, document: doc}
}

func TestSearchChunks(t *testing.T) {
	ctx := context.Background()
	pool := dbtest.New(t)
	q := sqlc.New(pool)
	alice := dbtest.User(t, q, "alice@example.com")
	bob := dbtest.User(t, q, "bob@example.com")

	a := seed(t, q, alice, [][2]string{
		{"فصل ۲ › useQuery", "useQuery fetches data and caches it. The query key identifies the cache entry; useQuery returns status and data."},
		{"فصل ۲ › useMutation", "useMutation changes data on the server and invalidates queries afterwards."},
		{"مقدمه", "در این بخش با مفهوم کش و درخواست‌های ناهمگام آشنا می‌شویم و کاربرد کتابخانه را می‌بینیم."},
		{"Other", "Nothing relevant lives here, only unrelated words."},
	})
	// The same words in another user's project must never show up.
	b := seed(t, q, bob, [][2]string{{"Bob", "useQuery is also my favourite hook, bobsecret."}})
	// And another project of the same user is a different search space.
	a2 := seed(t, q, alice, [][2]string{{"Elsewhere", "useQuery appears in another project too."}})

	search := func(user, project uuid.UUID, query string) []sqlc.SearchChunksRow {
		t.Helper()
		rows, err := q.SearchChunks(ctx, sqlc.SearchChunksParams{UserID: user, ProjectID: project, Query: query, MaxResults: 10})
		if err != nil {
			t.Fatalf("search %q: %v", query, err)
		}
		return rows
	}

	rows := search(alice, a.project, "usequery")
	if len(rows) != 1 || rows[0].HeadingPath != "فصل ۲ › useQuery" || rows[0].DocumentTitle != "Doc" || rows[0].DocumentID != a.document {
		t.Fatalf("usequery: %+v", rows)
	}
	if rows[0].Rank <= 0 {
		t.Errorf("rank = %v", rows[0].Rank)
	}

	// The heading path is searchable too: "useMutation" is in the path and the content.
	if rows := search(alice, a.project, "useMutation"); len(rows) != 1 || rows[0].HeadingPath != "فصل ۲ › useMutation" {
		t.Errorf("useMutation: %+v", rows)
	}
	// Persian words, and websearch operators: phrase, OR, exclusion.
	if rows := search(alice, a.project, "کش"); len(rows) != 1 || rows[0].HeadingPath != "مقدمه" {
		t.Errorf("persian: %+v", rows)
	}
	if rows := search(alice, a.project, `"query key"`); len(rows) != 1 {
		t.Errorf("phrase: %+v", rows)
	}
	if rows := search(alice, a.project, "usequery OR usemutation"); len(rows) != 2 {
		t.Errorf("or: %+v", rows)
	}
	if rows := search(alice, a.project, "data -usemutation"); len(rows) != 1 || rows[0].HeadingPath != "فصل ۲ › useQuery" {
		t.Errorf("exclude: %+v", rows)
	}
	// Ranking: the chunk that mentions the term more often comes first.
	if rows := search(alice, a.project, "data"); len(rows) != 2 || rows[0].HeadingPath != "فصل ۲ › useQuery" {
		t.Errorf("rank order: %+v", rows)
	}
	// Limit, empty query, no match.
	if rows, _ := q.SearchChunks(ctx, sqlc.SearchChunksParams{UserID: alice, ProjectID: a.project, Query: "data", MaxResults: 1}); len(rows) != 1 {
		t.Errorf("limit: %d rows", len(rows))
	}
	if rows := search(alice, a.project, ""); len(rows) != 0 {
		t.Errorf("empty query: %+v", rows)
	}
	if rows := search(alice, a.project, "zzzzz"); len(rows) != 0 {
		t.Errorf("no match: %+v", rows)
	}

	// Isolation by user and by project.
	if rows := search(alice, b.project, "usequery"); len(rows) != 0 {
		t.Errorf("alice read bob's project: %+v", rows)
	}
	if rows := search(bob, a.project, "usequery"); len(rows) != 0 {
		t.Errorf("bob read alice's project: %+v", rows)
	}
	if rows := search(alice, a2.project, "usequery"); len(rows) != 1 || rows[0].HeadingPath != "Elsewhere" {
		t.Errorf("project scoping: %+v", rows)
	}
	if rows := search(bob, b.project, "bobsecret"); len(rows) != 1 {
		t.Errorf("bob own: %+v", rows)
	}

	// Deleting the project removes its sources, documents and chunks.
	if n, err := q.DeleteProject(ctx, sqlc.DeleteProjectParams{ID: a.project, UserID: alice}); err != nil || n != 1 {
		t.Fatalf("delete: n=%d err=%v", n, err)
	}
	var left int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM chunks WHERE project_id = $1", a.project).Scan(&left); err != nil || left != 0 {
		t.Errorf("chunks left after delete: %d, %v", left, err)
	}
}
