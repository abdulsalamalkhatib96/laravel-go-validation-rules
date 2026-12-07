# Development status

Initial snapshot covers the rule families from the proposed v0.1–v0.7
roadmap, with bounded input, immutable builders and native integration.
Not yet a release. Remaining: CI compilation/race/fuzz/security checks;
verify pinned registry coverage and data licenses; extend tests and
benchmarks; country-specific non-IBAN bank account policies; configurable
national IBAN checksums; dedicated SQL batch adapter and optional MongoDB
adapter; per-rule localization and resolver; full API review and 90% coverage
target; versioned release and pkg.go.dev verification. Do not claim v1.0
before these gates or implement duplicate framework rules.
