package rules

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func expectFailure(t *testing.T, err error) {
	t.Helper()
	var failure *validation.Failure
	if !errors.As(err, &failure) {
		t.Fatalf("expected validation failure: %v", err)
	}
}

func TestSiblingRules(t *testing.T) {
	type form struct {
		Country   string `json:"country"`
		Dial      string `json:"dial"`
		Phone     string `json:"phone"`
		Currency  string `json:"currency"`
		Amount    string `json:"amount"`
		Account   string `json:"account"`
		Latitude  string `json:"latitude"`
		Longitude string `json:"longitude"`
	}
	f := form{"AE", "+971", "0501234567", "AED", "1.23", "1234", "25.2", "55.2"}
	policies := map[string]func(string) bool{"AE": func(s string) bool { return s == "1234" }}
	allowed := map[string][]string{"AE": {"AED", "USD"}}
	account := BankAccountNumber("country", policies)
	match := CountryCurrencyMatch("country", allowed)
	delete(policies, "AE")
	allowed["AE"][0] = "JPY"
	validate := func() (validation.Errors, error) {
		return validation.Validate(context.Background(), &f,
			rule.Field(&f.Phone, PhoneNumber().MatchCountryField("country").MatchDialCodeField("dial")),
			rule.Field(&f.Amount, CurrencyAmount("currency")),
			rule.Field(&f.Currency, match),
			rule.Field(&f.Account, account),
			rule.Field(&f.Latitude, GeoCoordinates("longitude")),
		)
	}
	if errs, err := validate(); err != nil || len(errs) != 0 {
		t.Fatalf("valid form: %v %v", errs, err)
	}
	f.Dial, f.Amount, f.Account, f.Longitude = "+966", "1.234", "invalid", "181"
	if errs, err := validate(); err != nil || len(errs) != 4 {
		t.Fatalf("invalid form: %v %v", errs, err)
	}
	f.Currency = "XAU"
	if errs, err := validate(); err != nil || len(errs) < 4 {
		t.Fatalf("currency unit policy: %v %v", errs, err)
	}
}

func TestImplicitPresence(t *testing.T) {
	type form struct {
		A string `json:"a"`
		B string `json:"b"`
	}
	f := form{B: "value"}
	errs, err := validation.Validate(context.Background(), &f, rule.Field(&f.A, RequiredTogether("b")))
	if err != nil || len(errs) == 0 {
		t.Fatalf("missing sibling presence: %v %v", errs, err)
	}
	f.A = "a"
	errs, err = validation.Validate(context.Background(), &f, rule.Field(&f.A, MutuallyExclusive("b")))
	if err != nil || len(errs) == 0 {
		t.Fatalf("mutual exclusion: %v %v", errs, err)
	}
	f.B = ""
	errs, err = validation.Validate(context.Background(), &f, rule.Field(&f.A, MutuallyExclusive("b")))
	if err != nil || len(errs) != 0 {
		t.Fatalf("valid exclusion: %v %v", errs, err)
	}
}

type testFile struct {
	body string
	err  error
	size int64
}

func (f testFile) Name() string        { return "synthetic.txt" }
func (f testFile) Size() int64         { return f.size }
func (f testFile) ContentType() string { return "text/plain" }
func (f testFile) Extension() string   { return "txt" }
func (f testFile) Open() (io.ReadCloser, error) {
	if f.err != nil {
		return nil, f.err
	}
	return io.NopCloser(strings.NewReader(f.body)), nil
}

