package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func mediaNarrow(decls string) css.Rule { return css.Media(ds.BelowMD, ds.Decl(decls)...) }

func title(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// controlLabs is one lab for each control, in picker order.
func controlLabs() []*lab {
	return []*lab{buttonLab(), segmentedLab(), checkboxLab(), switchLab(), radioLab(), selectLab(), textFieldLab(),
		dateLab(), numberLab(), sliderLab(), colorLab(), fileLab(), progressLab(), meterLab(), disclosureLab(),
		searchLab(), ratingLab(), rangeLab(), comboboxLab(), multiselectLab(), pinLab(), toggleLab(), checkGroupLab(), chipLab(), linkLab(), fieldsetLab(), kbdLab()}
}

// ---- Checkbox ----------------------------------------------------------------

func checkboxLab() *lab {
	return newLab("checkbox", "Checkbox", []*param{
		textParam("label", "Label", "Email me when readings drift", false),
		flagParam("required", "Required", false, true),
		flagParam("mixed", "Mixed", false, false),
		flagParam("invalid", "Invalid", false, false),
		textParam("error", "Error", "Confirm before you continue.", false),
		callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.CheckboxOpts{Common: l.common(), Label: l.text("label"), Checked: rx.New(false), Required: l.b("required"),
			Mixed: l.bFn("mixed"), Invalid: l.bFn("invalid"), Error: l.text("error")}
		if l.b("onChange") {
			o.OnChange = l.logBool("OnChange")
		}
		return kit.Checkbox(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Checked", "checked // *rx.Signal[bool]")
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		g.add("Mixed", "mixed // rx.Getter[bool]; non-nil enables the mixed state")
		g.add("Invalid", "invalid // rx.Getter[bool]")
		g.add("Error", quote(l.sT(t, "error")))
		l.addCallback(t, g, "onChange", "OnChange", "func(checked bool) { /* the new state */ }")
		return g.render("kit.Checkbox(ctx, kit.CheckboxOpts")
	})
}

// ---- Switch ------------------------------------------------------------------

func switchLab() *lab {
	return newLab("switch", "Switch", []*param{
		textParam("label", "Label", "Autosave readings", false),
		textParam("onText", "OnText", "On", true),
		textParam("offText", "OffText", "Off", true),
		callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.SwitchOpts{Common: l.common(), Label: l.text("label"), On: rx.New(true)}
		if s := l.s("onText"); s != "" {
			o.OnText = kit.Lit(s)
		}
		if s := l.s("offText"); s != "" {
			o.OffText = kit.Lit(s)
		}
		if l.b("onChange") {
			o.OnChange = l.logBool("OnChange")
		}
		return kit.Switch(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("On", "on // *rx.Signal[bool]")
		if s := l.sT(t, "onText"); s != "" {
			g.add("OnText", quote(s))
		}
		if s := l.sT(t, "offText"); s != "" {
			g.add("OffText", quote(s))
		}
		l.addCallback(t, g, "onChange", "OnChange", "func(on bool) { /* the new state */ }")
		return g.render("kit.Switch(ctx, kit.SwitchOpts")
	})
}

// ---- Radio group -------------------------------------------------------------

func radioLab() *lab {
	return newLab("radio", "Radio group", []*param{
		textParam("legend", "Legend", "Plan", false),
		choiceParam("layout", "Layout", "stack", true, "stack", "inline", "cards"),
		flagParam("required", "Required", false, true),
		callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		layout := kit.RadioStack
		switch l.s("layout") {
		case "inline":
			layout = kit.RadioInline
		case "cards":
			layout = kit.RadioCards
		}
		o := kit.RadioGroupOpts{Common: l.common(), Legend: l.text("legend"), Value: rx.New("standard"), Layout: layout, Required: l.b("required"),
			Options: []kit.Option{
				{Value: "basic", Label: kit.Lit("Basic"), Description: kit.Lit("Readings only.")},
				{Value: "standard", Label: kit.Lit("Standard"), Description: kit.Lit("Readings with tolerance bands.")},
				{Value: "pro", Label: kit.Lit("Professional"), Description: kit.Lit("Adds sign-off.")}}}
		if l.b("onChange") {
			o.OnChange = l.logValue("OnChange")
		}
		return kit.RadioGroup(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Legend", quote(l.sT(t, "legend")))
		g.add("Value", "plan // *rx.Signal[string]")
		if lay := l.sT(t, "layout"); lay != "stack" {
			g.add("Layout", "kit.Radio"+title(lay))
		}
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		g.add("Options", `[]kit.Option{{Value: "basic", Label: kit.Lit("Basic")}, /* and the rest */}`)
		l.addCallback(t, g, "onChange", "OnChange", "func(value string) { /* the chosen option */ }")
		return g.render("kit.RadioGroup(ctx, kit.RadioGroupOpts")
	})
}

// ---- Select ------------------------------------------------------------------

func selectLab() *lab {
	return newLab("select", "Select", []*param{
		textParam("label", "Label", "Instrument", false),
		flagParam("searchable", "Searchable", false, true),
		flagParam("clearable", "Clearable", false, true),
		flagParam("groups", "Option groups", false, true),
		flagParam("optionsFn", "OptionsFn", false, true),
		flagParam("available", "OptionsFn (Caliper)", false, false),
		flagParam("placeholder", "Placeholder", true, true),
		flagParam("required", "Required", false, true),
		flagParam("invalid", "Invalid", false, false),
		textParam("error", "Error", "Choose an instrument.", false),
		callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.SelectOpts{Common: l.common(), Label: l.text("label"), Value: rx.New(""), Searchable: l.b("searchable"), Clearable: l.b("clearable"), Required: l.b("required"),
			Invalid: l.bFn("invalid"), Error: l.text("error"),
			Options: []kit.Option{{Value: "di", Label: kit.Lit("Dial indicator")}, {Value: "mc", Label: kit.Lit("Micrometer")},
				{Value: "gb", Label: kit.Lit("Gauge blocks")}, {Value: "cp", Label: kit.Lit("Caliper"), Disabled: true}}}
		if l.b("placeholder") {
			o.Placeholder = kit.Lit("Choose one")
		}
		if l.b("optionsFn") {
			base := o.Options
			o.Options, o.Searchable = nil, false
			o.OptionsFn = func(t *rx.Track) []kit.Option {
				options := append([]kit.Option(nil), base...)
				options[len(options)-1].Disabled = !l.bT(t, "available")
				return options
			}
		} else if l.b("groups") {
			o.Options = []kit.Option{
				{Value: "di", Label: kit.Lit("Dial indicator"), Group: kit.Lit("Measuring")}, {Value: "mc", Label: kit.Lit("Micrometer"), Group: kit.Lit("Measuring")},
				{Value: "gb", Label: kit.Lit("Gauge blocks"), Group: kit.Lit("Reference")}, {Value: "cp", Label: kit.Lit("Caliper"), Group: kit.Lit("Measuring"), Disabled: true}}
		}
		if l.b("onChange") {
			o.OnChange = l.logValue("OnChange")
		}
		return kit.Select(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "value // *rx.Signal[string]")
		if l.bT(t, "placeholder") {
			g.add("Placeholder", quote("Choose one"))
		}
		if l.bT(t, "optionsFn") {
			g.add("OptionsFn", `func(t *rx.Track) []kit.Option {
		return []kit.Option{
			{Value: "di", Label: kit.Lit("Dial indicator")},
			{Value: "mc", Label: kit.Lit("Micrometer")},
			{Value: "gb", Label: kit.Lit("Gauge blocks")},
			{Value: "cp", Label: kit.Lit("Caliper"), Disabled: !available.Get(t)},
		}
	}`)
		} else if l.bT(t, "groups") {
			g.add("Options", `[]kit.Option{{Value: "di", Label: kit.Lit("Dial indicator"), Group: kit.Lit("Measuring")}, /* and the rest */}`)
		} else {
			g.add("Options", `[]kit.Option{{Value: "di", Label: kit.Lit("Dial indicator")}, /* and the rest */}`)
		}
		if l.bT(t, "clearable") {
			g.add("Clearable", "true")
		}
		if l.bT(t, "searchable") && !l.bT(t, "optionsFn") {
			g.add("Searchable", "true")
		}
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		g.add("Invalid", "invalid // rx.Getter[bool]")
		g.add("Error", quote(l.sT(t, "error")))
		l.addCallback(t, g, "onChange", "OnChange", "func(value string) { /* the chosen option */ }")
		return g.render("kit.Select(ctx, kit.SelectOpts")
	})
}

// ---- Text field --------------------------------------------------------------

func textFieldLab() *lab {
	return newLab("textfield", "Text field", []*param{
		textParam("label", "Label", "Email", false),
		textParam("placeholder", "Placeholder", "ada@example.com", false),
		choiceParam("kind", "Kind", "email", true, "text", "email", "tel", "url", "search", "password"),
		textParam("pattern", "Pattern", "", true),
		choiceParam("minLength", "MinLength", "0", true, "0", "3", "8"),
		choiceParam("inputMode", "InputMode", "none", true, "none", "numeric", "decimal", "tel", "email", "url", "search"),
		flagParam("noSpellcheck", "NoSpellcheck", false, true),
		flagParam("suggestions", "Suggestions (datalist)", false, true),
		flagParam("revealable", "Revealable (password)", false, true),
		flagParam("multiline", "Multiline", false, true),
		choiceParam("rows", "Rows", "0", true, "0", "3", "6"),
		flagParam("autoGrow", "AutoGrow", false, true),
		flagParam("clearable", "Clearable", true, true),
		choiceParam("maxLength", "MaxLength", "0", true, "0", "40", "120"),
		choiceParam("autocomplete", "Autocomplete", "off", true, "off", "name", "email", "tel"),
		flagParam("required", "Required", false, true),
		flagParam("readOnly", "ReadOnly", false, false),
		flagParam("invalid", "Invalid", false, false),
		textParam("error", "Error", "Enter a valid email address.", false),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		max, _ := strconv.Atoi(l.s("maxLength"))
		ac := l.s("autocomplete")
		if ac == "off" {
			ac = ""
		}
		o := kit.TextFieldOpts{Common: l.common(), Autocomplete: ac, Label: l.text("label"), Value: rx.New(""), Kind: kit.TextKind(l.s("kind")),
			Placeholder: l.text("placeholder"), Multiline: l.b("multiline"), Rows: int(floatOf(l.s("rows"))), AutoGrow: l.b("autoGrow"), Clearable: l.b("clearable"), MaxLength: max, Required: l.b("required"),
			Pattern: l.s("pattern"), MinLength: int(floatOf(l.s("minLength"))), NoSpellcheck: l.b("noSpellcheck"), Revealable: l.b("revealable"), InputMode: inputMode(l.s("inputMode")), Suggestions: suggestions(l.b("suggestions")),
			ReadOnly: l.bFn("readOnly"), Invalid: l.bFn("invalid"), Error: l.text("error")}
		if l.b("onInput") {
			o.OnInput = l.logValue("OnInput")
		}
		if l.b("onChange") {
			o.OnChange = l.logValue("OnChange")
		}
		return kit.TextField(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "value // *rx.Signal[string]")
		if k := l.sT(t, "kind"); k != "text" {
			g.add("Kind", "kit.Kind"+title(k))
		}
		if p := l.sT(t, "placeholder"); p != "" {
			g.add("Placeholder", quote(p))
		}
		if l.bT(t, "multiline") {
			g.add("Multiline", "true")
		}
		if r := l.sT(t, "rows"); r != "0" {
			g.add("Rows", r)
		}
		if l.bT(t, "autoGrow") {
			g.add("AutoGrow", "true")
		}
		if l.bT(t, "clearable") {
			g.add("Clearable", "true")
		}
		if p := l.sT(t, "pattern"); p != "" {
			g.add("Pattern", strconv.Quote(p))
		}
		if m := l.sT(t, "minLength"); m != "0" {
			g.add("MinLength", m)
		}
		if m := l.sT(t, "inputMode"); m != "none" {
			g.add("InputMode", strconv.Quote(m))
		}
		if l.bT(t, "noSpellcheck") {
			g.add("NoSpellcheck", "true")
		}
		if l.bT(t, "suggestions") {
			g.add("Suggestions", `[]kit.Option{{Value: "ada@example.com"}, /* and the rest */}`)
		}
		if l.bT(t, "revealable") {
			g.add("Revealable", "true")
		}
		if m := l.sT(t, "maxLength"); m != "0" {
			g.add("MaxLength", m)
		}
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		if a := l.sT(t, "autocomplete"); a != "off" {
			g.add("Autocomplete", strconv.Quote(a))
		}
		g.add("ReadOnly", "readOnly // rx.Getter[bool]")
		g.add("Invalid", "invalid // rx.Getter[bool]")
		g.add("Error", quote(l.sT(t, "error")))
		l.addCallback(t, g, "onInput", "OnInput", "func(value string) { /* every keystroke */ }")
		l.addCallback(t, g, "onChange", "OnChange", "func(value string) { /* Enter, leaving the field or clear */ }")
		return g.render("kit.TextField(ctx, kit.TextFieldOpts")
	})
}

// ---- Slider ------------------------------------------------------------------

func sliderLab() *lab {
	return newLab("slider", "Slider", []*param{
		textParam("label", "Label", "Probe force", false),
		choiceParam("min", "Min", "0", true, "-100", "-10", "0"),
		choiceParam("max", "Max", "100", true, "10", "100", "1000"),
		choiceParam("step", "Step", "1", true, "1", "5", "10"),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		min, _ := strconv.ParseFloat(l.s("min"), 64)
		max, _ := strconv.ParseFloat(l.s("max"), 64)
		step, _ := strconv.ParseFloat(l.s("step"), 64)
		o := kit.SliderOpts{Common: l.common(), Label: l.text("label"), Value: rx.New((min + max) / 2), Min: min, Max: max, Step: step,
			Format: func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) + " N" }}
		if l.b("onInput") {
			o.OnInput = l.logNumber("OnInput")
		}
		if l.b("onChange") {
			o.OnChange = l.logNumber("OnChange")
		}
		return kit.Slider(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "force // *rx.Signal[float64]")
		g.add("Min", l.sT(t, "min"))
		g.add("Max", l.sT(t, "max"))
		g.add("Step", l.sT(t, "step"))
		l.addCallback(t, g, "onInput", "OnInput", "func(v float64) { /* while the thumb moves */ }")
		l.addCallback(t, g, "onChange", "OnChange", "func(v float64) { /* released */ }")
		return g.render("kit.Slider(ctx, kit.SliderOpts")
	})
}

func inputMode(s string) string {
	if s == "none" {
		return ""
	}
	return s
}

func suggestions(on bool) []kit.Option {
	if !on {
		return nil
	}
	return []kit.Option{{Value: "ada@example.com", Label: kit.Lit("Ada")}, {Value: "grace@example.com", Label: kit.Lit("Grace")}, {Value: "linus@example.com", Label: kit.Lit("Linus")}}
}
