package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"elora/internal/httpx"
	"elora/internal/models"
	"elora/internal/token"
)

const RequestIDKey = "request_id"

func RequestID() fiber.Handler {
	return func(c fiber.Ctx) error {
		requestID := c.Get("X-Request-ID")
		if !validRequestID(requestID) {
			requestID = newRequestID()
		}
		c.Locals(RequestIDKey, requestID)
		c.Set("X-Request-ID", requestID)
		return c.Next()
	}
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return hex.EncodeToString(b[:])
}

func validRequestID(s string) bool {
	if s == "" || len(s) > 128 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' {
			continue
		}
		return false
	}
	return true
}

func BodyLimit(maxBytes int64) fiber.Handler {
	return func(c fiber.Ctx) error {
		if length := int64(c.Req().ContentLength()); length > 0 && length > maxBytes {
			return httpx.Fail(c, httpx.TooLarge(""))
		}
		return c.Next()
	}
}

func SecurityHeaders() fiber.Handler {
	return func(c fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("Referrer-Policy", "no-referrer")
		c.Set("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		return c.Next()
	}
}

func NoStore() fiber.Handler {
	return func(c fiber.Ctx) error {
		c.Set("Cache-Control", "no-store")
		return c.Next()
	}
}

// Logger writes one line per request. Health, Swagger, and media requests are
// logged at debug level so normal API traffic stays easy to scan.
func Logger(log *slog.Logger, quietPrefixes ...string) fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		status := c.Res().StatusCode()
		if err != nil {
			status = fiber.StatusInternalServerError
			var fe *fiber.Error
			if errors.As(err, &fe) {
				status = fe.Code
			}
		}
		path := c.Path()
		level := slog.LevelInfo
		switch {
		case isQuietPath(path, quietPrefixes):
			level = slog.LevelDebug
		case status >= 500:
			level = slog.LevelError
		case status >= 400:
			level = slog.LevelWarn
		}
		log.Log(c.Context(), level, "request",
			"method", c.Method(),
			"path", path,
			"status", status,
			"duration", time.Since(start).Round(time.Microsecond).String(),
			"request_id", RequestIDFrom(c),
			"ip", c.IP(),
		)
		return err
	}
}

func isQuietPath(path string, prefixes []string) bool {
	if path == "/healthz" || strings.HasPrefix(path, "/swagger") {
		return true
	}
	for _, prefix := range prefixes {
		if prefix != "" && (path == prefix || strings.HasPrefix(path, prefix+"/")) {
			return true
		}
	}
	return false
}

func Recover(log *slog.Logger) fiber.Handler {
	return func(c fiber.Ctx) (err error) {
		defer func() {
			if r := recover(); r != nil {
				log.Error("panic recovered", "panic", r, "request_id", RequestIDFrom(c), "path", c.Path())
				err = httpx.Fail(c, httpx.Internal())
			}
		}()
		return c.Next()
	}
}

func RequireAuth(tokens *token.Manager, db *gorm.DB) fiber.Handler {
	return func(c fiber.Ctx) error {
		header := c.Get(fiber.HeaderAuthorization)
		scheme, raw, ok := strings.Cut(header, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(raw) == "" {
			return httpx.Fail(c, httpx.Unauthorized(""))
		}
		userID, err := tokens.Parse(strings.TrimSpace(raw))
		if err != nil {
			return httpx.Fail(c, httpx.Unauthorized("Invalid or expired token."))
		}
		var count int64
		if err := db.WithContext(c.Context()).Model(&models.User{}).Where("id = ?", userID).Count(&count).Error; err != nil {
			return httpx.Fail(c, httpx.Internal())
		}
		if count == 0 {
			return httpx.Fail(c, httpx.Unauthorized("Invalid or expired token."))
		}
		c.Locals("user_id", userID)
		return c.Next()
	}
}

func RequestIDFrom(c fiber.Ctx) string {
	if v, ok := c.Locals(RequestIDKey).(string); ok {
		return v
	}
	return ""
}

func UserID(c fiber.Ctx) (uint, bool) {
	v, ok := c.Locals("user_id").(uint)
	return v, ok
}

func ErrorHandler(log *slog.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		var fe *fiber.Error
		if errors.As(err, &fe) {
			switch fe.Code {
			case fiber.StatusBadRequest:
				return httpx.Fail(c, httpx.NewError(fiber.StatusBadRequest, "BAD_REQUEST", "Bad request."))
			case fiber.StatusForbidden:
				return httpx.Fail(c, httpx.Forbidden(""))
			case fiber.StatusRequestEntityTooLarge:
				return httpx.Fail(c, httpx.TooLarge(""))
			case fiber.StatusNotFound:
				return httpx.Fail(c, httpx.NotFound("Route"))
			case fiber.StatusMethodNotAllowed:
				return httpx.Fail(c, httpx.NewError(fiber.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "Method not allowed."))
			case fiber.StatusUnsupportedMediaType:
				return httpx.Fail(c, httpx.UnsupportedMedia(""))
			}
		}
		log.Error("unhandled request error", "error", err, "request_id", RequestIDFrom(c), "path", c.Path())
		return httpx.Fail(c, httpx.Internal())
	}
}
