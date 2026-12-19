package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// DateKind is the kind of date or time a DateField edits.
type DateKind string

const (
	DateDay   DateKind = "date"           // year, month, day
	DateClock DateKind = "time"           // hours and minutes
	DateLocal DateKind = "datetime-local" // date and time together
	DateMonth DateKind = "month"          // year and month
	DateWeek  DateKind = "week"           // ISO year and week
)

// DateFieldOpts parameterises DateField.
type DateFieldOpts struct {
	Common
	Label        Text
	Kind         DateKind // DateDay by default
	Value        *rx.Signal[string]
	Min, Max     string // same format as Value, for example 2026-01-01 or 09:00
	Step         string // seconds for times, days for dates; "any" for no step
	Required     bool
	ReadOnly     rx.Getter[bool]
	Clearable    bool // shows a translated clear button while there is a value
	Autocomplete string
	Invalid      rx.Getter[bool]
	Error        Text
	// OnChange reports a date or time that was picked, typed or cleared. While a
	// year is typed the browser reports each partial one, such as 0002-12-19.
	OnChange func(string)
}

// DateField renders the browser's own date, time, date-time, month or week
// picker. Its value is the ISO string the browser uses: 2026-12-19, 09:30,
// 2026-12-19T09:30, 2026-12 or 2026-W51.
func DateField(ctx context.Context, o DateFieldOpts) h.Node {
	if ds.Dev {
		warn("DateField", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New("")
	}
	id := o.ElementID(ctx, "df")
	kind := o.Kind
	if kind == "" {
		kind = DateDay
	}
	in := append(inputBase(ctx, id, o.Common, o.Required, o.Invalid, !o.Error.Zero()), h.Type(string(kind)), h.BindValue(o.Value), readOnlyItem(o.ReadOnly))
	if o.Min != "" {
		in = append(in, h.Attr("min", o.Min))
	}
	if o.Max != "" {
		in = append(in, h.Attr("max", o.Max))
	}
	if o.Step != "" {
		in = append(in, h.Attr("step", o.Step))
	}
	if o.Autocomplete != "" {
		in = append(in, h.AutoComplete(o.Autocomplete))
	}
	in = append(in, valueEvents(nil, o.OnChange)...)
	in = append(in, o.Attrs...)
	if o.Clearable {
		in = append(in, h.Attr("data-trail", "clear"))
	}
	wrap := []h.Item{cWrapRel.Sheet(), h.Input(in...)}
	if o.Clearable {
		wrap = append(wrap, clearButton(ctx, id, o.Common, o.ReadOnly, func(t *rx.Track) bool { return o.Value.Get(t) != "" }, func() {
			o.Value.Set("")
			emit(o.OnChange, "")
		}))
	}
	return o.Themed(h.Div(cField.Sheet(), fieldLabel(ctx, id, o.Label, o.Required), h.Div(wrap...), descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error)), true)
}
