package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ---- Stat --------------------------------------------------------------------

// StatOpts parameterises Stat.
type StatOpts struct {
	kit.Common
	Label   kit.Text
	Value   kit.Text
	Unit    kit.Text
	Delta   rx.Getter[float64] // change since last time; nil shows none
	Note    kit.Text           // what the change is measured against
	UpIsBad bool               // a rise is shown as bad
	Icon    string
	Tone    Tone // a coloured edge
	Plain   bool // no box
}

var (
	statStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0; overflow-wrap: break-word; padding: var(--fw-space-md); font-size: var(--c-text); color: var(--fw-fg); background: var(--fw-surface); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)",
			append(toneRules(),
				ds.Attr(`[data-plain="true"]`, "padding: 0; background: transparent; border: none"),
				ds.Attr(`[data-edge="true"]`, "border-inline-start: var(--fw-border-width-accent) solid var(--w-tone)"))...)
	}}
	statValue = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-display); line-height: var(--fw-leading-display); font-variant-numeric: tabular-nums",
			css.Media(ds.BelowMD, ds.Decl("font-size: var(--fw-text-2xl)")...))
	}}
	statUnit  = ds.Lazy{Build: func() css.Sheet { return ds.SX("font-size: var(--fw-text-lg); color: var(--fw-muted)") }}
	statDelta = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("font-weight: var(--fw-weight-semibold)", motion(css.Transition("var(--fw-transition-color)")),
			ds.Attr(`[data-good="true"]`, "color: var(--fw-emerald)"), ds.Attr(`[data-good="false"]`, "color: var(--fw-rose)"))
	}}
)

// delta is a signed number with an arrow.
func delta(v float64) string {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	switch {
	case v > 0:
		return "\u2191 +" + s
	case v < 0:
		return "\u2193 " + s
	}
	return "= " + s
}

// Stat shows one number that matters, and how it has moved.
func Stat(ctx context.Context, o StatOpts) h.Node {
	if ds.Dev {
		var p []string
		if o.Label.Zero() || o.Value.Zero() {
			p = append(p, "set both Label and Value")
		}
		warn("Stat", o.Common, p)
	}
	id := o.ElementID(ctx, "stat")
	items := box(ctx, o.Common, id, statStyle.Sheet())
	items = append(items, h.Role("group"), h.Aria("labelledby", id+"-label"))
	if o.Plain {
		items = append(items, h.Attr("data-plain", "true"))
	}
	if o.Tone != ToneNeutral {
		items = append(items, o.Tone.attr(), h.Attr("data-edge", "true"))
	}
	label := []h.Item{rowWrap.Sheet(), subStyle.Sheet()}
	if o.Icon != "" {
		label = append(label, glyph(o.Icon))
	}
	items = append(items, h.Span(append(label, h.Span(h.ID(id+"-label"), o.Label.Node(ctx)))...),
		h.Span(h.Span(statValue.Sheet(), o.Value.Node(ctx)), h.T(" "), text(ctx, o.Unit, "span", statUnit.Sheet())))
	if o.Delta != nil || !o.Note.Zero() {
		line := []h.Item{rowWrap.Sheet(), subStyle.Sheet()}
		if o.Delta != nil {
			line = append(line, h.Span(statDelta.Sheet(), h.BindAttr("data-good", func(t *rx.Track) string {
				v := o.Delta(t)
				if v == 0 {
					return ""
				}
				return strconv.FormatBool((v > 0) != o.UpIsBad)
			}), h.Text(func(t *rx.Track) string { return delta(o.Delta(t)) })))
		}
		items = append(items, h.Span(append(line, text(ctx, o.Note, "span"))...))
	}
	items = append(items, hint(ctx, o.Common, id))
	return o.Themed(h.Div(items...), true)
}

// ---- Descriptions ------------------------------------------------------------

// Description is a term and its value.
type Description struct {
	Term  kit.Text
	Value kit.Text
}

// DescriptionsOpts parameterises Descriptions.
type DescriptionsOpts struct {
	kit.Common
	Items    []Description
	Columns  int  // 1 to 3 side by side; 1 when unset. Phones always use one
	Inline   bool // term beside its value instead of above
	Bordered bool
}

