package rules

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func TestRulePoliciesAndBounds(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		r     validation.Rule
		value any
		valid bool
	}{
		{CountryCode().CaseInsensitive().Strict(), "ae", false},
		{CountryCode().Message("custom").Locale("ar"), "AE", true},
		{DisposableEmail("example.com").Message("blocked").Locale("ar"), "x@sub.example.com", false},
		{DisposableEmail("example.com"), "x@notexample.com", true},
		{BusinessEmail("example.com"), "x@sub.example.com", true},
		{BusinessEmail("bad domain"), "x@example.com", false},
		{IBANCountry("BE").Message("iban").Locale("ar"), "BE68 5390 0754 7034", true},
		{IBAN().Countries("AE"), "BE68539007547034", false},
		{PhoneNumber().Countries("AE").DefaultRegion("AE").Message("phone").Locale("ar"), "0501234567", true},
		{PhoneNumber().Countries("SY"), "+971501234567", false},
		{PhoneNumber().DefaultRegion("ZZ"), "0501234567", false},
		{PhoneNumber(), "12345", false},
		{PhoneNumber(), "+97150abc", false},
		{PhoneCountryMatch("country"), "+971501234567", false},
		{PhoneDialCodeMatch("dial"), "+971501234567", false},
		{Decimal().CurrencyField("currency"), "1", false},
		{Decimal().Locale("ar"), "0", true},
		{Decimal().Min("1").Max("2"), "0.5", false},
		{Decimal(), "1e3", false},
		{Decimal(), strings.Repeat("1", 1025), false},
		{PortNumber().Max("99999"), "65536", false},
		{PortNumber().Scale(3), "12.5", false},
		{Latitude().Min("-100"), "-91", false},
		{Longitude().Max("200"), "181", false},
		{Delimited(rule.Email).Min(2).Message("invalid").Locale("ar"), "a@example.com", false},
		{Delimited(rule.Email).Max(1), "a@example.com,b@example.com", false},
		{Delimited(rule.Email).TrimItems(), " ,a@example.com", false},
		{Delimited(rule.Email), "not-an-email", false},
		{PublicIP(), "2606:4700:4700::1111", true},
		{PublicIP(), "fe80::1%eth0", false},
		{PublicIP(), "::ffff:127.0.0.1", false},
		{PublicIP(), "not an ip", false},
		{DomainName(), "localhost", false},
		{DomainName(), "example.com.", false},
		{DomainName(), strings.Repeat("a", 64) + ".com", false},
		{DomainName(), "test.123", false},
		{RGBColor(), "red", false},
		{Base64URL(), "YQ\n", false},
		{SemanticVersion(), "v1.2.3", false},
		{LanguageCode(), "EN", false},
		{LanguageCode(), "a1", false},
		{Username(), "ab", false},
		{Username(), "a!c", false},
		{Username(), "abc.", false},
		{PersonName(), strings.Repeat("x", 1025), false},
		{PersonName(), "a\u200c", false},
		{AllowedScripts("Latin"), "a\u202e", false},
		{CardExpiryDate(func() time.Time { return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) }), "99/2027", false},
	}
	for i, c := range cases {
		err := c.r.Validate(ctx, validation.Field{Value: c.value, Present: true})
		if (err == nil) != c.valid {
			t.Errorf("case %d (%T): %v", i, c.r, err)
		}
	}
	for _, r := range []validation.Rule{Decimal().Min("x"), Decimal().Min("2").Max("1"), Decimal().Scale(1).ExactScale(2), Decimal().Precision(1).ExactScale(2)} {
		if err := r.Validate(ctx, validation.Field{Value: "1"}); !errors.Is(err, ErrConfiguration) {
			t.Fatalf("contradictory policy: %v", err)
		}
	}
}

func TestRegistryAllSyntaxPolicies(t *testing.T) {
	for _, c := range []struct {
		r       CodeRule
		yes, no string
	}{
		{CountryCode(), "XK", "X1"},
		{CountryCodeAlpha3(), "XKX", "123"},
		{CountryNumericCode(), "999", "ZZZ"},
		{CurrencyCode(), "ZZZ", "123"},
		{CurrencyNumericCode(), "999", "ZZZ"},
		{SubdivisionCode(), "AE-XYZ", "AE-"},
		{DialCode(), "+999", "+000"},
	} {
		reg, err := NewCodeRegistry("test", c.yes, c.no)
		if err != nil {
			t.Fatal(err)
		}
		r := c.r.WithRegistry(reg)
		if err := r.Validate(context.Background(), validation.Field{Value: c.yes}); err != nil {
			t.Fatal(err)
		}
		expectFailure(t, r.Validate(context.Background(), validation.Field{Value: c.no}))
	}
	if _, err := NewCodeRegistry("", "AE"); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
}

func TestArabicMessageCatalog(t *testing.T) {
	codes := strings.Fields("person_name country_code currency_code phone_number iban decimal models_exist subdivision_code language_code username email_domain_policy valid_utf8 no_whitespace bic decimal_scale lei cidr rgb_color latitude delimited one_of date_range country_currency_match required_together file_checksum unknown")
	for _, code := range codes {
		ar := defaultMessage(code, "ar-AE")
		en := defaultMessage(code, "en")
		if !strings.Contains(ar, ":attribute") || !strings.Contains(en, ":attribute") || ar == en {
			t.Errorf("missing localized template: %s", code)
		}
	}
	r := Localized(RequiredTogether("other"), func(context.Context, string) string { return "" }).(localizedRule)
	if !r.Implicit() {
		t.Fatal("implicit contract lost")
	}
	_ = r.ResolveField(func(any) string { return "other" })
}

func TestSharedRuleConcurrentUse(t *testing.T) {
	r := CountryCode().Allow("AE", "SA").CaseInsensitive()
	email := DisposableEmail("example.com")
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			for range 100 {
				if err := r.Validate(context.Background(), validation.Field{Value: "ae"}); err != nil {
					t.Error(err)
				}
				if err := email.Validate(context.Background(), validation.Field{Value: "x@other.example"}); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
}
