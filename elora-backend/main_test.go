package main

import (
	"errors"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"elora/internal/config"
	"elora/internal/database"
	"elora/internal/models"
	"elora/internal/storage"
)

func TestCleanupOrphanMedia(t *testing.T) {
	dir := t.TempDir()
	db, err := database.Open(&config.Config{DatabasePath: filepath.Join(dir, "db.sqlite")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	store, err := storage.New(filepath.Join(dir, "uploads"), "/media")
	if err != nil {
		t.Fatal(err)
	}

	keepKey := commitTestFile(t, store, "brand", "keep")
	orphanKey := commitTestFile(t, store, "portfolio", "orphan")
	if err := db.Create(&models.Asset{
		Kind: "brand", MediaType: "image", MIME: "image/png", Size: 4, StorageKey: keepKey,
	}).Error; err != nil {
		t.Fatal(err)
	}

	cleanupOrphanMedia(db, store, slog.New(slog.NewTextHandler(io.Discard, nil)))

	if _, err := store.Resolve(keepKey); err != nil {
		t.Fatalf("referenced file removed: %v", err)
	}
	if _, err := store.Resolve(orphanKey); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("orphan file still present: %v", err)
	}
}

func commitTestFile(t *testing.T, store *storage.Local, kind, body string) string {
	t.Helper()
	staged, err := store.Stage(strings.NewReader(body), 100)
	if err != nil {
		t.Fatal(err)
	}
	key, err := store.Commit(staged, kind, ".png")
	if err != nil {
		t.Fatal(err)
	}
	return key
}
