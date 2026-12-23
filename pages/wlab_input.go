package pages

// Labs for the widgets that take input.

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/validate"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func formLab() *lab {
	params := []*param{
		content("title", "Title", "New gauge"),
		content("text", "Text", "Fields marked with a star are required."),
		content("submitLabel", "SubmitLabel", "Add gauge"),
		choose("columns", "Columns", "2", "1", "2", "3"),
		choose("rowGap", "Row gap", "md", "none", "xs", "sm", "md", "lg", "xl"),
		choose("columnGap", "Column gap", "md", "none", "xs", "sm", "md", "lg", "xl"),
		toggle("resetLabel", "ResetLabel", true),
		toggle("cancelLabel", "CancelLabel", false),
		toggle("actions", "Actions", false),
		toggle("beforeActions", "BeforeActions", false),
		toggle("stickyActions", "StickyActions", false),
		toggle("hideSubmit", "HideSubmit", false),
		flagParam("live", "Live", false, true).in("behaviour"),
		flagParam("errorSummary", "ErrorSummary", true, true).in("behaviour"),
		flagParam("fold", "Field.Fold", false, true).in("behaviour"),
		flagParam("busy", "Busy", false, false).in("states"),
	}
	return widgetLab("input", "form", "Form", events(params, "OnSubmit", "OnInvalid", "OnReset", "OnCancel", "OnChange"),
		func(ctx context.Context, l *lab) h.Node {
			limit := func(v float64) *float64 { return kit.F(v) }
			model := validate.NewTypedForm(ctx, gaugeFormRecord{Range: 25})
			name := validate.RegisterField(model, "name", rx.NewLens(func(v gaugeFormRecord) string { return v.Name }, func(v *gaugeFormRecord, s string) { v.Name = s })).StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s })
			email := validate.RegisterField(model, "email", rx.NewLens(func(v gaugeFormRecord) string { return v.Email }, func(v *gaugeFormRecord, s string) { v.Email = s })).StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s })
			kind := validate.RegisterField(model, "kind", rx.NewLens(func(v gaugeFormRecord) string { return v.Kind }, func(v *gaugeFormRecord, s string) { v.Kind = s })).StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s })
			other := validate.RegisterField(model, "other", rx.NewLens(func(v gaugeFormRecord) string { return v.Other }, func(v *gaugeFormRecord, s string) { v.Other = s })).StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s })
			rangeField := validate.RegisterField(model, "range", rx.NewLens(func(v gaugeFormRecord) float64 { return v.Range }, func(v *gaugeFormRecord, n float64) { v.Range = n }))
			checked := validate.RegisterField(model, "checked", rx.NewLens(func(v gaugeFormRecord) string { return v.Checked }, func(v *gaugeFormRecord, s string) { v.Checked = s })).StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s })
			notes := validate.RegisterField(model, "notes", rx.NewLens(func(v gaugeFormRecord) string { return v.Notes }, func(v *gaugeFormRecord, s string) { v.Notes = s })).StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s })
			agree := validate.RegisterField(model, "agree", rx.NewLens(func(v gaugeFormRecord) bool { return v.Agree }, func(v *gaugeFormRecord, b bool) { v.Agree = b })).StringAdapter(func(s string) (bool, error) { return s == "true", nil }, func(b bool) string {
				if b {
					return "true"
				}
				return ""
			})
			saved := rx.New("")
			fields := func(opts widgets.FormOpts[gaugeFormRecord]) widgets.FormOpts[gaugeFormRecord] {
				if l.b("fold") {
					at := slices.IndexFunc(opts.Fields, func(f widgets.FormField[gaugeFormRecord]) bool { return f.Name == "range" })
					heading := widgets.FormField[gaugeFormRecord]{Field: widgets.Field{Kind: widgets.FieldHeading, Label: kit.Lit("More about the gauge"), Fold: true}}
					opts.Fields = slices.Insert(opts.Fields, at, heading)
				}
				return opts
			}
			o := widgets.FormOpts[gaugeFormRecord]{Common: demo(l), Model: model, Title: l.text("title"), Text: l.text("text"), SubmitLabel: l.text("submitLabel"), Columns: l.num("columns"), RowGap: gapFromLab(l.s("rowGap")), ColumnGap: gapFromLab(l.s("columnGap")),
				Live: l.b("live"), ErrorSummary: l.b("errorSummary"), Busy: l.bFn("busy"), Fields: []widgets.FormField[gaugeFormRecord]{
					{Field: widgets.Field{Name: "name", Label: kit.Lit("Name"), Required: true, MinLength: 3}, Binding: widgets.BindTypedField(name)},
					{Field: widgets.Field{Name: "email", Kind: widgets.FieldEmail, Label: kit.Lit("Keeper's email"), Required: true, Autocomplete: "email"}, Binding: widgets.BindTypedField(email)},
					{Field: widgets.Field{Name: "kind", Kind: widgets.FieldSelect, Label: kit.Lit("Kind"), Placeholder: kit.Lit("Choose one"), Required: true,
						Options: []kit.Option{{Value: "dial", Label: kit.Lit("Dial indicator")}, {Value: "caliper", Label: kit.Lit("Caliper")}, {Value: "other", Label: kit.Lit("Other")}}}, Binding: widgets.BindTypedField(kind)},
					{Field: widgets.Field{Name: "other", Label: kit.Lit("Which kind?"), Required: true, Hidden: func(_ *rx.Track, values func(string) string) bool { return values("kind") != "other" }}, Binding: widgets.BindTypedField(other)},
					{Field: widgets.Field{Name: "range", Kind: widgets.FieldNumber, Label: kit.Lit("Range (mm)"), Min: limit(1), Max: limit(300), Default: "25"}, Binding: widgets.BindTypedField(rangeField.StringAdapter(func(s string) (float64, error) {
						if s == "" {
							return 0, nil
						}
						return strconv.ParseFloat(s, 64)
					}, func(v float64) string {
						if v == 0 {
							return ""
						}
						return strconv.FormatFloat(v, 'f', -1, 64)
					}))},
					{Field: widgets.Field{Name: "checked", Kind: widgets.FieldDate, Label: kit.Lit("Last checked")}, Binding: widgets.BindTypedField(checked)},
					{Field: widgets.Field{Name: "notes", Kind: widgets.FieldTextarea, Label: kit.Lit("Notes"), MaxLength: 200, Span: -1}, Binding: widgets.BindTypedField(notes)},
					{Field: widgets.Field{Name: "agree", Kind: widgets.FieldCheckbox, Label: kit.Lit("It has been zeroed"), Required: true, Span: -1}, Binding: widgets.BindTypedField(agree)},
				}}
			o = fields(o)
			if l.b("resetLabel") {
				o.ResetLabel = kit.Lit("Reset")
			}
			if l.b("cancelLabel") {
				o.CancelLabel = kit.Lit("Cancel")
			}
			if l.b("actions") {
				o.Actions = []widgets.Action{{ID: "later", Label: kit.Lit("Not now"), Variant: kit.Ghost, OnClick: func() { l.logf("Actions[later].OnClick()") }}}
			}
			if l.b("beforeActions") {
				o.BeforeActions = func(context.Context) h.Node {
					return h.P(ds.Muted, flush.Sheet(), h.Text(func(t *rx.Track) string {
						return "This gauge will read up to " + strconv.FormatFloat(model.Value(t).Range, 'f', -1, 64) + " mm."
					}))
				}
			}
			o.StickyActions, o.HideSubmit = l.b("stickyActions"), l.b("hideSubmit")
			o.OnSubmit = func(_ context.Context, record gaugeFormRecord) error {
				if strings.EqualFold(record.Name, "taken") {
					return gaugeNameTakenError{}
				}
				saved.Set(record.Name)
				if l.b("onSubmit") {
					l.logf("OnSubmit(name=" + strconv.Quote(record.Name) + ", kind=" + strconv.Quote(record.Kind) + ")")
				}
				return nil
			}
			if l.b("onInvalid") {
				o.OnInvalid = func(names []string) { l.logf("OnInvalid([" + strings.Join(names, " ") + "])") }
			}
			if l.b("onReset") {
				o.OnReset = func() { l.logf("OnReset()") }
			}
			if l.b("onCancel") {
				o.OnCancel = func() { l.logf("OnCancel()") }
			}
			if l.b("onChange") {
				log := l.logValue("OnChange")
				o.OnChange = func(name, value string) { log(name + "=" + value) }
			}
			return wide(widgets.Form(ctx, o), typedFormDemo(ctx), h.Div(h.Aria("live", "polite"), h.P(ds.Muted, flush.Sheet(), h.Text(func(t *rx.Track) string {
				if v := saved.Get(t); v != "" {
					return "Saved " + v + "."
				}
				return ""
			}))))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("title", "Title")
			g.str("text", "Text")
			g.add("Model", "formModel")
			if !g.has("fold") {
				g.add("Fields", gaugeFieldsCode)
			} else {
				g.add("Fields", strings.Replace(gaugeFieldsCode, `		{Field: widgets.Field{Name: "range"`, `		{Field: widgets.Field{Kind: widgets.FieldHeading, Label: kit.Lit("More about the gauge"), Fold: true}},
		{Field: widgets.Field{Name: "range"`, 1))
			}
			if v := g.val("rowGap"); v != "md" && v != "" {
				g.add("RowGap", "widgets.Gap("+strconv.Quote(v)+")")
			}
			if v := g.val("columnGap"); v != "md" && v != "" {
				g.add("ColumnGap", "widgets.Gap("+strconv.Quote(v)+")")
			}
			g.number("columns", "Columns", "1")
			g.yes("live", "Live")
			g.yes("errorSummary", "ErrorSummary")
			g.str("submitLabel", "SubmitLabel")
			if g.has("resetLabel") {
				g.add("ResetLabel", quote("Reset"))
			}
			if g.has("cancelLabel") {
				g.add("CancelLabel", quote("Cancel"))
			}
			if g.has("actions") {
				g.add("Actions", `[]widgets.Action{{ID: "later", Label: kit.Lit("Not now"), Variant: kit.Ghost, OnClick: func() { /* leave it for later */ }}}`)
			}
			g.yes("hideSubmit", "HideSubmit")
			g.yes("stickyActions", "StickyActions")
			if g.has("beforeActions") {
				g.add("BeforeActions", `func(ctx context.Context) h.Node {
		return h.P(h.Text(func(t *rx.Track) string {
			return "This gauge will read up to " + strconv.FormatFloat(formModel.Value(t).Range, 'f', -1, 64) + " mm."
		}))
	}`)
			}
			if g.has("busy") {
				g.add("Busy", "rx.Const(true)")
			}
			g.on("OnSubmit", "func(ctx context.Context, record FormRecord) error { /* persist record using ctx */ return nil }")
			g.on("OnInvalid", "func(names []string) { /* the fields to fix */ }")
			g.on("OnReset", "func() { /* cleared */ }")
			g.on("OnCancel", "func() { /* leave the form */ }")
			g.on("OnChange", "func(name, value string) { /* as the user types */ }")
			return gaugeModelCode + g.call("Form", "FormOpts[FormRecord]")
		})
}

