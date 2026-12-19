package kit

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"gowebframewidgets/ds"
)

// ---- Color ------------------------------------------------------------------

// ColorFieldOpts parameterises ColorField.
type ColorFieldOpts struct {
	Common
	Label   Text
	Value   *rx.Signal[string] // #rrggbb
	Presets []string           // optional quick choices, as #rrggbb
	ShowHex bool               // show the hex value beside the swatch
}

// ColorField renders the browser's own colour picker, optionally with preset
// swatches. The value is always a lowercase #rrggbb string.
func ColorField(ctx context.Context, o ColorFieldOpts) h.Node {
	id := o.id("cf", o.Label)
	in := []h.Item{colorInput, h.ID(id), h.Type("color"), o.sizeItem(), h.BindValue(o.Value)}
	if !o.AriaLabel.Zero() {
		in = append(in, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	in = append(in, describedBy(id, o.Common, false))
	in = append(in, o.disabledItems()...)
	in = append(in, o.Attrs...)
	row := []h.Item{colorRow, h.Input(in...)}
	if o.ShowHex {
		row = append(row, h.Span(colorHex, h.Aria("live", "polite"), h.Text(func(t *rx.Track) string { return strings.ToUpper(o.Value.Get(t)) })))
	}
	parts := []h.Item{cField, fieldLabel(ctx, id, o.Label, false), h.Div(row...)}
	if len(o.Presets) > 0 {
		sw := []h.Item{colorRow, h.Role("group"), Msg("kit.presets").Attr(ctx, "aria-label")}
		for _, hex := range o.Presets {
			hex := strings.ToLower(hex)
			sw = append(sw, h.Button(colorSwatch, ds.SX("background: "+hex), h.Type("button"), o.sizeItem(), h.Attr("title", strings.ToUpper(hex)),
				h.Aria("label", strings.ToUpper(hex)), h.BindAttr("aria-pressed", func(t *rx.Track) string { return cbState(strings.ToLower(o.Value.Get(t)) == hex) }),
				h.Click(func() { o.Value.Set(hex) })))
		}
		parts = append(parts, h.Div(sw...))
	}
	parts = append(parts, descNode(ctx, id, o.Common))
	return o.themed(h.Div(parts...), true)
}

// ---- File -------------------------------------------------------------------

// FileFieldOpts parameterises FileField.
type FileFieldOpts struct {
	Common
	Label    Text
	Prompt   Text   // button text; defaults to a translated "Choose file"
	Accept   string // for example image/*,.pdf
	Multiple bool
	Capture  string // user or environment, to open the camera on phones
	Required bool
	OnChange func(count int) // number of files chosen
}

// FileField renders the browser's file input as a button with a translated
// summary of the selection. The real input stays focusable and keyboard
// operable; the button is its label.
func FileField(ctx context.Context, o FileFieldOpts) h.Node {
	id := o.id("ff", o.Label)
	count := rx.New(0)
	prompt := o.Prompt
	if prompt.Zero() {
		prompt = Msg("kit.choosefile")
	}
	in := []h.Item{ds.SrOnly, h.ID(id), h.Type("file"), o.sizeItem(),
		h.OnChange(func(e h.Event) {
			n := e.FilesCount()
			count.Set(n)
			if o.OnChange != nil {
				o.OnChange(n)
			}
		})}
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
	}
	in = append(in, describedBy(id, o.Common, false))
	in = append(in, o.disabledItems()...)
	in = append(in, o.Attrs...)

	summary := kit1Plural(ctx, count)
	picker := h.Label(fileButton, h.Attr("for", id), o.sizeItem(), h.BindAttr("data-disabled", boolStr(func(t *rx.Track) bool { return orFalse(o.Disabled, t) })),
		h.Input(in...), prompt.Node(ctx))
	return o.themed(h.Div(cField, h.Span(cLabel, o.Label.Node(ctx), requiredMark(ctx, o.Required)),
		h.Div(ds.RowWrap, picker, h.Span(ds.Muted, h.Aria("live", "polite"), h.Text(summary))), descNode(ctx, id, o.Common)), true)
}

// kit1Plural is the translated "no file chosen" or "n files chosen" text.
func kit1Plural(ctx context.Context, count *rx.Signal[int]) rx.Getter[string] {
	none := i18n.BindT(ctx, "kit.nofile")
	some := i18n.BindPlural(ctx, "kit.files", func(t *rx.Track) float64 { return float64(count.Get(t)) })
	return func(t *rx.Track) string {
		if count.Get(t) == 0 {
			return none(t)
		}
		return some(t)
	}
}

func requiredMark(ctx context.Context, required bool) h.Node {
	if !required {
		return h.Fragment()
	}
	return h.Fragment(h.Span(cReq, h.Aria("hidden", "true"), h.T(" *")), h.Span(ds.SrOnly, Msg("kit.required").Node(ctx)))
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
	id := o.id("pg", o.Label)
	max := o.Max
	if max == 0 {
		max = 100
	}
	in := []h.Item{progressBar, h.ID(id), o.sizeItem(), h.Attr("max", formatNum(max))}
	if !o.Indeterminate {
		in = append(in, h.BindAttr("value", func(t *rx.Track) string { return formatNum(o.Value(t)) }))
	}
	if !o.AriaLabel.Zero() {
		in = append(in, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	in = append(in, describedBy(id, o.Common, false))
	in = append(in, o.Attrs...)
	head := []h.Item{ds.RowBetween, h.Label(cLabel, h.Attr("for", id), o.Label.Node(ctx))}
	if o.ShowValue && !o.Indeterminate {
		head = append(head, h.Span(ds.TNum, h.Text(func(t *rx.Track) string { return strconv.Itoa(int(o.Value(t)*100/max+0.5)) + "%" })))
	}
	return o.themed(h.Div(cField, h.Div(head...), h.Elem("progress", in...), descNode(ctx, id, o.Common)), true)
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
	id := o.id("mt", o.Label)
	max := o.Max
	if max == 0 {
		max = 100
	}
	in := []h.Item{progressBar, h.ID(id), o.sizeItem(), h.Attr("min", formatNum(o.Min)), h.Attr("max", formatNum(max)),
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
	head := h.Div(ds.RowBetween, h.Label(cLabel, h.Attr("for", id), o.Label.Node(ctx)), h.Span(ds.TNum, h.Text(func(t *rx.Track) string { return formatNum(o.Value(t)) })))
	return o.themed(h.Div(cField, head, h.Elem("meter", in...), descNode(ctx, id, o.Common)), true)
}

var (
	colorInput  = csx("width: calc(var(--c-icon) * 1.5); height: var(--c-icon); padding: var(--fw-space-2xs); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); cursor: pointer; transition: var(--fw-transition-fill)", ds.FocusRing, css.Disabled(ds.Decl(ctlDisabled)...))
	colorRow    = ds.SX("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-xs)")
	colorHex    = ds.SX("font-family: var(--fw-font-code); font-size: var(--fw-text-sm); color: var(--fw-fg-soft)")
	colorSwatch = csx("width: var(--c-icon); height: var(--c-icon); padding: 0; border: var(--fw-line-default); border-radius: var(--fw-radius-full); cursor: pointer; transition: var(--fw-transition-spring), var(--fw-transition-shadow)", ds.FocusRing, ds.Hover("transform: scale(var(--fw-scale-hover))"),
		ds.Attr(`[aria-pressed="true"]`, "box-shadow: 0 0 0 var(--fw-focus-width) var(--fw-bg), 0 0 0 calc(var(--fw-focus-width) * 2) var(--fw-fg)"))
	fileButton = csx(ctlBase+"background: var(--fw-surface-elev); color: var(--fw-fg); border: var(--fw-line-default); box-shadow: var(--fw-shadow-sm)",
		ds.Hover("background: var(--fw-surface-hover)"),
		css.FocusWithin(ds.Decl("outline: var(--fw-line-focus); outline-offset: var(--fw-focus-offset)")...), ds.Attr(`[data-disabled="true"]`, ctlDisabled))
	progressBar = csx("width: 100%; height: var(--fw-space-md); accent-color: var(--fw-red)")
)
