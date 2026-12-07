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
- ISO 4217: 176 codes after excluding XXX/XTS, factual code/numeric/minor-unit
  metadata from SIX List One published 2026-09-17. Official XML comparison
  succeeded in run 47809840112; SHA-256
  33139b438657d1cee116ba737807ea71d19d6de4b90f799a09c56f0cc6a1b0ff.
  https://www.six-group.com/en/products-services/financial-information/market-reference-data/data-standards.html
  ISO expressly permits free-of-charge use of country, currency and language
  codes: https://www.iso.org/iso-4217-currency-codes.html .
  No full XML, currency names, or standard text is redistributed. The MIT
  license covers our code, not third-party data. The scope of redistribution
  rights over the complete extracted currency metadata (including minor units)
  remains unconfirmed; no legal clearance is claimed. Review before tagging
  public releases, or adopt a separately licensed source with equivalent facts.
- Calling codes and phone: phonenumbers/v2 v2.1.0.
- IBAN: bowerbird-si/laravel-go-iban v0.1.0 (MIT); see upstream SWIFT registry
  provenance. Unicode/language: Go Unicode tables and x/text v0.44.0.

Registry review is read-only and deterministic. Compare sources in CI,
review updates, preserve notices, and never automatically overwrite data.
