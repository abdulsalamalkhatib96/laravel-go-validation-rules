package rules

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.laravel.com/validation"
)

func TestHardeningEdgeCases(t *testing.T) {
	ctx := context.Background()
	valid := func(r validation.Rule, value any) bool {
		return r.Validate(ctx, validation.Field{Present: true, Value: value}) == nil
	}
	if valid(CountryCode().CaseInsensitive(), "ſY") || !valid(CountryCode().CaseInsensitive(), "sy") {
		t.Fatal("country code case folding must be ASCII")
	}
	if valid(MoneyAmount().Min("-100"), "-1") || valid(Percentage().Max("200"), "101") {
		t.Fatal("a custom bound weakened the built-in financial policy")
	}
	if !valid(Decimal(), "008.90") || !valid(IBAN().Strict().NationalChecksum(true), "BE68539007547034") {
		t.Fatal("exact decimal or national checksum rejected")
	}
	type namedString string
	if !valid(ValidUTF8(), namedString("مرحبا")) {
		t.Fatal("named string rejected")
	}
	r := UniqueBy[any, any](func(v any) (any, bool) { return v, true })
	if valid(r, []any{[]int{1}}) {
		t.Fatal("non-comparable key accepted")
	}
	loc := time.FixedZone("west", -8*3600)
	clock := func() time.Time { return time.Date(2026, 12, 6, 12, 0, 0, 0, loc) }
	if valid(Age(18, 65, clock), "2008-12-07") {
		t.Fatal("civil birthday shifted across time zones")
	}
	if !valid(WorkingDay(loc, time.Monday), "2026-12-07") {
		t.Fatal("civil weekday shifted across time zones")
	}
	if valid(BusinessHours(loc, 0, 1440), "2026-12-07") {
		t.Fatal("date-only value accepted as a business time")
	}
	lookup := SQLBatchLookup[string]("users;DROP TABLE users", "id", nil)
	if _, err := lookup(ctx, []string{"a"}); !errors.Is(err, ErrConfiguration) {
		t.Fatalf("invalid SQL configuration: %v", err)
	}
}
