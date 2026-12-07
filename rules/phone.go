package rules

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/abdulsalamalkhatib96/laravel-go-validation-rules/internal/registry"
	"github.com/nyaruka/phonenumbers/v2"
	"go.laravel.com/validation"
)

type PhoneRule struct {
	countries                                        []string
	region, countryField, dialField, message, locale string
	kind                                             string
}

func PhoneNumber() PhoneRule                                 { return PhoneRule{} }
func MobileNumber() PhoneRule                                { return PhoneNumber().MobileOnly() }
func LandlineNumber() PhoneRule                              { return PhoneRule{kind: "landline"} }
func (r PhoneRule) Countries(codes ...string) PhoneRule      { r.countries = slices.Clone(codes); return r }
func (r PhoneRule) DefaultRegion(code string) PhoneRule      { r.region = code; return r }
func (r PhoneRule) MobileOnly() PhoneRule                    { r.kind = "mobile"; return r }
func (r PhoneRule) MatchCountryField(path string) PhoneRule  { r.countryField = path; return r }
func (r PhoneRule) MatchDialCodeField(path string) PhoneRule { r.dialField = path; return r }
func (r PhoneRule) Message(s string) PhoneRule               { r.message = s; return r }
func (r PhoneRule) Locale(s string) PhoneRule                { r.locale = s; return r }
func PhoneCountryMatch(path string) PhoneRule                { return PhoneNumber().MatchCountryField(path) }
func PhoneDialCodeMatch(path string) PhoneRule               { return PhoneNumber().MatchDialCodeField(path) }
func E164() Rule {
	return textRule("e164", func(s string) bool {
		return len(s) >= 3 && len(s) <= 16 && s[0] == '+' && s[1] != '0' && registry.Digits(s[1:])
	})
}
func (r PhoneRule) Validate(ctx context.Context, f validation.Field) error {
	return newRule("phone_number", func(_ context.Context, f validation.Field) (bool, error) {
		s, ok := text(f)
		if !ok || len(s) > 128 || s == "" {
			return false, nil
		}
		for _, c := range s {
			if !strings.ContainsRune("+0123456789 ()-.", c) {
				return false, nil
			}
		}
		region := r.region
		if r.countryField != "" {
			other := f.Other(r.countryField)
			region, ok = text(other)
			if !ok || !registry.Country(region) {
				return false, nil
			}
		}
		if region != "" && !registry.Country(region) {
			return false, invalidConfig("phone_region")
		}
		if region == "" {
			region = "ZZ"
			if !strings.HasPrefix(s, "+") {
				return false, nil
			}
		}
		n, err := phonenumbers.Parse(s, region)
		if err != nil || !phonenumbers.IsValidNumber(n) || n.GetExtension() != "" {
			return false, nil
		}
		actual := phonenumbers.GetRegionCodeForNumber(n)
		if r.countryField != "" && actual != region {
			return false, nil
		}
		if len(r.countries) > 0 && !slices.Contains(r.countries, actual) {
			return false, nil
		}
		if r.dialField != "" {
			dial, ok := text(f.Other(r.dialField))
			if !ok || strings.TrimPrefix(dial, "+") != strconv.Itoa(int(n.GetCountryCode())) {
				return false, nil
			}
		}
		kind := phonenumbers.GetNumberType(n)
		if r.kind == "mobile" && kind != phonenumbers.MOBILE {
			return false, nil
		}
		if r.kind == "landline" && kind != phonenumbers.FIXED_LINE {
			return false, nil
		}
		return true, nil
	}).Message(r.message).Locale(r.locale).Validate(ctx, f)
}
