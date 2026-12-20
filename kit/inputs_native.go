package kit

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/device"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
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
		draft := rx.New(o.Value.Peek())
		textItems := []h.Item{cInput.Sheet(), h.ID(id + "-hex"), h.Type("text"), h.Attr("inputmode", "text"), h.Attr("autocomplete", "off"), h.Attr("spellcheck", "false"), o.SizeAttr(), h.BindValue(draft), describedBy(id+"-hex", o.Common, false)}
		if !o.AriaLabel.Zero() {
			textItems = append(textItems, o.AriaLabel.Attr(ctx, "aria-label"))
		} else {
			textItems = append(textItems, h.Aria("labelledby", id+"-label"))
		}
		textItems = append(textItems, o.disabledItems()...)
		textItems = append(textItems, h.OnInput(func(e h.Event) {
			v := strings.ToLower(strings.TrimSpace(e.Value()))
			if len(v) == 4 && v[0] == '#' {
				v = "#" + string([]byte{v[1], v[1], v[2], v[2], v[3], v[3]})
			}
			if !hexColor(v) {
				if o.OnInvalid != nil {
					o.OnInvalid(e.Value())
				}
				return
			}
			draft.Set(v)
			o.Value.Set(v)
			emit(o.OnInput, v)
			emit(o.OnChange, v)
		}))
		row = append(row, h.Input(textItems...))
	}
	if o.ShowHex {
		row = append(row, h.Span(colorHex.Sheet(), cText.Sheet(), h.Aria("live", "polite"), h.Text(func(t *rx.Track) string { return strings.ToUpper(o.Value.Get(t)) })))
	}
	parts := []h.Item{cField.Sheet(), fieldLabel(ctx, id, o.Label, false), h.Div(row...)}
	if o.Alpha != nil {
		alphaID := id + "-alpha"
		alphaItems := []h.Item{cInput.Sheet(), h.ID(alphaID), h.Type("range"), h.Attr("min", "0"), h.Attr("max", "1"), h.Attr("step", "0.01"), h.BindValueFn(func(t *rx.Track) string { return strconv.FormatFloat(o.Alpha.Get(t), 'f', 2, 64) }, func(s string) {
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
	return o.Themed(h.Div(parts...), true)
}

// tokenColor is a colour token as the #rrggbb a colour input takes.
func tokenColor(name string) string { return strings.ToLower(ds.Value(name)) }

// ---- File -------------------------------------------------------------------

// FileFieldOpts parameterises FileField.
type FileFieldOpts struct {
	Common
	Name          string // form field name for multipart submissions
	Label         Text
	Prompt        Text   // button text; defaults to a translated "Choose file"
	Accept        string // for example image/*,.pdf
	Multiple      bool
	Capture       string // user or environment, to open the camera on phones
	Required      bool
	MaxFiles      int                // maximum accepted files; zero is unlimited
	MaxFileBytes  int64              // maximum bytes per file; zero is unlimited
	MaxTotalBytes int64              // maximum bytes in the batch; zero is unlimited
	Reset         *rx.Signal[uint64] // increment to clear and remount the native input
	ValidateFile  func(device.File) Text
	OnReject      func([]FileRejection)
	OnChange      func(count int)     // number of files chosen
	OnFiles       func([]device.File) // ordered selection, empty when cleared
}

// FileField renders the browser's file input as a button with a translated
// summary of the selection. The real input stays focusable and keyboard
// operable. OnFiles receives file handles after OnChange. Read file contents
// outside the event handler, for example in app.Go. Client-side limits are a
// convenience; upload handlers must validate the files again on the server.
func FileField(ctx context.Context, o FileFieldOpts) h.Node {
	if ds.Dev {
		warn("FileField", o.Common, o.Label, o.problems())
	}
	id := o.ElementID(ctx, "ff")
	count := rx.New(0)
	reset := o.Reset
	if reset == nil {
		reset = rx.New(uint64(0))
	}
	lastReset := reset.Peek()
	rx.WatchSync(ctx, func(t *rx.Track) {
		current := reset.Get(t)
		if current == lastReset {
			return
		}
		lastReset = current
		count.Set(0)
		if o.OnChange != nil {
			o.OnChange(0)
		}
		if o.OnFiles != nil {
			o.OnFiles(nil)
		}
	})
	prompt := o.Prompt
	if prompt.Zero() {
		prompt = Msg("kit.choosefile")
	}
	in := []h.Item{ds.SrOnly, h.ID(id), h.Type("file"), o.SizeAttr(),
		device.BindFiles(func(files []device.File) {
			if o.IsDisabled(rx.Untracked()) {
				return
			}
			if rejected := ValidateFiles(files, o.MaxFiles, o.MaxFileBytes, o.MaxTotalBytes, o.ValidateFile); len(rejected) > 0 {
				count.Set(0)
				reset.Set(reset.Peek() + 1)
				if o.OnReject != nil {
					o.OnReject(rejected)
				}
				return
			}
			count.Set(len(files))
			if o.OnChange != nil {
				o.OnChange(len(files))
			}
			if o.OnFiles != nil {
				o.OnFiles(files)
			}
		})}
	if o.Name != "" {
		in = append(in, h.Name(o.Name))
	}
	if o.Accept != "" {
		in = append(in, h.Attr("accept", o.Accept))
	}
	if o.Multiple {
		in = append(in, h.Multiple(true))
	}
	if o.Capture != "" {
		in = append(in, h.Attr("capture", o.Capture))
	}
	if o.Required {
		in = append(in, h.Required(true))
	}
	if !o.AriaLabel.Zero() {
		in = append(in, o.AriaLabel.Attr(ctx, "aria-label"))
	} else if !o.Label.Zero() {
		in = append(in, h.Aria("labelledby", id+"-label "+id+"-prompt"))
	}
	in = append(in, describedBy(id, o.Common, false))
	in = append(in, o.disabledItems()...)
	in = append(in, o.Attrs...)

	summary := kit1Plural(ctx, count)
	input := h.Key(func(t *rx.Track) uint64 { return reset.Get(t) }, func(context.Context, uint64) h.Node { return h.Input(in...) })
	picker := h.Label(fileButton.Sheet(), h.HtmlFor(id), o.SizeAttr(), h.BindAttr("data-disabled", boolStr(func(t *rx.Track) bool { return orFalse(o.Disabled, t) })),
		input, h.Span(h.ID(id+"-prompt"), cText.Sheet(), prompt.Node(ctx)))
	clear := h.If(func(t *rx.Track) bool { return count.Get(t) > 0 }, func(context.Context) h.Node {
		return Button(ctx, ButtonOpts{Common: Common{Disabled: o.Disabled}, Label: Msg("kit.clear"), OnClick: func() { reset.Set(reset.Peek() + 1) }})
	})
	return o.Themed(h.Div(cField.Sheet(), h.Span(h.ID(id+"-label"), cLabel.Sheet(), o.Label.Node(ctx), requiredMark(ctx, o.Required)),
		h.Div(ds.RowWrap, picker, h.Span(ds.Muted, cText.Sheet(), h.Aria("live", "polite"), h.Text(summary)), clear), descNode(ctx, id, o.Common)), true)
}

// kit1Plural is the translated "no file chosen" or "n files chosen" text.
func kit1Plural(ctx context.Context, count *rx.Signal[int]) rx.Getter[string] {
	none := Msg("kit.nofile").Getter(ctx)
	some := i18n.BindPlural(ctx, "kit.files", func(t *rx.Track) float64 { return float64(count.Get(t)) })
	return func(t *rx.Track) string {
		if count.Get(t) == 0 {
			return none(t)
		}
		if s := some(t); s != "kit.files" {
			return s
		}
		// No catalogue: the same English fallback Msg has.
		forms := Plurals("en")["kit.files"]
		form := forms.Other
		if count.Get(t) == 1 {
			form = forms.One
		}
		return strings.ReplaceAll(form, "{count}", strconv.Itoa(count.Get(t)))
	}
}

func requiredMark(ctx context.Context, required bool) h.Node {
	if !required {
		return h.Fragment()
	}
	return h.Fragment(h.Span(cReq.Sheet(), h.Aria("hidden", "true"), h.T(" *")), h.Span(ds.SrOnly, Msg("kit.required").Node(ctx)))
}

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
	return o.Themed(h.Div(cField.Sheet(), h.Div(content...), descNode(ctx, id, o.Common)), true)
}

// MeterOpts parameterises Meter.
type MeterOpts struct {
	Common
	Label                         Text
	Value                         rx.Getter[float64]
	Min, Max                      float64 // Max defaults to 100
	Low                           *float64
	High                          *float64
	Optimum                       *float64
	Format                        func(float64) string
	LowLabel, MidLabel, HighLabel Text
}

// Meter renders the browser's own meter: a scalar within a known range, with
// optional low, high and optimum marks that colour the bar.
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
	in = append(in, describedBy(id, o.Common, false))
	in = append(in, o.Attrs...)
	format := func(t *rx.Track) string {
		v := reading(t)
		if o.Format != nil {
			return o.Format(v)
		}
		return numberText(ctx, func(*rx.Track) float64 { return v })(t)
	}
	band := func(t *rx.Track) Text { return meterBand(ctx, o, reading(t), max) }
	in = append(in, h.BindAttr("aria-valuetext", format))
	head := h.Div(ds.RowBetween, h.Label(cLabel.Sheet(), h.HtmlFor(id), o.Label.Node(ctx)), h.Span(ds.TNum, cText.Sheet(), h.Text(format)))
	state := h.Span(ds.Muted, cText.Sheet(), h.Text(func(t *rx.Track) string { return band(t).Getter(ctx)(t) }))
	return o.Themed(h.Div(cField.Sheet(), head, h.Meter(in...), state, descNode(ctx, id, o.Common)), true)
}

func meterBand(ctx context.Context, o MeterOpts, value, max float64) Text {
	low, high := o.Min, max
	if o.Low != nil {
		low = *o.Low
	}
	if o.High != nil {
		high = *o.High
	}
	var label Text
	var quality string
	switch {
	case o.Low != nil && value <= low:
		label, quality = o.LowLabel, "low"
	case o.High != nil && value >= high:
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
	if *o.Optimum <= low {
		if quality == "low" {
			return Msg("kit.meter.good")
		}
		if quality == "high" {
			return Msg("kit.meter.poor")
		}
		return Msg("kit.meter.caution")
	}
	if *o.Optimum >= high {
		if quality == "high" {
			return Msg("kit.meter.good")
		}
		if quality == "low" {
			return Msg("kit.meter.poor")
		}
		return Msg("kit.meter.caution")
	}
	if quality == "mid" {
		return Msg("kit.meter.good")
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
	colorRow = ds.Lazy{Build: func() css.Sheet {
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
	progressBar = ds.Lazy{Build: func() css.Sheet {
		return SizedSheet(css.Decls("grid-area: 1 / 1; width: 100%; height: var(--fw-space-md); accent-color: var(--fw-red)"))
	}}
)
