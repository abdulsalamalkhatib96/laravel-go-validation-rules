package registry

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/biter777/countries"
)

// TestSubdivisionReference compares the pinned library against a separately
// downloaded, reviewed iso-codes JSON snapshot. No reference data is bundled.
func TestSubdivisionReference(t *testing.T) {
	path := os.Getenv("ISO_SUBDIVISIONS_REFERENCE")
	if path == "" {
		t.Skip("reference snapshot not supplied")
	}
	info, err := os.Stat(path)
	if err != nil || info.Size() > 8<<20 {
		t.Fatal("invalid reference file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Entries []struct {
			Code string `json:"code"`
		} `json:"3166-2"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	if len(document.Entries) < 4000 || len(document.Entries) > 10000 {
		t.Fatalf("unexpected reference size: %d", len(document.Entries))
	}
	reference := make(map[string]bool, len(document.Entries))
	var missing, obsolete []string
	for _, entry := range document.Entries {
		if reference[entry.Code] {
			t.Fatalf("duplicate code: %s", entry.Code)
		}
		reference[entry.Code] = true
		if !Subdivision(entry.Code) {
			missing = append(missing, entry.Code)
		}
	}
	for _, code := range countries.AllSubdivisions() {
		s := string(code)
		if Subdivision(s) && !reference[s] {
			obsolete = append(obsolete, s)
		}
	}
	slices.Sort(missing)
	slices.Sort(obsolete)
	fmt.Printf("reference=%d missing=%d extra=%d\n", len(reference), len(missing), len(obsolete))
	if len(missing)+len(obsolete) > 0 {
		t.Errorf("registry review required; missing=%v extra=%v", missing, obsolete)
	}
}
