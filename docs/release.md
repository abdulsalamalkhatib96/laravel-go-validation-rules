# Release policy

First public version: v0.9.0 beta; Go 1.27.x, Laravel Go v0.2.0.
The first beta can be published by the exact reviewed release commit's
push workflow, only after both the full test job and registry job pass.
Later releases require manual review and successful CI for the exact SHA.
Never replace an existing tag.

The test job includes dependency verification, vet, race, SQLite and
MongoDB 8 integration, fuzz, benchmarks, gofmt and govulncheck. Registry
verification reproduces the Apache-2.0 Moov currency projection and
Unicode-3.0 subdivision projection, then independently compares both
against SIX and the pinned Debian reference. Data sources and notices are
documented in registries.md and THIRD_PARTY_NOTICES.md. This is a source
and license review, not independent legal advice or certification.

Stable v1.0.0 also requires >=90% project-wide statement coverage,
reviewed public API, independent security review and practical adoption.
A clean scan is not an independent audit. No claim of universal name,
phone, national-account or live registry accuracy is made.
