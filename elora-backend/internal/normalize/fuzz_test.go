package normalize

import (
	"strings"
	"testing"
)

func FuzzPhone(f *testing.F) {
	for _, seed := range [][2]string{
		{"09121234567", "IR"}, {"+989121234567", "IR"},
		{"00989121234567", "IR"}, {"", "IR"}, {"abc", "IR"},
		{"+14155552671", "US"}, {"123", "ZZ"},
	} {
		f.Add(seed[0], seed[1])
	}
	f.Fuzz(func(t *testing.T, raw, region string) {
		got, err := Phone(raw, region)
		if err != nil {
			return
		}
		if !strings.HasPrefix(got, "+") || len(got) < 2 {
			t.Fatalf("invalid E.164 result: %q", got)
		}
	})
}

func FuzzText(f *testing.F) {
	for _, seed := range []string{
		"", "  Example   Studio ", "استوديو", "كتاب", "آزمایش",
		"عکاسی\u200cها", "ABC", "100%_off\\",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := Text(s)
		if strings.ContainsAny(out, "\u200c\u200d\u0640") {
			t.Fatalf("normalized text kept joiners: %q", out)
		}
		if strings.TrimSpace(out) != out {
			t.Fatalf("normalized text has edge spaces: %q", out)
		}
	})
}

func FuzzEscapeLike(f *testing.F) {
	for _, seed := range []string{"", "%", "_", `\`, `50%_off\`, "عکاسی"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		_ = EscapeLike(s)
	})
}
