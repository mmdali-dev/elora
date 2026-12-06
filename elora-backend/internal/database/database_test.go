package database

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"gorm.io/gorm"

	"elora/internal/config"
	"elora/internal/models"
)

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	cfg := &config.Config{DatabasePath: filepath.Join(t.TempDir(), "nested", "elora.db")}
	db, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return db
}

func TestFreshDatabaseCreatesSchemaAndSeedsIdempotently(t *testing.T) {
	db := openTestDB(t)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	for _, model := range []any{
		&models.User{}, &models.Asset{}, &models.Category{},
		&models.BusinessProfile{}, &models.PortfolioMedia{}, &models.ProfileCategory{},
	} {
		if !db.Migrator().HasTable(model) {
			t.Fatalf("missing table for %T", model)
		}
	}

	if err := Seed(db); err != nil {
		t.Fatal(err)
	}
	if err := Seed(db); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Model(&models.Category{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != int64(len(SeedCategories)) {
		t.Fatalf("category count = %d, want %d", count, len(SeedCategories))
	}

	var foreignKeys int
	if err := db.Raw("PRAGMA foreign_keys").Scan(&foreignKeys).Error; err != nil {
		t.Fatal(err)
	}
	if foreignKeys != 1 {
		t.Fatalf("foreign_keys = %d", foreignKeys)
	}
	var journalMode string
	if err := db.Raw("PRAGMA journal_mode").Scan(&journalMode).Error; err != nil {
		t.Fatal(err)
	}
	if journalMode != "wal" {
		t.Fatalf("journal_mode = %q", journalMode)
	}
}

func TestDatabaseConstraints(t *testing.T) {
	db := openTestDB(t)
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}

	user := models.User{Phone: "+989121234567", PasswordHash: "hash"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	duplicate := models.User{Phone: user.Phone, PasswordHash: "hash"}
	if err := db.Create(&duplicate).Error; !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("duplicate phone err = %v", err)
	}

	profile := models.BusinessProfile{UserID: user.ID}
	if err := db.Create(&profile).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.BusinessProfile{UserID: user.ID}).Error; !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("duplicate profile err = %v", err)
	}

	category := models.Category{Slug: "test", Name: "Test"}
	if err := db.Create(&category).Error; err != nil {
		t.Fatal(err)
	}
	link := models.ProfileCategory{BusinessProfileID: profile.ID, CategoryID: category.ID}
	if err := db.Create(&link).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&models.ProfileCategory{BusinessProfileID: profile.ID, CategoryID: category.ID}).Error; !errors.Is(err, gorm.ErrDuplicatedKey) {
		t.Fatalf("duplicate category link err = %v", err)
	}

	if err := db.Exec("INSERT INTO business_profiles (user_id, display_name, display_name_norm, business_phone, bio) VALUES (99999, '', '', '', '')").Error; err == nil {
		t.Fatal("expected foreign key violation")
	}
}

func TestOpenRejectsDirectoryAsDatabasePath(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{DatabasePath: dir}
	if _, err := Open(cfg); err == nil {
		t.Fatal("directory accepted as database path")
	}
}

func TestOpenRejectsFileAsParentDirectory(t *testing.T) {
	file := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{DatabasePath: filepath.Join(file, "elora.db")}
	if _, err := Open(cfg); err == nil {
		t.Fatal("file accepted as database directory")
	}
}
