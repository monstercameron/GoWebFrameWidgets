package kit

// What can go wrong with each control's own options.

import (
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func (o ButtonOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	if o.Variant < Primary || o.Variant > Danger {
		p = append(p, "Variant "+strconv.Itoa(int(o.Variant))+" is not Primary, Secondary, Ghost or Danger, so Primary is used")
	}
	p = append(p, unknown("Shape", o.Shape, ShapeDefault, ShapePill, ShapeSquare)...)
	p = append(p, unknown("IconPos", o.IconPos, IconStart, IconEnd)...)
	p = append(p, unknown("HoverFX", o.HoverFX, HoverNone, HoverLift, HoverGrow, HoverGlow)...)
	p = append(p, unknown("PressFX", o.PressFX, PressNone, PressSquash)...)
	p = append(p, unknown("ClickFX", o.ClickFX, ClickNone, ClickPulse, ClickSquash, ClickShake)...)
	p = append(p, unknown("Spinner", o.Spinner, SpinnerNone, SpinnerRing, SpinnerDots)...)
	p = append(p, unknown("Type", o.Type, "", TypeButton, TypeSubmit, TypeReset)...)

	if o.IconOnly {
		if o.Icon == "" {
			p = append(p, "IconOnly is set but Icon is empty, so the button is blank")
		}
		if !o.Badge.Zero() {
			p = append(p, "Badge is not drawn on an IconOnly button")
		}
		if !o.ConfirmLabel.Zero() {
			p = append(p, "ConfirmLabel cannot show on an IconOnly button, so the first click seems to do nothing")
		}
	}
	if o.Href != "" {
		if o.Pressed != nil {
			p = append(p, "a link cannot be a toggle; remove Href or Pressed")
		}
		if o.Type == TypeSubmit || o.Type == TypeReset {
			p = append(p, "Type is ignored because Href makes this a link")
		}
	} else if o.Target != "" {
		p = append(p, "Target does nothing without Href")
	}
	if o.LongPress > 0 && o.OnLongPress == nil {
		p = append(p, "LongPress is set but OnLongPress is nil")
	}
	if o.OnLongPress != nil && o.LongPress <= 0 {
		p = append(p, "OnLongPress never fires; set LongPress to how long the button must be held")
	}
	if o.ConfirmWindow > 0 && o.ConfirmLabel.Zero() {
		p = append(p, "ConfirmWindow does nothing without ConfirmLabel, so one click activates")
	}
	if o.Busy == nil {
		if !o.BusyLabel.Zero() {
			p = append(p, "BusyLabel never shows without Busy")
		}
		if o.Spinner != SpinnerNone {
			p = append(p, "Spinner never shows without Busy")
		}
	}
	if !o.Description.Zero() && o.ID == "" {
		p = append(p, "Description is dropped without an ID; set Common.ID")
	}
	return p
}

func (o CheckboxOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	if o.Checked == nil {
		p = append(p, nilSignal("Checked", "rx.New(false)"))
	}
	return append(p, errorUnseen(o.Error, o.Invalid)...)
}

func (o SwitchOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	if o.On == nil {
		p = append(p, nilSignal("On", "rx.New(false)"))
	}
	return p
}

func (o RadioGroupOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Legend", o.Legend, o.AriaLabel)...)
	p = append(p, optionProblems(o.Options)...)
	return append(p, strayValue(o.Value, o.Options)...)
}

func (o SegmentedOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	p = append(p, optionProblems(o.Options)...)
	p = append(p, strayValue(o.Value, o.Options)...)
	if !o.Description.Zero() {
		p = append(p, "Description is not shown by Segmented; put the text beside it")
	}
	return p
}

func (o SelectOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	p = append(p, optionProblems(o.Options)...)
	p = append(p, strayValue(o.Value, o.Options)...)
	if !o.Searchable && o.Placeholder.Zero() && o.Value != nil && o.Value.Peek() == "" && len(o.Options) > 0 && !hasValue(o.Options, "") {
		p = append(p, "Value is empty and there is no Placeholder, so the browser shows the first option while Value stays empty")
	}
	return append(p, errorUnseen(o.Error, o.Invalid)...)
}

func (o TextFieldOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	if o.Value == nil {
		p = append(p, nilSignal("Value", `rx.New("")`))
	}
	p = append(p, unknown("Kind", o.Kind, "", KindText, KindEmail, KindNumber, KindPassword, KindSearch, KindTel, KindURL)...)
	if o.MaxLength > 0 && o.MinLength > o.MaxLength {
		p = append(p, "MinLength is greater than MaxLength, so no text is valid")
	}
	if o.Revealable && (o.Kind != KindPassword || o.Multiline) {
		p = append(p, "Revealable works only on a single-line KindPassword field")
	}
	if o.Clearable && o.Multiline {
		p = append(p, "Clearable is ignored on a Multiline field")
	}
	if o.Clearable && o.Revealable && o.Kind == KindPassword {
		p = append(p, "Clearable is ignored on a Revealable field")
	}
	if o.Multiline {
		if o.Kind != "" && o.Kind != KindText {
			p = append(p, "Kind is ignored on a Multiline field")
		}
		if o.Pattern != "" {
			p = append(p, "Pattern is ignored on a Multiline field")
		}
		if len(o.Suggestions) > 0 {
			p = append(p, "Suggestions are ignored on a Multiline field")
		}
	}
	return append(p, errorUnseen(o.Error, o.Invalid)...)
}

func (o DateFieldOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	kind := o.Kind
	if kind == "" {
		kind = DateDay
	}
	value := ""
	if o.Value == nil {
		p = append(p, nilSignal("Value", `rx.New("")`))
	} else {
		value = o.Value.Peek()
	}
	if bad := unknown("Kind", kind, DateDay, DateClock, DateLocal, DateMonth, DateWeek); bad != nil {
		return append(p, bad...)
	}
	for _, f := range [][2]string{{"Value", value}, {"Min", o.Min}, {"Max", o.Max}} {
		if f[1] != "" && !dateFits(kind, f[1]) {
			p = append(p, f[0]+" "+strconv.Quote(f[1])+" is not in the "+string(kind)+" format ("+dateExample(kind)+"), so the browser ignores it")
		}
	}
	// A time range may run past midnight; every other format sorts as text.
	if kind != DateClock && o.Min != "" && o.Max != "" && o.Min > o.Max {
		p = append(p, "Min is after Max, so no value is valid")
	}
	return append(p, errorUnseen(o.Error, o.Invalid)...)
}

// dateFits reports whether s is written the way the browser reads this kind.
func dateFits(kind DateKind, s string) bool {
	var layouts []string
	switch kind {
	case DateDay:
		layouts = []string{"2006-01-02"}
	case DateClock:
		layouts = []string{"15:04", "15:04:05"}
	case DateLocal:
		layouts = []string{"2006-01-02T15:04", "2006-01-02T15:04:05", "2006-01-02 15:04", "2006-01-02 15:04:05"}
	case DateMonth:
		layouts = []string{"2006-01"}
	case DateWeek:
		if len(s) != len("2006-W01") || s[4:6] != "-W" {
			return false
		}
		_, yearErr := strconv.Atoi(s[:4])
		week, weekErr := strconv.Atoi(s[6:])
		return yearErr == nil && weekErr == nil && week >= 1 && week <= 53
	}
	for _, l := range layouts {
		if _, err := time.Parse(l, s); err == nil {
			return true
		}
	}
	return false
}

func dateExample(kind DateKind) string {
	switch kind {
	case DateClock:
		return "09:30"
	case DateLocal:
		return "2026-12-19T09:30"
	case DateMonth:
		return "2026-12"
	case DateWeek:
		return "2026-W51"
	}
	return "2026-12-19"
}

func (o NumberFieldOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	switch {
	case o.Value == nil:
		p = append(p, nilSignal("Value", "rx.New(0.0)"))
	case o.Min != nil && o.Max != nil && *o.Min > *o.Max:
		p = append(p, "Min is greater than Max, so no value is valid")
	default:
		p = append(p, outside("Value", o.Value.Peek(), o.Min, o.Max)...)
	}
	if o.Step < 0 {
		p = append(p, "Step is negative, so 1 is used")
	}
	return append(p, errorUnseen(o.Error, o.Invalid)...)
}

func (o SliderOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	unset := o.Min == 0 && o.Max == 0
	switch {
	case !unset && o.Max <= o.Min:
		p = append(p, "Max must be greater than Min, so the range is Min to Min+100")
	case o.Value == nil:
	default:
		low, high := o.Min, o.Max
		if unset {
			high = 100
		}
		p = append(p, outside("Value", o.Value.Peek(), &low, &high)...)
	}
	if o.Value == nil {
		p = append(p, nilSignal("Value", "rx.New(0.0)"))
	}
	if o.Step < 0 {
		p = append(p, "Step is negative, so 1 is used")
	}
	return p
}

func (o ColorFieldOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	switch {
	case o.Value == nil:
		p = append(p, nilSignal("Value", `rx.New("#rrggbb")`))
	case !hexColor(o.Value.Peek()):
		p = append(p, "Value "+strconv.Quote(o.Value.Peek())+" is not #rrggbb, so the browser shows black")
	}
	for i, c := range o.Presets {
		if !hexColor(c) {
			p = append(p, "Presets["+strconv.Itoa(i)+"] "+strconv.Quote(c)+" is not #rrggbb")
		}
	}
	return p
}

func hexColor(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	_, err := strconv.ParseUint(s[1:], 16, 32)
	return err == nil
}

func (o FileFieldOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	return append(p, unknown("Capture", o.Capture, "", "user", "environment")...)
}

func (o ProgressOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	if o.Max < 0 {
		return append(p, "Max is negative")
	}
	if o.Indeterminate {
		return p
	}
	if o.Value == nil {
		return append(p, "Value is nil; pass a getter, or set Indeterminate when the amount is unknown")
	}
	max := o.Max
	if max == 0 {
		max = 100
	}
	return append(p, outside("Value", o.Value(rx.Untracked()), nil, &max)...)
}

func (o MeterOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	low, high := o.Min, o.Max
	if high == 0 {
		high = 100
	}
	if high <= low {
		return append(p, "Max must be greater than Min")
	}
	if o.Low != nil && o.High != nil && *o.Low > *o.High {
		p = append(p, "Low is greater than High")
	}
	if o.Low != nil {
		p = append(p, outside("Low", *o.Low, &low, &high)...)
	}
	if o.High != nil {
		p = append(p, outside("High", *o.High, &low, &high)...)
	}
	if o.Optimum != nil {
		p = append(p, outside("Optimum", *o.Optimum, &low, &high)...)
	}
	if o.Value == nil {
		return append(p, "Value is nil; pass a getter")
	}
	return append(p, outside("Value", o.Value(rx.Untracked()), &low, &high)...)
}

func (o DisclosureOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Summary", o.Summary, o.AriaLabel)...)
	if len(o.Body) == 0 {
		p = append(p, "Body is empty, so opening it shows nothing")
	}
	if !o.Description.Zero() {
		p = append(p, "Description is not shown by Disclosure; put the text in Body")
	}
	return p
}