const gaugeModelCode = `type FormRecord struct {
    Name, Email, Kind, Other, Checked, Notes string
    Range float64
    Agree bool
}
formModel := validate.NewTypedForm(ctx, FormRecord{Range: 25})
name := validate.RegisterField(formModel, "name", rx.NewLens(func(v FormRecord) string { return v.Name }, func(v *FormRecord, s string) { v.Name = s })).StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s })
email := validate.RegisterField(formModel, "email", rx.NewLens(func(v FormRecord) string { return v.Email }, func(v *FormRecord, s string) { v.Email = s })).StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s })
kind := validate.RegisterField(formModel, "kind", rx.NewLens(func(v FormRecord) string { return v.Kind }, func(v *FormRecord, s string) { v.Kind = s })).StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s })
other := validate.RegisterField(formModel, "other", rx.NewLens(func(v FormRecord) string { return v.Other }, func(v *FormRecord, s string) { v.Other = s })).StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s })
rangeField := validate.RegisterField(formModel, "range", rx.NewLens(func(v FormRecord) float64 { return v.Range }, func(v *FormRecord, n float64) { v.Range = n }))
checked := validate.RegisterField(formModel, "checked", rx.NewLens(func(v FormRecord) string { return v.Checked }, func(v *FormRecord, s string) { v.Checked = s })).StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s })
notes := validate.RegisterField(formModel, "notes", rx.NewLens(func(v FormRecord) string { return v.Notes }, func(v *FormRecord, s string) { v.Notes = s })).StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s })
agree := validate.RegisterField(formModel, "agree", rx.NewLens(func(v FormRecord) bool { return v.Agree }, func(v *FormRecord, b bool) { v.Agree = b })).StringAdapter(func(s string) (bool, error) { return s == "true", nil }, func(b bool) string {
	if b {
		return "true"
	}
	return ""
})
`

