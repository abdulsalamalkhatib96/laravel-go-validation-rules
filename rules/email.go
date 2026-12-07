package rules

import (
	"context"
	"net/mail"
	"strings"

	"go.laravel.com/validation"
	"golang.org/x/net/idna"
)

// DomainPolicy is an immutable explicit email-domain policy, with no DNS lookup.
type DomainPolicy struct {
	domains         map[string]bool
	allow           bool
	message, locale string
	configErr       error
}

func DisposableEmail(domains ...string) DomainPolicy {
	if len(domains) == 0 {
		domains = []string{"mailinator.com", "guerrillamail.com", "10minutemail.com", "tempmail.com", "yopmail.com"}
	}
	return domainPolicy(false, domains)
}

// BusinessEmail requires an explicit allowlist; it cannot prove employment.
func BusinessEmail(domains ...string) DomainPolicy {
	return domainPolicy(true, domains)
}
func (r DomainPolicy) Message(s string) DomainPolicy { r.message = s; return r }
func (r DomainPolicy) Locale(s string) DomainPolicy  { r.locale = s; return r }
func domainPolicy(allow bool, names []string) DomainPolicy {
	if len(names) == 0 || len(names) > 20000 {
		return DomainPolicy{configErr: invalidConfig("email_domains")}
	}
	domains := make(map[string]bool, len(names))
	for _, domain := range names {
		if len(domain) > 1024 {
			return DomainPolicy{configErr: invalidConfig("email_domains")}
		}
		d, err := idna.Lookup.ToASCII(strings.ToLower(domain))
		if err != nil || !hostname(d, true) {
			return DomainPolicy{configErr: invalidConfig("email_domains")}
		}
		domains[d] = true
	}
	return DomainPolicy{domains: domains, allow: allow}
}

func (r DomainPolicy) Rule() Rule {
	if r.configErr != nil {
		return Rule{configErr: r.configErr}
	}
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
		if err != nil || !hostname(host, true) {
			return false
		}
		for {
			if r.domains[host] {
				return r.allow
			}
			_, tail, ok := strings.Cut(host, ".")
			if !ok {
				break
			}
			host = tail
		}
		return !r.allow
	}).Message(r.message).Locale(r.locale)
}

func (r DomainPolicy) Validate(ctx context.Context, f validation.Field) error {
	return r.Rule().Validate(ctx, f)
}
