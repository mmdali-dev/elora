package middleware

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func TestBodyLimit(t *testing.T) {
	app := fiber.New()
	app.Use(BodyLimit(10))
	app.Post("/", func(c fiber.Ctx) error { return c.SendString("ok") })

	req := httptest.NewRequest("POST", "/", strings.NewReader("aaaaaaaaaaa"))
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d", resp.StatusCode)
	}

	req = httptest.NewRequest("POST", "/", strings.NewReader("ok"))
	resp, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestRequestIDAndRecovery(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler(log)})
	app.Use(RequestID())
	app.Use(Recover(log))
	app.Get("/ok", func(c fiber.Ctx) error { return c.SendString("ok") })
	app.Get("/panic", func(c fiber.Ctx) error { panic("boom") })

	req := httptest.NewRequest("GET", "/ok", nil)
	req.Header.Set("X-Request-ID", "test-request-id")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.Header.Get("X-Request-ID") != "test-request-id" {
		t.Fatalf("request id header = %q", resp.Header.Get("X-Request-ID"))
	}

	req = httptest.NewRequest("GET", "/ok", nil)
	req.Header.Set("X-Request-ID", "bad id with spaces")
	resp, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	generated := resp.Header.Get("X-Request-ID")
	if generated == "" || generated == "bad id with spaces" {
		t.Fatalf("invalid request id not replaced: %q", generated)
	}

	req = httptest.NewRequest("GET", "/panic", nil)
	resp, err = app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("panic status = %d", resp.StatusCode)
	}
}
