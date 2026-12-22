//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestAutonymNamesEachLanguageInItsOwn(t *testing.T) {
	tests := []struct {
		tag, names, lang, name string
	}{
		{"es", "", "es", "Español"},
		{"ar", "", "ar", "العربية"},
		{"en-GB", "", "en", "English"},
		{"es-MX", "", "es", "Español"},
		{"zh-Hant", "", "zh", "中文"},
		{"xx-YY", "", "xx-YY", "xx-YY"},
		{"pt-BR", "Português (Brasil)", "pt-BR", "Português (Brasil)"},
	}
	for _, tc := range tests {
		t.Run(tc.tag, func(t *testing.T) {
			var over map[string]string
			if tc.names != "" {
				over = map[string]string{tc.tag: tc.names}
			}
			name, lang := autonym(tc.tag, over)
			if name != tc.name || lang != tc.lang {
				t.Errorf("autonym(%q): got %q in %q, want %q in %q", tc.tag, name, lang, tc.name, tc.lang)
			}
		})
	}
}

func TestShortCodeIsTheBaseLanguage(t *testing.T) {
	for tag, want := range map[string]string{"es": "ES", "es-MX": "ES", "zh-Hant": "ZH"} {
		if got := shortCode(tag); got != want {
			t.Errorf("shortCode(%q): got %q, want %q", tag, got, want)
		}
	}
}

func TestLanguageSwitchLinksNameEachLocaleAndMarkTheCurrent(t *testing.T) {
	locale := rx.New("es")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = i18n.WithLocaleSignal(ctx, locale)
		return LanguageSwitch(ctx, LanguageSwitchOpts{Common: kit.Common{ID: "lang"}, Locales: []string{"en", "es", "ar"},
			Href: func(loc string) string { return "/" + loc + "/" }})
	})
	links := dom.QueryAll("a")
	if len(links) != 3 {
		t.Fatalf("got %d links, want 3", len(links))
	}
	want := []struct{ text, lang, dir string }{{"English", "en", "ltr"}, {"Español", "es", "ltr"}, {"العربية", "ar", "rtl"}}
	for i, w := range want {
		l := links[i]
		if got := l.Text(); got != w.text {
			t.Errorf("link %d text: got %q, want %q", i, got, w.text)
		}
		if got, _ := l.Attr("lang"); got != w.lang {
			t.Errorf("link %d lang: got %q, want %q", i, got, w.lang)
		}
		if got, _ := l.Attr("dir"); got != w.dir {
			t.Errorf("link %d dir: got %q, want %q", i, got, w.dir)
		}
		if got, _ := l.Attr("hreflang"); got != w.lang {
			t.Errorf("link %d hreflang: got %q, want %q", i, got, w.lang)
		}
	}
	if got, _ := links[1].Attr("aria-current"); got != "true" {
		t.Errorf("current link aria-current: got %q, want true", got)
	}
	if got, ok := links[0].Attr("aria-current"); ok {
		t.Errorf("other link aria-current: got %q, want none", got)
	}
	locale.Set("ar")
	dom.Flush()
	if got, _ := dom.QueryAll("a")[2].Attr("aria-current"); got != "true" {
		t.Errorf("after a locale change, the Arabic link aria-current: got %q, want true", got)
	}
}

func TestLanguageSwitchWithoutHrefChangesTheLanguageAndReports(t *testing.T) {
	locale := rx.New("en")
	var chosen []string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = i18n.WithLocaleSignal(ctx, locale)
		return LanguageSwitch(ctx, LanguageSwitchOpts{Locales: []string{"en", "es"}, Compact: true,
			OnChange: func(loc string) { chosen = append(chosen, loc) }})
	})
	buttons := dom.QueryAll("button")
	if len(buttons) != 2 {
		t.Fatalf("got %d buttons, want 2", len(buttons))
	}
	if got, _ := buttons[1].Attr("aria-label"); got != "Español (ES)" {
		t.Errorf("compact name: got %q, want the autonym with its code", got)
	}
	if got := buttons[1].Text(); got != "ES" {
		t.Errorf("compact text: got %q, want ES", got)
	}
	buttons[1].Click()
	if got := locale.Peek(); got != "es" {
		t.Errorf("locale after the click: got %q, want es", got)
	}
	if len(chosen) != 1 || chosen[0] != "es" {
		t.Errorf("OnChange: got %q, want [es]", chosen)
	}
}

