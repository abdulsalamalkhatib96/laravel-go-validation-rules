# Release policy

First public version: v0.9.0 beta; target Go 1.27.x, Laravel Go v0.2.0.
CI must pass dependency verification, vet, race, SQLite and MongoDB
integration, fuzz, benchmark smoke tests, gofmt and govulncheck for the
exact commit. The manual release workflow refuses existing tags.
For v1.0.0 also require >=90% project-wide statement coverage, reviewed
registry provenance, translation and security review, stable public API,
and practical usage evidence. A clean vulnerability scan is not a full
independent security audit. Do not claim universal name, account, phone or
currency registry accuracy beyond documented scope.
