package ui

import "testing"

func TestCataloguesAreComplete(t *testing.T) {
	b := newBundle()
	for _, l := range supportedLocales {
		if got := b.MissingKeys(l[0]); len(got) != 0 {
			t.Errorf("locale %s: got missing keys %q, want none", l[0], got)
		}
	}
}
