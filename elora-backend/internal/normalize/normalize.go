package normalize

import (
	"errors"
	"strings"
	"unicode"

	"github.com/nyaruka/phonenumbers"
	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

var ErrInvalidPhone = errors.New("invalid phone number")

// Phone parses raw into a valid E.164 number using region for local numbers.
func Phone(raw, region string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 64 {
		return "", ErrInvalidPhone
	}
	num, err := phonenumbers.Parse(raw, region)
	if err != nil || !phonenumbers.IsValidNumber(num) {
		return "", ErrInvalidPhone
	}
	return phonenumbers.Format(num, phonenumbers.E164), nil
}

// Text produces a searchable form: NFKC, Persian/Arabic character folding,
// diacritic and zero-width removal, whitespace collapse, case fold.
func Text(s string) string {
	s = norm.NFKC.String(s)
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '\u200c', '\u200d', '\u0640':
			continue
		case '\u064a':
			r = '\u06cc'
		case '\u0643':
			r = '\u06a9'
		case '\u0623', '\u0625', '\u0622', '\u0671':
			r = '\u0627'
		case '\u0629':
			r = '\u0647'
		}
		if (r >= 0x0610 && r <= 0x061a) || (r >= 0x064b && r <= 0x065f) {
			continue
		}
		if unicode.IsSpace(r) {
			b.WriteRune(' ')
			continue
		}
		b.WriteRune(r)
	}
	out := strings.Join(strings.Fields(b.String()), " ")
	return cases.Fold().String(out)
}

// EscapeLike escapes SQL LIKE metacharacters for use with ESCAPE '\'.
func EscapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}
