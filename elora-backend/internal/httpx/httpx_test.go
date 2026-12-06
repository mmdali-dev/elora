package httpx

import "testing"

func TestNewMeta(t *testing.T) {
	m := NewMeta(1, 20, 42)
	if m.TotalPages != 3 || !m.HasNext || m.HasPrevious {
		t.Fatalf("unexpected meta: %+v", m)
	}
	m = NewMeta(3, 20, 42)
	if m.HasNext || !m.HasPrevious {
		t.Fatalf("unexpected last-page meta: %+v", m)
	}
	m = NewMeta(1, 20, 0)
	if m.TotalPages != 0 || m.HasNext || m.HasPrevious {
		t.Fatalf("unexpected zero meta: %+v", m)
	}
}

func TestOffset(t *testing.T) {
	if got := Offset(1, 20); got != 0 {
		t.Fatalf("offset = %d", got)
	}
	if got := Offset(3, 20); got != 40 {
		t.Fatalf("offset = %d", got)
	}
	if got := Offset(MaxPage, 100); got != int64(MaxPage-1)*100 {
		t.Fatalf("offset = %d", got)
	}
}

func TestParsePagination(t *testing.T) {
	page, limit, err := ParsePagination("", "")
	if err != nil || page != 1 || limit != 20 {
		t.Fatalf("defaults: %d %d %v", page, limit, err)
	}
	page, limit, err = ParsePagination("2", "100")
	if err != nil || page != 2 || limit != 100 {
		t.Fatalf("valid: %d %d %v", page, limit, err)
	}
	for _, c := range [][2]string{
		{"0", "20"}, {"-1", "20"}, {"abc", "20"}, {"1000001", "20"},
		{"1", "0"}, {"1", "-1"}, {"1", "101"}, {"1", "abc"},
	} {
		if _, _, err := ParsePagination(c[0], c[1]); err == nil {
			t.Fatalf("ParsePagination(%v) should fail", c)
		}
	}
}
