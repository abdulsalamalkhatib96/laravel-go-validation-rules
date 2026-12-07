# Development instructions

Use go.laravel.com/validation.Rule; do not introduce another validator.
Use value builders and clone mutable options. Preserve operational errors,
never mutate input, never log raw financial or identity data. Use exact
numeric text for financial checks, native rules for duplicate capabilities,
and pinned upstream registries and licenses. Test with real Laravel
validation.Validate, race tests and fuzz targets. Update docs for every
public rule. Do not tag stable until CI, registry review, coverage and
compatibility gates pass.
