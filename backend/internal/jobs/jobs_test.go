package jobs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/sqlc"
	"github.com/mahtifarahani/hanichishi/backend/internal/filestore"
	"github.com/mahtifarahani/hanichishi/backend/internal/ingest"
	"github.com/mahtifarahani/hanichishi/backend/internal/netguard"
)

var discard = slog.New(slog.DiscardHandler)

type env struct {
	t       *testing.T
	pool    *pgxpool.Pool
	q       *sqlc.Queries
	user    uuid.UUID
	project uuid.UUID
	dir     string
	worker  *IngestWorker
}

func newEnv(t *testing.T, client *http.Client) *env {
	t.Helper()
	pool := dbtest.New(t)
	q := sqlc.New(pool)
	user := dbtest.User(t, q, "u@example.com")
	p, err := q.CreateProject(context.Background(), sqlc.CreateProjectParams{UserID: user, Title: "t", Goal: "g"})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if client == nil {
		client = netguard.NewClient(netguard.Policy{})
	}
	return &env{t: t, pool: pool, q: q, user: user, project: p.ID, dir: dir, worker: &IngestWorker{
		Pool: pool, Queries: q, Log: discard, Uploads: filestore.Store{Dir: dir},
		Crawler: ingest.NewCrawler(client, ingest.CrawlConfig{Delay: -1, MaxPages: 10}, discard),
	}}
}

func (e *env) source(arg sqlc.CreateSourceParams) uuid.UUID {
	e.t.Helper()
	arg.ProjectID, arg.UserID = e.project, e.user
	id, err := e.q.CreateSource(context.Background(), arg)
	if err != nil {
		e.t.Fatal(err)
	}
	return id
}

func (e *env) run(id uuid.UUID) error {
	job := &river.Job[IngestArgs]{JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 3}, Args: IngestArgs{SourceID: id, UserID: e.user}}
	return e.worker.Work(context.Background(), job)
}

type state struct {
	status, errMsg, progress string
	docs, chunks             int
}

func (e *env) state(id uuid.UUID) state {
	e.t.Helper()
	var s state
	var errMsg, progress *string
	err := e.pool.QueryRow(context.Background(), `SELECT status, error, progress,
		(SELECT count(*) FROM documents WHERE source_id = s.id), (SELECT count(*) FROM chunks c JOIN documents d ON d.id = c.document_id WHERE d.source_id = s.id)
		FROM sources s WHERE id = $1`, id).Scan(&s.status, &errMsg, &progress, &s.docs, &s.chunks)
	if err != nil {
		e.t.Fatal(err)
	}
	if errMsg != nil {
		s.errMsg = *errMsg
	}
	if progress != nil {
		s.progress = *progress
	}
	return s
}

