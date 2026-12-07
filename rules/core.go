// Package rules extends Laravel Go's native validation.Rule interface.
package rules

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"

	"go.laravel.com/validation"
)

const MaxInputBytes = 64 * 1024

var ErrConfiguration = errors.New("validation rules: invalid configuration")

// Rule is an immutable builder. Its predicate is pure or explicitly
// context-aware. Configuration errors and operational errors are not failures.
type Rule struct {
	code      string
	check     func(context.Context, validation.Field) (bool, error)
	message   string
	locale    string
	implicit  bool
	configErr error
	replace   map[string]string
}

var _ validation.Rule = Rule{}

func newRule(code string, check func(context.Context, validation.Field) (bool, error)) Rule {
	return Rule{code: code, check: check}
}

func textRule(code string, check func(string) bool) Rule {
	return newRule(code, func(_ context.Context, f validation.Field) (bool, error) {
		s, ok := text(f)
		return ok && check(s), nil
	})
}

func text(f validation.Field) (string, bool) {
	v := reflect.ValueOf(f.Value)
	if !v.IsValid() || v.Kind() != reflect.String {
		return "", false
	}
	s := v.String()
	return s, len(s) <= MaxInputBytes && utf8.ValidString(s)
}

// Code is a stable namespaced validation failure identifier.
func (r Rule) Code() string          { return "extra_" + r.code }
func (r Rule) Message(s string) Rule { r.message = s; return r }
func (r Rule) Locale(s string) Rule  { r.locale = s; return r }
func (r Rule) Implicit() bool        { return r.implicit }

// WithReplacements supplies additional message placeholders. A copy of the
// map is retained; it must contain only non-sensitive policy metadata.
func (r Rule) WithReplacements(values map[string]string) Rule {
	r.replace = maps.Clone(values)
	return r
}
func (r Rule) Validate(ctx context.Context, f validation.Field) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.configErr != nil {
		return r.configErr
	}
	if r.check == nil {
		return ErrConfiguration
	}
	ok, err := r.check(ctx, f)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if ok {
		return nil
	}
	if r.locale == "" {
		r.locale = localeFrom(ctx)
	}
	return r.failure()
}
func (r Rule) failure() *validation.Failure {
	message := r.message
	if message == "" {
		message = defaultMessage(r.code, r.locale)
	}
	values := maps.Clone(r.replace)
	if values == nil {
		values = make(map[string]string)
	}
	values["rule"] = r.code
	return &validation.Failure{Rule: r.Code(), Message: message, Replace: values}
}
func invalidConfig(code string) error { return fmt.Errorf("%w: %s", ErrConfiguration, code) }

// CodeRule validates a registry code, never a country or currency name.
// Strict casing is the default. Allow/Deny operate on canonical codes.
type CodeRule struct {
	code            string
	valid           func(string) bool
	allow, deny     []string
	fold            bool
	custom          *CodeRegistry
	message, locale string
}

func codeRule(code string, valid func(string) bool) CodeRule {
	return CodeRule{code: code, valid: valid}
}
func (r CodeRule) Allow(codes ...string) CodeRule { r.allow = slices.Clone(codes); return r }
func (r CodeRule) Deny(codes ...string) CodeRule  { r.deny = slices.Clone(codes); return r }
func (r CodeRule) CaseInsensitive() CodeRule      { r.fold = true; return r }
func (r CodeRule) Strict() CodeRule               { r.fold = false; return r }
func (r CodeRule) Message(s string) CodeRule      { r.message = s; return r }
func (r CodeRule) Locale(s string) CodeRule       { r.locale = s; return r }

// WithRegistry replaces the built-in membership table with an explicitly
// versioned application registry. Code syntax remains enforced.
func (r CodeRule) WithRegistry(registry CodeRegistry) CodeRule {
	r.custom = &registry
	return r
}
func (r CodeRule) Validate(ctx context.Context, f validation.Field) error {
	if r.valid == nil || r.custom != nil && r.custom.version == "" {
		return ErrConfiguration
	}
	return textRule(r.code, func(s string) bool {
		for _, c := range s {
			if c > 127 {
				return false
			}
		}
		if r.fold {
			s = strings.ToUpper(s)
		}
		if r.custom != nil {
			if !validCodeSyntax(r.code, s) || !r.custom.contains(s) {
				return false
			}
		} else if !r.valid(s) {
			return false
		}
		match := func(list []string) bool {
			for _, item := range list {
				if s == item || (r.fold && strings.EqualFold(s, item)) {
					return true
				}
			}
			return false
		}
		return (len(r.allow) == 0 || match(r.allow)) && !match(r.deny)
	}).Message(r.message).Locale(r.locale).Validate(ctx, f)
}
