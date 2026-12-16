# Validation Rules v0.10.0-beta.1

**Beta for evaluation.** The Laravel Go integration targets `go.laravel.com v0.3.0`. Verification uses Go 1.27.5.

TenantSQLBatchLookup binds a fixed tenant separately from optional predicates. SQL rules snapshot scope values. Composite validation preserves operational errors, localization handles multiple failures, and contradictory numeric bounds fail at configuration time.

## Installation

```sh
go get github.com/abdulsalamalkhatib96/laravel-go-validation-rules/rules@v0.10.0-beta.1
```

## Before upgrading

Check custom tenant ID types, stricter validation and metadata updates before upgrading. See docs/contracts.md for scope behavior and THIRD_PARTY_NOTICES.md for data licenses. Independent security review and deployment evidence are pending.

The previous v0.9.1 beta targets Laravel Go v0.2.0. Select the exact version when testing this prerelease.
