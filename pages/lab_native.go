package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/device"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// readout shows a control's current value under its preview.
func readout(ctx context.Context, get func(t *rx.Track) string) h.Node {
	return h.P(ds.Muted, kit.Msg("lab.value").Node(ctx), h.T(" "), h.Span(ds.TNum, h.Text(get)))
}

func floatOf(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

// optFloat parses an optional bound; empty means none.
func optFloat(s string) *float64 {
	if s == "" {
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return nil
	}
	return &v
}

// ---- Date and time -----------------------------------------------------------

func dateLab() *lab {
	return newLab("date", "Date & time", []*param{
		textParam("label", "Label", "Appointment", false).in("content"),
		choiceParam("kind", "Kind", "date", true, "date", "time", "datetime-local", "month", "week").in("content"),
		textParam("min", "Min", "", true).in("range"),
		textParam("max", "Max", "", true).in("range"),
		textParam("step", "Step", "", true).in("range"),
		flagParam("required", "Required", false, true).in("states"),
		flagParam("readOnly", "ReadOnly", false, false).in("states"),
		flagParam("clearable", "Clearable", true, true).in("states"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		textParam("error", "Error", "Pick a date in range.", false).in("states"),
		callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := rx.New("")
		o := kit.DateFieldOpts{Common: l.common(), Label: l.text("label"), Kind: kit.DateKind(l.s("kind")), Value: v,
			Min: l.s("min"), Max: l.s("max"), Step: l.s("step"), Required: l.b("required"), ReadOnly: l.bFn("readOnly"), Clearable: l.b("clearable"),
			Invalid: l.bFn("invalid"), Error: l.text("error")}
		if l.b("onChange") {
			o.OnChange = l.logValue("OnChange")
		}
		return h.Div(ds.ColStack,
			kit.DateField(ctx, o),
			readout(ctx, func(t *rx.Track) string { return strconv.Quote(v.Get(t)) }))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Kind", "kit.Date"+dateName(l.sT(t, "kind")))
		g.add("Value", "value // *rx.Signal[string], an ISO string")
		for _, f := range [][2]string{{"min", "Min"}, {"max", "Max"}, {"step", "Step"}} {
			if s := l.sT(t, f[0]); s != "" {
				g.add(f[1], strconv.Quote(s))
			}
		}
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		g.add("ReadOnly", "readOnly // rx.Getter[bool]")
		if l.bT(t, "clearable") {
			g.add("Clearable", "true")
		}
		g.add("Invalid", "invalid // rx.Getter[bool]")
		g.add("Error", quote(l.sT(t, "error")))
		l.addCallback(t, g, "onChange", "OnChange", "func(iso string) { /* picked, typed or cleared */ }")
		return g.render("kit.DateField(ctx, kit.DateFieldOpts")
	})
}

func dateName(kind string) string {
	switch kind {
	case "time":
		return "Clock"
	case "datetime-local":
		return "Local"
	case "month":
		return "Month"
	case "week":
		return "Week"
	}
	return "Day"
}

// ---- Number ------------------------------------------------------------------

func numberLab() *lab {
	return newLab("number", "Number", []*param{
		textParam("label", "Label", "Gap", false).in("content"),
		textParam("unit", "Unit", "mm", true).in("content"),
		textParam("min", "Min", "0", true).in("range"),
		textParam("max", "Max", "100", true).in("range"),
		choiceParam("step", "Step", "1", true, "0.1", "0.5", "1", "5", "10").in("range"),
		flagParam("steppers", "Steppers", true, true).in("content"),
		flagParam("rawValue", "RawValue", false, true).in("content"),
		flagParam("required", "Required", false, true).in("states"),
		flagParam("readOnly", "ReadOnly", false, false).in("states"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		textParam("error", "Error", "Enter a number in range.", false).in("states"),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := rx.New(10.0)
		o := kit.NumberFieldOpts{Common: l.common(), Label: l.text("label"), Value: v, Min: optFloat(l.s("min")), Max: optFloat(l.s("max")),
			Step: floatOf(l.s("step")), Steppers: l.b("steppers"), Required: l.b("required"), ReadOnly: l.bFn("readOnly"),
			Invalid: l.bFn("invalid"), Error: l.text("error")}
		display := func(t *rx.Track) string { return strconv.FormatFloat(v.Get(t), 'f', -1, 64) }
		if l.b("rawValue") {
			o.Value, o.RawValue = nil, rx.New("10")
			display = o.RawValue.Get
		}
		if l.b("onInput") {
			o.OnInput = l.logValue("OnInput")
		}
		if u := l.s("unit"); u != "" {
			o.Unit = kit.Lit(u)
		}
		if l.b("onChange") {
			o.OnChange = l.logNumber("OnChange")
		}
		return h.Div(ds.ColStack, kit.NumberField(ctx, o), readout(ctx, display))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		if l.bT(t, "rawValue") {
			g.add("RawValue", "raw // *rx.Signal[string]")
		} else {
			g.add("Value", "value // *rx.Signal[float64]")
		}
		if s := l.sT(t, "min"); optFloat(s) != nil {
			g.add("Min", "kit.F("+s+")")
		}
		if s := l.sT(t, "max"); optFloat(s) != nil {
			g.add("Max", "kit.F("+s+")")
		}
		if s := l.sT(t, "step"); s != "1" {
			g.add("Step", s)
		}
		if l.bT(t, "steppers") {
			g.add("Steppers", "true")
		}
		if u := l.sT(t, "unit"); u != "" {
			g.add("Unit", quote(u))
		}
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		g.add("ReadOnly", "readOnly // rx.Getter[bool]")
		g.add("Invalid", "invalid // rx.Getter[bool]")
		g.add("Error", quote(l.sT(t, "error")))
		l.addCallback(t, g, "onInput", "OnInput", "func(text string) { /* includes empty edits */ }")
		l.addCallback(t, g, "onChange", "OnChange", "func(value float64) { /* committed, within Min and Max */ }")
		return g.render("kit.NumberField(ctx, kit.NumberFieldOpts")
	})
}

// swatchTokens are the colours the colour lab offers as presets.
var swatchTokens = []string{"--fw-red", "--fw-blue", "--fw-emerald", "--fw-amber", "--fw-fg", "--fw-bg"}

// ---- Color -------------------------------------------------------------------

func colorLab() *lab {
	return newLab("color", "Color", []*param{
		textParam("label", "Label", "Accent", false).in("content"),
		textParam("initial", "Initial value", strings.ToLower(ds.Value("--fw-red")), true).in("content"),
		flagParam("showHex", "ShowHex", true, true).in("content"),
		flagParam("presets", "Presets", true, true).in("content"),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := rx.New(l.s("initial"))
		o := kit.ColorFieldOpts{Common: l.common(), Label: l.text("label"), Value: v, ShowHex: l.b("showHex")}
		if l.b("presets") {
			for _, name := range swatchTokens {
				o.Presets = append(o.Presets, strings.ToLower(ds.Value(name)))
			}
		}
		if l.b("onInput") {
			o.OnInput = l.logValue("OnInput")
		}
		if l.b("onChange") {
			o.OnChange = l.logValue("OnChange")
		}
		return kit.ColorField(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "value // *rx.Signal[string], #rrggbb")
		if l.bT(t, "showHex") {
			g.add("ShowHex", "true")
		}
		if l.bT(t, "presets") {
			var values []string
			for _, name := range swatchTokens {
				values = append(values, "ds.Value("+strconv.Quote(name)+")")
			}
			g.add("Presets", "[]string{"+strings.Join(values, ", ")+"}")
		}
		l.addCallback(t, g, "onInput", "OnInput", "func(hex string) { /* while the picker is open */ }")
		l.addCallback(t, g, "onChange", "OnChange", "func(hex string) { /* chosen */ }")
		return g.render("kit.ColorField(ctx, kit.ColorFieldOpts")
	})
}

// ---- File --------------------------------------------------------------------

// logFiles shows metadata only. A large selection should not flood the event log.
func (l *lab) logFiles(files []device.File) {
	var names []string
	for i, file := range files {
		if i == 3 {
			names = append(names, "…")
			break
		}
		names = append(names, strconv.Quote(file.Name)+" "+strconv.FormatInt(file.Size, 10)+" B "+file.Type)
	}
	l.logf("OnFiles(" + strings.Join(names, ", ") + ")")
}

func fileLab() *lab {
	return newLab("file", "File", []*param{
		textParam("name", "Name", "attachments", true).in("content"),
		textParam("label", "Label", "Attachments", false).in("content"),
		textParam("prompt", "Prompt", "", true).in("content"),
		choiceParam("accept", "Accept", "any", true, "any", "image/*", ".pdf", "audio/*,video/*").in("rules"),
		flagParam("multiple", "Multiple", true, true).in("rules"),
		choiceParam("capture", "Capture", "none", true, "none", "user", "environment").in("rules"),
		flagParam("required", "Required", false, true).in("rules"),
		callback("onChange", "OnChange"),
		callback("onFiles", "OnFiles"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.FileFieldOpts{Common: l.common(), Name: l.s("name"), Label: l.text("label"), Multiple: l.b("multiple"), Required: l.b("required")}
		if l.b("onFiles") {
			o.OnFiles = l.logFiles
		}
		if l.b("onChange") {
			o.OnChange = func(n int) { l.logf("OnChange(" + strconv.Itoa(n) + ")") }
		}
		if a := l.s("accept"); a != "any" {
			o.Accept = a
		}
		if c := l.s("capture"); c != "none" {
			o.Capture = c
		}
		if p := l.s("prompt"); p != "" {
			o.Prompt = kit.Lit(p)
		}
		return kit.FileField(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		if name := l.sT(t, "name"); name != "" {
			g.add("Name", strconv.Quote(name))
		}
		g.add("Label", quote(l.sT(t, "label")))
		if p := l.sT(t, "prompt"); p != "" {
			g.add("Prompt", quote(p))
		}
		if a := l.sT(t, "accept"); a != "any" {
			g.add("Accept", strconv.Quote(a))
		}
		if l.bT(t, "multiple") {
			g.add("Multiple", "true")
		}
		if c := l.sT(t, "capture"); c != "none" {
			g.add("Capture", strconv.Quote(c))
		}
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		l.addCallback(t, g, "onChange", "OnChange", "func(count int) { /* files chosen */ }")
		l.addCallback(t, g, "onFiles", "OnFiles", "func(files []device.File) { /* inspect metadata here, read bytes outside the handler */ }")
		return g.render("kit.FileField(ctx, kit.FileFieldOpts")
	})
}

// ---- Progress ----------------------------------------------------------------

func progressLab() *lab {
	return newLab("progress", "Progress", []*param{
		textParam("label", "Label", "Upload", false).in("content"),
		choiceParam("value", "Value", "40", false, "0", "20", "40", "60", "80", "100").in("content"),
		choiceParam("max", "Max", "100", true, "100", "200").in("content"),
		flagParam("indeterminate", "Indeterminate", false, true).in("states"),
		flagParam("showValue", "ShowValue", true, true).in("states"),
		flagParam("animate", "Animate (demo)", false, true).in("states"),
		callback("onValue", "Watch Value"),
		browser(onClick, true), browser(onPointer, true),
	}, func(ctx context.Context, l *lab) h.Node {
		max := floatOf(l.s("max"))
		ticker := rx.New(0.0)
		if l.b("animate") {
			rx.Every(ctx, ds.Duration("--fw-duration-fast"), func() {
				ticker.Update(func(v float64) float64 {
					if v+max/50 > max {
						return 0
					}
					return v + max/50
				})
			})
		}
		get := func(t *rx.Track) float64 {
			if l.b("animate") {
				return ticker.Get(t)
			}
			return floatOf(l.sT(t, "value"))
		}
		l.watchValue(ctx, get)
		return kit.Progress(ctx, kit.ProgressOpts{Common: l.common(), Label: l.text("label"), Value: get, Max: max,
			Indeterminate: l.b("indeterminate"), ShowValue: l.b("showValue")})
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "value // rx.Getter[float64]")
		if m := l.sT(t, "max"); m != "100" {
			g.add("Max", m)
		}
		if l.bT(t, "indeterminate") {
			g.add("Indeterminate", "true")
		}
		if l.bT(t, "showValue") {
			g.add("ShowValue", "true")
		}
		return l.watchCode(t) + g.render("kit.Progress(ctx, kit.ProgressOpts")
	})
}

// ---- Meter -------------------------------------------------------------------

func meterLab() *lab {
	return newLab("meter", "Meter", []*param{
		textParam("label", "Label", "Disk used", false).in("content"),
		choiceParam("value", "Value", "60", false, "0", "10", "30", "50", "60", "80", "95", "100").in("content"),
		choiceParam("low", "Low", "30", true, "none", "30", "50").in("thresholds"),
		choiceParam("high", "High", "80", true, "none", "70", "80").in("thresholds"),
		choiceParam("optimum", "Optimum", "0", true, "none", "0", "100").in("thresholds"),
		callback("onValue", "Watch Value"),
		browser(onClick, true), browser(onPointer, true),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.MeterOpts{Common: l.common(), Label: l.text("label"), Max: 100,
			Value: func(t *rx.Track) float64 { return floatOf(l.sT(t, "value")) }}
		if s := l.s("low"); s != "none" {
			o.Low = optFloat(s)
		}
		if s := l.s("high"); s != "none" {
			o.High = optFloat(s)
		}
		if s := l.s("optimum"); s != "none" {
			o.Optimum = optFloat(s)
		}
		l.watchValue(ctx, o.Value)
		return kit.Meter(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "value // rx.Getter[float64]")
		g.add("Max", "100")
		for _, f := range [][2]string{{"low", "Low"}, {"high", "High"}, {"optimum", "Optimum"}} {
			if s := l.sT(t, f[0]); s != "none" {
				g.add(f[1], "kit.F("+s+")")
			}
		}
		return l.watchCode(t) + g.render("kit.Meter(ctx, kit.MeterOpts")
	})
}
