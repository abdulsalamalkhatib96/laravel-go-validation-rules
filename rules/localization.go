package rules

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/validation"
)

type localeKey struct{}

// WithLocale supplies the request's locale, with English fallback. An explicit
// rule locale overrides it. It does not modify the Laravel translator.
func WithLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, localeKey{}, locale)
}
func localeFrom(ctx context.Context) string {
	locale, _ := ctx.Value(localeKey{}).(string)
	return locale
}
func defaultMessage(code, locale string) string {
	if strings.EqualFold(locale, "ar") || strings.HasPrefix(strings.ToLower(locale), "ar-") {
		switch code {
		case "person_name", "given_name", "family_name":
			return "يرجى إدخال اسم صحيح في حقل :attribute."
		case "country_code", "country_code_alpha3", "country_numeric_code":
			return "يرجى إدخال رمز دولة صالح في حقل :attribute."
		case "currency_code", "currency_numeric_code":
			return "يرجى إدخال رمز عملة صالح في حقل :attribute."
		case "phone_number", "e164", "dial_code":
			return "يرجى إدخال رقم هاتف أو رمز اتصال صالح في حقل :attribute."
		case "iban":
			return "يرجى إدخال رقم IBAN صالح في حقل :attribute."
		case "decimal", "money_amount", "positive_amount", "percentage", "exchange_rate":
			return "يرجى إدخال قيمة رقمية صالحة في حقل :attribute."
		case "models_exist", "model_owned_by", "authorized_model":
			return "السجل المحدد في حقل :attribute غير متاح."
		default:
			return "القيمة المدخلة في حقل :attribute غير صالحة."
		}
	}
	return "The :attribute field does not satisfy " + strings.ReplaceAll(code, "_", " ") + " validation."
}

type MessageResolver func(context.Context, string) string
type localizedRule struct {
	inner   validation.Rule
	resolve MessageResolver
}

// Localized overrides a validation failure's message, not operational errors.
// The application resolver must be concurrency-safe.
func Localized(inner validation.Rule, resolve MessageResolver) validation.Rule {
	return localizedRule{inner, resolve}
}
func (r localizedRule) Validate(ctx context.Context, f validation.Field) error {
	if r.inner == nil || r.resolve == nil {
		return ErrConfiguration
	}
	err := r.inner.Validate(ctx, f)
	if err == nil {
		return nil
	}
	var failure *validation.Failure
	if !errors.As(err, &failure) {
		return err
	}
	msg := r.resolve(ctx, failure.Rule)
	if msg == "" {
		return err
	}
	copyFailure := *failure
	copyFailure.Message = msg
	return &copyFailure
}
func (r localizedRule) Implicit() bool {
	v, ok := r.inner.(interface{ Implicit() bool })
	return ok && v.Implicit()
}
func (r localizedRule) ResolveField(resolve func(any) string) validation.Rule {
	if v, ok := r.inner.(interface {
		ResolveField(func(any) string) validation.Rule
	}); ok {
		r.inner = v.ResolveField(resolve)
	}
	return r
}
