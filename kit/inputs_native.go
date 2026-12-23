package kit

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// ---- Color ------------------------------------------------------------------

// ColorFieldOpts parameterises ColorField.
type ColorFieldOpts struct {
	Common
	Label     Text
	Value     *rx.Signal[string]  // #rrggbb
	Presets   []string            // optional quick choices, as #rrggbb
	Palette   []ColorSwatch       // named quick choices; when set, replaces Presets
	Columns   int                 // palette columns, 0 uses the responsive default
	Editable  bool                // allow validated #rgb or #rrggbb text edits
	Alpha     *rx.Signal[float64] // optional opacity from 0 to 1
	OnInvalid func(string)        // rejected editable text
	ShowHex   bool                // show the hex value beside the swatch
	OnInput   func(string)        // every colour tried while the picker is open
	OnChange  func(string)        // a colour was chosen, in the picker or from the presets
}

// ColorSwatch names a palette choice while keeping its color in the existing
// opaque #rrggbb value contract.
type ColorSwatch struct {
	Name  Text
	Value string
}

// ColorField renders the browser's own colour picker, optionally with preset
// swatches. The value is always a lowercase #rrggbb string.
func ColorField(ctx context.Context, o ColorFieldOpts) h.Node {
	if ds.Dev {
		warn("ColorField", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New(tokenColor("--fw-fg"))
	}
	id := o.ElementID(ctx, "cf")
	in := []h.Item{colorInput.Sheet(), h.ID(id), h.Type("color"), o.SizeAttr(), h.BindValue(o.Value)}
	if !o.AriaLabel.Zero() {
		in = append(in, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	in = append(in, describedBy(id, o.Common, false))
	in = append(in, o.disabledItems()...)
	in = append(in, valueEvents(o.OnInput, o.OnChange)...)
	in = append(in, o.Attrs...)
	row := []h.Item{colorRow.Sheet(), h.Input(in...)}
	if o.Editable {
		// The text is the reader's while they type in it, and the value at any other time.
		draft, typing, seen := rx.New(o.Value.Peek()), false, o.Value.Peek()
		rx.WatchSync(ctx, func(t *rx.Track) {
			if v := o.Value.Get(t); v != seen && !typing {
				seen = v
				draft.Set(v)
			}
		})
		textItems := []h.Item{cInput.Sheet(), h.ID(id + "-hex"), h.Type("text"), h.Attr("inputmode", "text"), h.Attr("autocomplete", "off"), h.Attr("spellcheck", "false"), o.SizeAttr(), h.BindValue(draft), describedBy(id+"-hex", o.Common, false)}
		if !o.AriaLabel.Zero() {
			textItems = append(textItems, o.AriaLabel.Attr(ctx, "aria-label"))
		} else {
			textItems = append(textItems, h.Aria("labelledby", id+"-label"))
		}
		textItems = append(textItems, o.disabledItems()...)
		textItems = append(textItems, h.OnFocus(func(h.Event) { typing = true }), h.OnBlur(func(h.Event) {
			typing = false
			// Text that is no colour stays for the reader to correct, unless the value moved on.
			_, valid := fullHex(draft.Peek())
			if v := o.Value.Peek(); valid || v != seen {
				seen = v
				draft.Set(v)
			}
		}), h.OnInput(func(e h.Event) {
			v, valid := fullHex(e.Value())
			if !valid {
				if o.OnInvalid != nil {
					o.OnInvalid(e.Value())
				}
				return
			}
			seen = v
			o.Value.Set(v)
			emit(o.OnInput, v)
			emit(o.OnChange, v)
		}))
		row = append(row, h.Input(textItems...))
	}
	if o.ShowHex {
		row = append(row, h.Span(colorHex.Sheet(), cText.Sheet(), h.Aria("live", "polite"), h.Text(func(t *rx.Track) string { return strings.ToUpper(o.Value.Get(t)) }), feedback.Change(o.Common, o.Value.Get, "scale")))
	}
	parts := []h.Item{cField.Sheet(), fieldLabel(ctx, id, o.Label, false), h.Div(row...)}
	if o.Alpha != nil {
		alphaID := id + "-alpha"
		alphaItems := []h.Item{cInput.Sheet(), colorAlpha.Sheet(), h.ID(alphaID), h.Type("range"), h.Attr("min", "0"), h.Attr("max", "1"), h.Attr("step", "0.01"), h.BindValueFn(func(t *rx.Track) string { return strconv.FormatFloat(o.Alpha.Get(t), 'f', 2, 64) }, func(s string) {
			if v, err := strconv.ParseFloat(s, 64); err == nil {
				if v < 0 {
					v = 0
				}
				if v > 1 {
					v = 1
				}
				o.Alpha.Set(v)
			}
		}), h.Aria("label", "Opacity")}
		alphaItems = append(alphaItems, o.disabledItems()...)
		parts = append(parts, h.Div(colorRow.Sheet(), h.Label(cLabel.Sheet(), h.HtmlFor(alphaID), h.T("Opacity")), h.Input(alphaItems...)))
	}
	if len(o.Palette) > 0 || len(o.Presets) > 0 {
		columns := o.Columns
		if columns < 1 || columns > 12 {
			columns = 6
		}
		sw := []h.Item{colorPalette.Sheet(), css.Style(css.Decls("grid-template-columns: repeat(" + strconv.Itoa(columns) + ", minmax(0, 1fr))")), h.Role("group"), Msg("kit.presets").Attr(ctx, "aria-label")}
		palette := append([]ColorSwatch(nil), o.Palette...)
		if len(palette) == 0 {
			for _, hex := range o.Presets {
				palette = append(palette, ColorSwatch{Name: Lit(strings.ToUpper(hex)), Value: hex})
			}
		}
		for _, choice := range palette {
			hex := strings.ToLower(choice.Value)
			if !hexColor(hex) {
				continue
			}
			name := choice.Name
			if name.Zero() {
				name = Lit(strings.ToUpper(hex))
			}
			swatch := []h.Item{colorSwatch.Sheet(), css.Style(css.Decls("background: " + hex)), h.Type("button"), o.SizeAttr(), h.TitleAttr(name.Resolve(ctx)),
				name.Attr(ctx, "aria-label"), h.BindAttr("aria-pressed", func(t *rx.Track) string { return cbState(strings.ToLower(o.Value.Get(t)) == hex) }),
				h.Click(func() {
					changed := strings.ToLower(o.Value.Peek()) != hex
					o.Value.Set(hex)
					if changed {
						emit(o.OnInput, hex)
						emit(o.OnChange, hex)
					}
				})}
			sw = append(sw, h.Button(append(swatch, o.disabledItems()...)...))
		}
		parts = append(parts, h.Div(sw...))
	}
	parts = append(parts, descNode(ctx, id, o.Common))
	parts = append(parts, o.MotionItems()...)
	return o.Themed(h.Div(parts...), true)
}

// tokenColor is a colour token as the #rrggbb a colour input takes.
func tokenColor(name string) string { return strings.ToLower(ds.Value(name)) }

// ---- Progress and meter -----------------------------------------------------

// ProgressOpts parameterises Progress.
type ProgressOpts struct {
	Common
	Label         Text
	Value         rx.Getter[float64]
	Max           float64 // default 100
	Indeterminate bool    // unknown duration: the value is ignored
	ShowValue     bool    // show the percentage
	// IndeterminateFn overrides Indeterminate when non-nil, without rebuilding the control.
	IndeterminateFn rx.Getter[bool]
	Buffer          rx.Getter[float64] // optional buffered amount, clamped to Value..Max
	Status          ProgressStatus
	StatusText      Text // optional localized status text; otherwise Status supplies it
	Format          func(value, max float64) string
	Placement       ReadoutPlacement
}

// ProgressStatus describes the task state announced beside a progress bar.
type ProgressStatus uint8

const (
	ProgressStatusNone ProgressStatus = iota
	ProgressStatusActive
	ProgressStatusPaused
	ProgressStatusFailed
	ProgressStatusComplete
)

// ReadoutPlacement selects the position of a value readout.
type ReadoutPlacement uint8

const (
	ReadoutInline ReadoutPlacement = iota
	ReadoutStacked
)

// Progress renders the browser's own progress bar.
func Progress(ctx context.Context, o ProgressOpts) h.Node {
	if ds.Dev {
		warn("Progress", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = func(*rx.Track) float64 { return 0 }
	}
	id := o.ElementID(ctx, "pg")
	max := o.Max
	if max == 0 {
		max = 100
	}
	_, max = meterBounds(0, max)
	indeterminate := func(t *rx.Track) bool {
		if o.IndeterminateFn != nil {
			return o.IndeterminateFn(t)
		}
		return o.Indeterminate
	}
	value := func(t *rx.Track) float64 { return clampNumber(o.Value(t), 0, max) }
	buffer := func(t *rx.Track) float64 {
		v := value(t)
		if o.Buffer == nil {
			return v
		}
		return clampNumber(o.Buffer(t), v, max)
	}
	in := []h.Item{progressBar.Sheet(), h.ID(id), o.SizeAttr(), h.Attr("max", formatNum(max)), h.BindAttr("aria-valuetext", func(t *rx.Track) string {
		if indeterminate(t) {
			return ""
		}
		return progressText(ctx, o, value(t), max)
	})}
	in = append(in, h.BindAttr("value", func(t *rx.Track) string {
		if indeterminate(t) {
			return ""
		}
		return formatNum(value(t))
	}))
	if o.Buffer != nil {
		in = append(in, h.BindAttr("data-buffer", func(t *rx.Track) string {
			if indeterminate(t) {
				return ""
			}
			return formatNum(buffer(t))
		}))
	}
	if !o.AriaLabel.Zero() {
		in = append(in, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	in = append(in, describedBy(id, o.Common, false))
	in = append(in, o.Attrs...)
	head := []h.Item{ds.RowBetween, h.Label(cLabel.Sheet(), h.HtmlFor(id), o.Label.Node(ctx))}
	if o.ShowValue && !o.Indeterminate {
		head = append(head, h.Span(ds.TNum, cText.Sheet(), h.Text(func(t *rx.Track) string {
			if indeterminate(t) {
				return ""
			}
			if o.Format != nil {
				return o.Format(value(t), max)
			}
			return percent(ctx, func(*rx.Track) float64 { return value(t) / max })(t)
		})))
	}
	status := progressStatusText(ctx, o)
	// Continuous progress must stay readable. Only signal completion.
	in = append(in, feedback.Enter(o.Common, func(t *rx.Track) bool { return !indeterminate(t) && value(t) >= max }, "fade"))
	bar := h.Progress(in...)
	if o.Buffer != nil {
		bufferItems := []h.Item{bufferedBar.Sheet(), h.Aria("hidden", "true"), h.Attr("max", formatNum(max)), h.BindAttr("value", func(t *rx.Track) string {
			if indeterminate(t) {
				return ""
			}
			return formatNum(buffer(t))
		})}
		bar = h.Div(progressTrack.Sheet(), h.Progress(bufferItems...), bar)
	}
	if o.Placement == ReadoutStacked {
		head = []h.Item{h.Label(cLabel.Sheet(), h.HtmlFor(id), o.Label.Node(ctx))}
	}
	content := []h.Item{h.Div(head...), bar}
	if o.ShowValue && o.Placement == ReadoutStacked {
		content = append(content, h.Span(ds.TNum, cText.Sheet(), h.Text(func(t *rx.Track) string {
			if indeterminate(t) {
				return ""
			}
			if o.Format != nil {
				return o.Format(value(t), max)
			}
			return percent(ctx, func(*rx.Track) float64 { return value(t) / max })(t)
		})))
	}
	if !status.Zero() {
		content = append(content, h.Span(ds.Muted, cText.Sheet(), h.Aria("live", "polite"), status.Node(ctx)))
	}
	return o.Themed(h.Div(append([]h.Item{cField.Sheet(), h.Div(content...), descNode(ctx, id, o.Common)}, o.MotionItems()...)...), true)
}

// MeterOpts parameterises Meter.
type MeterOpts struct {
	Common
	Label    Text
	Value    rx.Getter[float64]
	Min, Max float64 // Max defaults to 100
	Low      *float64
	High     *float64
	Optimum  *float64
	Format   func(float64) string
	// LowLabel, MidLabel and HighLabel replace the words under the bar that
	// name the range of the value. Low and High divide the bar into ranges;
	// with neither, there is no such line unless MidLabel is set.
	LowLabel, MidLabel, HighLabel Text
	// Target draws a tick on the track at this value, clamped to Min..Max.
	// The tick is decorative: TargetText carries its meaning.
	Target rx.Getter[float64]
	// TargetText is shown under the bar and is the tick's description, linked
	// with aria-describedby beside any Description.
	TargetText Text
}

// Meter renders the browser's own meter: a scalar within a known range, with
// optional low, high and optimum marks that colour the bar, and an optional
// target tick.
func Meter(ctx context.Context, o MeterOpts) h.Node {
	if ds.Dev {
		warn("Meter", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = func(*rx.Track) float64 { return o.Min }
	}
	id := o.ElementID(ctx, "mt")
	max := o.Max
	if max == 0 {
		max = 100
	}
	min, max := meterBounds(o.Min, max)
	o.Min = min
	reading := func(t *rx.Track) float64 { return clampNumber(o.Value(t), o.Min, max) }
	in := []h.Item{progressBar.Sheet(), h.ID(id), o.SizeAttr(), h.Attr("min", formatNum(o.Min)), h.Attr("max", formatNum(max)),
		h.BindAttr("value", func(t *rx.Track) string { return formatNum(reading(t)) })}
	for name, v := range map[string]*float64{"low": o.Low, "high": o.High, "optimum": o.Optimum} {
		if v != nil {
			in = append(in, h.Attr(name, formatNum(*v)))
		}
	}
	if !o.AriaLabel.Zero() {
		in = append(in, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	var described []string
	if !o.TargetText.Zero() {
		described = append(described, targetID(id))
	}
	in = append(in, describedBy(id, o.Common, false, described...))
	in = append(in, o.Attrs...)
	format := func(t *rx.Track) string {
		v := reading(t)
		if o.Format != nil {
			return o.Format(v)
		}
		return numberText(ctx, func(*rx.Track) float64 { return v })(t)
	}
	band := func(t *rx.Track) Text { return meterBand(o, reading(t)) }
	in = append(in, h.BindAttr("aria-valuetext", format))
	head := h.Div(ds.RowBetween, h.Label(cLabel.Sheet(), h.HtmlFor(id), o.Label.Node(ctx)), h.Span(ds.TNum, cText.Sheet(), h.Text(format)))
	bar := h.Meter(in...)
	if o.Target != nil {
		tick := h.Span(meterTick.Sheet(), h.Aria("hidden", "true"), css.BindPercent("--c-target", func(t *rx.Track) float64 {
			return targetPercent(o.Target(t), o.Min, max)
		}))
		bar = h.Div(meterTrack.Sheet(), bar, tick)
	}
	var target h.Node = h.Fragment()
	if !o.TargetText.Zero() {
		target = h.P(cHint.Sheet(), h.ID(targetID(id)), o.TargetText.Node(ctx))
	}
	var state h.Node = h.Fragment()
	if o.namesRange() {
		state = h.Span(ds.Muted, cText.Sheet(), h.Text(func(t *rx.Track) string { return band(t).Getter(ctx)(t) }), feedback.Change(o.Common, func(t *rx.Track) string { return band(t).Getter(ctx)(t) }, "scale"))
	}
	return o.Themed(h.Div(append([]h.Item{cField.Sheet(), head, bar, target, state, descNode(ctx, id, o.Common)}, o.MotionItems()...)...), true)
}

// targetID is the DOM id of a meter's TargetText.
func targetID(id string) string { return id + "-target" }

// namesRange reports whether the line under the bar has something to say. Only
// Low and High divide the bar: without them every value is in the same range,
// also when Optimum is set, so naming it says nothing. MidLabel is the
// application's own text and always shows. It depends on the options and not on
// the value, so the line never comes or goes as the value changes.
func (o MeterOpts) namesRange() bool {
	return o.Low != nil || o.High != nil || !o.MidLabel.Zero()
}

// meterBand returns the words for the range value is in. Optimum counts as low
// or high only past a threshold that is set: with Low alone, an Optimum at Max
// makes everything above Low good, as the browser colours it.
func meterBand(o MeterOpts, value float64) Text {
	var label Text
	var quality string
	switch {
	case o.Low != nil && value <= *o.Low:
		label, quality = o.LowLabel, "low"
	case o.High != nil && value >= *o.High:
		label, quality = o.HighLabel, "high"
	default:
		label, quality = o.MidLabel, "mid"
	}
	if !label.Zero() {
		return label
	}
	if o.Optimum == nil {
		return Msg("kit.meter." + quality)
	}
	best := "mid"
	switch {
	case o.Low != nil && *o.Optimum <= *o.Low:
		best = "low"
	case o.High != nil && *o.Optimum >= *o.High:
		best = "high"
	}
	switch {
	case quality == best:
		return Msg("kit.meter.good")
	case quality == "mid":
		return Msg("kit.meter.caution")
	}
	return Msg("kit.meter.poor")
}

func clampNumber(v, min, max float64) float64 {
	if v != v {
		return min
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
func progressText(ctx context.Context, o ProgressOpts, v, max float64) string {
	if o.Format != nil {
		return o.Format(v, max)
	}
	return percent(ctx, func(*rx.Track) float64 { return v / max })(rx.Untracked())
}
func progressStatusText(ctx context.Context, o ProgressOpts) Text {
	if !o.StatusText.Zero() {
		return o.StatusText
	}
	switch o.Status {
	case ProgressStatusActive:
		return Msg("kit.progress.active")
	case ProgressStatusPaused:
		return Msg("kit.progress.paused")
	case ProgressStatusFailed:
		return Msg("kit.progress.failed")
	case ProgressStatusComplete:
		return Msg("kit.progress.complete")
	}
	return Text{}
}

var (
	progressTrack = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative; display: grid; grid-template: 1fr / 1fr; align-items: center"))
	}}
	bufferedBar = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("grid-area: 1 / 1; width: 100%; height: var(--fw-space-md); accent-color: var(--fw-fg-soft)"))
	}}
	colorInput = ds.Lazy{Build: func() css.Sheet {
		return SizedSheet(css.Decls("width: calc(var(--c-icon) * var(--fw-ratio-well)); height: var(--c-icon); padding: var(--fw-space-2xs); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); cursor: pointer"),
			pressFeedback(), pointerHover(css.Decls("border-color: var(--fw-fg)")), ds.FocusRing, css.Disabled(css.Decls(ctlDisabled+"; border-color: var(--fw-border-strong)")))
	}}
	colorAlpha = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls(rangeAccent)) }}
	colorRow   = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-xs)"))
	}}
	colorPalette = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("display: grid; gap: var(--fw-space-xs)")) }}
	colorHex     = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-code); font-size: var(--fw-text-sm); color: var(--fw-fg-soft)"))
	}}
	colorSwatch = ds.Lazy{Build: func() css.Sheet {
		return SizedSheet(css.Decls("width: var(--c-icon); height: var(--c-icon); padding: 0; border: var(--fw-line-default); border-radius: var(--fw-radius-full); cursor: pointer"),
			motion(css.Transition("var(--fw-transition-spring), var(--fw-transition-shadow)"),
				pointerHover(css.Decls("transform: scale(var(--fw-scale-hover))")),
				css.Active(css.Transform("scale(var(--fw-scale-press))"))),
			ds.FocusRing, css.Disabled(css.Decls(ctlDisabled)),
			css.AttrSel(`[aria-pressed="true"]`, css.Decls("box-shadow: 0 0 0 var(--fw-focus-width) var(--fw-bg), 0 0 0 calc(var(--fw-focus-width) * 2) var(--fw-fg)")))
	}}
	fileButton = ds.Lazy{Build: func() css.Sheet {
		return SizedSheet(css.Decls(ctlBase+"background: var(--fw-surface-elev); color: var(--fw-fg); border: var(--fw-line-default); box-shadow: var(--fw-shadow-sm)"),
			css.AttrSel(`[data-disabled="false"]`, pointerHover(css.Decls("background: var(--fw-surface-hover)")),
				motion(css.Transition("var(--fw-transition-control)"), css.Active(css.Transform("scale(var(--fw-scale-press))")))),
			css.FocusWithin(css.Decls("outline: var(--fw-line-focus); outline-offset: var(--fw-focus-offset)")), css.AttrSel(`[data-disabled="true"]`, css.Decls(ctlDisabled)))
	}}
	meterTrack = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: relative"))
	}}
	// meterTick is a hairline across the bar. Its border is the mark, so it
	// survives forced colours; the page-coloured halo keeps it visible over
	// both the fill and the track.
	meterTick = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset-block: calc(-1 * var(--fw-space-2xs)); inset-inline-start: var(--c-target); width: 0; transform: translateX(-50%); border-inline-start: var(--fw-border-width-strong) solid var(--fw-fg); box-shadow: 0 0 0 var(--fw-border-width) var(--fw-bg); pointer-events: none"))
	}}
	progressBar = ds.Lazy{Build: func() css.Sheet {
		return SizedSheet(css.Decls("grid-area: 1 / 1; width: 100%; height: var(--fw-space-md); accent-color: var(--fw-signal)"))
	}}
)
