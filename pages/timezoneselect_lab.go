package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// timeZoneSelectLab demonstrates IANA search and reference-instant offsets.
func timeZoneSelectLab() *lab {
	return newLab("timezoneselect", "TimeZoneSelect", []*param{
		textParam("label", "Label", "Meeting time zone", false).in("content"),
		choiceParam("reference", "ReferenceInstant", "1793512800", true, "1793512800", "1782864000").in("content"),
		choiceParam("initial", "Value", "America/New_York", true, "America/New_York", "Europe/London", "Asia/Tokyo", "Australia/Sydney").in("content"),
		flagParam("required", "Required", false, true).in("states"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		textParam("error", "Error", "Choose a time zone to continue.", false).in("states"),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		instant, _ := strconv.ParseInt(l.s("reference"), 10, 64)
		zones := []kit.TimeZone{
			{ID: "America/New_York", Name: kit.Lit("New York"), OffsetAt: func(at int64) int {
				if at == 1793512800 {
					return -5 * 3600
				}
				return -4 * 3600
			}},
			{ID: "Europe/London", Name: kit.Lit("London"), OffsetAt: func(at int64) int {
				if at == 1793512800 {
					return 0
				}
				return 3600
			}},
			{ID: "Asia/Tokyo", Name: kit.Lit("Tokyo"), OffsetAt: func(int64) int { return 9 * 3600 }},
			{ID: "Australia/Sydney", Name: kit.Lit("Sydney"), OffsetAt: func(at int64) int {
				if at == 1793512800 {
					return 11 * 3600
				}
				return 10 * 3600
			}},
		}
		value := rx.New(l.s("initial"))
		o := kit.TimeZoneSelectOpts{Common: l.common(), Label: l.text("label"), Value: value, Zones: zones, ReferenceInstant: instant, Required: l.b("required"), Invalid: l.bFn("invalid"), Error: l.text("error")}
		if l.b("onInput") {
			o.OnInput = l.logValue("OnInput")
		}
		if l.b("onChange") {
			o.OnChange = l.logValue("OnChange")
		}
		return h.Div(ds.ColStack, kit.TimeZoneSelect(ctx, o), readout(ctx, func(t *rx.Track) string { return value.Get(t) }))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "zoneID // *rx.Signal[string]")
		g.add("Zones", `[]kit.TimeZone{{ID: "America/New_York", Name: kit.Lit("New York"), OffsetAt: func(unix int64) int { if unix == 1793512800 { return -5 * 60 * 60 }; return -4 * 60 * 60 }}, {ID: "Europe/London", Name: kit.Lit("London"), OffsetAt: func(unix int64) int { if unix == 1793512800 { return 0 }; return 60 * 60 }}}`)
		g.add("ReferenceInstant", l.sT(t, "reference"))
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		if l.bT(t, "invalid") {
			g.add("Invalid", "invalid // rx.Getter[bool]")
			g.add("Error", quote(l.sT(t, "error")))
		}
		l.addCallback(t, g, "onInput", "OnInput", "func(query string) { /* update search hints */ }")
		l.addCallback(t, g, "onChange", "OnChange", "func(ianaID string) { /* store the zone identifier */ }")
		return g.render("kit.TimeZoneSelect(ctx, kit.TimeZoneSelectOpts")
	})
}

// timeZoneSelectReferenceRows documents every TimeZoneSelect option.
func timeZoneSelectReferenceRows() map[string][]refRow {
	return map[string][]refRow{"timezoneselect": {
		{"Label", "kit.Text", "kit.Msg(\"kit.timezone.label\")", "Visible field label and accessible name.", "label"},
		{"Value", "*rx.Signal[string]", "empty", "Selected IANA zone identifier.", "initial"},
		{"Zones", "[]kit.TimeZone", "nil", "Application-provided zone identifiers, display names and offset functions.", ""},
		{"ReferenceInstant", "int64", "0", "Unix seconds passed to each zone's OffsetAt function.", "reference"},
		{"Required", "bool", "false", "Marks a selection as required.", "required"},
		{"Invalid", "rx.Getter[bool]", "nil", "Reactive invalid state exposed to assistive technology.", "invalid"},
		{"Error", "kit.Text", "none", "Localized feedback shown while Invalid is true.", "error"},
		{"OnInput", "func(string)", "nil", "Called as the search query changes.", "onInput"},
		{"OnChange", "func(string)", "nil", "Called with the chosen IANA identifier.", "onChange"},
	}}
}
