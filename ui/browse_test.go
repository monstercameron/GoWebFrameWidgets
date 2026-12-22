//go:build !js || !wasm

package ui

import (
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

// openingTag returns the opening tag of the element with the given id in html.
func openingTag(t *testing.T, html, id string) string {
	t.Helper()
	at := strings.Index(html, `id="`+id+`"`)
	if at < 0 {
		t.Fatalf("no element with id %q in the page", id)
	}
	start := strings.LastIndex(html[:at], "<")
	end := at + strings.Index(html[at:], ">")
	return html[start : end+1]
}

// A link such as /widgets?q=table&kind=data opens the page already filtered
// and says how many components it shows, in the server's HTML.
func TestSearchStartsFromTheURL(t *testing.T) {
	tests := []struct {
		name, path string
		section    string // a section id
		hidden     bool
		wantText   string
	}{
		{"query shows a match", "/widgets?q=table", "widget-datatable", false, ""},
		{"query hides a non match", "/widgets?q=table", "widget-dialog", true, ""},
		{"kind hides other kinds", "/widgets?kind=overlay", "widget-table", true, "7 of 100 widgets shown"},
		{"kind shows its own", "/widgets?kind=overlay", "widget-dialog", false, ""},
		{"kind and query combine", "/widgets?q=table&kind=data", "widget-tabs", true, ""},
		{"kind and query keep a match", "/widgets?q=table&kind=data", "widget-datatable", false, ""},
		{"unknown kind is all", "/widgets?kind=nope", "widget-table", false, "100 of 100 widgets shown"},
		{"escaped query", "/widgets?q=data%20table", "widget-datatable", false, ""},
		{"accents are ignored", "/widgets?q=T%C3%A1ble", "widget-datatable", false, ""},
		{"controls by option name", "/controls?q=Href", "control-link", false, "of 35 controls shown"},
		{"controls hide the rest", "/controls?q=Href", "control-kbd", true, ""},
		{"charts by kind", "/charts?kind=trend", "chart-pie", true, "6 of 19 charts shown"},
		{"nothing matches", "/charts?q=zzzz", "chart-line", true, "0 of 19 charts shown"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			html := testkit.New(t, testkit.WithApp(NewApp())).RenderSSR(tc.path).HTML
			want := `data-hidden="false"`
			if tc.hidden {
				want = `data-hidden="true"`
			}
			if tag := openingTag(t, html, tc.section); !strings.Contains(tag, want) {
				t.Errorf("%s at %s: got %s, want it to contain %s", tc.section, tc.path, tag, want)
			}
			if tc.wantText != "" && !strings.Contains(html, tc.wantText) {
				t.Errorf("%s: the page does not say %q", tc.path, tc.wantText)
			}
		})
	}
}

func TestSearchFieldAndCategoryStartFromTheURL(t *testing.T) {
	html := testkit.New(t, testkit.WithApp(NewApp())).RenderSSR("/controls?q=on%20change&kind=range").HTML
	if tag := openingTag(t, html, "ctl-search"); !strings.Contains(tag, `value="on change"`) {
		t.Errorf("got %s, want the search field to hold \"on change\"", tag)
	}
	empty := testkit.New(t, testkit.WithApp(NewApp())).RenderSSR("/controls?q=zzzz").HTML
	if !strings.Contains(empty, `id="ctl-empty"`) || !strings.Contains(empty, "Clear search") {
		t.Error("a search with no match does not show the empty state with a Clear search button")
	}
	if strings.Contains(html, `id="ctl-empty"`) {
		t.Error("the empty state shows while components match")
	}
}

func TestFilteredPreviewMountsOnlyMatches(t *testing.T) {
	html := testkit.New(t, testkit.WithApp(NewApp())).RenderSSR("/widgets?q=VirtualList").HTML
	if !strings.Contains(html, `id="demo-virtuallist"`) || strings.Contains(html, `id="demo-form"`) {
		t.Error("expected only matching previews to mount")
	}
	for _, path := range []string{"/", "/widgets", "/controls", "/charts", "/layouts"} {
		html := testkit.New(t, testkit.WithApp(NewApp())).RenderSSR(path).HTML
		if got := strings.Count(html, "<main"); got != 1 {
			t.Errorf("%s has %d main landmarks, want 1", path, got)
		}
		if got := strings.Count(html, "<h1"); got != 1 {
			t.Errorf("%s has %d main headings, want 1", path, got)
		}
	}
}

func TestSearchCountIsInEveryLanguage(t *testing.T) {
	for _, tc := range []struct{ locale, want string }{
		{"en", "2 of 35 controls shown"},
		{"es", "Se muestran 2 de 35 controles"},
		{"ar", "تظهر ودجتان"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			html := testkit.New(t, testkit.WithApp(NewApp()), testkit.WithLocale(tc.locale)).RenderSSR("/controls?q=Href").HTML
			if tc.locale == "ar" {
				tc.want = "يظهر عنصرا تحكم من 35"
			}
			if !strings.Contains(html, tc.want) {
				t.Errorf("the page does not say %q", tc.want)
			}
		})
	}
}
