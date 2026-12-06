package services

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"

	"elora/internal/dto"
	"elora/internal/httpx"
	"elora/internal/models"
	"elora/internal/normalize"
)

func (s *Services) ListCategories(ctx context.Context) ([]dto.Category, error) {
	var cats []models.Category
	if err := s.DB.WithContext(ctx).Order("name ASC, id ASC").Find(&cats).Error; err != nil {
		return nil, err
	}
	return s.toCategories(cats), nil
}

func (s *Services) SearchProfiles(ctx context.Context, q string, page, limit int) ([]dto.ProfilePublic, httpx.Meta, error) {
	if utf8.RuneCountInString(q) > 200 {
		return nil, httpx.Meta{}, httpx.Field("q", "Search query must be at most 200 characters.")
	}
	query := s.DB.WithContext(ctx).Model(&models.BusinessProfile{}).Where("display_name <> ''")
	if norm := normalize.Text(strings.TrimSpace(q)); norm != "" {
		query = query.Where("display_name_norm LIKE ? ESCAPE '\\'", "%"+normalize.EscapeLike(norm)+"%")
	}

	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, httpx.Meta{}, err
	}

	var profiles []models.BusinessProfile
	err := query.Session(&gorm.Session{}).
		Preload("Categories").
		Preload("BrandImage").
		Order("display_name_norm ASC, id ASC").
		Offset(int(httpx.Offset(page, limit))).
		Limit(limit).
		Find(&profiles).Error
	if err != nil {
		return nil, httpx.Meta{}, err
	}
	counts, err := s.portfolioCounts(ctx, profileIDs(profiles))
	if err != nil {
		return nil, httpx.Meta{}, err
	}
	out := make([]dto.ProfilePublic, 0, len(profiles))
	for i := range profiles {
		out = append(out, s.toProfilePublic(&profiles[i], counts[profiles[i].ID]))
	}
	return out, httpx.NewMeta(page, limit, total), nil
}

func (s *Services) RandomProfiles(ctx context.Context, page, limit int, seedRaw string) ([]dto.ProfilePublic, httpx.Meta, string, error) {
	seed := uint64(0)
	if seedRaw == "" {
		generated, err := newSeed()
		if err != nil {
			return nil, httpx.Meta{}, "", err
		}
		seed = generated
	} else {
		parsed, err := parseSeed(seedRaw)
		if err != nil {
			return nil, httpx.Meta{}, "", httpx.Field("seed", "Seed must be a positive 63-bit integer.")
		}
		seed = parsed
	}

	var ids []uint
	if err := s.DB.WithContext(ctx).Model(&models.BusinessProfile{}).
		Where("display_name <> ''").
		Order("id ASC").
		Pluck("id", &ids).Error; err != nil {
		return nil, httpx.Meta{}, "", err
	}
	total := int64(len(ids))
	shuffleIDs(ids, seed)

	start := httpx.Offset(page, limit)
	if start >= total {
		return []dto.ProfilePublic{}, httpx.NewMeta(page, limit, total), formatSeed(seed), nil
	}
	end := start + int64(limit)
	if end > total {
		end = total
	}
	pageIDs := ids[start:end]

	var profiles []models.BusinessProfile
	if err := s.DB.WithContext(ctx).
		Preload("Categories").
		Preload("BrandImage").
		Where("id IN ?", pageIDs).
		Find(&profiles).Error; err != nil {
		return nil, httpx.Meta{}, "", err
	}
	byID := make(map[uint]*models.BusinessProfile, len(profiles))
	for i := range profiles {
		byID[profiles[i].ID] = &profiles[i]
	}
	counts, err := s.portfolioCounts(ctx, pageIDs)
	if err != nil {
		return nil, httpx.Meta{}, "", err
	}
	out := make([]dto.ProfilePublic, 0, len(pageIDs))
	for _, id := range pageIDs {
		if p, ok := byID[id]; ok {
			out = append(out, s.toProfilePublic(p, counts[id]))
		}
	}
	return out, httpx.NewMeta(page, limit, total), formatSeed(seed), nil
}

func (s *Services) PublicProfile(ctx context.Context, id uint) (*dto.ProfilePublic, error) {
	var profile models.BusinessProfile
	err := s.DB.WithContext(ctx).
		Preload("Categories").
		Preload("BrandImage").
		Where("id = ? AND display_name <> ''", id).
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
	out := s.toProfilePublic(&profile, count)
	return &out, nil
}

func (s *Services) PublicPortfolio(ctx context.Context, profileID uint, page, limit int) ([]dto.Media, httpx.Meta, error) {
	var count int64
	if err := s.DB.WithContext(ctx).Model(&models.BusinessProfile{}).
		Where("id = ? AND display_name <> ''", profileID).
		Count(&count).Error; err != nil {
		return nil, httpx.Meta{}, err
	}
	if count == 0 {
		return nil, httpx.Meta{}, httpx.NotFound("Profile")
	}
	items, total, err := s.listPortfolio(ctx, profileID, page, limit, false)
	if err != nil {
		return nil, httpx.Meta{}, err
	}
	return items, httpx.NewMeta(page, limit, total), nil
}

func (s *Services) listPortfolio(ctx context.Context, profileID uint, page, limit int, owner bool) ([]dto.Media, int64, error) {
	var total int64
	if err := s.DB.WithContext(ctx).Model(&models.PortfolioMedia{}).
		Where("profile_id = ?", profileID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []models.PortfolioMedia
	if err := s.DB.WithContext(ctx).
		Preload("Asset").
		Where("profile_id = ?", profileID).
		Order("id DESC").
		Offset(int(httpx.Offset(page, limit))).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	out := make([]dto.Media, 0, len(rows))
	for i := range rows {
		if rows[i].Asset != nil {
			item := s.toMedia(rows[i].Asset)
			if owner {
				item.PortfolioMediaID = rows[i].ID
			}
			out = append(out, *item)
		}
	}
	return out, total, nil
}

func (s *Services) portfolioCounts(ctx context.Context, ids []uint) (map[uint]int64, error) {
	out := make(map[uint]int64, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	var rows []struct {
		ProfileID uint
		Count     int64
	}
	if err := s.DB.WithContext(ctx).Model(&models.PortfolioMedia{}).
		Select("profile_id, COUNT(*) AS count").
		Where("profile_id IN ?", ids).
		Group("profile_id").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.ProfileID] = r.Count
	}
	return out, nil
}

func profileIDs(profiles []models.BusinessProfile) []uint {
	ids := make([]uint, 0, len(profiles))
	for i := range profiles {
		ids = append(ids, profiles[i].ID)
	}
	return ids
}

func formatSeed(seed uint64) string {
	return strconv.FormatUint(seed, 10)
}
