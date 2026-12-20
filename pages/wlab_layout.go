package pages

// Labs for the widgets that arrange a page and the blocks of content on it.

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"slices"
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

var fits = map[string]widgets.Fit{"site": widgets.FitSite, "reading": widgets.FitReading, "wide": widgets.FitWide, "full": widgets.FitFull}

var fitCode = map[string]string{"reading": "widgets.FitReading", "wide": "widgets.FitWide", "full": "widgets.FitFull"}

var tile = ds.Lazy{Build: func() css.Sheet {
	return ds.SX("padding: var(--fw-space-sm); text-align: center; background: var(--fw-surface); border: var(--fw-border-width) solid var(--fw-border); border-radius: var(--fw-radius-md)")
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
	}
	return widgetLab("layout", "container", "Container", events(params),
		func(ctx context.Context, l *lab) h.Node {
			return wide(widgets.Container(ctx, widgets.ContainerOpts{Common: demo(l), Fit: fits[l.s("fit")], Tag: l.s("tag"),
				Body: func(ctx context.Context) h.Node { return h.Div(tile.Sheet(), h.T("Content in the column")) }}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.from("fit", "Fit", fitCode)
			if v := g.val("tag"); v != "div" {
				g.add("Tag", strconv.Quote(v))
			}
			g.add("Body", "func(ctx context.Context) h.Node { return page(ctx) }")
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
	}
	return widgetLab("layout", "grid", "Grid", events(params),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.GridOpts{Common: demo(l), Columns: l.num("columns"), Gap: layoutGaps[l.s("gap")]}
			for i, body := range tiles(l.num("count")) {
				item := widgets.GridItem{Body: body, Full: i == l.num("count")-1 && l.b("full")}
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
				items += "Body: func(context.Context) h.Node { return h.Div(h.T(" + strconv.Quote(strconv.Itoa(i+1)) + ")) }},\n"
			}
			g.add("Items", items+"\t}")
			return g.call("Grid", "GridOpts")
		})
}

func stackLab() *lab {
	params := []*param{
		choose("count", "Items", "6", "2", "4", "6", "9"),
		choose("gap", "Gap", "md", "none", "xs", "sm", "md", "lg", "xl"),
		choose("columns", "Columns", "0", "0", "2", "3", "4"),
		toggle("row", "Row", false),
		toggle("wrap", "Wrap", false),
		toggle("between", "Between", false),
		toggle("grid", "Grid", true),
	}

	return widgetLab("layout", "stack", "Stack", events(params),
		func(ctx context.Context, l *lab) h.Node {
			return wide(widgets.Stack(ctx, widgets.StackOpts{Common: demo(l), Items: tiles(l.num("count")), Gap: layoutGaps[l.s("gap")], Columns: l.num("columns"),
				Row: l.b("row"), Wrap: l.b("wrap"), Between: l.b("between"), Grid: l.b("grid")}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.add("Items", "[]func(context.Context) h.Node{first, second, third}")
			g.from("gap", "Gap", layoutGapCode)
			g.number("columns", "Columns", "0")
			g.yes("row", "Row")
			g.yes("wrap", "Wrap")
			g.yes("between", "Between")
			g.yes("grid", "Grid")
			return g.call("Stack", "StackOpts")
		})
}

func dividerLab() *lab {
	params := []*param{
		content("label", "Label", "or"),
		toggle("vertical", "Vertical", false),
		toggle("strong", "Strong", false),
	}
	return widgetLab("layout", "divider", "Divider", events(params),
		func(ctx context.Context, l *lab) h.Node {
			rule := widgets.Divider(ctx, widgets.DividerOpts{Common: demo(l), Label: l.text("label"), Vertical: l.b("vertical"), Strong: l.b("strong")})
			if l.b("vertical") {
				return h.Div(ds.RowWrap, h.Span(h.T("Left")), rule, h.Span(h.T("Right")))
			}
			return wide(rule)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.yes("vertical", "Vertical")
			g.yes("strong", "Strong")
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
		toggle("flat", "Flat", false),
		toggle("horizontal", "Horizontal", false),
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
			g.yes("flat", "Flat")
			g.yes("horizontal", "Horizontal")
			g.on("OnAction", "func(id string) { /* a button ran */ }")
			return g.call("Card", "CardOpts")
		})
}

// cardOpts builds the card the card lab and the grid lab show.
func cardOpts(l *lab, c kit.Common) widgets.CardOpts {
	o := widgets.CardOpts{Common: c, Eyebrow: l.text("eyebrow"), Title: l.text("title"), Text: l.text("text"), Icon: l.s("icon"), HeadingLevel: l.num("headingLevel"),
		Tone: tones[l.s("tone")], Href: l.s("href"), Flat: l.b("flat"), Horizontal: l.b("horizontal")}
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
			return wide(widgets.FeatureGrid(ctx, widgets.FeatureGridOpts{Common: demo(l), Label: l.text("label"), Items: items, Columns: l.num("columns"), Ruled: l.b("ruled"), HeadingLevel: l.num("headingLevel")}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Items", "[]widgets.CardOpts{\n\t\t{Icon: \"◎\", Title: kit.Lit(\"Typed\"), Text: kit.Lit(\"A short line.\")},\n\t\t{Icon: \"◎\", Title: kit.Lit(\"Tokens\"), Text: kit.Lit(\"A short line.\")},\n\t}")
			g.number("columns", "Columns", "0")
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
		toggle("body", "Body", false),
	}
	return widgetLab("feedback", "callout", "Callout", events(params),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.CalloutOpts{Common: demo(l), Tone: tones[l.s("tone")], Title: l.text("title"), Text: l.text("text"), Icon: l.s("icon")}
			if l.b("body") {
				o.Body = func(ctx context.Context) h.Node {
					return kit.Link(ctx, kit.LinkOpts{Common: kit.Common{ID: "demo-callout-link"}, Label: kit.Lit("See the log"), Href: "#lab-callout"})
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
			if g.has("body") {
				g.add("Body", "func(ctx context.Context) h.Node { return link(ctx) }")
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
	}
	return widgetLab("feedback", "banner", "Banner", events(params, "OnDismiss"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.BannerOpts{Common: demo(l), Tone: tones[l.s("tone")], Text: l.text("text"), LinkLabel: l.text("linkLabel"), LinkHref: l.s("linkHref"),
				Dismissible: l.b("dismissible"), Remember: l.s("remember"), Sticky: l.b("sticky")}
			if l.b("onDismiss") {
				o.OnDismiss = func() { l.logf("OnDismiss()") }
			}
			return wide(widgets.Banner(ctx, o))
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
		toggle("note", "Note", false),
	}
	return widgetLab("data", "statgrid", "StatGrid", events(params),
		func(ctx context.Context, l *lab) h.Node {
			all := []widgets.StatItem{
				{Label: kit.Lit("Controls"), Value: kit.Lit("17")}, {Label: kit.Lit("Widgets"), Value: kit.Lit("57")}, {Label: kit.Lit("Tokens"), Value: kit.Lit("210")},
				{Label: kit.Lit("Bundle"), Value: kit.Lit("412"), Unit: kit.Lit("KB")}, {Label: kit.Lit("Modes"), Value: kit.Lit("3")}, {Label: kit.Lit("Languages"), Value: kit.Lit("3")},
				{Label: kit.Lit("Charts"), Value: kit.Lit("12")}, {Label: kit.Lit("Tests"), Value: kit.Lit("900")}}
			items := slices.Clone(all[:l.num("count")])
			for i := range items {
				if l.b("lamp") {
					items[i].Kind, items[i].Lamp = kit.Lit("count"), true
				}
				if l.b("note") {
					items[i].Note = kit.Lit("in this release")
				}
			}
			return wide(widgets.StatGrid(ctx, widgets.StatGridOpts{Common: demo(l), Label: l.text("label"), Items: items, Columns: l.num("columns"), Strip: l.b("strip")}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			extra := ""
			if g.has("lamp") {
				extra += `, Kind: kit.Lit("count"), Lamp: true`
			}
			if g.has("note") {
				extra += `, Note: kit.Lit("in this release")`
			}
			g.add("Items", "[]widgets.StatItem{\n\t\t{Label: kit.Lit(\"Controls\"), Value: kit.Lit(\"17\")"+extra+"},\n\t\t{Label: kit.Lit(\"Bundle\"), Value: kit.Lit(\"412\"), Unit: kit.Lit(\"KB\")"+extra+"},\n\t}")
			g.number("columns", "Columns", "0")
			g.yes("strip", "Strip")
			return g.call("StatGrid", "StatGridOpts")
		})
}

func indexListLab() *lab {
	params := []*param{
		content("label", "Label", "Demos"),
		choose("count", "Items", "3", "2", "3", "4"),
	}
	return widgetLab("data", "indexlist", "IndexList", events(params),
		func(ctx context.Context, l *lab) h.Node {
			all := []widgets.IndexItem{
				{Number: kit.Lit("01"), Title: kit.Lit("Counter"), Text: kit.Lit("A signal written straight to the node that reads it."), Tags: []string{"rx", "h"}, Href: "#/demos/01"},
				{Number: kit.Lit("02"), Title: kit.Lit("Todo"), Text: kit.Lit("Keyed lists that move rows instead of rebuilding them."), Tags: []string{"rx", "h.For"}, Href: "#/demos/02"},
				{Number: kit.Lit("03"), Title: kit.Lit("Forms"), Text: kit.Lit("Typed validation with errors beside the field."), Tags: []string{"validate"}, Href: "#/demos/03"},
				{Number: kit.Lit("04"), Title: kit.Lit("Router"), Text: kit.Lit("Nested layouts, guards and loaders."), Tags: []string{"router"}, Href: "#/demos/04"}}
			return wide(widgets.IndexList(ctx, widgets.IndexListOpts{Common: demo(l), Label: l.text("label"), Items: all[:l.num("count")]}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Items", "[]widgets.IndexItem{\n\t\t{Number: kit.Lit(\"01\"), Title: kit.Lit(\"Counter\"), Text: kit.Lit(\"A signal written to the node.\"), Tags: []string{\"rx\"}, Href: \"#/demos/01\"},\n\t}")
			return g.call("IndexList", "IndexListOpts")
		})
}

func carouselLab() *lab {
	params := []*param{
		content("label", "Label", "Gauges"),
		choose("count", "Slides", "3", "2", "3", "5"),
		choose("interval", "Interval", "default", "default", "short"),
		toggle("autoplay", "Autoplay", false),
		toggle("noLoop", "NoLoop", false),
		toggle("noDots", "NoDots", false),
		toggle("noArrows", "NoArrows", false),
	}
	intervals := map[string]time.Duration{"short": ds.Duration("--fw-delay-feedback")}
	intervalCode := map[string]string{"short": `ds.Duration("--fw-delay-feedback")`}
	return widgetLab("layout", "carousel", "Carousel", events(params, "OnChange"),
		func(ctx context.Context, l *lab) h.Node {
			names := []string{"Dial A", "Dial B", "Caliper", "Micrometer", "Height gauge"}
			slides := make([]widgets.Slide, l.num("count"))
			for i := range slides {
				name := names[i]
				slides[i] = widgets.Slide{Label: kit.Lit(name), Body: func(ctx context.Context) h.Node {
					return h.Div(tile.Sheet(), h.T(name))
				}}
			}
			o := widgets.CarouselOpts{Common: demo(l), Label: l.text("label"), Slides: slides, Interval: intervals[l.s("interval")], Autoplay: l.b("autoplay"),
				NoLoop: l.b("noLoop"), NoDots: l.b("noDots"), NoArrows: l.b("noArrows")}
			if l.b("onChange") {
				o.OnChange = func(i int) { l.logf("OnChange(" + strconv.Itoa(i) + ")") }
			}
			return wide(widgets.Carousel(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Slides", "[]widgets.Slide{\n\t\t{Label: kit.Lit(\"Dial A\"), Body: dialA},\n\t\t{Label: kit.Lit(\"Dial B\"), Body: dialB},\n\t}")
			g.from("interval", "Interval", intervalCode)
			g.yes("autoplay", "Autoplay")
			g.yes("noLoop", "NoLoop")
			g.yes("noDots", "NoDots")
			g.yes("noArrows", "NoArrows")
			g.on("OnChange", "func(index int) { /* turned to a slide */ }")
			return g.call("Carousel", "CarouselOpts")
		})
}