const gaugeFieldsCode = `[]widgets.FormField[FormRecord]{
		{Field: widgets.Field{Name: "name", Label: kit.Lit("Name"), Required: true, MinLength: 3}, Binding: widgets.BindTypedField(name)},
		{Field: widgets.Field{Name: "email", Kind: widgets.FieldEmail, Label: kit.Lit("Keeper's email"), Required: true, Autocomplete: "email"}, Binding: widgets.BindTypedField(email)},
		{Field: widgets.Field{Name: "kind", Kind: widgets.FieldSelect, Label: kit.Lit("Kind"), Placeholder: kit.Lit("Choose one"), Required: true,
			Options: []kit.Option{{Value: "dial", Label: kit.Lit("Dial indicator")}, {Value: "caliper", Label: kit.Lit("Caliper")}, {Value: "other", Label: kit.Lit("Other")}}}, Binding: widgets.BindTypedField(kind)},
		{Field: widgets.Field{Name: "other", Label: kit.Lit("Which kind?"), Required: true, Hidden: func(_ *rx.Track, values func(string) string) bool { return values("kind") != "other" }}, Binding: widgets.BindTypedField(other)},
		{Field: widgets.Field{Name: "range", Kind: widgets.FieldNumber, Label: kit.Lit("Range (mm)"), Min: kit.F(1), Max: kit.F(300), Default: "25"}, Binding: widgets.BindTypedField(rangeField.StringAdapter(func(s string) (float64, error) {
			if s == "" {
				return 0, nil
			}
			return strconv.ParseFloat(s, 64)
		}, func(v float64) string {
			if v == 0 {
				return ""
			}
			return strconv.FormatFloat(v, 'f', -1, 64)
		}))},
		{Field: widgets.Field{Name: "checked", Kind: widgets.FieldDate, Label: kit.Lit("Last checked")}, Binding: widgets.BindTypedField(checked)},
		{Field: widgets.Field{Name: "notes", Kind: widgets.FieldTextarea, Label: kit.Lit("Notes"), MaxLength: 200, Span: -1}, Binding: widgets.BindTypedField(notes)},
		{Field: widgets.Field{Name: "agree", Kind: widgets.FieldCheckbox, Label: kit.Lit("It has been zeroed"), Required: true, Span: -1}, Binding: widgets.BindTypedField(agree)},
	}`

