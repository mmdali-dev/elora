package database

import (
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"elora/internal/models"
)

// SeedCategories is intentionally small and editable. Slugs are stable keys.
var SeedCategories = []models.Category{
	{Slug: "photography", Name: "Photography", NameLocal: "عکاسی"},
	{Slug: "videography", Name: "Videography", NameLocal: "فیلم‌برداری"},
	{Slug: "graphic-design", Name: "Graphic Design", NameLocal: "طراحی گرافیک"},
	{Slug: "web-development", Name: "Web Development", NameLocal: "توسعه وب"},
	{Slug: "digital-marketing", Name: "Digital Marketing", NameLocal: "بازاریابی دیجیتال"},
	{Slug: "music", Name: "Music", NameLocal: "موسیقی"},
	{Slug: "catering", Name: "Catering", NameLocal: "کیترینگ"},
	{Slug: "event-planning", Name: "Event Planning", NameLocal: "برنامه‌ریزی رویداد"},
	{Slug: "fashion", Name: "Fashion", NameLocal: "مد و پوشاک"},
	{Slug: "beauty", Name: "Beauty", NameLocal: "زیبایی"},
	{Slug: "fitness", Name: "Fitness", NameLocal: "تناسب اندام"},
	{Slug: "consulting", Name: "Consulting", NameLocal: "مشاوره"},
}

func Seed(db *gorm.DB) error {
	cats := make([]models.Category, len(SeedCategories))
	copy(cats, SeedCategories)
	if err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "slug"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "name_local"}),
	}).Create(&cats).Error; err != nil {
		return fmt.Errorf("seed categories: %w", err)
	}
	return nil
}
