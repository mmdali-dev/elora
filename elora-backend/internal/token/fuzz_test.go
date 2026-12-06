package token

import (
	"strings"
	"testing"
	"time"
)

func FuzzParse(f *testing.F) {
	for _, seed := range []string{
		"", "abc", "a.b.c", "Bearer token",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		m := NewManager(strings.Repeat("s", 32), "issuer", "audience", time.Hour)
		_, _ = m.Parse(raw)
	})
}
