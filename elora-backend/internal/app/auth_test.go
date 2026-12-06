package app_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"elora/internal/config"
	"elora/internal/token"
)

func TestRegisterLoginAndCanonicalPhone(t *testing.T) {
	e := newEnv(t, nil)

	_, account := e.register("09121234567")
	if account["phone"] != "+989121234567" {
		t.Fatalf("canonical phone = %v", account["phone"])
	}
	if _, ok := account["password_hash"]; ok {
		t.Fatal("password hash leaked")
	}
	profile := account["profile"].(map[string]any)
	if profile["display_name"] != "" {
		t.Fatalf("new profile should be empty, got %v", profile["display_name"])
	}

	status, body := e.json("POST", "/api/v1/auth/register", map[string]string{
		"phone": "+989121234567", "password": testPassword,
	}, "")
	mustStatus(t, status, http.StatusConflict, body)
	if errorCode(t, body) != "CONFLICT" {
		t.Fatalf("unexpected error: %s", body)
	}

	status, body = e.json("POST", "/api/v1/auth/login", map[string]string{
		"phone": "09121234567", "password": testPassword,
	}, "")
	mustStatus(t, status, http.StatusOK, body)
	loginData := dataMap(t, body)
	if loginData["token_type"] != "Bearer" {
		t.Fatalf("token type = %v", loginData["token_type"])
	}
	if loginData["access_token"] == "" {
		t.Fatal("empty access token")
	}

	status, body = e.json("GET", "/api/v1/me", nil, loginData["access_token"].(string))
	mustStatus(t, status, http.StatusOK, body)
	if dataMap(t, body)["phone"] != "+989121234567" {
		t.Fatalf("me phone mismatch: %s", body)
	}
}

func TestLoginGenericErrors(t *testing.T) {
	e := newEnv(t, nil)
	e.register("+989121234567")

	status, body := e.json("POST", "/api/v1/auth/login", map[string]string{
		"phone": "+989121234567", "password": "wrong-password-123",
	}, "")
	mustStatus(t, status, http.StatusUnauthorized, body)
	wrongPass := decodeMap(t, body)["error"].(map[string]any)["message"]

	status, body = e.json("POST", "/api/v1/auth/login", map[string]string{
		"phone": "+989129999999", "password": "wrong-password-123",
	}, "")
	mustStatus(t, status, http.StatusUnauthorized, body)
	unknown := decodeMap(t, body)["error"].(map[string]any)["message"]
	if wrongPass != unknown {
		t.Fatalf("login errors differ: %v vs %v", wrongPass, unknown)
	}

	status, body = e.json("POST", "/api/v1/auth/login", map[string]string{
		"phone": "+989121234567", "password": strings.Repeat("x", 73),
	}, "")
	mustStatus(t, status, http.StatusUnauthorized, body)
}

func TestRegistrationValidation(t *testing.T) {
	e := newEnv(t, nil)
	cases := []map[string]string{
		{"phone": "not-a-phone", "password": testPassword},
		{"phone": "+989121234567", "password": "short"},
		{"phone": "+989121234567", "password": strings.Repeat("x", 73)},
	}
	for _, c := range cases {
		status, body := e.json("POST", "/api/v1/auth/register", c, "")
		mustStatus(t, status, http.StatusBadRequest, body)
		if errorCode(t, body) != "VALIDATION_ERROR" {
			t.Fatalf("unexpected error for %v: %s", c, body)
		}
	}
	status, body := e.json("POST", "/api/v1/auth/register", map[string]any{
		"phone": "+989121234567", "password": testPassword, "extra": "rejected",
	}, "")
	mustStatus(t, status, http.StatusBadRequest, body)
}

