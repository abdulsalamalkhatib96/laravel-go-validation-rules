package rules

import (
	"context"
	"errors"
	"go.laravel.com/validation"
	"strings"
	"testing"
)

func TestLocalized(t *testing.T) {
	ctx := WithLocale(context.Background(), "ar-AE")
	var failure *validation.Failure
	if err := CountryCode().Validate(ctx, validation.Field{Value: "ZZ", Present: true}); !errors.As(err, &failure) || !strings.Contains(failure.Message, "دولة") {
		t.Fatal(err)
	}
	r := Localized(CountryCode(), func(_ context.Context, code string) string { return "custom " + code })
	if err := r.Validate(ctx, validation.Field{Value: "ZZ", Present: true}); !errors.As(err, &failure) || failure.Message != "custom extra_country_code" {
		t.Fatal(err)
	}
}
