package rules

import (
	"context"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.laravel.com/validation"
	"golang.org/x/text/unicode/norm"
)

func invisible(r rune) bool {
	return unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Other_Default_Ignorable_Code_Point, r) || unicode.Is(unicode.Variation_Selector, r) || r == 0x034F
}
func bidi(r rune) bool { return unicode.Is(unicode.Bidi_Control, r) }
func meaningful(r rune) bool {
	return unicode.IsLetter(r) && r != 0x0640 && r != 0x02BB && r != 0x02BC && !invisible(r)
}

// IsPersonName validates a bounded Unicode name without rewriting it.
// ZWNJ is accepted only between Arabic-script letters, with optional marks.
// This is a configurable application policy, not proof of identity.
func IsPersonName(s string) bool {
	return scanName(s, NamePolicy{})
}

// NamePolicy restricts the default name grammar; zero values preserve it.
// Scripts use Go Unicode script names. Common and inherited marks are
// permitted only where the underlying name grammar permits them.
type NamePolicy struct {
	MaxRunes           int
	Scripts            []string
	RequireNFC         bool
	DisallowZWNJ       bool
	SinglePart         bool
	AllowRepeatedSpace bool
}

func scanName(s string, policy NamePolicy) bool {
	if len(s) > 1024 || !utf8.ValidString(s) || s == "" {
		return false
	}
	rs := []rune(s)
	if policy.MaxRunes > 0 && len(rs) > policy.MaxRunes || policy.RequireNFC && !norm.NFC.IsNormalString(s) {
		return false
	}
	letter, seen := false, false
	for i, r := range rs {
		switch {
		case r == 0x200C:
			if policy.DisallowZWNJ || !letter || i+1 >= len(rs) {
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
		case r == 0x02BB || r == 0x02BC:
			// Orthographic modifier letters, including leading Hawaiian okina.
			// They cannot constitute a name or form repeated separators.
			if i+1 >= len(rs) || !meaningful(rs[i+1]) || i > 0 && !letter {
				return false
			}
			letter = false
		case meaningful(r):
			letter = true
			seen = true
		case unicode.IsMark(r):
			if !letter {
				return false
			}
		case unicode.Is(unicode.Zs, r) || strings.ContainsRune("'’-‐‑‘·・֊", r):
			if policy.SinglePart || i == len(rs)-1 {
				return false
			}
			if !letter && policy.AllowRepeatedSpace && i > 0 && unicode.Is(unicode.Zs, r) && unicode.Is(unicode.Zs, rs[i-1]) {
				continue
			}
			if !letter {
				return false
			}
			letter = false
		default:
			return false
		}
	}
	return seen && letter
}
func PersonName(policies ...NamePolicy) Rule { return nameRule("person_name", policies) }
func GivenName(policies ...NamePolicy) Rule  { return nameRule("given_name", policies) }
func FamilyName(policies ...NamePolicy) Rule { return nameRule("family_name", policies) }

func nameRule(code string, policies []NamePolicy) Rule {
	if len(policies) > 1 {
		return Rule{configErr: invalidConfig(code)}
	}
	if len(policies) == 0 {
		return textRule(code, IsPersonName)
	}
	p := policies[0]
	p.Scripts = slices.Clone(p.Scripts)
	if p.MaxRunes < 0 || p.MaxRunes > 1024 {
		return Rule{configErr: invalidConfig(code)}
	}
	tables := make([]*unicode.RangeTable, 0, len(p.Scripts))
	for _, script := range p.Scripts {
		table, ok := unicode.Scripts[script]
		if !ok {
			return Rule{configErr: invalidConfig(code)}
		}
		tables = append(tables, table)
	}
	return textRule(code, func(s string) bool {
		if !scanName(s, p) {
			return false
		}
		for _, r := range s {
			if len(tables) > 0 && meaningful(r) && !unicode.IsOneOf(tables, r) {
				return false
			}
		}
		return true
	})
}
func ValidUTF8() Rule {
	return newRule("valid_utf8", func(_ context.Context, f validation.Field) (bool, error) {
		_, ok := text(f)
		return ok, nil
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
