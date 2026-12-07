package rules

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.laravel.com/validation"
	"golang.org/x/text/unicode/norm"
)

func invisible(r rune) bool {
	return unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r) || r >= 0xFE00 && r <= 0xFE0F || r >= 0xE0100 && r <= 0xE01EF || r == 0x034F
}
func bidi(r rune) bool { return unicode.Is(unicode.Bidi_Control, r) }
func meaningful(r rune) bool {
	return unicode.IsLetter(r) && r != 0x0640 && r != 0x02BB && r != 0x02BC && !invisible(r)
}

// IsPersonName validates a bounded Unicode name without rewriting it.
// ZWNJ is accepted only between Arabic-script letters, with optional marks.
// This is a configurable application policy, not proof of identity.
func IsPersonName(s string) bool {
	if len(s) > 1024 || !utf8.ValidString(s) || s == "" {
		return false
	}
	rs := []rune(s)
	letter, seen := false, false
	for i, r := range rs {
		switch {
		case r == 0x200C:
			if !letter || i+1 >= len(rs) {
				return false
			}
			j := i - 1
			for j >= 0 && unicode.IsMark(rs[j]) {
				j--
			}
			if j < 0 || !meaningful(rs[j]) || !unicode.Is(unicode.Arabic, rs[j]) || !meaningful(rs[i+1]) || !unicode.Is(unicode.Arabic, rs[i+1]) {
				return false
			}
			letter = false
		case invisible(r) || unicode.IsControl(r) || bidi(r):
			return false
		case meaningful(r):
			letter = true
			seen = true
		case unicode.IsMark(r):
			if !letter {
				return false
			}
		case unicode.Is(unicode.Zs, r) || strings.ContainsRune("'’-‐‑‘·・֊", r):
			if !letter || i == len(rs)-1 {
				return false
			}
			letter = false
		default:
			return false
		}
	}
	return seen && letter
}
func PersonName() Rule { return textRule("person_name", IsPersonName) }
func GivenName() Rule  { return textRule("given_name", IsPersonName) }
func FamilyName() Rule { return textRule("family_name", IsPersonName) }
func ValidUTF8() Rule {
	return newRule("valid_utf8", func(_ context.Context, f validation.Field) (bool, error) {
		s, ok := f.Value.(string)
		return ok && len(s) <= MaxInputBytes && utf8.ValidString(s), nil
	})
}
func NoInvisibleCharacters() Rule {
	return textRule("no_invisible_characters", func(s string) bool { return strings.IndexFunc(s, invisible) < 0 })
}
func NoControlCharacters() Rule {
	return textRule("no_control_characters", func(s string) bool { return strings.IndexFunc(s, unicode.IsControl) < 0 })
}
func NoBidiControls() Rule {
	return textRule("no_bidi_controls", func(s string) bool { return strings.IndexFunc(s, bidi) < 0 })
}
func NoWhitespace() Rule {
	return textRule("no_whitespace", func(s string) bool { return strings.IndexFunc(s, unicode.IsSpace) < 0 })
}
func UnicodeNormalized() Rule { return textRule("unicode_normalized", norm.NFC.IsNormalString) }
func AllowedScripts(names ...string) Rule {
	tables := make([]*unicode.RangeTable, 0, len(names))
	for _, n := range names {
		t, ok := unicode.Scripts[n]
		if !ok {
			return Rule{configErr: invalidConfig("allowed_scripts")}
		}
		tables = append(tables, t)
	}
	if len(tables) == 0 {
		return Rule{configErr: invalidConfig("allowed_scripts")}
	}
	return textRule("allowed_scripts", func(s string) bool {
		for _, r := range s {
			if invisible(r) || unicode.IsControl(r) {
				return false
			}
			if unicode.Is(unicode.Common, r) || unicode.Is(unicode.Inherited, r) {
				continue
			}
			if !unicode.IsOneOf(tables, r) {
				return false
			}
		}
		return true
	})
}
func Username() Rule {
	return textRule("username", func(s string) bool {
		if len(s) < 3 || len(s) > 32 {
			return false
		}
		for i, r := range s {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || i > 0 && (r >= '0' && r <= '9' || r == '_' || r == '.')) {
				return false
			}
		}
		return s[len(s)-1] != '.' && !strings.Contains(s, "..")
	})
}