func TestFileChecksumAndOperationalErrors(t *testing.T) {
	ctx := context.Background()
	hash := sha256.Sum256([]byte("test"))
	r := FileChecksum(hex.EncodeToString(hash[:]), 8)
	if err := r.Validate(ctx, validation.Field{Value: testFile{body: "test", size: 4}}); err != nil {
		t.Fatal(err)
	}
	expectFailure(t, r.Validate(ctx, validation.Field{Value: testFile{body: "other", size: 5}}))
	expectFailure(t, r.Validate(ctx, validation.Field{Value: testFile{body: "123456789", size: 4}}))
	expectFailure(t, r.Validate(ctx, validation.Field{Value: testFile{size: 9}}))
	bad := errors.New("file unreadable")
	if err := r.Validate(ctx, validation.Field{Value: testFile{err: bad, size: 4}}); !errors.Is(err, bad) {
		t.Fatal(err)
	}
	if err := FileChecksum("bad", 8).Validate(ctx, validation.Field{}); !errors.Is(err, ErrConfiguration) {
		t.Fatal(err)
	}
}

func TestBuilderInvalidConfigurationAndCancellation(t *testing.T) {
	ctx := context.Background()
	f := validation.Field{Path: "a", Value: "input", Present: true}
	for _, r := range []validation.Rule{
		Rule{}, CodeRule{}, DecimalRule{}, Decimal().Precision(0), Decimal().Scale(-1),
		Decimal().ExactScale(-1), CurrencyAmount(""), BusinessEmail(),
		PersonName(NamePolicy{Scripts: []string{"invalid"}}), PersonName(NamePolicy{MaxRunes: -1}),
		AllowedScripts(), AllowedScripts("invalid"), Delimited(), Delimited(rule.Email).Separator(""),
		OneOfRules(), OneOfRules(rule.Bail), AllOfRules(rule.When(true, rule.Required)),
		Delimited(rule.Each(rule.Email)), ModelsExist[string](nil), ModelOwnedBy[string](nil),
		Age(-1, 30, nil), WorkingDay(nil), DateRange(time.Now().Add(time.Hour), time.Now()),
		BusinessHours(time.UTC, 60, 0), GeoCoordinates(""), CountryCurrencyMatch("", nil),
		BankAccountNumber("", nil), Localized(nil, nil), ScopedUnique("bad;", "id", "tenant", "x"),
	} {
		if err := r.Validate(ctx, f); !errors.Is(err, ErrConfiguration) {
			t.Errorf("%T invalid configuration: %v", r, err)
		}
	}
	cause := errors.New("database offline")
	broken := rule.Func(func(context.Context, validation.Field) error { return cause })
	for _, r := range []validation.Rule{OneOfRules(rule.In("input"), broken), Delimited(broken), Localized(broken, func(context.Context, string) string { return "invalid" })} {
		if err := r.Validate(ctx, f); !errors.Is(err, cause) {
			t.Fatalf("operational error lost: %v", err)
		}
	}
}

func TestNameUnicodeContextsAndMessages(t *testing.T) {
	for _, name := range []string{"ʻIolani", "Hawaiʻi", "OʼConnor", "Jean‑Pierre"} {
		if !IsPersonName(name) {
			t.Errorf("valid orthographic name rejected: %q", name)
		}
	}
	for _, name := range []string{"ʻ", "Johnʻ", "ʻʻJohn", "A\u180b", "A\u202eB", "A\u200dB"} {
		if IsPersonName(name) {
			t.Errorf("unsafe name accepted: %q", name)
		}
	}
	ctx := WithLocale(context.Background(), "ar")
	var failure *validation.Failure
	err := Decimal().Scale(2).Message("max :scale").Validate(ctx, validation.Field{Value: "1.234"})
	if !errors.As(err, &failure) || failure.Replace["scale"] != "2" || failure.Message != "max :scale" {
		t.Fatalf("placeholders: %v", err)
	}
	data := map[string]string{"custom": "first"}
	r := PersonName().WithReplacements(data)
	data["custom"] = "mutated"
	err = r.Validate(ctx, validation.Field{Value: "123"})
	if !errors.As(err, &failure) || failure.Replace["custom"] != "first" {
		t.Fatal("mutable replacements")
	}
	failure.Replace["custom"] = "mutated again"
	err = r.Validate(ctx, validation.Field{Value: "123"})
	if !errors.As(err, &failure) || failure.Replace["custom"] != "first" {
		t.Fatal("mutable failure leaked into rule")
	}
}
