package app_test

import (
	"fmt"
	"net/http"
	"testing"

	"gorm.io/gorm"

	"elora/internal/models"
	"elora/internal/normalize"
)

func seedBenchProfiles(tb testing.TB, e *testEnv, n int) []uint {
	tb.Helper()
	ids := make([]uint, 0, n)
	err := e.db.Transaction(func(tx *gorm.DB) error {
		for i := 0; i < n; i++ {
			user := models.User{
				Phone:        fmt.Sprintf("+98912%07d", i),
				PasswordHash: "benchmark-hash",
			}
			if err := tx.Create(&user).Error; err != nil {
				return err
			}
			name := fmt.Sprintf("Brand %04d", i)
			profile := models.BusinessProfile{
				UserID:          user.ID,
				DisplayName:     name,
				DisplayNameNorm: normalize.Text(name),
			}
			if err := tx.Create(&profile).Error; err != nil {
				return err
			}
			ids = append(ids, profile.ID)
		}
		return nil
	})
	if err != nil {
		tb.Fatalf("seed benchmark profiles: %v", err)
	}
	return ids
}

func seedBenchPortfolio(tb testing.TB, e *testEnv, profileID uint, n int) {
	tb.Helper()
	err := e.db.Transaction(func(tx *gorm.DB) error {
		for i := 0; i < n; i++ {
			asset := models.Asset{
				Kind:       "portfolio",
				MediaType:  "image",
				MIME:       "image/png",
				Size:       1024,
				StorageKey: fmt.Sprintf("portfolio/%036d.png", i),
			}
			if err := tx.Create(&asset).Error; err != nil {
				return err
			}
			item := models.PortfolioMedia{ProfileID: profileID, AssetID: asset.ID}
			if err := tx.Create(&item).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		tb.Fatalf("seed benchmark portfolio: %v", err)
	}
}

func benchGet(b *testing.B, e *testEnv, path string) {
	b.Helper()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		status, body := e.do("GET", path, nil, "", "")
		if status != http.StatusOK {
			b.Fatalf("GET %s status = %d: %s", path, status, body)
		}
	}
}

func BenchmarkSearchProfiles(b *testing.B) {
	e := newEnv(b, nil)
	seedBenchProfiles(b, e, 1000)
	benchGet(b, e, "/api/v1/profiles?q=Brand&page=1&limit=20")
}

func BenchmarkRandomProfiles(b *testing.B) {
	e := newEnv(b, nil)
	seedBenchProfiles(b, e, 1000)
	benchGet(b, e, "/api/v1/profiles/random?seed=42&page=1&limit=20")
}

func BenchmarkPublicProfile(b *testing.B) {
	e := newEnv(b, nil)
	ids := seedBenchProfiles(b, e, 1000)
	benchGet(b, e, fmt.Sprintf("/api/v1/profiles/%d", ids[0]))
}

func BenchmarkCategories(b *testing.B) {
	e := newEnv(b, nil)
	benchGet(b, e, "/api/v1/categories")
}

func BenchmarkPublicPortfolio(b *testing.B) {
	e := newEnv(b, nil)
	ids := seedBenchProfiles(b, e, 1)
	seedBenchPortfolio(b, e, ids[0], 20)
	benchGet(b, e, fmt.Sprintf("/api/v1/profiles/%d/portfolio?page=1&limit=20", ids[0]))
}
