# Contracts and data provenance

Country alpha-2 uses a fixed assigned-code list; alpha-3 and numeric use pinned github.com/biter777/countries v1.7.5 (BSD-2-Clause). Currency uses Apache-2.0 Moov metadata selected by active ISO codes and checked against List One (see registries.md).
Subdivision membership uses the CLDR release-49 regular validity snapshot plus 19 explicitly reviewed territory assignments; it is not a live authoritative ISO registry. See registries.md.
Language and locale use x/text tables; calling codes and phones use
nyaruka/phonenumbers/v2 v2.1.1. Phone format accepts only ASCII digits and
ordinary formatting punctuation; international plus prefix is required
unless default region or sibling country is given. Mobile/landline reject
ambiguous FIXED_LINE_OR_MOBILE. Phone validity does not prove ownership.

IBAN delegates to bowerbird-si/laravel-go-iban v0.2.0 (MIT); strict electronic
or its formatted parser. NationalChecksum(requireSupported) enables upstream national algorithms, optionally rejecting unsupported countries. Domestic account validation requires an explicit country policy.
Card number checks length and Luhn only, not scheme, account or ownership.
Decimal checks original exact decimal text, integral or native numeric.Decimal
values and rejects float fields. Scale is max fractional digits, ExactScale
requires exact count. Precision excludes leading integer zeros and includes
fractional zeros. No exponent notation. Currency digits follow pinned registry.

PersonName is a bounded Unicode policy, not universal name recognition.
Allows letters and combining marks, selected separators and Arabic-script
ZWNJ context; excludes invisible/control/bidi and nonmeaningful letter-only
names. AllowedScripts permits Common and Inherited characters; not a complete
spoofing/confusable policy. DisposableEmail's default list is intentionally
small; inject your maintained list. BusinessEmail is an explicit allowlist,
not evidence of employment. No DNS or network checks.

PublicIP is a conservative literal policy, not complete IANA registry or
SSRF mitigation. DomainName/Hostname validate syntax only, not DNS. Use DNS
resolution, redirect controls and egress restrictions separately.

Composite rules accept ordinary value rules, not framework metadata wrappers.
Delimited validates children individually but reports on the parent field:
the native Failure contract cannot carry a separate child path here.
Business dates accept ISO dates or RFC3339 instants; provide timezone and
clock explicitly for policies. WorkingDay is weekday policy; holidays require
application logic. FileChecksum is SHA-256, bounded streaming; a blocking file
reader must itself support interruption.

Database callbacks must enforce tenant scope, soft-delete and ownership,
with parameterized queries and cancellation. SQLBatchLookup uses Laravel's parameterized WhereIn and mandatory grouped scope; custom callbacks can use MongoDB. The optional adapters/mongodb package accepts a caller-owned collection and trusted nonempty scope. No ORM abstraction or automatic connection setup. ScopedExists/Unique delegate to native rules. Unique
validation cannot prevent races; use database unique indexes. Authorization
must still be enforced independently.

### Scoped database checks on main

ScopedExists and ScopedUnique reject nil and typed-nil scope values before
calling the native rule. ModelsExist, ModelsBelongTo, ModelOwnedBy and
AuthorizedModel reject typed-nil IDs and keys that cannot equal themselves
(such as NaN) before invoking a callback. Unexpected callback output is a
configuration error. Use immutable, comparable value IDs.

SQLBatchLookup requires 1–1,000 input IDs. Its scope must return a query
with a real grouped WHERE condition. Nil, empty and limit-only scopes fail
with ErrConfiguration before a query runs. At most 1,001 rows are read to
detect overflow. More than 1,000 results fail without returning partial
data. This check uses the immutable WhereGroup behavior in Laravel Go
v0.3.0 and is covered by the SQLite contract test. The application must
still supply trusted tenant and soft-delete predicates. A nonempty group
alone cannot establish authorization.

Use TenantSQLBatchLookup for tenant IDs. It binds the tenant separately
from any additional grouped filters, including OR and deferred conditions.
Pass nil when there is no extra filter. Supply static trusted identifiers
and trusted filter builders. SQLBatchLookup checks immediately empty groups,
but cannot tell whether raw or deferred predicates are tautologies.
Explicitly include soft-delete and authorization restrictions as appropriate.

ScopedExists, ScopedUnique and TenantSQLBatchLookup snapshot a string,
integer, bool, byte array or byte slice, or a non-nil pointer to one.
Other scope types fail with ErrConfiguration. Convert custom ID types to
their database representation first. Construct rules per tenant.
UniqueBy rejects nil and non-reflexive keys, including NaN. Numeric ranges
disjoint from a rule's built-in limits are configuration errors.
Localized resolves each validation message independently. Operational
causes in a mixed error tree propagate to the caller.
