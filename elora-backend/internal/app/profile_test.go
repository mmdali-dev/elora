package app_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
)

func (e *testEnv) meProfile(token string) map[string]any {
	e.t.Helper()
	status, body := e.do("GET", "/api/v1/me", nil, "", token)
	mustStatus(e.t, status, http.StatusOK, body)
	return dataMap(e.t, body)["profile"].(map[string]any)
}

func TestProfilePatchSemantics(t *testing.T) {
	e := newEnv(t, nil)
	token, _ := e.register("+989121234567")
	ids := e.categoryIDs()

	status, body := e.json("PATCH", "/api/v1/me/profile", map[string]any{
		"display_name":   "Example Studio",
		"business_phone": "02112345678",
		"bio":            "A short introduction.",
		"category_ids":   []int64{ids[0], ids[1]},
	}, token)
	mustStatus(t, status, http.StatusOK, body)
	profile := dataMap(t, body)
	if profile["display_name"] != "Example Studio" {
		t.Fatalf("display name = %v", profile["display_name"])
	}
	if profile["business_phone"] != "+982112345678" {
		t.Fatalf("business phone = %v", profile["business_phone"])
	}
	if got := len(profile["categories"].([]any)); got != 2 {
		t.Fatalf("categories = %d", got)
	}

	status, body = e.json("PATCH", "/api/v1/me/profile", map[string]any{}, token)
	mustStatus(t, status, http.StatusOK, body)
	if dataMap(t, body)["display_name"] != "Example Studio" {
		t.Fatalf("empty patch changed profile: %s", body)
	}

	// Omitted fields stay unchanged.
	status, body = e.json("PATCH", "/api/v1/me/profile", map[string]any{"bio": "Updated bio."}, token)
	mustStatus(t, status, http.StatusOK, body)
	profile = dataMap(t, body)
	if profile["display_name"] != "Example Studio" || profile["business_phone"] != "+982112345678" {
		t.Fatalf("omitted fields overwritten: %s", body)
	}
	if profile["bio"] != "Updated bio." {
		t.Fatalf("bio = %v", profile["bio"])
	}
	if got := len(profile["categories"].([]any)); got != 2 {
		t.Fatalf("categories changed on omitted field: %d", got)
	}

	// Empty category_ids clears the set.
	status, body = e.json("PATCH", "/api/v1/me/profile", map[string]any{"category_ids": []int64{}}, token)
	mustStatus(t, status, http.StatusOK, body)
	if got := len(dataMap(t, body)["categories"].([]any)); got != 0 {
		t.Fatalf("categories not cleared: %d", got)
	}

	// Empty bio and business phone clear values.
	status, body = e.json("PATCH", "/api/v1/me/profile", map[string]any{
		"bio": "", "business_phone": "",
	}, token)
	mustStatus(t, status, http.StatusOK, body)
	profile = dataMap(t, body)
	if profile["bio"] != "" || profile["business_phone"] != "" {
		t.Fatalf("empty values not cleared: %s", body)
	}

	// Empty display name makes the profile undiscoverable.
	status, body = e.json("PATCH", "/api/v1/me/profile", map[string]any{"display_name": "   "}, token)
	mustStatus(t, status, http.StatusOK, body)
	if dataMap(t, body)["display_name"] != "" {
		t.Fatalf("display name not trimmed: %s", body)
	}
}

func TestProfilePatchValidationAndRollback(t *testing.T) {
	e := newEnv(t, nil)
	token, _ := e.register("+989121234567")
	ids := e.categoryIDs()

	status, body := e.json("PATCH", "/api/v1/me/profile", map[string]any{
		"display_name": "Original", "category_ids": []int64{ids[0]},
	}, token)
	mustStatus(t, status, http.StatusOK, body)

	status, body = e.json("PATCH", "/api/v1/me/profile", map[string]any{
		"display_name": "Changed", "category_ids": []int64{999999},
	}, token)
	mustStatus(t, status, http.StatusBadRequest, body)
	if errorCode(t, body) != "VALIDATION_ERROR" {
		t.Fatalf("unexpected error: %s", body)
	}
	profile := e.meProfile(token)
	if profile["display_name"] != "Original" {
		t.Fatalf("partial update leaked: %v", profile["display_name"])
	}
	if got := len(profile["categories"].([]any)); got != 1 {
		t.Fatalf("categories changed on rollback: %d", got)
	}

	invalid := []map[string]any{
		{"unsupported": "x"},
		{"display_name": nil},
		{"bio": nil},
		{"category_ids": nil},
		{"display_name": 123},
		{"category_ids": []int64{1, 1}},
		{"category_ids": []int64{0}},
		{"category_ids": []int64{-3}},
		{"category_ids": []string{"x"}},
		{"category_ids": make([]int64, 51)},
	}
	for _, payload := range invalid {
		status, body = e.json("PATCH", "/api/v1/me/profile", payload, token)
		mustStatus(t, status, http.StatusBadRequest, body)
	}
	status, body = e.do("PATCH", "/api/v1/me/profile", []byte("null"), "application/json", token)
	mustStatus(t, status, http.StatusBadRequest, body)

	// Too-long values.
	status, body = e.json("PATCH", "/api/v1/me/profile", map[string]any{
		"display_name": strings.Repeat("a", 101),
	}, token)
	mustStatus(t, status, http.StatusBadRequest, body)
	status, body = e.json("PATCH", "/api/v1/me/profile", map[string]any{
		"bio": strings.Repeat("b", 2001),
	}, token)
	mustStatus(t, status, http.StatusBadRequest, body)
}

