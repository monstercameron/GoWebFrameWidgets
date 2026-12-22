package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func title(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// controlLabs is one lab for each control, in picker order.
func controlLabs() []*lab {
	return []*lab{buttonLab(), segmentedLab(), checkboxLab(), switchLab(), radioLab(), selectLab(), textFieldLab(),
		dateLab(), durationLab(), numberLab(), currencyLab(), moneyLab(), sliderLab(), colorLab(), fileLab(), progressLab(), meterLab(), disclosureLab(),
		searchLab(), ratingLab(), rangeLab(), comboboxLab(), multiselectLab(), pinLab(), maskedInputLab(), signaturePadLab(), timeZoneSelectLab(), toggleLab(), checkGroupLab(), chipLab(), linkLab(), fieldsetLab(), kbdLab(), imageLab(), relativeTimeLab()}
}

// ---- Checkbox ----------------------------------------------------------------

func checkboxLab() *lab {
	return newLab("checkbox", "Checkbox", []*param{
		textParam("label", "Label", "Email me when readings drift", false),
		flagParam("required", "Required", false, true),
		flagParam("mixed", "Mixed", false, false),
		textParam("name", "Name", "updates", true),
		textParam("value", "Value", "yes", true),
		textParam("form", "Form", "", true),
		choiceParam("labelPos", "LabelPos", "start", true, "start", "end"),
		flagParam("onMixedChange", "OnMixedChange", false, false),
		flagParam("invalid", "Invalid", false, false),
		textParam("error", "Error", "Confirm before you continue.", false),
		callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		pos := kit.CheckLabelStart
		if l.s("labelPos") == "end" {
			pos = kit.CheckLabelEnd
		}
		o := kit.CheckboxOpts{Common: l.common(), Label: l.text("label"), Checked: rx.New(false), Name: l.s("name"), Value: l.s("value"), Form: l.s("form"), LabelPos: pos, Required: l.b("required"),
			Mixed: l.bFn("mixed"), Invalid: l.bFn("invalid"), Error: l.text("error")}
		o.OnMixedChange = func() {
			l.byKey["mixed"].on.Set(false)
			if l.b("onMixedChange") {
				l.logf("OnMixedChange: mixed state cleared")
			}
		}
		if l.b("onChange") {
			o.OnChange = l.logBool("OnChange")
		}
		return kit.Checkbox(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Checked", "checked // *rx.Signal[bool]")
		if l.sT(t, "name") != "" {
			g.add("Name", strconv.Quote(l.sT(t, "name")))
		}
		if l.sT(t, "value") != "" {
			g.add("Value", strconv.Quote(l.sT(t, "value")))
		}
		if l.sT(t, "form") != "" {
			g.add("Form", strconv.Quote(l.sT(t, "form")))
		}
		if l.sT(t, "labelPos") == "end" {
			g.add("LabelPos", "kit.CheckLabelEnd")
		}
		if l.bT(t, "onMixedChange") {
			g.add("OnMixedChange", "func() { /* the mixed state was cleared */ }")
		}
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
		textParam("name", "Name", "autosave", true),
		textParam("value", "Value", "yes", true),
		textParam("form", "Form", "", true),
		choiceParam("labelPos", "LabelPos", "start", true, "start", "end"),
		flagParam("pending", "Pending", false, false),
		flagParam("readOnly", "ReadOnly", false, false),
		flagParam("invalid", "Invalid", false, false),
		textParam("error", "Error", "Could not save this preference.", false),
		callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.SwitchOpts{Common: l.common(), Label: l.text("label"), On: rx.New(true), Name: l.s("name"), Value: l.s("value"), Form: l.s("form"), Pending: l.bFn("pending"), ReadOnly: l.bFn("readOnly"), Invalid: l.bFn("invalid"), Error: l.text("error")}
		if l.s("labelPos") == "end" {
			o.LabelPos = kit.CheckLabelEnd
		}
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
		if l.sT(t, "labelPos") == "end" {
			g.add("LabelPos", "kit.CheckLabelEnd")
		}
		if l.sT(t, "name") != "" {
			g.add("Name", strconv.Quote(l.sT(t, "name")))
		}
		if l.sT(t, "value") != "" {
			g.add("Value", strconv.Quote(l.sT(t, "value")))
		}
		if l.sT(t, "form") != "" {
			g.add("Form", strconv.Quote(l.sT(t, "form")))
		}
		g.add("Pending", "pending // rx.Getter[bool]")
		g.add("ReadOnly", "readOnly // rx.Getter[bool]")
		g.add("Invalid", "invalid // rx.Getter[bool]")
		g.add("Error", quote(l.sT(t, "error")))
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
		textParam("name", "Name", "plan", true),
		choiceParam("initial", "Value", "standard", true, "basic", "standard", "pro"),
		choiceParam("columns", "CardColumns", "0", true, "0", "2", "3"),
		choiceParam("layout", "Layout", "stack", true, "stack", "inline", "cards"),
		flagParam("required", "Required", false, true),
		flagParam("invalid", "Invalid", false, false),
		flagParam("live", "OptionsFn", false, true),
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
		o := kit.RadioGroupOpts{Common: l.common(), Legend: l.text("legend"), Name: l.s("name"), CardColumns: l.num("columns"), Value: rx.New(l.s("initial")), Layout: layout, Required: l.b("required"), Invalid: l.bFn("invalid"), Error: kit.Lit("Choose a plan."),
			Options: []kit.Option{
				{Value: "basic", Label: kit.Lit("Basic"), Description: kit.Lit("Readings only.")},
				{Value: "standard", Label: kit.Lit("Standard"), Description: kit.Lit("Readings with tolerance bands.")},
				{Value: "pro", Label: kit.Lit("Professional"), Description: kit.Lit("Adds sign-off.")}}}
		var change h.Node = h.Fragment()
		if l.b("live") {
			options := o.Options
			available := rx.NewEqual(options, nil)
			change = kit.Button(ctx, kit.ButtonOpts{Label: kit.Lit("Toggle Standard plan"), Variant: kit.Ghost, OnClick: func() {
				if len(available.Peek()) == len(options) {
					available.Set([]kit.Option{options[0], options[2]})
				} else {
					available.Set(options)
				}
			}})
			o.Options = nil
			o.OptionsFn = available.Get
		}
		if l.b("onChange") {
			o.OnChange = l.logValue("OnChange")
		}
		return h.Div(ds.ColStack, kit.RadioGroup(ctx, o), change)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Legend", quote(l.sT(t, "legend")))
		g.add("Name", strconv.Quote(l.sT(t, "name")))
		g.add("Value", "rx.New("+strconv.Quote(l.sT(t, "initial"))+")")
		if n := l.sT(t, "columns"); n != "0" {
			g.add("CardColumns", n)
		}
		if lay := l.sT(t, "layout"); lay != "stack" {
			g.add("Layout", "kit.Radio"+title(lay))
		}
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		if l.bT(t, "invalid") {
			g.add("Invalid", "invalid // rx.Getter[bool]")
			g.add("Error", `kit.Lit("Choose a plan.")`)
		}
		if l.bT(t, "live") {
			g.add("OptionsFn", "available.Get")
		} else {
			g.add("Options", `[]kit.Option{{Value: "basic", Label: kit.Lit("Basic"), Description: kit.Lit("Readings only.")}, /* and the rest */}`)
		}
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
		flagParam("clearMissing", "ClearMissing", false, true),
		flagParam("loading", "Loading", false, false),
		textParam("noResults", "NoResults", "No instruments match.", true),
		textParam("loadingText", "LoadingText", "Loading instruments…", true),
		flagParam("available", "OptionsFn (Caliper)", false, false),
		flagParam("placeholder", "Placeholder", true, true),
		flagParam("required", "Required", false, true),
		flagParam("invalid", "Invalid", false, false),
		textParam("error", "Error", "Choose an instrument.", false),
		callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.SelectOpts{Common: l.common(), Label: l.text("label"), Value: rx.New(""), Searchable: l.b("searchable"), Clearable: l.b("clearable"), Required: l.b("required"),
			Invalid: l.bFn("invalid"), Error: l.text("error"), NoResults: l.text("noResults"), Loading: l.bFn("loading"), LoadingText: l.text("loadingText"),
			Options: []kit.Option{{Value: "di", Label: kit.Lit("Dial indicator")}, {Value: "mc", Label: kit.Lit("Micrometer")},
				{Value: "gb", Label: kit.Lit("Gauge blocks")}, {Value: "cp", Label: kit.Lit("Caliper"), Disabled: true}}}
		if l.b("placeholder") {
			o.Placeholder = kit.Lit("Choose one")
		}
		if l.b("optionsFn") {
			base := o.Options
			o.Options = nil
			o.ClearMissing = l.b("clearMissing")
			o.OptionsFn = func(t *rx.Track) []kit.Option {
				options := append([]kit.Option(nil), base...)
				options[len(options)-1].Disabled = !l.bT(t, "available")
				options[0].Group, options[1].Group, options[3].Group = kit.Lit("Measuring"), kit.Lit("Measuring"), kit.Lit("Measuring")
				options[2].Group = kit.Lit("Reference")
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
		if l.sT(t, "noResults") != "" {
			g.add("NoResults", quote(l.sT(t, "noResults")))
		}
		if l.bT(t, "loading") {
			g.add("Loading", "loading.Get")
			g.add("LoadingText", quote(l.sT(t, "loadingText")))
		}
		if l.bT(t, "optionsFn") {
			g.add("OptionsFn", `func(t *rx.Track) []kit.Option {
		return []kit.Option{
			{Value: "di", Label: kit.Lit("Dial indicator"), Group: kit.Lit("Measuring")},
			{Value: "mc", Label: kit.Lit("Micrometer"), Group: kit.Lit("Measuring")},
			{Value: "gb", Label: kit.Lit("Gauge blocks"), Group: kit.Lit("Reference")},
			{Value: "cp", Label: kit.Lit("Caliper"), Group: kit.Lit("Measuring"), Disabled: !available.Get(t)},
		}
	}`)
			if l.bT(t, "clearMissing") {
				g.add("ClearMissing", "true")
			}
		} else if l.bT(t, "groups") {
			g.add("Options", `[]kit.Option{{Value: "di", Label: kit.Lit("Dial indicator"), Group: kit.Lit("Measuring")}, /* and the rest */}`)
		} else {
			g.add("Options", `[]kit.Option{{Value: "di", Label: kit.Lit("Dial indicator")}, /* and the rest */}`)
		}
		if l.bT(t, "clearable") {
			g.add("Clearable", "true")
		}
		if l.bT(t, "searchable") {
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
		textParam("name", "Name", "email", true),
		textParam("prefix", "Prefix", "", true), textParam("suffix", "Suffix", "", true),
		flagParam("leadingAction", "LeadingActions", false, true), flagParam("trailingAction", "TrailingActions", false, true), flagParam("customCounter", "Counter", false, true),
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
		flagParam("tabIndents", "TabIndents", false, true),
		flagParam("selection", "Selection", false, true),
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
		o := kit.TextFieldOpts{Common: l.common(), Name: l.s("name"), Prefix: l.text("prefix"), Suffix: l.text("suffix"), Autocomplete: ac, Label: l.text("label"), Value: rx.New(""), Kind: kit.TextKind(l.s("kind")),
			Placeholder: l.text("placeholder"), Multiline: l.b("multiline"), Rows: int(floatOf(l.s("rows"))), AutoGrow: l.b("autoGrow"), Clearable: l.b("clearable"), MaxLength: max, Required: l.b("required"),
			Pattern: l.s("pattern"), MinLength: int(floatOf(l.s("minLength"))), NoSpellcheck: l.b("noSpellcheck"), Revealable: l.b("revealable"), InputMode: inputMode(l.s("inputMode")), Suggestions: suggestions(l.b("suggestions")),
			ReadOnly: l.bFn("readOnly"), Invalid: l.bFn("invalid"), Error: l.text("error")}
		if l.b("leadingAction") {
			o.LeadingActions = []kit.TextFieldAction{{Label: kit.Lit("Action"), OnClick: l.logNone("Leading action")}}
		}
		var sel *kit.TextSelection
		if l.b("selection") {
			sel = kit.NewTextSelection()
			o.Selection = sel
		}
		o.TabIndents = l.b("tabIndents")
		if l.b("trailingAction") {
			o.TrailingActions = []kit.TextFieldAction{{Label: kit.Lit("Action"), OnClick: l.logNone("Trailing action")}}
		}
		if l.b("customCounter") {
			o.Counter = func(count, max int) kit.Text {
				return kit.Lit(strconv.Itoa(count) + " / " + strconv.Itoa(max) + " characters")
			}
		}
		if l.b("onInput") {
			o.OnInput = l.logValue("OnInput")
		}
		if l.b("onChange") {
			o.OnChange = l.logValue("OnChange")
		}
		field := kit.TextField(ctx, o)
		if sel == nil {
			return field
		}
		// A press reads the field's selection from the page, so the caret stays
		// where the user left it when focus moved to the button.
		return h.Div(
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "lab-bold"}, Label: kit.Lit("Bold"), Variant: kit.Ghost, OnClick: func() { sel.Wrap("**", "**") }}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "lab-link"}, Label: kit.Lit("Link"), Variant: kit.Ghost, OnClick: func() { sel.Wrap("[", "](https://example.com)") }}),
			field)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "value // *rx.Signal[string]")
		if n := l.sT(t, "name"); n != "" {
			g.add("Name", strconv.Quote(n))
		}
		if p := l.sT(t, "prefix"); p != "" {
			g.add("Prefix", quote(p))
		}
		if p := l.sT(t, "suffix"); p != "" {
			g.add("Suffix", quote(p))
		}
		if l.bT(t, "leadingAction") {
			g.add("LeadingActions", `[]kit.TextFieldAction{{Label: kit.Lit("Action"), OnClick: func() { /* handle action */ }}}`)
		}
		if l.bT(t, "trailingAction") {
			g.add("TrailingActions", `[]kit.TextFieldAction{{Label: kit.Lit("Action"), OnClick: func() { /* handle action */ }}}`)
		}
		if l.bT(t, "customCounter") {
			g.add("Counter", `func(count, max int) kit.Text { return kit.Lit("Character count") }`)
		}
		if k := l.sT(t, "kind"); k == "url" {
			g.add("Kind", "kit.KindURL")
		} else if k != "text" {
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
		if l.bT(t, "tabIndents") {
			g.add("TabIndents", "true")
		}
		if l.bT(t, "selection") {
			g.add("Selection", "selection // *kit.TextSelection from kit.NewTextSelection()")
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
		choiceParam("orientation", "Orientation", "horizontal", true, "horizontal", "vertical"),
		choiceParam("valuePosition", "ValuePosition", "end", true, "end", "below", "hidden"),
		flagParam("snap", "SnapToMarks", false, true),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		min, _ := strconv.ParseFloat(l.s("min"), 64)
		max, _ := strconv.ParseFloat(l.s("max"), 64)
		step, _ := strconv.ParseFloat(l.s("step"), 64)
		orientation := kit.SliderHorizontal
		if l.s("orientation") == "vertical" {
			orientation = kit.SliderVertical
		}
		position := kit.SliderValueEnd
		if l.s("valuePosition") == "below" {
			position = kit.SliderValueBelow
		}
		if l.s("valuePosition") == "hidden" {
			position = kit.SliderValueHidden
		}
		o := kit.SliderOpts{Common: l.common(), Label: l.text("label"), Value: rx.New((min + max) / 2), Min: min, Max: max, Step: step, Orientation: orientation, ValuePosition: position, SnapToMarks: l.b("snap"), Marks: []kit.SliderMark{{Value: min, Label: kit.Lit("Low")}, {Value: (min + max) / 2, Label: kit.Lit("Mid")}, {Value: max, Label: kit.Lit("High")}},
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
		if l.sT(t, "orientation") == "vertical" {
			g.add("Orientation", "kit.SliderVertical")
		}
		switch l.sT(t, "valuePosition") {
		case "below":
			g.add("ValuePosition", "kit.SliderValueBelow")
		case "hidden":
			g.add("ValuePosition", "kit.SliderValueHidden")
		}
		g.add("Marks", `[]kit.SliderMark{{Value: 0, Label: kit.Lit("Low")}, {Value: 50, Label: kit.Lit("Mid")}, {Value: 100, Label: kit.Lit("High")}}`)
		if l.bT(t, "snap") {
			g.add("SnapToMarks", "true")
		}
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
