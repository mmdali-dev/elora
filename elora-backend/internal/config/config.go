package config

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/nyaruka/phonenumbers"
)

type Config struct {
	AppEnv          string
	LogLevel        string
	LogFormat       string
	HTTPAddr        string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
	HTTPConcurrency int

	DatabasePath  string
	StorageDir    string
	MediaBasePath string

	JWTSecret      string
	JWTIssuer      string
	JWTAudience    string
	AccessTokenTTL time.Duration
	BcryptCost     int

	JWTSecretGenerated bool

	DefaultPhoneRegion string

	CORSOrigins    []string
	TrustedProxies []string

	MaxImageBytes   int64
	MaxVideoBytes   int64
	MaxRequestBytes int64

	RateLimitLoginPerMinute    int
	RateLimitRegisterPerMinute int
}

func Load() (*Config, error) {
	var errs []error
	intVal := func(key string, fallback int) int {
		raw, ok := os.LookupEnv(key)
		if !ok || strings.TrimSpace(raw) == "" {
			return fallback
		}
		n, err := strconv.Atoi(strings.TrimSpace(raw))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s must be an integer", key))
			return fallback
		}
		return n
	}
	int64Val := func(key string, fallback int64) int64 {
		raw, ok := os.LookupEnv(key)
		if !ok || strings.TrimSpace(raw) == "" {
			return fallback
		}
		n, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s must be an integer", key))
			return fallback
		}
		return n
	}
	durationVal := func(key string, fallback time.Duration) time.Duration {
		raw, ok := os.LookupEnv(key)
		if !ok || strings.TrimSpace(raw) == "" {
			return fallback
		}
		d, err := time.ParseDuration(strings.TrimSpace(raw))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s must be a duration such as 15s or 1h", key))
			return fallback
		}
		return d
	}

	cfg := &Config{
		AppEnv:                     env("APP_ENV", "development"),
		LogLevel:                   strings.ToLower(env("LOG_LEVEL", "info")),
		LogFormat:                  strings.ToLower(strings.TrimSpace(os.Getenv("LOG_FORMAT"))),
		HTTPAddr:                   env("HTTP_ADDR", "127.0.0.1:8080"),
		ReadTimeout:                durationVal("HTTP_READ_TIMEOUT", 60*time.Second),
		WriteTimeout:               durationVal("HTTP_WRITE_TIMEOUT", 60*time.Second),
		IdleTimeout:                durationVal("HTTP_IDLE_TIMEOUT", 60*time.Second),
		ShutdownTimeout:            durationVal("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second),
		HTTPConcurrency:            intVal("HTTP_CONCURRENCY", 1024),
		DatabasePath:               env("DATABASE_PATH", "./data/elora.db"),
		StorageDir:                 env("STORAGE_DIR", "./data/uploads"),
		MediaBasePath:              env("MEDIA_BASE_PATH", "/media"),
		JWTSecret:                  strings.TrimSpace(os.Getenv("JWT_SECRET")),
		JWTIssuer:                  env("JWT_ISSUER", "elora-api"),
		JWTAudience:                env("JWT_AUDIENCE", "elora-clients"),
		AccessTokenTTL:             durationVal("ACCESS_TOKEN_TTL", time.Hour),
		BcryptCost:                 intVal("BCRYPT_COST", 12),
		DefaultPhoneRegion:         strings.ToUpper(env("DEFAULT_PHONE_REGION", "IR")),
		CORSOrigins:                envList("CORS_ORIGINS"),
		TrustedProxies:             envList("TRUSTED_PROXIES"),
		MaxImageBytes:              int64Val("MAX_IMAGE_BYTES", 5<<20),
		MaxVideoBytes:              int64Val("MAX_VIDEO_BYTES", 50<<20),
		MaxRequestBytes:            int64Val("MAX_REQUEST_BYTES", 55<<20),
		RateLimitLoginPerMinute:    intVal("RATE_LIMIT_LOGIN_PER_MINUTE", 10),
		RateLimitRegisterPerMinute: intVal("RATE_LIMIT_REGISTER_PER_MINUTE", 5),
	}

	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	if strings.TrimSpace(cfg.JWTSecret) == "" {
		secret, generated, err := loadOrCreateJWTSecret(cfg.DatabasePath)
		if err != nil {
			return nil, err
		}
		cfg.JWTSecret = secret
		cfg.JWTSecretGenerated = generated
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// loadOrCreateJWTSecret returns a persisted random signing secret when
// JWT_SECRET is not configured. The secret file lives beside the database so
// tokens stay valid across restarts.
func loadOrCreateJWTSecret(databasePath string) (string, bool, error) {
	dir := "."
	if databasePath != ":memory:" {
		dir = filepath.Dir(databasePath)
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", false, fmt.Errorf("create secret directory: %w", err)
	}
	path := filepath.Join(dir, "jwt_secret")
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return "", false, fmt.Errorf("JWT secret file %s must not be a symlink", path)
	}
	raw, err := os.ReadFile(path)
	if err == nil {
		secret := strings.TrimSpace(string(raw))
		if len(secret) < 32 {
			return "", false, fmt.Errorf("JWT secret file %s is too short", path)
		}
		if err := os.Chmod(path, 0o600); err != nil {
			return "", false, fmt.Errorf("secure JWT secret file: %w", err)
		}
		return secret, false, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", false, fmt.Errorf("read JWT secret file: %w", err)
	}
	buf := make([]byte, 48)
	if _, err := rand.Read(buf); err != nil {
		return "", false, fmt.Errorf("generate JWT secret: %w", err)
	}
	secret := base64.RawURLEncoding.EncodeToString(buf)
	if err := os.WriteFile(path, []byte(secret+"\n"), 0o600); err != nil {
		return "", false, fmt.Errorf("write JWT secret file: %w", err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return "", false, fmt.Errorf("secure JWT secret file: %w", err)
	}
	return secret, true, nil
}

func (c *Config) Validate() error {
	switch c.LogLevel {
	case "", "debug", "info", "warn", "error":
	default:
		return errors.New("LOG_LEVEL must be one of debug, info, warn, error")
	}
	switch c.LogFormat {
	case "", "text", "json":
	default:
		return errors.New("LOG_FORMAT must be empty, text, or json")
	}
	if len(c.JWTSecret) < 32 {
		return errors.New("JWT_SECRET is required and must be at least 32 bytes")
	}
	if c.JWTIssuer == "" || c.JWTAudience == "" {
		return errors.New("JWT_ISSUER and JWT_AUDIENCE must not be empty")
	}
	if c.AccessTokenTTL <= 0 || c.AccessTokenTTL > 24*time.Hour {
		return errors.New("ACCESS_TOKEN_TTL must be between 1s and 24h")
	}
	if c.ReadTimeout <= 0 || c.WriteTimeout <= 0 || c.IdleTimeout <= 0 || c.ShutdownTimeout <= 0 {
		return errors.New("HTTP timeouts must be positive")
	}
	if c.HTTPConcurrency <= 0 || c.HTTPConcurrency > 1_000_000 {
		return errors.New("HTTP_CONCURRENCY must be between 1 and 1000000")
	}
	if c.BcryptCost < 10 || c.BcryptCost > 16 {
		return errors.New("BCRYPT_COST must be between 10 and 16")
	}
	if _, ok := phonenumbers.GetSupportedRegions()[c.DefaultPhoneRegion]; !ok {
		return fmt.Errorf("DEFAULT_PHONE_REGION %q is not supported", c.DefaultPhoneRegion)
	}
	if c.MaxImageBytes <= 0 || c.MaxVideoBytes <= 0 {
		return errors.New("MAX_IMAGE_BYTES and MAX_VIDEO_BYTES must be positive")
	}
	const maxConfiguredBytes = int64(1 << 30)
	if c.MaxImageBytes > maxConfiguredBytes || c.MaxVideoBytes > maxConfiguredBytes || c.MaxRequestBytes > maxConfiguredBytes {
		return errors.New("configured byte limits must not exceed 1 GiB")
	}
	if c.MaxRequestBytes < c.MaxVideoBytes+(1<<20) {
		return errors.New("MAX_REQUEST_BYTES must be at least MAX_VIDEO_BYTES plus 1 MiB of multipart overhead")
	}
	if c.RateLimitLoginPerMinute <= 0 || c.RateLimitRegisterPerMinute <= 0 {
		return errors.New("rate limit values must be positive")
	}
	if !strings.HasPrefix(c.MediaBasePath, "/") || strings.HasSuffix(c.MediaBasePath, "/") {
		return errors.New("MEDIA_BASE_PATH must start with / and must not end with /")
	}
	if strings.Contains(c.MediaBasePath, "..") {
		return errors.New("MEDIA_BASE_PATH must not contain ..")
	}
	if strings.Contains(c.MediaBasePath, "//") {
		return errors.New("MEDIA_BASE_PATH must not contain //")
	}
	for _, r := range c.MediaBasePath {
		if !(r == '/' || r == '-' || r == '_' || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			return errors.New("MEDIA_BASE_PATH may contain only letters, digits, /, -, and _")
		}
	}
	if c.MediaBasePath == "/api" || strings.HasPrefix(c.MediaBasePath, "/api/") ||
		c.MediaBasePath == "/swagger" || strings.HasPrefix(c.MediaBasePath, "/swagger/") ||
		c.MediaBasePath == "/healthz" {
		return errors.New("MEDIA_BASE_PATH conflicts with a reserved route")
	}
	for _, proxy := range c.TrustedProxies {
		if net.ParseIP(proxy) == nil {
			if _, _, err := net.ParseCIDR(proxy); err != nil {
				return fmt.Errorf("TRUSTED_PROXIES entry %q is not an IP or CIDR", proxy)
			}
		}
	}
	if c.HTTPAddr == "" {
		return errors.New("HTTP_ADDR must not be empty")
	}
	if c.DatabasePath == "" || c.StorageDir == "" {
		return errors.New("DATABASE_PATH and STORAGE_DIR must not be empty")
	}
	if c.DatabasePath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(c.DatabasePath), 0o750); err != nil {
			return fmt.Errorf("create database directory: %w", err)
		}
	}
	if err := os.MkdirAll(c.StorageDir, 0o750); err != nil {
		return fmt.Errorf("create storage directory: %w", err)
	}
	return nil
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}

func envList(key string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
