package app_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestSwaggerSpecification(t *testing.T) {
	e := newEnv(t, nil)

	status, body := e.do("GET", "/swagger/doc.json", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)

	var spec struct {
		Paths               map[string]map[string]any `json:"paths"`
		SecurityDefinitions map[string]any            `json:"securityDefinitions"`
	}
	if err := json.Unmarshal(body, &spec); err != nil {
		t.Fatalf("decode spec: %v", err)
	}
	expected := map[string][]string{
		"/api/v1/auth/register":                   {"post"},
		"/api/v1/auth/login":                      {"post"},
		"/api/v1/me":                              {"get"},
		"/api/v1/me/profile":                      {"patch"},
		"/api/v1/me/brand-image":                  {"put", "delete"},
		"/api/v1/me/portfolio":                    {"get", "post"},
		"/api/v1/me/portfolio/{media_id}":         {"delete"},
		"/api/v1/categories":                      {"get"},
		"/api/v1/profiles":                        {"get"},
		"/api/v1/profiles/random":                 {"get"},
		"/api/v1/profiles/{profile_id}":           {"get"},
		"/api/v1/profiles/{profile_id}/portfolio": {"get"},
		"/healthz":                                {"get"},
	}
	for path, methods := range expected {
		ops, ok := spec.Paths[path]
		if !ok {
			t.Fatalf("missing swagger path %s", path)
		}
		for _, m := range methods {
			if _, ok := ops[m]; !ok {
				t.Fatalf("missing method %s %s", m, path)
			}
		}
	}
	if _, ok := spec.SecurityDefinitions["BearerAuth"]; !ok {
		t.Fatalf("missing BearerAuth security definition")
	}

	status, body = e.do("GET", "/swagger/index.html", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if !strings.Contains(strings.ToLower(string(body)), "swagger") {
		t.Fatalf("swagger UI not rendered")
	}

	status, _ = e.do("GET", "/swagger", nil, "", "")
	if status != http.StatusMovedPermanently {
		t.Fatalf("/swagger status = %d", status)
	}
}
