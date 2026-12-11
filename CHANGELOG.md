# Changelog

## v0.9.1 — Public beta

- Fail-closed batch lookup contract for unexpected IDs, extended validator fuzz tests, updated security dependencies and CI actions. Existing validation engine integration and registry scope preserved.
- Tested by the full existing CI matrix on the release commit, including vulnerability checks.
- Pre-1.0 API; not an independent security audit or production certification.

## v0.9.0 — First public beta

- Native Laravel Go validation extensions, with typed immutable builders,
  contextual localization and distinct configuration/operational errors.
- International country, subdivision, currency, language and calling codes;
  Unicode names and identity, phone, financial, IBAN, network and format rules.
- Exact decimal arithmetic, composite and cross-field business validation,
  scoped SQL and optional MongoDB batch adapters.
- 249 assigned countries, 5046 subdivision reference codes, 176 current
  currency codes. Licensed upstream data provenance and reproducible CI checks.
- Security hardening, race and fuzz tests, compatibility and usage docs.
- Independent project; pre-1.0 API, no production certification or independent
  security audit. See docs/contracts.md for limitations.
