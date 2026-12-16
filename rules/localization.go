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
		case "models_exist", "models_belong_to", "model_owned_by", "authorized_model":
			return "السجل المحدد في حقل :attribute غير متاح."
		case "subdivision_code":
			return "يرجى إدخال رمز تقسيم إداري صالح في حقل :attribute."
		case "language_code", "locale_code":
			return "يرجى إدخال رمز لغة أو منطقة لغوية صالح في حقل :attribute."
		case "username":
			return "اسم المستخدم في حقل :attribute غير صالح."
		case "email_domain_policy":
			return "نطاق البريد الإلكتروني في حقل :attribute غير مسموح به."
		case "valid_utf8", "unicode_normalized", "allowed_scripts":
			return "ترميز النص أو نظام الكتابة في حقل :attribute غير صالح."
		case "no_invisible_characters", "no_control_characters", "no_bidi_controls", "no_whitespace":
			return "يحتوي حقل :attribute على محارف غير مسموح بها."
		case "bic", "bank_account_number", "credit_card_number", "cvv", "card_expiry_date":
			return "بيانات الدفع المدخلة في حقل :attribute غير صالحة."
		case "decimal_scale", "decimal_precision", "non_negative_amount", "currency_amount":
			return "الدقة أو القيمة الرقمية في حقل :attribute غير صالحة."
		case "lei", "isin", "isbn10", "isbn13", "issn", "ean8", "ean13", "upc", "gtin":
			return "المعرّف المدخل في حقل :attribute غير صالح."
		case "cidr", "public_ip", "private_ip", "domain_name", "hostname", "port_number":
			return "عنوان الشبكة أو المنفذ في حقل :attribute غير صالح."
		case "rgb_color", "base64url", "semantic_version":
			return "تنسيق القيمة في حقل :attribute غير صالح."
		case "latitude", "longitude", "geo_coordinates":
			return "الإحداثيات الجغرافية في حقل :attribute غير صالحة."
		case "delimited", "unique_by":
			return "عناصر القائمة في حقل :attribute غير صالحة أو مكررة."
		case "one_of", "all_of", "exactly_one_of", "none_of":
			return "القيمة في حقل :attribute لا تحقق الشروط المطلوبة."
		case "date_range", "age", "working_day", "business_hours":
			return "التاريخ أو الوقت في حقل :attribute خارج النطاق المسموح."
		case "country_currency_match":
			return "العملة في حقل :attribute غير مسموح بها للدولة المحددة."
		case "mutually_exclusive", "required_together":
			return "حقل :attribute لا يحقق شروط وجود الحقول المرتبطة."
		case "file_checksum":
			return "بصمة الملف في حقل :attribute غير مطابقة."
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
	if !ordinaryRule(inner) || resolve == nil {
		return Rule{configErr: ErrConfiguration, implicit: true}
	}
	return localizedRule{inner, resolve}
}
func (r localizedRule) Validate(ctx context.Context, f validation.Field) error {
	if !ordinaryRule(r.inner) || r.resolve == nil {
		return ErrConfiguration
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	err := r.inner.Validate(ctx, f)
	if err == nil {
		return ctx.Err()
	}
	failures, op := classify(err)
	if stop := ctx.Err(); stop != nil {
		if op != nil && !errors.Is(op, stop) {
			return errors.Join(op, stop)
		}
		return stop
	}
	if op != nil {
		return op
	}
	localized := make([]error, 0, len(failures))
	for _, failure := range failures {
		result := *failure
		if msg := r.resolve(ctx, failure.Rule); msg != "" {
			result.Message = msg
		}
		if stop := ctx.Err(); stop != nil {
			return stop
		}
		localized = append(localized, &result)
	}
	if len(localized) == 1 {
		return localized[0]
	}
	return errors.Join(localized...)
}

// Laravel Go inspects only one level of joined errors. Return operational
// causes separately so a wrapped join cannot become a validation message.
func classify(err error) ([]*validation.Failure, error) {
	var failures []*validation.Failure
	var causes []error
	malformed := false
	var walk func(error, int)
	walk = func(e error, depth int) {
		if depth > 64 || e == nil {
			malformed = true
			causes = append(causes, ErrConfiguration)
			return
		}
		switch v := e.(type) {
		case *validation.Failure:
			if v == nil {
				malformed = true
				causes = append(causes, ErrConfiguration)
				return
			}
			failures = append(failures, v)
		case interface{ Unwrap() []error }:
			children := v.Unwrap()
			if len(children) == 0 {
				causes = append(causes, e)
			}
			for _, child := range children {
				walk(child, depth+1)
			}
		case interface{ Unwrap() error }:
			if child := v.Unwrap(); child != nil {
				walk(child, depth+1)
			} else {
				causes = append(causes, e)
			}
		default:
			causes = append(causes, e)
		}
	}
	walk(err, 0)
	if len(failures) == 0 && !malformed {
		return nil, err
	}
	if len(causes) == 1 {
		return nil, causes[0]
	}
	if len(causes) > 0 {
		return nil, errors.Join(causes...)
	}
	return failures, nil
}
func (r localizedRule) Implicit() bool {
	v, ok := r.inner.(interface{ Implicit() bool })
	return ok && v.Implicit()
}
func (r localizedRule) ResolveField(resolve func(any) string) validation.Rule {
	if v, ok := r.inner.(interface {
		ResolveField(func(any) string) validation.Rule
	}); ok {
		return Localized(v.ResolveField(resolve), r.resolve)
	}
	return r
}
