package server_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/config"
	"github.com/mahtifarahani/hanichishi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichishi/backend/internal/server"
)

type client struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
}

func (c *client) do(method, path, contentType string, body io.Reader) (*httptest.ResponseRecorder, map[string]any) {
	c.t.Helper()
	req := httptest.NewRequest(method, path, body)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec, out
}

func (c *client) json(method, path string, v any) (*httptest.ResponseRecorder, map[string]any) {
	c.t.Helper()
	b, _ := json.Marshal(v)
	return c.do(method, path, "application/json", bytes.NewReader(b))
}

func (c *client) register(email string) {
	c.t.Helper()
	rec, _ := c.json("POST", "/api/auth/register", map[string]string{"email": email, "password": "password-123", "name": "T"})
	if rec.Code != 201 && rec.Code != 200 {
		c.t.Fatalf("register: %d %s", rec.Code, rec.Body)
	}
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == "hn_session" {
			c.cookie = ck
		}
	}
	if c.cookie == nil {
		c.t.Fatal("no session cookie")
	}
}

func newClient(t *testing.T, h http.Handler) *client { return &client{t: t, h: h} }

func upload(t *testing.T, c *client, projectID, filename, title string, content io.Reader) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	go func() {
		if title != "" {
			_ = mw.WriteField("title", title)
		}
		fw, _ := mw.CreateFormFile("file", filename)
		_, _ = io.Copy(fw, content)
		_ = mw.Close()
		_ = pw.Close()
	}()
	return c.do("POST", "/api/projects/"+projectID+"/sources/pdf", mw.FormDataContentType(), pr)
}

func files(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	_ = filepath.Walk(dir, func(p string, info os.FileInfo, _ error) error {
		if info != nil && !info.IsDir() {
			out = append(out, p)
		}
		return nil
	})
	return out
}