func txt(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

func TestIngestTextIsIdempotent(t *testing.T) {
	e := newEnv(t, nil)
	var body strings.Builder
	body.WriteString("# فصل ۲\n\n## useQuery\n\n")
	for i := 0; i < 400; i++ {
		fmt.Fprintf(&body, "کلمه%d ", i)
	}
	body.WriteString("\n\n## useMutation\n\nمتن کوتاه.\n")
	id := e.source(sqlc.CreateSourceParams{Kind: "text", Title: "متن من", RawText: txt(body.String())})

	before := time.Now().Add(-time.Second)
	if err := e.run(id); err != nil {
		t.Fatal(err)
	}
	s := e.state(id)
	if s.status != "ready" || s.docs != 1 || s.chunks < 1 || s.errMsg != "" || s.progress != "" {
		t.Fatalf("state = %+v", s)
	}
	var lang, title string
	var updated time.Time
	_ = e.pool.QueryRow(context.Background(), "SELECT lang, title FROM documents WHERE source_id = $1", id).Scan(&lang, &title)
	_ = e.pool.QueryRow(context.Background(), "SELECT updated_at FROM projects WHERE id = $1", e.project).Scan(&updated)
	if lang != "fa" || title != "متن من" {
		t.Errorf("lang=%q title=%q", lang, title)
	}
	if updated.Before(before) {
		t.Error("project updated_at was not touched")
	}
	var path string
	_ = e.pool.QueryRow(context.Background(), "SELECT heading_path FROM chunks c JOIN documents d ON d.id = c.document_id WHERE d.source_id = $1 ORDER BY ord LIMIT 1", id).Scan(&path)
	if path != "فصل ۲ › useQuery" {
		t.Errorf("first heading path = %q", path)
	}

	// Run again (a retry): previous documents are replaced, not duplicated.
	if err := e.run(id); err != nil {
		t.Fatal(err)
	}
	if again := e.state(id); again != s {
		t.Errorf("after retry %+v, want %+v", again, s)
	}

	// Empty text fails with a Persian message and keeps nothing.
	_, _ = e.pool.Exec(context.Background(), "UPDATE sources SET raw_text = '   ' WHERE id = $1", id)
	if err := e.run(id); err != nil {
		t.Fatal(err)
	}
	if f := e.state(id); f.status != "failed" || f.errMsg != ingest.UserMessage(ingest.ErrNoContent) || f.docs != 1 {
		// A failed re-run leaves earlier documents; only a successful run replaces them.
		t.Errorf("failed state = %+v", f)
	}
}

func site(t *testing.T) *httptest.Server {
	t.Helper()
	pg := func(title string, links ...string) string {
		var a strings.Builder
		for _, l := range links {
			fmt.Fprintf(&a, `<a href="%s">x</a> `, l)
		}
		p := strings.Repeat("A paragraph that explains the topic in some detail for the reader. ", 4)
		return fmt.Sprintf(`<html><head><title>%[1]s</title></head><body><nav>%[2]s</nav><article><h1>%[1]s</h1><p>%[3]s</p><h2>Part</h2><p>%[3]s</p></article></body></html>`, title, a.String(), p)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/docs/a", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, pg("Page A", "/docs/b", "/docs/c"))
	})
	mux.HandleFunc("/docs/b", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, pg("Page B"))
	})
	mux.HandleFunc("/docs/c", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = io.WriteString(w, pg("Page C"))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestIngestURL(t *testing.T) {
	srv := site(t)
	e := newEnv(t, srv.Client())
	id := e.source(sqlc.CreateSourceParams{Kind: "url", Title: "docs", Url: txt(srv.URL + "/docs/a"), Crawl: true})
	if err := e.run(id); err != nil {
		t.Fatal(err)
	}
	if s := e.state(id); s.status != "ready" || s.docs != 3 || s.chunks < 3 || s.progress != "" {
		t.Fatalf("state = %+v", s)
	}
	rows, _ := e.pool.Query(context.Background(), "SELECT title, position FROM documents WHERE source_id = $1 ORDER BY position", id)
	var got []string
	for rows.Next() {
		var title string
		var pos int
		_ = rows.Scan(&title, &pos)
		got = append(got, fmt.Sprintf("%d:%s", pos, title))
	}
	if strings.Join(got, ",") != "0:Page A,1:Page B,2:Page C" {
		t.Errorf("documents = %v", got)
	}
	var path string
	_ = e.pool.QueryRow(context.Background(), "SELECT heading_path FROM chunks c JOIN documents d ON d.id = c.document_id WHERE d.title = 'Page B' ORDER BY ord LIMIT 1").Scan(&path)
	if !strings.HasPrefix(path, "Page B") {
		t.Errorf("chunk path = %q", path)
	}

	// crawl=false reads only the start page.
	one := e.source(sqlc.CreateSourceParams{Kind: "url", Title: "one", Url: txt(srv.URL + "/docs/a"), Crawl: false})
	if err := e.run(one); err != nil {
		t.Fatal(err)
	}
	if s := e.state(one); s.status != "ready" || s.docs != 1 {
		t.Errorf("single page state = %+v", s)
	}
}

func TestIngestFailuresAreRecordedInPersian(t *testing.T) {
	srv := site(t)
	e := newEnv(t, srv.Client())
	missing := e.source(sqlc.CreateSourceParams{Kind: "url", Title: "x", Url: txt(srv.URL + "/nope"), Crawl: true})
	if err := e.run(missing); err != nil {
		t.Fatalf("a dead page is not a job error: %v", err)
	}
	if s := e.state(missing); s.status != "failed" || s.errMsg != "سایت صفحه را برنگرداند (کد ۴۰۴)." {
		t.Errorf("state = %+v", s)
	}

	// The real guarded client refuses loopback and private targets.
	guarded := newEnv(t, nil)
	for _, target := range []string{srv.URL + "/docs/a", "http://127.0.0.1/", "http://10.0.0.1/", "http://169.254.169.254/latest/meta-data/", "http://[::1]/"} {
		id := guarded.source(sqlc.CreateSourceParams{Kind: "url", Title: "ssrf", Url: txt(target), Crawl: true})
		if err := guarded.run(id); err != nil {
			t.Fatal(err)
		}
		s := guarded.state(id)
		if s.status != "failed" || s.errMsg != ingest.UserMessage(netguard.ErrBlocked) || s.docs != 0 {
			t.Errorf("%s: state = %+v", target, s)
		}
	}

	// Garbage stored in the row must not crash the worker.
	bad := e.source(sqlc.CreateSourceParams{Kind: "url", Title: "bad", Url: txt("file:///etc/passwd"), Crawl: true})
	if err := e.run(bad); err != nil {
		t.Fatal(err)
	}
	if s := e.state(bad); s.status != "failed" || s.errMsg != ingest.UserMessage(ingest.ErrBadURL) {
		t.Errorf("state = %+v", s)
	}
	escape := e.source(sqlc.CreateSourceParams{Kind: "pdf", Title: "esc", FilePath: txt("../../etc/passwd")})
	if err := e.run(escape); err != nil {
		t.Fatal(err)
	}
	if s := e.state(escape); s.status != "failed" {
		t.Errorf("path escape state = %+v", s)
	}
}

func TestIngestSourceDeletedMeanwhile(t *testing.T) {
	e := newEnv(t, nil)
	// A job for a source that no longer exists completes quietly.
	if err := e.run(uuid.New()); err != nil {
		t.Errorf("unknown source: %v", err)
	}
	// Someone else's source id is just as unknown.
	other := dbtest.User(t, e.q, "other@example.com")
	id := e.source(sqlc.CreateSourceParams{Kind: "text", Title: "t", RawText: txt("hello world")})
	job := &river.Job[IngestArgs]{JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 3}, Args: IngestArgs{SourceID: id, UserID: other}}
	if err := e.worker.Work(context.Background(), job); err != nil {
		t.Fatal(err)
	}
	if s := e.state(id); s.status != "queued" {
		t.Errorf("another user's job touched the source: %+v", s)
	}
}