func TestLanguageSwitchSelectNamesOptionsInTheirLanguage(t *testing.T) {
	locale := rx.New("ar")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = i18n.WithLocaleSignal(ctx, locale)
		return LanguageSwitch(ctx, LanguageSwitchOpts{Common: kit.Common{ID: "lang-select"}, Variant: LanguageSelect, Locales: []string{"en", "ar"}})
	})
	var lang []string
	for _, opt := range dom.QueryAll("option") {
		got, _ := opt.Attr("lang")
		lang = append(lang, got)
	}
	if strings.Join(lang, ",") != "en,ar" {
		t.Errorf("option languages: got %q, want en,ar", lang)
	}
	if got := dom.QueryAll("select")[0].Value(); got != "ar" {
		t.Errorf("select value: got %q, want the current locale ar", got)
	}
}

func TestLanguageSwitchMenuNamesTheCurrentLanguage(t *testing.T) {
	locale := rx.New("es")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = i18n.WithLocaleSignal(ctx, locale)
		return LanguageSwitch(ctx, LanguageSwitchOpts{Locales: []string{"en", "es"}, Variant: LanguageMenu})
	})
	trigger := dom.QueryAll("button")[0]
	if got := trigger.Text(); !strings.HasPrefix(got, "Español") {
		t.Errorf("trigger text: got %q, want it to start with Español", got)
	}
	if got, _ := trigger.Attr("lang"); got != "es" {
		t.Errorf("trigger lang: got %q, want es", got)
	}
	locale.Set("en")
	dom.Flush()
	if got, _ := dom.QueryAll("button")[0].Attr("lang"); got != "en" {
		t.Errorf("trigger lang after the change: got %q, want en", got)
	}
}

func TestLanguageSwitchProblems(t *testing.T) {
	tests := []struct {
		name    string
		opts    LanguageSwitchOpts
		current string
		want    string
	}{
		{"one locale", LanguageSwitchOpts{Locales: []string{"en"}}, "en", "at least two"},
		{"duplicate locale", LanguageSwitchOpts{Locales: []string{"en", "es", "es"}}, "en", `"es" more than once`},
		{"current missing", LanguageSwitchOpts{Locales: []string{"en", "es"}}, "ar", `current locale "ar"`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.opts.problems(tc.current); len(got) == 0 || !strings.Contains(strings.Join(got, "\n"), tc.want) {
				t.Errorf("got %q, want a problem containing %q", got, tc.want)
			}
		})
	}
	if got := (LanguageSwitchOpts{Locales: []string{"en", "es", "ar"}}).problems("es"); len(got) != 0 {
		t.Errorf("valid options: got %q, want no problems", got)
	}
}

func TestLanguageSwitchLinksTakeTheCommonOptions(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = i18n.WithLocaleSignal(ctx, rx.New("en"))
		return LanguageSwitch(ctx, LanguageSwitchOpts{Compact: true, Locales: []string{"en", "es"},
			Common: kit.Common{ID: "lang", Disabled: rx.Const(true), Description: kit.Lit("Reloads the page")},
			Href:   func(loc string) string { return "/" + loc + "/" }})
	})
	if got, _ := dom.QueryAll("nav")[0].Attr("id"); got != "lang" {
		t.Errorf("nav id: got %q, want lang", got)
	}
	for i, l := range dom.QueryAll("a") {
		if got, ok := l.Attr("href"); ok {
			t.Errorf("disabled link %d href: got %q, want none", i, got)
		}
		if got, _ := l.Attr("aria-disabled"); got != "true" {
			t.Errorf("disabled link %d aria-disabled: got %q, want true", i, got)
		}
	}
	if got := dom.QueryAll("nav")[0].Text(); !strings.Contains(got, "Reloads the page") {
		t.Errorf("nav text: got %q, want the description in it", got)
	}
}

func TestLeavesApp(t *testing.T) {
	for to, want := range map[string]bool{"/es/": false, "es": false, "/es/?u=https://x.test": false, "https://es.example.com/a": true, "//es.example.com": true} {
		if got := leavesApp(to); got != want {
			t.Errorf("leavesApp(%q): got %v, want %v", to, got, want)
		}
	}
}
