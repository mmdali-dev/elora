package handlers

import (
	"github.com/gofiber/fiber/v3"

	"elora/internal/dto"
	"elora/internal/httpx"
)

// ListCategories godoc
// @Summary List categories
// @Description Public category list, ordered by name.
// @Tags public
// @Produce json
// @Success 200 {object} dto.CategoriesResponse
// @Router /api/v1/categories [get]
func (h *Handlers) ListCategories(c fiber.Ctx) error {
	cats, err := h.Svc.ListCategories(c.Context())
	if err != nil {
		return h.fail(c, err)
	}
	return httpx.OK(c, cats)
}

// SearchProfiles godoc
// @Summary Search public profiles
// @Description Literal substring search on the brand display name (max 200 characters) with Unicode-aware normalization and case folding. `%` and `_` are literal. Deterministic order: normalized name, then ID.
// @Tags public
// @Produce json
// @Param q query string false "Substring of the display brand name (max 200 characters)"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Page size (max 100)" default(20)
// @Success 200 {object} dto.ProfilesResponse
// @Failure 400 {object} httpx.ErrorResponse
// @Router /api/v1/profiles [get]
func (h *Handlers) SearchProfiles(c fiber.Ctx) error {
	page, limit, aerr := httpx.ParsePagination(c.Query("page"), c.Query("limit"))
	if aerr != nil {
		return httpx.Fail(c, aerr)
	}
	items, meta, err := h.Svc.SearchProfiles(c.Context(), c.Query("q"), page, limit)
	if err != nil {
		return h.fail(c, err)
	}
	return httpx.Paginated(c, items, meta)
}

// RandomProfiles godoc
// @Summary Seeded random profile discovery
// @Description Deterministic seeded shuffle over eligible profile IDs. Reuse the returned seed for later pages. A new seed starts a new order. This is an MVP strategy that scans eligible IDs; it assumes unchanged membership and is not snapshot isolation.
// @Tags public
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Page size (max 100)" default(20)
// @Param seed query string false "Positive 63-bit decimal seed; omitted means generate and return one"
// @Success 200 {object} dto.RandomProfilesResponse
// @Failure 400 {object} httpx.ErrorResponse
// @Router /api/v1/profiles/random [get]
func (h *Handlers) RandomProfiles(c fiber.Ctx) error {
	page, limit, aerr := httpx.ParsePagination(c.Query("page"), c.Query("limit"))
	if aerr != nil {
		return httpx.Fail(c, aerr)
	}
	items, meta, seed, err := h.Svc.RandomProfiles(c.Context(), page, limit, c.Query("seed"))
	if err != nil {
		return h.fail(c, err)
	}
	return httpx.Paginated(c, items, dto.RandomMeta{Meta: meta, Seed: seed})
}

// PublicProfile godoc
// @Summary Public profile detail
// @Description Returns a discoverable profile only (non-empty trimmed display name). Never exposes the account login phone.
// @Tags public
// @Produce json
// @Param profile_id path int true "Profile ID"
// @Success 200 {object} dto.PublicProfileResponse
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/profiles/{profile_id} [get]
func (h *Handlers) PublicProfile(c fiber.Ctx) error {
	profileID, err := parseIDParam(c, "profile_id")
	if err != nil {
		return httpx.Fail(c, err)
	}
	profile, serr := h.Svc.PublicProfile(c.Context(), profileID)
	if serr != nil {
		return h.fail(c, serr)
	}
	return httpx.OK(c, profile)
}

// PublicPortfolio godoc
// @Summary Public portfolio listing
// @Description Paginated portfolio for a discoverable profile. Profile responses carry only a count.
// @Tags public
// @Produce json
// @Param profile_id path int true "Profile ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Page size (max 100)" default(20)
// @Success 200 {object} dto.PortfolioResponse
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/profiles/{profile_id}/portfolio [get]
func (h *Handlers) PublicPortfolio(c fiber.Ctx) error {
	profileID, err := parseIDParam(c, "profile_id")
	if err != nil {
		return httpx.Fail(c, err)
	}
	page, limit, aerr := httpx.ParsePagination(c.Query("page"), c.Query("limit"))
	if aerr != nil {
		return httpx.Fail(c, aerr)
	}
	items, meta, serr := h.Svc.PublicPortfolio(c.Context(), profileID, page, limit)
	if serr != nil {
		return h.fail(c, serr)
	}
	return httpx.Paginated(c, items, meta)
}
