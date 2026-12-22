package charts

import (
	"cmp"
	"context"
	"math"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/intl"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Share is one part of a ShareBar.
type Share struct {
	// ID is the stable identity of the part. A keyed part keeps its palette slot
	// as the list comes, goes and reorders; an empty ID keeps the position. It is
	// the value OnPick reports.
	ID    string
	Label kit.Text // the name of the part
	// Value is the size of the part. Negative, NaN and infinite values count as
	// zero and are reported in development.
	Value float64
	// Text replaces the formatted Value in the legend. The zero Text formats Value.
	Text kit.Text
	// Tone replaces the part's palette colour with a named tone from the design
	// system. The zero Tone keeps the colour; an unknown tone is reported in
	// development and ignored.
	Tone Tone
}

// ShareBarOpts parameterises ShareBar.
type ShareBarOpts struct {
	kit.Common
	Label  kit.Text           // the caption and accessible name of the bar
	Shares rx.Getter[[]Share] // the parts, in the order they are drawn
	// OnPick makes each legend entry a button that reports its part's ID. Without
	// it the entries are plain text.
	OnPick func(id string)
	// Legend is where the list of parts sits. Auto puts it below the bar. None
	// hides it from sight and keeps it for screen readers, because the strip
	// itself is hidden from them.
	Legend LegendPos
}

// ShareBar shows how a whole divides into parts, as one thin strip. It is for a
// card or a row, where a chart with axes would not fit. The strip is hidden from
// screen readers; the legend is a list of each part's name, text and percentage,
// so colour is never the only cue. Every part above zero is drawn, however small.
func ShareBar(ctx context.Context, o ShareBarOpts) h.Node {
	if ds.Dev {
		warn("ShareBar", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "sharebar")
	locale := i18n.Locale(ctx)
	slots := new(slotter)
	model := rx.NewMemo(ctx, func(t *rx.Track) *shareModel {
		e := &env{ctx: ctx, t: t, locale: locale(t)}
		var list []Share
		if o.Shares != nil {
			list = o.Shares(t)
		}
		return buildShares(e, list, slots)
	})
	labelled := !o.Label.Zero()
	items := []h.Item{chFigure.Sheet(), h.ID(id), o.SizeAttr()}
	switch {
	case !o.AriaLabel.Zero():
		items = append(items, o.AriaLabel.Attr(ctx, "aria-label"))
	case labelled:
		items = append(items, h.Aria("labelledby", id+"-title"))
	default:
		items = append(items, kit.Msg("ch.untitled").Attr(ctx, "aria-label"))
	}
	if labelled || !o.Description.Zero() {
		caption := []h.Item{chCaption.Sheet()}
		if labelled {
			caption = append(caption, h.P(chTitle.Sheet(), h.ID(id+"-title"), o.Label.Node(ctx)))
		}
		if !o.Description.Zero() {
			caption = append(caption, h.P(chDesc.Sheet(), h.ID(id+"-desc"), o.Description.Node(ctx)))
			items = append(items, h.Aria("describedby", id+"-desc"))
		}
		items = append(items, h.Div(caption...))
	}
	items = append(items, h.ForSlice(func(t *rx.Track) []*shareModel { return []*shareModel{model.Get(t)} },
		func(m *shareModel) *shareModel { return m }, func(a, b *shareModel) bool { return a == b },
		func(ctx context.Context, row rx.Read[*shareModel], _ rx.Read[int]) h.Node {
			return o.body(ctx, id, row.Peek())
		}))
	items = append(items, o.MotionItems()...)
	items = append(items, o.Attrs...)
	return o.Themed(h.Figure(items...), true)
}

// problems lists the options that compile but cannot work as written.
func (o ShareBarOpts) problems() []string {
	var p []string
	if o.Label.Zero() && o.AriaLabel.Zero() {
		p = append(p, "has no accessible name; set Label or AriaLabel")
	}
	if o.Legend == LegendInline {
		p = append(p, "Legend LegendInline labels the lines of Line and Area; this chart treats it as LegendAuto")
	}
	return append(p, unknownEnum("Legend", int(o.Legend), int(LegendInline))...)
}

// body draws the strip and the list for one build of the data.
func (o ShareBarOpts) body(ctx context.Context, id string, m *shareModel) h.Node {
	if m.total <= 0 {
		return h.P(chShareEmpty.Sheet(), h.T(m.empty))
	}
	strip := []h.Item{chShareBar.Sheet(), h.Aria("hidden", "true")}
	for _, p := range m.parts {
		if p.frac > 0 {
			strip = append(strip, h.Span(chSharePart.Sheet(), chSeries.Sheet(), chShareTone.Sheet(), shareColour(p),
				css.BindPercent("--c-share", rx.Const(p.frac*100))))
		}
	}
	bar := h.Div(strip...)
	list := o.list(ctx, id, m)
	switch legendOr(o.Legend) {
	case LegendTop:
		return h.Fragment(list, bar)
	case LegendNone:
		return h.Fragment(bar, h.Div(chSr.Sheet(), list))
	}
	return h.Fragment(bar, list)
}

// list is the legend: one entry for each part, in order.
func (o ShareBarOpts) list(ctx context.Context, id string, m *shareModel) h.Node {
	entries := []h.Item{chShareList.Sheet(), h.Role("list"), kit.Msg("ch.share.list").Attr(ctx, "aria-label")}
	for i, p := range m.parts {
		swatch := []h.Item{chShareSwatch.Sheet(), chSeries.Sheet(), chShareTone.Sheet(), shareColour(p), h.Aria("hidden", "true")}
		if o.OnPick == nil {
			entries = append(entries, h.Li(chShareItem.Sheet(), h.Span(swatch...), h.Span(h.T(p.label))))
			continue
		}
		pick := func() { o.OnPick(p.id) }
		entries = append(entries, h.Li(chShareItem.Sheet(),
			kit.Button(ctx, kit.ButtonOpts{
				Common:  kit.Common{ID: id + "-pick-" + strconv.Itoa(i), Size: kit.SizeSm, Disabled: o.Disabled},
				Leading: func(context.Context) h.Node { return h.Span(swatch...) },
				Label:   kit.Lit(p.label),
				Variant: kit.Ghost,
				OnClick: pick,
			})))
	}
	return h.Ul(entries...)
}

// shareColour is the part's colour: its palette slot, or its tone.
func shareColour(p sharePart) h.Item {
	if p.tone != "" {
		return h.Attr("data-tone", string(p.tone))
	}
	return seriesAttr(p.slot)
}

// sharePart is one part of a built ShareBar.
type sharePart struct {
	id    string
	label string  // the legend entry: name, text and percentage
	frac  float64 // the part's fraction of the whole, which sizes the strip
	slot  int     // the palette slot, 0 to 7
	tone  Tone    // a named tone that replaces the slot's colour, or ""
}

// shareModel is one build of a ShareBar's data.
type shareModel struct {
	parts []sharePart
	total float64 // the sum of the sizes that count
	empty string  // the empty state's text
}

// buildShares turns the parts into their strip fractions, palette slots and
// legend entries. The slots come from the chart's own slotter, so a keyed part
// keeps its colour as the list changes.
func buildShares(e *env, list []Share, slots *slotter) *shareModel {
	keys := make([]string, len(list))
	values := make([]float64, len(list))
	total := 0.0
	for i, s := range list {
		keys[i] = s.ID
		values[i] = shareValue(s.Value)
		if ds.Dev {
			reportShare(i, s.Value, s.Tone)
		}
		total += values[i]
	}
	slot := slots.assign(keys, nil)
	percents := sharePercents(values)
	m := &shareModel{total: total, empty: e.msg("ch.empty")}
	for i, s := range list {
		name := e.msg("ch.share.part", "n", strconv.Itoa(i+1))
		if !s.Label.Zero() {
			name = e.tx(s.Label)
		}
		text := e.value(values[i])
		if !s.Text.Zero() {
			text = e.tx(s.Text)
		}
		p := sharePart{id: s.ID, label: e.msg("ch.share.entry", "name", name, "text", text, "share", e.whole(percents[i])), slot: slot[i]}
		if total > 0 {
			p.frac = values[i] / total
		}
		if knownTone(s.Tone) {
			p.tone = s.Tone
		}
		m.parts = append(m.parts, p)
	}
	return m
}

// knownTone reports whether t is one of the design system's tones.
func knownTone(t Tone) bool {
	return t == ToneGood || t == ToneWarning || t == ToneDanger
}

// reportShare says in development what a part's value or tone does not allow.
func reportShare(i int, v float64, tone Tone) {
	at := "Shares[" + strconv.Itoa(i) + "]"
	switch {
	case math.IsNaN(v):
		ds.Warn("charts.ShareBar: " + at + " has a value that is not a number, so it counts as zero.")
	case math.IsInf(v, 0):
		ds.Warn("charts.ShareBar: " + at + " has an infinite value, so it counts as zero.")
	case v < 0:
		ds.Warn("charts.ShareBar: " + at + " has a negative value, so it counts as zero.")
	}
	if tone != "" && !knownTone(tone) {
		ds.Warn("charts.ShareBar: " + at + " has the tone " + strconv.Quote(string(tone)) + ", which is not one of the good, warning and danger tones, so it keeps its palette colour.")
	}
}

// shareValue is the size a part counts for: its value, or zero when it cannot
// be drawn.
func shareValue(v float64) float64 {
	if !finite(v) || v < 0 {
		return 0
	}
	return v
}

// sharePercents rounds the parts of a whole to whole percentages that add to
// 100, by the largest remainder method: each part takes the floor of its exact
// share, and the points left over go to the parts with the largest remainders,
// earlier parts first on a tie. Values must not be negative, NaN or infinite;
// when they sum to nothing every percentage is zero.
func sharePercents(values []float64) []int {
	out := make([]int, len(values))
	total := 0.0
	for _, v := range values {
		total += v
	}
	if total <= 0 {
		return out
	}
	remainder := make([]float64, len(values))
	sum := 0
	var order []int
	for i, v := range values {
		exact := v / total * 100
		floor := math.Floor(exact)
		out[i], remainder[i] = int(floor), exact-floor
		sum += out[i]
		if v > 0 {
			order = append(order, i)
		}
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(remainder[b], remainder[a]) })
	for k := 0; k < 100-sum && k < len(order); k++ {
		out[order[k]]++
	}
	return out
}

// whole formats a whole percentage for the locale.
func (e *env) whole(n int) string {
	return intl.FormatNumber(e.locale, float64(n)/100, intl.NumberOptions{Style: "percent"})
}

// The strip is a row of flex parts. Each part's share is a percentage of the
// row, bound to --c-share; its minimum width keeps a small part visible. A
// border in the page colour separates neighbours, and forced-colors mode keeps
// it, so parts stay apart when colour is removed.
var (
	chShareBar = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; width: 100%; height: var(--fw-chart-share-height); min-width: 0; overflow: hidden; border-radius: var(--fw-radius-sm)"))
	}}
	chSharePart = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 0 1 var(--c-share); min-width: var(--fw-chart-share-min); box-sizing: border-box; border: var(--fw-border-width) solid var(--fw-bg); background: var(--s)"))
	}}
	chShareTone = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.AttrSel(`[data-tone="good"]`, css.Decls("--s: var(--fw-emerald)")),
			css.AttrSel(`[data-tone="warning"]`, css.Decls("--s: var(--fw-amber)")),
			css.AttrSel(`[data-tone="danger"]`, css.Decls("--s: var(--fw-rose)")))
	}}
	chShareList = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs) var(--fw-space-md); min-width: 0; margin: 0; padding: 0; list-style: none"))
	}}
	chShareItem = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-2xs); min-width: 0; overflow-wrap: break-word; font-size: var(--fw-text-sm); font-variant-numeric: tabular-nums; color: var(--fw-fg)"))
	}}
	chShareSwatch = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-block; flex: none; width: var(--fw-space-sm); height: var(--fw-space-sm); border-radius: var(--fw-radius-sm); background: var(--s)"))
	}}
	chShareEmpty = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; color: var(--fw-muted); font-size: var(--fw-text-md)"))
	}}
)
