# Release status

The documented functional scope is implemented. Full CI and exact registry
comparison passed at abadf7be98776394feb6ee138c34178ec871478b.
The previous measured project-wide coverage was 93.2%, above the 90%
stable target. This release candidate replaces the currency generator's
data source with Apache-2.0 Moov metadata, retaining the same 176 verified
records and Unicode-3.0 subdivision data (5046 exact-reference codes).

First public beta v0.9.0 is gated on the exact release commit's CI and
registry verification. Stable v1.0.0 still requires independent security
review, API compatibility review and real-world adoption. No new feature
expansion is planned before feedback. See docs/release.md.
