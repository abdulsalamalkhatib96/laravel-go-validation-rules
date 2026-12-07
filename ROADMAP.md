# Development status

Implemented: native rule families, typed SQL and optional MongoDB batch
adapters, immutable custom code registries, name policies, locale resolver,
versioned ISO 4217 data, review-only registry updater, integration tests
and fuzz targets.

Remaining release gates: confirm CI on the exact candidate, commit the
expanded module graph and checksums, raise measured project-wide coverage
toward the 90% stable-release target, verify subdivisions and other
upstream registry currency/redistribution notices independently, review
localization and API compatibility, and verify real-world adoption.
Domestic bank-account formats remain application-provided policies;
there is no certified universal national account registry.

The manual release workflow requires successful CI on the exact main
commit; stable v1.0 also requires 90% coverage and explicit review.
No automatic stable release. No duplicate framework rules.
