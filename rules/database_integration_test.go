package rules

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/validation"
)

func TestSQLBatchTenantScope(t *testing.T) {
	queries := 0
	conn, err := db.Open(db.Config{URL: "sqlite::memory:", Listener: func(context.Context, db.ExecutedQuery) { queries++ }}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx := conn.Context(context.Background())
	for _, sql := range []string{
		"create table users (id text primary key, tenant_id text not null, deleted_at text null)",
		"insert into users values ('a','tenant-one',null), ('b','tenant-two',null), ('c','tenant-one','deleted')",
	} {
		if _, err := conn.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	lookup := SQLBatchLookup[string]("users", "id", func(q *db.Query) *db.Query {
		return q.Where("tenant_id", "=", "tenant-one").WhereNull("deleted_at")
	})
	r := ModelsExist(lookup)
	queries = 0
	if err := r.Validate(ctx, validation.Field{Value: []string{"a", "a"}, Present: true}); err != nil || queries != 1 {
		t.Fatalf("expected one deduplicated query, got %d %v", queries, err)
	}
	for _, id := range []string{"b", "c", "missing", "a' OR 1=1 --"} {
		var failure *validation.Failure
		if err := r.Validate(ctx, validation.Field{Value: []string{"a", id}, Present: true}); !errors.As(err, &failure) {
			t.Fatalf("scope or injection: %v", err)
		}
	}
	for _, tc := range []struct {
		r     validation.Rule
		value string
		valid bool
	}{
		{ScopedExists("users", "id", "tenant_id", "tenant-one"), "a", true},
		{ScopedExists("users", "id", "tenant_id", "tenant-one"), "b", false},
		{ScopedUnique("users", "id", "tenant_id", "tenant-one"), "a", false},
		{ScopedUnique("users", "id", "tenant_id", "tenant-one"), "b", true},
	} {
		err := tc.r.Validate(ctx, validation.Field{Value: tc.value, Present: true})
		if (err == nil) != tc.valid {
			t.Fatalf("scoped single lookup: %v", err)
		}
	}
	if _, err := conn.Exec(ctx, "drop table users"); err != nil {
		t.Fatal(err)
	}
	err = r.Validate(ctx, validation.Field{Value: []string{"a"}, Present: true})
	var failure *validation.Failure
	if err == nil || errors.As(err, &failure) {
		t.Fatalf("database error swallowed: %v", err)
	}
}
