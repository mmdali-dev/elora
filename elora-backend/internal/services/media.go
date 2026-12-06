package services

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"elora/internal/dto"
	"elora/internal/httpx"
	"elora/internal/models"
	"elora/internal/storage"
)

func (s *Services) SetBrandImage(ctx context.Context, userID uint, staged *storage.Staged) (*dto.ProfilePrivate, error) {
	info, err := storage.DetectImage(staged.Path)
	if err != nil {
		return nil, httpx.UnsupportedMedia("Brand image must be a valid JPEG, PNG, or WebP image.")
	}
	if staged.Size > s.Cfg.MaxImageBytes {
		return nil, httpx.TooLarge("Image exceeds the configured size limit.")
	}

	key, err := s.Store.Commit(staged, "brand", info.Ext)
	if err != nil {
		return nil, err
	}

	var oldKey string
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var profile models.BusinessProfile
		if err := tx.Where("user_id = ?", userID).First(&profile).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return httpx.NotFound("Profile")
			}
			return err
		}
		var oldID uint
		hasOld := profile.BrandImageID != nil
		if hasOld {
			oldID = *profile.BrandImageID
			var old models.Asset
			if err := tx.First(&old, oldID).Error; err == nil {
				oldKey = old.StorageKey
			}
		}
		asset := models.Asset{
			Kind:       "brand_image",
			MediaType:  info.MediaType,
			MIME:       info.MIME,
			Size:       staged.Size,
			StorageKey: key,
		}
		if err := tx.Create(&asset).Error; err != nil {
			return err
		}
		if err := tx.Model(&profile).Update("brand_image_id", asset.ID).Error; err != nil {
			return err
		}
		if hasOld {
			if err := tx.Delete(&models.Asset{}, oldID).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		s.deleteFile(key)
		return nil, err
	}
	if oldKey != "" {
		s.deleteFile(oldKey)
	}
	return s.profilePrivateForUser(ctx, userID)
}

func (s *Services) DeleteBrandImage(ctx context.Context, userID uint) error {
	var oldKey string
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var profile models.BusinessProfile
		if err := tx.Where("user_id = ?", userID).First(&profile).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return httpx.NotFound("Profile")
			}
			return err
		}
		if profile.BrandImageID == nil {
			return httpx.NotFound("Brand image")
		}
		oldID := *profile.BrandImageID
		var asset models.Asset
		if err := tx.First(&asset, oldID).Error; err == nil {
			oldKey = asset.StorageKey
		}
		if err := tx.Model(&profile).Update("brand_image_id", nil).Error; err != nil {
			return err
		}
		if err := tx.Delete(&models.Asset{}, oldID).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	if oldKey != "" {
		s.deleteFile(oldKey)
	}
	return nil
}

func (s *Services) AddPortfolio(ctx context.Context, userID uint, staged *storage.Staged) (*dto.Media, error) {
	info, err := detectAny(staged.Path)
	if err != nil {
		return nil, httpx.UnsupportedMedia("Portfolio media must be a valid JPEG, PNG, WebP, MP4, or WebM file.")
	}
	if info.MediaType == "image" && staged.Size > s.Cfg.MaxImageBytes {
		return nil, httpx.TooLarge("Image exceeds the configured size limit.")
	}
	if info.MediaType == "video" && staged.Size > s.Cfg.MaxVideoBytes {
		return nil, httpx.TooLarge("Video exceeds the configured size limit.")
	}

	key, err := s.Store.Commit(staged, "portfolio", info.Ext)
	if err != nil {
		return nil, err
	}

	var media models.PortfolioMedia
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var profile models.BusinessProfile
		if err := tx.Where("user_id = ?", userID).First(&profile).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return httpx.NotFound("Profile")
			}
			return err
		}
		asset := models.Asset{
			Kind:       "portfolio",
			MediaType:  info.MediaType,
			MIME:       info.MIME,
			Size:       staged.Size,
			StorageKey: key,
		}
		if err := tx.Create(&asset).Error; err != nil {
			return err
		}
		media = models.PortfolioMedia{ProfileID: profile.ID, AssetID: asset.ID}
		if err := tx.Create(&media).Error; err != nil {
			return err
		}
		media.Asset = &asset
		return nil
	})
	if err != nil {
		s.deleteFile(key)
		return nil, err
	}
	out := s.toMedia(media.Asset)
	out.PortfolioMediaID = media.ID
	return out, nil
}

func (s *Services) DeletePortfolio(ctx context.Context, userID, mediaID uint) error {
	var key string
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var media models.PortfolioMedia
		err := tx.Joins("JOIN business_profiles ON business_profiles.id = portfolio_media.profile_id").
			Where("portfolio_media.id = ? AND business_profiles.user_id = ?", mediaID, userID).
			First(&media).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return httpx.NotFound("Portfolio media")
		}
		if err != nil {
			return err
		}
		var asset models.Asset
		if err := tx.First(&asset, media.AssetID).Error; err == nil {
			key = asset.StorageKey
		}
		if err := tx.Delete(&media).Error; err != nil {
			return err
		}
		if err := tx.Delete(&models.Asset{}, media.AssetID).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	if key != "" {
		s.deleteFile(key)
	}
	return nil
}

func (s *Services) ListOwnPortfolio(ctx context.Context, userID uint, page, limit int) ([]dto.Media, int64, error) {
	var profile models.BusinessProfile
	if err := s.DB.WithContext(ctx).Where("user_id = ?", userID).First(&profile).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, httpx.NotFound("Profile")
		}
		return nil, 0, err
	}
	return s.listPortfolio(ctx, profile.ID, page, limit, true)
}
