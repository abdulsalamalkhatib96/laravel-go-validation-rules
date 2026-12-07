package registry

import (
	"fmt"
	"strings"
	"testing"

	"github.com/biter777/countries"
)

func TestCountryRegistryConsistency(t *testing.T) {
	codes := strings.Fields(Alpha2)
	if len(codes) != 249 {
		t.Fatalf("expected 249 assigned codes; got %d", len(codes))
	}
	seen := map[string]bool{}
	for _, code := range codes {
		if seen[code] || !Country(code) {
			t.Fatalf("invalid or duplicate code %s", code)
		}
		seen[code] = true
		c := countries.ByName(code)
		if !Country3(c.Alpha3()) || !CountryNumeric(fmt.Sprintf("%03d", int(c))) {
			t.Errorf("country cross-reference failed: %s", code)
		}
	}
	for _, s := range []string{"ZZ", "XK", "UK", "ae", "EU"} {
		if Country(s) {
			t.Errorf("unexpected assignment %s", s)
		}
	}
}
func TestCurrencyRegistryConsistency(t *testing.T) {
	if CurrencyVersion == "" || len(currencyTable) < 150 {
		t.Fatal("incomplete currency snapshot")
	}
	for code, row := range currencyTable {
		if !Currency(code) || !CurrencyNumeric(row.numeric) || len(row.numeric) != 3 {
			t.Errorf("invalid currency %s", code)
		}
		units, ok := CurrencyMinorUnits(code)
		if ok != (row.units >= 0) || units != row.units {
			t.Errorf("minor units inconsistent: %s", code)
		}
	}
	for _, code := range []string{"BGN", "XXX", "XTS", "ZZZ"} {
		if Currency(code) {
			t.Errorf("withdrawn or excluded code %s", code)
		}
	}
	if units, ok := CurrencyMinorUnits("JPY"); !ok || units != 0 {
		t.Fatal("JPY minor units")
	}
	if units, ok := CurrencyMinorUnits("BHD"); !ok || units != 3 {
		t.Fatal("BHD minor units")
	}
	if _, ok := CurrencyMinorUnits("XAU"); ok {
		t.Fatal("XAU must not have inferred minor units")
	}
}
