package pages

import "testing"

func TestPickerLabCataloguesCoverEveryLocale(t *testing.T) {
	for _, locale := range []string{"en", "es", "ar"} {
		for key, value := range TreeSelectCatalog(locale) {
			if value == "" {
				t.Errorf("TreeSelect %s message %q is empty", locale, key)
			}
		}
		for key, value := range TransferListCatalog(locale) {
			if value == "" {
				t.Errorf("TransferList %s message %q is empty", locale, key)
			}
		}
	}
}
