package kit

import (
	"context"
	"math"
	"strconv"
	"time"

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
	// Name is the native form submission name.
	Name string
	// RawValue, when set, preserves in-progress and rejected browser input.
	RawValue *rx.Signal[string]
	// Validate returns translated feedback for a normalized local value. A nonzero
	// result rejects a commit and leaves both the input and committed Value intact.
	Validate func(string) Text
	// OnInput reports edits, including incomplete input. OnChange reports accepted commits.
	OnInput func(string)
	Invalid rx.Getter[bool]
	Error   Text
	// OnChange reports a date or time that was picked, typed or cleared. While a
	// year is typed the browser reports each partial one, such as 0002-12-19.
	OnChange func(string)
}

// dateTimeMillis compares local wall clocks without consulting the host
// timezone. HTML permits omitted seconds as well as millisecond precision.
func dateTimeMillis(kind DateKind, s string) (int64, bool) {
	if kind == DateClock {
		v, err := time.Parse("15:04:05", dateSeconds(s))
		if err != nil {
			return 0, false
		}
		return int64(v.Hour()*3600+v.Minute()*60+v.Second())*1000 + int64(v.Nanosecond()/1e6), true
	}
	if len(s) > 10 && s[10] == ' ' {
		s = s[:10] + "T" + s[11:]
	}
	v, err := time.Parse("2006-01-02T15:04:05", dateLocalSeconds(s))
	if err != nil {
		return 0, false
	}
	return v.UnixMilli(), true
}

func dateInRange(kind DateKind, value, min, max string) bool {
	if kind == DateClock || kind == DateLocal {
		v, ok := dateTimeMillis(kind, value)
		low, hasMin := dateTimeMillis(kind, min)
		high, hasMax := dateTimeMillis(kind, max)
		if !ok {
			return false
		}
		if kind == DateClock && hasMin && hasMax && low > high {
			return v >= low || v <= high
		}
		return (!hasMin || v >= low) && (!hasMax || v <= high)
	}
	return (min == "" || value >= min) && (max == "" || value <= max)
}

func dateStepFits(kind DateKind, value, min, step string) bool {
	if step == "any" {
		return true
	}
	if step == "" {
		if kind != DateClock && kind != DateLocal {
			return true
		}
		step = "60"
	}
	n, err := strconv.ParseFloat(step, 64)
	if err != nil || n <= 0 {
		return true
	}
	var valueUnits, baseUnits float64
	switch kind {
	case DateDay:
		v, e1 := time.Parse("2006-01-02", value)
		b, e2 := time.Parse("2006-01-02", min)
		if min == "" {
			b = time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
		}
		if e1 != nil || e2 != nil && min != "" {
			return false
		}
		valueUnits, baseUnits = float64(v.Unix()/86400), float64(b.Unix()/86400)
	case DateClock, DateLocal:
		v, ok := dateTimeMillis(kind, value)
		if !ok {
			return false
		}
		base, _ := dateTimeMillis(kind, min) // An absent or invalid minimum uses the epoch.
		valueUnits, baseUnits = float64(v), float64(base)
		n *= 1000
	case DateMonth:
		v, e1 := time.Parse("2006-01", value)
		b, e2 := time.Parse("2006-01", min)
		if min == "" {
			b = time.Date(1970, time.January, 1, 0, 0, 0, 0, time.UTC)
		}
		if e1 != nil || e2 != nil && min != "" {
			return false
		}
		valueUnits = float64(v.Year()*12 + int(v.Month()))
		baseUnits = float64(b.Year()*12 + int(b.Month()))
	case DateWeek:
		weekIndex := func(s string) (int, bool) {
			if !dateFits(DateWeek, s) {
				return 0, false
			}
			year, _ := strconv.Atoi(s[:4])
			week, _ := strconv.Atoi(s[6:])
			jan4 := time.Date(year, time.January, 4, 0, 0, 0, 0, time.UTC)
			monday := jan4.AddDate(0, 0, -int((jan4.Weekday()+6)%7)).AddDate(0, 0, (week-1)*7)
			// The HTML week epoch is Monday 1969-12-29.
			return int((monday.Unix() + 3*86400) / (7 * 86400)), true
		}
		v, ok := weekIndex(value)
		if !ok {
			return false
		}
		base := 0
		if min != "" {
			base, ok = weekIndex(min)
			if !ok {
				return false
			}
		}
		valueUnits, baseUnits = float64(v), float64(base)
	default:
		return true
	}
	delta := (valueUnits - baseUnits) / n
	return math.Abs(delta-math.Round(delta)) < 1e-9
}

