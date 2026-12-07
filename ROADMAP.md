# Release status

The documented feature scope is implemented. CI run 47809840015 passed
with 93.2% total statement coverage and no known vulnerabilities reported
by govulncheck. Subdivision registry was migrated to licensed CLDR
release-49 plus 19 documented territory assignments; exact snapshot reproduction and independent reference equality are enforced. Official SIX currency comparison passed.

Remaining gates: successful CI on latest commit, verify registry equality after the overlay, document
currency metadata redistribution decision, independent security review
and real-world adoption. Stable release requires explicit review,
90% total coverage and exact-commit CI. No stable or beta tag until
the applicable release gates are met.
