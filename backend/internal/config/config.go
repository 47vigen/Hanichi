// Package config loads runtime settings from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mahtifarahani/hanichishi/backend/internal/ai"
	"github.com/mahtifarahani/hanichishi/backend/internal/crypto"
)

type Config struct {
	HTTPAddr     string
	DatabaseURL  string
	CookieSecure bool
	SessionTTL   time.Duration
	LogLevel     string

	// AIMasterKey is the base64 AES-256 key that seals users' API keys.
	AIMasterKey string
	// AI holds the optional server-wide default key per tier and its daily quota.
	AI ai.Config
}

func Load() (Config, error) {
	c := Config{
		HTTPAddr:     env("HTTP_ADDR", ":8080"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		CookieSecure: true,
		SessionTTL:   30 * 24 * time.Hour,
		LogLevel:     env("LOG_LEVEL", "info"),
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
	return cfg, nil
}