func dateSeconds(s string) string {
	if len(s) == len("15:04") {
		return s + ":00"
	}
	return s
}

func dateLocalSeconds(s string) string {
	if len(s) == len("2006-01-02T15:04") {
		return s + ":00"
	}
	return s
}

// DateField renders the browser's own date, time, date-time, month or week
// picker. Its value is the ISO string the browser uses: 2026-12-19, 09:30,
// 2026-12-19T09:30, 2026-12 or 2026-W51.
//
// The browser draws the calendar and takes the first day of its week from its own
// language; HTML has no attribute to change it. Where the application decides that
// day, use widgets.Calendar with Popup and WeekStart.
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
	validation := rx.New[*Text](nil)
	raw := o.RawValue
	if raw == nil {
		raw = rx.New(o.Value.Peek())
		rx.WatchSync(ctx, func(t *rx.Track) { raw.Set(o.Value.Get(t)); validation.Set(nil) })
	}
	invalid := func(t *rx.Track) bool { return orFalse(o.Invalid, t) || validation.Get(t) != nil }
	locked := func() bool { return o.IsDisabled(rx.Untracked()) || orFalse(o.ReadOnly, rx.Untracked()) }
	commit := func(s string) bool {
		validation.Set(nil)
		if locked() {
			return false
		}
		if s != "" && (!dateFits(kind, s) || !dateInRange(kind, s, o.Min, o.Max) || !dateStepFits(kind, s, o.Min, o.Step)) {
			validation.Set(&o.Error)
			return false
		}
		if o.Validate != nil {
			if msg := o.Validate(s); !msg.Zero() {
				validation.Set(&msg)
				return false
			}
		}
		o.Value.Set(s)
		return true
	}
	in := append(inputBase(ctx, id, o.Common, o.Required, invalid, !o.Error.Zero() || o.Validate != nil), h.Type(string(kind)), h.BindValueFn(raw.Get, func(s string) {
		if locked() {
			return
		}
		validation.Set(nil)
		raw.Set(s)
		emit(o.OnInput, s)
	}), readOnlyItem(o.ReadOnly))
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
	if o.Name != "" {
		in = append(in, h.Name(o.Name))
	}
	in = append(in, h.OnChange(func(e h.Event) {
		if locked() {
			return
		}
		s := e.Value()
		raw.Set(s)
		if commit(s) {
			emit(o.OnChange, s)
		}
	}))
	in = append(in, o.Attrs...)
	if o.Clearable {
		in = append(in, h.Attr("data-trail", "clear"))
	}
	wrap := []h.Item{cWrapRel.Sheet(), h.Input(in...)}
	if o.Clearable {
		wrap = append(wrap, clearButton(ctx, id, o.Common, o.ReadOnly, func(t *rx.Track) bool { return raw.Get(t) != "" }, func() {
			raw.Set("")
			emit(o.OnInput, "")
			if !commit("") {
				return
			}
			emit(o.OnChange, "")
		}))
	}
	err := o.Error
	if o.Validate != nil {
		err = Fn(func(t *rx.Track) string {
			if msg := validation.Get(t); msg != nil {
				return msg.Getter(ctx)(t)
			}
			return o.Error.Getter(ctx)(t)
		})
	}
	return o.Themed(h.Div(append([]h.Item{cField.Sheet(), fieldLabel(ctx, id, o.Label, o.Required), h.Div(wrap...), descNode(ctx, id, o.Common), errorRegion(ctx, id, invalid, err, o.Common)}, o.MotionItems()...)...), true)
}