var (
	descStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: grid; grid-template-columns: repeat(var(--w-columns, 1), minmax(0, 1fr)); gap: var(--fw-space-sm) var(--fw-space-lg); min-width: 0; margin: 0; font-size: var(--c-text); color: var(--fw-fg); overflow-wrap: break-word",
			ds.Attr(`[data-columns="2"]`, "--w-columns: 2"), ds.Attr(`[data-columns="3"]`, "--w-columns: 3"),
			ds.Attr(`[data-bordered="true"]`, "padding: var(--fw-space-md); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)"),
			css.Media(ds.BelowMD, css.AttrSel(`[data-columns]`, ds.Decl("--w-columns: 1")...)))
	}}
	descPair = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0",
			ds.Attr(`[data-inline="true"]`, "flex-direction: row; justify-content: space-between; gap: var(--fw-space-md); border-bottom: var(--fw-line-subtle)"))
	}}
	descTerm  = ds.Lazy{Build: func() css.Sheet { return ds.SX("font-size: var(--fw-text-sm); color: var(--fw-muted)") }}
	descValue = ds.Lazy{Build: func() css.Sheet { return ds.SX("margin: 0; min-width: 0; font-weight: var(--fw-weight-medium)") }}
)

// Descriptions lists the facts about one thing.
func Descriptions(ctx context.Context, o DescriptionsOpts) h.Node {
	if ds.Dev {
		var p []string
		if len(o.Items) == 0 {
			p = append(p, "Items is empty")
		}
		if o.Columns > 3 {
			p = append(p, "Columns is at most 3")
		}
		warn("Descriptions", o.Common, p)
	}
	id := o.ElementID(ctx, "desc")
	items := box(ctx, o.Common, id, descStyle.Sheet())
	items = append(items, h.Attr("data-columns", strconv.Itoa(min(max(o.Columns, 1), 3))))
	if o.Bordered {
		items = append(items, h.Attr("data-bordered", "true"))
	}
	inline := strconv.FormatBool(o.Inline)
	for _, d := range o.Items {
		items = append(items, h.Div(descPair.Sheet(), h.Attr("data-inline", inline), h.Dt(descTerm.Sheet(), d.Term.Node(ctx)), h.Dd(descValue.Sheet(), d.Value.Node(ctx))))
	}
	return o.Themed(h.Div(colTight.Sheet(), h.Dl(items...), hint(ctx, o.Common, id)), true)
}

// ---- Timeline ----------------------------------------------------------------

// Moment is one entry of a Timeline.
type Moment struct {
	Time  kit.Text
	Title kit.Text
	Text  kit.Text
	Tone  Tone
}

// TimelineOpts parameterises Timeline.
type TimelineOpts struct {
	kit.Common
	Label   kit.Text
	Items   []Moment
	Compact bool
	Newest  bool // show the last item first
}

var (
	lineStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; flex-direction: column; min-width: 0; margin: 0; padding: 0; list-style: none; font-size: var(--c-text); color: var(--fw-fg); overflow-wrap: break-word")
	}}
	lineItem = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: grid; grid-template-columns: auto minmax(0, 1fr); column-gap: var(--fw-space-sm)", toneRules()...)
	}}
	lineRail = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column; align-items: center; gap: var(--fw-space-2xs); padding-top: var(--fw-space-2xs)")
	}}
	lineDot = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("flex: none; width: var(--fw-size-handle); height: var(--fw-size-handle); border-radius: var(--fw-radius-full); background: var(--w-tone)")
	}}
	lineStem = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("flex: 1; width: var(--fw-border-width); background: var(--fw-border)", ds.Attr(`[data-last="true"]`, "display: none"))
	}}
	lineBody = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column; min-width: 0; padding-bottom: var(--fw-space-md)", ds.Attr(`[data-compact="true"]`, "padding-bottom: var(--fw-space-xs)"))
	}}
)

// Timeline lists events in order.
func Timeline(ctx context.Context, o TimelineOpts) h.Node {
	if ds.Dev {
		var p []string
		if len(o.Items) == 0 {
			p = append(p, "Items is empty")
		}
		warn("Timeline", o.Common, p)
	}
	id := o.ElementID(ctx, "time")
	items := box(ctx, o.Common, id, lineStyle.Sheet())
	if !o.Label.Zero() && o.AriaLabel.Zero() {
		items = append(items, o.Label.Attr(ctx, "aria-label"))
	}
	compact := strconv.FormatBool(o.Compact)
	for n := range o.Items {
		m := o.Items[n]
		if o.Newest {
			m = o.Items[len(o.Items)-1-n]
		}
		items = append(items, h.Li(lineItem.Sheet(), m.Tone.attr(),
			h.Span(lineRail.Sheet(), h.Aria("hidden", "true"), h.Span(lineDot.Sheet()), h.Span(lineStem.Sheet(), h.Attr("data-last", strconv.FormatBool(n == len(o.Items)-1)))),
			h.Div(lineBody.Sheet(), h.Attr("data-compact", compact),
				text(ctx, m.Time, "span", descTerm.Sheet()), text(ctx, m.Title, "strong", ds.Strong), text(ctx, m.Text, "span", bodyStyle.Sheet()))))
	}
	return o.Themed(h.Div(colTight.Sheet(), h.Ol(items...), hint(ctx, o.Common, id)), true)
}
