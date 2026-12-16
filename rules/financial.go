package rules

import (
	"context"
	"math/big"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/abdulsalamalkhatib96/laravel-go-validation-rules/internal/checksums"
	"github.com/abdulsalamalkhatib96/laravel-go-validation-rules/internal/registry"
	iban "github.com/bowerbird-si/laravel-go-iban"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
)

type IBANRule struct {
	strict          bool
	national        bool
	requireNational bool
	countries       []string
	message, locale string
}

func IBAN() IBANRule                       { return IBANRule{} }
func IBANCountry(codes ...string) IBANRule { return IBAN().Countries(codes...) }
func (r IBANRule) Strict() IBANRule        { r.strict = true; return r }

// NationalChecksum optionally requires a supported national checksum algorithm.
func (r IBANRule) NationalChecksum(requireSupported bool) IBANRule {
	r.national = true
	r.requireNational = requireSupported
	return r
}
func (r IBANRule) Countries(codes ...string) IBANRule { r.countries = slices.Clone(codes); return r }
func (r IBANRule) Message(s string) IBANRule          { r.message = s; return r }
func (r IBANRule) Locale(s string) IBANRule           { r.locale = s; return r }
func (r IBANRule) Validate(ctx context.Context, f validation.Field) error {
	return textRule("iban", func(s string) bool {
		if len(s) > 1024 {
			return false
		}
		var v iban.IBAN
		var err error
		if r.strict {
			v, err = iban.ParseStrict(s)
		} else {
			v, err = iban.Parse(s)
		}
		if err != nil || len(r.countries) > 0 && !slices.Contains(r.countries, v.CountryCode()) {
			return false
		}
		if r.national {
			status := v.VerifyNationalChecksum()
			if status == iban.NationalChecksumInvalid || r.requireNational && status != iban.NationalChecksumValid {
				return false
			}
		}
		return true
	}).Message(r.message).Locale(r.locale).Validate(ctx, f)
}

var bicPattern = regexp.MustCompile(`^[A-Z]{4}[A-Z]{2}[A-Z0-9]{2}([A-Z0-9]{3})?$`)

func BIC() Rule {
	return textRule("bic", func(s string) bool { return bicPattern.MatchString(s) && registry.Country(s[4:6]) })
}
func CreditCardNumber() Rule {
	return textRule("credit_card_number", func(s string) bool {
		return len(s) >= 12 && len(s) <= 19 && registry.Digits(s) && strings.Trim(s, "0") != "" && checksums.Luhn(s)
	})
}
func CVV() Rule {
	return textRule("cvv", func(s string) bool { return (len(s) == 3 || len(s) == 4) && registry.Digits(s) })
}

// CardExpiryDate accepts MM/YYYY and includes the entire expiry month.
func CardExpiryDate(now func() time.Time) Rule {
	if now == nil {
		now = time.Now
	}
	return textRule("card_expiry_date", func(s string) bool {
		d, e := time.Parse("01/2006", s)
		if e != nil || len(s) != 7 {
			return false
		}
		n := now()
		return d.Year() > n.Year() || d.Year() == n.Year() && d.Month() >= n.Month()
	})
}
func LEI() Rule {
	return textRule("lei", func(s string) bool {
		return len(s) == 20 && s[4:6] == "00" && registry.Digits(s[18:]) && checksums.Mod97(s)
	})
}
func ISIN() Rule {
	return textRule("isin", func(s string) bool {
		if len(s) != 12 || !(registry.Country(s[:2]) || s[:2] == "XS") || !registry.Digits(s[11:]) {
			return false
		}
		var b strings.Builder
		for _, c := range s {
			if c >= '0' && c <= '9' {
				b.WriteRune(c)
			} else if c >= 'A' && c <= 'Z' {
				n := int(c-'A') + 10
				b.WriteByte(byte('0' + n/10))
				b.WriteByte(byte('0' + n%10))
			} else {
				return false
			}
		}
		return checksums.Luhn(b.String())
	})
}

