package rules

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/validation"
)

func TestBatchLookupRejectsUnexpectedIDs(t *testing.T) {
	ctx := context.Background()
	field := validation.Field{Value: []string{"a", "a", "b"}, Present: true}
	for _, tc := range []struct {
		name   string
		result []string
		config bool
		valid  bool
	}{
		{"unexpected", []string{"a", "b", "foreign"}, true, false},
		{"only unexpected", []string{"foreign"}, true, false},
		{"duplicates", []string{"a", "a", "b"}, false, true},
		{"missing", []string{"a"}, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := ModelsExist(func(_ context.Context, ids []string) ([]string, error) {
				if len(ids) != 2 || ids[0] != "a" || ids[1] != "b" {
					t.Fatalf("unexpected input: %v", ids)
				}
				return tc.result, nil
			})
			err := r.Validate(ctx, field)
			if tc.config {
				if !errors.Is(err, ErrConfiguration) {
					t.Fatalf("expected configuration error: %v", err)
				}
			} else if tc.valid {
				if err != nil {
					t.Fatal(err)
				}
			} else {
				var failure *validation.Failure
				if !errors.As(err, &failure) {
					t.Fatalf("expected validation failure: %v", err)
				}
			}
		})
	}
}

func FuzzFormatValidation(f *testing.F) {
	for _, seed := range []string{"", "+971501234567", "AE", "عبد السلام", "1.00", "BE68539007547034", "a\u202eb", "\xff", "a@example.com"} {
		f.Add(seed)
	}
	checks := []validation.Rule{CountryCode(), CurrencyCode(), E164(), PhoneNumber(), PersonName(), IBAN().Strict(), Decimal(), DomainName(), DisposableEmail()}
	f.Fuzz(func(t *testing.T, input string) {
		field := validation.Field{Value: input, Present: true}
		ctx := context.Background()
		for _, check := range checks {
			err := check.Validate(ctx, field)
			if err != nil {
				var failure *validation.Failure
				if !errors.As(err, &failure) {
					t.Fatalf("unexpected format error: %T", err)
				}
			}
		}
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		for _, check := range checks {
			if err := check.Validate(canceled, field); !errors.Is(err, context.Canceled) {
				t.Fatalf("cancellation not propagated: %T", err)
			}
		}
	})
}
