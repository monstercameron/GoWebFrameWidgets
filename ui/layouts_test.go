//go:build !js || !wasm

package ui

import (
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestLayoutPageSSR(t *testing.T) {
	for _, tc := range []struct{ locale, title, reading string }{
		{"en", "Layout engines", "Motor speed"}, {"es", "Motores de diseño", "Velocidad del motor"}, {"ar", "محركات التخطيط", "سرعة المحرك"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			html := testkit.New(t, testkit.WithApp(NewApp()), testkit.WithLocale(tc.locale)).RenderSSR("/layouts").HTML
			for _, want := range []string{tc.title, tc.reading, `href="/layouts"`, `id="layout-preview"`, `data-columns="4"`, `data-span="2"`, "widgets.Grid(ctx", "charts.Sparkline(ctx"} {
				if !strings.Contains(html, want) {
					t.Errorf("missing %q in %s HTML", want, tc.locale)
				}
			}
		})
	}
}

func TestCatalogueTrackingLinks(t *testing.T) {
	for _, tc := range []struct{ path, last, component, issue string }{
		{"/controls", "kit.Kbd", "MaskedInput", "29"}, {"/widgets", "widgets.Divider", "UploadQueue", "87"}, {"/charts", "charts.Funnel", "Waterfall", "99"},
	} {
		html := testkit.New(t, testkit.WithApp(NewApp())).RenderSSR(tc.path).HTML
		last, link := strings.Index(html, tc.last), strings.Index(html, "github.com/monstercameron/GoWebFrameWidgets/issues/"+tc.issue)
		if last < 0 || link <= last || !strings.Contains(html, "kit."+tc.component) && !strings.Contains(html, "widgets."+tc.component) && !strings.Contains(html, "charts."+tc.component) {
			t.Errorf("%s: want the component and its tracking link following %s", tc.path, tc.last)
		}
	}
}
