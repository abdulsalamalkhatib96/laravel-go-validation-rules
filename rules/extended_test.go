package rules

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func TestRegistryAndNamePolicies(t *testing.T) {
	ctx := context.Background()
	codes := []string{"AE", "XK"}
	reg, err := NewCodeRegistry("internal-2026", codes...)
	if err != nil {
		t.Fatal(err)
	}
	codes[0] = "ZZ"
	reg.Codes()[0] = "ZZ"
	r := CountryCode().WithRegistry(reg).Allow("AE", "XK")
	check := func(r validation.Rule, value any, want bool) {
		t.Helper()
		err := r.Validate(ctx, validation.Field{Value: value, Present: true})
		if (err == nil) != want {
			t.Errorf("%T %v: %v, want %v", r, value, err, want)
		}
	}
	check(r, "XK", true)
	check(r, "ZZ", false)
	check(CountryCode(), "XK", false)
	check(CountryCode().Deny("AE"), "AE", false)
	check(CurrencyCode(), "BGN", false)
	check(CurrencyCode(), "ZWG", true)
	check(PersonName(NamePolicy{Scripts: []string{"Arabic"}, MaxRunes: 20}), "عبد السلام", true)
	check(PersonName(NamePolicy{Scripts: []string{"Arabic"}}), "John", false)
	check(PersonName(NamePolicy{RequireNFC: true}), "Jose\u0301", false)
	check(PersonName(NamePolicy{AllowRepeatedSpace: true}), "عبد  السلام", true)
	check(PersonName(NamePolicy{SinglePart: true}), "Jean-Pierre", false)
	check(PersonName(NamePolicy{DisallowZWNJ: true}), "می\u200cروم", false)
	check(PersonName(NamePolicy{MaxRunes: 3}), "John", false)
	if reg.Version() != "internal-2026" {
		t.Fatal("registry version")
	}
	for _, input := range []string{"", "أ", "hello", strings.Repeat("A", 17)} {
		if _, err := NewCodeRegistry("v1", input); !errors.Is(err, ErrConfiguration) {
			t.Fatal("invalid registry accepted")
		}
	}
}

func TestAdditionalRules(t *testing.T) {
	clock := func() time.Time { return time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC) }
	for _, c := range []struct {
		r       validation.Rule
		yes, no any
	}{
		{GivenName(), "Ali", "a1"},
		{FamilyName(), "Al-Khatib", "a_"},
		{Username(), "ab_12", "a..b"},
		{ValidUTF8(), "中文", "\xff"},
		{NoInvisibleCharacters(), "abc", "a\u200bb"},
		{NoControlCharacters(), "abc", "a\nb"},
		{MobileNumber(), "+971501234567", "+97142234567"},
		{LandlineNumber(), "+97142234567", "+971501234567"},
		{CVV(), "007", "ab3"},
		{CardExpiryDate(clock), "12/2026", "11/2026"},
		{ISIN(), "US0378331005", "US0378331006"},
		{LEI(), "5493001KJTIIGC8Y1R12", "5493001KJTIIGC8Y1R13"},
		{DecimalScale(2), "0.01", "0.001"},
		{DecimalPrecision(2), "0.01", "123"},
		{Decimal().ExactScale(2), "1.00", "1.0"},
		{NonNegativeAmount(), "0", "-1"},
		{ExchangeRate(), "0.0001", "0"},
		{ISSN(), "0378-5955", "0378-5956"},
		{EAN8(), "96385074", "96385075"},
		{UPC(), "036000291452", "036000291453"},
		{GTIN(), "4006381333931", "4006381333930"},
		{RGBColor(), "rgb(255, 0, 1)", "rgb(256, 0, 1)"},
		{Base64URL(), "YQ", "YQ=="},
		{Hostname(), "server01", "1.2.3.4"},
		{Longitude(), "180", "181"},
		{OneOfRules(rule.In("a"), rule.In("b")), "a", "c"},
		{AllOfRules(rule.In("a"), rule.In("a", "b")), "a", "b"},
		{ExactlyOneOfRules(rule.In("a"), rule.In("a", "b")), "b", "a"},
		{NoneOfRules(rule.In("a"), rule.In("b")), "c", "a"},
		{UniqueBy[string, string](func(s string) (string, bool) { return s, true }), []string{"a", "b"}, []string{"a", "a"}},
		{DateRange(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), clock()), "2026-11-30", "2026-12-02"},
		{BusinessHours(time.UTC, 540, 1020), "2026-12-01T09:00:00Z", "2026-12-01T17:00:00Z"},
		{ModelOwnedBy[string](func(_ context.Context, id string) (bool, error) { return id == "a", nil }), "a", "b"},
		{AuthorizedModel[string](func(_ context.Context, id string) (bool, error) { return id == "a", nil }), "a", "b"},
	} {
		if err := c.r.Validate(context.Background(), validation.Field{Value: c.yes, Present: true}); err != nil {
			t.Errorf("%T valid %v: %v", c.r, c.yes, err)
		}
		var failure *validation.Failure
		if err := c.r.Validate(context.Background(), validation.Field{Value: c.no, Present: true}); !errors.As(err, &failure) {
			t.Errorf("%T invalid %v: %v", c.r, c.no, err)
		}
	}
}

func FuzzDelimited(f *testing.F) {
	f.Add("a@example.com,b@example.com")
	f.Add(",,,")
	f.Fuzz(func(t *testing.T, s string) {
		_ = Delimited(rule.Email).Max(10).Distinct().TrimItems().Validate(context.Background(), validation.Field{Value: s, Present: true})
	})
}
