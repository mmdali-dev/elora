package handlers

import (
	"github.com/gofiber/fiber/v3"

	"elora/internal/dto"
	"elora/internal/httpx"
)

// Register godoc
// @Summary Register an account
// @Description Creates a user and its empty business profile atomically. Phone numbers are normalized to E.164.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Registration payload"
// @Success 201 {object} dto.AuthResponse
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 409 {object} httpx.ErrorResponse
// @Failure 413 {object} httpx.ErrorResponse
// @Failure 429 {object} httpx.ErrorResponse
// @Router /api/v1/auth/register [post]
func (h *Handlers) Register(c fiber.Ctx) error {
	var req dto.RegisterRequest
	if aerr := decodeJSON(c, &req); aerr != nil {
		return httpx.Fail(c, aerr)
	}
	result, err := h.Svc.Register(c.Context(), req)
	if err != nil {
		return h.fail(c, err)
	}
	return httpx.Created(c, result)
}

// Login godoc
// @Summary Log in
// @Description Returns a stateless HS256 bearer token. Unknown accounts and wrong passwords share one generic error.
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login payload"
// @Success 200 {object} dto.AuthResponse
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 429 {object} httpx.ErrorResponse
// @Router /api/v1/auth/login [post]
func (h *Handlers) Login(c fiber.Ctx) error {
	var req dto.LoginRequest
	if aerr := decodeJSON(c, &req); aerr != nil {
		return httpx.Fail(c, aerr)
	}
	result, err := h.Svc.Login(c.Context(), req)
	if err != nil {
		return h.fail(c, err)
	}
	return httpx.OK(c, result)
}
