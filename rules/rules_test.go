package rules

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func TestRuleExamples(t *testing.T) {
	cases := []struct {
		rule    validation.Rule
		yes, no any
	}{
		{CountryCode(), "AE", "ZZ"}, {CountryCodeAlpha3(), "ARE", "UAE"},
		{CountryNumericCode(), "784", "000"}, {SubdivisionCode(), "AE-DU", "AE-ZZ"},
		{CurrencyCode(), "AED", "ZZZ"}, {CurrencyNumericCode(), "784", "000"},
		{LanguageCode(), "ar", "zz"}, {LocaleCode(), "ar-AE", "en_US"}, {DialCode(), "+971", "+999"},
		{PersonName(), "عبد السلام", "محمد123"}, {PersonName(), "Jean-Pierre", "--John"},
		{PersonName(), "O’Connor", "John\u200bDoe"}, {PersonName(), "山田太郎", "\u0640"},
		{PersonName(), "می\u200cروم", "A\u200cB"},
		{UnicodeNormalized(), "é", "e\u0301"}, {NoBidiControls(), "abc", "a\u202eb"},
		{AllowedScripts("Arabic"), "محمد", "John"}, {NoWhitespace(), "abc", "a\u00a0b"},
		{PhoneNumber(), "+971501234567", "+9991234567"}, {E164(), "+971501234567", "971501234567"},
		{DisposableEmail(), "alice@example.com", "alice@mailinator.com"}, {BusinessEmail("example.com"), "alice@example.com", "alice@example.net"},
		{IBAN().Strict(), "BE68539007547034", "BE68539007547035"}, {BIC(), "DEUTDEFF", "DEUTZZFF"},
		{CreditCardNumber(), "4111111111111111", "4111111111111112"},
		{Decimal().Precision(6).Scale(2), "1234.56", "1234.567"}, {Decimal(), "1.00", 1.0},
		{PositiveAmount(), "0.01", "0"}, {Percentage(), "100.00", "100.01"},
		{ISBN10(), "0306406152", "0306406153"}, {ISBN13(), "9780306406157", "9780306406158"},
		{EAN13(), "4006381333931", "4006381333932"}, {CIDR(), "10.0.0.0/8", "10.0.0.0/99"},
		{PublicIP(), "8.8.8.8", "100.64.0.1"}, {PrivateIP(), "10.0.0.1", "8.8.8.8"},
		{DomainName(), "example.com", "a..com"}, {SemanticVersion(), "1.2.3", "1.2"},
		{PortNumber(), 65535, 65536}, {Latitude(), "90", "90.1"},
		{Delimited(rule.Email).TrimItems().Distinct(), "a@example.com, b@example.com", "a@example.com,a@example.com"},
		{Age(18, 65, func() time.Time { return time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC) }), "2000-01-01", "2020-01-01"},
	}
	for i, c := range cases {
		if err := c.rule.Validate(context.Background(), validation.Field{Value: c.yes, Present: true}); err != nil {
			t.Errorf("case %d valid: %v", i, err)
		}
		err := c.rule.Validate(context.Background(), validation.Field{Value: c.no, Present: true})
		var failure *validation.Failure
		if !errors.As(err, &failure) {
			t.Errorf("case %d expected failure: %v", i, err)
		}
	}
}
func TestNativeIntegration(t *testing.T) {
	type form struct {
		Name    string `json:"name"`
		Country string `json:"country"`
		Phone   string `json:"phone"`
	}
	f := form{Name: "محمد أحمد", Country: "AE", Phone: "+971501234567"}
	check := func() (validation.Errors, error) {
		return validation.Validate(context.Background(), &f, rule.Field(&f.Name, rule.Required, PersonName()), rule.Field(&f.Country, CountryCode()), rule.Field(&f.Phone, PhoneNumber().MatchCountryField("country")))
	}
	if errs, err := check(); err != nil || len(errs) != 0 {
		t.Fatalf("valid: %v %v", errs, err)
	}
	f.Country = "ZZ"
	if errs, err := check(); err != nil || len(errs) == 0 {
		t.Fatalf("invalid: %v %v", errs, err)
	}
}
func TestBuilderAndOperationalErrors(t *testing.T) {
	input := []string{"AE"}
	base := CountryCode()
	allowed := base.Allow(input...)
	input[0] = "US"
	field := validation.Field{Value: "AE", Present: true}
	if err := allowed.Validate(context.Background(), field); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := base.Validate(ctx, field); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	dbErr := errors.New("db unavailable")
	r := ModelsExist[string](func(context.Context, []string) ([]string, error) { return nil, dbErr })
	if err := r.Validate(context.Background(), validation.Field{Value: []string{"x"}, Present: true}); !errors.Is(err, dbErr) {
		t.Fatal(err)
	}
}
func FuzzPersonName(f *testing.F) {
	for _, s := range []string{"عبد السلام", "a\u200cb", "\xff", "O’Connor"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) { _ = IsPersonName(s) })
}
func FuzzDecimal(f *testing.F) {
	f.Add("123.45")
	f.Fuzz(func(t *testing.T, s string) { _, _, _, _ = parseDecimal(s) })
}
func FuzzIBAN(f *testing.F) {
	f.Add("BE68539007547034")
	f.Fuzz(func(t *testing.T, s string) {
		_ = IBAN().Validate(context.Background(), validation.Field{Value: s, Present: true})
	})
}
func BenchmarkPersonName(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = IsPersonName("عبد السلام الخطيب")
	}
}
