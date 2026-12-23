package kit

// What can go wrong with each control's own options.

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func (o ButtonOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	if o.Variant < Primary || o.Variant > Outline {
		p = append(p, "Variant "+strconv.Itoa(int(o.Variant))+" is not Primary, Secondary, Ghost, Danger or Outline, so Primary is used")
	}
	p = append(p, unknown("Shape", o.Shape, ShapeDefault, ShapePill, ShapeSquare)...)
	p = append(p, unknown("IconPos", o.IconPos, IconStart, IconEnd)...)
	p = append(p, unknown("HoverFX", o.HoverFX, HoverNone, HoverLift, HoverGrow, HoverGlow)...)
	p = append(p, unknown("PressFX", o.PressFX, PressNone, PressSquash)...)
	p = append(p, unknown("ClickFX", o.ClickFX, ClickNone, ClickPulse, ClickSquash, ClickShake)...)
	p = append(p, unknown("Spinner", o.Spinner, SpinnerNone, SpinnerRing, SpinnerDots)...)
	p = append(p, unknown("Type", o.Type, "", TypeButton, TypeSubmit, TypeReset)...)

	if o.IconOnly {
		if o.Icon == "" && o.Leading == nil {
			p = append(p, "IconOnly is set but Icon is empty and there is no Leading, so the button is blank")
		}
		if !o.Badge.Zero() {
			p = append(p, "Badge is not drawn on an IconOnly button; remove Badge or IconOnly")
		}
		if !o.ConfirmLabel.Zero() {
			p = append(p, "ConfirmLabel cannot show on an IconOnly button, so the first click seems to do nothing; remove ConfirmLabel or IconOnly")
		}
	}
	if o.Href != "" && o.HrefFn != nil {
		p = append(p, "Href and HrefFn are both set, so HrefFn wins; clear Href")
	}
	if o.Href != "" || o.HrefFn != nil {
		if o.Pressed != nil {
			p = append(p, "a link cannot be a toggle; remove Href, HrefFn or Pressed")
		}
		if o.Type == TypeSubmit || o.Type == TypeReset {
			p = append(p, "Type is ignored because Href or HrefFn makes this a link")
		}
	} else if o.Target != "" {
		p = append(p, "Target does nothing without Href or HrefFn")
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
	return append(p, errorUnseen(o.Error, o.Invalid)...)
}

func (o RadioGroupOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Legend", o.Legend, o.AriaLabel)...)
	if o.OptionsFn == nil {
		p = append(p, optionProblems(o.Options)...)
		p = append(p, strayValue(o.Value, o.Options)...)
		p = append(p, unseenDescriptions(rx.Untracked(), o.Layout, o.Options)...)
	}
	p = append(p, unknownLayout("Layout", o.Layout)...)
	if o.CardColumns < 0 {
		p = append(p, "CardColumns is negative")
	}
	if o.OptionsFn != nil && len(o.Options) > 0 {
		p = append(p, "OptionsFn replaces Options; remove Options or OptionsFn")
	}
	return append(p, errorUnseen(o.Error, o.Invalid)...)
}

func (o SegmentedOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	if o.OptionsFn == nil {
		p = append(p, optionProblems(o.Options)...)
		p = append(p, strayValue(o.Value, o.Options)...)
	} else if len(o.Options) > 0 {
		p = append(p, "OptionsFn replaces Options; remove Options or OptionsFn")
	}
	if !o.Description.Zero() {
		p = append(p, "Description is not shown by Segmented; put the text beside it")
	}
	return append(p, joinedProblems(o.Joined, o.Wrap, o.EqualWidth)...)
}

func (o SelectOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	if o.OptionsFn == nil {
		p = append(p, optionProblems(o.Options)...)
		p = append(p, strayValue(o.Value, o.Options)...)
	}
	if o.OptionsFn != nil && len(o.Options) > 0 {
		p = append(p, "OptionsFn replaces Options; remove one of them")
	}
	if o.OptionsFn == nil && !o.Clearable && !o.Searchable && o.Placeholder.Zero() && o.Value != nil && o.Value.Peek() == "" && len(o.Options) > 0 && !hasValue(o.Options, "") {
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
	if o.Rows < 0 {
		p = append(p, "Rows is negative, so the default height is used")
	}
	if o.MaxLength > 0 && o.MinLength > o.MaxLength {
		p = append(p, "MinLength is greater than MaxLength, so no text is valid; raise MaxLength or lower MinLength")
	}
	if o.Revealable && (o.Kind != KindPassword || o.Multiline) {
		p = append(p, "Revealable works only on a single-line KindPassword field; set Kind to KindPassword and clear Multiline, or remove Revealable")
	}
	if o.Clearable && o.Multiline {
		p = append(p, "Clearable is ignored on a Multiline field")
	}
	if o.TabIndents && !o.Multiline {
		p = append(p, "TabIndents works only on a Multiline field, so Tab moves focus as usual here; set Multiline or remove TabIndents")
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
	} else if o.Rows != 0 || o.AutoGrow {
		p = append(p, "Rows and AutoGrow apply only to a Multiline field")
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
	// A time range may run past midnight. Local datetime bounds can
	// have different precision even when they name the same instant.
	if kind != DateClock && o.Min != "" && o.Max != "" && !dateInRange(kind, o.Min, "", o.Max) && dateFits(kind, o.Min) && dateFits(kind, o.Max) {
		p = append(p, "Min is after Max, so no value is valid; set Min earlier or Max later")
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
		year, yearErr := strconv.Atoi(s[:4])
		week, weekErr := strconv.Atoi(s[6:])
		if yearErr != nil || weekErr != nil || week < 1 || week > 53 {
			return false
		}
		_, lastWeek := time.Date(year, time.December, 28, 0, 0, 0, 0, time.UTC).ISOWeek()
		return week <= lastWeek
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
	case o.Value == nil && o.RawValue == nil:
		p = append(p, nilSignal("Value", "rx.New(0.0)"))
	case o.Value != nil && o.RawValue != nil:
		p = append(p, "RawValue overrides Value, so Value is ignored")
	}
	switch {
	case o.Min != nil && !finiteNumber(*o.Min), o.Max != nil && !finiteNumber(*o.Max):
		p = append(p, "Min and Max must be finite")
	case o.Min != nil && o.Max != nil && *o.Min > *o.Max:
		p = append(p, "Min is greater than Max, so no value is valid; lower Min or raise Max")
	case o.RawValue == nil && o.Value != nil:
		p = append(p, outside("Value", o.Value.Peek(), o.Min, o.Max)...)
	}
	if !finiteNumber(o.Step) {
		p = append(p, "Step must be finite, so 1 is used")
	} else if o.Step < 0 {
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

// fullHex is typed text as the lowercase #rrggbb it stands for, and whether it is
// a colour. The short form #abc stands for #aabbcc.
func fullHex(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if len(s) == 4 && s[0] == '#' {
		s = string([]byte{'#', s[1], s[1], s[2], s[2], s[3], s[3]})
	}
	return s, hexColor(s)
}

// joinedProblems reports a Joined that changes nothing, or that hides EqualWidth.
func joinedProblems(joined, wrap, equalWidth bool) []string {
	switch {
	case joined && !wrap:
		return []string{"Joined does nothing without Wrap, because a strip on one line is always joined"}
	case joined && equalWidth:
		return []string{"EqualWidth has no effect on a Joined strip; remove EqualWidth or Joined"}
	}
	return nil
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
	if o.Target != nil && o.TargetText.Zero() {
		p = append(p, "Target draws a tick that only a sighted reader sees; set TargetText to say what it marks")
	}
	if o.Value == nil {
		return append(p, "Value is nil; pass a getter")
	}
	return append(p, outside("Value", o.Value(rx.Untracked()), &low, &high)...)
}

func (o DisclosureOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Summary", o.Summary, o.AriaLabel)...)
	if o.Body == nil {
		p = append(p, "Body is empty, so opening it shows nothing")
	}
	if !o.Description.Zero() {
		p = append(p, "Description is not shown by Disclosure; put the text in Body")
	}
	return p
}

func (o SearchFieldOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	if o.Value == nil {
		p = append(p, nilSignal("Value", `rx.New("")`))
	}
	if o.Debounce < 0 {
		p = append(p, "Debounce is negative, so it is ignored")
	}
	if o.Debounce > 0 && o.OnSearch == nil {
		p = append(p, "Debounce does nothing without OnSearch")
	}
	if o.Submit && o.OnSearch == nil {
		p = append(p, "Submit shows a button that does nothing without OnSearch")
	}
	return p
}

func (o RatingOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	if o.Max < 0 {
		p = append(p, "Max is negative, so 5 stars are shown")
	}
	if o.Max > maxStars {
		p = append(p, "Max "+strconv.Itoa(o.Max)+" is more stars than fit a row to choose from; "+strconv.Itoa(maxStars)+" is the most that is easy to use")
	}
	n := o.Max
	if n <= 0 {
		n = 5
	}
	if o.Fractional != nil {
		if v := o.Fractional.Peek(); !(v >= 0 && v <= float64(n)) {
			p = append(p, "Fractional "+formatNum(v)+" is outside 0 to "+strconv.Itoa(n)+", so no star shows as chosen")
		}
	} else if o.Value == nil {
		p = append(p, nilSignal("Value", "rx.New(0)"))
	} else if v := o.Value.Peek(); v < 0 || v > n {
		p = append(p, "Value "+strconv.Itoa(v)+" is outside 0 to "+strconv.Itoa(n)+", so no star shows as chosen")
	}
	return append(p, errorUnseen(o.Error, o.Invalid)...)
}

// maxStars is the most stars Rating is meant for.
const maxStars = 10

func (o RangeSliderOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	unset := o.Min == 0 && o.Max == 0
	low, high := o.Min, o.Max
	if unset {
		high = 100
	}
	if !unset && o.Max <= o.Min {
		return append(p, "Max must be greater than Min, so the range is Min to Min+100")
	}
	if o.Low == nil {
		p = append(p, nilSignal("Low", "rx.New(0.0)"))
	} else {
		p = append(p, outside("Low", o.Low.Peek(), &low, &high)...)
	}
	if o.High == nil {
		p = append(p, nilSignal("High", "rx.New(100.0)"))
	} else {
		p = append(p, outside("High", o.High.Peek(), &low, &high)...)
	}
	if o.Low != nil && o.High != nil && o.Low.Peek() > o.High.Peek() {
		p = append(p, "Low is greater than High, so the thumbs start crossed; lower Low or raise High")
	}
	if o.Step < 0 {
		p = append(p, "Step is negative, so 1 is used")
	}
	if o.MinGap < 0 {
		p = append(p, "MinGap is negative, so 0 is used")
	}
	if o.MinGap >= high-low {
		p = append(p, "MinGap is as wide as the range, so the thumbs cannot move")
	}
	return p
}

func (o ComboboxOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	if o.Value == nil {
		p = append(p, nilSignal("Value", `rx.New("")`))
	}
	if len(o.Options) == 0 && !o.AllowCustom && o.OptionsFn == nil {
		p = append(p, "Options is empty and AllowCustom is off, so there is nothing to choose")
	}
	if len(o.Options) > 0 {
		p = append(p, optionProblems(o.Options)...)
	}
	if !o.AllowCustom && o.OptionsFn == nil {
		p = append(p, strayValue(o.Value, o.Options)...)
	}
	return append(p, errorUnseen(o.Error, o.Invalid)...)
}

func (o MultiSelectOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	if o.OptionsFn == nil || len(o.Options) > 0 {
		p = append(p, optionProblems(o.Options)...)
	}
	if o.Values == nil {
		p = append(p, nilSignal("Values", "kit.NewList()"))
	} else {
		rows := o.Options
		if o.OptionsFn != nil {
			rows = nil
		}
		p = append(p, strayValues(o.Values.Peek(), rows)...)
		if o.Max > 0 && len(o.Values.Peek()) > o.Max {
			p = append(p, "Values holds "+strconv.Itoa(len(o.Values.Peek()))+" values, more than Max "+strconv.Itoa(o.Max))
		}
	}
	if o.Max < 0 {
		p = append(p, "Max is negative, so there is no limit")
	}
	return append(p, errorUnseen(o.Error, o.Invalid)...)
}

// strayValues reports chosen values that no option carries or that repeat.
func strayValues(values []string, options []Option) []string {
	var p []string
	seen := map[string]bool{}
	for _, v := range values {
		switch {
		case seen[v]:
			p = append(p, "Values repeats "+strconv.Quote(v))
		case len(options) > 0 && !hasValue(options, v):
			p = append(p, "Values has "+strconv.Quote(v)+", which matches no option, so it shows as a chip no list entry can remove")
		}
		seen[v] = true
	}
	return p
}

func (o PinInputOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	if o.Value == nil {
		p = append(p, nilSignal("Value", `rx.New("")`))
	}
	if o.Length < 0 {
		p = append(p, "Length is negative, so 6 cells are shown")
	}
	if o.Length > maxPin {
		p = append(p, "Length "+strconv.Itoa(o.Length)+" is more cells than fit a row on a phone; "+strconv.Itoa(maxPin)+" is the most that is easy to use")
	}
	n := o.Length
	if n <= 0 {
		n = 6
	}
	if o.Value != nil {
		v := o.Value.Peek()
		for _, r := range v {
			if !(r >= '0' && r <= '9') && !(o.Alphanumeric && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z')) {
				p = append(p, "Value "+strconv.Quote(v)+" holds characters the cells refuse, so they are dropped; set Alphanumeric for letters")
				break
			}
		}
		if len([]rune(v)) > n {
			p = append(p, "Value is longer than Length "+strconv.Itoa(n)+", so the extra characters are dropped")
		}
	}
	return append(p, errorUnseen(o.Error, o.Invalid)...)
}

// maxPin is the most cells PinInput is meant for.
const maxPin = 12

func (o ToggleGroupOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	p = append(p, optionProblems(o.Options)...)
	if o.Values == nil {
		return append(p, nilSignal("Values", "kit.NewList()"))
	}
	p = append(p, strayValues(o.Values.Peek(), o.Options)...)
	if !o.Multiple && len(o.Values.Peek()) > 1 {
		p = append(p, "Values holds several values but Multiple is off, so the first press replaces them")
	}
	if o.MinSelections < 0 {
		p = append(p, "MinSelections cannot be negative, so set it to zero or greater")
	}
	if o.MaxSelections < 0 {
		p = append(p, "MaxSelections cannot be negative, so set it to zero or greater")
	}
	if o.MaxSelections > 0 && o.MinSelections > o.MaxSelections {
		p = append(p, "MinSelections cannot exceed MaxSelections, so raise the maximum or lower the minimum")
	}
	if !o.Description.Zero() {
		p = append(p, "Description is not shown by ToggleGroup; put the text beside it")
	}
	return append(p, joinedProblems(o.Joined, o.Wrap, o.EqualWidth)...)
}

func (o CheckboxGroupOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Legend", o.Legend, o.AriaLabel)...)
	if o.OptionsFn == nil {
		p = append(p, optionProblems(o.Options)...)
		p = append(p, unseenDescriptions(rx.Untracked(), o.Layout, o.Options)...)
	}
	p = append(p, unknownLayout("Layout", o.Layout)...)
	if o.Values == nil {
		p = append(p, nilSignal("Values", "kit.NewList()"))
	} else {
		if o.OptionsFn == nil {
			p = append(p, strayValues(o.Values.Peek(), o.Options)...)
		}
	}
	if o.SelectAll && o.OptionsFn == nil && len(o.Options) < 2 {
		p = append(p, "SelectAll needs at least two options to be useful")
	}
	if o.Min < 0 || o.Max < 0 {
		p = append(p, "Min and Max cannot be negative")
	}
	if o.Max > 0 && o.Min > o.Max {
		p = append(p, "Min is greater than Max; lower Min or raise Max")
	}
	if o.Max > 0 && o.Values != nil && len(o.Values.Peek()) > o.Max {
		p = append(p, "Values has more than Max selections; remove some values or raise Max")
	}
	if o.OptionsFn != nil && len(o.Options) > 0 {
		p = append(p, "OptionsFn replaces Options; remove Options or OptionsFn")
	}
	return append(p, errorUnseen(o.Error, o.Invalid)...)
}

func unknownLayout(field string, l RadioLayout) []string {
	if l < RadioStack || l > RadioCards {
		return []string{field + " " + strconv.Itoa(int(l)) + " is not RadioStack, RadioInline or RadioCards"}
	}
	return nil
}

// unseenDescriptions reports the first option whose description an inline group
// leaves out; one line says it for the whole group.
func unseenDescriptions(t *rx.Track, l RadioLayout, options []Option) []string {
	if l != RadioInline {
		return nil
	}
	for _, o := range options {
		if d := o.Description; d.key != "" || d.lit != "" || d.fn != nil && d.fn(t) != "" {
			return []string{"the Description of option " + strconv.Quote(o.Value) + " is not shown, because RadioInline has no room for it; use RadioStack or RadioCards"}
		}
	}
	return nil
}

// watchDescriptions reports a description that an inline group leaves out also
// when it comes after the first render: in a live option, or as a computed text
// that was empty at first. Each message is logged once.
func watchDescriptions(ctx context.Context, control string, c Common, legend Text, l RadioLayout, options rx.Getter[[]Option]) {
	if l != RadioInline {
		return
	}
	rx.WatchSync(ctx, func(t *rx.Track) {
		warn(control, c, legend, unseenDescriptions(t, l, options(t)))
	})
}

func (o ChipOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	if o.Removable && o.OnRemove == nil {
		p = append(p, "Removable shows a remove button that does nothing without OnRemove; drop the chip there")
	}
	if !o.Removable && o.OnRemove != nil {
		p = append(p, "OnRemove never fires without Removable")
	}
	if o.OnChange != nil && o.Selected == nil {
		p = append(p, "OnChange never fires without Selected, which makes the chip a toggle")
	}
	return p
}

func (o LinkOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Label", o.Label, o.AriaLabel)...)
	switch {
	case o.Href != "" && o.HrefFn != nil:
		p = append(p, "Href and HrefFn are both set, so HrefFn wins; clear Href")
	case o.HrefFn != nil:
	case o.Href == "":
		p = append(p, "Href is empty, so this is plain text and not a link")
	case !o.External && o.Target == "" && o.Download == "" && strings.Contains(o.Href, "://"):
		p = append(p, "Href is a full URL but External is off, so it opens in this tab with no hint; set External for a new tab, or Target: kit.LinkSelf to keep it in this tab")
	case o.External && (o.Target == "" || o.Target == LinkBlank) && o.Download == "" && !strings.Contains(o.Href, "://"):
		p = append(p, "External is set but Href is a path in this app, which opens in a new tab and loses its state")
	}
	return p
}

func (o FieldsetOpts) problems() []string {
	p := append(o.Common.Problems(), unnamed("Legend", o.Legend, o.AriaLabel)...)
	p = append(p, unknown("Layout", o.Layout, FieldsetStack, FieldsetInline, FieldsetGrid)...)
	if o.Body == nil {
		p = append(p, "Body is empty, so the group has nothing in it")
	}
	return append(p, errorUnseen(o.Error, o.Invalid)...)
}

func (o KbdOpts) problems() []string {
	p := o.Common.Problems()
	if strings.TrimSpace(o.Keys) == "" && len(o.Steps) == 0 {
		p = append(p, "Keys is empty, so nothing is drawn")
	}
	if strings.Contains(o.Keys, " ") {
		p = append(p, "Keys has a space; separate the keys of a combination with +, as in Ctrl+K")
	}
	return p
}

func (o ImageOpts) problems() []string {
	p := o.Common.Problems()
	if o.Src == "" && o.Preview == nil {
		p = append(p, "Src is empty, so there is no picture to show")
	}
	if o.Preview != nil && (o.Src != "" || o.DarkSrc != "" || o.NarrowSrc != "" || o.DarkNarrowSrc != "" || len(o.Widths) > 0) {
		p = append(p, "Src, DarkSrc, NarrowSrc, DarkNarrowSrc and Widths are ignored with Preview")
	}
	if o.Preview != nil && o.Priority {
		p = append(p, "Priority has no effect with Preview: the picture is already on the device")
	}
	if o.Decorative && !o.Alt.Zero() {
		p = append(p, "Alt is ignored with Decorative")
	}
	if !o.Decorative && o.Alt.Zero() {
		p = append(p, "Alt is empty; set Alt, or Decorative when the picture carries no meaning")
	}
	if o.Width <= 0 || o.Height <= 0 {
		p = append(p, "Width and Height must both be the picture's pixel size, or its box is not reserved and the page shifts as it loads")
	}
	if o.DarkSrc == "" && o.DarkNarrowSrc != "" {
		p = append(p, "DarkNarrowSrc is ignored without DarkSrc")
	}
	if len(o.Widths) == 0 && o.Sizes != "" {
		p = append(p, "Sizes is ignored without Widths")
	}
	p = append(p, unknown("Aspect", o.Aspect, "", ImageAspectSquare, ImageAspect4x3, ImageAspect3x2, ImageAspect16x9, ImageAspect16x10)...)
	p = append(p, unknown("Fit", o.Fit, "", ImageFitCover, ImageFitContain)...)
	p = append(p, unknown("Position", o.Position, "", ImagePositionCenter, ImagePositionTop)...)
	return p
}

func (o CurrencyFieldOpts) problems() []string {
	return unknown("InputMode", strings.ToLower(o.InputMode), "", "none", "text", "decimal", "numeric", "tel", "search", "email", "url")
}
