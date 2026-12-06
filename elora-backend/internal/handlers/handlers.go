package handlers

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"mime"

	"github.com/gofiber/fiber/v3"

	"elora/internal/config"
	"elora/internal/httpx"
	"elora/internal/middleware"
	"elora/internal/services"
)

type Handlers struct {
	Svc *services.Services
	Cfg *config.Config
	Log *slog.Logger
}

func New(svc *services.Services, cfg *config.Config, log *slog.Logger) *Handlers {
	return &Handlers{Svc: svc, Cfg: cfg, Log: log}
}

func (h *Handlers) fail(c fiber.Ctx, err error) error {
	e := httpx.As(err)
	if e.Status >= 500 {
		h.Log.Error("request failed", "error", err, "request_id", middleware.RequestIDFrom(c), "path", c.Path())
	}
	return httpx.Fail(c, e)
}

func decodeJSON(c fiber.Ctx, dst any) *httpx.Error {
	if aerr := requireJSON(c); aerr != nil {
		return aerr
	}
	dec := json.NewDecoder(bytes.NewReader(c.Body()))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return httpx.Field("body", "Invalid JSON body.")
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return httpx.Field("body", "Invalid JSON body.")
	}
	return nil
}

func requireJSON(c fiber.Ctx) *httpx.Error {
	mediaType, _, err := mime.ParseMediaType(c.Get(fiber.HeaderContentType))
	if err != nil || mediaType != "application/json" {
		return httpx.UnsupportedMedia("Content-Type must be application/json.")
	}
	return nil
}

func parseIDParam(c fiber.Ctx, name string) (uint, *httpx.Error) {
	raw := c.Params(name)
	if raw == "" {
		return 0, httpx.Field(name, "Must be a positive integer.")
	}
	var id uint64
	for _, r := range raw {
		if r < '0' || r > '9' {
			return 0, httpx.Field(name, "Must be a positive integer.")
		}
		id = id*10 + uint64(r-'0')
		if id > (1<<32)-1 {
			return 0, httpx.Field(name, "Must be a positive integer.")
		}
	}
	if id == 0 {
		return 0, httpx.Field(name, "Must be a positive integer.")
	}
	return uint(id), nil
}
