# International registry provenance

- ISO 3166-1: 249 assigned alpha-2 codes, alpha-3 and numeric mappings via
  biter777/countries v1.7.5 (BSD-2-Clause). All assigned codes are round-trip tested.
- Subdivisions: Unicode CLDR release-49 regular validity codes, converted to
  uppercase ISO-style identifiers and filtered to assigned ISO 3166-1 countries.
  5027 regular codes plus 19 explicit territory assignments; source blob c8d3f706f51e73c48878120e426e3c4344030402.
  Source: https://github.com/unicode-org/cldr/blob/release-49/common/validity/subdivision.xml .
  License: Unicode-3.0; full notice in licenses/Unicode-3.0.txt.
  CLDR is a locale-data reference, not an authoritative live ISO 3166-2 registry.
  The previous biter777 subdivision data had 644 missing and 482 extra codes
  against Debian iso-codes v4.20.1. The new table is reproducibly checked against
  CLDR. Run 47811903103 showed 19 missing and zero extra codes against Debian.
  All 19 are present in the CLDR deprecated category (not regular locale
  subdivisions), but are listed as ISO-style assignments by Debian. The
  explicit, reviewed overlay retains only these 19 assignments, not the
  entire deprecated category. CI again requires exact membership against
  the pinned Debian snapshot (5046 codes). This is a versioned reference,
  not a live ISO certification. Use a reviewed custom CodeRegistry when
  jurisdiction-specific changes require it.
- ISO 4217: 176 active codes excluding XXX/XTS. Numeric and minor-unit
  metadata are generated from the explicitly Apache-2.0-licensed Moov
  iso4217.go at commit b61e810c51486036ee4494916d4ffe81d1f61e7e
  (blob 2b7654fcf9416298c483ff71bd5cc8469a0a646d).
  ISO permits free-of-charge use of its codes; the 2026-09-17 SIX List One
  is used to select active membership and independently verify each record.
  For 11 metals/funds/special codes the library rejects CurrencyAmount
  instead of treating non-applicable minor units as zero.
  The generated values match the prior 176 records exactly.
  https://www.iso.org/iso-4217-currency-codes.html
  https://www.six-group.com/en/products-services/financial-information/market-reference-data/data-standards.html
  Apache notice: licenses/Apache-2.0-moov.txt and THIRD_PARTY_NOTICES.md.
  No SIX XML, names or standard text is bundled. We do not claim an open
  license for the SIX source files or independent legal clearance. The beta
  uses the separately licensed code-derived table, not an assumed license
  for the original ISO publication.
- Calling codes and phone: phonenumbers/v2 v2.1.0.
- IBAN: bowerbird-si/laravel-go-iban v0.1.0 (MIT); see upstream SWIFT registry
  provenance. Unicode/language: Go Unicode tables and x/text v0.44.0.

Registry review is read-only and deterministic. Compare sources in CI,
review updates, preserve notices, and never automatically overwrite data.
