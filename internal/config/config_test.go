package config

import (
	"slices"
	"testing"
)

func clearEnv(t *testing.T) {
	t.Helper()

	for _, key := range []string{"HTTP_ADDR", "CORS_ALLOWED_ORIGINS", "MAX_BODY_BYTES", "RATE_LIMIT_PER_MINUTE"} {
		t.Setenv(key, "")
	}
}

func TestLoadDefaults(t *testing.T) {
	clearEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if cfg.Addr != "127.0.0.1:8080" {
		t.Errorf("Addr: получили %q", cfg.Addr)
	}
	if !slices.Equal(cfg.CORSAllowedOrigins, []string{"http://localhost:3000"}) {
		t.Errorf("CORSAllowedOrigins: получили %v", cfg.CORSAllowedOrigins)
	}
	if cfg.MaxBodyBytes != 1<<20 {
		t.Errorf("MaxBodyBytes: получили %d", cfg.MaxBodyBytes)
	}
	if cfg.RateLimitPerMinute != 300 {
		t.Errorf("RateLimitPerMinute: получили %d", cfg.RateLimitPerMinute)
	}
}

func TestLoadValues(t *testing.T) {
	clearEnv(t)
	t.Setenv("HTTP_ADDR", "0.0.0.0:9000")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000, https://Example.com")
	t.Setenv("MAX_BODY_BYTES", "2048")
	t.Setenv("RATE_LIMIT_PER_MINUTE", "10")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	if cfg.Addr != "0.0.0.0:9000" {
		t.Errorf("Addr: получили %q", cfg.Addr)
	}
	if want := []string{"http://localhost:3000", "https://example.com"}; !slices.Equal(cfg.CORSAllowedOrigins, want) {
		t.Errorf("CORSAllowedOrigins: получили %v, ожидали %v", cfg.CORSAllowedOrigins, want)
	}
	if cfg.MaxBodyBytes != 2048 {
		t.Errorf("MaxBodyBytes: получили %d", cfg.MaxBodyBytes)
	}
	if cfg.RateLimitPerMinute != 10 {
		t.Errorf("RateLimitPerMinute: получили %d", cfg.RateLimitPerMinute)
	}
}

func TestLoadInvalid(t *testing.T) {
	tests := []struct {
		name  string
		key   string
		value string
	}{
		{"звездочка вместо адреса", "CORS_ALLOWED_ORIGINS", "*"},
		{"адрес с путем", "CORS_ALLOWED_ORIGINS", "http://example.com/app"},
		{"адрес без схемы", "CORS_ALLOWED_ORIGINS", "localhost:3000"},
		{"размер не число", "MAX_BODY_BYTES", "много"},
		{"нулевой размер", "MAX_BODY_BYTES", "0"},
		{"отрицательный лимит", "RATE_LIMIT_PER_MINUTE", "-5"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			clearEnv(t)
			t.Setenv(tc.key, tc.value)

			if _, err := Load(); err == nil {
				t.Errorf("ожидали ошибку для %s=%q", tc.key, tc.value)
			}
		})
	}
}
