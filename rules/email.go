package rules

import (
	"context"
	"net/mail"

	"go.laravel.com/validation"
	"slices"
	"strings"

	"golang.org/x/net/idna"
)

// DomainPolicy is an immutable explicit email-domain policy, with no DNS lookup.
type DomainPolicy struct {
	domains         []string
	allow           bool
	message, locale string
}

func DisposableEmail(domains ...string) DomainPolicy {
	if len(domains) == 0 {
		domains = []string{"mailinator.com", "guerrillamail.com", "10minutemail.com", "tempmail.com", "yopmail.com"}
	}
	return DomainPolicy{domains: slices.Clone(domains)}
}

// BusinessEmail requires an explicit allowlist; it cannot prove employment.
func BusinessEmail(domains ...string) DomainPolicy {
	return DomainPolicy{domains: slices.Clone(domains), allow: true}
}
func (r DomainPolicy) Message(s string) DomainPolicy { r.message = s; return r }
func (r DomainPolicy) Locale(s string) DomainPolicy  { r.locale = s; return r }
func (r DomainPolicy) Rule() Rule {
	if len(r.domains) == 0 {
		return Rule{configErr: invalidConfig("email_domains")}
	}
	return textRule("email_domain_policy", func(s string) bool {
		if len(s) > 254 {
			return false
		}
		a, err := mail.ParseAddress(s)
		if err != nil || a.Address != s || a.Name != "" {
			return false
		}
		i := strings.LastIndex(s, "@")
		if i < 0 {
			return false
		}
		host := s[i+1:]
		host, err = idna.Lookup.ToASCII(strings.ToLower(host))
		if err != nil {
			return false
		}
		matched := false
		for _, domain := range r.domains {
			d, e := idna.Lookup.ToASCII(strings.ToLower(domain))
			if e == nil && (host == d || strings.HasSuffix(host, "."+d)) {
				matched = true
				break
			}
		}
		return matched == r.allow
	}).Message(r.message).Locale(r.locale)
}

func (r DomainPolicy) Validate(ctx context.Context, f validation.Field) error {
	return r.Rule().Validate(ctx, f)
}
