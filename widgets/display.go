package widgets

import (
	"context"
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ---- Stat --------------------------------------------------------------------

// StatOpts parameterises Stat.
type StatOpts struct {
	kit.Common
	Label       kit.Text
	Value       kit.Text
	Unit        kit.Text
	Delta       rx.Getter[float64] // change since last time; nil shows none
	FormatDelta func(context.Context, float64) kit.Text
	ValueSize   StatValueSize
	Note        kit.Text // what the change is measured against
	UpIsBad     bool     // a rise is shown as bad
	Icon        string   // a glyph, drawn as text, such as "✓"; not an IconName
	Tone        Tone     // a coloured edge
	Plain       bool     // no box
}

// StatValueSize sets the display scale of a Stat value.
type StatValueSize string

// The value scales available to Stat.
const (
	StatValueDisplay StatValueSize = ""
	StatValueCompact StatValueSize = "compact"
	StatValueNormal  StatValueSize = "normal"
)

var (
	statStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0; overflow-wrap: break-word; padding: var(--fw-space-md); font-size: var(--c-text); color: var(--fw-fg); background: var(--fw-surface); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)"),
			append(toneRules(),
				css.AttrSel(`[data-plain="true"]`, css.Decls("padding: 0; background: transparent; border: none")),
				css.AttrSel(`[data-edge="true"]`, css.Decls("border-inline-start: var(--fw-border-width-accent) solid var(--w-tone)")))...)
	}}
	statValue = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-block; max-width: 100%; font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); font-size: var(--fw-text-display); line-height: var(--fw-leading-display); font-variant-numeric: tabular-nums"),
			css.AttrSel(`[data-value-size="compact"]`, css.Decls("font-size: var(--fw-text-lg); line-height: var(--fw-leading-display)")),
			css.AttrSel(`[data-value-size="normal"]`, css.Decls("font-size: var(--fw-text-2xl); line-height: var(--fw-leading-display)")),
			css.Media(ds.BelowMD, css.Decls("font-size: var(--fw-text-2xl)")))
	}}
	statUnit  = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("font-size: var(--fw-text-lg); color: var(--fw-muted)")) }}
	statDelta = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-weight: var(--fw-weight-semibold)"), motion(css.Transition("var(--fw-transition-color)")),
			css.AttrSel(`[data-good="true"]`, css.Decls("color: var(--fw-emerald)")), css.AttrSel(`[data-good="false"]`, css.Decls("color: var(--fw-rose)")))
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
		p = append(p, unknownValue("ValueSize", o.ValueSize, StatValueDisplay, StatValueCompact, StatValueNormal)...)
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
		h.Span(h.Span(append([]h.Item{statValue.Sheet()}, feedback.Change(o.Common, o.Value.Getter(ctx), "fade"), h.Attr("data-value-size", string(o.ValueSize)), o.Value.Node(ctx))...), h.T(" "), text(ctx, o.Unit, "span", statUnit.Sheet())))
	if o.Delta != nil || !o.Note.Zero() {
		line := []h.Item{rowWrap.Sheet(), subStyle.Sheet()}
		if o.Delta != nil {
			line = append(line, h.Span(statDelta.Sheet(), h.BindAttr("data-good", func(t *rx.Track) string {
				v := o.Delta(t)
				if v == 0 {
					return ""
				}
				return strconv.FormatBool((v > 0) != o.UpIsBad)
			}), h.Text(func(t *rx.Track) string {
				v := o.Delta(t)
				if o.FormatDelta != nil {
					return o.FormatDelta(ctx, v).Getter(ctx)(t)
				}
				return delta(v)
			})))
		}
		items = append(items, h.Span(append(line, text(ctx, o.Note, "span"))...))
	}
	items = append(items, hint(ctx, o.Common, id))
	return o.Themed(h.Div(items...), true)
}

// ---- Descriptions ------------------------------------------------------------

// Description is a term and its value.
type Description struct {
	Term    kit.Text
	Value   kit.Text
	Content func(context.Context) h.Node
	Span    int
}

// DescriptionsOpts parameterises Descriptions.
type DescriptionsOpts struct {
	kit.Common
	Items     []Description
	Columns   int  // 1 to 3 side by side; 1 when unset. Phones always use one
	Inline    bool // term beside its value instead of above
	Bordered  bool
	RowGap    *Gap
	ColumnGap *Gap
}

