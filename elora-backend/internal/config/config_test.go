package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadRequiresStrongSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "short")
	t.Setenv("DATABASE_PATH", filepath.Join(t.TempDir(), "db.sqlite"))
	t.Setenv("STORAGE_DIR", t.TempDir())
	if _, err := Load(); err == nil {
		t.Fatal("expected short secret to fail")
	}
}

func TestLoadGeneratesAndReusesJWTSecret(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JWT_SECRET", "")
	t.Setenv("DATABASE_PATH", filepath.Join(dir, "db.sqlite"))
	t.Setenv("STORAGE_DIR", filepath.Join(dir, "uploads"))

	first, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !first.JWTSecretGenerated || len(first.JWTSecret) < 32 {
		t.Fatalf("expected generated secret, got generated=%v len=%d", first.JWTSecretGenerated, len(first.JWTSecret))
	}
	secretPath := filepath.Join(dir, "jwt_secret")
	info, err := os.Stat(secretPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("secret permissions = %o, want 600", info.Mode().Perm())
	}

	second, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if second.JWTSecretGenerated || second.JWTSecret != first.JWTSecret {
		t.Fatal("expected persisted secret to be reused")
	}
}

func TestJWTSecretRejectsSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte(strings.Repeat("s", 32)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "jwt_secret")); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	t.Setenv("JWT_SECRET", "")
	t.Setenv("DATABASE_PATH", filepath.Join(dir, "db.sqlite"))
	t.Setenv("STORAGE_DIR", filepath.Join(dir, "uploads"))
	if _, err := Load(); err == nil {
		t.Fatal("expected symlinked secret to fail")
	}
}

func TestLoadRejectsMalformedValues(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
	t.Setenv("DATABASE_PATH", filepath.Join(t.TempDir(), "db.sqlite"))
	t.Setenv("STORAGE_DIR", t.TempDir())

	t.Setenv("BCRYPT_COST", "not-a-number")
	if _, err := Load(); err == nil {
		t.Fatal("expected malformed BCRYPT_COST to fail")
	}

	t.Setenv("BCRYPT_COST", "12")
	t.Setenv("ACCESS_TOKEN_TTL", "soon")
	if _, err := Load(); err == nil {
		t.Fatal("expected malformed duration to fail")
	}
}

func TestLoadValid(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
	t.Setenv("DATABASE_PATH", filepath.Join(dir, "db.sqlite"))
	t.Setenv("STORAGE_DIR", filepath.Join(dir, "uploads"))
	t.Setenv("DEFAULT_PHONE_REGION", "IR")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BcryptCost != 12 || cfg.AccessTokenTTL.Hours() != 1 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func setValidEnv(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
	t.Setenv("DATABASE_PATH", filepath.Join(dir, "db.sqlite"))
	t.Setenv("STORAGE_DIR", filepath.Join(dir, "uploads"))
	t.Setenv("DEFAULT_PHONE_REGION", "IR")
}

func TestValidateRejectsBadSettings(t *testing.T) {
	cases := []struct {
		key   string
		value string
	}{
		{"DEFAULT_PHONE_REGION", "ZZ"},
		{"MAX_VIDEO_BYTES", "60000000"},
		{"MAX_REQUEST_BYTES", "1048576"},
		{"MEDIA_BASE_PATH", "/api"},
		{"MEDIA_BASE_PATH", "/bad path"},
		{"MEDIA_BASE_PATH", "/a//b"},
		{"TRUSTED_PROXIES", "not-an-ip"},
		{"HTTP_READ_TIMEOUT", "0s"},
		{"ACCESS_TOKEN_TTL", "25h"},
		{"BCRYPT_COST", "9"},
		{"LOG_LEVEL", "verbose"},
		{"LOG_FORMAT", "xml"},
	}
	for _, tc := range cases {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			setValidEnv(t)
			t.Setenv(tc.key, tc.value)
			if _, err := Load(); err == nil {
				t.Fatalf("expected %s=%s to fail", tc.key, tc.value)
			}
		})
	}
}

func TestValidateRejectsFileAsStorageDir(t *testing.T) {
	setValidEnv(t)
	file := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("STORAGE_DIR", file)
	if _, err := Load(); err == nil {
		t.Fatal("file accepted as storage directory")
	}
}