func calendarLabPlacement(name string) a11y.Placement {
	return map[string]a11y.Placement{
		"bottom-start": a11y.BottomStart, "bottom": a11y.Bottom, "bottom-end": a11y.BottomEnd,
		"top-start": a11y.TopStart, "top": a11y.Top, "top-end": a11y.TopEnd,
		"right-start": a11y.RightStart, "right": a11y.Right, "right-end": a11y.RightEnd,
		"left-start": a11y.LeftStart, "left": a11y.Left, "left-end": a11y.LeftEnd,
	}[name]
}

type typedFormLabRecord struct {
	Limit     float64
	Confirmed bool
	Checked   string
}

type gaugeFormRecord struct {
	Name, Email, Kind, Other, Checked, Notes string
	Range                                    float64
	Agree                                    bool
}

type gaugeNameTakenError struct{}

func (gaugeNameTakenError) Error() string { return "that gauge name is already in use" }

func (gaugeNameTakenError) FieldErrors() map[string]string {
	return map[string]string{"name": "A gauge already has that name."}
}

func typedFormDemo(ctx context.Context) h.Node {
	model := validate.NewTypedForm(ctx, typedFormLabRecord{Limit: 25, Confirmed: true, Checked: "2026-12-20"})
	limit := validate.RegisterField(model, "limit", rx.NewLens(func(v typedFormLabRecord) float64 { return v.Limit }, func(v *typedFormLabRecord, n float64) { v.Limit = n }))
	confirmed := validate.RegisterField(model, "confirmed", rx.NewLens(func(v typedFormLabRecord) bool { return v.Confirmed }, func(v *typedFormLabRecord, b bool) { v.Confirmed = b }))
	checked := validate.RegisterField(model, "checked", rx.NewLens(func(v typedFormLabRecord) string { return v.Checked }, func(v *typedFormLabRecord, s string) { v.Checked = s }))
	limitBinding := widgets.BindTypedField(validate.FloatFieldAdapter(limit))
	confirmedBinding := widgets.BindTypedField(confirmed.StringAdapter(func(s string) (bool, error) { return s == "true", nil }, func(v bool) string {
		if v {
			return "true"
		}
		return ""
	}))
	dateBinding := widgets.BindTypedField(checked.StringAdapter(func(s string) (string, error) { return s, nil }, func(s string) string { return s }))
	fields := []widgets.FormField[typedFormLabRecord]{
		{Field: widgets.Field{Name: "limit", Kind: widgets.FieldNumber, Label: kit.Msg("lab.record.limit"), Required: true}, Binding: limitBinding},
		{Field: widgets.Field{Name: "confirmed", Kind: widgets.FieldCheckbox, Label: kit.Msg("lab.record.confirmed")}, Binding: confirmedBinding},
		{Field: widgets.Field{Name: "checked", Kind: widgets.FieldDate, Label: kit.Msg("lab.record.date")}, Binding: dateBinding},
	}
	saved := rx.New("")
	return h.Div(widgets.Form(ctx, widgets.FormOpts[typedFormLabRecord]{
		Common: kit.Common{ID: "demo-typed-record"}, Model: model, Fields: fields,
		Title: kit.Msg("lab.record.title"), Text: kit.Msg("lab.record.hint"), Columns: 3, ErrorSummary: true,
		ResetLabel: kit.Msg("lab.record.reset"),
		OnReset:    func() { saved.Set("") },
		OnChange:   func(string, string) { saved.Set("") },
		OnSubmit: func(ctx context.Context, record typedFormLabRecord) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			saved.Set(strconv.FormatFloat(record.Limit, 'f', -1, 64))
			return nil
		},
	}), h.Div(ds.Muted, h.ID("demo-typed-result"), h.Role("status"),
		h.If(func(t *rx.Track) bool { return saved.Get(t) != "" }, func(ctx context.Context) h.Node {
			return h.Span(kit.Msg("lab.record.saved").Node(ctx), h.T(" "), h.Text(saved.Get))
		})))
}

