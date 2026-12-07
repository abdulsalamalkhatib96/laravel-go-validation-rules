package checksums

import "testing"

func TestInvalidAndBoundaryChecksums(t *testing.T) {
	for _, s := range []string{"", "a", "1@", "é"} {
		if Mod97(s) || Luhn(s) || GTIN(s) || Mod11(s, true) {
			t.Errorf("invalid input accepted: %q", s)
		}
	}
	if Mod11("03064061X2", true) || Mod11("0378595a", false) {
		t.Fatal("invalid mod11 characters")
	}
	if !Mod11("080442957X", true) || !Mod11("03785955", false) {
		t.Fatal("valid mod11 rejected")
	}
}
