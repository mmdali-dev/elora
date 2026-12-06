package app_test

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"elora/internal/config"
)

func TestProtectedEndpointsRequireAuth(t *testing.T) {
	e := newEnv(t, nil)
	cases := []struct {
		method string
		path   string
	}{
		{"GET", "/api/v1/me"},
		{"PATCH", "/api/v1/me/profile"},
		{"PUT", "/api/v1/me/brand-image"},
		{"DELETE", "/api/v1/me/brand-image"},
		{"GET", "/api/v1/me/portfolio"},
		{"POST", "/api/v1/me/portfolio"},
		{"DELETE", "/api/v1/me/portfolio/1"},
	}
	for _, tc := range cases {
		status, body := e.do(tc.method, tc.path, nil, "", "")
		mustStatus(t, status, http.StatusUnauthorized, body)
		if errorCode(t, body) != "UNAUTHORIZED" {
			t.Fatalf("%s %s: unexpected error: %s", tc.method, tc.path, body)
		}
	}
}

func TestMalformedJSONAndPortfolioMediaLimits(t *testing.T) {
	e := newEnv(t, func(c *config.Config) {
		c.MaxImageBytes = 1024
		c.MaxVideoBytes = 1 << 20
		c.MaxRequestBytes = 3 << 20
	})
	token, _ := e.register("+989121234567")

	status, body := e.do("POST", "/api/v1/auth/register", []byte(`{"phone":`), "application/json", "")
	mustStatus(t, status, http.StatusBadRequest, body)
	if errorCode(t, body) != "VALIDATION_ERROR" {
		t.Fatalf("unexpected malformed-json error: %s", body)
	}

	status, body = e.upload("/api/v1/me/portfolio", token, []uploadPart{
		{Field: "file", Filename: "anim.gif", Content: gifBytes(t), ContentType: "image/gif"},
	}, nil)
	mustStatus(t, status, http.StatusUnsupportedMediaType, body)

	bigPNG := pngBytes(t, 120, 120, true)
	if len(bigPNG) <= 1024 {
		t.Fatalf("test image too small: %d", len(bigPNG))
	}
	status, body = e.upload("/api/v1/me/portfolio", token, []uploadPart{
		{Field: "file", Filename: "big.png", Content: bigPNG, ContentType: "image/png"},
	}, nil)
	mustStatus(t, status, http.StatusRequestEntityTooLarge, body)

	status, body = e.do("GET", "/api/v1/me/portfolio?page=99&limit=20", nil, "", token)
	mustStatus(t, status, http.StatusOK, body)
	if len(listValue(t, body)) != 0 || metaMap(t, body)["total"].(float64) != 0 {
		t.Fatalf("unexpected empty portfolio page: %s", body)
	}
}

func TestInternalErrorsAreGeneric(t *testing.T) {
	e := newEnv(t, nil)
	sqlDB, err := e.db.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}

	status, body := e.do("GET", "/api/v1/categories", nil, "", "")
	mustStatus(t, status, http.StatusInternalServerError, body)
	if errorCode(t, body) != "INTERNAL_ERROR" {
		t.Fatalf("unexpected error code: %s", body)
	}
	text := strings.ToLower(string(body))
	for _, leak := range []string{"sql", "sqlite", "database is closed", "elora"} {
		if strings.Contains(text, leak) {
			t.Fatalf("internal error leaked %q: %s", leak, body)
		}
	}
}

func TestBrandReplacementKeepsOldFileWhenDatabaseFails(t *testing.T) {
	e := newEnv(t, nil)
	token, account := e.register("+989121234567")
	profileID := uint(account["profile"].(map[string]any)["id"].(float64))

	status, body := e.uploadPut("/api/v1/me/brand-image", token, []uploadPart{
		{Field: "file", Filename: "first.png", Content: pngBytes(t, 4, 4, false), ContentType: "image/png"},
	})
	mustStatus(t, status, http.StatusOK, body)
	oldPath := e.resolveURL(t, dataMap(t, body)["brand_image"].(map[string]any)["url"].(string))

	if err := e.db.Exec("DELETE FROM business_profiles WHERE id = ?", profileID).Error; err != nil {
		t.Fatal(err)
	}
	status, body = e.uploadPut("/api/v1/me/brand-image", token, []uploadPart{
		{Field: "file", Filename: "second.png", Content: pngBytes(t, 4, 4, false), ContentType: "image/png"},
	})
	mustStatus(t, status, http.StatusNotFound, body)
	if _, err := os.Stat(oldPath); err != nil {
		t.Fatalf("old brand file removed after failed replacement: %v", err)
	}
	if files := e.storageFiles(t); files != 1 {
		t.Fatalf("failed replacement left %d files, want 1", files)
	}
}