var (
	descStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: grid; grid-template-columns: repeat(var(--w-columns, 1), minmax(0, 1fr)); row-gap: var(--w-row-gap, var(--fw-space-sm)); column-gap: var(--w-column-gap, var(--fw-space-lg)); min-width: 0; margin: 0; font-size: var(--c-text); color: var(--fw-fg); overflow-wrap: break-word"),
			css.AttrSel(`[data-columns="2"]`, css.Decls("--w-columns: 2")), css.AttrSel(`[data-columns="3"]`, css.Decls("--w-columns: 3")),
			css.AttrSel(`[data-row-gap="none"]`, css.Decls("--w-row-gap: 0")), css.AttrSel(`[data-row-gap="xs"]`, css.Decls("--w-row-gap: var(--fw-space-xs)")), css.AttrSel(`[data-row-gap="sm"]`, css.Decls("--w-row-gap: var(--fw-space-sm)")),
			css.AttrSel(`[data-row-gap="md"]`, css.Decls("--w-row-gap: var(--fw-space-md)")), css.AttrSel(`[data-row-gap="lg"]`, css.Decls("--w-row-gap: var(--fw-space-lg)")), css.AttrSel(`[data-row-gap="xl"]`, css.Decls("--w-row-gap: var(--fw-space-xl)")),
			css.AttrSel(`[data-column-gap="none"]`, css.Decls("--w-column-gap: 0")), css.AttrSel(`[data-column-gap="xs"]`, css.Decls("--w-column-gap: var(--fw-space-xs)")), css.AttrSel(`[data-column-gap="sm"]`, css.Decls("--w-column-gap: var(--fw-space-sm)")),
			css.AttrSel(`[data-column-gap="md"]`, css.Decls("--w-column-gap: var(--fw-space-md)")), css.AttrSel(`[data-column-gap="lg"]`, css.Decls("--w-column-gap: var(--fw-space-lg)")), css.AttrSel(`[data-column-gap="xl"]`, css.Decls("--w-column-gap: var(--fw-space-xl)")),
			css.AttrSel(`[data-bordered="true"]`, css.Decls("padding: var(--fw-space-md); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)")),
			css.Media(ds.BelowMD, css.AttrSel(`[data-columns]`, css.Decls("--w-columns: 1"))))
	}}
	descPair = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0"),
			css.AttrSel(`[data-span="2"]`, css.Decls("grid-column: span 2")), css.AttrSel(`[data-span="3"]`, css.Decls("grid-column: span 3")),
			css.Media(ds.BelowMD, css.AttrSel(`[data-span]`, css.Decls("grid-column: span 1"))),
			css.AttrSel(`[data-inline="true"]`, css.Decls("flex-flow: row wrap; justify-content: space-between; gap: var(--fw-space-2xs) var(--fw-space-md); border-bottom: var(--fw-line-subtle)")))
	}}
	descTerm  = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("font-size: var(--fw-text-sm); color: var(--fw-muted)")) }}
	descValue = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; min-width: 0; font-weight: var(--fw-weight-medium)"))
	}}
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
	if o.RowGap != nil {
		items = append(items, h.Attr("data-row-gap", string(*o.RowGap)))
	}
	if o.ColumnGap != nil {
		items = append(items, h.Attr("data-column-gap", string(*o.ColumnGap)))
	}
	for _, d := range o.Items {
		columns := min(max(o.Columns, 1), 3)
		span := min(max(d.Span, 1), columns)
		if d.Span == -1 {
			span = columns
		}
		dd := []h.Item{descValue.Sheet()}
		if d.Content != nil {
			dd = append(dd, d.Content(ctx))
		} else {
			dd = append(dd, d.Value.Node(ctx))
		}
		items = append(items, h.Div(descPair.Sheet(), h.Attr("data-span", strconv.Itoa(span)), h.Attr("data-inline", inline), h.Dt(descTerm.Sheet(), d.Term.Node(ctx)), h.Dd(dd...)))
	}
	return o.Themed(h.Div(colTight.Sheet(), h.Dl(items...), hint(ctx, o.Common, id)), true)
}

// ---- Timeline ----------------------------------------------------------------

