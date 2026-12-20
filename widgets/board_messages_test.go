package widgets

import "testing"

func TestBoardCataloguesHaveMatchingKeys(t *testing.T) {
	en := BoardCatalog("en")
	for _, locale := range []string{"es", "ar"} {
		other := BoardCatalog(locale)
		if len(other) != len(en) {
			t.Errorf("%s: got %d messages, want %d", locale, len(other), len(en))
		}
		for key := range en {
			if other[key] == "" {
				t.Errorf("%s: message %q is missing", locale, key)
			}
		}
	}
}
