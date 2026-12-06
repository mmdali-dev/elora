package app_test

import (
	"net/http"
	"os"
	"testing"

	"elora/internal/database"
	"elora/internal/models"
)

func TestDatabaseConstraintsAndPragmas(t *testing.T) {
	e := newEnv(t, nil)

	var fk int
	if err := e.db.Raw("PRAGMA foreign_keys").Scan(&fk).Error; err != nil || fk != 1 {
		t.Fatalf("foreign_keys = %d, err=%v", fk, err)
	}
	var busy int
	if err := e.db.Raw("PRAGMA busy_timeout").Scan(&busy).Error; err != nil || busy != 5000 {
		t.Fatalf("busy_timeout = %d, err=%v", busy, err)
	}
	var mode string
	if err := e.db.Raw("PRAGMA journal_mode").Scan(&mode).Error; err != nil || mode != "wal" {
		t.Fatalf("journal_mode = %q, err=%v", mode, err)
	}

	user := models.User{Phone: "+989121234567", PasswordHash: "hash"}
	if err := e.db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	dup := models.User{Phone: "+989121234567", PasswordHash: "hash"}
	if err := e.db.Create(&dup).Error; err == nil {
		t.Fatal("duplicate canonical phone accepted")
	}

	profile := models.BusinessProfile{UserID: user.ID}
	if err := e.db.Create(&profile).Error; err != nil {
		t.Fatalf("create profile: %v", err)
	}
	dupProfile := models.BusinessProfile{UserID: user.ID}
	if err := e.db.Create(&dupProfile).Error; err == nil {
		t.Fatal("second profile for same user accepted")
	}

	var category models.Category
	if err := e.db.First(&category).Error; err != nil {
		t.Fatalf("load category: %v", err)
	}
	link := models.ProfileCategory{BusinessProfileID: profile.ID, CategoryID: category.ID}
	if err := e.db.Create(&link).Error; err != nil {
		t.Fatalf("create link: %v", err)
	}
	dupLink := models.ProfileCategory{BusinessProfileID: profile.ID, CategoryID: category.ID}
	if err := e.db.Create(&dupLink).Error; err == nil {
		t.Fatal("duplicate category association accepted")
	}

	badMedia := models.PortfolioMedia{ProfileID: 999999, AssetID: 999999}
	if err := e.db.Create(&badMedia).Error; err == nil {
		t.Fatal("foreign key violation accepted")
	}
}

func TestSeedingIdempotent(t *testing.T) {
	e := newEnv(t, nil)
	var before int64
	if err := e.db.Model(&models.Category{}).Count(&before).Error; err != nil {
		t.Fatal(err)
	}
	if before != int64(len(database.SeedCategories)) {
		t.Fatalf("seed count = %d", before)
	}
	if err := database.Seed(e.db); err != nil {
		t.Fatalf("second seed: %v", err)
	}
	if err := database.Seed(e.db); err != nil {
		t.Fatalf("third seed: %v", err)
	}
	var after int64
	if err := e.db.Model(&models.Category{}).Count(&after).Error; err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("seeding not idempotent: %d -> %d", before, after)
	}

	if err := e.db.Model(&models.Category{}).Where("slug = ?", "photography").Update("name", "Changed").Error; err != nil {
		t.Fatal(err)
	}
	if err := database.Seed(e.db); err != nil {
		t.Fatal(err)
	}
	var category models.Category
	if err := e.db.Where("slug = ?", "photography").First(&category).Error; err != nil {
		t.Fatal(err)
	}
	if category.Name != "Photography" {
		t.Fatalf("seed edit not applied: %q", category.Name)
	}
}

func TestMigrationsIdempotentAndFilePermissions(t *testing.T) {
	e := newEnv(t, nil)
	if err := database.Migrate(e.db); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	if err := database.SecureFiles(e.cfg.DatabasePath); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{e.cfg.DatabasePath, e.cfg.DatabasePath + "-wal", e.cfg.DatabasePath + "-shm"} {
		info, err := os.Stat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("%s mode = %o", path, info.Mode().Perm())
		}
	}
}

func TestHealth(t *testing.T) {
	e := newEnv(t, nil)
	status, body := e.do("GET", "/healthz", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if decodeMap(t, body)["status"] != "ok" {
		t.Fatalf("health body: %s", body)
	}

	sqlDB, err := e.db.DB()
	if err != nil {
		t.Fatal(err)
	}
	_ = sqlDB.Close()
	status, body = e.do("GET", "/healthz", nil, "", "")
	mustStatus(t, status, http.StatusServiceUnavailable, body)
}
