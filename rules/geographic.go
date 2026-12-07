package rules

import (
	"strings"
	"unicode"

	"github.com/abdulsalamalkhatib96/laravel-go-validation-rules/internal/registry"
	"golang.org/x/text/language"
)

func CountryCode() CodeRule        { return codeRule("country_code", registry.Country) }
func CountryCodeAlpha3() CodeRule  { return codeRule("country_code_alpha3", registry.Country3) }
func CountryNumericCode() CodeRule { return codeRule("country_numeric_code", registry.CountryNumeric) }
func SubdivisionCode() CodeRule    { return codeRule("subdivision_code", registry.Subdivision) }
func CurrencyCode() CodeRule       { return codeRule("currency_code", registry.Currency) }
func CurrencyNumericCode() CodeRule {
	return codeRule("currency_numeric_code", registry.CurrencyNumeric)
}
func DialCode() CodeRule { return codeRule("dial_code", registry.Dial) }

// LanguageCode accepts lowercase ISO 639 language identifiers recognized by x/text.
func LanguageCode() Rule {
	return textRule("language_code", func(s string) bool {
		if len(s) < 2 || len(s) > 3 || s != strings.ToLower(s) {
			return false
		}
		for _, r := range s {
			if r < 'a' || r > 'z' {
				return false
			}
		}
		b, err := language.ParseBase(s)
		return err == nil && !b.IsPrivateUse() && s != "und" && s != "mul" && s != "zxx"
	})
}

// LocaleCode checks a BCP47 tag using the pinned x/text registry.
func LocaleCode() Rule {
	return textRule("locale_code", func(s string) bool {
		if len(s) > 255 || strings.Contains(s, "_") || strings.IndexFunc(s, unicode.IsSpace) >= 0 {
			return false
		}
		_, err := language.Parse(s)
		return err == nil && s != ""
	})
}
