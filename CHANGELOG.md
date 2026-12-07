# Changelog

## Unreleased

Native foundation, international codes, Unicode/name and phone rules, exact
financial and checksum validation, formats, composites, business rules and
typed database callback adapters. Initial CI and tests. No stable release.

### Release hardening

- Fail closed for invalid domain policy configuration, with precomputed
  immutable domain matching.
- Reject contradictory numeric policies and attempts to widen protocol
  limits; preserve exact financial arithmetic.
- Prevent query-valued MongoDB IN operands, test concurrent rule use
  and scoped SQL validation.
- Extend versioned registry comparison, document remaining data rights
  review and expand coverage across rules, localization and examples.

- Replace outdated subdivision membership with licensed CLDR release-49 regular validity; document differences from ISO and retain custom registry support.
- Prior CI passed with 93.2% statement coverage and no vulnerabilities reported by govulncheck.

- Reconcile 19 territory assignments categorized as deprecated for CLDR locales but retained in Debian iso-codes; require exact reference equality instead of suppressing differences.
