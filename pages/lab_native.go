package pages

import (
	"context"
	"strconv"
	"strings"
	"time"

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
		textParam("autocomplete", "Autocomplete", "off", true).in("content"),
		textParam("name", "Name", "appointment", true).in("content"),
		flagParam("weekdaysOnly", "Validate (weekdays only)", false, true).in("range"),
		flagParam("rawValue", "RawValue", false, true).in("content"),
		flagParam("required", "Required", false, true).in("states"),
		flagParam("readOnly", "ReadOnly", false, false).in("states"),
		flagParam("clearable", "Clearable", true, true).in("states"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		textParam("error", "Error", "Pick a date in range.", false).in("states"),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := rx.New("")
		raw := rx.New("")
		o := kit.DateFieldOpts{Common: l.common(), Label: l.text("label"), Kind: kit.DateKind(l.s("kind")), Value: v, Name: l.s("name"), Autocomplete: l.s("autocomplete"),
			Min: l.s("min"), Max: l.s("max"), Step: l.s("step"), Required: l.b("required"), ReadOnly: l.bFn("readOnly"), Clearable: l.b("clearable"),
			Invalid: l.bFn("invalid"), Error: l.text("error")}
		if l.b("weekdaysOnly") {
			o.Validate = func(s string) kit.Text {
				if day, err := time.Parse("2006-01-02", s); err == nil && (day.Weekday() == time.Saturday || day.Weekday() == time.Sunday) {
					return kit.Msg("kit.date.weekday")
				}
				return kit.Text{}
			}
		}
		if l.b("rawValue") {
			o.RawValue = raw
		}
		if l.b("onInput") {
			o.OnInput = l.logValue("OnInput")
		}
		if l.b("onChange") {
			o.OnChange = l.logValue("OnChange")
		}
		return h.Div(ds.ColStack, kit.DateField(ctx, o),
			readout(ctx, func(t *rx.Track) string { return "committed " + strconv.Quote(v.Get(t)) }),
			h.If(l.bFn("rawValue"), func(context.Context) h.Node {
				return readout(ctx, func(t *rx.Track) string { return "draft " + strconv.Quote(raw.Get(t)) })
			}))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Kind", "kit.Date"+dateName(l.sT(t, "kind")))
		g.add("Value", "value // *rx.Signal[string], an ISO string")
		if l.bT(t, "rawValue") {
			g.add("RawValue", "draft // *rx.Signal[string]")
		}
		g.add("Name", strconv.Quote(l.sT(t, "name")))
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
		if l.sT(t, "autocomplete") != "off" {
			g.add("Autocomplete", strconv.Quote(l.sT(t, "autocomplete")))
		}
		if l.bT(t, "weekdaysOnly") {
			g.add("Validate", `func(value string) kit.Text { day, err := time.Parse("2006-01-02", value); if err == nil && (day.Weekday() == time.Saturday || day.Weekday() == time.Sunday) { return kit.Msg("kit.date.weekday") }; return kit.Text{} }`)
		}
		g.add("Invalid", "invalid // rx.Getter[bool]")
		g.add("Error", quote(l.sT(t, "error")))
		l.addCallback(t, g, "onInput", "OnInput", "func(value string) { /* edits, including incomplete input */ }")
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
		choiceParam("precision", "Precision", "2", true, "none", "0", "1", "2", "3").in("range"),
		choiceParam("rounding", "Rounding", "HalfAway", true, "HalfAway", "HalfEven", "TowardZero").in("range"),
		choiceParam("bounds", "Bounds", "Validate", true, "Default", "Clamp", "Validate").in("range"),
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
		if p := l.s("precision"); p != "none" {
			n := int(floatOf(p))
			o.Precision = &n
		}
		switch l.s("rounding") {
		case "HalfEven":
			o.Rounding = kit.NumberRoundHalfEven
		case "TowardZero":
			o.Rounding = kit.NumberRoundTowardZero
		}
		switch l.s("bounds") {
		case "Clamp":
			o.Bounds = kit.NumberBoundsClamp
		case "Validate":
			o.Bounds = kit.NumberBoundsValidate
		}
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
		if p := l.sT(t, "precision"); p != "none" {
			g.add("Precision", "kit.FractionDigits("+p+")")
		}
		if r := l.sT(t, "rounding"); r != "HalfAway" {
			g.add("Rounding", "kit.NumberRound"+r)
		}
		if b := l.sT(t, "bounds"); b != "Default" {
			g.add("Bounds", "kit.NumberBounds"+b)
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
		flagParam("editable", "Editable", false, true).in("content"),
		flagParam("alpha", "Alpha", false, true).in("content"),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := rx.New(l.s("initial"))
		o := kit.ColorFieldOpts{Common: l.common(), Label: l.text("label"), Value: v, ShowHex: l.b("showHex"), Editable: l.b("editable"), Columns: 3}
		if l.b("alpha") {
			o.Alpha = rx.New(1.0)
		}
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
		if l.bT(t, "editable") {
			g.add("Editable", "true")
		}
		if l.bT(t, "alpha") {
			g.add("Alpha", "opacity // *rx.Signal[float64]")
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

const csvValidatorCode = `func(file device.File) kit.Text { if !strings.HasSuffix(strings.ToLower(file.Name), ".csv") { return kit.Lit("Choose a CSV file.") }; return kit.Text{} }`

func validateCSV(file device.File) kit.Text {
	if !strings.HasSuffix(strings.ToLower(file.Name), ".csv") {
		return kit.Msg("lab.drop.csv")
	}
	return kit.Text{}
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
		textParam("maxFiles", "MaxFiles", "0", true).in("rules"),
		textParam("maxFileBytes", "MaxFileBytes", "0", true).in("rules"),
		textParam("maxTotalBytes", "MaxTotalBytes", "0", true).in("rules"),
		flagParam("validateFile", "ValidateFile", false, true).in("rules"),
		callback("onChange", "OnChange"),
		callback("onFiles", "OnFiles"),
		callback("onReject", "OnReject"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.FileFieldOpts{Common: l.common(), Name: l.s("name"), Label: l.text("label"), Multiple: l.b("multiple"), Required: l.b("required"), MaxFiles: l.num("maxFiles"), MaxFileBytes: int64(l.num("maxFileBytes")), MaxTotalBytes: int64(l.num("maxTotalBytes"))}
		if l.b("validateFile") {
			o.ValidateFile = validateCSV
		}
		if l.b("onFiles") {
			o.OnFiles = l.logFiles
		}
		if l.b("onReject") {
			o.OnReject = func(rejected []kit.FileRejection) { l.logf("OnReject(" + strconv.Itoa(len(rejected)) + ")") }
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
		for _, field := range []struct{ key, name string }{{"maxFiles", "MaxFiles"}, {"maxFileBytes", "MaxFileBytes"}, {"maxTotalBytes", "MaxTotalBytes"}} {
			if v, err := strconv.ParseInt(l.sT(t, field.key), 10, 64); err == nil && v > 0 {
				g.add(field.name, strconv.FormatInt(v, 10))
			}
		}
		l.addCallback(t, g, "onChange", "OnChange", "func(count int) { /* files chosen */ }")
		if l.bT(t, "validateFile") {
			g.add("ValidateFile", csvValidatorCode)
		}
		l.addCallback(t, g, "onFiles", "OnFiles", "func(files []device.File) { /* inspect metadata here, read bytes outside the handler */ }")
		l.addCallback(t, g, "onReject", "OnReject", "func(rejected []kit.FileRejection) { /* inspect position and reason */ }")
		return g.render("kit.FileField(ctx, kit.FileFieldOpts")
	})
}

// ---- Progress ----------------------------------------------------------------

func progressLab() *lab {
	return newLab("progress", "Progress", []*param{
		textParam("label", "Label", "Upload", false).in("content"),
		choiceParam("value", "Value", "40", false, "0", "20", "40", "60", "80", "100").in("content"),
		choiceParam("max", "Max", "100", true, "80", "100", "200").in("content"),
		choose("format", "Format", "percent", "percent", "amount").in("content"),
		flagParam("indeterminate", "Indeterminate", false, true).in("states"),
		flagParam("showValue", "ShowValue", true, true).in("states"),
		flagParam("unknown", "IndeterminateFn", false, false).in("states"),
		choiceParam("buffer", "Buffer", "60", true, "none", "40", "60", "80").in("content"),
		choose("status", "Status", "active", "none", "active", "paused", "failed", "complete").in("states"),
		flagParam("stacked", "Placement", false, false).in("appearance"),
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
		o := kit.ProgressOpts{Common: l.common(), Label: l.text("label"), Value: get, Max: max,
			Indeterminate: l.b("indeterminate"), ShowValue: l.b("showValue"),
			Placement: kit.ReadoutInline}
		if l.s("format") == "amount" {
			o.Format = func(value, max float64) string {
				return strconv.FormatFloat(value, 'f', 0, 64) + " / " + strconv.FormatFloat(max, 'f', 0, 64)
			}
		}
		if l.b("unknown") {
			o.IndeterminateFn = l.bFn("unknown")
		}
		if l.b("stacked") {
			o.Placement = kit.ReadoutStacked
		}
		if s := l.s("buffer"); s != "none" {
			o.Buffer = func(t *rx.Track) float64 { return floatOf(s) }
		}
		switch l.s("status") {
		case "active":
			o.Status = kit.ProgressStatusActive
		case "paused":
			o.Status = kit.ProgressStatusPaused
		case "failed":
			o.Status = kit.ProgressStatusFailed
		case "complete":
			o.Status = kit.ProgressStatusComplete
		}
		return kit.Progress(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "value // rx.Getter[float64]")
		if m := l.sT(t, "max"); m != "100" {
			g.add("Max", m)
		}
		if l.sT(t, "format") == "amount" {
			g.add("Format", "func(value, max float64) string { return strconv.FormatFloat(value, 'f', 0, 64) + \" / \" + strconv.FormatFloat(max, 'f', 0, 64) }")
		}
		if l.bT(t, "indeterminate") {
			g.add("Indeterminate", "true")
		}
		if l.bT(t, "showValue") {
			g.add("ShowValue", "true")
		}
		if l.bT(t, "unknown") {
			g.add("IndeterminateFn", "unknown // rx.Getter[bool]")
		}
		if s := l.sT(t, "buffer"); s != "none" {
			g.add("Buffer", "func(t *rx.Track) float64 { return "+s+" }")
		}
		if l.bT(t, "stacked") {
			g.add("Placement", "kit.ReadoutStacked")
		}
		switch l.sT(t, "status") {
		case "active":
			g.add("Status", "kit.ProgressStatusActive")
		case "paused":
			g.add("Status", "kit.ProgressStatusPaused")
		case "failed":
			g.add("Status", "kit.ProgressStatusFailed")
		case "complete":
			g.add("Status", "kit.ProgressStatusComplete")
		}
		return l.watchCode(t) + g.render("kit.Progress(ctx, kit.ProgressOpts")
	})
}

// ---- Meter -------------------------------------------------------------------

func meterLab() *lab {
	return newLab("meter", "Meter", []*param{
		textParam("label", "Label", "Disk used", false).in("content"),
		choiceParam("value", "Value", "60", false, "-20", "0", "10", "25", "30", "50", "60", "80", "95", "100").in("content"),
		choiceParam("min", "Min", "0", true, "-20", "0").in("range"),
		choiceParam("max", "Max", "100", true, "50", "70", "100").in("range"),
		choiceParam("format", "Format", "percent", true, "percent", "°C", "mm", "GB").in("content"),
		choiceParam("low", "Low", "30", true, "none", "30", "50").in("thresholds"),
		choiceParam("high", "High", "80", true, "none", "70", "80").in("thresholds"),
		choiceParam("optimum", "Optimum", "0", true, "none", "0", "100").in("thresholds"),
		choiceParam("target", "Target", "40", true, "none", "20", "40", "60", "80").in("thresholds"),
		content("lowLabel", "LowLabel", ""),
		content("midLabel", "MidLabel", ""),
		content("highLabel", "HighLabel", ""),
		content("targetText", "TargetText", "Day 12 of 30"),
		callback("onValue", "Watch Value"),
		browser(onClick, true), browser(onPointer, true),
	}, func(ctx context.Context, l *lab) h.Node {
		min, max := floatOf(l.s("min")), floatOf(l.s("max"))
		o := kit.MeterOpts{Common: l.common(), Label: l.text("label"), Min: min, Max: max,
			Value: func(t *rx.Track) float64 { return floatOf(l.sT(t, "value")) }}
		switch l.s("format") {
		case "°C":
			o.Format = func(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) + " °C" }
		case "mm":
			o.Format = func(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) + " mm" }
		case "GB":
			o.Format = func(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) + " GB" }
		}
		if s := l.s("low"); s != "none" {
			o.Low = optFloat(s)
		}
		if s := l.s("high"); s != "none" {
			o.High = optFloat(s)
		}
		if s := l.s("optimum"); s != "none" {
			o.Optimum = optFloat(s)
		}
		if s := l.s("lowLabel"); s != "" {
			o.LowLabel = l.text("lowLabel")
		}
		if s := l.s("midLabel"); s != "" {
			o.MidLabel = l.text("midLabel")
		}
		if s := l.s("highLabel"); s != "" {
			o.HighLabel = l.text("highLabel")
		}
		if s := l.s("target"); s != "none" {
			o.Target = func(t *rx.Track) float64 { return floatOf(l.sT(t, "target")) }
		}
		if s := l.s("targetText"); s != "" {
			o.TargetText = l.text("targetText")
		}
		l.watchValue(ctx, o.Value)
		return kit.Meter(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "value // rx.Getter[float64]")
		if l.sT(t, "min") != "0" {
			g.add("Min", l.sT(t, "min"))
		}
		g.add("Max", l.sT(t, "max"))
		if u := l.sT(t, "format"); u != "percent" {
			precision := "1"
			if u == "mm" {
				precision = "2"
			}
			g.add("Format", "func(value float64) string { return strconv.FormatFloat(value, 'f', "+precision+", 64) + "+strconv.Quote(" "+u)+" }")
		}
		for _, f := range [][2]string{{"low", "Low"}, {"high", "High"}, {"optimum", "Optimum"}} {
			if s := l.sT(t, f[0]); s != "none" {
				g.add(f[1], "kit.F("+s+")")
			}
		}
		for _, f := range [][2]string{{"lowLabel", "LowLabel"}, {"midLabel", "MidLabel"}, {"highLabel", "HighLabel"}} {
			if s := l.sT(t, f[0]); s != "" {
				g.add(f[1], quote(s))
			}
		}
		if s := l.sT(t, "target"); s != "none" {
			g.add("Target", "target // rx.Getter[float64]")
		}
		if s := l.sT(t, "targetText"); s != "" {
			g.add("TargetText", quote(s))
		}
		return l.watchCode(t) + g.render("kit.Meter(ctx, kit.MeterOpts")
	})
}
