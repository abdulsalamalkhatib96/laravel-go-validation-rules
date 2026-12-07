#!/usr/bin/env bash
set -euo pipefail
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
fetch() {
  curl --fail --show-error --silent --location --retry 2 --max-time 60 --max-filesize 8388608 "$1" -o "$2"
}
fetch 'https://www.six-group.com/dam/download/financial-information/data-center/iso-currrency/lists/list-one.xml' "$tmp/list-one.xml"
fetch 'https://raw.githubusercontent.com/moov-io/iso4217/b61e810c51486036ee4494916d4ffe81d1f61e7e/iso4217.go' "$tmp/moov.go"
python3 scripts/moov-currency-registry.py "$tmp/moov.go" "$tmp/list-one.xml" > "$tmp/currency_data.go"
gofmt -w "$tmp/currency_data.go"
diff -u internal/registry/currency_data.go "$tmp/currency_data.go"
# Independent exact match against the official list. Never commit this XML.
go run scripts/currency-registry.go "$tmp/list-one.xml" > "$tmp/official.go"
gofmt -w "$tmp/official.go"
sed -n '/^const CurrencyVersion/,$p' internal/registry/currency_data.go > "$tmp/current"
sed -n '/^const CurrencyVersion/,$p' "$tmp/official.go" > "$tmp/official"
diff -u "$tmp/current" "$tmp/official"
fetch 'https://raw.githubusercontent.com/unicode-org/cldr/release-49/common/validity/subdivision.xml' "$tmp/cldr.xml"
python3 scripts/subdivision-registry.py "$tmp/cldr.xml" > "$tmp/subdivision_data.go"
diff -u internal/registry/subdivision_data.go "$tmp/subdivision_data.go"
fetch 'https://salsa.debian.org/iso-codes-team/iso-codes/-/raw/v4.20.1/data/iso_3166-2.json' "$tmp/iso_3166-2.json"
ISO_SUBDIVISIONS_REFERENCE="$tmp/iso_3166-2.json" go test -v ./internal/registry
