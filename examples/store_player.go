package examples

import (
	"github.com/abdulsalamalkhatib96/laravel-go-validation-rules/rules"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type StorePlayer struct {
	Name    string `json:"name"`
	Country string `json:"country"`
	Phone   string `json:"phone"`
	IBAN    string `json:"iban"`
}

func (f *StorePlayer) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100), rules.PersonName()),
		rule.Field(&f.Country, rule.Required, rules.CountryCode().Allow("AE", "SA", "SY")),
		rule.Field(&f.Phone, rule.Required, rules.PhoneNumber().MatchCountryField("country")),
		rule.Field(&f.IBAN, rules.IBAN().Strict()),
	)
}
