package pages

// Labs for the widgets that build the pages of a site: bars, footers, heroes
// and the lines of code a visitor copies.

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// siteLinks are the pages the bar and rail labs link to; the first is current.
var siteLinks = []string{"Overview", "Controls", "Widgets", "Charts", "Tokens"}

func navBarLab() *lab {
	params := []*param{
		content("brand", "Brand", "GoWebFrameWerks"),
		content("version", "Version", "v1.6"),
		content("label", "Label", "Primary"),
		toggle("noMark", "NoMark", false),
		toggle("sticky", "Sticky", false),
		toggle("actions", "Actions", true),
		choose("links", "Links", "5", "0", "2", "5"),
	}
	return widgetLab("navigation", "navbar", "NavBar", events(params),
		func(ctx context.Context, l *lab) h.Node {
			current := rx.New(0)
			var links []widgets.NavLink
			for i := range min(l.num("links"), len(siteLinks)) {
				name := siteLinks[i]
				links = append(links, widgets.NavLink{ID: lowerFirst(name), Label: kit.Lit(name), Href: "#lab-navbar", Current: func(t *rx.Track) bool { return current.Get(t) == i },
					OnClick: func() {
						current.Set(i)
						l.logf("Links.OnClick " + strconv.Quote(name))
					}})
			}
			o := widgets.NavBarOpts{Common: demo(l), Brand: l.text("brand"), Version: l.text("version"), Label: l.text("label"), NoMark: l.b("noMark"), Sticky: l.b("sticky"), Links: links}
			if l.b("actions") {
				o.Actions = func(ctx context.Context) h.Node {
					return widgets.NewModeToggle(ctx, widgets.ModeToggleOpts{Common: kit.Common{ID: "demo-navbar-mode", Size: kit.SizeSm}, StorageKey: "gwfw.lab.navbar", IconOnly: true}).Node(ctx)
				}
			}
			return wide(widgets.NavBar(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("brand", "Brand")
			g.str("version", "Version")
			g.str("label", "Label")
			g.yes("noMark", "NoMark")
			g.yes("sticky", "Sticky")
			if n, _ := strconv.Atoi(g.val("links")); n > 0 {
				g.add("Links", "[]widgets.NavLink{\n\t\t{ID: \"overview\", Label: kit.Lit(\"Overview\"), Route: \"/\"},\n\t\t{ID: \"widgets\", Label: kit.Lit(\"Widgets\"), Route: \"/widgets\"},\n\t}")
			}
			if g.has("actions") {
				g.add("Actions", "func(ctx context.Context) h.Node { return modeToggle.Node(ctx) }")
			}
			return g.call("NavBar", "NavBarOpts")
		})
}

func modeToggleLab() *lab {
	params := []*param{
		choose("modes", "Modes", "all", "all", "light and dark", "dark and contrast"),
		content("storageKey", "StorageKey", "gwfw.lab.mode"),
		toggle("segmented", "Segmented", false),
		toggle("iconOnly", "IconOnly", false),
	}
	modes := map[string][]string{"all": nil, "light and dark": {"light", "dark"}, "dark and contrast": {"dark", "contrast"}}
	modeCode := map[string]string{"light and dark": `[]string{"light", "dark"}`, "dark and contrast": `[]string{"dark", "contrast"}`}
	return widgetLab("input", "modetoggle", "ModeToggle", events(params, "OnChange"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.ModeToggleOpts{Common: demo(l), Modes: modes[l.s("modes")], StorageKey: l.s("storageKey"), Segmented: l.b("segmented"), IconOnly: l.b("iconOnly")}
			if l.b("onChange") {
				o.OnChange = l.logValue("OnChange")
			}
			return widgets.NewModeToggle(ctx, o).Node(ctx)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.from("modes", "Modes", modeCode)
			g.plain("storageKey", "StorageKey")
			g.yes("segmented", "Segmented")
			g.yes("iconOnly", "IconOnly")
			g.on("OnChange", "func(mode string) { /* the chosen mode, or empty for the system's */ }")
			return "mode := " + g.render("widgets.NewModeToggle(ctx, widgets.ModeToggleOpts") + "\n// mode.Mode() reports the mode; mode.Node(ctx) is the control."
		})
}

func linkLab() *lab {
	params := []*param{
		content("label", "Label", "Read the guide"),
		content("href", "Href", "https://example.com/guide"),
		toggle("external", "External", true),
		toggle("quiet", "Quiet", false),
	}
	return widgetLab("navigation", "link", "Link", events(params, "OnClick"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.LinkOpts{Common: demo(l), Label: l.text("label"), Href: l.s("href"), External: l.b("external"), Quiet: l.b("quiet")}
			if l.b("onClick") {
				o.OnClick = func() { l.logf("OnClick()") }
			}
			return widgets.Link(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.plain("href", "Href")
			g.yes("external", "External")
			g.yes("quiet", "Quiet")
			g.on("OnClick", "func() { /* followed */ }")
			return g.call("Link", "LinkOpts")
		})
}

func kbdLab() *lab {
	params := []*param{
		content("keys", "Keys", "Ctrl K"),
	}
	return widgetLab("data", "kbd", "Kbd", events(params),
		func(ctx context.Context, l *lab) h.Node {
			return widgets.Kbd(ctx, widgets.KbdOpts{Common: demo(l), Keys: fieldsOf(l.s("keys"))})
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			var keys string
			for i, k := range fieldsOf(g.val("keys")) {
				if i > 0 {
					keys += ", "
				}
				keys += strconv.Quote(k)
			}
			g.add("Keys", "[]string{"+keys+"}")
			return g.call("Kbd", "KbdOpts")
		})
}

func footerLab() *lab {
	params := []*param{
		content("label", "Label", "Title block"),
		content("note", "Note", "Built with GoWebFrameWerks."),
		toggle("wide", "Cells.Wide", true),
		toggle("links", "Cells.Links", true),
	}
	return widgetLab("layout", "footer", "Footer", events(params),
		func(ctx context.Context, l *lab) h.Node {
			cells := []widgets.FooterCell{
				{Label: kit.Lit("Licence"), Value: kit.Lit("MIT"), Wide: l.b("wide")},
				{Label: kit.Lit("Go"), Value: kit.Lit("1.25")},
			}
			if l.b("links") {
				cells = append(cells, widgets.FooterCell{Label: kit.Lit("Source"), Links: []widgets.FooterLink{{Label: kit.Lit("Repository"), Href: "https://example.com/repo", External: true}, {Label: kit.Lit("Changelog"), Href: "https://example.com/log"}}})
			}
			return wide(widgets.Footer(ctx, widgets.FooterOpts{Common: demo(l), Label: l.text("label"), Note: l.text("note"), Cells: cells}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.str("note", "Note")
			cells := "{Label: kit.Lit(\"Licence\"), Value: kit.Lit(\"MIT\")"
			if g.has("wide") {
				cells += ", Wide: true"
			}
			cells += "},\n\t\t{Label: kit.Lit(\"Go\"), Value: kit.Lit(\"1.25\")},"
			if g.has("links") {
				cells += "\n\t\t{Label: kit.Lit(\"Source\"), Links: []widgets.FooterLink{{Label: kit.Lit(\"Repository\"), Href: \"https://example.com/repo\", External: true}}},"
			}
			g.add("Cells", "[]widgets.FooterCell{\n\t\t"+cells+"\n\t}")
			return g.call("Footer", "FooterOpts")
		})
}

func appShellLab() *lab {
	params := []*param{
		content("skipLabel", "SkipLabel", "Skip to content"),
		choose("fit", "Fit", "site", "site", "reading", "wide", "full"),
		toggle("header", "Header", true),
		toggle("side", "Side", true),
		toggle("footer", "Footer", true),
	}
	fit := map[string]widgets.Fit{"site": widgets.FitSite, "reading": widgets.FitReading, "wide": widgets.FitWide, "full": widgets.FitFull}
	return widgetLab("layout", "appshell", "AppShell", events(params),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.AppShellOpts{Common: demo(l), SkipLabel: l.text("skipLabel"), Fit: fit[l.s("fit")],
				Main: func(ctx context.Context) h.Node { return h.P(ds.Soft, h.T("The page content goes here.")) }}
			if l.b("header") {
				o.Header = func(ctx context.Context) h.Node {
					return widgets.NavBar(ctx, widgets.NavBarOpts{Common: kit.Common{ID: "demo-shell-bar"}, Brand: kit.Lit("App"), NoMark: true})
				}
			}
			if l.b("side") {
				o.Side = func(ctx context.Context) h.Node { return railDemo(ctx, "demo-shell-rail", nil, nil) }
			}
			if l.b("footer") {
				o.Footer = func(ctx context.Context) h.Node {
					return widgets.Footer(ctx, widgets.FooterOpts{Common: kit.Common{ID: "demo-shell-foot"}, Cells: []widgets.FooterCell{{Label: kit.Lit("Licence"), Value: kit.Lit("MIT")}}})
				}
			}
			return wide(widgets.AppShell(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("skipLabel", "SkipLabel")
			g.from("fit", "Fit", map[string]string{"reading": "widgets.FitReading", "wide": "widgets.FitWide", "full": "widgets.FitFull"})
			g.add("Main", "func(ctx context.Context) h.Node { return page(ctx) }")
			if g.has("header") {
				g.add("Header", "func(ctx context.Context) h.Node { return bar(ctx) } // a widgets.NavBar")
			}
			if g.has("side") {
				g.add("Side", "func(ctx context.Context) h.Node { return rail(ctx) } // a widgets.NavRail")
			}
			if g.has("footer") {
				g.add("Footer", "func(ctx context.Context) h.Node { return foot(ctx) } // a widgets.Footer")
			}
			return g.call("AppShell", "AppShellOpts")
		})
}

func copyFieldLab() *lab {
	params := []*param{
		content("value", "Value", "go get github.com/monstercameron/GoWebFrameWerks"),
		content("prompt", "Prompt", "$ "),
		content("label", "Label", "Install command"),
		content("copyLabel", "CopyLabel", ""),
		content("copiedLabel", "CopiedLabel", ""),
		toggle("noPrompt", "NoPrompt", false),
	}
	return widgetLab("input", "copyfield", "CopyField", events(params, "OnCopy"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.CopyFieldOpts{Common: demo(l), Value: l.s("value"), Prompt: l.s("prompt"), Label: l.text("label"), NoPrompt: l.b("noPrompt")}
			if l.s("copyLabel") != "" {
				o.CopyLabel = l.text("copyLabel")
			}
			if l.s("copiedLabel") != "" {
				o.CopiedLabel = l.text("copiedLabel")
			}
			if l.b("onCopy") {
				o.OnCopy = l.logBool("OnCopy")
			}
			return wide(widgets.CopyField(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.plain("value", "Value")
			g.plain("prompt", "Prompt")
			g.str("label", "Label")
			g.str("copyLabel", "CopyLabel")
			g.str("copiedLabel", "CopiedLabel")
			g.yes("noPrompt", "NoPrompt")
			g.on("OnCopy", "func(ok bool) { /* false when the browser blocked the copy */ }")
			return g.call("CopyField", "CopyFieldOpts")
		})
}

const sampleGo = "func main() {\n\tapp.Mount(ctx, view)\n\t// a long line shows how the block scrolls or wraps when it has to: widgets.CodeBlock(ctx, widgets.CodeBlockOpts{})\n}\n"

func codeBlockLab() *lab {
	params := []*param{
		content("code", "Code", "func main() {\n\tapp.Mount(ctx, view)\n}"),
		content("language", "Language", "go"),
		content("label", "Label", "Example"),
		toggle("noCopy", "NoCopy", false),
		toggle("wrap", "Wrap", false),
		toggle("tall", "Tall", false),
		flagParam("long", "Long sample", false, true).in("states"),
	}
	return widgetLab("data", "codeblock", "CodeBlock", events(params, "OnCopy"),
		func(ctx context.Context, l *lab) h.Node {
			code := l.s("code")
			if l.b("long") {
				code = sampleGo
			}
			o := widgets.CodeBlockOpts{Common: demo(l), Code: code, Language: l.s("language"), Label: l.text("label"), NoCopy: l.b("noCopy"), Wrap: l.b("wrap"), Tall: l.b("tall")}
			if l.b("onCopy") {
				o.OnCopy = l.logBool("OnCopy")
			}
			return wide(widgets.CodeBlock(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.add("Code", "snippet // a string")
			g.plain("language", "Language")
			g.str("label", "Label")
			g.yes("noCopy", "NoCopy")
			g.yes("wrap", "Wrap")
			g.yes("tall", "Tall")
			g.on("OnCopy", "func(ok bool) { /* false when the browser blocked the copy */ }")
			return g.call("CodeBlock", "CodeBlockOpts")
		})
}

func heroLab() *lab {
	params := []*param{
		content("title", "Title", "Build the interface in Go"),
		content("lead", "Lead", "Typed widgets, tokens and one small Wasm bundle."),
		content("copy", "Copy", "Every control follows the design tokens and every colour mode."),
		choose("level", "Level", "1", "1", "2"),
		toggle("controls", "Controls", true),
		toggle("visual", "Visual", true),
	}
	return widgetLab("layout", "hero", "Hero", events(params),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.HeroOpts{Common: demo(l), Title: l.text("title"), Lead: l.text("lead"), Level: l.num("level")}
			if l.s("copy") != "" {
				o.Copy = func(ctx context.Context) h.Node { return h.P(ds.Soft, l.text("copy").Node(ctx)) }
			}
			if l.b("controls") {
				o.Controls = func(ctx context.Context) h.Node {
					return h.Div(ds.RowWrap, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-hero-go"}, Label: kit.Lit("Get started")}),
						widgets.Link(ctx, widgets.LinkOpts{Common: kit.Common{ID: "demo-hero-link"}, Label: kit.Lit("Read the docs"), Href: "#lab-hero"}))
				}
			}
			if l.b("visual") {
				o.Visual = func(ctx context.Context) h.Node {
					return widgets.CodeBlock(ctx, widgets.CodeBlockOpts{Common: kit.Common{ID: "demo-hero-code"}, Code: "app.Mount(ctx, view)", Language: "go", NoCopy: true})
				}
			}
			return wide(widgets.Hero(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("title", "Title")
			g.str("lead", "Lead")
			g.number("level", "Level", "1")
			if g.val("copy") != "" {
				g.add("Copy", "func(ctx context.Context) h.Node { return h.P(h.T("+strconv.Quote(g.val("copy"))+")) }")
			}
			if g.has("controls") {
				g.add("Controls", "func(ctx context.Context) h.Node { return buttons(ctx) }")
			}
			if g.has("visual") {
				g.add("Visual", "func(ctx context.Context) h.Node { return picture(ctx) }")
			}
			return g.call("Hero", "HeroOpts")
		})
}

func pageHeaderLab() *lab {
	params := []*param{
		content("title", "Title", "Widgets"),
		content("lead", "Lead", "Whole pieces of an interface."),
		content("eyebrow", "Eyebrow", "GoWebFrame Widgets"),
		choose("level", "Level", "1", "1", "2", "3"),
		toggle("actions", "Actions", true),
	}
	return widgetLab("layout", "pageheader", "PageHeader", events(params),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.PageHeaderOpts{Common: demo(l), Title: l.text("title"), Lead: l.text("lead"), Eyebrow: l.text("eyebrow"), Level: l.num("level")}
			if l.b("actions") {
				o.Actions = func(ctx context.Context) h.Node {
					return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-header-act", Size: kit.SizeSm}, Variant: kit.Secondary, Label: kit.Lit("Export")})
				}
			}
			return wide(widgets.PageHeader(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("title", "Title")
			g.str("lead", "Lead")
			g.str("eyebrow", "Eyebrow")
			g.number("level", "Level", "1")
			if g.has("actions") {
				g.add("Actions", "func(ctx context.Context) h.Node { return buttons(ctx) }")
			}
			return g.call("PageHeader", "PageHeaderOpts")
		})
}

func specSectionLab() *lab {
	params := []*param{
		content("title", "Title", "Install"),
		content("note", "Note", "One line, and you are running."),
		choose("level", "Level", "2", "2", "3"),
		toggle("full", "Full", false),
		toggle("plain", "Plain", false),
	}
	return widgetLab("layout", "specsection", "SpecSection", events(params),
		func(ctx context.Context, l *lab) h.Node {
			return wide(widgets.SpecSection(ctx, widgets.SpecSectionOpts{Common: demo(l), Title: l.text("title"), Note: l.text("note"), Level: l.num("level"), Full: l.b("full"), Plain: l.b("plain"),
				Body: func(ctx context.Context) h.Node {
					return widgets.CopyField(ctx, widgets.CopyFieldOpts{Common: kit.Common{ID: "demo-spec-copy"}, Value: "go get example.com/x", Label: kit.Lit("Install")})
				}}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("title", "Title")
			g.str("note", "Note")
			g.number("level", "Level", "2")
			g.yes("full", "Full")
			g.yes("plain", "Plain")
			g.add("Body", "func(ctx context.Context) h.Node { return content(ctx) }")
			return g.call("SpecSection", "SpecSectionOpts")
		})
}

// fieldsOf splits a typed list of words.
func fieldsOf(s string) []string { return strings.Fields(s) }