func TestPublicResponsesDoNotLeakAccountFields(t *testing.T) {
	e := newEnv(t, nil)
	token, account := e.register("+989121234567")
	loginPhone := account["phone"].(string)
	profileID := uint(account["profile"].(map[string]any)["id"].(float64))

	status, body := e.json("PATCH", "/api/v1/me/profile", map[string]any{
		"display_name": "Leak Check Studio", "business_phone": "02112345678",
	}, token)
	mustStatus(t, status, http.StatusOK, body)

	status, body = e.do("GET", "/api/v1/profiles/"+itoa(profileID), nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	text := string(body)
	if strings.Contains(text, loginPhone) || strings.Contains(text, "password") || strings.Contains(text, "user_id") {
		t.Fatalf("public profile leaked private fields: %s", body)
	}
	if !strings.Contains(text, "+982112345678") {
		t.Fatalf("business phone missing: %s", body)
	}

	status, body = e.do("GET", "/api/v1/profiles?q=Leak", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if strings.Contains(string(body), loginPhone) || strings.Contains(string(body), "user_id") {
		t.Fatalf("public search leaked private fields: %s", body)
	}

	status, body = e.do("GET", "/api/v1/me", nil, "", token)
	mustStatus(t, status, http.StatusOK, body)
	if !strings.Contains(string(body), loginPhone) {
		t.Fatalf("private account should include login phone: %s", body)
	}
	if strings.Contains(string(body), "password_hash") || strings.Contains(string(body), "$2a$") {
		t.Fatalf("private account leaked password hash: %s", body)
	}
}

func TestIncompleteProfilesExcludedFromPublicEndpoints(t *testing.T) {
	e := newEnv(t, nil)
	_, account := e.register("+989121234567")
	incompleteID := uint(account["profile"].(map[string]any)["id"].(float64))

	_, completeID := e.createProfile("+989121234568", "Visible Studio")

	status, body := e.do("GET", "/api/v1/profiles?q=", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	ids := idsFromList(t, body)
	if containsID(ids, incompleteID) {
		t.Fatalf("incomplete profile listed: %s", body)
	}
	if !containsID(ids, completeID) {
		t.Fatalf("complete profile missing: %s", body)
	}

	for _, path := range []string{
		"/api/v1/profiles/" + itoa(incompleteID),
		"/api/v1/profiles/" + itoa(incompleteID) + "/portfolio",
	} {
		status, body = e.do("GET", path, nil, "", "")
		mustStatus(t, status, http.StatusNotFound, body)
	}

	status, body = e.do("GET", "/api/v1/profiles/random?seed=42&limit=100", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if containsID(idsFromList(t, body), incompleteID) {
		t.Fatalf("incomplete profile in random discovery: %s", body)
	}

	// Whitespace-only display name is also undiscoverable.
	token, _ := e.register("+989121234569")
	status, body = e.json("PATCH", "/api/v1/me/profile", map[string]any{"display_name": "   "}, token)
	mustStatus(t, status, http.StatusOK, body)
	status, body = e.do("GET", "/api/v1/profiles?q=", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if len(idsFromList(t, body)) != 1 {
		t.Fatalf("whitespace profile discoverable: %s", body)
	}
}

func idsFromList(t testing.TB, body []byte) []uint {
	t.Helper()
	list := listValue(t, body)
	out := make([]uint, 0, len(list))
	for _, item := range list {
		out = append(out, uint(item.(map[string]any)["id"].(float64)))
	}
	return out
}

func containsID(ids []uint, id uint) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

func itoa(v uint) string {
	return strconv.FormatUint(uint64(v), 10)
}