// weekStartParam is the parameter of the calendars' WeekStart option.
func weekStartParam() *param {
	return choose("weekStart", "WeekStart", "nil", "nil", "Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday")
}

// weekStart is the picked first day of the week, or nil.
func (l *lab) weekStart() *time.Weekday {
	for d := time.Sunday; d <= time.Saturday; d++ {
		if d.String() == l.s("weekStart") {
			return &d
		}
	}
	return nil
}

// weekStart writes the WeekStart field when a day is picked.
func (g *source) weekStart() {
	if day := g.val("weekStart"); day != "nil" {
		g.add("WeekStart", "func() *time.Weekday { d := time."+day+"; return &d }()")
	}
}

func calendarLab() *lab {
	params := []*param{
		content("label", "Label", "Calibration date"),
		content("value", "Value", "2026-12-19"),
		toggle("clearable", "Clearable", true),
		toggle("agenda", "Agenda view", false),
		toggle("readOnly", "Read only", false),
		toggle("popup", "Popup", false),
		toggle("fluid", "Fluid", false),
		toggle("monday", "Monday", true),
		weekStartParam(),
		toggle("weekSummary", "Week summary", false),
		toggle("dayMetaFn", "DayMetaFn", false),
		choose("placement", "Placement", "bottom-start", "bottom-start", "bottom", "bottom-end", "top-start", "top", "top-end", "right-start", "right", "right-end", "left-start", "left", "left-end").in("appearance"),
		flagParam("range", "Min and Max", false, true).in("rules"),
		flagParam("off", "Off: weekends", false, true).in("rules"),
	}
	weekend := func(d a11y.CalendarDate) bool {
		day := time.Date(d.Year, d.Month, d.Day, 12, 0, 0, 0, time.UTC).Weekday()
		return day == time.Saturday || day == time.Sunday
	}
	return widgetLab("input", "calendar", "Calendar", events(params, "OnChange"),
		func(ctx context.Context, l *lab) h.Node {
			view := rx.New(widgets.CalendarGrid)
			month := rx.New("2026-12-01")
			today := a11y.CalendarDate{Year: 2026, Month: time.December, Day: 19}
			o := widgets.CalendarOpts{Common: demo(l), Label: l.text("label"), Popup: l.b("popup"), Fluid: l.b("fluid"), Monday: l.b("monday"), WeekStart: l.weekStart(), Clearable: l.b("clearable"), Placement: calendarLabPlacement(l.s("placement")), ReadOnly: l.b("readOnly"), View: view, Month: month, Today: &today,
				Events: []widgets.CalendarEvent{
					{ID: "calibration", Date: "2026-12-19", Label: kit.Msg("wg.calendar.sample.calibration")},
					{ID: "inspection", Date: "2026-12-19", Label: kit.Msg("wg.calendar.sample.inspection")},
					{ID: "handoff", Date: "2026-12-22", Label: kit.Msg("wg.calendar.sample.handoff")},
				},
				DayMeta: func(d a11y.CalendarDate) widgets.CalendarDayMeta {
					if d.ISO() == "2026-12-19" {
						return widgets.CalendarDayMeta{Label: kit.Msg("wg.calendar.scheduled"), Count: 2}
					}
					return widgets.CalendarDayMeta{}
				},
				DayContent: func(_ context.Context, d a11y.CalendarDate) h.Node {
					if d.ISO() == "2026-12-19" {
						return h.Span(ds.Muted, h.T("\u00b7"))
					}
					return h.Span()
				}}
			o.ClearLabel = kit.Msg("wg.calendar.clear")
			o.FormatDate = func(_ context.Context, d a11y.CalendarDate) kit.Text {
				return kit.Lit(strconv.Itoa(d.Day) + " " + kit.Msg("wg.month."+strconv.Itoa(int(d.Month))).Resolve(ctx) + " " + strconv.Itoa(d.Year))
			}
			value := l.s("value")
			if _, ok := a11y.ParseISO(value); !ok {
				value = ""
			}
			o.Value = rx.New(value)
			if l.b("range") {
				o.Min, o.Max = "2026-12-07", "2027-01-15"
			}
			if l.b("off") {
				o.Off = weekend
			}
			if l.b("agenda") {
				view.Set(widgets.CalendarAgenda)
			}
			if l.b("onChange") {
				o.OnChange = l.logValue("OnChange")
			}
			if l.b("weekSummary") {
				o.WeekContent = func(_ context.Context, _ a11y.CalendarDate) h.Node { return h.T("in 1,240, out 860") }
			}
			if !l.b("dayMetaFn") {
				if o.Fluid {
					return wide(widgets.Calendar(ctx, o))
				}
				return widgets.Calendar(ctx, o)
			}
			// The count is data that changes while the calendar stays on screen.
			planned := rx.New(1)
			o.DayMeta = nil
			o.DayMetaFn = func(t *rx.Track, d a11y.CalendarDate) widgets.CalendarDayMeta {
				if d.ISO() == "2026-12-10" {
					return widgets.CalendarDayMeta{Count: planned.Get(t)}
				}
				return widgets.CalendarDayMeta{}
			}
			return h.Div(ds.ColStack, widgets.Calendar(ctx, o),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm}, Variant: kit.Secondary, Label: kit.Msg("w.calendar.plan"), OnClick: func() { planned.Set(planned.Peek() + 1) }}))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			value := g.val("value")
			if _, ok := a11y.ParseISO(value); !ok {
				value = ""
			}
			g.add("Value", "rx.New("+strconv.Quote(value)+")")
			g.yes("clearable", "Clearable")
			g.yes("readOnly", "ReadOnly")
			g.add("Month", `rx.New("2026-12-01")`)
			g.add("Today", "&a11y.CalendarDate{Year: 2026, Month: time.December, Day: 19}")
			if g.has("range") {
				g.add("Min", `"2026-12-07"`)
				g.add("Max", `"2027-01-15"`)
			}
			g.yes("monday", "Monday")
			g.weekStart()
			if g.has("weekSummary") {
				g.add("WeekContent", "func(ctx context.Context, first a11y.CalendarDate) h.Node { return h.T(\"in 1,240, out 860\") }")
			}
			if g.has("off") {
				g.add("Off", "func(d a11y.CalendarDate) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }")
			}
			g.yes("popup", "Popup")
			g.yes("fluid", "Fluid")
			g.add("Events", "[]widgets.CalendarEvent{{ID: \"calibration\", Date: \"2026-12-19\", Label: kit.Msg(\"wg.calendar.sample.calibration\")}, {ID: \"inspection\", Date: \"2026-12-19\", Label: kit.Msg(\"wg.calendar.sample.inspection\")}, {ID: \"handoff\", Date: \"2026-12-22\", Label: kit.Msg(\"wg.calendar.sample.handoff\")}}")
			viewValue := "rx.New(widgets.CalendarGrid)"
			if g.has("agenda") {
				viewValue = "rx.New(widgets.CalendarAgenda)"
			}
			g.add("View", viewValue)
			if g.has("dayMetaFn") {
				g.add("DayMetaFn", `func() func(*rx.Track, a11y.CalendarDate) widgets.CalendarDayMeta {
		planned := rx.New(1) // your own data; the day follows it
		return func(t *rx.Track, d a11y.CalendarDate) widgets.CalendarDayMeta {
			if d.ISO() == "2026-12-10" { return widgets.CalendarDayMeta{Count: planned.Get(t)} }
			return widgets.CalendarDayMeta{}
		}
	}()`)
			} else {
				g.add("DayMeta", "func(d a11y.CalendarDate) widgets.CalendarDayMeta { if d.ISO() == \"2026-12-19\" { return widgets.CalendarDayMeta{Label: kit.Msg(\"wg.calendar.scheduled\"), Count: 2} }; return widgets.CalendarDayMeta{} }")
			}
			g.add("DayContent", "func(ctx context.Context, d a11y.CalendarDate) h.Node { if d.ISO() == \"2026-12-19\" { return h.Span(ds.Muted, h.T(\"\\u00b7\")) }; return h.Span() }")
			g.add("FormatDate", "func(ctx context.Context, d a11y.CalendarDate) kit.Text { return kit.Lit(strconv.Itoa(d.Day) + \" \" + kit.Msg(\"wg.month.\"+strconv.Itoa(int(d.Month))).Resolve(ctx) + \" \" + strconv.Itoa(d.Year)) }")
			placement := map[string]string{
				"bottom-start": "a11y.BottomStart", "bottom": "a11y.Bottom", "bottom-end": "a11y.BottomEnd",
				"top-start": "a11y.TopStart", "top": "a11y.Top", "top-end": "a11y.TopEnd",
				"right-start": "a11y.RightStart", "right": "a11y.Right", "right-end": "a11y.RightEnd",
				"left-start": "a11y.LeftStart", "left": "a11y.Left", "left-end": "a11y.LeftEnd",
			}[g.val("placement")]
			g.add("Placement", placement)
			g.on("OnChange", "func(date string) { /* the day picked */ }")
			return g.call("Calendar", "CalendarOpts")
		})
}