// DecimalRule checks exact decimal text and rejects binary floating point fields.
// Scale and Precision are maxima; ExactScale is available when trailing digits matter.
type DecimalRule struct {
	precision, scale, exact                  int
	hasPrecision, hasScale, hasExact         bool
	min, max, message, locale, currencyField string
	code                                     string
}

func Decimal() DecimalRule { return DecimalRule{code: "decimal"} }
func DecimalScale(n int) DecimalRule {
	return DecimalRule{code: "decimal_scale", scale: n, hasScale: true}
}
func DecimalPrecision(n int) DecimalRule {
	return DecimalRule{code: "decimal_precision", precision: n, hasPrecision: true}
}
func MoneyAmount() DecimalRule       { return DecimalRule{code: "money_amount", min: "0"} }
func PositiveAmount() DecimalRule    { return DecimalRule{code: "positive_amount"} }
func NonNegativeAmount() DecimalRule { return DecimalRule{code: "non_negative_amount", min: "0"} }
func Percentage() DecimalRule        { return DecimalRule{code: "percentage", min: "0", max: "100"} }
func ExchangeRate() DecimalRule      { return DecimalRule{code: "exchange_rate"} }
func CurrencyAmount(field string) DecimalRule {
	return DecimalRule{code: "currency_amount", min: "0", currencyField: field}
}
func (r DecimalRule) Precision(n int) DecimalRule        { r.precision = n; r.hasPrecision = true; return r }
func (r DecimalRule) Scale(n int) DecimalRule            { r.scale = n; r.hasScale = true; return r }
func (r DecimalRule) ExactScale(n int) DecimalRule       { r.exact = n; r.hasExact = true; return r }
func (r DecimalRule) Min(s string) DecimalRule           { r.min = s; return r }
func (r DecimalRule) Max(s string) DecimalRule           { r.max = s; return r }
func (r DecimalRule) CurrencyField(s string) DecimalRule { r.currencyField = s; return r }
func (r DecimalRule) Message(s string) DecimalRule       { r.message = s; return r }
func (r DecimalRule) Locale(s string) DecimalRule        { r.locale = s; return r }

