package pages

// Labs for the widgets that arrange a page and the blocks of content on it.

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

var fits = map[string]widgets.Fit{"site": widgets.FitSite, "reading": widgets.FitReading, "wide": widgets.FitWide, "full": widgets.FitFull}

var fitCode = map[string]string{"reading": "widgets.FitReading", "wide": "widgets.FitWide", "full": "widgets.FitFull"}

var layoutIssueGapCode = map[string]string{"none": "widgets.GapNone", "xs": "widgets.GapXS", "sm": "widgets.GapSM", "md": "widgets.GapMD", "lg": "widgets.GapLG", "xl": "widgets.GapXL", "links": "widgets.GapLinks"}

var tile = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("padding: var(--fw-space-sm); text-align: center; background: var(--fw-surface); border: var(--fw-border-width) solid var(--fw-border); border-radius: var(--fw-radius-md)"))
}}

// tiles are n small blocks to lay out.
func tiles(n int) []func(context.Context) h.Node {
	out := make([]func(context.Context) h.Node, n)
	for i := range out {
		label := strconv.Itoa(i + 1)
		out[i] = func(context.Context) h.Node { return h.Div(tile.Sheet(), h.T(label)) }
	}
	return out
}

func containerLab() *lab {
	params := []*param{
		choose("fit", "Fit", "site", "site", "reading", "wide", "full"),
		choose("tag", "Tag", "div", "div", "main", "section", "header", "footer", "nav"),
		choose("gutter", "Gutter", "site", "site", "none", "compact", "roomy"),
		choose("narrowGutter", "NarrowGutter", "default", "default", "none", "compact", "roomy"),
		choose("columnAlign", "ColumnAlign", "center", "start", "center", "end"),
	}
	return widgetLab("layout", "container", "Container", events(params),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.ContainerOpts{Common: demo(l), Fit: fits[l.s("fit")], Tag: l.s("tag"), Gutter: map[string]widgets.Gutter{"none": widgets.GutterNone, "compact": widgets.GutterCompact, "roomy": widgets.GutterRoomy}[l.s("gutter")],
				Body: func(ctx context.Context) h.Node { return h.Div(tile.Sheet(), h.T("Content in the column")) }}
			if l.s("narrowGutter") != "default" {
				g := widgets.Gutter(l.s("narrowGutter"))
				o.NarrowGutter = &g
			}
			if l.s("columnAlign") != "center" {
				a := widgets.Align(l.s("columnAlign"))
				o.ColumnAlign = &a
			}
			return wide(widgets.Container(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.from("fit", "Fit", fitCode)
			if v := g.val("tag"); v != "div" {
				g.add("Tag", strconv.Quote(v))
			}
			if v := g.val("gutter"); v != "site" {
				g.add("Gutter", "widgets.Gutter"+strings.Title(v))
			}
			if v := g.val("narrowGutter"); v != "default" {
				g.add("NarrowGutter", "&[]widgets.Gutter{widgets.Gutter"+strings.Title(v)+"}[0]")
			}
			if v := g.val("columnAlign"); v != "center" {
				g.add("ColumnAlign", "&[]widgets.Align{widgets.Align"+strings.Title(v)+"}[0]")
			}
			g.add("Body", "func(ctx context.Context) h.Node { return widgets.Container(ctx, widgets.ContainerOpts{Fit: widgets.FitFull, Gutter: widgets.GutterNone, Body: func(ctx context.Context) h.Node { return page(ctx) }}) }")
			return g.call("Container", "ContainerOpts")
		})
}

func gridLab() *lab {
	params := []*param{
		choose("count", "Items", "6", "2", "4", "6", "9"),
		choose("columns", "Columns", "3", "0", "1", "2", "3", "4"),
		choose("gap", "Gap", "md", "none", "xs", "sm", "md", "lg", "xl", "links"),
		choose("span", "Items[0].Span", "2", "1", "2", "3", "4"),
		toggle("full", "Items[last].Full", true),
		toggle("fullBelow", "Items[1].FullBelow", false),
	}
	return widgetLab("layout", "grid", "Grid", events(params),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.GridOpts{Common: demo(l), Columns: l.num("columns"), Gap: layoutGaps[l.s("gap")]}
			for i, body := range tiles(l.num("count")) {
				item := widgets.GridItem{Body: body, Full: i == l.num("count")-1 && l.b("full"), FullBelow: i == 1 && l.b("fullBelow")}
				if i == 0 {
					item.Span = l.num("span")
				}
				o.Items = append(o.Items, item)
			}
			return wide(widgets.Grid(ctx, o))
		}, func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.number("columns", "Columns", "0")
			g.from("gap", "Gap", layoutGapCode)
			count, _ := strconv.Atoi(g.val("count"))
			items := "[]widgets.GridItem{\n"
			for i := range count {
				items += "\t\t{"
				if i == 0 && g.val("span") != "1" {
					items += "Span: " + g.val("span") + ", "
				}
				if i == count-1 && g.has("full") {
					items += "Full: true, "
				}
				if i == 1 && g.has("fullBelow") {
					items += "FullBelow: true, "
				}
				items += "Body: func(context.Context) h.Node { return h.Div(h.T(" + strconv.Quote(strconv.Itoa(i+1)) + ")) }},\n"
			}
			g.add("Items", items+"\t}")
			return g.call("Grid", "GridOpts")
		})
}

