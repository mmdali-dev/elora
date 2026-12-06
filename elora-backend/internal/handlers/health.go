package handlers

import (
	"net/http"

	"github.com/gofiber/fiber/v3"

	"elora/internal/dto"
	_ "elora/internal/httpx" // referenced by Swagger annotations
)

// Health godoc
// @Summary Health check
// @Description Verifies database connectivity.
// @Tags operational
// @Produce json
// @Success 200 {object} dto.HealthResponse
// @Failure 503 {object} httpx.ErrorResponse
// @Router /healthz [get]
func (h *Handlers) Health(c fiber.Ctx) error {
	sqlDB, err := h.Svc.DB.DB()
	if err != nil || sqlDB.PingContext(c.Context()) != nil {
		return c.Status(http.StatusServiceUnavailable).JSON(fiber.Map{
			"error": fiber.Map{"code": "UNAVAILABLE", "message": "Database unavailable."},
		})
	}
	return c.Status(http.StatusOK).JSON(dto.HealthResponse{Status: "ok"})
}
