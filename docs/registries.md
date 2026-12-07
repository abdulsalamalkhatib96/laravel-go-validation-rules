# International registry provenance

- ISO 3166-1: assigned alpha-2 list (249 codes), with alpha-3 and numeric
  mappings via biter777/countries v1.7.5 (BSD-2-Clause). Tests verify round
  trips for every assigned code. This does not certify the subdivision
  dataset against a current ISO publication.
- ISO 4217: code/numeric/minor-unit facts extracted from the 2026-09-17
  List One XML snapshot at https://github.com/unitsml/iso4217/blob/main/raw/list-one.xml
  (blob 1b8df1bec436592b955286d4e39c72518be9e444). The maintenance agency is SIX:
  https://www.six-group.com/en/products-services/financial-information/market-reference-data/data-standards.html .
  Direct download was not available during development; the pinned mirror
  is the source of the checked-in table. 176 entries after excluding
  XXX and XTS. Withdrawn codes (including BGN) are not accepted by default;
  funds and metals may be valid codes but minor-unit N.A. fails CurrencyAmount.
  No names or full source XML are redistributed.
- Phone/calling codes: pinned phonenumbers/v2 v2.1.0 (upstream library).
- IBAN: pinned bowerbird-si/laravel-go-iban v0.1.0 (MIT), which documents
  SWIFT registry Release 103 and per-row provenance.
- Unicode and language tags: Go's Unicode tables and pinned x/text v0.44.0.

The read-only Registry review workflow downloads the official currency
list monthly and diffs the generated facts against the repository. Any
difference requires human review and a normal tested commit. No automatic
replacement, no runtime network call. For other registries, review upstream
release notes and authoritative changes before dependency updates.
CodeRegistry permits explicit application membership data, with syntax
checks and version labels. A custom table is not an official assignment.

## Subdivision review and redistribution

The pinned countries v1.7.5 code is BSD-2-Clause. It was released in 2024
and is not a current-subdivision guarantee. The review workflow now compares
both missing and extra codes with Debian iso-codes v4.20.1, a versioned
secondary reference distributed under LGPL-2.1-or-later
(https://packages.debian.org/en/source/sid/iso-codes).
The reference file is fetched only for CI comparison and is not included
in the module. Differences require review against ISO's maintenance
agency, not automatic replacement. ISO 3166-2:2020 was confirmed in 2025
(https://www.iso.org/standard/72483.html); that does not freeze the codes.

SIX provides free access to its currency lists, but free access is not
an explicit redistribution license. The checked-in table retains only
code, numeric and minor-unit facts, not the XML or names. The rights status
of the extracted table still requires documented approval or replacement
with an appropriately licensed source before public versioned publication.
The MIT license applies to this project's own code, not third-party data.
Do not label the entire registry set as independently certified.
