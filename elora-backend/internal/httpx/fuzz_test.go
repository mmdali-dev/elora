package httpx

import "testing"

func FuzzParsePagination(f *testing.F) {
	for _, seed := range [][2]string{
		{"", ""}, {"1", "20"}, {"2", "100"}, {"0", "20"},
		{"-1", "20"}, {"abc", "20"}, {"1000001", "20"},
		{"1", "0"}, {"1", "101"}, {"1", "abc"},
	} {
		f.Add(seed[0], seed[1])
	}
	f.Fuzz(func(t *testing.T, page, limit string) {
		p, l, err := ParsePagination(page, limit)
		if err != nil {
			return
		}
		if p < 1 || p > MaxPage {
			t.Fatalf("page out of range: %d", p)
		}
		if l < 1 || l > 100 {
			t.Fatalf("limit out of range: %d", l)
		}
	})
}

func FuzzNewMeta(f *testing.F) {
	f.Add(1, 20, int64(42))
	f.Add(3, 20, int64(42))
	f.Add(1, 20, int64(0))
	f.Add(0, 0, int64(0))
	f.Add(-1, -1, int64(-1))
	f.Fuzz(func(t *testing.T, page, limit int, total int64) {
		m := NewMeta(page, limit, total)
		if m.Limit <= 0 {
			t.Fatalf("limit must stay positive: %d", m.Limit)
		}
		if m.TotalPages < 0 {
			t.Fatalf("total pages must not be negative: %d", m.TotalPages)
		}
	})
}
