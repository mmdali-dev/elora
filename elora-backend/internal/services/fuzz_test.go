package services

import "testing"

func FuzzParseSeed(f *testing.F) {
	for _, seed := range []string{
		"", "0", "1", "42", "-1", "abc", "1.5",
		"9223372036854775807", "9223372036854775808",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		v, err := parseSeed(raw)
		if err != nil {
			return
		}
		if v == 0 || v > 1<<63-1 {
			t.Fatalf("seed out of range: %d", v)
		}
	})
}
