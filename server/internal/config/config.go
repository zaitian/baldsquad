package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultJWTSecret = "baldsquad-dev-secret-change-me"
	DefaultAdminPass = "admin123456"
)

type Config struct {
	AppEnv         string
	Port           string
	DBPath         string
	JWTSecret      string
	ContentDir     string
	UploadDir      string
	UploadMaxMB    int
	AdminUser      string
	AdminPass      string
	RunTimeout     time.Duration
	RunConcurrency int
	// RunnerMode selects the code runner: local (subprocess) or docker (sandboxed containers).
	RunnerMode        string
	RunnerMemoryMB    int
	RunnerCPUs        string
	RunnerPidsLimit   int
	RunnerNetwork     string
	RunnerImagePrefix string
	RunQueueSize      int
	RunQueueTimeout   time.Duration
	// SensitiveWordFile is an optional file with one comment sensitive word per line.
	SensitiveWordFile string
	// ExtraSensitiveWords holds additional sensitive words separated by commas or newlines.
	ExtraSensitiveWords string

	// DBDriver selects the database: sqlite (default) or postgres.
	DBDriver string
	// DatabaseURL is the PostgreSQL DSN used when DBDriver=postgres.
	DatabaseURL string
	// CacheTTLSeconds controls in-process response caching for home/categories/sitemap.
	CacheTTLSeconds int
	// SlowSQLMS logs queries slower than this threshold in milliseconds.
	SlowSQLMS int
	// ImageMaxWidth / ImageQuality control upload image compression (0 disables resizing).
	ImageMaxWidth int
	ImageQuality  int
	// CDNBaseURL optionally prefixes uploaded image URLs so they are served from a CDN.
	CDNBaseURL string

	// Webhook delivery settings.
	WebhookWorkerEnabled bool
	WebhookMaxAttempts   int
	WebhookRetryBase     time.Duration
	WebhookRetryMax      time.Duration
	WebhookTimeout       time.Duration
	WebhookPollInterval  time.Duration
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	n, err := strconv.Atoi(env(key, strconv.Itoa(fallback)))
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

func Load() (*Config, error) {
	cfg := &Config{
		AppEnv:         env("APP_ENV", "development"),
		Port:           env("PORT", "18080"),
		DBPath:         env("DB_PATH", "data/baldsquad.db"),
		JWTSecret:      env("JWT_SECRET", DefaultJWTSecret),
		ContentDir:     env("CONTENT_DIR", "content"),
		UploadDir:      env("UPLOAD_DIR", "uploads"),
		UploadMaxMB:    envInt("UPLOAD_MAX_MB", 5),
		AdminUser:      env("ADMIN_USER", "admin"),
		AdminPass:      env("ADMIN_PASS", DefaultAdminPass),
		RunTimeout:     time.Duration(envInt("RUN_TIMEOUT", 10)) * time.Second,
		RunConcurrency: envInt("RUN_CONCURRENCY", 4),

		RunnerMode:        strings.ToLower(env("RUNNER_MODE", "local")),
		RunnerMemoryMB:    envInt("RUNNER_MEMORY_MB", 128),
		RunnerCPUs:        env("RUNNER_CPUS", "0.5"),
		RunnerPidsLimit:   envInt("RUNNER_PIDS_LIMIT", 64),
		RunnerNetwork:     env("RUNNER_NETWORK", "none"),
		RunnerImagePrefix: env("RUNNER_IMAGE_PREFIX", "baldsquad-runner-"),
		RunQueueSize:      envInt("RUN_QUEUE_SIZE", 16),
		RunQueueTimeout:   time.Duration(envInt("RUN_QUEUE_TIMEOUT", 10)) * time.Second,

		SensitiveWordFile:   env("SENSITIVE_WORD_FILE", "config/sensitive_words.txt"),
		ExtraSensitiveWords: env("SENSITIVE_WORDS", ""),

		DBDriver:        strings.ToLower(env("DB_DRIVER", "sqlite")),
		DatabaseURL:     env("DATABASE_URL", ""),
		CacheTTLSeconds: envInt("CACHE_TTL", 30),
		SlowSQLMS:       envInt("SLOW_SQL_MS", 500),
		ImageMaxWidth:   envInt("IMAGE_MAX_WIDTH", 1600),
		ImageQuality:    envInt("IMAGE_QUALITY", 82),
		CDNBaseURL:      strings.TrimRight(env("CDN_BASE_URL", ""), "/"),

		WebhookWorkerEnabled: true,
		WebhookMaxAttempts:   envInt("WEBHOOK_MAX_ATTEMPTS", 5),
		WebhookRetryBase:     time.Duration(envInt("WEBHOOK_RETRY_BASE_SECONDS", 30)) * time.Second,
		WebhookRetryMax:      time.Duration(envInt("WEBHOOK_RETRY_MAX_SECONDS", 1800)) * time.Second,
		WebhookTimeout:       time.Duration(envInt("WEBHOOK_TIMEOUT_SECONDS", 5)) * time.Second,
		WebhookPollInterval:  time.Duration(envInt("WEBHOOK_POLL_SECONDS", 5)) * time.Second,
	}
	if cfg.DBDriver == "postgresql" {
		cfg.DBDriver = "postgres"
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) IsProduction() bool {
	return c.AppEnv == "production"
}

func (c *Config) Validate() error {
	if c.RunnerMode != "" && c.RunnerMode != "local" && c.RunnerMode != "docker" {
		return fmt.Errorf("RUNNER_MODE 只支持 local 或 docker")
	}
	switch c.DBDriver {
	case "", "sqlite":
	case "postgres":
		if strings.TrimSpace(c.DatabaseURL) == "" {
			return fmt.Errorf("DB_DRIVER=postgres 时必须设置 DATABASE_URL")
		}
	default:
		return fmt.Errorf("DB_DRIVER 只支持 sqlite 或 postgres")
	}
	if !c.IsProduction() {
		return nil
	}
	if c.JWTSecret == "" || c.JWTSecret == DefaultJWTSecret || len(c.JWTSecret) < 16 {
		return errors.New("生产环境必须设置至少 16 位的 JWT_SECRET，且不能使用默认值")
	}
	if c.AdminPass == "" || c.AdminPass == DefaultAdminPass || len(c.AdminPass) < 8 {
		return errors.New("生产环境必须设置至少 8 位的 ADMIN_PASS，且不能使用默认密码")
	}
	return nil
}
