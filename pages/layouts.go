package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

var layoutGaps = map[string]widgets.Gap{"none": widgets.GapNone, "xs": widgets.GapXS, "sm": widgets.GapSM, "md": widgets.GapMD, "lg": widgets.GapLG, "xl": widgets.GapXL, "links": widgets.GapLinks}
var layoutGapCode = map[string]string{"none": "widgets.GapNone", "xs": "widgets.GapXS", "sm": "widgets.GapSM", "lg": "widgets.GapLG", "xl": "widgets.GapXL", "links": "widgets.GapLinks"}

var (
	layoutTools = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: start; gap: var(--fw-space-md) var(--fw-space-xl); border-top: var(--fw-line-rule); padding-block: var(--fw-space-md)"))
	}}
	layoutStage = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("background: var(--fw-surface); padding: var(--fw-space-md); border: var(--fw-line-subtle); min-width: 0; overflow-wrap: anywhere"))
	}}
	layoutFrame = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin-inline: auto; min-width: 0"), css.AttrSel(`[data-width="narrow"]`, css.Decls("max-width: var(--fw-size-panel)")), css.AttrSel(`[data-width="medium"]`, css.Decls("max-width: var(--fw-size-measure)")))
	}}
)

func layoutPicker(ctx context.Context, name string, value *rx.Signal[string], choices ...string) h.Node {
	options := make([]kit.Option, len(choices))
	for i, key := range choices {
		options[i] = kit.Option{Label: kit.Msg("layout." + key), Value: key, Attrs: []h.Item{h.ID("layout-" + name + "-" + key)}}
	}
	label := kit.Msg("layout." + name)
	return h.Div(sideBlock.Sheet(), h.P(sideNote.Sheet(), label.Node(ctx)), kit.Segmented(ctx, kit.SegmentedOpts{Label: label, Value: value, Options: options, Wrap: true}))
}

// LayoutsPage previews responsive content recipes at different container widths.
// Width is a preview setting. The copied code works in the caller's own container.
func LayoutsPage(ctx context.Context) h.Node {
	pattern, gap, width := rx.New("dashboard"), rx.New("md"), rx.New("wide")
	locale := i18n.Locale(ctx)
	fields := map[string]*rx.Signal[string]{}
	chips := map[string]*rx.Signal[bool]{}
	for _, key := range []string{"operator", "station", "notes"} {
		fields[key] = rx.New("")
	}
	for _, key := range []string{"temperature", "pressure", "humidity", "voltage", "speed", "flow"} {
		chips[key] = rx.New(key == "temperature")
	}
	// Keep edits across recipe rebuilds and resize the frame without remounting it.
	type selection struct{ pattern, gap, locale string }
	preview := h.ForSlice(func(t *rx.Track) []selection { return []selection{{pattern.Get(t), gap.Get(t), locale(t)}} },
		func(s selection) string { return s.pattern + "-" + s.gap + "-" + s.locale }, func(a, b selection) bool { return a == b },
		func(ctx context.Context, row rx.Read[selection], _ rx.Read[int]) h.Node {
			s := row.Get(rx.Untracked())
			r := layoutRecipeFor(s.pattern)
			if s.pattern == "landing" {
				r.landing = newLandingRecipe(ctx)
			}
			for i := range r.blocks {
				b := &r.blocks[i]
				b.label = kit.Msg("layout." + b.key).Resolve(ctx)
				if r.wrap {
					b.chip = chips[b.key]
				} else if s.pattern == "form" {
					b.field = fields[b.key]
				}
			}
			return h.Div(ds.ColStack,
				h.Div(sideBlock.Sheet(), h.H2(sideTitle.Sheet(), kit.Msg("layout."+s.pattern).Node(ctx)),
					h.P(sideNote.Sheet(), h.Aria("live", "polite"), kit.Msg("layout."+s.pattern+".help").Node(ctx))),
				h.Div(layoutStage.Sheet(), h.Div(layoutFrame.Sheet(), h.ID("layout-preview"), h.BindAttr("data-width", width.Get), r.render(ctx, s.gap))),
				h.H2(sideTitle.Sheet(), kit.Msg("lab.code").Node(ctx)),
				widgets.CodeBlock(ctx, widgets.CodeBlockOpts{Common: kit.Common{ID: "layout-code"}, Code: r.code(s.gap), Language: "go", Tall: true}))
		})
	return h.Main(ctlPage.Sheet(),
		h.Header(headWrap.Sheet(), h.P(headKick.Sheet(), kit.Msg("layout.kicker").Node(ctx)),
			h.H1(headTitle.Sheet(), kit.Msg("layout.title").Node(ctx)), h.P(headLead.Sheet(), kit.Msg("layout.lead").Node(ctx))),
		h.Div(layoutTools.Sheet(),
			layoutPicker(ctx, "pattern", pattern, "dashboard", "cards", "form", "sidebar", "filters", "landing"),
			layoutPicker(ctx, "gap", gap, "sm", "md", "lg"),
			layoutPicker(ctx, "width", width, "narrow", "medium", "wide")),
		preview)
}

type layoutRecipe struct {
	landing *landingRecipe
	columns int
	wrap    bool
	blocks  []layoutBlock
}

type layoutBlock struct {
	key, label, value string
	span              int
	full, spark       bool
	fullBelow         bool // a whole row until every column fits
	field             *rx.Signal[string]
	chip              *rx.Signal[bool]
}

