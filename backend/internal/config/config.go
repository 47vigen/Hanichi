// Package config loads runtime settings from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mahtifarahani/hanichi/backend/internal/ai"
	"github.com/mahtifarahani/hanichi/backend/internal/crypto"
)

type Config struct {
	HTTPAddr      string
	DatabaseURL   string
	CookieSecure  bool
	SessionTTL    time.Duration
	LogLevel      string
	PublicBaseURL string

	// AIMasterKey is the base64 AES-256 key that seals users' API keys.
	AIMasterKey string
	// AI holds the optional server-wide default key per tier and its daily quota.
	AI ai.Config

	// UploadDir holds private PDFs and podcast audio. API server and worker must share it.
	UploadDir string
	TTSURL    string
	// IngestMaxPages caps how many pages one URL source may read.
	IngestMaxPages int
	// IngestWorkers is how many sources the worker ingests at the same time.
	IngestWorkers     int
	LearnerJobTimeout time.Duration
}

func Load() (Config, error) {
	c := Config{
		HTTPAddr:      env("HTTP_ADDR", ":8080"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		CookieSecure:  true,
		SessionTTL:    30 * 24 * time.Hour,
		LogLevel:      env("LOG_LEVEL", "info"),
		PublicBaseURL: env("PUBLIC_BASE_URL", "http://localhost:8088"),
		UploadDir:     env("UPLOAD_DIR", "./uploads"),
		TTSURL:        env("TTS_URL", ""),
	}
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("DATABASE_URL is required")
	}
	c.AIMasterKey = os.Getenv("AI_MASTER_KEY")
	if _, err := crypto.ParseKey(c.AIMasterKey); err != nil {
		return c, err
	}
	aiCfg, err := loadAI()
	if err != nil {
		return c, err
	}
	c.AI = aiCfg
	if c.IngestMaxPages, err = envInt("INGEST_MAX_PAGES", 40, 1, 500); err != nil {
		return c, err
	}
	if c.IngestWorkers, err = envInt("INGEST_WORKERS", 2, 1, 16); err != nil {
		return c, err
	}
	minutes, err := envInt("LEARNER_AI_JOB_TIMEOUT_MINUTES", 7, 7, 15)
	if err != nil {
		return c, err
	}
	c.LearnerJobTimeout = time.Duration(minutes) * time.Minute
	if v := os.Getenv("COOKIE_SECURE"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return c, fmt.Errorf("COOKIE_SECURE: %w", err)
		}
		c.CookieSecure = b
	}
	if v := os.Getenv("SESSION_TTL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return c, fmt.Errorf("SESSION_TTL: %w", err)
		}
		c.SessionTTL = d
	}
	return c, nil
}

func envInt(key string, fallback, lo, hi int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < lo || n > hi {
		return 0, fmt.Errorf("%s must be an integer between %d and %d", key, lo, hi)
	}
	return n, nil
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// loadAI reads DEFAULT_AI_<TIER>_{PROVIDER,MODEL,API_KEY,BASE_URL} and AI_FREE_DAILY_REQUESTS_<TIER>.
func loadAI() (ai.Config, error) {
	cfg := ai.Config{Defaults: map[ai.Tier]ai.Default{}, DailyLimits: map[ai.Tier]int{}}
	for _, t := range ai.Tiers {
		name := strings.ToUpper(string(t))
		cfg.Defaults[t] = ai.Default{
			Kind:    ai.Kind(strings.TrimSpace(os.Getenv("DEFAULT_AI_" + name + "_PROVIDER"))),
			Model:   strings.TrimSpace(os.Getenv("DEFAULT_AI_" + name + "_MODEL")),
			APIKey:  strings.TrimSpace(os.Getenv("DEFAULT_AI_" + name + "_API_KEY")),
			BaseURL: strings.TrimSpace(os.Getenv("DEFAULT_AI_" + name + "_BASE_URL")),
		}
		cfg.DailyLimits[t] = ai.DefaultDailyLimits[t]
		if v := os.Getenv("AI_FREE_DAILY_REQUESTS_" + name); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				return cfg, fmt.Errorf("AI_FREE_DAILY_REQUESTS_%s must be a non-negative integer", name)
			}
			cfg.DailyLimits[t] = n
		}
	}
	if v := os.Getenv("AI_ALLOW_PRIVATE_BASE_URL"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			return cfg, fmt.Errorf("AI_ALLOW_PRIVATE_BASE_URL: %w", err)
		}
		cfg.AllowPrivateBaseURL = b
	}
	return cfg, nil
}
