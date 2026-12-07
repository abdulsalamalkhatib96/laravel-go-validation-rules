package rules

import (
	"encoding/base64"
	"net/netip"
	"regexp"
	"strconv"
	"strings"

	"github.com/abdulsalamalkhatib96/laravel-go-validation-rules/internal/checksums"
	"github.com/abdulsalamalkhatib96/laravel-go-validation-rules/internal/registry"
	"golang.org/x/mod/semver"
	"golang.org/x/net/idna"
)

func ISBN10() Rule {
	return textRule("isbn10", func(s string) bool { return checksums.Mod11(s, true) })
}
func ISBN13() Rule {
	return textRule("isbn13", func(s string) bool {
		return len(s) == 13 && (strings.HasPrefix(s, "978") || strings.HasPrefix(s, "979")) && checksums.GTIN(s)
	})
}
func ISSN() Rule {
	return textRule("issn", func(s string) bool {
		if len(s) == 9 && s[4] == '-' {
			s = s[:4] + s[5:]
		}
		return checksums.Mod11(s, false)
	})
}
func EAN8() Rule {
	return textRule("ean8", func(s string) bool { return len(s) == 8 && checksums.GTIN(s) })
}
func EAN13() Rule {
	return textRule("ean13", func(s string) bool { return len(s) == 13 && checksums.GTIN(s) })
}
func UPC() Rule {
	return textRule("upc", func(s string) bool { return len(s) == 12 && checksums.GTIN(s) })
}
func GTIN() Rule {
	return textRule("gtin", func(s string) bool {
		return (len(s) == 8 || len(s) == 12 || len(s) == 13 || len(s) == 14) && checksums.GTIN(s)
	})
}
func CIDR() Rule {
	return textRule("cidr", func(s string) bool { _, e := netip.ParsePrefix(s); return e == nil })
}
func PrivateIP() Rule {
	return textRule("private_ip", func(s string) bool {
		a, e := netip.ParseAddr(s)
		return e == nil && a.Zone() == "" && a.Unmap().IsPrivate()
	})
}

// PublicIP is a conservative literal-address policy, not SSRF protection.
func PublicIP() Rule {
	blocked := []netip.Prefix{}
	for _, s := range []string{"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24", "192.88.99.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "240.0.0.0/4", "2001::/23", "2001:db8::/32", "2002::/16", "3fff::/20", "64:ff9b::/96", "64:ff9b:1::/48"} {
		blocked = append(blocked, netip.MustParsePrefix(s))
	}
	return textRule("public_ip", func(s string) bool {
		a, e := netip.ParseAddr(s)
		if e != nil || a.Zone() != "" {
			return false
		}
		a = a.Unmap()
		if !a.IsGlobalUnicast() || a.IsPrivate() {
			return false
		}
		if a.Is6() && !netip.MustParsePrefix("2000::/3").Contains(a) {
			return false
		}
		for _, p := range blocked {
			if p.Contains(a) {
				return false
			}
		}
		return true
	})
}
func hostname(s string, domain bool) bool {
	if len(s) > 1024 || s == "" || strings.HasSuffix(s, ".") {
		return false
	}
	v, e := idna.Lookup.ToASCII(s)
	if e != nil || len(v) > 253 {
		return false
	}
	if _, e := netip.ParseAddr(v); e == nil {
		return false
	}
	labels := strings.Split(v, ".")
	if domain && len(labels) < 2 {
		return false
	}
	for _, l := range labels {
		if len(l) == 0 || len(l) > 63 || l[0] == '-' || l[len(l)-1] == '-' {
			return false
		}
		for _, r := range l {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
				return false
			}
		}
	}
	return !registry.Digits(labels[len(labels)-1])
}
func DomainName() Rule {
	return textRule("domain_name", func(s string) bool { return hostname(s, true) })
}
func Hostname() Rule { return textRule("hostname", func(s string) bool { return hostname(s, false) }) }
func PortNumber() DecimalRule {
	return DecimalRule{code: "port_number", min: "1", max: "65535", scale: 0, hasScale: true}
}

var rgbPattern = regexp.MustCompile(`^rgb\(([0-9]{1,3}), ?([0-9]{1,3}), ?([0-9]{1,3})\)$`)

func RGBColor() Rule {
	return textRule("rgb_color", func(s string) bool {
		m := rgbPattern.FindStringSubmatch(s)
		if m == nil {
			return false
		}
		for _, v := range m[1:] {
			n, _ := strconv.Atoi(v)
			if n > 255 {
				return false
			}
		}
		return true
	})
}
func Base64URL() Rule {
	return textRule("base64url", func(s string) bool {
		if strings.ContainsAny(s, "\r\n") {
			return false
		}
		_, e := base64.RawURLEncoding.Strict().DecodeString(s)
		return e == nil
	})
}
func SemanticVersion() Rule {
	return textRule("semantic_version", func(s string) bool {
		if strings.HasPrefix(s, "v") {
			return false
		}
		core := strings.SplitN(strings.SplitN(s, "+", 2)[0], "-", 2)[0]
		return strings.Count(core, ".") == 2 && semver.IsValid("v"+s)
	})
}
func Latitude() DecimalRule  { return DecimalRule{code: "latitude", min: "-90", max: "90"} }
func Longitude() DecimalRule { return DecimalRule{code: "longitude", min: "-180", max: "180"} }
