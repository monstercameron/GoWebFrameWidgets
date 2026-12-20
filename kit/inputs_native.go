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
	Label    Text
	Value    *rx.Signal[string] // #rrggbb
	Presets  []string           // optional quick choices, as #rrggbb
	ShowHex  bool               // show the hex value beside the swatch
	OnInput  func(string)       // every colour tried while the picker is open
	OnChange func(string)       // a colour was chosen, in the picker or from the presets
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
	if o.ShowHex {
		row = append(row, h.Span(colorHex.Sheet(), cText.Sheet(), h.Aria("live", "polite"), h.Text(func(t *rx.Track) string { return strings.ToUpper(o.Value.Get(t)) })))
	}
	parts := []h.Item{cField.Sheet(), fieldLabel(ctx, id, o.Label, false), h.Div(row...)}
	if len(o.Presets) > 0 {
		sw := []h.Item{colorRow.Sheet(), h.Role("group"), Msg("kit.presets").Attr(ctx, "aria-label")}
		for _, hex := range o.Presets {
			hex := strings.ToLower(hex)
			swatch := []h.Item{colorSwatch.Sheet(), ds.SX("background: " + hex), h.Type("button"), o.SizeAttr(), h.TitleAttr(strings.ToUpper(hex)),
				h.Aria("label", strings.ToUpper(hex)), h.BindAttr("aria-pressed", func(t *rx.Track) string { return cbState(strings.ToLower(o.Value.Get(t)) == hex) }),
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
	Name     string // form field name for multipart submissions
	Label    Text
	Prompt   Text   // button text; defaults to a translated "Choose file"
	Accept   string // for example image/*,.pdf
	Multiple bool
	Capture  string // user or environment, to open the camera on phones
	Required bool
	OnChange func(count int)     // number of files chosen
	OnFiles  func([]device.File) // ordered selection, empty when cleared
}

// FileField renders the browser's file input as a button with a translated
// summary of the selection. The real input stays focusable and keyboard
// operable. OnFiles receives file handles after OnChange. Read file contents
// outside the event handler, for example in app.Go.
func FileField(ctx context.Context, o FileFieldOpts) h.Node {
	if ds.Dev {
		warn("FileField", o.Common, o.Label, o.problems())
	}
	id := o.ElementID(ctx, "ff")
	count := rx.New(0)
	prompt := o.Prompt
	if prompt.Zero() {
		prompt = Msg("kit.choosefile")
	}
	in := []h.Item{ds.SrOnly, h.ID(id), h.Type("file"), o.SizeAttr(),
		device.BindFiles(func(files []device.File) {
			if o.IsDisabled(rx.Untracked()) {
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
	picker := h.Label(fileButton.Sheet(), h.HtmlFor(id), o.SizeAttr(), h.BindAttr("data-disabled", boolStr(func(t *rx.Track) bool { return orFalse(o.Disabled, t) })),
		h.Input(in...), h.Span(h.ID(id+"-prompt"), cText.Sheet(), prompt.Node(ctx)))
	return o.Themed(h.Div(cField.Sheet(), h.Span(h.ID(id+"-label"), cLabel.Sheet(), o.Label.Node(ctx), requiredMark(ctx, o.Required)),
		h.Div(ds.RowWrap, picker, h.Span(ds.Muted, cText.Sheet(), h.Aria("live", "polite"), h.Text(summary))), descNode(ctx, id, o.Common)), true)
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
}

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
	in := []h.Item{progressBar.Sheet(), h.ID(id), o.SizeAttr(), h.Attr("max", formatNum(max))}
	if !o.Indeterminate {
		in = append(in, h.BindAttr("value", func(t *rx.Track) string { return formatNum(o.Value(t)) }))
	}
	if !o.AriaLabel.Zero() {
		in = append(in, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	in = append(in, describedBy(id, o.Common, false))
	in = append(in, o.Attrs...)
	head := []h.Item{ds.RowBetween, h.Label(cLabel.Sheet(), h.HtmlFor(id), o.Label.Node(ctx))}
	if o.ShowValue && !o.Indeterminate {
		head = append(head, h.Span(ds.TNum, cText.Sheet(), h.Text(percent(ctx, func(t *rx.Track) float64 { return o.Value(t) / max }))))
	}
	return o.Themed(h.Div(cField.Sheet(), h.Div(head...), h.Progress(in...), descNode(ctx, id, o.Common)), true)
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
	in := []h.Item{progressBar.Sheet(), h.ID(id), o.SizeAttr(), h.Attr("min", formatNum(o.Min)), h.Attr("max", formatNum(max)),
		h.BindAttr("value", func(t *rx.Track) string { return formatNum(o.Value(t)) })}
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
	head := h.Div(ds.RowBetween, h.Label(cLabel.Sheet(), h.HtmlFor(id), o.Label.Node(ctx)), h.Span(ds.TNum, cText.Sheet(), h.Text(numberText(ctx, o.Value))))
	return o.Themed(h.Div(cField.Sheet(), head, h.Meter(in...), descNode(ctx, id, o.Common)), true)
}

var (
	colorInput = ds.Lazy{Build: func() css.Sheet {
		return csx("width: calc(var(--c-icon) * var(--fw-ratio-well)); height: var(--c-icon); padding: var(--fw-space-2xs); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); cursor: pointer",
			pressFeedback(), pointerHover("border-color: var(--fw-fg)"), ds.FocusRing, css.Disabled(ds.Decl(ctlDisabled+"; border-color: var(--fw-border-strong)")...))
	}}
	colorRow = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-xs)")
	}}
	colorHex = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("font-family: var(--fw-font-code); font-size: var(--fw-text-sm); color: var(--fw-fg-soft)")
	}}
	colorSwatch = ds.Lazy{Build: func() css.Sheet {
		return csx("width: var(--c-icon); height: var(--c-icon); padding: 0; border: var(--fw-line-default); border-radius: var(--fw-radius-full); cursor: pointer",
			motion(css.Transition("var(--fw-transition-spring), var(--fw-transition-shadow)"),
				pointerHover("transform: scale(var(--fw-scale-hover))"),
				css.Active(css.Transform("scale(var(--fw-scale-press))"))),
			ds.FocusRing, css.Disabled(ds.Decl(ctlDisabled)...),
			ds.Attr(`[aria-pressed="true"]`, "box-shadow: 0 0 0 var(--fw-focus-width) var(--fw-bg), 0 0 0 calc(var(--fw-focus-width) * 2) var(--fw-fg)"))
	}}
	fileButton = ds.Lazy{Build: func() css.Sheet {
		return csx(ctlBase+"background: var(--fw-surface-elev); color: var(--fw-fg); border: var(--fw-line-default); box-shadow: var(--fw-shadow-sm)",
			css.AttrSel(`[data-disabled="false"]`, pointerHover("background: var(--fw-surface-hover)"),
				motion(css.Transition("var(--fw-transition-control)"), css.Active(css.Transform("scale(var(--fw-scale-press))")))),
			css.FocusWithin(ds.Decl("outline: var(--fw-line-focus); outline-offset: var(--fw-focus-offset)")...), ds.Attr(`[data-disabled="true"]`, ctlDisabled))
	}}
	progressBar = ds.Lazy{Build: func() css.Sheet { return csx("width: 100%; height: var(--fw-space-md); accent-color: var(--fw-red)") }}
)
