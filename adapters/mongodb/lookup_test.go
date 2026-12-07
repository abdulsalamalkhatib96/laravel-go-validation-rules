package mongodb

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/abdulsalamalkhatib96/laravel-go-validation-rules/rules"
	"go.laravel.com/validation"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func TestLookup(t *testing.T) {
	uri := os.Getenv("MONGODB_TEST_URI")
	if uri == "" {
		t.Skip("disposable MongoDB not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI(uri).SetTimeout(5 * time.Second))
	if err != nil {
		t.Fatal(err)
	}
	db := client.Database("validation_" + bson.NewObjectID().Hex())
	t.Cleanup(func() {
		c, stop := context.WithTimeout(context.Background(), 10*time.Second)
		defer stop()
		_ = db.Drop(c)
		_ = client.Disconnect(c)
	})
	col := db.Collection("users")
	_, err = col.InsertMany(ctx, []bson.D{
		{{Key: "_id", Value: "a"}, {Key: "tenant", Value: "one"}},
		{{Key: "_id", Value: "b"}, {Key: "tenant", Value: "two"}},
		{{Key: "_id", Value: "c"}, {Key: "tenant", Value: "one"}, {Key: "deleted_at", Value: time.Now()}},
	})
	if err != nil {
		t.Fatal(err)
	}
	scope := bson.D{{Key: "tenant", Value: "one"}, {Key: "deleted_at", Value: nil}}
	lookup, err := Lookup[string](col, "_id", scope)
	if err != nil {
		t.Fatal(err)
	}
	scope[0].Value = "two"
	r := rules.ModelsExist(lookup)
	if err := r.Validate(ctx, validation.Field{Value: []string{"a", "a"}, Present: true}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"b", "c", "missing"} {
		var failure *validation.Failure
		if err := r.Validate(ctx, validation.Field{Value: []string{"a", id}, Present: true}); !errors.As(err, &failure) {
			t.Fatalf("scope violation %s: %v", id, err)
		}
	}
	if _, err := Lookup[string](col, "_id", nil); !errors.Is(err, rules.ErrConfiguration) {
		t.Fatal("missing scope accepted")
	}
}

func TestScalarIDs(t *testing.T) {
	type custom string
	for _, id := range []any{"id", custom("id"), int32(1), uint32(1), bson.NewObjectID()} {
		if _, ok := scalarID(id); !ok {
			t.Fatalf("valid ID rejected: %T", id)
		}
	}
	for _, id := range []any{nil, "", bson.Regex{Pattern: ".*"}, []string{"a"}, uint64(1 << 63), 1.2} {
		if _, ok := scalarID(id); ok {
			t.Fatalf("unsafe ID accepted: %T", id)
		}
	}
	if _, err := Lookup[string](nil, "_id", bson.D{{Key: "tenant", Value: "one"}}); !errors.Is(err, rules.ErrConfiguration) {
		t.Fatal("nil collection accepted")
	}
}
