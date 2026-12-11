package rules

import (
	"context"
	"reflect"
	"regexp"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// BatchLookup must return the IDs actually visible in the caller's authorized
// tenant scope. Implement with one parameterized IN query per bounded batch.
// The callback owns SQL/MongoDB, soft delete and authorization policy.
type BatchLookup[K comparable] func(context.Context, []K) ([]K, error)

// ModelsExist validates all IDs in a typed list using one bounded lookup.
// Duplicate inputs are deduplicated, not silently treated as missing rows.
func ModelsExist[K comparable](lookup BatchLookup[K]) Rule {
	return modelsExist("models_exist", lookup)
}

func modelsExist[K comparable](code string, lookup BatchLookup[K]) Rule {
	return newRule(code, func(ctx context.Context, f validation.Field) (bool, error) {
		if lookup == nil {
			return false, ErrConfiguration
		}
		rv := reflect.ValueOf(f.Value)
		if !rv.IsValid() || rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array || rv.Len() > 1000 || rv.Len() == 0 {
			return false, nil
		}
		ids := make([]K, 0, rv.Len())
		wanted := map[K]bool{}
		for i := 0; i < rv.Len(); i++ {
			if err := ctx.Err(); err != nil {
				return false, err
			}
			id, ok := rv.Index(i).Interface().(K)
			if !ok || !reflect.ValueOf(id).IsValid() || !reflect.ValueOf(id).Comparable() {
				return false, nil
			}
			if !wanted[id] {
				ids = append(ids, id)
				wanted[id] = true
			}
		}
		found, err := lookup(ctx, ids)
		if err != nil {
			return false, err
		}
		if len(found) > 1000 {
			return false, ErrConfiguration
		}
		remaining := len(wanted)
		for _, id := range found {
			if !reflect.ValueOf(id).IsValid() || !reflect.ValueOf(id).Comparable() {
				return false, ErrConfiguration
			}
			missing, requested := wanted[id]
			if !requested {
				return false, ErrConfiguration
			}
			if missing {
				wanted[id] = false
				remaining--
			}
		}
		return remaining == 0, nil
	})
}
func ModelsBelongTo[K comparable](lookup BatchLookup[K]) Rule {
	return modelsExist("models_belong_to", lookup)
}

type ModelCheck[K comparable] func(context.Context, K) (bool, error)

func ModelOwnedBy[K comparable](check ModelCheck[K]) Rule {
	return scopedModel("model_owned_by", check)
}
func AuthorizedModel[K comparable](check ModelCheck[K]) Rule {
	return scopedModel("authorized_model", check)
}
func scopedModel[K comparable](name string, check ModelCheck[K]) Rule {
	return newRule(name, func(ctx context.Context, f validation.Field) (bool, error) {
		if check == nil {
			return false, ErrConfiguration
		}
		id, ok := f.Value.(K)
		if !ok || !reflect.ValueOf(id).IsValid() || !reflect.ValueOf(id).Comparable() {
			return false, nil
		}
		return check(ctx, id)
	})
}

// Reuse native parameterized database checks. Column and table identifiers
// must be static trusted application values; validation is not a unique index.
func ScopedExists(table, column, scopeColumn string, scopeValue any) validation.Rule {
	if !sqlIdentifier.MatchString(table) || !sqlIdentifier.MatchString(column) || !sqlIdentifier.MatchString(scopeColumn) || scopeValue == nil {
		return Rule{configErr: ErrConfiguration}
	}
	return rule.Exists(table, column).Where(scopeColumn, scopeValue)
}
func ScopedUnique(table, column, scopeColumn string, scopeValue any) validation.Rule {
	if !sqlIdentifier.MatchString(table) || !sqlIdentifier.MatchString(column) || !sqlIdentifier.MatchString(scopeColumn) || scopeValue == nil {
		return Rule{configErr: ErrConfiguration}
	}
	return rule.Unique(table, column).Where(scopeColumn, scopeValue)
}

// SQLBatchLookup uses native parameterized WhereIn and a mandatory grouped
// scope. Scope and identifiers must be trusted application configuration.
func SQLBatchLookup[K comparable](table, column string, scope func(*db.Query) *db.Query) BatchLookup[K] {
	return func(ctx context.Context, ids []K) ([]K, error) {
		if !sqlIdentifier.MatchString(table) || !sqlIdentifier.MatchString(column) || scope == nil || len(ids) == 0 || len(ids) > 1000 {
			return nil, ErrConfiguration
		}
		return db.Table(table).WhereIn(column, ids).WhereGroup(scope).Pluck[K](ctx, column)
	}
}

var sqlIdentifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
