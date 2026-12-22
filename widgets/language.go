package widgets

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/sanitize"
	"github.com/monstercameron/GoWebFrameWerks/web/interop"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// LanguageVariant selects how a LanguageSwitch shows its locales.
type LanguageVariant int

// The LanguageSwitch variants.
const (
	// LanguageLinks lists every locale, each as a link; without Href each is a
	// button that switches the page's language. The zero value.
	LanguageLinks LanguageVariant = iota
	// LanguageMenu shows the current language on a button that opens a menu of
	// the locales, for a folded navigation.
	LanguageMenu
	// LanguageSelect shows a native select. Compact has no effect: an option's
	// text is its only name, so it always shows the full name.
	LanguageSelect
)

// LanguageSwitchOpts parameterises LanguageSwitch.
type LanguageSwitchOpts struct {
	kit.Common
	// Locales are the tags to offer, in order: at least two, each once, and
	// the current locale among them.
	Locales []string
	// Href gives the same page in another locale: a path in this app or a full
	// URL. When nil, the choice switches the page's language in place.
	Href func(locale string) string
	// Variant is how the choices are shown; Links when unset.
	Variant LanguageVariant
	// Names replaces the name of a locale tag, keyed by the tag, such as
	// "Português (Brasil)" for pt-BR. Other tags use the built-in names.
	Names map[string]string
	// Label names the group: the landmark of the list, or the field of a select.
	// A menu's button is named by the language it shows, so it ignores Label.
	// "Language" when unset.
	Label kit.Text
	// Compact shows the short code (ES) on screen. The spoken name stays the
	// full name with the code after it, so the visible text is part of it.
	Compact bool
	// OnChange reports the locale the visitor chose, before any navigation.
	OnChange func(locale string)
}

var (
	languageNav = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0"), css.AttrSel(`[data-disabled="true"]`, css.Decls(disabledLook)))
	}}
	languageList = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs) var(--fw-space-sm); margin: 0; padding: 0; list-style: none; min-width: 0"))
	}}
	languageLink = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-flex; align-items: center; padding: var(--fw-space-2xs) var(--fw-space-xs); font-family: var(--fw-font-body); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-medium); color: var(--fw-muted); background: none; border: 0; border-radius: var(--fw-radius-sm); text-decoration: none; white-space: nowrap; cursor: pointer"),
			css.Hover(css.Decls("color: var(--fw-fg); text-decoration: underline")), ds.FocusRing, ds.Touch(),
			css.AttrSel(`[aria-current="true"]`, css.Decls("color: var(--fw-fg); font-weight: var(--fw-weight-semibold); text-decoration: underline; text-decoration-color: var(--fw-blue); text-decoration-thickness: var(--fw-border-width-strong); text-underline-offset: var(--fw-space-2xs)")))
	}}
)

// LanguageSwitch offers the locales of an app, each named in its own language
// (Español, English, العربية), and marks the current one. Without Href the
// visitor's choice switches the page's language through the framework's i18n;
// with Href it goes to the same page in that locale. OnChange reports the
// choice in both cases.
func LanguageSwitch(ctx context.Context, o LanguageSwitchOpts) h.Node {
	cur := i18n.Locale(ctx)
	if ds.Dev {
		warn("LanguageSwitch", o.Common, o.problems(cur(rx.Untracked())))
	}
	label := o.Label
	if label.Zero() {
		label = kit.Msg("wg.lang.label")
	}
	switch o.Variant {
	case LanguageMenu:
		return o.menu(ctx, cur)
	case LanguageSelect:
		return o.field(ctx, cur, label)
	}
	return o.links(ctx, cur, label)
}

// links draws each locale as a link, or as a button when there is no Href.
func (o LanguageSwitchOpts) links(ctx context.Context, cur rx.Getter[string], label kit.Text) h.Node {
	var items []h.Item
	for _, loc := range o.Locales {
		name, lang := autonym(loc, o.Names)
		text := name
		attrs := append([]h.Item{languageLink.Sheet(), h.BindAttr("aria-current", currentMark(cur, loc))}, langAttrs(lang)...)
		if o.Compact {
			text = shortCode(loc)
			attrs = append(attrs, h.Aria("label", name+" ("+shortCode(loc)+")"))
		}
		var link h.Node
		if o.Href != nil {
			attrs = append(attrs, h.Attr("hreflang", loc), h.Click(func() { o.report(loc) }))
			linked := func(context.Context) h.Node { return router.Link(o.Href(loc), append(attrs, h.T(text))...) }
			if o.Disabled == nil {
				link = linked(ctx)
			} else {
				link = h.IfElse(o.Disabled, func(context.Context) h.Node {
					off := append([]h.Item{languageLink.Sheet(), h.Aria("disabled", "true")}, langAttrs(lang)...)
					if o.Compact {
						off = append(off, h.Role("link"), h.Aria("label", name+" ("+text+")"))
					}
					return h.A(append(off, h.T(text))...)
				}, linked)
			}
		} else {
			link = h.Button(append(attrs, h.Type("button"), h.DisabledIf(o.Disabled), h.Click(func() { o.choose(ctx, loc) }), h.T(text))...)
		}
		items = append(items, h.Li(link))
	}
	if !o.AriaLabel.Zero() {
		label = o.AriaLabel
	}
	id := o.ElementID(ctx, "language")
	c := o.Common
	c.AriaLabel = label
	nav := append(box(ctx, c, id, languageNav.Sheet()), h.Ul(append([]h.Item{languageList.Sheet()}, items...)...), hint(ctx, o.Common, id))
	return o.Themed(h.Nav(nav...), false)
}

