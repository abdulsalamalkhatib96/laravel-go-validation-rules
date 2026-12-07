# Laravel Go Validation Rules

Independent native validation extensions for Laravel Go. MIT. Development
snapshot; API and registry coverage are not yet certified. Go 1.27, Laravel Go
v0.2.0. No new validation engine or mandatory service provider.

```go
import (
    "go.laravel.com/validation"
    "go.laravel.com/validation/rule"
    "github.com/abdulsalamalkhatib96/laravel-go-validation-rules/rules"
)

type StorePlayer struct {
    Name string
    Country string
    Phone string
    IBAN string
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
- Database: ModelsExist/ModelsBelongTo (typed batch callbacks and native SQLBatchLookup), ModelOwnedBy, AuthorizedModel, ScopedExists and ScopedUnique (native database rules).

Reuse framework MACAddress, HexColor, Base64, Timezone, Required, Each, When,
Exists, Unique, etc. We deliberately do not duplicate equivalent checks.

See docs/contracts.md and ROADMAP.md for detailed limits and remaining gates.
