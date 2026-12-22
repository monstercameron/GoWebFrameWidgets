//go:build js && wasm

// Command issues renders the components whose fixes only a browser can prove:
// layout, focus, native link behaviour and stored state.
package main

import (
	"context"
	"maps"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
	"github.com/monstercameron/GoWebFrameWidgets/widgets/glyph"
	"github.com/monstercameron/GoWebFrameWidgets/widgets/glyph/all"
)

func main() {
	mux := router.New(router.WithHashMode())
	loaded, chosen := rx.New("none"), rx.New("none")
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		mode := widgets.NewModeToggle(ctx, widgets.ModeToggleOpts{
			Common: kit.Common{ID: "mode"}, Modes: []string{"light", "dark"},
			OnLoad: func(m string) { loaded.Set("loaded:" + m) }, OnChange: func(m string) { chosen.Set("chosen:" + m) },
		})
		return mode.Root(h.ID("root"),
			widgets.SkipLink(ctx, widgets.SkipLinkOpts{Common: kit.Common{ID: "skip"}}),
			nav(ctx, mode),
			h.Main(h.ID("main"), h.TabIndex(-1),
				h.P(h.ID("loaded"), h.Text(loaded.Get)), h.P(h.ID("chosen"), h.Text(chosen.Get)),
				buttons(ctx), fields(ctx), described(ctx), code(ctx), pictures(ctx), languages(ctx),
				kit.Disclosure(ctx, kit.DisclosureOpts{Common: kit.Common{ID: "quiet"}, Quiet: true, Summary: kit.Lit("How it works"), Body: func(context.Context) h.Node { return h.P(h.T("Body")) }})))
	})
	mux.Handle("/sections", sections)
	mux.Handle("/glyphs", glyphs)
	mux.Handle("/away", func(context.Context, *router.Context) h.Node { return h.P(h.ID("away"), h.T("Away")) })
	b := i18n.NewBundle("en")
	catalog := maps.Clone(kit.Catalog("en"))
	maps.Copy(catalog, widgets.Catalog("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: catalog, Plurals: kit.Plurals("en")})
	theme := ds.Config{Signal: ds.Pair{Light: ds.Value("--fw-fg")}, Breakpoints: ds.Breakpoints{Split: ds.Value("--fw-bp-title")}, Tokens: []ds.Token{{Name: "--fw-weight-brand", Light: "var(--fw-weight-regular)"}, {Name: "--fw-text-brand-narrow", Light: "var(--fw-text-base)"}}}
	if err := app.New(mux, app.WithGlobalCSS(append(theme.Globals(), all.Globals()...)...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "es", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}

func nav(ctx context.Context, mode *widgets.ModeToggle) h.Node {
	return widgets.NavBar(ctx, widgets.NavBarOpts{
		Common: kit.Common{ID: "bar"}, Brand: kit.Lit("Earl Cameron"), NoMark: true, NarrowMode: widgets.NarrowDisclosure, CurrentMark: widgets.NavMarkUnderline,
		Links: []widgets.NavLink{
			{ID: "nav-home", Label: kit.Lit("Start"), Href: "/"},
			{ID: "nav-ext", Label: kit.Lit("Source"), Href: "https://example.com/", External: true, Attrs: []h.Item{h.Attr("hreflang", "es")}},
			{ID: "nav-narrow", Label: kit.Lit("Phone only"), Href: "/away", Show: widgets.NavShowNarrow},
			{ID: "nav-wide", Label: kit.Lit("Desk only"), Href: "/away", Show: widgets.NavShowWide},
		},
		Trailing: mode.Node,
	})
}

func buttons(ctx context.Context) h.Node {
	to, badge := rx.New("/away"), rx.New("")
	set := func(id string, f func()) h.Node { return h.Button(h.ID(id), h.Click(f), h.T(id)) }
	return h.Section(
		set("to-mail", func() { to.Set("mailto:a@example.com?subject=hi") }), set("to-none", func() { to.Set("") }),
		set("to-script", func() { to.Set("javascript:alert(1)") }), set("to-away", func() { to.Set("/away") }),
		set("badge-on", func() { badge.Set("3") }), set("badge-off", func() { badge.Set("") }),
		kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "follow"}, Label: kit.Lit("Follow"), HrefFn: to.Get}),
		kit.Link(ctx, kit.LinkOpts{Common: kit.Common{ID: "follow-link"}, Label: kit.Lit("Follow link"), HrefFn: to.Get}),
		kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "badged"}, Label: kit.Lit("Add to gallery"), Badge: kit.Fn(badge.Get)}),
		kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "relabelled"}, Label: kit.Fn(func(t *rx.Track) string {
			if n := badge.Get(t); n != "" {
				return "In the gallery at position " + n
			}
			return "Add"
		})}),
		widgets.Stack(ctx, widgets.StackOpts{Common: kit.Common{ID: "actions"}, Row: true, Wrap: true, FillNarrow: true, Items: []func(context.Context) h.Node{
			func(ctx context.Context) h.Node { return kit.Button(ctx, kit.ButtonOpts{Label: kit.Lit("One")}) },
			func(ctx context.Context) h.Node { return kit.Button(ctx, kit.ButtonOpts{Label: kit.Lit("Two longer")}) },
		}}))
}

// narrow is tight enough that the affixes used to break inside a word.
var narrow = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("max-width: var(--fw-size-popup)")) }}

