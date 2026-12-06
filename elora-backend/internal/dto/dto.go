package dto

import (
	"encoding/json"
	"fmt"
	"time"

	"elora/internal/httpx"
)

type RegisterRequest struct {
	Phone    string `json:"phone" example:"+989121234567"`
	Password string `json:"password" example:"a-strong-example-password"`
}

type LoginRequest struct {
	Phone    string `json:"phone" example:"+989121234567"`
	Password string `json:"password" example:"a-strong-example-password"`
}

type Category struct {
	ID        uint   `json:"id" example:"1"`
	Slug      string `json:"slug" example:"photography"`
	Name      string `json:"name" example:"Photography"`
	NameLocal string `json:"name_local" example:"عکاسی"`
}

type Media struct {
	// PortfolioMediaID is the delete key; only owner portfolio responses include it.
	PortfolioMediaID uint      `json:"portfolio_media_id,omitempty" example:"3"`
	ID               uint      `json:"id" example:"10"`
	MediaType        string    `json:"media_type" example:"image"`
	MIME             string    `json:"mime_type" example:"image/jpeg"`
	Size             int64     `json:"size" example:"102400"`
	URL              string    `json:"url" example:"/media/brand/00000000-0000-0000-0000-000000000000.jpg"`
	CreatedAt        time.Time `json:"created_at"`
}

type ProfilePrivate struct {
	ID             uint       `json:"id" example:"1"`
	DisplayName    string     `json:"display_name" example:"Example Studio"`
	BusinessPhone  string     `json:"business_phone" example:"+982112345678"`
	Bio            string     `json:"bio" example:"A short introduction."`
	Categories     []Category `json:"categories"`
	BrandImage     *Media     `json:"brand_image"`
	PortfolioCount int64      `json:"portfolio_count" example:"3"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type ProfilePublic struct {
	ID             uint       `json:"id" example:"1"`
	DisplayName    string     `json:"display_name" example:"Example Studio"`
	BusinessPhone  string     `json:"business_phone" example:"+982112345678"`
	Bio            string     `json:"bio" example:"A short introduction."`
	Categories     []Category `json:"categories"`
	BrandImage     *Media     `json:"brand_image"`
	PortfolioCount int64      `json:"portfolio_count" example:"3"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type Account struct {
	ID        uint           `json:"id" example:"1"`
	Phone     string         `json:"phone" example:"+989121234567"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	Profile   ProfilePrivate `json:"profile"`
}

type AuthData struct {
	AccessToken string    `json:"access_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	TokenType   string    `json:"token_type" example:"Bearer"`
	ExpiresIn   int64     `json:"expires_in" example:"3600"`
	ExpiresAt   time.Time `json:"expires_at"`
	Account     Account   `json:"account"`
}

type AuthResponse struct {
	Data AuthData `json:"data"`
}

type AccountResponse struct {
	Data Account `json:"data"`
}

type ProfileResponse struct {
	Data ProfilePrivate `json:"data"`
}

type PublicProfileResponse struct {
	Data ProfilePublic `json:"data"`
}

type CategoriesResponse struct {
	Data []Category `json:"data"`
}

type PortfolioResponse struct {
	Data []Media    `json:"data"`
	Meta httpx.Meta `json:"meta"`
}

type MediaResponse struct {
	Data Media `json:"data"`
}

type ProfilesResponse struct {
	Data []ProfilePublic `json:"data"`
	Meta httpx.Meta      `json:"meta"`
}

type RandomMeta struct {
	httpx.Meta
	Seed string `json:"seed" example:"123456789012345678"`
}

type RandomProfilesResponse struct {
	Data []ProfilePublic `json:"data"`
	Meta RandomMeta      `json:"meta"`
}

type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}

// ProfilePatchRequest distinguishes omitted fields from explicit empty values.
type ProfilePatchRequest struct {
	DisplayName   *string  `json:"display_name"`
	BusinessPhone *string  `json:"business_phone"`
	Bio           *string  `json:"bio"`
	CategoryIDs   *[]int64 `json:"category_ids"`

	present map[string]bool
}

func (p *ProfilePatchRequest) UnmarshalJSON(b []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return fmt.Errorf("body must be a JSON object")
	}
	if raw == nil {
		return fmt.Errorf("body must be a JSON object")
	}
	allowed := map[string]bool{
		"display_name":   true,
		"business_phone": true,
		"bio":            true,
		"category_ids":   true,
	}
	p.present = make(map[string]bool, len(raw))
	for k, v := range raw {
		if !allowed[k] {
			return fmt.Errorf("unsupported field %q", k)
		}
		if string(v) == "null" {
			return fmt.Errorf("field %q must not be null", k)
		}
		p.present[k] = true
	}
	if v, ok := raw["display_name"]; ok {
		if err := json.Unmarshal(v, &p.DisplayName); err != nil {
			return fmt.Errorf("field %q must be a string", "display_name")
		}
	}
	if v, ok := raw["business_phone"]; ok {
		if err := json.Unmarshal(v, &p.BusinessPhone); err != nil {
			return fmt.Errorf("field %q must be a string", "business_phone")
		}
	}
	if v, ok := raw["bio"]; ok {
		if err := json.Unmarshal(v, &p.Bio); err != nil {
			return fmt.Errorf("field %q must be a string", "bio")
		}
	}
	if v, ok := raw["category_ids"]; ok {
		if err := json.Unmarshal(v, &p.CategoryIDs); err != nil {
			return fmt.Errorf("field %q must be an array of integers", "category_ids")
		}
	}
	return nil
}

func (p *ProfilePatchRequest) Has(field string) bool {
	return p.present[field]
}
