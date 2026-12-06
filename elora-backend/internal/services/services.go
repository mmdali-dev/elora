package services

import (
	"context"
	"errors"
	"log/slog"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"elora/internal/config"
	"elora/internal/dto"
	"elora/internal/httpx"
	"elora/internal/models"
	"elora/internal/storage"
	"elora/internal/token"
)

const (
	maxDisplayNameRunes = 100
	maxBioRunes         = 2000
	minPasswordRunes    = 10
	maxPasswordBytes    = 72
)

type Services struct {
	DB     *gorm.DB
	Cfg    *config.Config
	Store  *storage.Local
	Tokens *token.Manager
	Log    *slog.Logger

	dummyHash []byte
}

func New(db *gorm.DB, cfg *config.Config, store *storage.Local, tokens *token.Manager, log *slog.Logger) *Services {
	dummy, _ := bcrypt.GenerateFromPassword([]byte("dummy-password-never-used"), cfg.BcryptCost)
	return &Services{DB: db, Cfg: cfg, Store: store, Tokens: tokens, Log: log, dummyHash: dummy}
}

func (s *Services) accountFor(ctx context.Context, userID uint) (*dto.Account, error) {
	var user models.User
	err := s.DB.WithContext(ctx).
		Preload("Profile.Categories").
		Preload("Profile.BrandImage").
		First(&user, userID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.Unauthorized("Account no longer exists.")
		}
		return nil, err
	}
	if user.Profile == nil {
		return nil, httpx.Internal()
	}
	count, err := s.portfolioCount(ctx, user.Profile.ID)
	if err != nil {
		return nil, err
	}
	return &dto.Account{
		ID:        user.ID,
		Phone:     user.Phone,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
		Profile:   s.toProfilePrivate(user.Profile, count),
	}, nil
}

func (s *Services) profilePrivateForUser(ctx context.Context, userID uint) (*dto.ProfilePrivate, error) {
	var profile models.BusinessProfile
	err := s.DB.WithContext(ctx).
		Preload("Categories").
		Preload("BrandImage").
		Where("user_id = ?", userID).
		First(&profile).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, httpx.NotFound("Profile")
		}
		return nil, err
	}
	count, err := s.portfolioCount(ctx, profile.ID)
	if err != nil {
		return nil, err
	}
	out := s.toProfilePrivate(&profile, count)
	return &out, nil
}

func (s *Services) toProfilePrivate(p *models.BusinessProfile, count int64) dto.ProfilePrivate {
	return dto.ProfilePrivate{
		ID:             p.ID,
		DisplayName:    p.DisplayName,
		BusinessPhone:  p.BusinessPhone,
		Bio:            p.Bio,
		Categories:     s.toCategories(p.Categories),
		BrandImage:     s.toMedia(p.BrandImage),
		PortfolioCount: count,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
}

func (s *Services) toProfilePublic(p *models.BusinessProfile, count int64) dto.ProfilePublic {
	return dto.ProfilePublic{
		ID:             p.ID,
		DisplayName:    p.DisplayName,
		BusinessPhone:  p.BusinessPhone,
		Bio:            p.Bio,
		Categories:     s.toCategories(p.Categories),
		BrandImage:     s.toMedia(p.BrandImage),
		PortfolioCount: count,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
}

func (s *Services) toCategories(cats []models.Category) []dto.Category {
	out := make([]dto.Category, 0, len(cats))
	for _, c := range cats {
		out = append(out, dto.Category{ID: c.ID, Slug: c.Slug, Name: c.Name, NameLocal: c.NameLocal})
	}
	return out
}

func (s *Services) toMedia(a *models.Asset) *dto.Media {
	if a == nil {
		return nil
	}
	return &dto.Media{
		ID:        a.ID,
		MediaType: a.MediaType,
		MIME:      a.MIME,
		Size:      a.Size,
		URL:       s.Store.URL(a.StorageKey),
		CreatedAt: a.CreatedAt,
	}
}

func (s *Services) portfolioCount(ctx context.Context, profileID uint) (int64, error) {
	var count int64
	err := s.DB.WithContext(ctx).Model(&models.PortfolioMedia{}).Where("profile_id = ?", profileID).Count(&count).Error
	return count, err
}

func (s *Services) deleteFile(key string) {
	if key == "" {
		return
	}
	if err := s.Store.Delete(key); err != nil {
		s.Log.Warn("failed to delete media file", "reason", "filesystem delete failed")
	}
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed") || strings.Contains(msg, "constraint failed: unique")
}

func detectAny(path string) (storage.MediaInfo, error) {
	if info, err := storage.DetectImage(path); err == nil {
		return info, nil
	}
	return storage.DetectVideo(path)
}