func havePoppler(t *testing.T) {
	t.Helper()
	for _, b := range []string{"pdfinfo", "pdftotext"} {
		if _, err := exec.LookPath(b); err != nil {
			t.Skipf("%s not installed", b)
		}
	}
}

func miniPDF(pages []string) []byte {
	var sb strings.Builder
	var offsets []int
	obj := func(s string) {
		offsets = append(offsets, sb.Len())
		fmt.Fprintf(&sb, "%d 0 obj\n%s\nendobj\n", len(offsets), s)
	}
	sb.WriteString("%PDF-1.4\n")
	obj("<< /Type /Catalog /Pages 2 0 R >>")
	kids := make([]string, len(pages))
	for i := range pages {
		kids[i] = fmt.Sprintf("%d 0 R", 4+2*i)
	}
	obj(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(pages)))
	obj("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	for i, text := range pages {
		obj(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents %d 0 R /Resources << /Font << /F1 3 0 R >> >> >>", 5+2*i))
		stream := fmt.Sprintf("BT /F1 12 Tf 72 700 Td (%s) Tj ET", text)
		obj(fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream))
	}
	xref := sb.Len()
	fmt.Fprintf(&sb, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, o := range offsets {
		fmt.Fprintf(&sb, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&sb, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return []byte(sb.String())
}

func TestIngestPDF(t *testing.T) {
	havePoppler(t)
	e := newEnv(t, nil)
	save := func(data []byte) string {
		rel, err := e.worker.Uploads.SavePDF(e.user, strings.NewReader(string(data)))
		if err != nil {
			t.Fatal(err)
		}
		return rel
	}
	pages := make([]string, 12)
	for i := range pages {
		pages[i] = fmt.Sprintf("Page number %d has some readable English text for extraction", i+1)
	}
	id := e.source(sqlc.CreateSourceParams{Kind: "pdf", Title: "book", FilePath: txt(save(miniPDF(pages)))})
	if err := e.run(id); err != nil {
		t.Fatal(err)
	}
	if s := e.state(id); s.status != "ready" || s.docs != 2 || s.chunks != 2 || s.progress != "" {
		t.Fatalf("state = %+v", s)
	}
	var title string
	_ = e.pool.QueryRow(context.Background(), "SELECT title FROM documents WHERE source_id = $1 AND position = 1", id).Scan(&title)
	if title != ingest.RangeTitle(ingest.PageRange{First: 11, Last: 12}) {
		t.Errorf("second document title = %q", title)
	}

	scanned := e.source(sqlc.CreateSourceParams{Kind: "pdf", Title: "scan", FilePath: txt(save(miniPDF([]string{"", ""})))})
	if err := e.run(scanned); err != nil {
		t.Fatal(err)
	}
	if s := e.state(scanned); s.status != "failed" || s.errMsg != ingest.UserMessage(ingest.ErrScannedPDF) {
		t.Errorf("scanned state = %+v", s)
	}

	gone := e.source(sqlc.CreateSourceParams{Kind: "pdf", Title: "gone", FilePath: txt("nobody/missing.pdf")})
	if err := e.run(gone); err != nil {
		t.Fatal(err)
	}
	if s := e.state(gone); s.status != "failed" {
		t.Errorf("missing file state = %+v", s)
	}
	if err := os.RemoveAll(filepath.Join(e.dir, e.user.String())); err != nil {
		t.Fatal(err)
	}
}

// --- title job ---

type fakeAI struct {
	text string
	err  error
	got  struct {
		tier ai.Tier
		req  ai.Request
	}
	calls int
}

func (f *fakeAI) Complete(_ context.Context, _ uuid.UUID, t ai.Tier, req ai.Request) (ai.Response, error) {
	f.calls++
	f.got.tier, f.got.req = t, req
	return ai.Response{Text: f.text}, f.err
}

func TestTitleWorker(t *testing.T) {
	e := newEnv(t, nil)
	run := func(f *fakeAI) error {
		w := &TitleWorker{Queries: e.q, AI: f, Log: discard}
		return w.Work(context.Background(), &river.Job[TitleArgs]{JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 2}, Args: TitleArgs{ProjectID: e.project, UserID: e.user}})
	}
	title := func() string {
		var s string
		_ = e.pool.QueryRow(context.Background(), "SELECT title FROM projects WHERE id = $1", e.project).Scan(&s)
		return s
	}

	f := &fakeAI{text: "«یادگیری TanStack Query».\nتوضیح اضافه"}
	if err := run(f); err != nil {
		t.Fatal(err)
	}
	if title() != "یادگیری TanStack Query" || f.got.tier != ai.Weak || f.got.req.User != "g" {
		t.Errorf("title=%q tier=%v req=%+v", title(), f.got.tier, f.got.req)
	}

	// Silent keep on every AI problem.
	for name, err := range map[string]error{
		"not configured": ai.ErrNotConfigured, "quota": ai.ErrQuotaExceeded,
		"provider": &ai.Failure{Kind: ai.FailRateLimited, Message: "x"}, "wrapped": fmt.Errorf("w: %w", ai.ErrQuotaExceeded),
	} {
		if _, derr := e.pool.Exec(context.Background(), "UPDATE projects SET title = 'derived', title_generated = true WHERE id = $1", e.project); derr != nil {
			t.Fatal(derr)
		}
		if got := run(&fakeAI{err: err}); got != nil || title() != "derived" {
			t.Errorf("%s: err=%v title=%q", name, got, title())
		}
	}
	// Unexpected errors are returned so River retries.
	if err := run(&fakeAI{err: errors.New("db down")}); err == nil {
		t.Error("infrastructure errors must be returned")
	}

	// A title the user set is never replaced, and the AI is not even asked.
	_, _ = e.pool.Exec(context.Background(), "UPDATE projects SET title = 'mine', title_generated = false WHERE id = $1", e.project)
	f = &fakeAI{text: "AI title"}
	if err := run(f); err != nil || title() != "mine" || f.calls != 0 {
		t.Errorf("err=%v title=%q calls=%d", err, title(), f.calls)
	}
	// The user renaming while the AI call is in flight also wins (guarded UPDATE).
	_, _ = e.pool.Exec(context.Background(), "UPDATE projects SET title = 'derived', title_generated = true WHERE id = $1", e.project)
	racing := &racingAI{fakeAI: fakeAI{text: "AI title"}, rename: func() {
		_, _ = e.pool.Exec(context.Background(), "UPDATE projects SET title = 'mine', title_generated = false WHERE id = $1", e.project)
	}}
	w := &TitleWorker{Queries: e.q, AI: racing, Log: discard}
	if err := w.Work(context.Background(), &river.Job[TitleArgs]{JobRow: &rivertype.JobRow{}, Args: TitleArgs{ProjectID: e.project, UserID: e.user}}); err != nil || title() != "mine" {
		t.Errorf("race: err=%v title=%q", err, title())
	}
	// A deleted project is a no-op.
	if _, err := e.q.DeleteProject(context.Background(), sqlc.DeleteProjectParams{ID: e.project, UserID: e.user}); err != nil {
		t.Fatal(err)
	}
	if err := run(&fakeAI{text: "x y"}); err != nil {
		t.Errorf("deleted project: %v", err)
	}
}

type racingAI struct {
	fakeAI
	rename func()
}

func (r *racingAI) Complete(ctx context.Context, u uuid.UUID, t ai.Tier, req ai.Request) (ai.Response, error) {
	r.rename()
	return r.fakeAI.Complete(ctx, u, t, req)
}

func TestCleanTitle(t *testing.T) {
	tests := []struct{ in, want string }{
		{"یادگیری انگلیسی", "یادگیری انگلیسی"},
		{"  «یادگیری React»  ", "یادگیری React"},
		{`"Learning Go."`, "Learning Go"},
		{"عنوان: یادگیری بک‌اند.", "یادگیری بک‌اند"},
		{"Title: Docker", "Docker"},
		{"یک دو سه چهار پنج شش هفت هشت", "یک دو سه چهار پنج شش"},
		{"\n\nخط اول\nخط دوم", "خط اول"},
		{"**یادگیری Go**", "یادگیری Go"},
		{"", ""},
		{"  \n ", ""},
		{"«»", ""},
		{"x", ""},
		{strings.Repeat("ب", 100), strings.Repeat("ب", 60)},
	}
	for _, tt := range tests {
		if got := CleanTitle(tt.in); got != tt.want {
			t.Errorf("CleanTitle(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
