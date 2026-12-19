package ds

import "testing"

// TestTokenNamesAreUnique fails when two tables define the same token. The
// areas keep separate tables, and a second definition would silently win.
func TestTokenNamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, set := range [][]Token{Themed(), Fixed()} {
		for _, tok := range set {
			if seen[tok.Name] {
				t.Errorf("token %s is defined more than once; keep one definition, in ds/tables.go when two areas use it", tok.Name)
			}
			seen[tok.Name] = true
		}
	}
}
