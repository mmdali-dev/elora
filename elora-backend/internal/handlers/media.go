package handlers

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"os"
	"strings"

	"github.com/gofiber/fiber/v3"

	_ "elora/internal/dto" // referenced by Swagger annotations
	"elora/internal/httpx"
	"elora/internal/middleware"
	"elora/internal/storage"
)

// PutBrandImage godoc
// @Summary Replace brand image
// @Description multipart/form-data with a `file` field. Images only: JPEG, PNG, WebP. Content is sniffed and decoded; the previous image is deleted only after the replacement succeeds.
// @Tags account
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "Brand image"
// @Success 200 {object} dto.ProfileResponse
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 413 {object} httpx.ErrorResponse
// @Failure 415 {object} httpx.ErrorResponse
// @Router /api/v1/me/brand-image [put]
func (h *Handlers) PutBrandImage(c fiber.Ctx) error {
	userID, _ := middleware.UserID(c)
	staged, aerr := stageUpload(c, h.Svc.Store, h.Cfg.MaxImageBytes)
	if aerr != nil {
		return httpx.Fail(c, aerr)
	}
	defer h.Svc.Store.Discard(staged)
	profile, err := h.Svc.SetBrandImage(c.Context(), userID, staged)
	if err != nil {
		return h.fail(c, err)
	}
	return httpx.OK(c, profile)
}

// DeleteBrandImage godoc
// @Summary Delete brand image
// @Description Removes the brand image record and its stored file.
// @Tags account
// @Security BearerAuth
// @Success 204 "No Content"
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/me/brand-image [delete]
func (h *Handlers) DeleteBrandImage(c fiber.Ctx) error {
	userID, _ := middleware.UserID(c)
	if err := h.Svc.DeleteBrandImage(c.Context(), userID); err != nil {
		return h.fail(c, err)
	}
	return httpx.NoContent(c)
}

// ListOwnPortfolio godoc
// @Summary List own portfolio
// @Description Paginated portfolio media for the authenticated account.
// @Tags account
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Page size (max 100)" default(20)
// @Success 200 {object} dto.PortfolioResponse
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Router /api/v1/me/portfolio [get]
func (h *Handlers) ListOwnPortfolio(c fiber.Ctx) error {
	userID, _ := middleware.UserID(c)
	page, limit, aerr := httpx.ParsePagination(c.Query("page"), c.Query("limit"))
	if aerr != nil {
		return httpx.Fail(c, aerr)
	}
	items, total, err := h.Svc.ListOwnPortfolio(c.Context(), userID, page, limit)
	if err != nil {
		return h.fail(c, err)
	}
	return httpx.Paginated(c, items, httpx.NewMeta(page, limit, total))
}

// AddPortfolioMedia godoc
// @Summary Add one portfolio item
// @Description multipart/form-data with a `file` field. Accepts JPEG, PNG, WebP, MP4, WebM. One item per request; repeat without a lifetime item cap.
// @Tags account
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "Portfolio image or video"
// @Success 201 {object} dto.MediaResponse
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 413 {object} httpx.ErrorResponse
// @Failure 415 {object} httpx.ErrorResponse
// @Router /api/v1/me/portfolio [post]
func (h *Handlers) AddPortfolioMedia(c fiber.Ctx) error {
	userID, _ := middleware.UserID(c)
	maxBytes := h.Cfg.MaxVideoBytes
	if h.Cfg.MaxImageBytes > maxBytes {
		maxBytes = h.Cfg.MaxImageBytes
	}
	staged, aerr := stageUpload(c, h.Svc.Store, maxBytes)
	if aerr != nil {
		return httpx.Fail(c, aerr)
	}
	defer h.Svc.Store.Discard(staged)
	item, err := h.Svc.AddPortfolio(c.Context(), userID, staged)
	if err != nil {
		return h.fail(c, err)
	}
	return httpx.Created(c, item)
}

// DeletePortfolioMedia godoc
// @Summary Delete one portfolio item
// @Description Ownership is derived from the bearer token; other users' media is reported as not found.
// @Tags account
// @Security BearerAuth
// @Param media_id path int true "portfolio_media_id from the owner list or upload response (not the asset id)"
// @Success 204 "No Content"
// @Failure 400 {object} httpx.ErrorResponse
// @Failure 401 {object} httpx.ErrorResponse
// @Failure 404 {object} httpx.ErrorResponse
// @Router /api/v1/me/portfolio/{media_id} [delete]
func (h *Handlers) DeletePortfolioMedia(c fiber.Ctx) error {
	userID, _ := middleware.UserID(c)
	mediaID, err := parseIDParam(c, "media_id")
	if err != nil {
		return httpx.Fail(c, err)
	}
	if err := h.Svc.DeletePortfolio(c.Context(), userID, mediaID); err != nil {
		return h.fail(c, err)
	}
	return httpx.NoContent(c)
}

// ServeMedia godoc
// @Summary Serve stored media
// @Description Controlled static serving of generated storage keys only. No directory listing.
// @Tags operational
// @Param key path string true "Storage key"
// @Success 200 {file} file
// @Failure 404 {object} httpx.ErrorResponse
// @Router /media/{key} [get]
func (h *Handlers) ServeMedia(c fiber.Ctx) error {
	key := strings.TrimPrefix(c.Params("*"), "/")
	full, err := h.Svc.Store.Resolve(key)
	if err != nil {
		return httpx.Fail(c, httpx.NotFound("Media"))
	}
	info, err := os.Stat(full)
	if err != nil || !info.Mode().IsRegular() {
		return httpx.Fail(c, httpx.NotFound("Media"))
	}
	c.Set("X-Content-Type-Options", "nosniff")
	c.Set("Cache-Control", "public, max-age=31536000, immutable")
	c.Set("Content-Disposition", "inline")
	return c.SendFile(full, fiber.SendFile{ByteRange: true})
}

func stageUpload(c fiber.Ctx, store *storage.Local, maxBytes int64) (*storage.Staged, *httpx.Error) {
	contentType := c.Get(fiber.HeaderContentType)
	mediaType, params, err := mime.ParseMediaType(contentType)
	if err != nil || mediaType != "multipart/form-data" || params["boundary"] == "" {
		return nil, httpx.UnsupportedMedia("Content-Type must be multipart/form-data.")
	}

	var body io.Reader = c.Req().BodyStream()
	if body == nil {
		body = bytes.NewReader(c.Body())
	}
	reader := multipart.NewReader(body, params["boundary"])
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, httpx.Field("file", "Malformed multipart request.")
		}
		if part.FormName() != "file" {
			_, _ = io.Copy(io.Discard, part)
			_ = part.Close()
			continue
		}
		staged, err := store.Stage(part, maxBytes)
		_ = part.Close()
		if err != nil {
			if errors.Is(err, storage.ErrTooLarge) {
				return nil, httpx.TooLarge("Uploaded file exceeds the configured size limit.")
			}
			return nil, httpx.Field("file", "Could not read uploaded file.")
		}
		return staged, nil
	}
	return nil, httpx.Field("file", "A file field is required.")
}
