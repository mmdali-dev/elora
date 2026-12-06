package app

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/gofiber/fiber/v3/middleware/cors"
	swaggerFiles "github.com/swaggo/files"
	"gorm.io/gorm"

	"elora/docs"
	"elora/internal/config"
	"elora/internal/handlers"
	"elora/internal/middleware"
	"elora/internal/services"
	"elora/internal/storage"
	"elora/internal/token"
)

const swaggerIndex = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Elora API</title>
  <link rel="stylesheet" href="./swagger-ui.css">
  <link rel="icon" type="image/png" href="./favicon-32x32.png" sizes="32x32">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="./swagger-ui-bundle.js"></script>
  <script src="./swagger-ui-standalone-preset.js"></script>
  <script>
    window.onload = function () {
      window.ui = SwaggerUIBundle({
        url: "./doc.json",
        dom_id: "#swagger-ui",
        deepLinking: true,
        presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
        plugins: [SwaggerUIBundle.plugins.DownloadUrl],
        layout: "StandaloneLayout"
      });
    };
  </script>
</body>
</html>`

func New(cfg *config.Config, db *gorm.DB, store *storage.Local, log *slog.Logger) *fiber.App {
	tokens := token.NewManager(cfg.JWTSecret, cfg.JWTIssuer, cfg.JWTAudience, cfg.AccessTokenTTL)
	svc := services.New(db, cfg, store, tokens, log)
	h := handlers.New(svc, cfg, log)

	app := fiber.New(fiber.Config{
		AppName:           "elora",
		StrictRouting:     true,
		BodyLimit:         int(cfg.MaxRequestBytes),
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		Concurrency:       cfg.HTTPConcurrency,
		StreamRequestBody: true,
		TrustProxy:        len(cfg.TrustedProxies) > 0,
		TrustProxyConfig:  fiber.TrustProxyConfig{Proxies: cfg.TrustedProxies},
		ProxyHeader:       fiber.HeaderXForwardedFor,
		ErrorHandler:      middleware.ErrorHandler(log),
	})

	app.Use(middleware.RequestID())
	app.Use(middleware.BodyLimit(cfg.MaxRequestBytes))
	app.Use(middleware.SecurityHeaders())
	app.Use(middleware.Recover(log))
	app.Use(middleware.Logger(log, cfg.MediaBasePath))

	if len(cfg.CORSOrigins) > 0 {
		app.Use(cors.New(cors.Config{
			AllowOrigins:  cfg.CORSOrigins,
			AllowMethods:  []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
			AllowHeaders:  []string{"Authorization", "Content-Type", "X-Request-ID"},
			ExposeHeaders: []string{"X-Request-ID", "Retry-After"},
			MaxAge:        600,
		}))
	}

	app.Get("/healthz", h.Health)
	app.Get("/swagger", func(c fiber.Ctx) error {
		return c.Redirect().Status(fiber.StatusMovedPermanently).To("/swagger/")
	})
	app.Get("/swagger/*", swaggerHandler())
	app.Get(cfg.MediaBasePath+"/*", h.ServeMedia)

	api := app.Group("/api/v1")
	registerLimiter := middleware.NewLimiter(cfg.RateLimitRegisterPerMinute)
	loginLimiter := middleware.NewLimiter(cfg.RateLimitLoginPerMinute)
	auth := middleware.RequireAuth(tokens, db)

	api.Post("/auth/register", middleware.NoStore(), middleware.RateLimit(registerLimiter), h.Register)
	api.Post("/auth/login", middleware.NoStore(), middleware.RateLimit(loginLimiter), h.Login)

	api.Get("/me", middleware.NoStore(), auth, h.Me)
	api.Patch("/me/profile", middleware.NoStore(), auth, h.UpdateProfile)
	api.Put("/me/brand-image", middleware.NoStore(), auth, h.PutBrandImage)
	api.Delete("/me/brand-image", middleware.NoStore(), auth, h.DeleteBrandImage)
	api.Get("/me/portfolio", middleware.NoStore(), auth, h.ListOwnPortfolio)
	api.Post("/me/portfolio", middleware.NoStore(), auth, h.AddPortfolioMedia)
	api.Delete("/me/portfolio/:media_id", middleware.NoStore(), auth, h.DeletePortfolioMedia)

	api.Get("/categories", h.ListCategories)
	api.Get("/profiles", h.SearchProfiles)
	api.Get("/profiles/random", h.RandomProfiles)
	api.Get("/profiles/:profile_id", h.PublicProfile)
	api.Get("/profiles/:profile_id/portfolio", h.PublicPortfolio)

	return app
}

func swaggerHandler() fiber.Handler {
	static := adaptor.HTTPHandler(http.StripPrefix("/swagger", http.FileServer(swaggerFiles.HTTP)))
	assets := map[string]bool{
		"swagger-ui.css":                  true,
		"swagger-ui-bundle.js":            true,
		"swagger-ui-standalone-preset.js": true,
		"favicon-16x16.png":               true,
		"favicon-32x32.png":               true,
		"index.css":                       true,
		"oauth2-redirect.html":            true,
	}
	return func(c fiber.Ctx) error {
		name := strings.TrimPrefix(c.Params("*"), "/")
		switch name {
		case "", "index.html":
			c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
			return c.SendString(swaggerIndex)
		case "doc.json":
			c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSONCharsetUTF8)
			return c.Send(docs.Spec())
		default:
			if !assets[name] {
				return fiber.ErrNotFound
			}
			return static(c)
		}
	}
}
