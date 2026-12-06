package models

import "time"

type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Phone        string    `gorm:"type:text;not null;uniqueIndex:ux_users_phone" json:"phone"`
	PasswordHash string    `gorm:"type:text;not null" json:"-"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Profile *BusinessProfile `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
}

func (User) TableName() string { return "users" }

type BusinessProfile struct {
	ID              uint      `gorm:"primaryKey;index:idx_business_profiles_search,priority:2" json:"id"`
	UserID          uint      `gorm:"not null;uniqueIndex:ux_business_profiles_user_id" json:"user_id"`
	DisplayName     string    `gorm:"type:text;not null;default:'';index:idx_business_profiles_display_name" json:"display_name"`
	DisplayNameNorm string    `gorm:"type:text;not null;default:'';index:idx_business_profiles_search,priority:1" json:"-"`
	BusinessPhone   string    `gorm:"type:text;not null;default:''" json:"business_phone"`
	Bio             string    `gorm:"type:text;not null;default:''" json:"bio"`
	BrandImageID    *uint     `gorm:"uniqueIndex:ux_business_profiles_brand_image_id" json:"-"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	User       *User            `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	BrandImage *Asset           `gorm:"foreignKey:BrandImageID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"-"`
	Categories []Category       `gorm:"many2many:profile_categories;" json:"-"`
	Portfolio  []PortfolioMedia `gorm:"foreignKey:ProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
}

func (BusinessProfile) TableName() string { return "business_profiles" }

type Category struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Slug      string    `gorm:"type:text;not null;uniqueIndex:ux_categories_slug" json:"slug"`
	Name      string    `gorm:"type:text;not null;index:idx_categories_name" json:"name"`
	NameLocal string    `gorm:"type:text;not null;default:''" json:"name_local"`
	CreatedAt time.Time `json:"created_at"`
}

func (Category) TableName() string { return "categories" }

type ProfileCategory struct {
	BusinessProfileID uint      `gorm:"primaryKey" json:"profile_id"`
	CategoryID        uint      `gorm:"primaryKey;index:idx_profile_categories_category" json:"category_id"`
	CreatedAt         time.Time `json:"created_at"`
}

func (ProfileCategory) TableName() string { return "profile_categories" }

type Asset struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Kind       string    `gorm:"type:text;not null;index:idx_assets_kind" json:"kind"`
	MediaType  string    `gorm:"type:text;not null" json:"media_type"`
	MIME       string    `gorm:"type:text;not null" json:"mime_type"`
	Size       int64     `gorm:"not null" json:"size"`
	StorageKey string    `gorm:"type:text;not null;uniqueIndex:ux_assets_storage_key" json:"-"`
	CreatedAt  time.Time `json:"created_at"`
}

func (Asset) TableName() string { return "assets" }

type PortfolioMedia struct {
	ID        uint      `gorm:"primaryKey;index:idx_portfolio_media_profile,priority:2" json:"id"`
	ProfileID uint      `gorm:"not null;index:idx_portfolio_media_profile,priority:1" json:"profile_id"`
	AssetID   uint      `gorm:"not null;uniqueIndex:ux_portfolio_media_asset_id" json:"asset_id"`
	CreatedAt time.Time `json:"created_at"`

	Profile *BusinessProfile `gorm:"foreignKey:ProfileID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
	Asset   *Asset           `gorm:"foreignKey:AssetID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"-"`
}

func (PortfolioMedia) TableName() string { return "portfolio_media" }