func layoutRecipeFor(pattern string) layoutRecipe {
	readings := []layoutBlock{
		{key: "temperature", value: "21.4 °C"}, {key: "pressure", value: "101.3 kPa"}, {key: "humidity", value: "46 %"},
		{key: "voltage", value: "24.1 V"}, {key: "speed", value: "1,480 rpm"}, {key: "flow", value: "8.2 L/min"},
	}
	switch pattern {
	case "cards":
		return layoutRecipe{blocks: readings}
	case "form":
		return layoutRecipe{columns: 2, blocks: []layoutBlock{{key: "operator"}, {key: "station"}, {key: "notes", full: true}}}
	case "sidebar":
		return layoutRecipe{columns: 4, blocks: []layoutBlock{{key: "station", value: "A-12", fullBelow: true}, {key: "trend", span: 3, spark: true}}}
	case "filters":
		return layoutRecipe{wrap: true, blocks: readings}
	default:
		return layoutRecipe{columns: 4, blocks: []layoutBlock{{key: "trend", span: 2, spark: true}, readings[1], readings[2], readings[3], readings[4], {key: "flow", value: readings[5].value, span: 2}}}
	}
}

func (r layoutRecipe) render(ctx context.Context, gap string) h.Node {
	if r.landing != nil {
		return r.landing.render(ctx, gap)
	}
	if r.wrap {
		o := widgets.StackOpts{Gap: layoutGaps[gap], Row: true, Wrap: true}
		for _, b := range r.blocks {
			o.Items = append(o.Items, b.render)
		}
		return widgets.Stack(ctx, o)
	}
	o := widgets.GridOpts{Columns: r.columns, Gap: layoutGaps[gap]}
	for _, b := range r.blocks {
		o.Items = append(o.Items, widgets.GridItem{Span: b.span, Full: b.full, FullBelow: b.fullBelow, Body: b.render})
	}
	return widgets.Grid(ctx, o)
}

func (b layoutBlock) render(ctx context.Context) h.Node {
	label := kit.Lit(b.label)
	switch {
	case b.spark:
		return widgets.Card(ctx, widgets.CardOpts{Title: label, Body: func(ctx context.Context) h.Node {
			return charts.Sparkline(ctx, charts.SparklineOpts{Title: label, Area: true, Values: rx.Const(layoutReadings())})
		}})
	case b.chip != nil:
		return kit.Chip(ctx, kit.ChipOpts{Label: label, Selected: b.chip})
	case b.field != nil:
		return kit.TextField(ctx, kit.TextFieldOpts{Label: label, Value: b.field, Multiline: b.full})
	default:
		return widgets.Stat(ctx, widgets.StatOpts{Label: label, Value: kit.Lit(b.value)})
	}
}

func layoutReadings() []float64 { return []float64{18, 19, 18, 21, 20, 22, 21, 24, 23, 22, 21.4} }

func (b layoutBlock) code() string {
	label := quote(b.label)
	switch {
	case b.spark:
		vals := layoutReadings()
		numbers := make([]string, len(vals))
		for i, v := range vals {
			numbers[i] = strconv.FormatFloat(v, 'f', -1, 64)
		}
		return "widgets.Card(ctx, widgets.CardOpts{Title: " + label + ", Body: func(ctx context.Context) h.Node {\n" +
			"\t\t\t\treturn charts.Sparkline(ctx, charts.SparklineOpts{Title: " + label + ", Area: true,\n" +
			"\t\t\t\t\tValues: rx.Const([]float64{" + strings.Join(numbers, ", ") + "}),\n\t\t\t\t})\n\t\t\t}})"
	case b.chip != nil:
		return "kit.Chip(ctx, kit.ChipOpts{Label: " + label + ", Selected: rx.New(" + strconv.FormatBool(b.key == "temperature") + ")})"
	case b.field != nil:
		multi := ""
		if b.full {
			multi = ", Multiline: true"
		}
		return "kit.TextField(ctx, kit.TextFieldOpts{Label: " + label + ", Value: rx.New(\"\")" + multi + "})"
	default:
		return "widgets.Stat(ctx, widgets.StatOpts{Label: " + label + ", Value: " + quote(b.value) + "})"
	}
}

func (r layoutRecipe) code(gap string) string {
	if r.landing != nil {
		return r.landing.code(gap)
	}
	var out strings.Builder
	if r.wrap {
		out.WriteString("widgets.Stack(ctx, widgets.StackOpts{\n\tRow: true, Wrap: true,\n")
	} else {
		out.WriteString("widgets.Grid(ctx, widgets.GridOpts{\n")
		if r.columns > 0 {
			out.WriteString("\tColumns: " + strconv.Itoa(r.columns) + ",\n")
		}
	}
	if g := layoutGapCode[gap]; g != "" {
		out.WriteString("\tGap: " + g + ",\n")
	}
	if r.wrap {
		out.WriteString("\tItems: []func(context.Context) h.Node{\n")
	} else {
		out.WriteString("\tItems: []widgets.GridItem{\n")
	}
	for _, b := range r.blocks {
		out.WriteString("\t\t")
		if !r.wrap {
			out.WriteString("{")
			if b.full {
				out.WriteString("Full: true, ")
			} else if b.span > 1 {
				out.WriteString("Span: " + strconv.Itoa(b.span) + ", ")
			}
			if b.fullBelow {
				out.WriteString("FullBelow: true, ")
			}
			out.WriteString("Body: ")
		}
		out.WriteString("func(ctx context.Context) h.Node {\n\t\t\treturn " + b.code() + "\n\t\t}")
		if !r.wrap {
			out.WriteString("}")
		}
		out.WriteString(",\n")
	}
	out.WriteString("\t},\n})")
	return out.String()
}