func TestJWTValidation(t *testing.T) {
	e := newEnv(t, nil)
	tokenValue, _ := e.register("+989121234567")

	status, body := e.do("GET", "/api/v1/me", nil, "", "")
	mustStatus(t, status, http.StatusUnauthorized, body)

	status, body = e.do("GET", "/api/v1/me", nil, "", "not-a-jwt")
	mustStatus(t, status, http.StatusUnauthorized, body)

	manager := token.NewManager(e.cfg.JWTSecret, e.cfg.JWTIssuer, e.cfg.JWTAudience, time.Hour)
	userID := uint(1)

	expired := signedToken(t, e.cfg.JWTSecret, jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "1", "iss": e.cfg.JWTIssuer, "aud": e.cfg.JWTAudience,
		"exp": time.Now().Add(-time.Hour).Unix(), "iat": time.Now().Add(-2 * time.Hour).Unix(),
	})
	status, body = e.do("GET", "/api/v1/me", nil, "", expired)
	mustStatus(t, status, http.StatusUnauthorized, body)

	wrongAlg := signedToken(t, e.cfg.JWTSecret, jwt.SigningMethodHS512, jwt.MapClaims{
		"sub": "1", "iss": e.cfg.JWTIssuer, "aud": e.cfg.JWTAudience,
		"exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(),
	})
	status, body = e.do("GET", "/api/v1/me", nil, "", wrongAlg)
	mustStatus(t, status, http.StatusUnauthorized, body)

	wrongSecret := signedToken(t, strings.Repeat("x", 32), jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "1", "iss": e.cfg.JWTIssuer, "aud": e.cfg.JWTAudience,
		"exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(),
	})
	status, body = e.do("GET", "/api/v1/me", nil, "", wrongSecret)
	mustStatus(t, status, http.StatusUnauthorized, body)

	wrongIssuer := signedToken(t, e.cfg.JWTSecret, jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "1", "iss": "other", "aud": e.cfg.JWTAudience,
		"exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(),
	})
	status, body = e.do("GET", "/api/v1/me", nil, "", wrongIssuer)
	mustStatus(t, status, http.StatusUnauthorized, body)

	wrongAudience := signedToken(t, e.cfg.JWTSecret, jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "1", "iss": e.cfg.JWTIssuer, "aud": "other",
		"exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(),
	})
	status, body = e.do("GET", "/api/v1/me", nil, "", wrongAudience)
	mustStatus(t, status, http.StatusUnauthorized, body)

	noneAlg, err := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{
		"sub": "1", "iss": e.cfg.JWTIssuer, "aud": e.cfg.JWTAudience,
		"exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(),
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	status, body = e.do("GET", "/api/v1/me", nil, "", noneAlg)
	mustStatus(t, status, http.StatusUnauthorized, body)

	noExpiry := signedToken(t, e.cfg.JWTSecret, jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "1", "iss": e.cfg.JWTIssuer, "aud": e.cfg.JWTAudience,
		"iat": time.Now().Unix(),
	})
	status, body = e.do("GET", "/api/v1/me", nil, "", noExpiry)
	mustStatus(t, status, http.StatusUnauthorized, body)

	futureIssuedAt := signedToken(t, e.cfg.JWTSecret, jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "1", "iss": e.cfg.JWTIssuer, "aud": e.cfg.JWTAudience,
		"exp": time.Now().Add(2 * time.Hour).Unix(), "iat": time.Now().Add(time.Hour).Unix(),
	})
	status, body = e.do("GET", "/api/v1/me", nil, "", futureIssuedAt)
	mustStatus(t, status, http.StatusUnauthorized, body)

	nonNumericSubject := signedToken(t, e.cfg.JWTSecret, jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "abc", "iss": e.cfg.JWTIssuer, "aud": e.cfg.JWTAudience,
		"exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(),
	})
	status, body = e.do("GET", "/api/v1/me", nil, "", nonNumericSubject)
	mustStatus(t, status, http.StatusUnauthorized, body)

	unknownUser := signedToken(t, e.cfg.JWTSecret, jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "999", "iss": e.cfg.JWTIssuer, "aud": e.cfg.JWTAudience,
		"exp": time.Now().Add(time.Hour).Unix(), "iat": time.Now().Unix(),
	})
	status, body = e.do("GET", "/api/v1/me", nil, "", unknownUser)
	mustStatus(t, status, http.StatusUnauthorized, body)

	// Valid token still works.
	status, body = e.do("GET", "/api/v1/me", nil, "", tokenValue)
	mustStatus(t, status, http.StatusOK, body)

	valid, _, err := manager.Issue(userID)
	if err != nil {
		t.Fatal(err)
	}
	status, body = e.do("GET", "/api/v1/me", nil, "", valid)
	mustStatus(t, status, http.StatusOK, body)
}

func TestSecurityHeadersAndNoStore(t *testing.T) {
	e := newEnv(t, nil)
	status, body, headers := e.doHeaders("POST", "/api/v1/auth/register", []byte(`{"phone":"+989121234567","password":"a-strong-example-password"}`), "application/json", "")
	mustStatus(t, status, http.StatusCreated, body)
	if headers.Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control = %q", headers.Get("Cache-Control"))
	}
	if headers.Get("X-Content-Type-Options") != "nosniff" || headers.Get("X-Frame-Options") != "DENY" {
		t.Fatalf("missing security headers: %v", headers)
	}
	if headers.Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("Referrer-Policy = %q", headers.Get("Referrer-Policy"))
	}
}

func TestCORSConfigured(t *testing.T) {
	e := newEnv(t, func(c *config.Config) {
		c.CORSOrigins = []string{"https://example.com"}
	})
	req := httptest.NewRequest("OPTIONS", "/api/v1/profiles", nil)
	req.Header.Set("Origin", "https://example.com")
	req.Header.Set("Access-Control-Request-Method", "GET")
	resp, err := e.app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.Header.Get("Access-Control-Allow-Origin") != "https://example.com" {
		t.Fatalf("CORS header = %q", resp.Header.Get("Access-Control-Allow-Origin"))
	}
}

func signedToken(t testing.TB, secret string, method jwt.SigningMethod, claims jwt.MapClaims) string {
	t.Helper()
	raw, err := jwt.NewWithClaims(method, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return raw
}

func TestLoginRateLimit(t *testing.T) {
	e := newEnv(t, func(c *config.Config) {
		c.RateLimitLoginPerMinute = 2
	})
	e.register("+989121234567")

	status, body := e.json("POST", "/api/v1/auth/login", map[string]string{
		"phone": "+989121234567", "password": testPassword,
	}, "")
	mustStatus(t, status, http.StatusOK, body)
	status, body = e.json("POST", "/api/v1/auth/login", map[string]string{
		"phone": "+989121234567", "password": testPassword,
	}, "")
	mustStatus(t, status, http.StatusOK, body)
	status, body = e.json("POST", "/api/v1/auth/login", map[string]string{
		"phone": "+989121234567", "password": testPassword,
	}, "")
	mustStatus(t, status, http.StatusTooManyRequests, body)
	if errorCode(t, body) != "RATE_LIMITED" {
		t.Fatalf("unexpected error: %s", body)
	}
}
