package rules

import (
	"context"
	"errors"
	"fmt"
	"math"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func TestJoinedFailuresAndOperations(t *testing.T) {
	ctx := t.Context()
	cause := errors.New("backend unavailable")
	form := struct {
		ID string `json:"id"`
	}{"a"}
	broken := rule.Func(func(context.Context, validation.Field) error {
		return fmt.Errorf("child: %w", errors.Join(&validation.Failure{Rule: "alpha"}, cause))
	})
	resolve := func(_ context.Context, key string) string { return "localized " + key }
	for _, r := range []validation.Rule{OneOfRules(rule.In("a"), broken), Delimited(broken), Localized(broken, resolve)} {
		if _, err := validation.Validate(ctx, &form, rule.Field(&form.ID, r)); !errors.Is(err, cause) {
			t.Errorf("lost cause: %v", err)
		}
	}
	multi := Localized(rule.Password.Min(12).MixedCase().Numbers(), resolve)
	failures, err := validation.Validate(ctx, &form, rule.Field(&form.ID, multi))
	if err != nil || len(failures.Messages("id")) != 3 {
		t.Errorf("lost password messages: %v %v", failures, err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if !errors.Is(multi.Validate(canceled, validation.Field{Present: true, Value: "a"}), context.Canceled) {
		t.Error("ignored cancellation")
	}
	during, stop := context.WithCancel(ctx)
	both := Localized(rule.Func(func(context.Context, validation.Field) error { stop(); return cause }), resolve)
	if err := both.Validate(during, validation.Field{Present: true, Value: "a"}); !errors.Is(err, cause) || !errors.Is(err, context.Canceled) {
		t.Errorf("lost cancellation or backend cause: %v", err)
	}
	var missing *Rule
	if _, err := validation.Validate(ctx, &form, rule.Field(&form.ID, Localized(missing, resolve))); !errors.Is(err, ErrConfiguration) {
		t.Errorf("missing child: %v", err)
	}
}
func TestInvalidKeysAndBounds(t *testing.T) {
	expectFailure(t, UniqueBy(func(v float64) (float64, bool) { return v, true }).Validate(t.Context(), validation.Field{Present: true, Value: []float64{math.NaN(), math.NaN()}}))
	for _, r := range []validation.Rule{PositiveAmount().Max("0"), Percentage().Min("110").Max("120"), Latitude().Min("91"), Longitude().Max("-181"), PortNumber().Min("65536"), NonNegativeAmount().Max("-0.001")} {
		if err := r.Validate(t.Context(), validation.Field{Present: true, Value: "x"}); !errors.Is(err, ErrConfiguration) {
			t.Errorf("impossible interval: %v", err)
		}
	}
}
func TestImmutableTenantFilters(t *testing.T) {
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx := conn.Context(t.Context())
	for _, sql := range []string{"create table items (id text, tenant_id)", "insert into items values ('a','one'),('b','two'),('c',x'6f6e65')"} {
		if _, err := conn.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	tenant := "one"
	blob := []byte("one")
	first := ScopedExists("items", "id", "tenant_id", &tenant)
	other := ScopedUnique("items", "id", "tenant_id", &tenant)
	binary := ScopedExists("items", "id", "tenant_id", blob)
	arr := [3]byte{'o', 'n', 'e'}
	fixed := ScopedExists("items", "id", "tenant_id", arr)
	pointer := ScopedExists("items", "id", "tenant_id", &arr)
	arr[0] = 'x'
	tenant = "two"
	copy(blob, "two")
	for i, r := range []validation.Rule{first, other, binary, fixed, pointer} {
		form := struct{ ID string }{[]string{"a", "b", "c", "c", "c"}[i]}
		if failures, err := validation.Validate(ctx, &form, rule.Field(&form.ID, r)); err != nil || len(failures) > 0 {
			t.Errorf("scope %d changed: %v %v", i, failures, err)
		}
	}
}

func TestTenantBatchScope(t *testing.T) {
	conn, err := db.Open(db.Config{URL: "sqlite::memory:"}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx := conn.Context(t.Context())
	for _, sql := range []string{"create table items (id text,tenant_id text)", "insert into items values ('a','one'),('b','two')"} {
		if _, err := conn.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	ids := []string{"a", "b"}
	for _, extra := range []func(*db.Query) *db.Query{nil, func(q *db.Query) *db.Query { return q.Where("id", "=", "a").OrWhere("id", "=", "b") }, func(q *db.Query) *db.Query {
		return q.WhereGroupOn(func(_ *db.DB, sub *db.Query) *db.Query { return sub })
	}} {
		tenant := "one"
		lookup := TenantSQLBatchLookup[string]("items", "id", "tenant_id", &tenant, extra)
		tenant = "two"
		rows, err := lookup(ctx, ids)
		if err != nil || len(rows) != 1 || rows[0] != "a" {
			t.Errorf("tenant isolation %v %v", rows, err)
		}
	}
	for _, lookup := range []BatchLookup[string]{
		TenantSQLBatchLookup[string]("items", "id", "tenant_id", []string{}, nil),
		TenantSQLBatchLookup[string]("items", "id", "tenant_id", "one", func(q *db.Query) *db.Query { return nil }),
		TenantSQLBatchLookup[string]("items", "id", "tenant_id", "one", func(q *db.Query) *db.Query { return q }),
	} {
		if _, err := lookup(ctx, ids); !errors.Is(err, ErrConfiguration) {
			t.Errorf("bad scope %v", err)
		}
	}
}
