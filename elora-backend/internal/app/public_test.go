package app_test

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestSearchUnicodeAndLiteralWildcards(t *testing.T) {
	e := newEnv(t, nil)
	e.createProfile("+989121000001", "Studio Alpha")
	e.createProfile("+989121000002", "استودیو عکاسی")
	e.createProfile("+989121000003", "استوديو عكاسي")
	e.createProfile("+989121000004", "100% Studio")
	e.createProfile("+989121000005", "100X Studio")
	e.createProfile("+989121000006", "under_score")
	e.createProfile("+989121000007", "underXscore")
	e.createProfile("+989121000008", "طراحی‌گرافیک")
	e.createProfile("+989121000009", `back\slash`)

	search := func(q string) []string {
		t.Helper()
		status, body := e.do("GET", "/api/v1/profiles?limit=100&q="+urlQueryEscape(q), nil, "", "")
		mustStatus(t, status, http.StatusOK, body)
		list := listValue(t, body)
		out := make([]string, 0, len(list))
		for _, item := range list {
			out = append(out, item.(map[string]any)["display_name"].(string))
		}
		return out
	}

	english := search("STUDIO")
	if !containsString(english, "Studio Alpha") || !containsString(english, "100% Studio") {
		t.Fatalf("english case-fold search failed: %v", english)
	}

	persian := search("عکاسی")
	if !containsString(persian, "استودیو عکاسی") || !containsString(persian, "استوديو عكاسي") {
		t.Fatalf("persian folding failed: %v", persian)
	}

	wildcard := search("100%")
	if len(wildcard) != 1 || wildcard[0] != "100% Studio" {
		t.Fatalf("%% must be literal: %v", wildcard)
	}
	underscore := search("under_")
	if len(underscore) != 1 || underscore[0] != "under_score" {
		t.Fatalf("_ must be literal: %v", underscore)
	}
	onlyPercent := search("%")
	if len(onlyPercent) != 1 || onlyPercent[0] != "100% Studio" {
		t.Fatalf("bare %% must be literal: %v", onlyPercent)
	}

	backslash := search(`back\`)
	if len(backslash) != 1 || backslash[0] != `back\slash` {
		t.Fatalf("backslash must be literal: %v", backslash)
	}

	zwnj := search("طراحیگرافیک")
	if len(zwnj) != 1 || zwnj[0] != "طراحی‌گرافیک" {
		t.Fatalf("ZWNJ folding failed: %v", zwnj)
	}

	status, body := e.do("GET", "/api/v1/profiles?q=zzzz", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if len(listValue(t, body)) != 0 {
		t.Fatalf("expected no results: %s", body)
	}
	meta := metaMap(t, body)
	if meta["total"].(float64) != 0 || meta["total_pages"].(float64) != 0 ||
		meta["has_next"].(bool) || meta["has_previous"].(bool) {
		t.Fatalf("zero-result meta inconsistent: %v", meta)
	}

	status, body = e.do("GET", "/api/v1/profiles?q="+urlQueryEscape(`' OR 1=1 --`), nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if len(listValue(t, body)) != 0 {
		t.Fatalf("SQL-like input matched rows: %s", body)
	}

	status, body = e.do("GET", "/api/v1/profiles?q="+urlQueryEscape(strings.Repeat("a", 201)), nil, "", "")
	mustStatus(t, status, http.StatusBadRequest, body)
}

