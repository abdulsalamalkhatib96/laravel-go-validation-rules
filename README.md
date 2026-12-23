# ![Laravel Go Validation Rules • Typed request validation](https://raw.githubusercontent.com/abdulsalamalkhatib96/abdulsalamalkhatib96/main/banners/validation-rules.png)

[![Tagged v0.10.0-beta.1](https://img.shields.io/badge/tag-v0.10.0--beta.1-096879?style=flat-square)](https://github.com/abdulsalamalkhatib96/laravel-go-validation-rules/tree/v0.10.0-beta.1)
[![CI on main](https://github.com/abdulsalamalkhatib96/laravel-go-validation-rules/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/abdulsalamalkhatib96/laravel-go-validation-rules/actions/workflows/ci.yml)
[![License MIT](https://img.shields.io/badge/license-MIT-14324c?style=flat-square)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/github.com/abdulsalamalkhatib96/laravel-go-validation-rules.svg)](https://pkg.go.dev/github.com/abdulsalamalkhatib96/laravel-go-validation-rules/rules)

[Example](#installation) · [All 14 packages](https://github.com/abdulsalamalkhatib96/abdulsalamalkhatib96/blob/main/PACKAGES.md) · [Releases](https://github.com/abdulsalamalkhatib96/laravel-go-validation-rules/releases) · [Issues](https://github.com/abdulsalamalkhatib96/laravel-go-validation-rules/issues)

| Tagged version | Go module | Laravel Go target | Status |
| --- | --- | --- | --- |
| [v0.10.0-beta.1](https://github.com/abdulsalamalkhatib96/laravel-go-validation-rules/tree/v0.10.0-beta.1) | 1.27+ | v0.3.0 | Public beta |

The table describes the tagged release. The current [main module](go.mod) pins Laravel Go **v0.4.0**. Use the tag above for the v0.3.0 examples below.

> **v0.10.0-beta.1** targets Laravel Go v0.3.0. The previous v0.9.1 beta targets v0.2.0. Review the [upgrade notes](docs/current-release.md) before changing versions.

Independent native validation extensions for Laravel Go. Public beta
v0.10.0-beta.1; API may change before v1.0. Go 1.27.5 recommended, Laravel Go v0.3.0. No new
validation engine or mandatory service provider. Original code MIT; data
retains its upstream licenses (see THIRD_PARTY_NOTICES.md).

## Installation

Install the public beta with the following command.

```sh
go get github.com/abdulsalamalkhatib96/laravel-go-validation-rules/rules@v0.10.0-beta.1
```

This is not an official Laravel package or production certification.

```go
import (
    "go.laravel.com/validation"
    "go.laravel.com/validation/rule"
    "github.com/abdulsalamalkhatib96/laravel-go-validation-rules/rules"
)

type StorePlayer struct {
    Name string `json:"name"`
    Country string `json:"country"`
    Phone string `json:"phone"`
    IBAN string `json:"iban"`
}

func (f *StorePlayer) Rules() validation.Rules {
    return validation.For(f,
        rule.Field(&f.Name, rule.Required, rules.PersonName()),
        rule.Field(&f.Country, rule.Required, rules.CountryCode().Allow("AE","SA","SY")),
        rule.Field(&f.Phone, rule.Required, rules.PhoneNumber().MatchCountryField("country")),
        rule.Field(&f.IBAN, rules.IBAN().Strict()),
    )
}
```

Use the native Required/Present rules for missing or blank input. The
framework skips non-implicit rules for blank fields. Custom errors return
validation.Failure; cancellation, configuration and database errors propagate.
Builders are copied, slice/map inputs are cloned. Use .Message or .Locale("ar") on supported builders, WithLocale(ctx,"ar") for request-scoped default, or Localized(rule,resolver) for application translations. Native rule messages and field labels remain available.
No remote calls are made by format validators.

## Rules

- Geography: CountryCode, CountryCodeAlpha3, CountryNumericCode, SubdivisionCode, CurrencyCode, CurrencyNumericCode, LanguageCode, LocaleCode, DialCode.
- Identity: PersonName, GivenName, FamilyName, Username, PhoneNumber, MobileNumber, LandlineNumber, E164, PhoneCountryMatch, PhoneDialCodeMatch, DisposableEmail, BusinessEmail.
- Unicode: ValidUTF8, NoInvisibleCharacters, NoControlCharacters, NoBidiControls, UnicodeNormalized, AllowedScripts, NoWhitespace.
- Finance: IBAN, IBANCountry, BIC, BankAccountNumber (explicit country policy), CreditCardNumber, CardExpiryDate, CVV, Decimal, DecimalScale, DecimalPrecision, MoneyAmount, PositiveAmount, NonNegativeAmount, CurrencyAmount, Percentage, ExchangeRate, LEI, ISIN.
- Formats: ISBN10/13, ISSN, EAN8/13, UPC, GTIN, CIDR, PrivateIP, PublicIP, DomainName, Hostname, PortNumber, RGBColor, Base64URL, SemanticVersion, Latitude, Longitude, GeoCoordinates.
- Business: Delimited, OneOfRules, AllOfRules, ExactlyOneOfRules, NoneOfRules, UniqueBy, DateRange, Age, WorkingDay, BusinessHours, CountryCurrencyMatch, MutuallyExclusive, RequiredTogether, FileChecksum.
- Database: ModelsExist/ModelsBelongTo (typed batch callbacks and TenantSQLBatchLookup and SQLBatchLookup), ModelOwnedBy, AuthorizedModel, ScopedExists and ScopedUnique (native database rules).

Reuse framework MACAddress, HexColor, Base64, Timezone, Required, Each, When,
Exists, Unique, etc. We deliberately do not duplicate equivalent checks.

See docs/contracts.md and ROADMAP.md for detailed limits and remaining gates.

## Custom policies and registries

```go
r := rules.PersonName(rules.NamePolicy{
    Scripts: []string{"Arabic", "Latin"},
    MaxRunes: 100,
    RequireNFC: true,
})
codes, err := rules.NewCodeRegistry("tenant-policy-2026", "AE", "XK")
if err != nil { return err }
country := rules.CountryCode().WithRegistry(codes)
```

The default registry excludes user-assigned country codes. A custom registry
replaces membership, retains strict ASCII syntax, and does not imply an
official ISO assignment. The current currency snapshot is 2026-09-17; see
[registry provenance](docs/registries.md). Money rules reject codes without
applicable minor units.

## Database adapters

```go
lookup := rules.TenantSQLBatchLookup[string]("users", "id", "tenant_id", tenantID, func(q *db.Query) *db.Query {
    return q.WhereNull("deleted_at")
})
ruleForIDs := rules.ModelsExist(lookup)
```

An optional adapter at `adapters/mongodb` accepts a MongoDB collection,
field name and nonempty application-owned scope. It uses a single bounded
query, an AND with the requested IDs and a projection. Callers must own
authorization, tenant policy and client lifetime. No untrusted filter
documents. See [API](docs/api.md) and [release gates](docs/release.md).