func tagInputLab() *lab {
	params := []*param{
		content("label", "Label", "Tags"),
		content("placeholder", "Placeholder", "Add a tag"),
		choose("max", "Max", "0", "0", "3", "6"),
		toggle("suggestions", "Suggestions", true),
		flagParam("allowDuplicates", "AllowDuplicates", false, true).in("rules"),
		flagParam("validate", "Validate: 2 or more letters", true, true).in("rules"),
		flagParam("readOnly", "ReadOnly", false, false).in("states"),
		choose("chipGap", "Chip spacing", "default", "default", "small", "medium", "large"),
	}
	return widgetLab("input", "taginput", "TagInput", events(params, "OnChange", "OnRemove"),
		func(ctx context.Context, l *lab) h.Node {
			start := []string{"bench", "metric"}
			tags := rx.NewEqual(start, func(a, b []string) bool { return strings.Join(a, "\x00") == strings.Join(b, "\x00") })
			o := widgets.TagInputOpts{Common: demo(l), Label: l.text("label"), Placeholder: l.text("placeholder"), Tags: tags, Max: l.num("max"),
				AllowDuplicates: l.b("allowDuplicates"), ReadOnly: l.bFn("readOnly")}
			switch l.s("chipGap") {
			case "small":
				o.ChipGap = widgets.TagChipGapSmall
			case "medium":
				o.ChipGap = widgets.TagChipGapMedium
			case "large":
				o.ChipGap = widgets.TagChipGapLarge
			}
			if l.b("suggestions") {
				o.Suggestions = []string{"bench", "metric", "imperial", "reference", "retired"}
			}
			if l.b("validate") {
				o.Validate = func(tag string) kit.Text {
					if len([]rune(tag)) < 2 {
						return kit.Lit("Use two letters or more.")
					}
					return kit.Text{}
				}
			}
			if l.b("onChange") {
				o.OnChange = func(tags []string) { l.logf("OnChange([" + strings.Join(tags, " ") + "])") }
			}
			if l.b("onRemove") {
				o.OnRemove = func(i int, tag string) { l.logf("OnRemove(" + strconv.Itoa(i) + ", " + strconv.Quote(tag) + ")") }
			}
			return wide(widgets.TagInput(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Tags", "tags // *rx.Signal[[]string]")
			g.str("placeholder", "Placeholder")
			g.number("max", "Max", "0")
			g.yes("allowDuplicates", "AllowDuplicates")
			if g.has("suggestions") {
				g.add("Suggestions", `[]string{"bench", "metric", "imperial", "reference", "retired"}`)
			}
			if g.val("chipGap") != "" {
				gaps := map[string]string{"small": "widgets.TagChipGapSmall", "medium": "widgets.TagChipGapMedium", "large": "widgets.TagChipGapLarge"}
				if value := gaps[g.val("chipGap")]; value != "" {
					g.add("ChipGap", value)
				}
			}
			g.add("ReadOnly", "readOnly // rx.Getter[bool]")
			if g.has("validate") {
				g.add("Validate", "func(tag string) kit.Text { if len([]rune(tag)) < 2 { return kit.Lit(\"Use two letters or more.\") }; return kit.Text{} }")
			}
			g.on("OnChange", "func(tags []string) { /* the new list */ }")
			g.on("OnRemove", "func(index int, tag string) { /* this occurrence was removed */ }")
			return g.call("TagInput", "TagInputOpts")
		})
}
