package config

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
)

// A 32-byte test master key, built at runtime so no key-like literal sits in the repo.
var goodKey = base64.StdEncoding.EncodeToString([]byte(strings.Repeat("k", 32)))

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantErr bool
		check   func(*testing.T, Config)
	}{
		{"missing master key", map[string]string{}, true, nil},
		{"short master key", map[string]string{"AI_MASTER_KEY": "c2hvcnQ="}, true, nil},
		{"bad limit", map[string]string{"AI_MASTER_KEY": goodKey, "AI_FREE_DAILY_REQUESTS_STRONG": "-1"}, true, nil},
		{"defaults", map[string]string{"AI_MASTER_KEY": goodKey}, false, func(t *testing.T, c Config) {
			if c.AI.DailyLimits[ai.Strong] != 5 || c.AI.DailyLimits[ai.Medium] != 50 || c.AI.DailyLimits[ai.Weak] != 200 {
				t.Fatalf("limits = %v", c.AI.DailyLimits)
			}
			if c.AI.Defaults[ai.Strong] != (ai.Default{}) {
				t.Fatal("unexpected default")
			}
		}},
		{"ingest defaults", map[string]string{"AI_MASTER_KEY": goodKey}, false, func(t *testing.T, c Config) {
			if c.UploadDir != "./uploads" || c.IngestMaxPages != 40 || c.IngestWorkers != 2 || c.AI.AllowPrivateBaseURL {
				t.Fatalf("got %q %d %d %v", c.UploadDir, c.IngestMaxPages, c.IngestWorkers, c.AI.AllowPrivateBaseURL)
			}
		}},
		{"ingest overrides", map[string]string{
			"AI_MASTER_KEY": goodKey, "UPLOAD_DIR": "/data/u", "INGEST_MAX_PAGES": "5", "INGEST_WORKERS": "4", "AI_ALLOW_PRIVATE_BASE_URL": "true",
		}, false, func(t *testing.T, c Config) {
			if c.UploadDir != "/data/u" || c.IngestMaxPages != 5 || c.IngestWorkers != 4 || !c.AI.AllowPrivateBaseURL {
				t.Fatalf("got %q %d %d %v", c.UploadDir, c.IngestMaxPages, c.IngestWorkers, c.AI.AllowPrivateBaseURL)
			}
		}},
		{"bad max pages", map[string]string{"AI_MASTER_KEY": goodKey, "INGEST_MAX_PAGES": "0"}, true, nil},
		{"bad workers", map[string]string{"AI_MASTER_KEY": goodKey, "INGEST_WORKERS": "x"}, true, nil},
		{"bad private flag", map[string]string{"AI_MASTER_KEY": goodKey, "AI_ALLOW_PRIVATE_BASE_URL": "maybe"}, true, nil},
		{"overrides", map[string]string{
			"AI_MASTER_KEY": goodKey, "AI_FREE_DAILY_REQUESTS_WEAK": "7",
			"DEFAULT_AI_MEDIUM_PROVIDER": "openai", "DEFAULT_AI_MEDIUM_MODEL": "m", "DEFAULT_AI_MEDIUM_API_KEY": " k ",
		}, false, func(t *testing.T, c Config) {
			if c.AI.DailyLimits[ai.Weak] != 7 {
				t.Fatalf("limits = %v", c.AI.DailyLimits)
			}
			if d := c.AI.Defaults[ai.Medium]; d.Kind != ai.OpenAI || d.Model != "m" || d.APIKey != "k" {
				t.Fatalf("default = %+v", d)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, k := range []string{"AI_MASTER_KEY", "AI_FREE_DAILY_REQUESTS_STRONG", "AI_FREE_DAILY_REQUESTS_WEAK",
				"DEFAULT_AI_MEDIUM_PROVIDER", "DEFAULT_AI_MEDIUM_MODEL", "DEFAULT_AI_MEDIUM_API_KEY",
				"UPLOAD_DIR", "INGEST_MAX_PAGES", "INGEST_WORKERS", "AI_ALLOW_PRIVATE_BASE_URL"} {
				t.Setenv(k, tt.env[k])
			}
			t.Setenv("DATABASE_URL", "postgres://x")
			c, err := Load()
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.check != nil {
				tt.check(t, c)
			}
		})
	}
}
