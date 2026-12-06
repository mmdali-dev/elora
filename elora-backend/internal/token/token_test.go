package token

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func testManager() *Manager {
	return NewManager(strings.Repeat("s", 32), "issuer", "audience", time.Hour)
}

func signToken(t *testing.T, secret string, method jwt.SigningMethod, claims jwt.MapClaims) string {
	t.Helper()
	raw, err := jwt.NewWithClaims(method, claims).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestIssueAndParse(t *testing.T) {
	m := testManager()
	raw, expires, err := m.Issue(7)
	if err != nil {
		t.Fatal(err)
	}
	if expires.Before(time.Now()) {
		t.Fatal("expiry in the past")
	}
	id, err := m.Parse(raw)
	if err != nil || id != 7 {
		t.Fatalf("Parse = %d, %v", id, err)
	}
}

func TestParseRejectsBadTokens(t *testing.T) {
	m := testManager()
	now := time.Now()
	base := jwt.MapClaims{
		"sub": "1", "iss": "issuer", "aud": "audience",
		"exp": now.Add(time.Hour).Unix(), "iat": now.Unix(),
	}

	cases := map[string]string{
		"wrong-secret": signToken(t, strings.Repeat("x", 32), jwt.SigningMethodHS256, base),
		"wrong-alg":    signToken(t, strings.Repeat("s", 32), jwt.SigningMethodHS512, base),
		"wrong-issuer": signToken(t, strings.Repeat("s", 32), jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": "1", "iss": "other", "aud": "audience", "exp": now.Add(time.Hour).Unix(), "iat": now.Unix(),
		}),
		"wrong-audience": signToken(t, strings.Repeat("s", 32), jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": "1", "iss": "issuer", "aud": "other", "exp": now.Add(time.Hour).Unix(), "iat": now.Unix(),
		}),
		"missing-exp": signToken(t, strings.Repeat("s", 32), jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": "1", "iss": "issuer", "aud": "audience", "iat": now.Unix(),
		}),
		"future-iat": signToken(t, strings.Repeat("s", 32), jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": "1", "iss": "issuer", "aud": "audience",
			"exp": now.Add(2 * time.Hour).Unix(), "iat": now.Add(time.Hour).Unix(),
		}),
		"bad-sub": signToken(t, strings.Repeat("s", 32), jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": "abc", "iss": "issuer", "aud": "audience",
			"exp": now.Add(time.Hour).Unix(), "iat": now.Unix(),
		}),
		"huge-sub": signToken(t, strings.Repeat("s", 32), jwt.SigningMethodHS256, jwt.MapClaims{
			"sub": "4294967296", "iss": "issuer", "aud": "audience",
			"exp": now.Add(time.Hour).Unix(), "iat": now.Unix(),
		}),
	}
	for name, raw := range cases {
		if _, err := m.Parse(raw); err == nil {
			t.Fatalf("%s accepted", name)
		}
	}

	none, err := jwt.NewWithClaims(jwt.SigningMethodNone, base).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Parse(none); err == nil {
		t.Fatal("alg=none accepted")
	}
}

func TestParseRejectsExpiredAndFutureIssuedTokens(t *testing.T) {
	m := testManager()
	originalNow := m.now

	m.now = func() time.Time { return time.Now().Add(-2 * time.Hour) }
	expired, _, err := m.Issue(1)
	if err != nil {
		t.Fatal(err)
	}
	m.now = originalNow
	if _, err := m.Parse(expired); err == nil {
		t.Fatal("expired token accepted")
	}

	m.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
	future, _, err := m.Issue(1)
	if err != nil {
		t.Fatal(err)
	}
	m.now = originalNow
	if _, err := m.Parse(future); err == nil {
		t.Fatal("future-issued token accepted")
	}
}
