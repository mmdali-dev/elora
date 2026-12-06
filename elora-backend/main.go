package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"elora/internal/app"
	"elora/internal/config"
	"elora/internal/database"
	"elora/internal/models"
	"elora/internal/storage"
)

// @title Elora Business Directory API
// @version 1.0
// @description REST API for a business-profile directory with phone/password auth, one profile per user, categories, portfolio media, public search, and seeded random discovery.
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and the JWT access token.
func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration error", "error", err)
		os.Exit(1)
	}
	log := newLogger(cfg)
	slog.SetDefault(log)

	if cfg.JWTSecretGenerated {
		log.Warn("JWT_SECRET not set; generated a persistent secret beside the database")
	}

	db, err := database.Open(cfg)
	if err != nil {
		log.Error("database open failed", "error", err)
		os.Exit(1)
	}
	if err := database.Migrate(db); err != nil {
		log.Error("database migration failed", "error", err)
		os.Exit(1)
	}
	if err := database.SecureFiles(cfg.DatabasePath); err != nil {
		log.Error("database file permissions failed", "error", err)
		os.Exit(1)
	}
	if err := database.Seed(db); err != nil {
		log.Error("category seeding failed", "error", err)
		os.Exit(1)
	}

	store, err := storage.New(cfg.StorageDir, cfg.MediaBasePath)
	if err != nil {
		log.Error("storage initialization failed", "error", err)
		os.Exit(1)
	}
	cleanupOrphanMedia(db, store, log)

	httpApp := app.New(cfg, db, store, log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	listenErr := make(chan error, 1)
	go func() {
		log.Info("server starting", "addr", cfg.HTTPAddr, "env", cfg.AppEnv)
		listenErr <- httpApp.Listen(cfg.HTTPAddr, fiber.ListenConfig{DisableStartupMessage: true})
	}()

	exitCode := 0
	select {
	case <-ctx.Done():
	case err := <-listenErr:
		if err != nil && !errors.Is(err, context.Canceled) {
			log.Error("server stopped", "error", err)
			exitCode = 1
		}
	}
	log.Info("shutting down")
	if err := httpApp.ShutdownWithTimeout(cfg.ShutdownTimeout); err != nil {
		log.Error("graceful shutdown failed", "error", err)
		exitCode = 1
	}
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	if exitCode != 0 {
		os.Exit(exitCode)
	}
}

func cleanupOrphanMedia(db *gorm.DB, store *storage.Local, log *slog.Logger) {
	var keys []string
	if err := db.Model(&models.Asset{}).Pluck("storage_key", &keys).Error; err != nil {
		log.Warn("orphan media cleanup skipped", "error", err)
		return
	}
	keep := make(map[string]bool, len(keys))
	for _, key := range keys {
		keep[key] = true
	}
	removed, err := store.RemoveUnreferenced(keep)
	if err != nil {
		log.Warn("orphan media cleanup failed", "error", err)
		return
	}
	if removed > 0 {
		log.Info("removed orphaned media files", "count", removed)
	}
}

func newLogger(cfg *config.Config) *slog.Logger {
	level := slog.LevelInfo
	switch cfg.LogLevel {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}

	format := cfg.LogFormat
	if format == "" {
		format = "text"
		if strings.EqualFold(cfg.AppEnv, "production") {
			format = "json"
		}
	}

	if format == "json" {
		return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			switch a.Key {
			case slog.TimeKey:
				return slog.String("time", a.Value.Time().Format("15:04:05"))
			case slog.LevelKey:
				return slog.String("level", a.Value.Any().(slog.Level).String())
			}
			return a
		},
	}))
}
