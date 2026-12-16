# API reference

All constructors in rules implement go.laravel.com/validation.Rule.
Attach with rule.Field or call Validate explicitly; direct calls do not
perform the framework's optional-field skip logic. Use rule.Required or
rule.Present for missing input. Context cancellation, configuration errors
and database failures are not validation failures.

| Family | Rules and contracts |
| --- | --- |
| Geographic | CountryCode (alpha-2), CountryCodeAlpha3, CountryNumericCode (3 digits), SubdivisionCode, CurrencyCode, CurrencyNumericCode, DialCode: exact membership, strict ASCII; allow/deny/custom registry builders |
| Language | LanguageCode (lowercase 2/3-letter base), LocaleCode (BCP 47 via x/text) |
| Names | PersonName, GivenName, FamilyName: Unicode grammar; optional NamePolicy max runes, script restriction, NFC, ZWNJ and spaces; Username: ASCII 3–32 |
| Phone | PhoneNumber, MobileNumber, LandlineNumber, PhoneCountryMatch, PhoneDialCodeMatch; region/allowlist/sibling options; E164 is syntax only |
| Email | DisposableEmail denies listed domains/subdomains, BusinessEmail allows explicit domains; no DNS |
| Unicode | ValidUTF8, NoInvisibleCharacters, NoControlCharacters, NoBidiControls, UnicodeNormalized (NFC), AllowedScripts, NoWhitespace |
| Bank | IBAN, IBANCountry, Strict, Countries, NationalChecksum; BIC syntax, BankAccountNumber with country policies |
| Financial | CreditCardNumber (Luhn, 12–19 digits), CVV (3/4 digits), CardExpiryDate (MM/YYYY); Decimal, DecimalScale, DecimalPrecision, MoneyAmount, PositiveAmount, NonNegativeAmount, CurrencyAmount, Percentage, ExchangeRate, LEI, ISIN |
| Data | ISBN10, ISBN13, ISSN, EAN8, EAN13, UPC, GTIN, RGBColor, Base64URL (unpadded), SemanticVersion |
| Network | CIDR, PublicIP, PrivateIP, DomainName, Hostname, PortNumber (1–65535) |
| Coordinates | Latitude, Longitude (exact text/integer bounds), GeoCoordinates(longitudeField) |
| Composite | Delimited (1–100 default, custom separator, limits, distinct, trim), OneOfRules, AllOfRules, ExactlyOneOfRules, NoneOfRules, UniqueBy |
| Business | DateRange, Age, WorkingDay, BusinessHours, CountryCurrencyMatch, MutuallyExclusive, RequiredTogether, FileChecksum (SHA-256) |
| Database | ModelsExist, ModelsBelongTo, ModelOwnedBy, AuthorizedModel, ScopedExists, ScopedUnique, TenantSQLBatchLookup, SQLBatchLookup; adapters/mongodb.Lookup |

CodeRule.Allow/Deny replace each respective list; case-insensitive uses
ASCII uppercase. NewCodeRegistry takes a version label and canonical codes,
returns an immutable snapshot. WithRegistry replaces membership and retains
syntax checks; not a claim of official assignment. CodeRegistry.Codes copies.

Decimal Precision and Scale are maxima, ExactScale checks fractional
digit count; use string bounds, no float or exponent notation. CurrencyAmount
uses ISO 4217 minor units. Percentage remains between 0 and 100 even with
custom bounds; positive and nonnegative constructors cannot weaken their
base sign policy. Card format does not prove validity or ownership.

Example:
```go
rules.Decimal().Precision(18).Scale(8).Min("0.01")
rules.IBAN().Strict().Countries("AE", "SA").NationalChecksum(false)
rules.Delimited(rule.Email).Separator(",").Min(1).Max(10).Distinct().TrimItems()
```

Message and Locale copy builders; WithLocale sets a request default.
Localized wraps ordinary value rules and customizes Failure only. Do not
wrap rule.Each, rule.When or Bail in composite/Delimited rules. Use native
framework features for MACAddress, HexColor, Base64, Timezone and presence.
See contracts.md and registries.md for policy boundaries and sources.

### Additional safety contracts

Email domain lists are normalized and validated once when constructed;
invalid configuration returns ErrConfiguration, not a permissive fallback.
MongoDB IN operands are limited to primitive string/integer IDs and
bson.ObjectID; arbitrary BSON query values are rejected. Named string
and integer values are converted to primitives before BSON encoding.
Money bounds, percentage, port, latitude and longitude constraints cannot
be widened using custom min/max or scale. Contradictory decimal
configuration returns ErrConfiguration.

SubdivisionCode defaults to the licensed CLDR release-49 regular snapshot plus 19 documented ISO-style territory assignments, checked against Debian iso-codes v4.20.1. It validates the pinned snapshot, not live ISO 3166-2. Use WithRegistry for a reviewed application-specific ISO table.
