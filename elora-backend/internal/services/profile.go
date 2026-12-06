package services

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	"elora/internal/dto"
	"elora/internal/httpx"
	"elora/internal/models"
	"elora/internal/normalize"
)

func (s *Services) UpdateProfile(ctx context.Context, userID uint, req *dto.ProfilePatchRequest) (*dto.ProfilePrivate, error) {
	updates := map[string]any{}

	if req.Has("display_name") {
		name := strings.TrimSpace(*req.DisplayName)
		if utf8.RuneCountInString(name) > maxDisplayNameRunes {
			return nil, httpx.Field("display_name", "Display name must be at most 100 characters.")
		}
		updates["display_name"] = name
		updates["display_name_norm"] = normalize.Text(name)
	}
	if req.Has("business_phone") {
		raw := strings.TrimSpace(*req.BusinessPhone)
		if raw == "" {
			updates["business_phone"] = ""
		} else {
			canonical, err := normalize.Phone(raw, s.Cfg.DefaultPhoneRegion)
			if err != nil {
				return nil, httpx.Field("business_phone", "Invalid business phone number.")
			}
			updates["business_phone"] = canonical
		}
	}
	if req.Has("bio") {
		bio := strings.TrimSpace(*req.Bio)
		if utf8.RuneCountInString(bio) > maxBioRunes {
			return nil, httpx.Field("bio", "Biography must be at most 2000 characters.")
		}
		updates["bio"] = bio
	}

	var categoryIDs []uint
	if req.Has("category_ids") {
		ids, verr := validateCategoryIDs(*req.CategoryIDs)
		if verr != nil {
			return nil, verr
		}
		categoryIDs = ids
	}

	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var profile models.BusinessProfile
		if err := tx.Where("user_id = ?", userID).First(&profile).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return httpx.NotFound("Profile")
			}
			return err
		}
		var categories []models.Category
		if len(categoryIDs) > 0 {
			if err := tx.Where("id IN ?", categoryIDs).Find(&categories).Error; err != nil {
				return err
			}
			if len(categories) != len(categoryIDs) {
				return httpx.Field("category_ids", "One or more category IDs do not exist.")
			}
		}
		if len(updates) > 0 {
			if err := tx.Model(&profile).Updates(updates).Error; err != nil {
				return err
			}
		}
		if req.Has("category_ids") {
			if err := tx.Where("business_profile_id = ?", profile.ID).Delete(&models.ProfileCategory{}).Error; err != nil {
				return err
			}
			if len(categories) > 0 {
				rows := make([]models.ProfileCategory, 0, len(categories))
				for _, cat := range categories {
					rows = append(rows, models.ProfileCategory{BusinessProfileID: profile.ID, CategoryID: cat.ID})
				}
				if err := tx.Create(&rows).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.profilePrivateForUser(ctx, userID)
}

func validatePassword(password string) *httpx.Error {
	if utf8.RuneCountInString(password) < minPasswordRunes {
		return httpx.Field("password", "Password must be at least 10 characters.")
	}
	if len([]byte(password)) > maxPasswordBytes {
		return httpx.Field("password", "Password must be at most 72 bytes.")
	}
	return nil
}

func validateCategoryIDs(ids []int64) ([]uint, *httpx.Error) {
	if len(ids) > 50 {
		return nil, httpx.Field("category_ids", "At most 50 categories may be selected.")
	}
	seen := make(map[int64]bool, len(ids))
	out := make([]uint, 0, len(ids))
	for _, id := range ids {
		if id <= 0 || id > (1<<32)-1 {
			return nil, httpx.Field("category_ids", "Category IDs must be positive integers.")
		}
		if seen[id] {
			return nil, httpx.Field("category_ids", "Category IDs must be unique.")
		}
		seen[id] = true
		out = append(out, uint(id))
	}
	return out, nil
}
