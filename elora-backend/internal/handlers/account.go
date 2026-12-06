package handlers

import (
	"encoding/json"

	"github.com/gofiber/fiber/v3"

	"elora/internal/dto"
	"elora/internal/httpx"
	"elora/internal/middleware"
)

// Me godoc
// @Summary Current account
// @Description Returns the authenticated account, including its private profile DTO. The login phone is never exposed on public endpoints.
// @Tags account
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.AccountResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Router /api/v1/me [get]
func (h *Handlers) Me(c fiber.Ctx) error {
	userID, _ := middleware.UserID(c)
	account, err := h.Svc.Me(c.Context(), userID)
	if err != nil {
		return h.fail(c, err)
	}
	return httpx.OK(c, account)
}

// UpdateProfile godoc
// @Summary Update own business profile
// @Description PATCH semantics: omitted fields stay unchanged; category_ids replaces the full set; [] clears it; unknown category IDs roll back the whole update; empty display_name makes the profile undiscoverable.
// @Tags account
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.ProfilePatchRequest true "Partial profile update"
// @Success 200 {object} dto.ProfileResponse
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/me/profile [patch]
func (h *Handlers) UpdateProfile(c fiber.Ctx) error {
	userID, _ := middleware.UserID(c)
	if aerr := requireJSON(c); aerr != nil {
		return httpx.Fail(c, aerr)
	}
	var req dto.ProfilePatchRequest
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return httpx.Fail(c, httpx.Field("body", err.Error()))
	}
	profile, err := h.Svc.UpdateProfile(c.Context(), userID, &req)
	if err != nil {
		return h.fail(c, err)
	}
	return httpx.OK(c, profile)
}
