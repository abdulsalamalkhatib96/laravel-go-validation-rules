# Third-party notices

The library's original implementation is MIT-licensed. Third-party data
and dependencies retain their respective licenses; the root MIT license
does not relicense them.

- Currency metadata: derived from the Moov Authors' Apache-2.0-licensed
  iso4217.go at commit b61e810c51486036ee4494916d4ffe81d1f61e7e
  (https://github.com/moov-io/iso4217). Changes: select active ISO code
  membership, omit names, retain numeric code and minor-unit count, and
  use -1 for the 11 non-applicable units. Full upstream Apache license:
  licenses/Apache-2.0-moov.txt. The pinned source has no separate NOTICE
  file in its repository tree.
- Subdivision data: Unicode CLDR release-49, Unicode License v3,
  copyright Unicode, Inc. Full notice: licenses/Unicode-3.0.txt.
  Expanded regular ranges and retained 19 reviewed territory assignments.
- Country mappings: biter777/countries v1.7.5 (BSD-2-Clause).
- Phone matching uses [nyaruka/phonenumbers/v2 v2.1.1](https://github.com/nyaruka/phonenumbers/blob/v2.1.1/LICENSE)
  (MIT). The port uses [libphonenumber v9.0.45](https://github.com/google/libphonenumber/tree/v9.0.45)
  for code and metadata (Apache-2.0). See the upstream LICENSE files.
- IBAN uses bowerbird-si/laravel-go-iban v0.2.0 (MIT). See the
  [upstream NOTICE](https://github.com/bowerbird-si/laravel-go-iban/blob/v0.2.0/NOTICE)
  for country data provenance and additional notices.
- Go x/text, x/net and x/mod: BSD-3-Clause. Other dependencies retain
  their upstream notices and licenses; see go.mod and go.sum.

ISO code use is permitted free of charge by ISO. SIX XML and Debian
iso-codes data are comparison inputs only, downloaded in CI, not bundled
as source XML/JSON. This repository does not publish ISO standards text.
See docs/registries.md for source pins and limitations.
