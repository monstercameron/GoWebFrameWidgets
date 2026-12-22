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
var siteLinkHrefs = []string{"/", "/controls", "/widgets", "/charts", "/tokens"}

func navBarLab() *lab {
	params := []*param{
		content("brand", "Brand", "GoWebFrameWerks"),
		content("brandLabel", "BrandLabel", ""),
		content("version", "Version", "v1.6"),
		content("label", "Label", "Primary"),
		toggle("noMark", "NoMark", false),
		toggle("sticky", "Sticky", false),
		choose("narrowMode", "NarrowMode", "scroll", "scroll", "wrap", "disclosure"),
		content("menuLabel", "MenuLabel", "Open navigation"),
		choose("linkGap", "LinkGap", "default", "default", "none", "xs", "sm", "lg", "xl", "links"),
		choose("fit", "Fit", "site", "site", "reading", "wide", "full"),
		choose("currentMark", "CurrentMark", "bar", "bar", "underline", "none"),
		content("brandHref", "BrandHref", "/"),
		toggle("customMark", "Mark", false),
		toggle("trailing", "Trailing", true),
		choose("links", "Links", "5", "0", "2", "5"),
		toggle("externalLink", "Links.External", false),
		toggle("externalNoMark", "Links.NoMark", false),
		choose("linkShow", "Links.Show", "always", "always", "narrow", "wide"),
		toggle("linkAttrs", "Links.Attrs", false),
		toggle("scrollSpy", "ScrollSpy", false),
	}
	return widgetLab("navigation", "navbar", "NavBar", events(params),
		func(ctx context.Context, l *lab) h.Node {
			current := rx.New(0)
			var links []widgets.NavLink
			for i := range min(l.num("links"), len(siteLinks)) {
				name := siteLinks[i]
				links = append(links, widgets.NavLink{ID: lowerFirst(name), Label: kit.Lit(name), Href: siteLinkHrefs[i], Current: func(t *rx.Track) bool { return current.Get(t) == i },
					OnClick: func() {
						current.Set(i)
						l.logf("Links.OnClick " + strconv.Quote(name))
					}})
			}
			if l.b("externalLink") {
				links = append(links, widgets.NavLink{ID: "docs", Label: kit.Lit("Docs"), Href: "https://example.com/docs", External: true, NoMark: l.b("externalNoMark")})
			}
			if len(links) > 0 {
				refresh := widgets.NavLink{ID: "refresh", Label: kit.Lit("Refresh data"), OnClick: func() { l.logf("Links.OnClick refresh") }, Show: map[string]widgets.NavShow{"narrow": widgets.NavShowNarrow, "wide": widgets.NavShowWide}[l.s("linkShow")]}
				if l.b("linkAttrs") {
					refresh.Attrs = []h.Item{h.Attr("data-source", "lab")}
				}
				links = append(links, refresh)
			}
			mode := map[string]widgets.NarrowMode{"scroll": widgets.NarrowScroll, "wrap": widgets.NarrowWrap, "disclosure": widgets.NarrowDisclosure}[l.s("narrowMode")]
			var linkGap *widgets.Gap
			if l.s("linkGap") != "default" {
				v := gapFromLab(l.s("linkGap"))
				linkGap = &v
			}
			o := widgets.NavBarOpts{Common: demo(l), Brand: l.text("brand"), BrandHref: l.s("brandHref"), Version: l.text("version"), Label: l.text("label"), NoMark: l.b("noMark"), Sticky: l.b("sticky"), NarrowMode: mode, CurrentMark: map[string]widgets.NavMark{"underline": widgets.NavMarkUnderline, "none": widgets.NavMarkNone}[l.s("currentMark")], ScrollSpy: l.b("scrollSpy"), LinkGap: linkGap, Fit: map[string]widgets.Fit{"site": widgets.FitSite, "reading": widgets.FitReading, "wide": widgets.FitWide, "full": widgets.FitFull}[l.s("fit")], Links: links}
			if v := l.s("brandLabel"); v != "" {
				o.BrandLabel = kit.Lit(v)
			}
			if l.b("customMark") && !l.b("noMark") {
				o.Mark = func(context.Context) h.Node { return h.Span(ds.Soft, h.Aria("hidden", "true"), h.T("FW")) }
			}
			if mode == widgets.NarrowDisclosure {
				o.MenuLabel = l.text("menuLabel")
				o.MenuOpen = rx.New(false)
			}
			if l.b("trailing") {
				o.Trailing = func(ctx context.Context) h.Node {
					return widgets.NewModeToggle(ctx, widgets.ModeToggleOpts{Common: kit.Common{ID: "demo-navbar-mode", Size: kit.SizeSm}, StorageKey: "gwfw.lab.navbar", IconOnly: true}).Node(ctx)
				}
			}
			return wide(widgets.NavBar(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("brand", "Brand")
			g.str("brandLabel", "BrandLabel")
			g.str("version", "Version")
			g.str("label", "Label")
			g.add("BrandHref", strconv.Quote(g.val("brandHref")))
			if g.val("narrowMode") == "disclosure" {
				g.str("menuLabel", "MenuLabel")
			}
			g.yes("noMark", "NoMark")
			g.yes("sticky", "Sticky")
			g.yes("scrollSpy", "ScrollSpy")
			g.from("narrowMode", "NarrowMode", map[string]string{"wrap": "widgets.NarrowWrap", "disclosure": "widgets.NarrowDisclosure"})
			if g.val("linkGap") != "default" {
				if gap := map[string]string{"none": "widgets.GapNone", "xs": "widgets.GapXS", "sm": "widgets.GapSM", "lg": "widgets.GapLG", "xl": "widgets.GapXL", "links": "widgets.GapLinks"}[g.val("linkGap")]; gap != "" {
					g.add("LinkGap", "&[]widgets.Gap{"+gap+"}[0]")
				}
			}
			g.from("fit", "Fit", map[string]string{"reading": "widgets.FitReading", "wide": "widgets.FitWide", "full": "widgets.FitFull"})
			g.from("currentMark", "CurrentMark", map[string]string{"underline": "widgets.NavMarkUnderline", "none": "widgets.NavMarkNone"})
			if g.val("narrowMode") == "disclosure" {
				g.add("MenuOpen", "rx.New(false)")
			}
			n, _ := strconv.Atoi(g.val("links"))
			var rows []string
			for i := range min(n, len(siteLinks)) {
				rows = append(rows, "{ID: "+strconv.Quote(lowerFirst(siteLinks[i]))+", Label: kit.Lit("+strconv.Quote(siteLinks[i])+"), Href: "+strconv.Quote(siteLinkHrefs[i])+"}")
			}
			if g.has("externalLink") {
				external := "ID: \"docs\", Label: kit.Lit(\"Docs\"), Href: \"https://example.com/docs\", External: true"
				if g.has("externalNoMark") {
					external += ", NoMark: true"
				}
				rows = append(rows, "{"+external+"}")
			}
			if len(rows) > 0 {
				refresh := "{ID: \"refresh\", Label: kit.Lit(\"Refresh data\"), OnClick: func() { /* refresh data */ }"
				if show := map[string]string{"narrow": "widgets.NavShowNarrow", "wide": "widgets.NavShowWide"}[g.val("linkShow")]; show != "" {
					refresh += ", Show: " + show
				}
				if g.has("linkAttrs") {
					refresh += ", Attrs: []h.Item{h.Attr(\"data-source\", \"lab\")}"
				}
				rows = append(rows, refresh+"}")
				g.add("Links", "[]widgets.NavLink{\n\t\t"+strings.Join(rows, ",\n\t\t")+",\n\t}")
			}
			if g.has("customMark") && !g.has("noMark") {
				g.add("Mark", "func(context.Context) h.Node { return h.Span(ds.Soft, h.T(\"FW\")) }")
			}
			if g.has("trailing") {
				g.add("Trailing", "func(ctx context.Context) h.Node { return modeToggle.Node(ctx) }")
			}
			return g.call("NavBar", "NavBarOpts")
		})
}

func modeToggleLab() *lab {
	params := []*param{
		choose("modes", "Modes", "all", "all", "light and dark", "dark and contrast"),
		content("storageKey", "StorageKey", "gwfw.lab.mode"),
		content("cookie", "Cookie", ""),
		toggle("segmented", "Segmented", false),
		toggle("iconOnly", "IconOnly", false),
		toggle("bar", "Bar", false),
		toggle("showSystem", "ShowSystem", false),
		content("systemLabel", "SystemLabel", "System"),
	}
	modes := map[string][]string{"all": nil, "light and dark": {"light", "dark"}, "dark and contrast": {"dark", "contrast"}}
	modeCode := map[string]string{"light and dark": `[]string{"light", "dark"}`, "dark and contrast": `[]string{"dark", "contrast"}`}
	return widgetLab("input", "modetoggle", "ModeToggle", events(params, "OnChange", "OnLoad"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.ModeToggleOpts{Common: demo(l), Modes: modes[l.s("modes")], StorageKey: l.s("storageKey"), Cookie: l.s("cookie"), Segmented: l.b("segmented"), IconOnly: l.b("iconOnly"), Bar: l.b("bar"), ShowSystem: l.b("showSystem"), SystemLabel: l.text("systemLabel")}
			if l.b("onChange") {
				o.OnChange = l.logValue("OnChange")
			}
			if l.b("onLoad") {
				o.OnLoad = l.logValue("OnLoad")
			}
			return widgets.NewModeToggle(ctx, o).Node(ctx)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.from("modes", "Modes", modeCode)
			g.add("StorageKey", strconv.Quote(l.s("storageKey")))
			g.plain("cookie", "Cookie")
			g.yes("segmented", "Segmented")
			g.yes("iconOnly", "IconOnly")
			g.yes("bar", "Bar")
			g.yes("showSystem", "ShowSystem")
			if l.b("showSystem") {
				g.add("SystemLabel", "kit.Lit("+strconv.Quote(l.s("systemLabel"))+")")
			}
			g.on("OnChange", "func(mode string) { /* the chosen mode, or empty for the system's */ }")
			g.on("OnLoad", "func(mode string) { /* the stored choice at hydration, or empty */ }")
			return "mode := " + g.render("widgets.NewModeToggle(ctx, widgets.ModeToggleOpts") + "\n// mode.Preference() reports the explicit choice; empty follows the system. mode.Mode() reports the resolved palette.\nmode.Node(ctx)"
		})
}

func footerLab() *lab {
	params := []*param{
		content("label", "Label", "Title block"),
		content("note", "Note", "Built with GoWebFrameWerks."),
		toggle("wide", "Cells.Wide", true),
		toggle("links", "Cells.Links", true),
		choose("variant", "Variant", "ruled", "ruled", "plain"),
		choose("cellPadding", "CellPadding", "default", "default", "none", "sm", "lg"),
		choose("columnGap", "ColumnGap", "md", "none", "xs", "sm", "md", "lg", "xl"),
		toggle("customBody", "Cells.Body", true),
		toggle("noMark", "Links.NoMark", false),
	}
	return widgetLab("layout", "footer", "Footer", events(params),
		func(ctx context.Context, l *lab) h.Node {
			cells := []widgets.FooterCell{
				{Label: kit.Lit("Licence"), Value: kit.Lit("MIT"), Wide: l.b("wide")},
				{Label: kit.Lit("Go"), Value: kit.Lit("1.25")},
			}
			if l.b("links") {
				cell := widgets.FooterCell{Label: kit.Lit("Resources"), LinkDirection: widgets.DirectionColumn, Links: []widgets.FooterLink{{Label: kit.Lit("Overview"), Href: "/"}, {Label: kit.Lit("Repository"), Href: "https://example.com/repo", External: true, NoMark: l.b("noMark")}}}
				if l.b("customBody") {
					cell.Body = func(ctx context.Context) h.Node {
						return widgets.NewModeToggle(ctx, widgets.ModeToggleOpts{Common: kit.Common{ID: "demo-footer-mode"}, IconOnly: true}).Node(ctx)
					}
				}
				cells = append(cells, cell)
			}
			variant := widgets.FooterRuled
			if l.s("variant") == "plain" {
				variant = widgets.FooterPlain
			}
			var padding *widgets.Padding
			if l.s("cellPadding") != "default" {
				v := widgets.Padding(l.s("cellPadding"))
				padding = &v
			}
			return wide(widgets.Footer(ctx, widgets.FooterOpts{Common: demo(l), Label: l.text("label"), Note: l.text("note"), Cells: cells, Variant: variant, CellPadding: padding, ColumnGap: gapFromLab(l.s("columnGap"))}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.str("note", "Note")
			if g.val("variant") == "plain" {
				g.from("variant", "Variant", map[string]string{"plain": "widgets.FooterPlain"})
			}
			if g.val("cellPadding") != "default" {
				if padding := map[string]string{"none": "widgets.PaddingNone", "sm": "widgets.PaddingSm", "lg": "widgets.PaddingLg"}[g.val("cellPadding")]; padding != "" {
					g.add("CellPadding", "&[]widgets.Padding{"+padding+"}[0]")
				}
			}
			if g.val("columnGap") != "md" {
				g.from("columnGap", "ColumnGap", map[string]string{"none": "widgets.GapNone", "xs": "widgets.GapXS", "sm": "widgets.GapSM", "lg": "widgets.GapLG", "xl": "widgets.GapXL"})
			}
			cells := "{Label: kit.Lit(\"Licence\"), Value: kit.Lit(\"MIT\")"
			if g.has("wide") {
				cells += ", Wide: true"
			}
			cells += "},\n\t\t{Label: kit.Lit(\"Go\"), Value: kit.Lit(\"1.25\")},"
			if g.has("links") {
				noMark := ""
				if g.has("noMark") {
					noMark = ", NoMark: true"
				}
				cell := "{Label: kit.Lit(\"Resources\"), LinkDirection: widgets.DirectionColumn, Links: []widgets.FooterLink{{Label: kit.Lit(\"Overview\"), Href: \"/\"}, {Label: kit.Lit(\"Repository\"), Href: \"https://example.com/repo\", External: true" + noMark + "}}"
				if g.has("customBody") {
					cell += ", Body: func(ctx context.Context) h.Node { return widgets.NewModeToggle(ctx, widgets.ModeToggleOpts{Common: kit.Common{ID: \"footer-mode\"}, IconOnly: true}).Node(ctx) }"
				}
				cell += "}"
				cells += "\n\t\t" + cell + ","
			}
			g.add("Cells", "[]widgets.FooterCell{\n\t\t"+cells+"\n\t}")
			return g.call("Footer", "FooterOpts")
		})
}

func appShellLab() *lab {
	params := []*param{
		content("skipLabel", "SkipLabel", "Skip to content"),
		toggle("embedded", "Embedded", true),
		choose("fit", "Fit", "site", "site", "reading", "wide", "full"),
		choose("narrowSide", "NarrowSide", "stacked", "stacked", "drawer"),
		toggle("hideSideTrigger", "HideSideTrigger", false),
		content("sideLabel", "SideLabel", "Sections"),
		choose("sidePosition", "SidePosition", "start", "start", "end"),
		choose("mainGutter", "MainGutter", "site", "site", "none", "compact", "roomy"),
		choose("mainPadding", "MainPadding", "default", "default", "none", "sm", "lg"),
		toggle("header", "Header", true),
		toggle("side", "Side", true),
		toggle("footer", "Footer", true),
	}
	fit := map[string]widgets.Fit{"site": widgets.FitSite, "reading": widgets.FitReading, "wide": widgets.FitWide, "full": widgets.FitFull}
	return widgetLab("layout", "appshell", "AppShell", events(params),
		func(ctx context.Context, l *lab) h.Node {
			sideOpen := rx.New(false)
			o := widgets.AppShellOpts{Common: demo(l), Embedded: l.b("embedded"), SkipLabel: l.text("skipLabel"), Fit: fit[l.s("fit")], NarrowSide: widgets.NarrowSideStacked, SidePosition: widgets.SideStart, MainGutter: widgets.GutterSite,
				Main: func(ctx context.Context) h.Node { return h.P(ds.Soft, h.T("The page content goes here.")) }}
			if l.s("narrowSide") == "drawer" {
				o.NarrowSide = widgets.NarrowSideDrawer
				o.SideOpen = sideOpen
				o.SideLabel = l.text("sideLabel")
				o.HideSideTrigger = l.b("hideSideTrigger")
			}
			if l.s("sidePosition") == "end" {
				o.SidePosition = widgets.SideEnd
			}
			o.MainGutter = map[string]widgets.Gutter{"site": widgets.GutterSite, "none": widgets.GutterNone, "compact": widgets.GutterCompact, "roomy": widgets.GutterRoomy}[l.s("mainGutter")]
			if l.s("mainPadding") != "default" {
				v := widgets.Padding(l.s("mainPadding"))
				o.MainPadding = &v
			}
			if l.b("header") {
				o.Header = func(ctx context.Context) h.Node {
					barItems := []widgets.NavLink{{ID: "home", Label: kit.Lit("Home"), Href: "/"}}
					bar := widgets.NavBarOpts{Common: kit.Common{ID: "demo-shell-bar"}, Brand: kit.Lit("App"), NoMark: true, Links: barItems}
					if o.HideSideTrigger {
						bar.Trailing = func(ctx context.Context) h.Node {
							return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm}, Label: l.text("sideLabel"), Variant: kit.Ghost, OnClick: func() { sideOpen.Set(true) }})
						}
					}
					return widgets.NavBar(ctx, bar)
				}
			}
			if l.b("side") {
				sideCalls := 0
				o.Side = func(ctx context.Context) h.Node {
					sideCalls++
					id := "demo-shell-rail"
					if sideCalls > 1 {
						id += "-drawer"
					}
					return railDemo(ctx, id, nil, nil)
				}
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
			g.yes("embedded", "Embedded")
			g.from("fit", "Fit", map[string]string{"reading": "widgets.FitReading", "wide": "widgets.FitWide", "full": "widgets.FitFull"})
			if g.val("narrowSide") == "drawer" {
				g.from("narrowSide", "NarrowSide", map[string]string{"drawer": "widgets.NarrowSideDrawer"})
				g.add("SideOpen", "sideOpen")
			}
			if g.val("narrowSide") == "drawer" {
				g.str("sideLabel", "SideLabel")
				g.yes("hideSideTrigger", "HideSideTrigger")
			}
			if g.val("sidePosition") == "end" {
				g.from("sidePosition", "SidePosition", map[string]string{"end": "widgets.SideEnd"})
			}
			if g.val("mainGutter") != "site" {
				g.from("mainGutter", "MainGutter", map[string]string{"none": "widgets.GutterNone", "compact": "widgets.GutterCompact", "roomy": "widgets.GutterRoomy"})
			}
			if g.val("mainPadding") != "default" {
				if padding := map[string]string{"none": "widgets.PaddingNone", "sm": "widgets.PaddingSm", "lg": "widgets.PaddingLg"}[g.val("mainPadding")]; padding != "" {
					g.add("MainPadding", "&[]widgets.Padding{"+padding+"}[0]")
				}
			}
			g.add("Main", "func(ctx context.Context) h.Node { return page(ctx) }")
			if g.has("header") {
				note := "a widgets.NavBar; AppShell adds the SideLabel trigger under it"
				if g.val("narrowSide") == "drawer" && g.has("hideSideTrigger") {
					note = "a widgets.NavBar whose Trailing button sets sideOpen to true"
				}
				g.add("Header", "func(ctx context.Context) h.Node { return bar(ctx) } // "+note)
			}
			if g.has("side") {
				g.add("Side", "func(ctx context.Context) h.Node { return rail(ctx) } // a widgets.NavRail")
			}
			if g.has("footer") {
				g.add("Footer", "func(ctx context.Context) h.Node { return foot(ctx) } // a widgets.Footer")
			}
			code := g.call("AppShell", "AppShellOpts")
			if g.val("narrowSide") == "drawer" {
				code = "sideOpen := rx.New(false)\n" + code
			}
			return code
		})
}

func copyFieldLab() *lab {
	params := []*param{
		content("value", "Value", "go get github.com/monstercameron/GoWebFrameWerks"),
		content("sigil", "Sigil", "$ "),
		content("label", "Label", "Install command"),
		content("note", "Note", "Copied to the clipboard."),
		content("failureNote", "FailureNote", "The browser blocked the copy. Select the text and copy it yourself."),
		content("copyLabel", "CopyLabel", ""),
		content("copiedLabel", "CopiedLabel", ""),
		toggle("noSigil", "NoSigil", false),
		toggle("wrap", "Wrap", false),
		choose("width", "Width", "install", "install", "full"),
	}
	return widgetLab("input", "copyfield", "CopyField", events(params, "OnCopy"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.CopyFieldOpts{Common: demo(l), Value: l.s("value"), ValueFn: rx.Const(l.s("value")), Sigil: l.s("sigil"), Label: l.text("label"), Note: l.text("note"), FailureNote: l.text("failureNote"), NoSigil: l.b("noSigil"), Wrap: l.b("wrap"), Width: map[string]widgets.CopyWidth{"full": widgets.CopyWidthFull}[l.s("width")]}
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
			g.plain("sigil", "Sigil")
			g.add("Label", "kit.Lit("+strconv.Quote(l.s("label"))+")")
			g.str("copyLabel", "CopyLabel")
			g.str("copiedLabel", "CopiedLabel")
			g.yes("noSigil", "NoSigil")
			g.add("ValueFn", "rx.Const("+strconv.Quote(l.s("value"))+") // overrides Value")
			g.str("note", "Note")
			g.str("failureNote", "FailureNote")
			g.yes("wrap", "Wrap")
			g.from("width", "Width", map[string]string{"full": "widgets.CopyWidthFull"})
			g.on("OnCopy", "func(ok bool) { /* false when the browser blocked the copy */ }")
			return g.call("CopyField", "CopyFieldOpts")
		})
}

const sampleGo = "func main() {\n\tapp.Mount(ctx, view)\n\t// a long line shows how the block scrolls or wraps when it has to: widgets.CodeBlock(ctx, widgets.CodeBlockOpts{})\n}\n"

// codeTokenizeLiteral is the Tokenize value the lab writes out: a function with
// the hook's signature that plugs in a real lexer. This one splits lines only.
const codeTokenizeLiteral = `func(lang, src string) [][]widgets.CodeToken {
		// Replace the body with a lexer, such as chroma run on the server.
		var lines [][]widgets.CodeToken
		for _, line := range strings.Split(src, "\n") {
			lines = append(lines, []widgets.CodeToken{{Text: line}})
		}
		return lines
	}`

func codeBlockLab() *lab {
	params := []*param{
		content("code", "Code", "func main() {\n\tapp.Mount(ctx, view)\n}"),
		content("language", "Language", "go"),
		content("title", "Title", ""),
		content("label", "Label", "Example"),
		toggle("noCopy", "NoCopy", false),
		toggle("wrap", "Wrap", false),
		toggle("tall", "Tall", false),
		toggle("lineNumbers", "LineNumbers", false),
		choose("startLine", "StartLine", "1", "1", "10"),
		toggle("highlight", "HighlightLines", false),
		toggle("marked", "Marked", false),
		toggle("lines", "Lines", false),
		toggle("tokenize", "Tokenize", false),
		choose("heightLimit", "HeightLimit", "default", "default", "code", "tall"),
		flagParam("long", "Long sample", false, true).in("states"),
	}
	return widgetLab("data", "codeblock", "CodeBlock", events(params, "OnCopy"),
		func(ctx context.Context, l *lab) h.Node {
			code := l.s("code")
			if l.b("long") {
				code = sampleGo
			}
			height := widgets.CodeHeightDefault
			if l.s("heightLimit") == "code" {
				height = widgets.CodeHeightCode
			}
			if l.s("heightLimit") == "tall" {
				height = widgets.CodeHeightTall
			}
			ranges := []widgets.LineRange(nil)
			if l.b("highlight") {
				ranges = []widgets.LineRange{{Start: 2, End: 3}}
			}
			o := widgets.CodeBlockOpts{Common: demo(l), Code: code, Language: l.s("language"), Title: l.text("title"), Label: l.text("label"), NoCopy: l.b("noCopy"), Wrap: l.b("wrap"), Tall: l.b("tall"), LineNumbers: l.b("lineNumbers"), StartLine: l.num("startLine"), HighlightLines: ranges, HeightLimit: height}
			if l.b("marked") {
				o.Marked = []int{2, 3}
			}
			if l.b("lines") {
				o.Lines = demoTokenize(l.s("language"), code)
			}
			if l.b("tokenize") {
				o.Tokenize = demoTokenize
			}
			if l.b("onCopy") {
				o.OnCopy = l.logBool("OnCopy")
			}
			return wide(widgets.CodeBlock(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			code := l.s("code")
			if l.b("long") {
				code = sampleGo
			}
			g.str("title", "Title")
			g.add("Label", "kit.Lit("+strconv.Quote(l.s("label"))+")")
			g.yes("noCopy", "NoCopy")
			g.yes("wrap", "Wrap")
			g.yes("tall", "Tall")
			g.yes("lineNumbers", "LineNumbers")
			if g.val("startLine") != "1" {
				g.add("StartLine", strconv.Itoa(l.num("startLine")))
			}
			if g.has("highlight") {
				g.add("HighlightLines", "[]widgets.LineRange{{Start: 2, End: 3}}")
			}
			if g.has("marked") {
				g.add("Marked", "[]int{2, 3}")
			}
			if g.has("lines") {
				g.add("Lines", tokenLiteral(demoTokenize(l.s("language"), code)))
			} else {
				g.add("Code", strconv.Quote(code))
			}
			g.add("Language", strconv.Quote(l.s("language")))
			if g.has("tokenize") {
				g.add("Tokenize", codeTokenizeLiteral)
			}
			g.from("heightLimit", "HeightLimit", map[string]string{"code": "widgets.CodeHeightCode", "tall": "widgets.CodeHeightTall"})
			g.on("OnCopy", "func(ok bool) { /* false when the browser blocked the copy */ }")
			return g.call("CodeBlock", "CodeBlockOpts")
		})
}

func heroLab() *lab {
	params := []*param{
		content("title", "Title", "Build the interface in Go"),
		content("lead", "Lead", "Typed widgets, tokens and one small Wasm bundle."),
		content("copy", "Copy", "Every control follows the design tokens and every colour mode."),
		choose("headingLevel", "HeadingLevel", "2", "1", "2"),
		toggle("controls", "Controls", true),
		toggle("visual", "Visual", true),
		choose("layout", "Layout", "automatic", "automatic", "visual-start", "visual-end", "stacked"),
		choose("narrowOrder", "NarrowOrder", "visual-first", "visual-first", "controls-first"),
		choose("copyGap", "CopyGap", "default", "default", "none", "sm", "md", "lg"),
		choose("titleMeasure", "TitleMeasure", "hero", "hero", "title"),
	}
	return widgetLab("layout", "hero", "Hero", events(params),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.HeroOpts{Common: demo(l), Title: l.text("title"), Lead: l.text("lead"), HeadingLevel: l.num("headingLevel")}
			o.Layout = map[string]widgets.HeroLayout{"visual-start": widgets.HeroVisualStart, "visual-end": widgets.HeroVisualEnd, "stacked": widgets.HeroStacked}[l.s("layout")]
			if l.s("narrowOrder") == "controls-first" {
				o.NarrowOrder = widgets.ControlsBeforeVisual
			}
			if l.s("copyGap") != "default" {
				g := gapFromLab(l.s("copyGap"))
				o.CopyGap = &g
			}
			if l.s("titleMeasure") == "title" {
				o.TitleMeasure = widgets.TitleMeasureTitle
			}
			if l.s("copy") != "" {
				o.Copy = func(ctx context.Context) h.Node { return h.P(ds.Soft, l.text("copy").Node(ctx)) }
			}
			if l.b("controls") {
				o.Controls = func(ctx context.Context) h.Node {
					return h.Div(ds.RowWrap, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-hero-go"}, Label: kit.Lit("Get started")}),
						kit.Link(ctx, kit.LinkOpts{Common: kit.Common{ID: "demo-hero-link"}, Label: kit.Lit("Read the docs"), Href: "#lab-hero", Standalone: true}))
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
			g.number("headingLevel", "HeadingLevel", "1")
			if g.val("copy") != "" {
				g.add("Copy", "func(ctx context.Context) h.Node { return h.P(h.T("+strconv.Quote(g.val("copy"))+")) }")
			}
			if g.has("controls") {
				g.add("Controls", "func(ctx context.Context) h.Node { return buttons(ctx) }")
			}
			if g.has("visual") {
				g.add("Visual", "func(ctx context.Context) h.Node { return picture(ctx) }")
			}
			if g.val("layout") != "automatic" {
				g.add("Layout", map[string]string{"visual-start": "widgets.HeroVisualStart", "visual-end": "widgets.HeroVisualEnd", "stacked": "widgets.HeroStacked"}[g.val("layout")])
			}
			if g.val("narrowOrder") == "controls-first" {
				g.add("NarrowOrder", "widgets.ControlsBeforeVisual")
			}
			if g.val("copyGap") != "default" {
				g.add("CopyGap", "&[]widgets.Gap{"+layoutIssueGapCode[g.val("copyGap")]+"}[0]")
			}
			if g.val("titleMeasure") == "title" {
				g.add("TitleMeasure", "widgets.TitleMeasureTitle")
			}
			return g.call("Hero", "HeroOpts")
		})
}

func pageHeaderLab() *lab {
	params := []*param{
		content("title", "Title", "Widgets"),
		content("lead", "Lead", "Whole pieces of an interface."),
		content("eyebrow", "Eyebrow", "GoWebFrame Widgets"),
		choose("headingLevel", "HeadingLevel", "3", "1", "2", "3", "4", "5", "6"),
		toggle("trailing", "Trailing", true),
		choose("actionPlacement", "ActionPlacement", "below-lead", "below-lead", "beside-title"),
		choose("density", "Density", "regular", "regular", "compact"),
		toggle("actions", "Actions", true),
	}
	return widgetLab("layout", "pageheader", "PageHeader", events(params, "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.PageHeaderOpts{Common: demo(l), Title: l.text("title"), Lead: l.text("lead"), Eyebrow: l.text("eyebrow"), HeadingLevel: l.num("headingLevel")}
			if l.s("actionPlacement") == "beside-title" {
				o.ActionPlacement = widgets.ActionsBesideTitle
			}
			if l.s("density") == "compact" {
				o.Density = widgets.HeaderCompact
			}
			if l.b("actions") {
				o.Actions = []widgets.Action{{ID: "export", Label: kit.Lit("Export"), Variant: kit.Secondary}, {ID: "share", Label: kit.Lit("Share"), Variant: kit.Ghost}}
				if l.b("onAction") {
					o.OnAction = l.logValue("OnAction")
				}
			}
			if l.b("trailing") {
				o.Trailing = func(ctx context.Context) h.Node {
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
			g.number("headingLevel", "HeadingLevel", "1")
			if g.has("trailing") {
				g.add("Trailing", "func(ctx context.Context) h.Node { return buttons(ctx) }")
			}
			if g.val("actionPlacement") == "beside-title" {
				g.add("ActionPlacement", "widgets.ActionsBesideTitle")
			}
			if g.val("density") == "compact" {
				g.add("Density", "widgets.HeaderCompact")
			}
			if g.has("actions") {
				g.add("Actions", `[]widgets.Action{{ID: "export", Label: kit.Lit("Export"), Variant: kit.Secondary}, {ID: "share", Label: kit.Lit("Share"), Variant: kit.Ghost}}`)
				g.on("OnAction", "func(id string) { /* a command ran */ }")
			}
			return g.call("PageHeader", "PageHeaderOpts")
		})
}

func specSectionLab() *lab {
	params := []*param{
		content("title", "Title", "Install"),
		content("note", "Note", "One line, and you are running."),
		choose("headingLevel", "HeadingLevel", "2", "2", "3", "4", "5", "6"),
		toggle("full", "Full", false),
		toggle("plain", "Plain", false),
		choose("headingWidth", "HeadingWidth", "spec", "spec", "equal", "compact"),
		choose("ruleStyle", "RuleStyle", "default", "default", "subtle", "strong", "none"),
		choose("topPadding", "TopPadding", "default", "default", "none", "sm", "md", "lg"),
		toggle("headerActions", "HeaderActions", true),
	}
	return widgetLab("layout", "specsection", "SpecSection", events(params, "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.SpecSectionOpts{Common: demo(l), Title: l.text("title"), Note: l.text("note"), HeadingLevel: l.num("headingLevel"), Full: l.b("full"), Plain: l.b("plain"),
				Body: func(ctx context.Context) h.Node {
					return widgets.CopyField(ctx, widgets.CopyFieldOpts{Common: kit.Common{ID: "demo-spec-copy"}, Value: "go get example.com/x", Label: kit.Lit("Install")})
				}}
			o.HeadingWidth = map[string]widgets.HeadingWidth{"equal": widgets.HeadingWidthEqual, "compact": widgets.HeadingWidthCompact}[l.s("headingWidth")]
			o.RuleStyle = map[string]widgets.RuleStyle{"subtle": widgets.RuleSubtle, "strong": widgets.RuleStrong, "none": widgets.RuleStyle("none")}[l.s("ruleStyle")]
			if l.s("topPadding") != "default" {
				p := map[string]widgets.Padding{"none": widgets.PaddingNone, "sm": widgets.PaddingSm, "md": widgets.PaddingMd, "lg": widgets.PaddingLg}[l.s("topPadding")]
				o.TopPadding = &p
			}
			if l.b("headerActions") {
				o.HeaderActions = []widgets.Action{{ID: "copy", Label: kit.Lit("Copy install command"), Variant: kit.Secondary}, {ID: "docs", Label: kit.Lit("Read guide"), Variant: kit.Ghost}}
				if l.b("onAction") {
					o.OnAction = l.logValue("OnAction")
				}
			}
			return wide(widgets.SpecSection(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("title", "Title")
			g.str("note", "Note")
			g.number("headingLevel", "HeadingLevel", "2")
			g.yes("full", "Full")
			g.yes("plain", "Plain")
			if g.val("headingWidth") != "spec" {
				g.add("HeadingWidth", "widgets.HeadingWidth"+strings.Title(g.val("headingWidth")))
			}
			if g.val("ruleStyle") != "default" {
				rule := map[string]string{"subtle": "widgets.RuleSubtle", "strong": "widgets.RuleStrong", "none": `widgets.RuleStyle("none")`}[g.val("ruleStyle")]
				g.add("RuleStyle", rule)
			}
			if g.val("topPadding") != "default" {
				padding := map[string]string{"none": "widgets.PaddingNone", "sm": "widgets.PaddingSm", "md": "widgets.PaddingMd", "lg": "widgets.PaddingLg"}[g.val("topPadding")]
				g.add("TopPadding", "&[]widgets.Padding{"+padding+"}[0]")
			}
			if g.has("headerActions") {
				g.add("HeaderActions", `[]widgets.Action{{ID: "copy", Label: kit.Lit("Copy install command"), Variant: kit.Secondary}}`)
				g.on("OnAction", "func(id string) { /* a command ran */ }")
			}
			g.add("Body", "func(ctx context.Context) h.Node { return content(ctx) }")
			return g.call("SpecSection", "SpecSectionOpts")
		})
}

// fieldsOf splits a typed list of words.
func fieldsOf(s string) []string { return strings.Fields(s) }
