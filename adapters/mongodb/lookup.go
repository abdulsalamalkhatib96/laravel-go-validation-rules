// Package mongodb provides an optional MongoDB adapter. Importing rules alone
// does not initialize a MongoDB connection or require a running broker.
package mongodb

import (
	"context"
	"math"
	"reflect"
	"regexp"
	"time"

	"github.com/abdulsalamalkhatib96/laravel-go-validation-rules/rules"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var fieldName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Lookup constructs a scoped batch lookup. Scope must be a nonempty,
// application-owned trusted BSON document (tenant and soft-delete policy).
// The caller owns the collection and client. No untrusted filter operators.
func Lookup[K comparable](collection *mongo.Collection, column string, scope bson.D) (rules.BatchLookup[K], error) {
	if collection == nil || !fieldName.MatchString(column) || len(scope) == 0 {
		return nil, rules.ErrConfiguration
	}
	data, err := bson.Marshal(scope)
	if err != nil {
		return nil, err
	}
	var fixed bson.D
	if err := bson.Unmarshal(data, &fixed); err != nil {
		return nil, err
	}
	return func(ctx context.Context, ids []K) ([]K, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if len(ids) == 0 || len(ids) > 1000 {
			return nil, rules.ErrConfiguration
		}
		values := make(bson.A, 0, len(ids))
		for _, id := range ids {
			value, ok := scalarID(id)
			if !ok {
				return nil, rules.ErrConfiguration
			}
			values = append(values, value)
		}
		filter := bson.D{{Key: "$and", Value: bson.A{
			fixed, bson.D{{Key: column, Value: bson.D{{Key: "$in", Value: values}}}},
		}}}
		projection := bson.D{{Key: column, Value: 1}}
		if column != "_id" {
			projection = append(projection, bson.E{Key: "_id", Value: 0})
		}
		cursor, err := collection.Find(ctx, filter, options.Find().SetProjection(projection).SetLimit(1001))
		if err != nil {
			return nil, err
		}
		defer func() {
			cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			_ = cursor.Close(cleanup)
		}()
		out := make([]K, 0, len(ids))
		for cursor.Next(ctx) {
			if len(out) >= 1000 {
				return nil, rules.ErrConfiguration
			}
			var id K
			if err := cursor.Current.Lookup(column).Unmarshal(&id); err != nil {
				return nil, err
			}
			out = append(out, id)
		}
		return out, cursor.Err()
	}, nil
}

// scalarID strips custom marshaling behavior and rejects query-valued
// operands such as BSON regex. Named string and integer IDs remain usable.
func scalarID(id any) (any, bool) {
	if oid, ok := id.(bson.ObjectID); ok {
		return oid, true
	}
	v := reflect.ValueOf(id)
	switch v.Kind() {
	case reflect.String:
		if v.Len() == 0 || v.Len() > 1024 {
			return nil, false
		}
		return v.String(), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int(), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if v.Uint() > math.MaxInt64 {
			return nil, false
		}
		return int64(v.Uint()), true
	default:
		return nil, false
	}
}
