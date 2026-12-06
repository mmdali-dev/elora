package app_test

import (
	"net/http"
	"strings"
	"testing"

	"elora/internal/config"
)

func TestErrorResponses(t *testing.T) {
	e := newEnv(t, nil)

	cases := []struct {
		name        string
		method      string
		path        string
		body        string
		contentType string
		status      int
		code        string
	}{
		{"unknown route", "GET", "/nope", "", "", http.StatusNotFound, "NOT_FOUND"},
		{"wrong method", "GET", "/api/v1/auth/login", "", "", http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED"},
		{"wrong content type", "POST", "/api/v1/auth/register", `{"phone":"+989121234567","password":"a-strong-example-password"}`, "text/plain", http.StatusUnsupportedMediaType, "UNSUPPORTED_MEDIA_TYPE"},
		{"trailing json", "POST", "/api/v1/auth/register", `{"phone":"+989121234567","password":"a-strong-example-password"} {}`, "application/json", http.StatusBadRequest, "VALIDATION_ERROR"},
		{"bad profile id", "GET", "/api/v1/profiles/abc", "", "", http.StatusBadRequest, "VALIDATION_ERROR"},
		{"zero profile id", "GET", "/api/v1/profiles/0", "", "", http.StatusBadRequest, "VALIDATION_ERROR"},
		{"overflow profile id", "GET", "/api/v1/profiles/99999999999", "", "", http.StatusBadRequest, "VALIDATION_ERROR"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body []byte
			if tc.body != "" {
				body = []byte(tc.body)
			}
			status, out := e.do(tc.method, tc.path, body, tc.contentType, "")
			mustStatus(t, status, tc.status, out)
			if got := errorCode(t, out); got != tc.code {
				t.Fatalf("error code = %q, want %q: %s", got, tc.code, out)
			}
		})
	}

	status, body := e.do("POST", "/api/v1/auth/register", []byte(strings.Repeat("x", 6<<20)), "application/json", "")
	mustStatus(t, status, http.StatusRequestEntityTooLarge, body)
	if errorCode(t, body) != "PAYLOAD_TOO_LARGE" {
		t.Fatalf("unexpected body: %s", body)
	}
}

func TestSwaggerStaticAssets(t *testing.T) {
	e := newEnv(t, nil)
	for _, path := range []string{
		"/swagger/", "/swagger/index.html", "/swagger/swagger-ui.css",
		"/swagger/swagger-ui-bundle.js", "/swagger/doc.json",
	} {
		status, body := e.do("GET", path, nil, "", "")
		mustStatus(t, status, http.StatusOK, body)
		if len(body) == 0 {
			t.Fatalf("%s returned empty body", path)
		}
	}
	status, body := e.do("GET", "/swagger/../README.md", nil, "", "")
	if status != http.StatusNotFound {
		t.Fatalf("swagger traversal status = %d: %s", status, body)
	}
}

func TestHealthReportsDatabaseFailure(t *testing.T) {
	e := newEnv(t, nil)
	sqlDB, err := e.db.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := sqlDB.Close(); err != nil {
		t.Fatal(err)
	}
	status, body := e.do("GET", "/healthz", nil, "", "")
	mustStatus(t, status, http.StatusServiceUnavailable, body)
	if errorCode(t, body) != "UNAVAILABLE" {
		t.Fatalf("unexpected error: %s", body)
	}
}

func TestCategoriesAndAuthenticatedPaginationErrors(t *testing.T) {
	e := newEnv(t, nil)
	status, body := e.do("GET", "/api/v1/categories", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if len(listValue(t, body)) < 10 {
		t.Fatalf("expected seeded categories: %s", body)
	}

	token, _ := e.register("+989121234567")
	for _, query := range []string{"page=0", "limit=101", "page=abc"} {
		status, body = e.do("GET", "/api/v1/me/portfolio?"+query, nil, "", token)
		mustStatus(t, status, http.StatusBadRequest, body)
	}
	status, body = e.do("PATCH", "/api/v1/me/profile", []byte(`{}`), "text/plain", token)
	mustStatus(t, status, http.StatusUnsupportedMediaType, body)
	status, body = e.do("DELETE", "/api/v1/me/brand-image", nil, "", "")
	mustStatus(t, status, http.StatusUnauthorized, body)
}

func TestRegisterRateLimit(t *testing.T) {
	e := newEnv(t, func(c *config.Config) {
		c.RateLimitRegisterPerMinute = 1
	})
	status, body := e.json("POST", "/api/v1/auth/register", map[string]string{
		"phone": "+989121234567", "password": testPassword,
	}, "")
	mustStatus(t, status, http.StatusCreated, body)
	status, body = e.json("POST", "/api/v1/auth/register", map[string]string{
		"phone": "+989121234568", "password": testPassword,
	}, "")
	mustStatus(t, status, http.StatusTooManyRequests, body)
	if errorCode(t, body) != "RATE_LIMITED" {
		t.Fatalf("unexpected error: %s", body)
	}
}

func TestAdditionalEndpointEdges(t *testing.T) {
	e := newEnv(t, nil)
	token, account := e.register("+989121234567")
	profileID := uint(account["profile"].(map[string]any)["id"].(float64))

	for _, path := range []string{
		"/api/v1/profiles/random?page=0",
		"/api/v1/profiles/random?limit=101",
		"/api/v1/profiles/" + itoa(profileID) + "/portfolio?page=0",
		"/api/v1/profiles/" + itoa(profileID) + "/portfolio?limit=101",
	} {
		status, body := e.do("GET", path, nil, "", "")
		mustStatus(t, status, http.StatusBadRequest, body)
	}

	for _, id := range []string{"0", "abc", "99999999999"} {
		status, body := e.do("DELETE", "/api/v1/me/portfolio/"+id, nil, "", token)
		mustStatus(t, status, http.StatusBadRequest, body)
	}

	status, body := e.uploadPut("/api/v1/me/brand-image", token, nil)
	mustStatus(t, status, http.StatusBadRequest, body)
	status, body = e.do("POST", "/api/v1/me/portfolio", []byte("--x--"), "multipart/mixed; boundary=x", token)
	mustStatus(t, status, http.StatusUnsupportedMediaType, body)

	status, body = e.json("PATCH", "/api/v1/me/profile", map[string]any{
		"business_phone": "not-a-phone",
	}, token)
	mustStatus(t, status, http.StatusBadRequest, body)
}

func TestRandomAndPortfolioWithNoRows(t *testing.T) {
	e := newEnv(t, nil)
	status, body := e.do("GET", "/api/v1/profiles/random?page=1&limit=5", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if len(listValue(t, body)) != 0 {
		t.Fatalf("expected empty random result: %s", body)
	}
	meta := metaMap(t, body)
	if meta["total"].(float64) != 0 || meta["total_pages"].(float64) != 0 || meta["seed"] == "" {
		t.Fatalf("unexpected empty random meta: %v", meta)
	}

	token, account := e.register("+989121234567")
	profileID := uint(account["profile"].(map[string]any)["id"].(float64))
	status, body = e.json("PATCH", "/api/v1/me/profile", map[string]any{
		"display_name": "Empty Portfolio",
	}, token)
	mustStatus(t, status, http.StatusOK, body)
	status, body = e.do("GET", "/api/v1/profiles/"+itoa(profileID)+"/portfolio", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if len(listValue(t, body)) != 0 || metaMap(t, body)["total"].(float64) != 0 {
		t.Fatalf("expected empty portfolio: %s", body)
	}
}