func stackLab() *lab {
	params := []*param{
		choose("count", "Items", "6", "2", "4", "6", "9"),
		choose("gap", "Gap", "md", "none", "xs", "sm", "md", "lg", "xl", "links"),
		choose("direction", "Direction.Base", "default", "default", "row", "column"),
		choose("directionMD", "Direction.MD", "default", "default", "row", "column"),
		choose("directionLG", "Direction.LG", "default", "default", "row", "column"),
		choose("alignItems", "AlignItems", "default", "default", "start", "center", "end", "stretch"),
		choose("justifyContent", "JustifyContent", "default", "default", "start", "center", "end", "between", "around"),
		choose("rowGap", "RowGap", "default", "default", "none", "xs", "sm", "md", "lg", "xl", "links"),
		choose("columnGap", "ColumnGap", "default", "default", "none", "xs", "sm", "md", "lg", "xl", "links"),
		choose("columnsBase", "Responsive.Base", "0", "0", "1", "2", "3", "4"),
		choose("columnsMD", "Responsive.MD", "0", "0", "1", "2", "3", "4"),
		choose("columnsLG", "Responsive.LG", "0", "0", "1", "2", "3", "4"),
		choose("columns", "Columns", "0", "0", "1", "2", "3", "4"),
		toggle("row", "Row", false),
		toggle("wrap", "Wrap", false),
		toggle("between", "Between", false),
		toggle("fillNarrow", "FillNarrow", false),
		toggle("grid", "Grid", true),
	}

	return widgetLab("layout", "stack", "Stack", events(params),
		func(ctx context.Context, l *lab) h.Node {
			d := widgets.Direction{Base: widgets.FlowDirection(l.s("direction")), MD: widgets.FlowDirection(l.s("directionMD")), LG: widgets.FlowDirection(l.s("directionLG"))}
			o := widgets.StackOpts{Common: demo(l), Items: tiles(l.num("count")), Gap: layoutGaps[l.s("gap")], Columns: l.num("columns"), Row: l.b("row"), Wrap: l.b("wrap"), Between: l.b("between"), FillNarrow: l.b("fillNarrow"), Grid: l.b("grid"), Direction: d,
				AlignItems: widgets.AlignItems(l.s("alignItems")), JustifyContent: widgets.JustifyContent(l.s("justifyContent"))}
			o.Responsive = widgets.ResponsiveColumns{Base: l.num("columnsBase"), MD: l.num("columnsMD"), LG: l.num("columnsLG")}
			if l.s("rowGap") != "default" {
				g := layoutGaps[l.s("rowGap")]
				o.RowGap = &g
			}
			if l.s("columnGap") != "default" {
				g := layoutGaps[l.s("columnGap")]
				o.ColumnGap = &g
			}
			return wide(widgets.Stack(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.from("gap", "Gap", layoutGapCode)
			count, _ := strconv.Atoi(g.val("count"))
			builders := make([]string, count)
			for i := range count {
				builders[i] = "item" + strconv.Itoa(i+1)
			}
			g.add("Items", "[]func(context.Context) h.Node{"+strings.Join(builders, ", ")+"}")
			g.number("columns", "Columns", "0")
			g.yes("row", "Row")
			g.yes("wrap", "Wrap")
			g.yes("between", "Between")
			g.yes("fillNarrow", "FillNarrow")
			g.yes("grid", "Grid")
			if g.val("direction") != "default" || g.val("directionMD") != "default" || g.val("directionLG") != "default" {
				fields := []string{}
				for _, part := range []struct{ key, field string }{{"direction", "Base"}, {"directionMD", "MD"}, {"directionLG", "LG"}} {
					if g.val(part.key) != "default" {
						fields = append(fields, part.field+": widgets.Direction"+strings.Title(g.val(part.key)))
					}
				}
				g.add("Direction", "widgets.Direction{"+strings.Join(fields, ", ")+"}")
			}
			if g.val("alignItems") != "default" {
				g.add("AlignItems", "widgets.AlignItems"+strings.Title(g.val("alignItems")))
			}
			if g.val("justifyContent") != "default" {
				g.add("JustifyContent", "widgets.Justify"+strings.Title(g.val("justifyContent")))
			}
			if g.val("rowGap") != "default" {
				g.add("RowGap", "&[]widgets.Gap{"+layoutIssueGapCode[g.val("rowGap")]+"}[0]")
			}
			if g.val("columnGap") != "default" {
				g.add("ColumnGap", "&[]widgets.Gap{"+layoutIssueGapCode[g.val("columnGap")]+"}[0]")
			}
			if g.val("columnsBase") != "0" || g.val("columnsMD") != "0" || g.val("columnsLG") != "0" {
				g.add("Responsive", "widgets.ResponsiveColumns{Base: "+g.val("columnsBase")+", MD: "+g.val("columnsMD")+", LG: "+g.val("columnsLG")+"}")
			}
			return g.call("Stack", "StackOpts")
		})
}

func dividerLab() *lab {
	params := []*param{
		content("label", "Label", "or"),
		toggle("vertical", "Vertical", false),
		toggle("strong", "Strong", false),
		choose("ruleStyle", "RuleStyle", "default", "default", "subtle", "rule", "heavy", "dashed"),
		choose("labelAlign", "LabelAlign", "center", "start", "center", "end"),
		choose("labelGap", "LabelGap", "default", "default", "none", "xs", "sm", "md", "lg", "xl"),
		toggle("decorative", "Decorative", false),
	}
	return widgetLab("layout", "divider", "Divider", events(params),
		func(ctx context.Context, l *lab) h.Node {
			var label kit.Text
			if l.s("label") != "" {
				label = l.text("label")
			}
			o := widgets.DividerOpts{Common: demo(l), Label: label, Vertical: l.b("vertical"), Strong: l.b("strong"), Decorative: l.b("decorative")}
			if l.s("ruleStyle") != "default" {
				o.RuleStyle = widgets.RuleStyle(l.s("ruleStyle"))
			}
			if l.s("labelAlign") != "center" {
				a := widgets.Align(l.s("labelAlign"))
				o.LabelAlign = &a
			}
			if l.s("labelGap") != "default" {
				g := gapFromLab(l.s("labelGap"))
				o.LabelGap = &g
			}
			rule := widgets.Divider(ctx, o)
			if l.b("vertical") {
				return h.Div(ds.RowWrap, h.Span(h.T("Left")), rule, h.Span(h.T("Right")))
			}
			return wide(rule)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			if g.val("label") != "" {
				g.str("label", "Label")
			}
			g.yes("vertical", "Vertical")
			g.yes("strong", "Strong")
			if g.val("ruleStyle") != "default" {
				rule := map[string]string{"subtle": "widgets.RuleSubtle", "rule": "widgets.RuleDefault", "heavy": "widgets.RuleHeavy", "dashed": "widgets.RuleDashed"}[g.val("ruleStyle")]
				g.add("RuleStyle", rule)
			}
			if g.val("labelAlign") != "center" {
				g.add("LabelAlign", "&[]widgets.Align{widgets.Align"+strings.Title(g.val("labelAlign"))+"}[0]")
			}
			if g.val("labelGap") != "default" {
				g.add("LabelGap", "&[]widgets.Gap{"+layoutIssueGapCode[g.val("labelGap")]+"}[0]")
			}
			g.yes("decorative", "Decorative")
			return g.call("Divider", "DividerOpts")
		})
}

func cardLab() *lab {
	params := []*param{
		content("eyebrow", "Eyebrow", "Reading"),
		content("title", "Title", "Mean reading"),
		content("text", "Text", "The mean of today's readings, in millimetres."),
		content("icon", "Icon", "◎"),
		choose("headingLevel", "HeadingLevel", "3", "2", "3", "4"),
		toneParam("neutral"),
		content("href", "Href", ""),
		toggle("media", "Media", false),
		toggle("body", "Body", false),
		toggle("actions", "Actions", true),
		toggle("headerActions", "HeaderActions", false),
		toggle("flat", "Flat", false),
		toggle("horizontal", "Horizontal", false),
		choose("padding", "Padding", "default", "default", "none", "sm", "lg"),
		choose("mediaSide", "MediaSide", "start", "start", "end"),
		choose("mediaWidth", "MediaWidth", "card", "card", "compact"),
	}
	return widgetLab("layout", "card", "Card", events(params, "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			return widgets.Card(ctx, cardOpts(l, demo(l)))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("eyebrow", "Eyebrow")
			g.str("title", "Title")
			g.str("text", "Text")
			g.plain("icon", "Icon")
			g.number("headingLevel", "HeadingLevel", "3")
			g.from("tone", "Tone", toneCode)
			g.plain("href", "Href")
			if g.has("media") {
				g.add("Media", "func(ctx context.Context) h.Node { return picture(ctx) }")
			}
			if g.has("body") {
				g.add("Body", "func(ctx context.Context) h.Node { return details(ctx) }")
			}
			if g.has("actions") {
				g.add("Actions", "[]widgets.Action{{ID: \"open\", Label: kit.Lit(\"Open\"), Variant: kit.Secondary}}")
			}
			if g.has("headerActions") {
				g.add("HeaderActions", "[]widgets.Action{{ID: \"details\", Label: kit.Lit(\"Details\"), Variant: kit.Ghost}}")
			}
			g.yes("flat", "Flat")
			g.yes("horizontal", "Horizontal")
			if l.s("padding") != "default" {
				padding := map[string]string{"none": "widgets.PaddingNone", "sm": "widgets.PaddingSm", "lg": "widgets.PaddingLg"}[l.s("padding")]
				g.add("Padding", "func() *widgets.Padding { v := "+padding+"; return &v }()")
			}
			g.from("mediaSide", "MediaSide", map[string]string{"end": "widgets.MediaEnd"})
			g.from("mediaWidth", "MediaWidth", map[string]string{"compact": "widgets.MediaWidthCompact"})
			g.on("OnAction", "func(id string) { /* a button ran */ }")
			return g.call("Card", "CardOpts")
		})
}

// cardOpts builds the card the card lab and the grid lab show.
func cardOpts(l *lab, c kit.Common) widgets.CardOpts {
	o := widgets.CardOpts{Common: c, Eyebrow: l.text("eyebrow"), Title: l.text("title"), Text: l.text("text"), Icon: l.s("icon"), HeadingLevel: l.num("headingLevel"),
		Tone: tones[l.s("tone")], Href: l.s("href"), Flat: l.b("flat"), Horizontal: l.b("horizontal"), MediaSide: map[string]widgets.MediaSide{"start": widgets.MediaStart, "end": widgets.MediaEnd}[l.s("mediaSide")], MediaWidth: map[string]widgets.MediaWidth{"card": widgets.MediaWidthCard, "compact": widgets.MediaWidthCompact}[l.s("mediaWidth")]}
	if l.s("padding") != "default" {
		p := widgets.Padding(l.s("padding"))
		o.Padding = &p
	}
	if l.b("media") {
		o.Media = func(ctx context.Context) h.Node {
			return widgets.Skeleton(ctx, widgets.SkeletonOpts{Common: kit.Common{ID: "demo-card-media"}, Shape: widgets.SkeletonBlock})
		}
	}
	if l.b("body") {
		o.Body = func(ctx context.Context) h.Node {
			return widgets.Badge(ctx, widgets.BadgeOpts{Common: kit.Common{ID: "demo-card-badge", Size: kit.SizeSm}, Label: kit.Lit("In tolerance"), Tone: widgets.ToneSuccess})
		}
	}
	if l.b("actions") {
		o.Actions = []widgets.Action{{ID: "open", Label: kit.Lit("Open"), Variant: kit.Secondary}}
	}
	if l.b("headerActions") {
		o.HeaderActions = []widgets.Action{{ID: "details", Label: kit.Lit("Details"), Variant: kit.Ghost}}
	}
	if l.has("onAction") && l.b("onAction") {
		o.OnAction = l.logValue("OnAction")
	}
	return o
}

func featureGridLab() *lab {
	params := []*param{
		content("label", "Label", "Features"),
		choose("count", "Items", "4", "2", "3", "4", "6"),
		choose("columns", "Columns", "0", "0", "2", "3", "4"),
		choose("base", "ResponsiveColumns.Base", "0", "0", "1", "2", "3", "4"),
		choose("md", "ResponsiveColumns.MD", "0", "0", "1", "2", "3", "4"),
		choose("lg", "ResponsiveColumns.LG", "0", "0", "1", "2", "3", "4"),
		choose("gap", "Gap", "md", "md", "none", "xs", "sm", "lg", "xl", "links"),
		choose("headingLevel", "HeadingLevel", "3", "2", "3", "4"),
		toggle("ruled", "Ruled", false),
	}
	return widgetLab("layout", "featuregrid", "FeatureGrid", events(params),
		func(ctx context.Context, l *lab) h.Node {
			names := []string{"Typed", "Tokens", "Accessible", "Small", "Fast", "Themed"}
			items := make([]widgets.CardOpts, l.num("count"))
			for i := range items {
				items[i] = widgets.CardOpts{Common: kit.Common{ID: "demo-feature-" + strconv.Itoa(i)}, Icon: "◎", Title: kit.Lit(names[i]), Text: kit.Lit("A short line about this feature.")}
			}
			return wide(widgets.FeatureGrid(ctx, widgets.FeatureGridOpts{Common: demo(l), Label: l.text("label"), Items: items, Columns: l.num("columns"), Responsive: widgets.ResponsiveColumns{Base: l.num("base"), MD: l.num("md"), LG: l.num("lg")}, Gap: map[string]widgets.Gap{"md": widgets.GapMD, "none": widgets.GapNone, "xs": widgets.GapXS, "sm": widgets.GapSM, "lg": widgets.GapLG, "xl": widgets.GapXL, "links": widgets.GapLinks}[l.s("gap")], Ruled: l.b("ruled"), HeadingLevel: l.num("headingLevel")}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			names := []string{"Typed", "Tokens", "Accessible", "Small", "Fast", "Themed"}
			count := l.num("count")
			var code strings.Builder
			code.WriteString("[]widgets.CardOpts{\n")
			for _, name := range names[:count] {
				code.WriteString("\t\t{Icon: \"◎\", Title: kit.Lit(")
				code.WriteString(strconv.Quote(name))
				code.WriteString("), Text: kit.Lit(\"A short line.\")},\n")
			}
			code.WriteString("\t}")
			g.add("Items", code.String())
			g.number("columns", "Columns", "0")
			if l.num("base") > 0 || l.num("md") > 0 || l.num("lg") > 0 {
				g.add("Responsive", "widgets.ResponsiveColumns{Base: "+strconv.Itoa(l.num("base"))+", MD: "+strconv.Itoa(l.num("md"))+", LG: "+strconv.Itoa(l.num("lg"))+"}")
			}
			g.from("gap", "Gap", map[string]string{"none": "widgets.GapNone", "xs": "widgets.GapXS", "sm": "widgets.GapSM", "lg": "widgets.GapLG", "xl": "widgets.GapXL", "links": "widgets.GapLinks"})
			g.number("headingLevel", "HeadingLevel", "3")
			g.yes("ruled", "Ruled")
			return g.call("FeatureGrid", "FeatureGridOpts")
		})
}

func calloutLab() *lab {
	params := []*param{
		toneParam("info"),
		content("title", "Title", "Heads up"),
		content("text", "Text", "The gauge was last calibrated on 2 March."),
		content("icon", "Icon", ""),
		toggle("hideIcon", "HideIcon", false),
		choose("variant", "Variant", "accent", "accent", "tint", "quiet"),
		choose("padding", "Padding", "default", "default", "none", "sm", "md", "lg"),
		toggle("body", "Body", false),
		toggle("actions", "Actions", false),
	}
	return widgetLab("feedback", "callout", "Callout", events(params, "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.CalloutOpts{Common: demo(l), Tone: tones[l.s("tone")], Title: l.text("title"), Text: l.text("text"), Icon: l.s("icon"), HideIcon: l.b("hideIcon"), Variant: map[string]widgets.CalloutVariant{"accent": widgets.CalloutAccent, "tint": widgets.CalloutTint, "quiet": widgets.CalloutQuiet}[l.s("variant")]}
			if l.s("padding") != "default" {
				p := widgets.Padding(l.s("padding"))
				o.Padding = &p
			}
			if l.b("body") {
				o.Body = func(ctx context.Context) h.Node {
					return kit.Link(ctx, kit.LinkOpts{Common: kit.Common{ID: "demo-callout-link"}, Label: kit.Lit("See the log"), Href: "#lab-callout", Standalone: true})
				}
			}
			if l.b("actions") {
				o.Actions = []widgets.Action{{ID: "inspect", Label: kit.Lit("Inspect the reading"), Variant: kit.Secondary}, {ID: "dismiss", Label: kit.Lit("Dismiss note"), Variant: kit.Ghost}}
				if l.has("onAction") && l.b("onAction") {
					o.OnAction = l.logValue("OnAction")
				}
			}
			return wide(widgets.Callout(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.from("tone", "Tone", toneCode)
			g.str("title", "Title")
			g.str("text", "Text")
			g.plain("icon", "Icon")
			g.yes("hideIcon", "HideIcon")
			g.from("variant", "Variant", map[string]string{"tint": "widgets.CalloutTint", "quiet": "widgets.CalloutQuiet"})
			if l.s("padding") != "default" {
				p := map[string]string{"none": "widgets.PaddingNone", "sm": "widgets.PaddingSm", "md": "widgets.PaddingMd", "lg": "widgets.PaddingLg"}[l.s("padding")]
				g.add("Padding", "func() *widgets.Padding { v := "+p+"; return &v }()")
			}
			if g.has("body") {
				g.add("Body", "func(ctx context.Context) h.Node { return link(ctx) }")
			}
			if g.has("actions") {
				g.add("Actions", "[]widgets.Action{{ID: \"inspect\", Label: kit.Lit(\"Inspect the reading\"), Variant: kit.Secondary}, {ID: \"dismiss\", Label: kit.Lit(\"Dismiss note\"), Variant: kit.Ghost}}")
				g.on("OnAction", "func(id string) { /* an action ran */ }")
			}
			return g.call("Callout", "CalloutOpts")
		})
}

func bannerLab() *lab {
	params := []*param{
		toneParam("info"),
		content("text", "Text", "Version 1.7 is out."),
		content("linkLabel", "LinkLabel", "What is new"),
		content("linkHref", "LinkHref", "#lab-banner"),
		content("remember", "Remember", ""),
		toggle("dismissible", "Dismissible", true),
		toggle("sticky", "Sticky", false),
		choose("stickyOffset", "StickyOffset", "top", "top", "bar", "wrapped"),
		choose("align", "Align", "default", "default", "start", "center", "end"),
		toggle("wrapActions", "WrapActions", true),
	}
	return widgetLab("feedback", "banner", "Banner", events(params, "OnDismiss"),
		func(ctx context.Context, l *lab) h.Node {
			open := rx.New(true)
			align := map[string]widgets.Align{"start": widgets.AlignStart, "center": widgets.AlignCenter, "end": widgets.AlignEnd}[l.s("align")]
			o := widgets.BannerOpts{Common: demo(l), Tone: tones[l.s("tone")], Text: l.text("text"), LinkLabel: l.text("linkLabel"), LinkHref: l.s("linkHref"),
				Dismissible: l.b("dismissible"), Remember: l.s("remember"), Sticky: l.b("sticky"), Open: open,
				StickyOffset: map[string]widgets.StickyOffset{"top": widgets.StickyTop, "bar": widgets.StickyBelowBar, "wrapped": widgets.StickyBelowWrapped}[l.s("stickyOffset")], WrapActions: l.b("wrapActions")}
			if l.s("align") != "default" {
				o.Align = &align
			}
			if l.b("onDismiss") {
				o.OnDismiss = func() { l.logf("OnDismiss()") }
			}
			return wide(h.Div(widgets.Banner(ctx, o), kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-banner-reopen"}, Label: kit.Msg("wg.banner.reopen"), Variant: kit.Secondary, OnClick: func() { open.Set(true) }})))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.from("tone", "Tone", toneCode)
			g.str("text", "Text")
			g.str("linkLabel", "LinkLabel")
			g.plain("linkHref", "LinkHref")
			g.plain("remember", "Remember")
			g.yes("dismissible", "Dismissible")
			g.yes("sticky", "Sticky")
			g.from("stickyOffset", "StickyOffset", map[string]string{"bar": "widgets.StickyBelowBar", "wrapped": "widgets.StickyBelowWrapped"})
			if l.s("align") != "default" {
				align := map[string]string{"start": "widgets.AlignStart", "center": "widgets.AlignCenter", "end": "widgets.AlignEnd"}[l.s("align")]
				g.add("Align", "func() *widgets.Align { v := "+align+"; return &v }()")
			}
			g.yes("wrapActions", "WrapActions")
			g.add("Open", "rx.New(true) // keep the signal in a variable to reopen it later")
			g.on("OnDismiss", "func() { /* closed */ }")
			return g.call("Banner", "BannerOpts")
		})
}

func statGridLab() *lab {
	params := []*param{
		content("label", "Label", "Library"),
		choose("count", "Items", "4", "2", "3", "4", "8"),
		choose("columns", "Columns", "0", "0", "2", "3", "4"),
		toggle("strip", "Strip", false),
		toggle("lamp", "Kind and lamp", false),
		toggle("lit", "Lit getter", false),
		toggle("note", "Note", false),
		toggle("narrow", "NarrowColumns", false),
		choose("figureSize", "FigureSize", "default", "default", "compact", "large"),
		choose("cellPadding", "CellPadding", "default", "default", "compact", "roomy"),
	}
	return widgetLab("data", "statgrid", "StatGrid", events(params),
		func(ctx context.Context, l *lab) h.Node {
			all := []widgets.StatItem{
				{Label: kit.Lit("Controls"), Value: kit.Lit("17")}, {Label: kit.Lit("Widgets"), Value: kit.Lit("57")}, {Label: kit.Lit("Tokens"), Value: kit.Lit("210")},
				{Label: kit.Lit("Bundle"), Value: kit.Lit("412"), Unit: kit.Lit("KB")}, {Label: kit.Lit("Modes"), Value: kit.Lit("3")}, {Label: kit.Lit("Languages"), Value: kit.Lit("3")},
				{Label: kit.Lit("Charts"), Value: kit.Lit("12")}, {Label: kit.Lit("Tests"), Value: kit.Lit("900")}}
			items := slices.Clone(all[:l.num("count")])
			lit := rx.New(l.b("lit"))
			for i := range items {
				if l.b("lamp") {
					items[i].Kind, items[i].Lamp = kit.Lit("count"), true
					if l.b("lit") {
						items[i].Lit = lit.Get
					}
				}
				if l.b("note") {
					items[i].Note = kit.Lit("in this release")
				}
			}
			return wide(widgets.StatGrid(ctx, widgets.StatGridOpts{Common: demo(l), Label: l.text("label"), Items: items, Columns: l.num("columns"), Strip: l.b("strip"), NarrowColumns: l.b("narrow"), FigureSize: map[string]widgets.FigureSize{"default": widgets.FigureSizeDefault, "compact": widgets.FigureSizeCompact, "large": widgets.FigureSizeLarge}[l.s("figureSize")], CellPadding: map[string]widgets.CellPadding{"default": widgets.CellPaddingDefault, "compact": widgets.CellPaddingCompact, "roomy": widgets.CellPaddingRoomy}[l.s("cellPadding")]}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			extra := ""
			if g.has("lamp") {
				extra += `, Kind: kit.Lit("count"), Lamp: true`
				if g.has("lit") {
					extra += ", Lit: rx.New(true).Get"
				}
			}
			if g.has("note") {
				extra += `, Note: kit.Lit("in this release")`
			}
			all := []struct{ label, value, unit string }{{"Controls", "17", ""}, {"Widgets", "57", ""}, {"Tokens", "210", ""}, {"Bundle", "412", "KB"}, {"Modes", "3", ""}, {"Languages", "3", ""}, {"Charts", "12", ""}, {"Tests", "900", ""}}
			var code strings.Builder
			code.WriteString("[]widgets.StatItem{\n")
			for _, item := range all[:l.num("count")] {
				code.WriteString("\t\t{Label: kit.Lit(" + strconv.Quote(item.label) + "), Value: kit.Lit(" + strconv.Quote(item.value) + ")")
				if item.unit != "" {
					code.WriteString(", Unit: kit.Lit(" + strconv.Quote(item.unit) + ")")
				}
				code.WriteString(extra + "},\n")
			}
			code.WriteString("\t}")
			g.add("Items", code.String())
			g.number("columns", "Columns", "0")
			g.yes("strip", "Strip")
			g.yes("narrow", "NarrowColumns")
			g.from("figureSize", "FigureSize", map[string]string{"compact": "widgets.FigureSizeCompact", "large": "widgets.FigureSizeLarge"})
			g.from("cellPadding", "CellPadding", map[string]string{"compact": "widgets.CellPaddingCompact", "roomy": "widgets.CellPaddingRoomy"})
			return g.call("StatGrid", "StatGridOpts")
		})
}

func indexListLab() *lab {
	params := []*param{
		content("label", "Label", "Demos"),
		choose("count", "Items", "3", "2", "3", "4"),
		choose("numbering", "Numbering", "supplied", "supplied", "ordinal", "none"),
		choose("tagPlacement", "TagPlacement", "responsive", "responsive", "below", "hidden"),
		choose("rowPadding", "RowPadding", "default", "default", "compact"),
		choose("limit", "Limit", "0", "0", "2"),
	}
	return widgetLab("data", "indexlist", "IndexList", events(params, "OnToggle"),
		func(ctx context.Context, l *lab) h.Node {
			all := []widgets.IndexItem{
				{Number: kit.Lit("01"), Title: kit.Lit("Counter"), Text: kit.Lit("A signal written straight to the node that reads it."), Tags: []string{"rx", "h"}, Href: "#/demos/01"},
				{Number: kit.Lit("02"), Title: kit.Lit("Todo"), Text: kit.Lit("Keyed lists that move rows instead of rebuilding them."), Tags: []string{"rx", "h.For"}, Href: "#/demos/02"},
				{Number: kit.Lit("03"), Title: kit.Lit("Forms"), Text: kit.Lit("Typed validation with errors beside the field."), Tags: []string{"validate"}, Href: "#/demos/03"},
				{Number: kit.Lit("04"), Title: kit.Lit("Router"), Text: kit.Lit("Nested layouts, guards and loaders."), Tags: []string{"router"}, Href: "#/demos/04"}}
			o := widgets.IndexListOpts{Common: demo(l), Label: l.text("label"), Items: all[:l.num("count")], Numbering: widgets.Numbering(l.s("numbering")), TagPlacement: widgets.TagPlacement(l.s("tagPlacement")), Limit: l.num("limit")}
			if l.s("rowPadding") == "compact" {
				o.RowPadding = widgets.IndexPaddingCompact
			}
			if l.b("onToggle") {
				o.OnToggle = func(open bool) { l.logf("OnToggle(" + strconv.FormatBool(open) + ")") }
			}
			return wide(widgets.IndexList(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			entries := []string{
				`{Number: kit.Lit("01"), Title: kit.Lit("Counter"), Text: kit.Lit("A signal written to the node."), Tags: []string{"rx"}, Href: "#/demos/01"}`,
				`{Title: kit.Lit("An unnumbered entry with a longer translated title"), Text: kit.Lit("Tags follow the title when selected."), Tags: []string{"layout", "i18n"}, Href: "#/demos/02"}`,
				`{Number: kit.Lit("03"), Title: kit.Lit("Forms"), Text: kit.Lit("Typed validation and clear errors."), Tags: []string{"validate"}, Href: "#/demos/03"}`,
				`{Title: kit.Lit("Routing"), Text: kit.Lit("Layouts and guarded routes."), Tags: []string{"router"}, Href: "#/demos/04"}`,
			}
			g.add("Items", "[]widgets.IndexItem{\n\t\t"+strings.Join(entries[:l.num("count")], ",\n\t\t")+",\n\t}")
			g.from("numbering", "Numbering", map[string]string{"ordinal": "widgets.NumberOrdinal", "none": "widgets.NumberNone"})
			g.from("tagPlacement", "TagPlacement", map[string]string{"below": "widgets.TagsBelow", "hidden": "widgets.TagsHidden"})
			g.from("rowPadding", "RowPadding", map[string]string{"compact": "widgets.IndexPaddingCompact"})
			if n := l.num("limit"); n > 0 {
				g.add("Limit", strconv.Itoa(n))
			}
			g.on("OnToggle", "func(open bool) { /* the entries past Limit opened or closed */ }")
			return g.call("IndexList", "IndexListOpts")
		})
}

func carouselLab() *lab {
	params := []*param{
		content("label", "Label", "Gauges"),
		choose("count", "Slides", "3", "2", "3", "5"),
		choose("value", "Value", "0", "0", "1", "2", "3", "4"),
		choose("interval", "Interval", "default", "default", "short"),
		toggle("autoplay", "Autoplay", false),
		toggle("playing", "Playing", false),
		toggle("noLoop", "NoLoop", false),
		choose("slidePadding", "SlidePadding", "md", "none", "sm", "md", "lg"),
		choose("minHeight", "MinHeight", "default", "default", "tall"),
		toggle("noDots", "NoDots", false),
		toggle("noArrows", "NoArrows", false),
	}
	intervals := map[string]time.Duration{"short": ds.Duration("--fw-delay-feedback")}
	intervalCode := map[string]string{"short": `ds.Duration("--fw-delay-feedback")`}
	return widgetLab("layout", "carousel", "Carousel", events(params, "OnChange", "OnPlayingChange"),
		func(ctx context.Context, l *lab) h.Node {
			names := []string{"Dial A", "Dial B", "Caliper", "Micrometer", "Height gauge"}
			slides := make([]widgets.Slide, l.num("count"))
			for i := range slides {
				name := names[i]
				slides[i] = widgets.Slide{Label: kit.Lit(name), Body: func(ctx context.Context) h.Node {
					return h.Div(tile.Sheet(), h.T(name))
				}}
			}
			initial := min(l.num("value"), len(slides)-1)
			pad := map[string]widgets.Padding{"none": widgets.PaddingNone, "sm": widgets.PaddingSm, "lg": widgets.PaddingLg}[l.s("slidePadding")]
			height := widgets.SlideHeightDefault
			if l.s("minHeight") == "tall" {
				height = widgets.SlideHeightTall
			}
			o := widgets.CarouselOpts{Common: demo(l), Label: l.text("label"), Slides: slides, Value: rx.New(initial), Interval: intervals[l.s("interval")], Autoplay: l.b("autoplay") || l.b("playing"), Playing: rx.New(l.b("playing") || l.b("autoplay")),
				NoLoop: l.b("noLoop"), NoDots: l.b("noDots"), NoArrows: l.b("noArrows"), SlidePadding: pad, MinHeight: height}
			if l.b("onChange") {
				total := len(slides)
				o.OnChange = func(i int) { l.logf("OnChange(" + strconv.Itoa(i+1) + " of " + strconv.Itoa(total) + ")") }
			}
			if l.b("onPlayingChange") {
				o.OnPlayingChange = l.logBool("OnPlayingChange")
			}
			return wide(widgets.Carousel(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.add("Label", "kit.Lit("+strconv.Quote(l.s("label"))+")")
			n := max(2, min(l.num("count"), 5))
			labels := []string{"Dial A", "Dial B", "Caliper", "Micrometer", "Height gauge"}
			var slideCode strings.Builder
			slideCode.WriteString("[]widgets.Slide{\n")
			for i := 0; i < n; i++ {
				slideCode.WriteString("\t\t{Label: kit.Lit(\"" + labels[i] + "\"), Body: func(ctx context.Context) h.Node { return h.Div(h.T(\"" + labels[i] + "\")) }},\n")
			}
			slideCode.WriteString("\t}")
			g.add("Slides", slideCode.String())
			if g.val("value") != "0" {
				g.add("Value", "rx.New("+strconv.Itoa(min(l.num("value"), n-1))+")")
			}
			g.from("interval", "Interval", intervalCode)
			if g.has("autoplay") || g.has("playing") {
				g.add("Autoplay", "true")
			}
			if g.has("playing") {
				g.add("Playing", "rx.New(true)")
			}
			g.yes("noLoop", "NoLoop")
			g.from("slidePadding", "SlidePadding", map[string]string{"none": "widgets.PaddingNone", "sm": "widgets.PaddingSm", "lg": "widgets.PaddingLg"})
			g.from("minHeight", "MinHeight", map[string]string{"tall": "widgets.SlideHeightTall"})
			g.yes("noDots", "NoDots")
			g.yes("noArrows", "NoArrows")
			g.on("OnChange", "func(index int) { /* turned to a slide */ }")
			g.on("OnPlayingChange", "func(playing bool) { /* user preference changed */ }")
			return g.call("Carousel", "CarouselOpts")
		})
}
