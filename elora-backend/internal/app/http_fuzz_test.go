package app_test

import (
	"bytes"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
)

func FuzzHTTPRequests(f *testing.F) {
	e := newEnv(f, nil)
	for _, seed := range []struct {
		method string
		path   string
		body   string
	}{
		{"GET", "/healthz", ""},
		{"GET", "/api/v1/profiles?q=x", ""},
		{"GET", "/api/v1/profiles/random?seed=42", ""},
		{"POST", "/api/v1/auth/register", `{}`},
		{"POST", "/api/v1/auth/login", `{"phone":"x","password":"y"}`},
		{"PATCH", "/api/v1/me/profile", `null`},
		{"GET", "/media/../../etc/passwd", ""},
		{"GET", "/swagger/../README.md", ""},
	} {
		f.Add(seed.method, seed.path, []byte(seed.body))
	}
	f.Fuzz(func(t *testing.T, method, path string, body []byte) {
		switch method {
		case "GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD":
		default:
			method = "GET"
		}
		if len(body) > 4096 {
			body = body[:4096]
		}
		if !strings.HasPrefix(path, "/") {
			path = "/" + path
		}
		if len(path) > 512 {
			path = path[:512]
		}
		if _, err := url.ParseRequestURI(path); err != nil {
			path = "/"
		}

		req := httptest.NewRequest(method, path, bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := e.app.Test(req, fiber.TestConfig{Timeout: 2 * time.Second})
		if err != nil {
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode < 100 || resp.StatusCode > 599 {
			t.Fatalf("invalid status %d for %s %s", resp.StatusCode, method, path)
		}
	})
}