func TestSearchPagination(t *testing.T) {
	e := newEnv(t, nil)
	for i := 0; i < 25; i++ {
		e.createProfile(fmt.Sprintf("+9891211%05d", i), fmt.Sprintf("Brand %02d", i))
	}

	status, body := e.do("GET", "/api/v1/profiles?q=Brand&page=2&limit=10", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	meta := metaMap(t, body)
	if meta["page"].(float64) != 2 || meta["limit"].(float64) != 10 ||
		meta["total"].(float64) != 25 || meta["total_pages"].(float64) != 3 ||
		!meta["has_next"].(bool) || !meta["has_previous"].(bool) {
		t.Fatalf("unexpected meta: %v", meta)
	}
	if len(listValue(t, body)) != 10 {
		t.Fatalf("expected 10 items: %s", body)
	}

	seen := map[uint]bool{}
	for page := 1; page <= 3; page++ {
		status, body = e.do("GET", fmt.Sprintf("/api/v1/profiles?q=Brand&page=%d&limit=10", page), nil, "", "")
		mustStatus(t, status, http.StatusOK, body)
		for _, id := range idsFromList(t, body) {
			if seen[id] {
				t.Fatalf("duplicate id %d across pages", id)
			}
			seen[id] = true
		}
	}
	if len(seen) != 25 {
		t.Fatalf("expected 25 unique profiles, got %d", len(seen))
	}

	status, body = e.do("GET", "/api/v1/profiles?q=Brand&page=99&limit=10", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if len(listValue(t, body)) != 0 {
		t.Fatalf("out-of-range page should be empty: %s", body)
	}
	meta = metaMap(t, body)
	if meta["total"].(float64) != 25 || meta["has_next"].(bool) != false || meta["has_previous"].(bool) != true {
		t.Fatalf("out-of-range meta: %v", meta)
	}

	for _, query := range []string{
		"page=0", "page=-1", "page=abc", "page=1000001",
		"limit=0", "limit=-5", "limit=101", "limit=abc",
	} {
		status, body = e.do("GET", "/api/v1/profiles?"+query, nil, "", "")
		mustStatus(t, status, http.StatusBadRequest, body)
		if errorCode(t, body) != "VALIDATION_ERROR" {
			t.Fatalf("unexpected error for %s: %s", query, body)
		}
	}
}

func TestSeededRandomPaginationStable(t *testing.T) {
	e := newEnv(t, nil)
	for i := 0; i < 12; i++ {
		e.createProfile(fmt.Sprintf("+9891222%05d", i), fmt.Sprintf("Random %02d", i))
	}

	fetch := func(query string) []uint {
		t.Helper()
		status, body := e.do("GET", "/api/v1/profiles/random?"+query, nil, "", "")
		mustStatus(t, status, http.StatusOK, body)
		meta := metaMap(t, body)
		if meta["seed"] == nil || meta["seed"] == "" {
			t.Fatalf("missing seed: %s", body)
		}
		return idsFromList(t, body)
	}

	seed := "123456789012345678"
	page1 := fetch("seed=" + seed + "&page=1&limit=5")
	page2 := fetch("seed=" + seed + "&page=2&limit=5")
	page3 := fetch("seed=" + seed + "&page=3&limit=5")
	again := fetch("seed=" + seed + "&page=1&limit=5")

	if len(page1) != 5 || len(page2) != 5 || len(page3) != 2 {
		t.Fatalf("unexpected page sizes: %d %d %d", len(page1), len(page2), len(page3))
	}
	if fmt.Sprint(page1) != fmt.Sprint(again) {
		t.Fatalf("same seed changed order: %v vs %v", page1, again)
	}
	seen := map[uint]bool{}
	for _, id := range append(append(append([]uint{}, page1...), page2...), page3...) {
		if seen[id] {
			t.Fatalf("duplicate id %d across seeded pages", id)
		}
		seen[id] = true
	}
	if len(seen) != 12 {
		t.Fatalf("expected 12 unique profiles, got %d", len(seen))
	}

	shortPage := fetch("seed=" + seed + "&page=1&limit=3")
	if fmt.Sprint(shortPage) != fmt.Sprint(page1[:3]) {
		t.Fatalf("page size changed seeded prefix: %v vs %v", shortPage, page1[:3])
	}

	// Different seed should generally change the order; at minimum it must be valid.
	other := fetch("seed=999&page=1&limit=5")
	if len(other) != 5 {
		t.Fatalf("unexpected other-seed page: %v", other)
	}

	// Omitted seed generates one and returns it.
	status, body := e.do("GET", "/api/v1/profiles/random?limit=3", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	meta := metaMap(t, body)
	generated, _ := meta["seed"].(string)
	if generated == "" || generated == "0" {
		t.Fatalf("generated seed invalid: %v", meta)
	}
	if meta["total"].(float64) != 12 {
		t.Fatalf("random total = %v", meta["total"])
	}

	for _, bad := range []string{"0", "-1", "abc", "9223372036854775808", "1.5", " "} {
		status, body = e.do("GET", "/api/v1/profiles/random?seed="+urlQueryEscape(bad), nil, "", "")
		mustStatus(t, status, http.StatusBadRequest, body)
	}
}

func TestRandomOutOfRangePage(t *testing.T) {
	e := newEnv(t, nil)
	e.createProfile("+989123300001", "Only One")

	status, body := e.do("GET", "/api/v1/profiles/random?seed=7&page=9&limit=10", nil, "", "")
	mustStatus(t, status, http.StatusOK, body)
	if len(listValue(t, body)) != 0 {
		t.Fatalf("expected empty random page: %s", body)
	}
	meta := metaMap(t, body)
	if meta["total"].(float64) != 1 || meta["has_previous"].(bool) != true {
		t.Fatalf("unexpected meta: %v", meta)
	}
}

func containsString(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}

func urlQueryEscape(s string) string {
	return url.QueryEscape(s)
}
