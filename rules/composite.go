package rules

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/validation"
)

// Composite checks all child rules and preserves operational errors even
// if a different child passes. Use only ordinary value rules, not rule.Each,
// rule.When, Bail or unresolved pointer-based rules.
func compose(mode string, children ...validation.Rule) Rule {
	children = slices.Clone(children)
	return newRule(mode, func(ctx context.Context, f validation.Field) (bool, error) {
		if len(children) == 0 || len(children) > 32 {
			return false, ErrConfiguration
		}
		passes := 0
		for _, child := range children {
			if !ordinaryRule(child) {
				return false, ErrConfiguration
			}
			if err := ctx.Err(); err != nil {
				return false, err
			}
			err := child.Validate(ctx, f)
			if err == nil {
				passes++
				continue
			}
			var failure *validation.Failure
			if !errors.As(err, &failure) {
				return false, err
			}
		}
		switch mode {
		case "one_of":
			return passes > 0, nil
		case "all_of":
			return passes == len(children), nil
		case "exactly_one_of":
			return passes == 1, nil
		case "none_of":
			return passes == 0, nil
		}
		return false, ErrConfiguration
	})
}
func OneOfRules(children ...validation.Rule) Rule { return compose("one_of", children...) }
func AllOfRules(children ...validation.Rule) Rule { return compose("all_of", children...) }
func ExactlyOneOfRules(children ...validation.Rule) Rule {
	return compose("exactly_one_of", children...)
}
func NoneOfRules(children ...validation.Rule) Rule { return compose("none_of", children...) }

type DelimitedRule struct {
	children        []validation.Rule
	separator       string
	min, max        int
	distinct, trim  bool
	message, locale string
}

func Delimited(children ...validation.Rule) DelimitedRule {
	return DelimitedRule{children: slices.Clone(children), separator: ",", min: 1, max: 100}
}
func (r DelimitedRule) Separator(s string) DelimitedRule { r.separator = s; return r }
func (r DelimitedRule) Min(n int) DelimitedRule          { r.min = n; return r }
func (r DelimitedRule) Max(n int) DelimitedRule          { r.max = n; return r }
func (r DelimitedRule) Distinct() DelimitedRule          { r.distinct = true; return r }
func (r DelimitedRule) TrimItems() DelimitedRule         { r.trim = true; return r }
func (r DelimitedRule) Message(s string) DelimitedRule   { r.message = s; return r }
func (r DelimitedRule) Locale(s string) DelimitedRule    { r.locale = s; return r }
func (r DelimitedRule) Validate(ctx context.Context, f validation.Field) error {
	return newRule("delimited", func(ctx context.Context, f validation.Field) (bool, error) {
		if r.separator == "" || len(r.separator) > 32 || r.min < 0 || r.max < 1 || r.max > 1000 || r.min > r.max || len(r.children) == 0 || len(r.children) > 32 {
			return false, ErrConfiguration
		}
		s, ok := text(f)
		if !ok {
			return false, nil
		}
		items := strings.SplitN(s, r.separator, r.max+1)
		if len(items) < r.min || len(items) > r.max {
			return false, nil
		}
		seen := map[string]bool{}
		valid := true
		for i, item := range items {
			if err := ctx.Err(); err != nil {
				return false, err
			}
			if r.trim {
				item = strings.TrimSpace(item)
			}
			if item == "" || r.distinct && seen[item] {
				valid = false
				continue
			}
			seen[item] = true
			childField := validation.Field{Path: fmt.Sprintf("%s.%d", f.Path, i), Value: item, Present: true}
			for _, child := range r.children {
				if !ordinaryRule(child) {
					return false, ErrConfiguration
				}
				err := child.Validate(ctx, childField)
				if err != nil {
					var failure *validation.Failure
					if !errors.As(err, &failure) {
						return false, err
					}
					valid = false
				}
			}
		}
		return valid, nil
	}).Message(r.message).Locale(r.locale).WithReplacements(map[string]string{
		"min": strconv.Itoa(r.min), "max": strconv.Itoa(r.max), "separator": r.separator,
	}).Validate(ctx, f)
}

// UniqueBy accepts a typed slice and a pure key extractor. A missing key fails.
func UniqueBy[T any, K comparable](key func(T) (K, bool)) Rule {
	return newRule("unique_by", func(ctx context.Context, f validation.Field) (bool, error) {
		if key == nil {
			return false, ErrConfiguration
		}
		rv := reflect.ValueOf(f.Value)
		if !rv.IsValid() || rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array || rv.Len() > 10000 {
			return false, nil
		}
		seen := map[K]bool{}
		for i := 0; i < rv.Len(); i++ {
			if err := ctx.Err(); err != nil {
				return false, err
			}
			v, ok := rv.Index(i).Interface().(T)
			if !ok {
				return false, nil
			}
			k, ok := key(v)
			if !ok || !reflect.ValueOf(k).IsValid() || !reflect.ValueOf(k).Comparable() || seen[k] {
				return false, nil
			}
			seen[k] = true
		}
		return true, nil
	})
}
func siblingPresence(code string, together bool, paths ...string) Rule {
	paths = slices.Clone(paths)
	r := newRule(code, func(_ context.Context, f validation.Field) (bool, error) {
		if len(paths) == 0 || len(paths) > 64 {
			return false, ErrConfiguration
		}
		count := 0
		if f.Present && !f.Empty() {
			count++
		}
		seen := make(map[string]bool, len(paths))
		for _, path := range paths {
			if path == "" || seen[path] {
				return false, ErrConfiguration
			}
			seen[path] = true
			other := f.Other(path)
			if other.Path == f.Path {
				return false, ErrConfiguration
			}
			if other.Present && !other.Empty() {
				count++
			}
		}
		if together {
			return count == 0 || count == len(paths)+1, nil
		}
		return count <= 1, nil
	})
	r.implicit = true
	return r
}
func MutuallyExclusive(paths ...string) Rule {
	return siblingPresence("mutually_exclusive", false, paths...)
}
func RequiredTogether(paths ...string) Rule {
	return siblingPresence("required_together", true, paths...)
}

// ordinaryRule rejects native metadata-only wrappers that cannot be invoked
// as independent field validators. Pointer-based rules still need native
// resolution; the caller is responsible for using standalone rules.
func ordinaryRule(r validation.Rule) bool {
	if r == nil {
		return false
	}
	v := reflect.ValueOf(r)
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface, reflect.Func, reflect.Map, reflect.Slice:
		if v.IsNil() {
			return false
		}
	}
	if _, ok := r.(interface{ UnwrapRules() []validation.Rule }); ok {
		return false
	}
	if _, ok := r.(interface {
		EachSpec() ([]validation.Rule, string, string)
	}); ok {
		return false
	}
	if b, ok := r.(interface{ Bail() bool }); ok && b.Bail() {
		return false
	}
	return true
}