// Moment is one entry of a Timeline.
type Moment struct {
	Time     kit.Text
	Title    kit.Text
	Text     kit.Text
	Tone     Tone
	DateTime string
	Marker   MomentMarker
}

// MomentMarker is the decorative glyph used on a Timeline rail.
type MomentMarker string

// The marker glyphs available to a Timeline moment.
const (
	MomentMarkerDot     MomentMarker = ""
	MomentMarkerCheck   MomentMarker = "check"
	MomentMarkerWarning MomentMarker = "warning"
)

// TimelineOpts parameterises Timeline.
type TimelineOpts struct {
	kit.Common
	Label      kit.Text
	Items      []Moment
	Compact    bool
	Newest     bool // show the last item first
	MarkerSize TimelineMarkerSize
}

// TimelineMarkerSize sets the size of Timeline rail markers.
type TimelineMarkerSize string

// The marker sizes available to Timeline.
const (
	TimelineMarkerDefault TimelineMarkerSize = ""
	TimelineMarkerSmall   TimelineMarkerSize = "small"
	TimelineMarkerLarge   TimelineMarkerSize = "large"
)

var (
	lineStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; min-width: 0; margin: 0; padding: 0; list-style: none; font-size: var(--c-text); color: var(--fw-fg); overflow-wrap: break-word"))
	}}
	lineItem = ds.Lazy{Build: func() css.Sheet {
		return css.Style(append([]css.Rule{css.Decls("display: grid; grid-template-columns: auto minmax(0, 1fr); column-gap: var(--fw-space-sm)")}, toneRules()...)...)
	}}
	lineRail = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; align-items: center; gap: var(--fw-space-2xs); padding-top: var(--fw-space-2xs)"))
	}}
	lineDot = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; place-items: center; flex: none; width: var(--w-marker-size, var(--fw-size-handle)); height: var(--w-marker-size, var(--fw-size-handle)); border-radius: var(--fw-radius-full); background: var(--w-tone); color: var(--fw-fg); font-size: var(--fw-text-xs); font-weight: var(--fw-weight-bold); line-height: var(--fw-leading-none)"),
			css.AttrSel(`[data-marker-size="small"]`, css.Decls("--w-marker-size: var(--fw-space-sm)")), css.AttrSel(`[data-marker-size="large"]`, css.Decls("--w-marker-size: var(--fw-touch-target)")))
	}}
	lineStem = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 1; width: var(--fw-border-width); background: var(--fw-border)"), css.AttrSel(`[data-last="true"]`, css.Decls("display: none")))
	}}
	lineBody = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; min-width: 0; padding-bottom: var(--fw-space-md)"), css.AttrSel(`[data-compact="true"]`, css.Decls("padding-bottom: var(--fw-space-xs)")))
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
		marker := []h.Item{lineDot.Sheet(), h.Attr("data-marker-size", string(o.MarkerSize))}
		switch m.Marker {
		case MomentMarkerCheck:
			marker = append(marker, h.T("✓"))
		case MomentMarkerWarning:
			marker = append(marker, h.T("!"))
		}
		items = append(items, h.Li(lineItem.Sheet(), m.Tone.attr(),
			h.Span(lineRail.Sheet(), h.Aria("hidden", "true"), h.Span(marker...), h.Span(lineStem.Sheet(), h.Attr("data-last", strconv.FormatBool(n == len(o.Items)-1)))),
			h.Div(lineBody.Sheet(), h.Attr("data-compact", compact),
				timelineTime(ctx, m), text(ctx, m.Title, "strong", ds.Strong), text(ctx, m.Text, "span", bodyStyle.Sheet()))))
	}
	return o.Themed(h.Div(colTight.Sheet(), h.Ol(items...), hint(ctx, o.Common, id)), true)
}

func timelineTime(ctx context.Context, m Moment) h.Node {
	if m.Time.Zero() {
		return h.Span()
	}
	items := []h.Item{descTerm.Sheet()}
	if validMomentDateTime(m.DateTime) {
		items = append(items, h.Attr("datetime", m.DateTime))
	}
	items = append(items, m.Time.Node(ctx))
	return h.Elem("time", items...)
}

func validMomentDateTime(s string) bool {
	if s == "" {
		return false
	}
	_, err := time.Parse(time.RFC3339, s)
	return err == nil
}