func fields(ctx context.Context) h.Node {
	return h.Section(narrow.Sheet(),
		kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "secret"}, Label: kit.Lit("Password"), Kind: kit.KindPassword, Revealable: true, Value: rx.New("")}),
		kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "slug"}, Label: kit.Lit("Slug"), Prefix: kit.Lit("/blog/"), Value: rx.New("")}))
}

func described(ctx context.Context) h.Node {
	note, ref := kit.Description(ctx, "commits", kit.Lit("4,149 commits"))
	return h.Section(h.A(h.ID("project"), h.Href("#/away"), ref, h.T("CashFlux")), note)
}

func code(ctx context.Context) h.Node {
	lines := [][]widgets.CodeToken{{{Class: "k", Text: "func"}, {Text: " main() {"}}, {}, {{Class: "c1", Text: "// marked"}}, {{Text: "}"}}}
	return widgets.CodeBlock(ctx, widgets.CodeBlockOpts{Common: kit.Common{ID: "source"}, Title: kit.Lit("main.go"), Language: "go", Lines: lines, LineNumbers: true, StartLine: 10, Marked: []int{12}})
}

func pictures(ctx context.Context) h.Node {
	filler := make([]h.Item, 12)
	for i := range filler {
		filler[i] = h.Div(tall.Sheet())
	}
	return h.Section(
		kit.Image(ctx, kit.ImageOpts{Common: kit.Common{ID: "hero"}, Src: "/hero-light.svg", DarkSrc: "/hero-dark.svg", Alt: kit.Lit("A hill"), Width: 1600, Height: 900, Priority: true}),
		h.Div(filler...),
		kit.Image(ctx, kit.ImageOpts{Common: kit.Common{ID: "crop"}, Src: "/crop-wide.svg", NarrowSrc: "/crop-narrow.svg", Alt: kit.Lit("A tree"), Width: 1600, Height: 900, Aspect: kit.ImageAspectSquare}))
}

// tall blocks push the next picture far below the fold, where a lazy one waits.
var tall = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("height: var(--fw-size-panel-tall)")) }}

func languages(ctx context.Context) h.Node {
	locales := []string{"en", "es", "ar"}
	href := func(loc string) string {
		if loc == "ar" {
			return "https://ar.example.com/page"
		}
		return "/away"
	}
	return h.Section(
		widgets.LanguageSwitch(ctx, widgets.LanguageSwitchOpts{Common: kit.Common{ID: "lang-links"}, Locales: locales, Href: href}),
		widgets.LanguageSwitch(ctx, widgets.LanguageSwitchOpts{Common: kit.Common{ID: "lang-select"}, Locales: locales, Href: href, Variant: widgets.LanguageSelect}),
		widgets.LanguageSwitch(ctx, widgets.LanguageSwitchOpts{Common: kit.Common{ID: "lang-place"}, Locales: []string{"en", "es"}, Compact: true}))
}

// sections is a one-page site: long links that crowd the brand, and a spy.
func sections(ctx context.Context, _ *router.Context) h.Node {
	var links []widgets.NavLink
	var body []h.Item
	for _, id := range []string{"repertoire", "rehearsal", "recordings", "programme", "engagements", "correspondence"} {
		links = append(links, widgets.NavLink{ID: "to-" + id, Label: kit.Lit("The " + id), Href: "/sections#" + id})
		body = append(body, h.Section(h.ID(id), tall.Sheet(), h.H2(h.T(id))))
	}
	return h.Div(widgets.NavBar(ctx, widgets.NavBarOpts{Common: kit.Common{ID: "site"}, Brand: kit.Lit("Earl Cameron Orchestra"), Links: links, ScrollSpy: true, NarrowMode: widgets.NarrowDisclosure}), h.Main(body...))
}

// glyphs draws every glyph in a button of its own, with one switch for each option.
func glyphs(ctx context.Context, _ *router.Context) h.Node {
	anim, trigger, active := rx.New(glyph.AnimSpecial), rx.New(glyph.OnHover), rx.New(false)
	set := func(id string, f func()) h.Node { return h.Button(h.ID(id), h.Click(f), h.T(id)) }
	items := []h.Item{h.ID("glyphs"),
		set("loop", func() { trigger.Set(glyph.Loop) }), set("hover", func() { trigger.Set(glyph.OnHover) }), set("on-active", func() { trigger.Set(glyph.OnActive) }),
		set("active", func() { active.Set(!active.Peek()) }), set("arabic", func() { i18n.SetLocale(ctx, "ar") }),
		glyph.Glyph(ctx, glyph.Opts{Common: kit.Common{ID: "named"}, Symbol: glyph.Bell, Label: kit.Lit("Alerts"), Weight: glyph.Bold, AccentTone: glyph.Red}),
		glyph.Glyph(ctx, glyph.Opts{Common: kit.Common{ID: "inline"}, Symbol: glyph.External, Decorative: true, Inline: true}),
	}
	for _, a := range []glyph.Anim{glyph.AnimSpin, glyph.AnimPulse, glyph.AnimPop, glyph.AnimBounce, glyph.AnimShake, glyph.AnimWiggle, glyph.AnimFloat, glyph.AnimDraw, glyph.AnimFade} {
		items = append(items, set("anim-"+string(a), func() { anim.Set(a) }))
	}
	for _, s := range all.All() {
		items = append(items, h.Button(h.ID("host-"+s.Describe().Name), glyph.Glyph(ctx, glyph.Opts{Common: kit.Common{Size: kit.SizeLg}, Symbol: s, Decorative: true, AnimFn: anim.Get, TriggerFn: trigger.Get, Active: active.Get})))
	}
	return h.Main(items...)
}