func decimalText(f validation.Field) (string, bool) {
	v := reflect.ValueOf(f.Value)
	if !v.IsValid() {
		return "", false
	}
	if _, ok := f.Value.(numeric.Decimal); ok {
		return f.NumberText(), true
	}
	switch v.Kind() {
	case reflect.String, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return f.NumberText(), true
	default:
		return "", false
	}
}
func parseDecimal(s string) (*big.Rat, int, int, bool) {
	if len(s) > 1024 || s == "" {
		return nil, 0, 0, false
	}
	x := strings.TrimPrefix(s, "-")
	left, right, has := strings.Cut(x, ".")
	if !registry.Digits(left) || has && !registry.Digits(right) {
		return nil, 0, 0, false
	}
	n, ok := new(big.Int).SetString(left+right, 10)
	if !ok {
		return nil, 0, 0, false
	}
	if strings.HasPrefix(s, "-") {
		n.Neg(n)
	}
	den := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(len(right))), nil)
	return new(big.Rat).SetFrac(n, den), len(strings.TrimLeft(left, "0")) + len(right), len(right), true
}
func (r DecimalRule) Validate(ctx context.Context, f validation.Field) error {
	return newRule(r.code, func(_ context.Context, f validation.Field) (bool, error) {
		if r.code == "" || r.code == "currency_amount" && r.currencyField == "" {
			return false, ErrConfiguration
		}
		if r.hasPrecision && (r.precision < 1 || r.precision > 1024) || r.hasScale && (r.scale < 0 || r.scale > 1024) || r.hasExact && (r.exact < 0 || r.exact > 1024) {
			return false, ErrConfiguration
		}
		var minValue, maxValue *big.Rat
		for i, bound := range []string{r.min, r.max} {
			if bound == "" {
				continue
			}
			value, _, _, valid := parseDecimal(bound)
			if !valid {
				return false, ErrConfiguration
			}
			if i == 0 {
				minValue = value
			} else {
				maxValue = value
			}
		}
		if minValue != nil && maxValue != nil && minValue.Cmp(maxValue) > 0 ||
			r.hasExact && r.hasScale && r.exact > r.scale ||
			r.hasExact && r.hasPrecision && r.exact > r.precision {
			return false, ErrConfiguration
		}
		// Check that custom bounds intersect the rule's intrinsic domain.
		outside := func(lo, hi int64) bool {
			return maxValue != nil && maxValue.Cmp(big.NewRat(lo, 1)) < 0 || minValue != nil && minValue.Cmp(big.NewRat(hi, 1)) > 0
		}
		switch r.code {
		case "positive_amount", "exchange_rate":
			if maxValue != nil && maxValue.Sign() <= 0 {
				return false, ErrConfiguration
			}
		case "money_amount", "non_negative_amount", "currency_amount":
			if maxValue != nil && maxValue.Sign() < 0 {
				return false, ErrConfiguration
			}
		case "percentage":
			if outside(0, 100) {
				return false, ErrConfiguration
			}
		case "latitude":
			if outside(-90, 90) {
				return false, ErrConfiguration
			}
		case "longitude":
			if outside(-180, 180) {
				return false, ErrConfiguration
			}
		case "port_number":
			if outside(1, 65535) || r.hasExact && r.exact > 0 {
				return false, ErrConfiguration
			}
		}
		s, ok := decimalText(f)
		if !ok {
			return false, nil
		}
		n, p, scale, ok := parseDecimal(s)
		if !ok {
			return false, nil
		}
		if p == 0 {
			p = 1
		}
		if r.hasPrecision && p > r.precision || r.hasScale && scale > r.scale || r.hasExact && scale != r.exact {
			return false, nil
		}
		if (r.code == "positive_amount" || r.code == "exchange_rate") && n.Sign() <= 0 {
			return false, nil
		}
		if (r.code == "money_amount" || r.code == "non_negative_amount" || r.code == "currency_amount" || r.code == "percentage") && n.Sign() < 0 {
			return false, nil
		}
		if r.code == "percentage" && n.Cmp(big.NewRat(100, 1)) > 0 {
			return false, nil
		}
		// Custom bounds cannot widen protocol-defined limits.
		switch r.code {
		case "port_number":
			if scale != 0 || n.Cmp(big.NewRat(1, 1)) < 0 || n.Cmp(big.NewRat(65535, 1)) > 0 {
				return false, nil
			}
		case "latitude", "longitude":
			limit := int64(90)
			if r.code == "longitude" {
				limit = 180
			}
			if n.Cmp(big.NewRat(-limit, 1)) < 0 || n.Cmp(big.NewRat(limit, 1)) > 0 {
				return false, nil
			}
		}
		if r.currencyField != "" {
			c, ok := text(f.Other(r.currencyField))
			if !ok || !registry.Currency(c) {
				return false, nil
			}
			units, supported := registry.CurrencyMinorUnits(c)
			if !supported || scale > units {
				return false, nil
			}
		}
		if minValue != nil && n.Cmp(minValue) < 0 || maxValue != nil && n.Cmp(maxValue) > 0 {
			return false, nil
		}
		return true, nil
	}).Message(r.message).Locale(r.locale).WithReplacements(map[string]string{
		"min": r.min, "max": r.max, "precision": strconv.Itoa(r.precision), "scale": strconv.Itoa(r.scale),
	}).Validate(ctx, f)
}

// BankAccountNumber delegates domestic account validation to trusted country
// policies. Unsupported countries fail closed.
func BankAccountNumber(countryField string, policies map[string]func(string) bool) Rule {
	copyMap := make(map[string]func(string) bool, len(policies))
	for k, v := range policies {
		copyMap[k] = v
	}
	return newRule("bank_account_number", func(_ context.Context, f validation.Field) (bool, error) {
		if countryField == "" || len(copyMap) == 0 {
			return false, ErrConfiguration
		}
		c, ok := text(f.Other(countryField))
		if !ok || !registry.Country(c) {
			return false, nil
		}
		policy, ok := copyMap[c]
		if !ok {
			return false, nil
		}
		if policy == nil {
			return false, ErrConfiguration
		}
		s, ok := text(f)
		return ok && len(s) <= 128 && policy(s), nil
	})
}
