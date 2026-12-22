package pages

// The lab of the language switch: the locales of an app, each in its own name.

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// languageSets are the locale lists the lab offers; the last two are wrong on
// purpose, so the warnings show.
var languageSets = map[string][]string{
	"three": {"en", "es", "ar"}, "two": {"en", "es"}, "four": {"en", "es", "ar", "fr"},
	"one": {"en"}, "duplicate": {"en", "es", "es"},
}

var languageVariants = map[string]widgets.LanguageVariant{"menu": widgets.LanguageMenu, "select": widgets.LanguageSelect}

func languageSwitchLab() *lab {
	params := []*param{
		choose("variant", "Variant", "links", "links", "menu", "select"),
		choose("locales", "Locales", "three", "three", "two", "four", "one", "duplicate"),
		toggle("compact", "Compact", false),
		toggle("href", "Href", false),
		content("label", "Label", "Language"),
	}
	return widgetLab("navigation", "languageswitch", "LanguageSwitch", events(params, "OnChange"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.LanguageSwitchOpts{Common: demo(l), Locales: languageSets[l.s("locales")], Variant: languageVariants[l.s("variant")], Label: l.text("label"), Compact: l.b("compact")}
			if l.b("href") {
				o.Href = func(locale string) string { return "/widgets?locale=" + locale }
			}
			if l.b("onChange") {
				o.OnChange = func(locale string) { l.logf("OnChange " + strconv.Quote(locale)) }
			}
			return wide(widgets.LanguageSwitch(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.from("variant", "Variant", map[string]string{"menu": "widgets.LanguageMenu", "select": "widgets.LanguageSelect"})
			var locales []string
			for _, loc := range languageSets[g.val("locales")] {
				locales = append(locales, strconv.Quote(loc))
			}
			g.add("Locales", "[]string{"+strings.Join(locales, ", ")+"}")
			g.yes("compact", "Compact")
			if g.has("href") {
				g.add("Href", "func(locale string) string { return "+strconv.Quote("/widgets?locale=")+" + locale }")
			}
			if g.has("onChange") {
				g.add("OnChange", "func(locale string) { /* the visitor chose locale */ }")
			}
			return g.call("LanguageSwitch", "LanguageSwitchOpts")
		})
}
