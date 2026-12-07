package registry

import (
	"slices"
	"testing"
)

func TestSubdivisionSnapshot(t *testing.T) {
	if len(subdivisions) != 5046 || !slices.IsSorted(subdivisions) {
		t.Fatal("invalid subdivision snapshot")
	}
	for i, code := range subdivisions {
		if !Subdivision(code) || i > 0 && subdivisions[i-1] == code {
			t.Fatalf("invalid or duplicate subdivision: %s", code)
		}
	}
	for _, code := range []string{"AE-DU", "AR-F", "EE-130", "ZA-GP", "GB-BCP", "FI-01", "FR-PF", "US-PR", "NL-AW"} {
		if !Subdivision(code) {
			t.Errorf("missing current snapshot code: %s", code)
		}
	}
	for _, code := range []string{"AE-ZZ", "ZA-GT", "ZA-NL", "XK-01"} {
		if Subdivision(code) {
			t.Errorf("unexpected obsolete or unassigned code: %s", code)
		}
	}
}
