package app_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"elora/internal/app"
	"elora/internal/config"
	"elora/internal/database"
	"elora/internal/storage"
)

const testPassword = "a-strong-example-password"

type testEnv struct {
	t     testing.TB
	app   *fiber.App
	db    *gorm.DB
	cfg   *config.Config
	store *storage.Local
	dir   string
}

func newEnv(t testing.TB, mutate func(*config.Config)) *testEnv {
	t.Helper()
	dir := t.TempDir()
	cfg := &config.Config{
		AppEnv:                     "test",
		HTTPAddr:                   ":0",
		ReadTimeout:                5 * time.Second,
		WriteTimeout:               10 * time.Second,
		IdleTimeout:                10 * time.Second,
		ShutdownTimeout:            time.Second,
		HTTPConcurrency:            256,
		DatabasePath:               filepath.Join(dir, "test.db"),
		StorageDir:                 filepath.Join(dir, "uploads"),
		MediaBasePath:              "/media",
		JWTSecret:                  strings.Repeat("s", 32),
		JWTIssuer:                  "elora-test",
		JWTAudience:                "elora-test-clients",
		AccessTokenTTL:             time.Hour,
		BcryptCost:                 10,
		DefaultPhoneRegion:         "IR",
		MaxImageBytes:              1 << 20,
		MaxVideoBytes:              2 << 20,
		MaxRequestBytes:            5 << 20,
		RateLimitLoginPerMinute:    1000,
		RateLimitRegisterPerMinute: 1000,
	}
	if mutate != nil {
		mutate(cfg)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("config validate: %v", err)
	}

	db, err := database.Open(cfg)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := database.Seed(db); err != nil {
		t.Fatalf("seed: %v", err)
	}
	store, err := storage.New(cfg.StorageDir, cfg.MediaBasePath)
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	httpApp := app.New(cfg, db, store, log)
	t.Cleanup(func() {
		if sqlDB, err := db.DB(); err == nil {
			_ = sqlDB.Close()
		}
	})
	return &testEnv{t: t, app: httpApp, db: db, cfg: cfg, store: store, dir: dir}
}

func (e *testEnv) do(method, path string, body []byte, contentType, token string) (int, []byte) {
	e.t.Helper()
	status, out, _ := e.doHeaders(method, path, body, contentType, token)
	return status, out
}

func (e *testEnv) doHeaders(method, path string, body []byte, contentType, token string) (int, []byte, http.Header) {
	e.t.Helper()
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := e.app.Test(req, fiber.TestConfig{Timeout: 30 * time.Second, FailOnTimeout: true})
	if err != nil {
		e.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	out, err := io.ReadAll(resp.Body)
	if err != nil {
		e.t.Fatalf("read response: %v", err)
	}
	return resp.StatusCode, out, resp.Header.Clone()
}

func (e *testEnv) json(method, path string, payload any, token string) (int, []byte) {
	e.t.Helper()
	var body []byte
	if payload != nil {
		var err error
		body, err = json.Marshal(payload)
		if err != nil {
			e.t.Fatalf("marshal: %v", err)
		}
	}
	return e.do(method, path, body, "application/json", token)
}

func (e *testEnv) register(phone string) (string, map[string]any) {
	e.t.Helper()
	return e.registerWith(phone, testPassword)
}

func (e *testEnv) registerWith(phone, password string) (string, map[string]any) {
	e.t.Helper()
	status, body := e.json("POST", "/api/v1/auth/register", map[string]string{
		"phone": phone, "password": password,
	}, "")
	mustStatus(e.t, status, http.StatusCreated, body)
	data := dataMap(e.t, body)
	token, _ := data["access_token"].(string)
	if token == "" {
		e.t.Fatalf("missing access token: %s", body)
	}
	account, _ := data["account"].(map[string]any)
	return token, account
}

func (e *testEnv) createProfile(phone, displayName string) (string, uint) {
	e.t.Helper()
	token, _ := e.register(phone)
	status, body := e.json("PATCH", "/api/v1/me/profile", map[string]any{
		"display_name": displayName,
	}, token)
	mustStatus(e.t, status, http.StatusOK, body)
	profile := dataMap(e.t, body)
	return token, uint(profile["id"].(float64))
}

func (e *testEnv) categoryIDs() []int64 {
	e.t.Helper()
	status, body := e.do("GET", "/api/v1/categories", nil, "", "")
	mustStatus(e.t, status, http.StatusOK, body)
	list := listValue(e.t, body)
	out := make([]int64, 0, len(list))
	for _, item := range list {
		m := item.(map[string]any)
		out = append(out, int64(m["id"].(float64)))
	}
	return out
}

type uploadPart struct {
	Field       string
	Filename    string
	Content     []byte
	ContentType string
}

func multipartBody(t testing.TB, parts []uploadPart, fields map[string]string) ([]byte, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := w.WriteField(k, v); err != nil {
			t.Fatalf("write field: %v", err)
		}
	}
	for _, p := range parts {
		h := make(map[string][]string)
		h["Content-Disposition"] = []string{fmt.Sprintf(`form-data; name="%s"; filename="%s"`, p.Field, p.Filename)}
		if p.ContentType != "" {
			h["Content-Type"] = []string{p.ContentType}
		}
		part, err := w.CreatePart(h)
		if err != nil {
			t.Fatalf("create part: %v", err)
		}
		if _, err := part.Write(p.Content); err != nil {
			t.Fatalf("write part: %v", err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	return buf.Bytes(), w.FormDataContentType()
}

func (e *testEnv) upload(path, token string, parts []uploadPart, fields map[string]string) (int, []byte) {
	e.t.Helper()
	body, contentType := multipartBody(e.t, parts, fields)
	return e.do("POST", path, body, contentType, token)
}

func (e *testEnv) uploadPut(path, token string, parts []uploadPart) (int, []byte) {
	e.t.Helper()
	body, contentType := multipartBody(e.t, parts, nil)
	return e.do("PUT", path, body, contentType, token)
}

func mustStatus(t testing.TB, got, want int, body []byte) {
	t.Helper()
	if got != want {
		t.Fatalf("status = %d, want %d; body=%s", got, want, body)
	}
}

func decodeMap(t testing.TB, body []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(body, &m); err != nil {
		t.Fatalf("decode json: %v; body=%s", err, body)
	}
	return m
}

func dataMap(t testing.TB, body []byte) map[string]any {
	t.Helper()
	m := decodeMap(t, body)
	data, ok := m["data"].(map[string]any)
	if !ok {
		t.Fatalf("missing data object; body=%s", body)
	}
	return data
}

func listValue(t testing.TB, body []byte) []any {
	t.Helper()
	m := decodeMap(t, body)
	data, ok := m["data"].([]any)
	if !ok {
		t.Fatalf("missing data array; body=%s", body)
	}
	return data
}

func metaMap(t testing.TB, body []byte) map[string]any {
	t.Helper()
	m := decodeMap(t, body)
	meta, ok := m["meta"].(map[string]any)
	if !ok {
		t.Fatalf("missing meta; body=%s", body)
	}
	return meta
}

func errorCode(t testing.TB, body []byte) string {
	t.Helper()
	m := decodeMap(t, body)
	e, ok := m["error"].(map[string]any)
	if !ok {
		t.Fatalf("missing error; body=%s", body)
	}
	code, _ := e["code"].(string)
	return code
}