// menu draws the current language on a button that opens the locales as a
// group of radio items.
func (o LanguageSwitchOpts) menu(ctx context.Context, cur rx.Getter[string]) h.Node {
	var entries []MenuEntry
	for _, loc := range o.Locales {
		name, lang := autonym(loc, o.Names)
		entries = append(entries, MenuEntry{ID: loc, Label: kit.Lit(name), Radio: true,
			Checked: func(t *rx.Track) bool { return cur(t) == loc }, Attrs: langAttrs(lang),
			OnSelect: func() { o.choose(ctx, loc) }})
	}
	// The button names itself in the language it shows, so its attributes follow
	// the current locale.
	c := o.Common
	current := func(t *rx.Track) (string, string) { return autonym(cur(t), o.Names) }
	c.Attrs = append([]h.Item{h.BindAttr("lang", func(t *rx.Track) string { _, lang := current(t); return lang }),
		h.BindAttr("dir", func(t *rx.Track) string { _, lang := current(t); return i18n.Dir(lang) })}, c.Attrs...)
	name := kit.Fn(func(t *rx.Track) string { n, _ := current(t); return n })
	if o.Compact {
		c.AriaLabel = kit.Fn(func(t *rx.Track) string { n, _ := current(t); return n + " (" + shortCode(cur(t)) + ")" })
		name = kit.Fn(func(t *rx.Track) string { return shortCode(cur(t)) })
	}
	return Menu(ctx, MenuOpts{Common: c, Label: name, Items: entries})
}

// field draws a native select of the locales.
func (o LanguageSwitchOpts) field(ctx context.Context, cur rx.Getter[string], label kit.Text) h.Node {
	// The select keeps the locale the visitor sees, including one changed from
	// elsewhere on the page.
	value := rx.New(cur(rx.Untracked()))
	rx.WatchSync(ctx, func(t *rx.Track) { value.Set(cur(t)) })
	var options []kit.Option
	for _, loc := range o.Locales {
		name, lang := autonym(loc, o.Names)
		options = append(options, kit.Option{Value: loc, Label: kit.Lit(name), Attrs: langAttrs(lang)})
	}
	return kit.Select(ctx, kit.SelectOpts{Common: o.Common, Label: label, Value: value, Options: options,
		OnChange: func(loc string) { o.choose(ctx, loc) }})
}

// choose reports the locale and switches to it: it goes to the same page
// there, or changes the language of this page.
func (o LanguageSwitchOpts) choose(ctx context.Context, locale string) {
	o.report(locale)
	if o.Href == nil {
		i18n.SetLocale(ctx, locale)
		return
	}
	to, ok := sanitize.URL(o.Href(locale))
	switch {
	case !ok || to == "":
	case leavesApp(to):
		visit(to)
	default:
		router.Go(ctx, to)
	}
}

// leavesApp reports whether a destination names its own host, as the page of a
// language on another domain does. The router only follows paths.
func leavesApp(to string) bool {
	return strings.HasPrefix(to, "//") || strings.HasPrefix(to, "https://") || strings.HasPrefix(to, "http://")
}

// visit loads a page outside the app. Off the browser there is no page to leave.
func visit(to string) {
	if loc, ok := interop.JSGlobal("location"); ok {
		_ = interop.SafeSet(loc, "href", to)
	}
}

func (o LanguageSwitchOpts) report(locale string) {
	if o.OnChange != nil {
		o.OnChange(locale)
	}
}

// currentMark is "true" while locale is the one in force, and empty otherwise,
// which removes the attribute.
func currentMark(cur rx.Getter[string], locale string) rx.Getter[string] {
	return func(t *rx.Track) string {
		if cur(t) == locale {
			return "true"
		}
		return ""
	}
}

// langAttrs are the language attributes of a name, so a screen reader speaks it
// in its own language and it lays out in its own direction.
func langAttrs(lang string) []h.Item {
	return []h.Item{h.Lang(lang), h.Dir(i18n.Dir(lang))}
}

// languageMessages holds the name of a LanguageSwitch group by default.
func languageMessages(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"wg.lang.label": "Idioma"}
	case "ar":
		return map[string]string{"wg.lang.label": "اللغة"}
	}
	return map[string]string{"wg.lang.label": "Language"}
}
