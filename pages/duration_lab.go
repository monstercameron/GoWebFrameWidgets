package pages

import (
	"context"
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// durationLab demonstrates elapsed time beyond a calendar day and fractional seconds.
func durationLab() *lab {
	return newLab("duration", "Duration", []*param{
		textParam("label", "Label", "Elapsed time", false).in("content"),
		textParam("name", "Name", "elapsed", true).in("content"),
		choiceParam("preset", "Value", "27h", true, "27h", "90m", "1.25s").in("content"),
		flagParam("required", "Required", false, true).in("states"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		textParam("error", "Error", "Enter a valid duration within the allowed range.", false).in("states"),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		initial, _ := time.ParseDuration(l.s("preset"))
		value := rx.New(initial)
		min, max, step := 0*time.Second, 48*time.Hour, 250*time.Millisecond
		o := kit.DurationFieldOpts{Common: l.common(), Label: l.text("label"), Name: l.s("name"), Value: value, Min: &min, Max: &max, Step: step,
			Presets:  []kit.DurationPreset{{Value: 27 * time.Hour, Label: kit.Lit("27 hours")}, {Value: 90 * time.Minute, Label: kit.Lit("90 minutes")}, {Value: 1250 * time.Millisecond, Label: kit.Lit("1.25 seconds")}},
			Required: l.b("required"), Invalid: l.bFn("invalid"), Error: l.text("error")}
		if l.b("onInput") {
			o.OnInput = l.logValue("OnInput")
		}
		if l.b("onChange") {
			o.OnChange = func(v time.Duration) { l.logValue("OnChange")(v.String()) }
		}
		return h.Div(ds.ColStack, kit.DurationField(ctx, o), readout(ctx, func(t *rx.Track) string { return value.Get(t).String() }))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Name", strconv.Quote(l.sT(t, "name")))
		g.add("Value", "value // *rx.Signal[time.Duration]")
		g.add("Min", "&minimum")
		g.add("Max", "&maximum")
		g.add("Step", "250 * time.Millisecond")
		g.add("Presets", `[]kit.DurationPreset{{Value: 27 * time.Hour, Label: kit.Lit("27 hours")}, {Value: 90 * time.Minute, Label: kit.Lit("90 minutes")}}`)
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		g.add("Invalid", "invalid // rx.Getter[bool]")
		g.add("Error", quote(l.sT(t, "error")))
		l.addCallback(t, g, "onInput", "OnInput", "func(value string) { /* each edit */ }")
		l.addCallback(t, g, "onChange", "OnChange", "func(value time.Duration) { /* accepted commit */ }")
		return "minimum, maximum := time.Duration(0), 48*time.Hour\n" + g.render("kit.DurationField(ctx, kit.DurationFieldOpts")
	})
}
