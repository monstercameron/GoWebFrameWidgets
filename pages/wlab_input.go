package pages

// Labs for the widgets that take input.

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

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
		toggle("resetLabel", "ResetLabel", true),
		toggle("cancelLabel", "CancelLabel", false),
		flagParam("live", "Live", false, true).in("behaviour"),
		flagParam("errorSummary", "ErrorSummary", true, true).in("behaviour"),
		flagParam("busy", "Busy", false, false).in("states"),
	}
	return widgetLab("input", "form", "Form", events(params, "OnSubmit", "OnInvalid", "OnReset", "OnCancel", "OnChange"),
		func(ctx context.Context, l *lab) h.Node {
			limit := func(v float64) *float64 { return kit.F(v) }
			saved := rx.New("")
			o := widgets.FormOpts{Common: demo(l), Title: l.text("title"), Text: l.text("text"), SubmitLabel: l.text("submitLabel"), Columns: l.num("columns"),
				Live: l.b("live"), ErrorSummary: l.b("errorSummary"), Busy: l.bFn("busy"), Fields: []widgets.Field{
					{Name: "name", Label: kit.Lit("Name"), Required: true, MinLength: 3},
					{Name: "email", Kind: widgets.FieldEmail, Label: kit.Lit("Keeper's email"), Required: true, Autocomplete: "email"},
					{Name: "kind", Kind: widgets.FieldSelect, Label: kit.Lit("Kind"), Placeholder: kit.Lit("Choose one"), Required: true,
						Options: []kit.Option{{Value: "dial", Label: kit.Lit("Dial indicator")}, {Value: "caliper", Label: kit.Lit("Caliper")}, {Value: "other", Label: kit.Lit("Other")}}},
					{Name: "other", Label: kit.Lit("Which kind?"), Required: true, Hidden: func(_ *rx.Track, values func(string) string) bool { return values("kind") != "other" }},
					{Name: "range", Kind: widgets.FieldNumber, Label: kit.Lit("Range (mm)"), Min: limit(1), Max: limit(300), Default: "25"},
					{Name: "checked", Kind: widgets.FieldDate, Label: kit.Lit("Last checked")},
					{Name: "notes", Kind: widgets.FieldTextarea, Label: kit.Lit("Notes"), MaxLength: 200, Span: -1},
					{Name: "agree", Kind: widgets.FieldCheckbox, Label: kit.Lit("It has been zeroed"), Required: true, Span: -1},
				}}
			if l.b("resetLabel") {
				o.ResetLabel = kit.Lit("Reset")
			}
			if l.b("cancelLabel") {
				o.CancelLabel = kit.Lit("Cancel")
			}
			o.OnSubmit = func(values map[string]string) map[string]kit.Text {
				if strings.EqualFold(values["name"], "taken") {
					return map[string]kit.Text{"name": kit.Lit("A gauge already has that name.")}
				}
				saved.Set(values["name"])
				if l.b("onSubmit") {
					l.logf("OnSubmit(name=" + strconv.Quote(values["name"]) + ", kind=" + strconv.Quote(values["kind"]) + ")")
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
			return wide(widgets.Form(ctx, o), h.Div(h.Aria("live", "polite"), h.P(ds.Muted, flush.Sheet(), h.Text(func(t *rx.Track) string {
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
			g.add("Fields", "[]widgets.Field{\n\t\t{Name: \"name\", Label: kit.Lit(\"Name\"), Required: true, MinLength: 3},\n\t\t{Name: \"email\", Kind: widgets.FieldEmail, Label: kit.Lit(\"Keeper's email\"), Required: true},\n\t\t{Name: \"kind\", Kind: widgets.FieldSelect, Label: kit.Lit(\"Kind\"), Options: kinds},\n\t\t{Name: \"range\", Kind: widgets.FieldNumber, Label: kit.Lit(\"Range (mm)\"), Min: kit.F(1), Max: kit.F(300), Default: \"25\"},\n\t\t{Name: \"notes\", Kind: widgets.FieldTextarea, Label: kit.Lit(\"Notes\"), Span: -1},\n\t}")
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
			g.add("Busy", "busy // rx.Getter[bool]")
			g.on("OnSubmit", "func(values map[string]string) map[string]kit.Text { return nil /* or errors by field */ }")
			g.on("OnInvalid", "func(names []string) { /* the fields to fix */ }")
			g.on("OnReset", "func() { /* cleared */ }")
			g.on("OnCancel", "func() { /* leave the form */ }")
			g.on("OnChange", "func(name, value string) { /* as the user types */ }")
			return g.call("Form", "FormOpts")
		})
}

func calendarLab() *lab {
	params := []*param{
		content("label", "Label", "Calibration date"),
		content("value", "Value", "2026-12-19"),
		toggle("popup", "Popup", false),
		toggle("monday", "Monday", true),
		flagParam("range", "Min and Max", false, true).in("rules"),
		flagParam("off", "Off: weekends", false, true).in("rules"),
	}
	weekend := func(d a11y.CalendarDate) bool {
		day := time.Date(d.Year, d.Month, d.Day, 12, 0, 0, 0, time.UTC).Weekday()
		return day == time.Saturday || day == time.Sunday
	}
	return widgetLab("input", "calendar", "Calendar", events(params, "OnChange"),
		func(ctx context.Context, l *lab) h.Node {
			o := widgets.CalendarOpts{Common: demo(l), Label: l.text("label"), Popup: l.b("popup"), Monday: l.b("monday")}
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
			if l.b("onChange") {
				o.OnChange = l.logValue("OnChange")
			}
			return widgets.Calendar(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			value := "date // *rx.Signal[string]"
			if _, ok := a11y.ParseISO(g.val("value")); ok {
				value += ", now " + g.val("value")
			}
			g.add("Value", value)
			if g.has("range") {
				g.add("Min", `"2026-12-07"`)
				g.add("Max", `"2027-01-15"`)
			}
			g.yes("monday", "Monday")
			if g.has("off") {
				g.add("Off", "isWeekend // func(a11y.CalendarDate) bool")
			}
			g.yes("popup", "Popup")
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
	}
	return widgetLab("input", "taginput", "TagInput", events(params, "OnChange"),
		func(ctx context.Context, l *lab) h.Node {
			start := []string{"bench", "metric"}
			tags := rx.NewEqual(start, func(a, b []string) bool { return strings.Join(a, "\x00") == strings.Join(b, "\x00") })
			o := widgets.TagInputOpts{Common: demo(l), Label: l.text("label"), Placeholder: l.text("placeholder"), Tags: tags, Max: l.num("max"),
				AllowDuplicates: l.b("allowDuplicates"), ReadOnly: l.bFn("readOnly")}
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
				g.add("Suggestions", `[]string{"bench", "metric", "imperial"}`)
			}
			g.add("ReadOnly", "readOnly // rx.Getter[bool]")
			if g.has("validate") {
				g.add("Validate", "func(tag string) kit.Text { /* the zero Text accepts it */ return kit.Text{} }")
			}
			g.on("OnChange", "func(tags []string) { /* the new list */ }")
			return g.call("TagInput", "TagInputOpts")
		})
}
