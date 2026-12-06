package app_test

import (
	"os"
	"path/filepath"
	"testing"

	"elora/internal/config"
	"elora/internal/database"
	"elora/internal/models"
	"elora/internal/storage"
)

func TestBootstrapFromEmptyDirectory(t *testing.T) {
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })

	for _, key := range []string{
		"APP_ENV", "LOG_LEVEL", "LOG_FORMAT", "HTTP_ADDR",
		"DATABASE_PATH", "STORAGE_DIR", "MEDIA_BASE_PATH",
		"JWT_SECRET", "JWT_ISSUER", "JWT_AUDIENCE",
		"ACCESS_TOKEN_TTL", "BCRYPT_COST", "DEFAULT_PHONE_REGION",
		"CORS_ORIGINS", "TRUSTED_PROXIES",
		"MAX_IMAGE_BYTES", "MAX_VIDEO_BYTES", "MAX_REQUEST_BYTES",
		"RATE_LIMIT_LOGIN_PER_MINUTE", "RATE_LIMIT_REGISTER_PER_MINUTE",
	} {
		t.Setenv(key, "")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	db, err := database.Open(cfg)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := database.SecureFiles(cfg.DatabasePath); err != nil {
		t.Fatalf("secure files: %v", err)
	}
	if err := database.Seed(db); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, err := storage.New(cfg.StorageDir, cfg.MediaBasePath); err != nil {
		t.Fatalf("storage: %v", err)
	}

	for _, path := range []string{
		"data/elora.db",
		"data/jwt_secret",
		"data/uploads",
		"data/uploads/brand",
		"data/uploads/portfolio",
		"data/uploads/.tmp",
	} {
		if _, err := os.Stat(filepath.FromSlash(path)); err != nil {
			t.Fatalf("%s missing: %v", path, err)
		}
	}
	for _, path := range []string{"data/elora.db", "data/jwt_secret"} {
		info, err := os.Stat(filepath.FromSlash(path))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("%s mode = %o, want 600", path, info.Mode().Perm())
		}
	}

	var categories int64
	if err := db.Model(&models.Category{}).Count(&categories).Error; err != nil {
		t.Fatal(err)
	}
	if categories != int64(len(database.SeedCategories)) {
		t.Fatalf("categories = %d, want %d", categories, len(database.SeedCategories))
	}
}
