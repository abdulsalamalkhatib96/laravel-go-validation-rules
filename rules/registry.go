package rules

import (
	"regexp"
	"slices"
	"strings"

	"github.com/abdulsalamalkhatib96/laravel-go-validation-rules/internal/registry"
)

// CodeRegistry is an immutable application-provided membership snapshot.
// The caller owns its provenance, accuracy and licensing. It is not an
// assertion that its contents are official ISO assignments.
type CodeRegistry struct {
	version string
	codes   []string
}

func NewCodeRegistry(version string, codes ...string) (CodeRegistry, error) {
	if strings.TrimSpace(version) == "" || len(version) > 128 || len(codes) == 0 || len(codes) > 20000 {
		return CodeRegistry{}, ErrConfiguration
	}
	out := slices.Clone(codes)
	for _, code := range out {
		if len(code) == 0 || len(code) > 16 {
			return CodeRegistry{}, ErrConfiguration
		}
		for _, c := range code {
			if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '+' || c == '-') {
				return CodeRegistry{}, ErrConfiguration
			}
		}
	}
	slices.Sort(out)
	out = slices.Compact(out)
	return CodeRegistry{version: version, codes: out}, nil
}

func (r CodeRegistry) Version() string { return r.version }
func (r CodeRegistry) Codes() []string { return slices.Clone(r.codes) }
func (r CodeRegistry) contains(code string) bool {
	_, ok := slices.BinarySearch(r.codes, code)
	return ok
}

var subdivisionSyntax = regexp.MustCompile(`^[A-Z]{2}-[A-Z0-9]{1,3}$`)

func validCodeSyntax(code, s string) bool {
	letters := func(n int) bool {
		if len(s) != n {
			return false
		}
		for _, c := range s {
			if c < 'A' || c > 'Z' {
				return false
			}
		}
		return true
	}
	switch code {
	case "country_code":
		return letters(2)
	case "country_code_alpha3", "currency_code":
		return letters(3)
	case "country_numeric_code", "currency_numeric_code":
		return len(s) == 3 && registry.Digits(s)
	case "subdivision_code":
		return subdivisionSyntax.MatchString(s)
	case "dial_code":
		s = strings.TrimPrefix(s, "+")
		return len(s) > 0 && len(s) <= 3 && s[0] != '0' && registry.Digits(s)
	default:
		return false
	}
}
