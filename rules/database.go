package rules

import (
	"context"
	"reflect"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// BatchLookup must return the IDs actually visible in the caller's authorized
// tenant scope. Implement with one parameterized IN query per bounded batch.
// The callback owns SQL/MongoDB, soft delete and authorization policy.
type BatchLookup[K comparable] func(context.Context, []K)([]K,error)

// ModelsExist validates all IDs in a typed list using one bounded lookup.
// Duplicate inputs are deduplicated, not silently treated as missing rows.
func ModelsExist[K comparable](lookup BatchLookup[K])Rule{
	return newRule("models_exist",func(ctx context.Context,f validation.Field)(bool,error){
		if lookup==nil{return false,ErrConfiguration}
		rv:=reflect.ValueOf(f.Value)
		if !rv.IsValid()||rv.Kind()!=reflect.Slice&&rv.Kind()!=reflect.Array||rv.Len()>1000||rv.Len()==0{return false,nil}
		ids:=make([]K,0,rv.Len());wanted:=map[K]bool{}
		for i:=0;i<rv.Len();i++{id,ok:=rv.Index(i).Interface().(K);if !ok{return false,nil};if !wanted[id]{ids=append(ids,id);wanted[id]=true}}
		found,err:=lookup(ctx,ids);if err!=nil{return false,err}
		if len(found)>1000{return false,ErrConfiguration}
		for _,id:=range found{delete(wanted,id)}
		return len(wanted)==0,nil
	})
}
func ModelsBelongTo[K comparable](lookup BatchLookup[K])Rule{return ModelsExist(lookup)}
type ModelCheck[K comparable] func(context.Context,K)(bool,error)
func ModelOwnedBy[K comparable](check ModelCheck[K])Rule{return scopedModel("model_owned_by",check)}
func AuthorizedModel[K comparable](check ModelCheck[K])Rule{return scopedModel("authorized_model",check)}
func scopedModel[K comparable](name string,check ModelCheck[K])Rule{
	return newRule(name,func(ctx context.Context,f validation.Field)(bool,error){
		if check==nil{return false,ErrConfiguration};id,ok:=f.Value.(K);if !ok{return false,nil};return check(ctx,id)
	})
}
// Reuse native parameterized database checks. Column and table identifiers
// must be static trusted application values; validation is not a unique index.
func ScopedExists(table,column,scopeColumn string,scopeValue any)validation.Rule{
	return rule.Exists(table,column).Where(scopeColumn,scopeValue)
}
func ScopedUnique(table,column,scopeColumn string,scopeValue any)validation.Rule{
	return rule.Unique(table,column).Where(scopeColumn,scopeValue)
}
