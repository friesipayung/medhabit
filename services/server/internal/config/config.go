package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config menyimpan konfigurasi proses API. Semua nilai berasal dari environment.
type Config struct {
	Bind              string
	Port              string
	AppEnv            string
	PublicURL         string
	DatabaseURL       string
	JWTSecret         string
	InvitePepper      string
	RunMigrations     bool
	ShutdownTimeout   time.Duration
	RateLimitLogin    int
	RateLimitSync     int
	RateLimitRegister int
	RateLimitAPI      int
}

// Load membaca environment dan memvalidasi nilai wajib.
func Load() (Config, error) {
	cfg := Config{
		Bind:            env("APP_BIND", "127.0.0.1"),
		Port:            env("APP_PORT", "8090"),
		AppEnv:          env("APP_ENV", "production"),
		PublicURL:       strings.TrimRight(os.Getenv("APP_PUBLIC_URL"), "/"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		InvitePepper:    os.Getenv("MEDHABIT_INVITE_PEPPER"),
		RunMigrations:   envBool("RUN_MIGRATIONS", false),
		ShutdownTimeout: 10 * time.Second,
	}
	var err error
	if cfg.RateLimitLogin, err = envInt("RATE_LIMIT_LOGIN_PER_MINUTE", 5); err != nil {
		return Config{}, err
	}
	if cfg.RateLimitSync, err = envInt("RATE_LIMIT_SYNC_PER_MINUTE", 60); err != nil {
		return Config{}, err
	}
	if cfg.RateLimitRegister, err = envInt("RATE_LIMIT_REGISTER_PER_HOUR", 3); err != nil {
		return Config{}, err
	}
	if cfg.RateLimitAPI, err = envInt("RATE_LIMIT_API_PER_MINUTE", 120); err != nil {
		return Config{}, err
	}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL wajib diisi")
	}
	if cfg.JWTSecret == "" {
		return Config{}, errors.New("JWT_SECRET wajib diisi")
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET minimal 32 karakter")
	}
	if cfg.InvitePepper == "" {
		return Config{}, errors.New("MEDHABIT_INVITE_PEPPER wajib diisi")
	}
	if len(cfg.InvitePepper) < 32 {
		return Config{}, errors.New("MEDHABIT_INVITE_PEPPER minimal 32 byte")
	}
	if _, err := strconv.Atoi(cfg.Port); err != nil {
		return Config{}, fmt.Errorf("APP_PORT tidak valid: %w", err)
	}
	return cfg, nil
}

// Addr adalah alamat listen net/http.
func (c Config) Addr() string {
	return c.Bind + ":" + c.Port
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	switch v {
	case "1", "true", "yes", "ya":
		return true
	case "0", "false", "no", "tidak":
		return false
	default:
		return fallback
	}
}

func envInt(key string, fallback int) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("%s tidak valid", key)
	}
	return n, nil
}
