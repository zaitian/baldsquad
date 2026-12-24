package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadDefaultsInDevelopment(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("ADMIN_PASS", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.AppEnv != "development" || cfg.JWTSecret != DefaultJWTSecret || cfg.AdminPass != DefaultAdminPass {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.RunConcurrency <= 0 || cfg.RunTimeout <= 0 {
		t.Fatalf("expected positive runner settings: %+v", cfg)
	}
	if cfg.RunnerMode != "local" || cfg.RunQueueSize <= 0 || cfg.RunQueueTimeout <= 0 {
		t.Fatalf("expected default local runner settings: %+v", cfg)
	}
}

func TestLoadRejectsUnknownRunnerMode(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("RUNNER_MODE", "firecracker")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "RUNNER_MODE") {
		t.Fatalf("expected RUNNER_MODE validation error, got %v", err)
	}
}

func TestDBDriverValidation(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DB_DRIVER", "mysql")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "DB_DRIVER") {
		t.Fatalf("expected DB_DRIVER validation error, got %v", err)
	}
	t.Setenv("DB_DRIVER", "postgres")
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Fatalf("expected DATABASE_URL validation error, got %v", err)
	}
	t.Setenv("DATABASE_URL", "postgres://user:pass@127.0.0.1:5432/baldsquad?sslmode=disable")
	cfg, err := Load()
	if err != nil || cfg.DBDriver != "postgres" || cfg.DatabaseURL == "" {
		t.Fatalf("expected valid postgres config, got %+v err=%v", cfg, err)
	}
	t.Setenv("DB_DRIVER", "postgresql")
	cfg, err = Load()
	if err != nil || cfg.DBDriver != "postgres" {
		t.Fatalf("expected postgresql alias normalized, got %+v err=%v", cfg, err)
	}
}

func TestPerformanceAndImageDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DB_DRIVER", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("CACHE_TTL", "")
	t.Setenv("SLOW_SQL_MS", "")
	t.Setenv("IMAGE_MAX_WIDTH", "")
	t.Setenv("IMAGE_QUALITY", "")
	t.Setenv("CDN_BASE_URL", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DBDriver != "sqlite" || cfg.CacheTTLSeconds != 30 || cfg.SlowSQLMS != 500 ||
		cfg.ImageMaxWidth != 1600 || cfg.ImageQuality != 82 || cfg.CDNBaseURL != "" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	t.Setenv("CDN_BASE_URL", "https://cdn.example.com/")
	cfg, err = Load()
	if err != nil || cfg.CDNBaseURL != "https://cdn.example.com" {
		t.Fatalf("expected trimmed CDN base url, got %q err=%v", cfg.CDNBaseURL, err)
	}
}

func TestLoadDockerRunnerSettings(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("RUNNER_MODE", "docker")
	t.Setenv("RUNNER_MEMORY_MB", "256")
	t.Setenv("RUNNER_CPUS", "1")
	t.Setenv("RUNNER_PIDS_LIMIT", "32")
	t.Setenv("RUNNER_NETWORK", "none")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.RunnerMode != "docker" || cfg.RunnerMemoryMB != 256 || cfg.RunnerCPUs != "1" || cfg.RunnerPidsLimit != 32 {
		t.Fatalf("unexpected docker runner config: %+v", cfg)
	}
}

func TestWebhookSettings(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	for _, key := range []string{
		"WEBHOOK_MAX_ATTEMPTS", "WEBHOOK_RETRY_BASE_SECONDS", "WEBHOOK_RETRY_MAX_SECONDS",
		"WEBHOOK_TIMEOUT_SECONDS", "WEBHOOK_POLL_SECONDS",
	} {
		t.Setenv(key, "")
	}
	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.WebhookWorkerEnabled || cfg.WebhookMaxAttempts != 5 ||
		cfg.WebhookRetryBase != 30*time.Second || cfg.WebhookRetryMax != 30*time.Minute ||
		cfg.WebhookTimeout != 5*time.Second || cfg.WebhookPollInterval != 5*time.Second {
		t.Fatalf("unexpected webhook defaults: %+v", cfg)
	}
	t.Setenv("WEBHOOK_MAX_ATTEMPTS", "3")
	t.Setenv("WEBHOOK_RETRY_BASE_SECONDS", "10")
	t.Setenv("WEBHOOK_RETRY_MAX_SECONDS", "120")
	t.Setenv("WEBHOOK_TIMEOUT_SECONDS", "2")
	t.Setenv("WEBHOOK_POLL_SECONDS", "1")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.WebhookMaxAttempts != 3 || cfg.WebhookRetryBase != 10*time.Second ||
		cfg.WebhookRetryMax != 120*time.Second || cfg.WebhookTimeout != 2*time.Second ||
		cfg.WebhookPollInterval != time.Second {
		t.Fatalf("unexpected webhook overrides: %+v", cfg)
	}
}

func TestProductionRejectsDefaultSecrets(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", DefaultJWTSecret)
	t.Setenv("ADMIN_PASS", "StrongPass123")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("expected JWT_SECRET validation error, got %v", err)
	}

	t.Setenv("JWT_SECRET", "a-very-long-production-secret-key")
	t.Setenv("ADMIN_PASS", DefaultAdminPass)
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "ADMIN_PASS") {
		t.Fatalf("expected ADMIN_PASS validation error, got %v", err)
	}

	t.Setenv("ADMIN_PASS", "StrongPass123")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected valid production config, got %v", err)
	}
	if !cfg.IsProduction() {
		t.Fatalf("expected production env")
	}
}