func TestProjectsAPI(t *testing.T) {
	pool := dbtest.New(t)
	uploadDir := t.TempDir()
	key := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))
	srv, err := server.New(config.Config{
		AIMasterKey: key, CookieSecure: false, UploadDir: uploadDir, SessionTTL: 3600e9,
		AI: ai.Config{Defaults: map[ai.Tier]ai.Default{}, DailyLimits: map[ai.Tier]int{}},
	}, pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	anon := newClient(t, srv.Handler)
	alice := newClient(t, srv.Handler)
	alice.register("alice@example.com")
	bob := newClient(t, srv.Handler)
	bob.register("bob@example.com")

	// Signed-out users get 401 everywhere.
	for _, r := range [][2]string{
		{"GET", "/api/projects"}, {"GET", "/api/projects/0b0f7c1e-3f7e-4f64-9a53-0c7d4f3d6a11"},
		{"GET", "/api/projects/0b0f7c1e-3f7e-4f64-9a53-0c7d4f3d6a11/documents"},
		{"GET", "/api/documents/0b0f7c1e-3f7e-4f64-9a53-0c7d4f3d6a11"},
		{"DELETE", "/api/projects/0b0f7c1e-3f7e-4f64-9a53-0c7d4f3d6a11"},
	} {
		if rec, _ := anon.do(r[0], r[1], "", nil); rec.Code != 401 {
			t.Errorf("%s %s signed out = %d", r[0], r[1], rec.Code)
		}
	}
	if rec, _ := anon.json("POST", "/api/projects", map[string]string{"goal": "x"}); rec.Code != 401 {
		t.Errorf("create signed out = %d", rec.Code)
	}
	if rec, _ := upload(t, anon, "0b0f7c1e-3f7e-4f64-9a53-0c7d4f3d6a11", "a.pdf", "", strings.NewReader("%PDF-1.4")); rec.Code != 401 {
		t.Errorf("upload signed out = %d", rec.Code)
	}

	// Create from a URL goal: a crawled url source appears, the title is derived.
	rec, p := alice.json("POST", "/api/projects", map[string]string{"goal": "https://tanstack.com/query/latest"})
	if rec.Code != 201 {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	pid := p["id"].(string)
	if p["title"] != "tanstack.com/query" || p["status"] != "draft" || p["sourceCount"] != float64(1) {
		t.Errorf("project = %v", p)
	}
	src := p["sources"].([]any)[0].(map[string]any)
	if src["kind"] != "url" || src["status"] != "queued" || src["url"] != "https://tanstack.com/query/latest" || src["error"] != nil {
		t.Errorf("source = %v", src)
	}

	// Free-text goal: no source.
	rec, p2 := alice.json("POST", "/api/projects", map[string]string{"goal": "  انگلیسی  "})
	if rec.Code != 201 || p2["title"] != "انگلیسی" || len(p2["sources"].([]any)) != 0 {
		t.Errorf("text goal: %d %v", rec.Code, p2)
	}
	if rec, _ := alice.json("POST", "/api/projects", map[string]string{"goal": "   "}); rec.Code != 400 {
		t.Errorf("blank goal = %d", rec.Code)
	}
	if rec, _ := alice.json("POST", "/api/projects", map[string]string{}); rec.Code != 400 {
		t.Errorf("missing goal = %d", rec.Code)
	}

	// Listing: newest first, with counts; Bob sees nothing.
	rec, _ = alice.do("GET", "/api/projects", "", nil)
	var list []map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &list)
	if len(list) != 2 || list[0]["id"] != p2["id"] || list[1]["sourceCount"] != float64(1) || list[1]["documentCount"] != float64(0) {
		t.Errorf("list = %v", list)
	}
	rec, _ = bob.do("GET", "/api/projects", "", nil)
	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("bob's list = %s", rec.Body)
	}

	// Other users' ids are 404 everywhere.
	for _, r := range [][2]string{
		{"GET", "/api/projects/" + pid}, {"DELETE", "/api/projects/" + pid},
		{"GET", "/api/projects/" + pid + "/documents"},
		{"DELETE", "/api/projects/" + pid + "/sources/" + src["id"].(string)},
		{"POST", "/api/projects/" + pid + "/sources/" + src["id"].(string) + "/retry"},
	} {
		if rec, _ := bob.do(r[0], r[1], "", nil); rec.Code != 404 {
			t.Errorf("bob %s %s = %d, want 404", r[0], r[1], rec.Code)
		}
	}
	if rec, _ := bob.json("PATCH", "/api/projects/"+pid, map[string]string{"title": "mine now"}); rec.Code != 404 {
		t.Errorf("bob patch = %d", rec.Code)
	}
	if rec, _ := bob.json("POST", "/api/projects/"+pid+"/sources", map[string]string{"kind": "text", "text": "hi"}); rec.Code != 404 {
		t.Errorf("bob add source = %d", rec.Code)
	}
	if rec, _ := upload(t, bob, pid, "a.pdf", "", strings.NewReader("%PDF-1.4 x")); rec.Code != 404 {
		t.Errorf("bob upload = %d", rec.Code)
	}
	if got := files(t, uploadDir); len(got) != 0 {
		t.Errorf("rejected upload left files: %v", got)
	}
	if rec, _ := alice.do("GET", "/api/projects/0b0f7c1e-3f7e-4f64-9a53-0c7d4f3d6a11", "", nil); rec.Code != 404 {
		t.Errorf("unknown id = %d", rec.Code)
	}
	if rec, _ := alice.do("GET", "/api/projects/not-a-uuid", "", nil); rec.Code != 400 {
		t.Errorf("bad id = %d", rec.Code)
	}

	// PATCH: renaming stops the background title job from overwriting it.
	rec, got := alice.json("PATCH", "/api/projects/"+pid, map[string]string{"title": "  عنوان من  "})
	if rec.Code != 200 || got["title"] != "عنوان من" {
		t.Errorf("patch: %d %v", rec.Code, got)
	}
	var titleGenerated bool
	_ = pool.QueryRow(context.Background(), "SELECT title_generated FROM projects WHERE id = $1", pid).Scan(&titleGenerated)
	if titleGenerated {
		t.Error("title_generated should be false after a manual rename")
	}
	if rec, _ := alice.json("PATCH", "/api/projects/"+pid, map[string]string{"title": "  "}); rec.Code != 400 {
		t.Errorf("blank title = %d", rec.Code)
	}
	if rec, got := alice.json("PATCH", "/api/projects/"+pid, map[string]string{"goal": "هدف جدید"}); rec.Code != 200 || got["goal"] != "هدف جدید" || got["title"] != "عنوان من" {
		t.Errorf("patch goal: %d %v", rec.Code, got)
	}

	// Sources: validation.
	add := func(body map[string]any) (*httptest.ResponseRecorder, map[string]any) {
		return alice.json("POST", "/api/projects/"+pid+"/sources", body)
	}
	for name, body := range map[string]map[string]any{
		"url missing":    {"kind": "url"},
		"url not http":   {"kind": "url", "url": "ftp://example.com/x"},
		"url garbage":    {"kind": "url", "url": "not a url"},
		"url with creds": {"kind": "url", "url": "https://u:p@example.com/"},
		"text missing":   {"kind": "text"},
		"text blank":     {"kind": "text", "text": "  \n "},
		"bad kind":       {"kind": "pdf"},
	} {
		if rec, _ := add(body); rec.Code != 400 {
			t.Errorf("%s = %d, want 400 (%s)", name, rec.Code, rec.Body)
		}
	}
	rec, s1 := add(map[string]any{"kind": "url", "url": "https://example.com/docs/intro/", "crawl": false})
	if rec.Code != 201 || s1["title"] != "example.com/docs/intro" || s1["status"] != "queued" {
		t.Errorf("add url: %d %v", rec.Code, s1)
	}
	rec, s2 := add(map[string]any{"kind": "text", "text": "\nعنوان متن\nبدنه"})
	if rec.Code != 201 || s2["title"] != "عنوان متن" || s2["kind"] != "text" || s2["url"] != nil {
		t.Errorf("add text: %d %v", rec.Code, s2)
	}
	var crawl bool
	_ = pool.QueryRow(context.Background(), "SELECT crawl FROM sources WHERE id = $1", s1["id"]).Scan(&crawl)
	if crawl {
		t.Error("crawl=false was not stored")
	}
	_, s3 := add(map[string]any{"kind": "url", "url": "https://example.com/other"})
	_ = pool.QueryRow(context.Background(), "SELECT crawl FROM sources WHERE id = $1", s3["id"]).Scan(&crawl)
	if !crawl {
		t.Error("crawl defaults to true")
	}

	// Retry is only for failed sources.
	if rec, got := alice.do("POST", "/api/projects/"+pid+"/sources/"+s1["id"].(string)+"/retry", "", nil); rec.Code != 409 {
		t.Errorf("retry queued = %d %v", rec.Code, got)
	}
	_, _ = pool.Exec(context.Background(), "UPDATE sources SET status='failed', error='x' WHERE id = $1", s1["id"])
	rec, re := alice.do("POST", "/api/projects/"+pid+"/sources/"+s1["id"].(string)+"/retry", "", nil)
	if rec.Code != 200 || re["status"] != "queued" || re["error"] != nil {
		t.Errorf("retry failed: %d %v", rec.Code, re)
	}
	var jobsQueued int
	_ = pool.QueryRow(context.Background(), "SELECT count(*) FROM river_job WHERE kind = 'ingest_source' AND args->>'source_id' = $1", s1["id"]).Scan(&jobsQueued)
	if jobsQueued != 2 {
		t.Errorf("ingest jobs for retried source = %d, want 2", jobsQueued)
	}
	var titleJobs int
	_ = pool.QueryRow(context.Background(), "SELECT count(*) FROM river_job WHERE kind = 'title_project'").Scan(&titleJobs)
	if titleJobs != 2 {
		t.Errorf("title jobs = %d, want 2", titleJobs)
	}

	// PDF upload: wrong type, missing file, success, then cleanup.
	if rec, _ := upload(t, alice, pid, "a.pdf", "", strings.NewReader("<html>not a pdf</html>")); rec.Code != 400 {
		t.Errorf("non-pdf = %d %s", rec.Code, rec.Body)
	}
	if rec, _ := alice.do("POST", "/api/projects/"+pid+"/sources/pdf", "multipart/form-data; boundary=x", strings.NewReader("--x--\r\n")); rec.Code != 400 {
		t.Errorf("no file part = %d %s", rec.Code, rec.Body)
	}
	if got := files(t, uploadDir); len(got) != 0 {
		t.Errorf("rejected uploads left files: %v", got)
	}
	rec, pdf := upload(t, alice, pid, "Some Book.pdf", "", strings.NewReader("%PDF-1.4\nbody"))
	if rec.Code != 201 || pdf["kind"] != "pdf" || pdf["title"] != "Some Book" || pdf["url"] != nil {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body)
	}
	rec, pdf2 := upload(t, alice, pid, "x.pdf", "عنوان دلخواه", strings.NewReader("%PDF-1.4\nbody2"))
	if rec.Code != 201 || pdf2["title"] != "عنوان دلخواه" {
		t.Fatalf("upload with title: %d %s", rec.Code, rec.Body)
	}
	stored := files(t, uploadDir)
	if len(stored) != 2 || !strings.Contains(stored[0], "/") {
		t.Fatalf("stored = %v", stored)
	}
	var rel string
	_ = pool.QueryRow(context.Background(), "SELECT file_path FROM sources WHERE id = $1", pdf["id"]).Scan(&rel)
	if filepath.IsAbs(rel) || !strings.HasSuffix(rel, ".pdf") {
		t.Errorf("file_path = %q must be relative", rel)
	}

	// Over the size limit: streamed to disk, stopped at 50 MB, nothing left behind.
	big := io.MultiReader(strings.NewReader("%PDF-1.4\n"), io.LimitReader(zeros{}, 51<<20))
	if rec, got := upload(t, alice, pid, "big.pdf", "", big); rec.Code != 413 || got["code"] != "file_too_large" {
		t.Errorf("big upload = %d %s", rec.Code, rec.Body)
	}
	if got := files(t, uploadDir); len(got) != 2 {
		t.Errorf("oversized upload left files: %v", got)
	}

	// Deleting a source removes its file; deleting the project removes the rest.
	if rec, _ := alice.do("DELETE", "/api/projects/"+pid+"/sources/"+pdf["id"].(string), "", nil); rec.Code != 204 {
		t.Errorf("delete source = %d", rec.Code)
	}
	if got := files(t, uploadDir); len(got) != 1 {
		t.Errorf("files after source delete: %v", got)
	}
	if rec, _ := alice.do("DELETE", "/api/projects/"+pid+"/sources/"+pdf["id"].(string), "", nil); rec.Code != 404 {
		t.Errorf("delete source twice = %d", rec.Code)
	}
	if rec, _ := alice.do("DELETE", "/api/projects/"+pid, "", nil); rec.Code != 204 {
		t.Errorf("delete project = %d", rec.Code)
	}
	if got := files(t, uploadDir); len(got) != 0 {
		t.Errorf("files after project delete: %v", got)
	}
	if rec, _ := alice.do("GET", "/api/projects/"+pid, "", nil); rec.Code != 404 {
		t.Errorf("deleted project = %d", rec.Code)
	}

	// Documents: reading order is source order, then position; counts follow.
	rec, p3 := alice.json("POST", "/api/projects", map[string]string{"goal": "docs test"})
	if rec.Code != 201 {
		t.Fatal(rec.Body)
	}
	pid3 := p3["id"].(string)
	_, sa := alice.json("POST", "/api/projects/"+pid3+"/sources", map[string]any{"kind": "text", "text": "first"})
	_, sb := alice.json("POST", "/api/projects/"+pid3+"/sources", map[string]any{"kind": "text", "text": "second"})
	ctx := context.Background()
	for _, d := range []struct {
		src      any
		title    string
		position int
	}{{sb["id"], "B0", 0}, {sa["id"], "A1", 1}, {sa["id"], "A0", 0}} {
		if _, err := pool.Exec(ctx, `INSERT INTO documents (source_id, project_id, user_id, title, position, content, char_count, lang)
			SELECT s.id, s.project_id, s.user_id, $2, $3, '# '||$2||E'\n\nbody', 10, 'en' FROM sources s WHERE s.id = $1`, d.src, d.title, d.position); err != nil {
			t.Fatal(err)
		}
	}
	rec, _ = alice.do("GET", "/api/projects/"+pid3+"/documents", "", nil)
	var docs []map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &docs)
	if len(docs) != 3 || docs[0]["title"] != "A0" || docs[1]["title"] != "A1" || docs[2]["title"] != "B0" ||
		docs[0]["position"] != float64(1) || docs[2]["position"] != float64(3) || docs[0]["lang"] != "en" {
		t.Fatalf("documents = %v", docs)
	}
	if _, has := docs[0]["content"]; has {
		t.Error("document summaries must not carry content")
	}
	rec, doc := alice.do("GET", "/api/documents/"+docs[2]["id"].(string), "", nil)
	if rec.Code != 200 || doc["content"] != "# B0\n\nbody" || doc["format"] != "markdown" || doc["position"] != float64(3) {
		t.Errorf("document: %d %v", rec.Code, doc)
	}
	if rec, _ := bob.do("GET", "/api/documents/"+docs[2]["id"].(string), "", nil); rec.Code != 404 {
		t.Errorf("bob reads alice's document = %d", rec.Code)
	}
	rec, _ = alice.do("GET", "/api/projects/"+pid3, "", nil)
	var full map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &full)
	if full["documentCount"] != float64(3) || full["sourceCount"] != float64(2) {
		t.Errorf("counts = %v", full)
	}
	srcs := full["sources"].([]any)
	if srcs[0].(map[string]any)["documentCount"] != float64(2) {
		t.Errorf("source counts = %v", srcs)
	}
}

type zeros struct{}

func (zeros) Read(p []byte) (int, error) {
	clear(p)
	return len(p), nil
}
