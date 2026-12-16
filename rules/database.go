package rules

import (
	"context"
	"database/sql/driver"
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

func nilLookupValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Chan, reflect.Func, reflect.Map, reflect.Pointer, reflect.Slice, reflect.UnsafePointer:
		return v.IsNil()
	}
	return false
}

func validLookupID(id any) bool {
	v := reflect.ValueOf(id)
	// Map keys must also equal themselves, including composite keys.
	return !nilLookupValue(v) && v.Comparable() && v.Equal(v)
}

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
			if !ok || !validLookupID(id) {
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
			if !validLookupID(id) {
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
		if !ok || !validLookupID(id) {
			return false, nil
		}
		return check(ctx, id)
	})
}

// Capture tenant values while constructing a rule. Do not retain an
// application pointer or a caller-owned byte slice across requests.
func snapshotScope(value any) (any, bool) {
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.String, reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Interface(), true
	case reflect.Slice, reflect.Array:
		if v.Type().Elem().Kind() != reflect.Uint8 || nilLookupValue(v) {
			return nil, false
		}
		copied := reflect.New(v.Type())
		if v.Kind() == reflect.Slice {
			copied.Elem().Set(reflect.MakeSlice(v.Type(), v.Len(), v.Len()))
		}
		reflect.Copy(copied.Elem(), v)
		if custom, ok := copied.Interface().(driver.Valuer); ok {
			return custom, true
		}
		return copied.Elem().Bytes(), true
	}
	return nil, false
}

// Reuse native parameterized database checks. Column and table identifiers
// must be static trusted application values; validation is not a unique index.
func ScopedExists(table, column, scopeColumn string, scopeValue any) validation.Rule {
	scopeValue, ok := snapshotScope(scopeValue)
	if !sqlIdentifier.MatchString(table) || !sqlIdentifier.MatchString(column) || !sqlIdentifier.MatchString(scopeColumn) || !ok {
		return Rule{configErr: ErrConfiguration, implicit: true}
	}
	return rule.Exists(table, column).Where(scopeColumn, scopeValue)
}
func ScopedUnique(table, column, scopeColumn string, scopeValue any) validation.Rule {
	scopeValue, ok := snapshotScope(scopeValue)
	if !sqlIdentifier.MatchString(table) || !sqlIdentifier.MatchString(column) || !sqlIdentifier.MatchString(scopeColumn) || !ok {
		return Rule{configErr: ErrConfiguration, implicit: true}
	}
	return rule.Unique(table, column).Where(scopeColumn, scopeValue)
}

// TenantSQLBatchLookup always applies tenant equality outside the optional
// group. A deferred or OR predicate cannot widen the tenant boundary.
func TenantSQLBatchLookup[K comparable](table, column, tenantColumn string, tenant any, extra func(*db.Query) *db.Query) BatchLookup[K] {
	value, ok := snapshotScope(tenant)
	if !ok || !sqlIdentifier.MatchString(tenantColumn) {
		return func(context.Context, []K) ([]K, error) { return nil, ErrConfiguration }
	}
	return SQLBatchLookup[K](table, column, func(q *db.Query) *db.Query {
		scoped := q.Where(tenantColumn, "=", value)
		if extra == nil {
			return scoped
		}
		var valid bool
		grouped := scoped.WhereGroup(func(sub *db.Query) *db.Query {
			if result := extra(sub); result != nil {
				valid = true
				return result
			}
			return sub
		})
		if !valid || grouped == scoped {
			return nil
		}
		return grouped
	})
}

// SQLBatchLookup uses native parameterized WhereIn and a mandatory grouped
// scope. Scope and identifiers must be trusted application configuration.
func SQLBatchLookup[K comparable](table, column string, scope func(*db.Query) *db.Query) BatchLookup[K] {
	return func(ctx context.Context, ids []K) ([]K, error) {
		if !sqlIdentifier.MatchString(table) || !sqlIdentifier.MatchString(column) || scope == nil || len(ids) == 0 || len(ids) > 1000 {
			return nil, ErrConfiguration
		}
		for _, id := range ids {
			if !validLookupID(id) {
				return nil, ErrConfiguration
			}
		}
		base := db.Table(table).WhereIn(column, ids)
		grouped := base.WhereGroup(func(q *db.Query) *db.Query {
			if filtered := scope(q); filtered != nil {
				return filtered
			}
			return q
		})
		// Laravel Go v0.3.0 returns the original immutable query for an
		// empty group. Keep TestSQLLookupBoundaries on framework upgrades.
		if grouped == base {
			return nil, ErrConfiguration
		}
		found, err := grouped.Limit(1001).Pluck[K](ctx, column)
		if err != nil {
			return nil, err
		}
		if len(found) > 1000 {
			return nil, ErrConfiguration
		}
		return found, nil
	}
}

var sqlIdentifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
