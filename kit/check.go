package kit

// Development checks for options that compile but cannot work as written. Each
// control passes its problems to warn under ds.Dev, so production builds carry
// none of this. A problem says what is wrong and what to set.

import (
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// warn reports each problem under the control's ID, or its label without one,
// and then looks for repeated IDs.
func warn(control string, c Common, label Text, problems []string) {
	name := c.ID
	if name == "" {
		name = label.key + label.lit
	}
	if name != "" {
		control += " " + strconv.Quote(name)
	}
	for _, p := range problems {
		ds.Warn("kit." + control + ": " + p + ".")
	}
	ds.CheckIDs()
}

// Problems reports shared options that cannot work as written, for the
// development warnings of anything built on Common.
func (c Common) Problems() []string {
	var p []string
	p = append(p, unknown("Size", c.Size, "", SizeSm, SizeMd, SizeLg)...)
	if c.SizeFn != nil {
		p = append(p, unknown("SizeFn", Size(c.SizeFn(rx.Untracked())), "", SizeSm, SizeMd, SizeLg)...)
	}
	if c.Mode != nil {
		p = append(p, unknown("Mode", c.Mode(rx.Untracked()), "", "light", "dark", "contrast")...)
	}
	return append(p, c.Motion.problems()...)
}

// unknown reports a value that is none of the allowed ones.
func unknown[T ~string](field string, v T, allowed ...T) []string {
	for _, a := range allowed {
		if v == a {
			return nil
		}
	}
	list := ""
	for _, a := range allowed {
		if a != "" {
			list += " " + strconv.Quote(string(a))
		}
	}
	return []string{field + " " + strconv.Quote(string(v)) + " is not one of" + list}
}

// unnamed reports a control that assistive technology cannot name.
func unnamed(field string, label, aria Text) []string {
	if label.Zero() && aria.Zero() {
		return []string{"has no accessible name; set " + field + " or AriaLabel"}
	}
	return nil
}

func nilSignal(field, example string) string {
	return field + " is nil, so the control is not connected to your state; pass a signal such as " + example
}

func errorUnseen(msg Text, invalid rx.Getter[bool]) []string {
	if !msg.Zero() && invalid == nil {
		return []string{"Error is never shown without Invalid"}
	}
	return nil
}

func optionProblems(options []Option) []string {
	if len(options) == 0 {
		return []string{"Options is empty, so there is nothing to choose"}
	}
	var p []string
	seen := map[string]bool{}
	for i, o := range options {
		at := "Options[" + strconv.Itoa(i) + "]"
		if o.Label.Zero() {
			p = append(p, at+" has no Label")
		}
		if seen[o.Value] {
			p = append(p, at+" repeats the Value "+strconv.Quote(o.Value)+"; values must be unique")
		}
		seen[o.Value] = true
	}
	return p
}

func hasValue(options []Option, v string) bool {
	for _, o := range options {
		if o.Value == v {
			return true
		}
	}
	return false
}

// strayValue reports a selection that no option carries. An empty value means
// nothing is selected yet.
func strayValue(value *rx.Signal[string], options []Option) []string {
	if value == nil {
		return []string{nilSignal("Value", `rx.New("")`)}
	}
	if v := value.Peek(); v != "" && len(options) > 0 && !hasValue(options, v) {
		return []string{"Value " + strconv.Quote(v) + " matches no option, so none is shown as chosen"}
	}
	return nil
}

// outside reports a number beyond a bound; a nil bound is open.
func outside(field string, v float64, low, high *float64) []string {
	if low != nil && v < *low {
		return []string{field + " " + formatNum(v) + " is below the minimum " + formatNum(*low)}
	}
	if high != nil && v > *high {
		return []string{field + " " + formatNum(v) + " is above the maximum " + formatNum(*high)}
	}
	return nil
}
