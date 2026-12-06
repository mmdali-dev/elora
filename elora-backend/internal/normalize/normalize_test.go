package normalize

import "testing"

func TestPhoneNormalizesLocalAndInternational(t *testing.T) {
	for _, raw := range []string{"09121234567", "+989121234567", "00989121234567"} {
		got, err := Phone(raw, "IR")
		if err != nil {
			t.Fatalf("Phone(%q): %v", raw, err)
		}
		if got != "+989121234567" {
			t.Fatalf("Phone(%q) = %q", raw, got)
		}
	}
	for _, raw := range []string{"", "abc", "123", "+1"} {
		if _, err := Phone(raw, "IR"); err == nil {
			t.Fatalf("Phone(%q) should fail", raw)
		}
	}
}

func TestTextNormalizesPersianAndCase(t *testing.T) {
	cases := []struct{ in, want string }{
		{"  Example   Studio ", "example studio"},
		{"استوديو", "استودیو"},
		{"كتاب", "کتاب"},
		{"آزمایش", "ازمایش"},
		{"عکاسی\u200cها", "عکاسیها"},
	}
	for _, tc := range cases {
		if got := Text(tc.in); got != tc.want {
			t.Fatalf("Text(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestEscapeLike(t *testing.T) {
	if got := EscapeLike(`50%_off\`); got != `50\%\_off\\` {
		t.Fatalf("EscapeLike = %q", got)
	}
}
