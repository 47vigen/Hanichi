package server_test

import (
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mahtifarahani/hanichi/backend/internal/api"
	"github.com/mahtifarahani/hanichi/backend/internal/config"
	"github.com/mahtifarahani/hanichi/backend/internal/db/dbtest"
	"github.com/mahtifarahani/hanichi/backend/internal/server"
)

func TestMCPRoutes(t *testing.T) {
	pool := dbtest.New(t)
	srv, err := server.New(config.Config{
		AIMasterKey: base64.StdEncoding.EncodeToString(make([]byte, 32)),
		UploadDir:   t.TempDir(), SessionTTL: time.Hour, PublicBaseURL: "https://example.test/",
	}, pool, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	c := newClient(t, srv.Handler)
	if rec, _ := c.do("GET", "/api/mcp/tokens", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous token list = %d", rec.Code)
	}
	c.register("mcp@example.com")
	rec, _ := c.json("PUT", "/api/mcp/settings", map[string]string{"mode": "agent"})
	var status api.McpStatus
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &status) != nil ||
		status.Mode != api.Agent || status.State != api.RunwayStateSetupNeeded || status.McpUrl != "https://example.test/mcp" {
		t.Fatalf("updated mode/status = %d %s", rec.Code, rec.Body)
	}
	rec, _ = c.json("POST", "/api/settings/ai/medium/test", nil)
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "awaiting_agent") {
		t.Fatalf("connection test = %d %s", rec.Code, rec.Body)
	}
	rec, _ = c.do("GET", "/api/mcp/jobs", "", nil)
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("agent jobs = %d %s", rec.Code, rec.Body)
	}
	rec, _ = c.json("POST", "/api/mcp/tokens", api.McpTokenCreate{Name: "Claude", Scopes: []api.McpScope{api.McpScopeRead}})
	var created api.McpTokenCreated
	if rec.Code != http.StatusCreated || json.Unmarshal(rec.Body.Bytes(), &created) != nil || !strings.HasPrefix(created.Secret, "hcp_") {
		t.Fatalf("token creation = %d", rec.Code)
	}

	send := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+created.Secret)
		rec := httptest.NewRecorder()
		srv.Handler.ServeHTTP(rec, req)
		return rec
	}
	if rec := send(); rec.Code != http.StatusOK {
		t.Fatalf("MCP route = %d %s", rec.Code, rec.Body)
	}
	rec, _ = c.do("GET", "/api/mcp/tokens", "", nil)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), created.Secret) {
		t.Fatalf("token listing = %d", rec.Code)
	}
	rec, _ = c.do("DELETE", "/api/mcp/tokens/"+created.Token.Id.String(), "", nil)
	if rec.Code != http.StatusNoContent || send().Code != http.StatusUnauthorized {
		t.Fatalf("token revoke = %d", rec.Code)
	}
}
