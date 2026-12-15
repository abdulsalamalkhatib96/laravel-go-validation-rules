package rules

import (
	"context"
	"errors"
	"math"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func TestLookupIDIntegrity(t *testing.T) {
	ctx := context.Background()
	called := false
	batch := ModelsBelongTo(func(_ context.Context, ids []any) ([]any, error) { called = true; return ids, nil })
	single := AuthorizedModel(func(context.Context, any) (bool, error) { called = true; return true, nil })
	for _, invalid := range []any{(*int)(nil), math.NaN(), []string{"not comparable"}, [1]float64{math.NaN()}} {
		expectFailure(t, batch.Validate(ctx, validation.Field{Value: []any{invalid}, Present: true}))
		expectFailure(t, single.Validate(ctx, validation.Field{Value: invalid, Present: true}))
	}
	if called {
		t.Error("invalid ID reached a callback")
	}
	badOutput := ModelsExist(func(context.Context, []any) ([]any, error) { return []any{(*int)(nil)}, nil })
	if err := badOutput.Validate(ctx, validation.Field{Value: []any{42}, Present: true}); !errors.Is(err, ErrConfiguration) {
		t.Fatalf("bad result: %v", err)
	}
}

func TestSQLLookupBoundaries(t *testing.T) {
	queries := 0
	conn, err := db.Open(db.Config{URL: "sqlite::memory:", Listener: func(context.Context, db.ExecutedQuery) { queries++ }}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx := conn.Context(context.Background())
	for _, stmt := range []string{
		"create table items (id text, tenant_id text)",
		"with recursive seq(n) as (select 1 union all select n+1 from seq where n<1001) insert into items select 'a','one' from seq",
	} {
		if _, err = conn.Exec(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	queries = 0
	form := struct{ ID string }{"a"}
	for _, scope := range []any{(*string)(nil), []byte(nil)} {
		for _, r := range []validation.Rule{ScopedExists("items", "id", "tenant_id", scope), ScopedUnique("items", "id", "tenant_id", scope)} {
			if _, err := validation.Validate(ctx, &form, rule.Field(&form.ID, r)); !errors.Is(err, ErrConfiguration) {
				t.Errorf("invalid scope reached SQL: %v", err)
			}
		}
	}
	for _, scope := range []func(*db.Query) *db.Query{
		func(q *db.Query) *db.Query { return q },
		func(q *db.Query) *db.Query { return q.Limit(1) },
		func(q *db.Query) *db.Query { return nil },
	} {
		lookup := SQLBatchLookup[string]("items", "id", scope)
		if _, err := lookup(ctx, []string{"a"}); !errors.Is(err, ErrConfiguration) {
			t.Errorf("empty filter: %v", err)
		}
	}
	if queries != 0 {
		t.Errorf("observed %d unscoped queries", queries)
	}
	lookup := SQLBatchLookup[string]("items", "id", func(q *db.Query) *db.Query { return q.Where("tenant_id", "=", "one") })
	queries = 0
	if result, err := lookup(ctx, []string{"a"}); !errors.Is(err, ErrConfiguration) || result != nil || queries != 1 {
		t.Errorf("overflow: rows=%d queries=%d err=%v", len(result), queries, err)
	}
	if _, err = conn.Exec(ctx, "delete from items where rowid=1"); err != nil {
		t.Fatal(err)
	}
	if result, err := lookup(ctx, []string{"a"}); err != nil || len(result) != 1000 {
		t.Errorf("boundary: rows=%d err=%v", len(result), err)
	}
}
