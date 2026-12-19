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

// The labs of the controls that group inputs, take typed text with suggestions,
// or show a value to read or choose: search, rating, range, combobox,
// multiselect, pin, toggle group, checkbox group, chip, link, fieldset, kbd.

// cityOptions are the suggestions the type-ahead labs offer.
func cityOptions() []kit.Option {
	return []kit.Option{
		{Value: "ber", Label: kit.Lit("Berlin")}, {Value: "bog", Label: kit.Lit("Bogota")}, {Value: "cai", Label: kit.Lit("Cairo")},
		{Value: "lim", Label: kit.Lit("Lima"), Disabled: true}, {Value: "osl", Label: kit.Lit("Oslo")}, {Value: "rey", Label: kit.Lit("Reykjavik")}}
}

const cityOptionsCode = `[]kit.Option{{Value: "ber", Label: kit.Lit("Berlin")}, /* and the rest */}`

// ---- Search field --------------------------------------------------------------

func searchLab() *lab {
	return newLab("search", "SearchField", []*param{
		textParam("label", "Label", "Find an instrument", false).in("content"),
		textParam("placeholder", "Placeholder", "Dial, micrometer, caliper", false).in("content"),
		flagParam("clearable", "Clearable", true, true).in("content"),
		flagParam("submit", "Submit", false, true).in("content"),
		flagParam("loading", "Loading", false, false).in("states"),
		choiceParam("debounce", "Debounce", "0", true, "0", "300", "800").in("behaviour"),
		callback("onInput", "OnInput"), callback("onSearch", "OnSearch"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := rx.New("")
		o := kit.SearchFieldOpts{Common: l.common(), Label: l.text("label"), Value: v, Placeholder: l.text("placeholder"), Clearable: l.b("clearable"),
			Submit: l.b("submit"), Loading: l.bFn("loading"), Debounce: ms(l.s("debounce"))}
		if l.b("onInput") {
			o.OnInput = l.logValue("OnInput")
		}
		if l.b("onSearch") {
			o.OnSearch = l.logValue("OnSearch")
		}
		return h.Div(ds.ColStack, kit.SearchField(ctx, o), readout(ctx, func(t *rx.Track) string { return strconv.Quote(v.Get(t)) }))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "query // *rx.Signal[string]")
		if p := l.sT(t, "placeholder"); p != "" {
			g.add("Placeholder", quote(p))
		}
		if l.bT(t, "clearable") {
			g.add("Clearable", "true")
		}
		if l.bT(t, "submit") {
			g.add("Submit", "true")
		}
		g.add("Loading", "loading // rx.Getter[bool]")
		if d := l.sT(t, "debounce"); d != "0" {
			g.add("Debounce", d+" * time.Millisecond")
		}
		l.addCallback(t, g, "onInput", "OnInput", "func(query string) { /* every keystroke */ }")
		l.addCallback(t, g, "onSearch", "OnSearch", "func(query string) { /* Enter, the button, a pause or clear */ }")
		return g.render("kit.SearchField(ctx, kit.SearchFieldOpts")
	})
}

// ---- Rating --------------------------------------------------------------------

func ratingLab() *lab {
	return newLab("rating", "Rating", []*param{
		textParam("label", "Label", "Condition", false).in("content"),
		choiceParam("max", "Max", "5", true, "3", "5", "10").in("content"),
		flagParam("clearable", "Clearable", true, true).in("behaviour"),
		flagParam("readOnly", "ReadOnly", false, false).in("states"),
		flagParam("required", "Required", false, true).in("states"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		textParam("error", "Error", "Give a rating to continue.", false).in("states"),
		callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := rx.New(3)
		o := kit.RatingOpts{Common: l.common(), Label: l.text("label"), Value: v, Max: int(floatOf(l.s("max"))), Clearable: l.b("clearable"),
			ReadOnly: l.bFn("readOnly"), Required: l.b("required"), Invalid: l.bFn("invalid"), Error: l.text("error")}
		if l.b("onChange") {
			o.OnChange = l.logInt("OnChange")
		}
		return h.Div(ds.ColStack, kit.Rating(ctx, o), readout(ctx, func(t *rx.Track) string { return strconv.Itoa(v.Get(t)) }))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "stars // *rx.Signal[int]")
		if m := l.sT(t, "max"); m != "5" {
			g.add("Max", m)
		}
		if l.bT(t, "clearable") {
			g.add("Clearable", "true")
		}
		g.add("ReadOnly", "readOnly // rx.Getter[bool]")
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		g.add("Invalid", "invalid // rx.Getter[bool]")
		g.add("Error", quote(l.sT(t, "error")))
		l.addCallback(t, g, "onChange", "OnChange", "func(stars int) { /* zero when cleared */ }")
		return g.render("kit.Rating(ctx, kit.RatingOpts")
	})
}

// ---- Range slider --------------------------------------------------------------

func rangeLab() *lab {
	return newLab("range", "RangeSlider", []*param{
		textParam("label", "Label", "Probe force", false).in("content"),
		textParam("lowLabel", "LowLabel", "", true).in("content"),
		textParam("highLabel", "HighLabel", "", true).in("content"),
		flagParam("format", "Format", true, true).in("content"),
		choiceParam("min", "Min", "0", true, "-100", "0").in("range"),
		choiceParam("max", "Max", "100", true, "10", "100", "1000").in("range"),
		choiceParam("step", "Step", "1", true, "1", "5", "10").in("range"),
		choiceParam("minGap", "MinGap", "0", true, "0", "5", "20").in("range"),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		min, max := floatOf(l.s("min")), floatOf(l.s("max"))
		low, high := rx.New(min+(max-min)/4), rx.New(max-(max-min)/4)
		o := kit.RangeSliderOpts{Common: l.common(), Label: l.text("label"), Low: low, High: high, Min: min, Max: max, Step: floatOf(l.s("step")),
			MinGap: floatOf(l.s("minGap"))}
		if s := l.s("lowLabel"); s != "" {
			o.LowLabel = kit.Lit(s)
		}
		if s := l.s("highLabel"); s != "" {
			o.HighLabel = kit.Lit(s)
		}
		if l.b("format") {
			o.Format = func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) + " N" }
		}
		if l.b("onInput") {
			o.OnInput = l.logRange("OnInput")
		}
		if l.b("onChange") {
			o.OnChange = l.logRange("OnChange")
		}
		return kit.RangeSlider(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Low", "low // *rx.Signal[float64]")
		g.add("High", "high // *rx.Signal[float64]")
		g.add("Min", l.sT(t, "min"))
		g.add("Max", l.sT(t, "max"))
		g.add("Step", l.sT(t, "step"))
		if m := l.sT(t, "minGap"); m != "0" {
			g.add("MinGap", m)
		}
		if s := l.sT(t, "lowLabel"); s != "" {
			g.add("LowLabel", quote(s))
		}
		if s := l.sT(t, "highLabel"); s != "" {
			g.add("HighLabel", quote(s))
		}
		if l.bT(t, "format") {
			g.add("Format", `func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) + " N" }`)
		}
		l.addCallback(t, g, "onInput", "OnInput", "func(low, high float64) { /* while a thumb moves */ }")
		l.addCallback(t, g, "onChange", "OnChange", "func(low, high float64) { /* released */ }")
		return g.render("kit.RangeSlider(ctx, kit.RangeSliderOpts")
	})
}

// ---- Combobox ------------------------------------------------------------------

func comboboxLab() *lab {
	return newLab("combobox", "Combobox", []*param{
		textParam("label", "Label", "Destination", false).in("content"),
		textParam("placeholder", "Placeholder", "Type a city", false).in("content"),
		textParam("noResults", "NoResults", "", true).in("content"),
		flagParam("allowCustom", "AllowCustom", false, true).in("behaviour"),
		flagParam("required", "Required", false, true).in("states"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		textParam("error", "Error", "Choose a destination.", false).in("states"),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := rx.New("")
		o := kit.ComboboxOpts{Common: l.common(), Label: l.text("label"), Value: v, Options: cityOptions(), Placeholder: l.text("placeholder"),
			AllowCustom: l.b("allowCustom"), Required: l.b("required"), Invalid: l.bFn("invalid"), Error: l.text("error")}
		if s := l.s("noResults"); s != "" {
			o.NoResults = kit.Lit(s)
		}
		if l.b("onInput") {
			o.OnInput = l.logValue("OnInput")
		}
		if l.b("onChange") {
			o.OnChange = l.logValue("OnChange")
		}
		return h.Div(ds.ColStack, kit.Combobox(ctx, o), readout(ctx, func(t *rx.Track) string { return strconv.Quote(v.Get(t)) }))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "city // *rx.Signal[string]")
		g.add("Options", cityOptionsCode)
		if p := l.sT(t, "placeholder"); p != "" {
			g.add("Placeholder", quote(p))
		}
		if l.bT(t, "allowCustom") {
			g.add("AllowCustom", "true")
		}
		if s := l.sT(t, "noResults"); s != "" {
			g.add("NoResults", quote(s))
		}
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		g.add("Invalid", "invalid // rx.Getter[bool]")
		g.add("Error", quote(l.sT(t, "error")))
		l.addCallback(t, g, "onInput", "OnInput", "func(text string) { /* every edit, to load suggestions */ }")
		l.addCallback(t, g, "onChange", "OnChange", "func(value string) { /* an option chosen or text accepted */ }")
		return g.render("kit.Combobox(ctx, kit.ComboboxOpts")
	})
}

// ---- Multi select ----------------------------------------------------------------

func multiselectLab() *lab {
	return newLab("multiselect", "MultiSelect", []*param{
		textParam("label", "Label", "Destinations", false).in("content"),
		textParam("placeholder", "Placeholder", "Add a city", false).in("content"),
		textParam("noResults", "NoResults", "", true).in("content"),
		choiceParam("max", "Max", "0", true, "0", "2", "3").in("behaviour"),
		flagParam("required", "Required", false, true).in("states"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		textParam("error", "Error", "Choose at least one.", false).in("states"),
		callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := kit.NewList("ber")
		o := kit.MultiSelectOpts{Common: l.common(), Label: l.text("label"), Values: v, Options: cityOptions(), Placeholder: l.text("placeholder"),
			Max: int(floatOf(l.s("max"))), Required: l.b("required"), Invalid: l.bFn("invalid"), Error: l.text("error")}
		if s := l.s("noResults"); s != "" {
			o.NoResults = kit.Lit(s)
		}
		if l.b("onChange") {
			o.OnChange = l.logList("OnChange")
		}
		return h.Div(ds.ColStack, kit.MultiSelect(ctx, o), readout(ctx, func(t *rx.Track) string { return strings.Join(v.Get(t), ", ") }))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Values", "cities // *rx.Signal[[]string], made with kit.NewList()")
		g.add("Options", cityOptionsCode)
		if p := l.sT(t, "placeholder"); p != "" {
			g.add("Placeholder", quote(p))
		}
		if m := l.sT(t, "max"); m != "0" {
			g.add("Max", m)
		}
		if s := l.sT(t, "noResults"); s != "" {
			g.add("NoResults", quote(s))
		}
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		g.add("Invalid", "invalid // rx.Getter[bool]")
		g.add("Error", quote(l.sT(t, "error")))
		l.addCallback(t, g, "onChange", "OnChange", "func(values []string) { /* added or removed */ }")
		return g.render("kit.MultiSelect(ctx, kit.MultiSelectOpts")
	})
}

// ---- Pin input -------------------------------------------------------------------

func pinLab() *lab {
	return newLab("pin", "PinInput", []*param{
		textParam("label", "Label", "Verification code", false).in("content"),
		choiceParam("length", "Length", "6", true, "4", "6", "8").in("content"),
		flagParam("alphanumeric", "Alphanumeric", false, true).in("behaviour"),
		flagParam("mask", "Mask", false, true).in("behaviour"),
		flagParam("required", "Required", false, true).in("states"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		textParam("error", "Error", "That code is not right.", false).in("states"),
		callback("onChange", "OnChange"), callback("onComplete", "OnComplete"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := rx.New("")
		o := kit.PinInputOpts{Common: l.common(), Label: l.text("label"), Value: v, Length: int(floatOf(l.s("length"))), Alphanumeric: l.b("alphanumeric"),
			Mask: l.b("mask"), Required: l.b("required"), Invalid: l.bFn("invalid"), Error: l.text("error")}
		if l.b("onChange") {
			o.OnChange = l.logValue("OnChange")
		}
		if l.b("onComplete") {
			o.OnComplete = l.logValue("OnComplete")
		}
		return kit.PinInput(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "code // *rx.Signal[string]")
		if n := l.sT(t, "length"); n != "6" {
			g.add("Length", n)
		}
		if l.bT(t, "alphanumeric") {
			g.add("Alphanumeric", "true")
		}
		if l.bT(t, "mask") {
			g.add("Mask", "true")
		}
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		g.add("Invalid", "invalid // rx.Getter[bool]")
		g.add("Error", quote(l.sT(t, "error")))
		l.addCallback(t, g, "onChange", "OnChange", "func(code string) { /* every edit */ }")
		l.addCallback(t, g, "onComplete", "OnComplete", "func(code string) { /* the last cell was filled */ }")
		return g.render("kit.PinInput(ctx, kit.PinInputOpts")
	})
}

// ---- Toggle group ----------------------------------------------------------------

func toggleLab() *lab {
	return newLab("toggle", "ToggleGroup", []*param{
		textParam("label", "Label", "Text style", false).in("content"),
		flagParam("multiple", "Multiple", true, true).in("behaviour"),
		flagParam("wrap", "Wrap", false, true).in("appearance"),
		callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := kit.NewList("b")
		o := kit.ToggleGroupOpts{Common: l.common(), Label: l.text("label"), Values: v, Multiple: l.b("multiple"), Wrap: l.b("wrap"),
			Options: []kit.Option{{Value: "b", Label: kit.Lit("Bold")}, {Value: "i", Label: kit.Lit("Italic")}, {Value: "u", Label: kit.Lit("Underline")},
				{Value: "s", Label: kit.Lit("Strike"), Disabled: true}}}
		if l.b("onChange") {
			o.OnChange = l.logList("OnChange")
		}
		return h.Div(ds.ColStack, kit.ToggleGroup(ctx, o), readout(ctx, func(t *rx.Track) string { return strings.Join(v.Get(t), ", ") }))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Values", "style // *rx.Signal[[]string], made with kit.NewList()")
		g.add("Options", `[]kit.Option{{Value: "b", Label: kit.Lit("Bold")}, /* and the rest */}`)
		if l.bT(t, "multiple") {
			g.add("Multiple", "true")
		}
		if l.bT(t, "wrap") {
			g.add("Wrap", "true")
		}
		l.addCallback(t, g, "onChange", "OnChange", "func(values []string) { /* the pressed buttons */ }")
		return g.render("kit.ToggleGroup(ctx, kit.ToggleGroupOpts")
	})
}

// ---- Checkbox group ----------------------------------------------------------------

func checkGroupLab() *lab {
	return newLab("checkgroup", "CheckboxGroup", []*param{
		textParam("legend", "Legend", "Notify me about", false).in("content"),
		choiceParam("layout", "Layout", "stack", true, "stack", "inline", "cards").in("appearance"),
		flagParam("selectAll", "SelectAll", true, true).in("behaviour"),
		flagParam("required", "Required", false, true).in("states"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		textParam("error", "Error", "Choose at least one.", false).in("states"),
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
		v := kit.NewList("drift")
		o := kit.CheckboxGroupOpts{Common: l.common(), Legend: l.text("legend"), Values: v, Layout: layout, SelectAll: l.b("selectAll"),
			Required: l.b("required"), Invalid: l.bFn("invalid"), Error: l.text("error"),
			Options: []kit.Option{
				{Value: "drift", Label: kit.Lit("Drift"), Description: kit.Lit("A reading leaves its band.")},
				{Value: "service", Label: kit.Lit("Service due"), Description: kit.Lit("A gauge needs calibration.")},
				{Value: "sync", Label: kit.Lit("Sync errors"), Description: kit.Lit("A device failed to report.")},
				{Value: "news", Label: kit.Lit("Product news"), Disabled: true}}}
		if l.b("onChange") {
			o.OnChange = l.logList("OnChange")
		}
		return h.Div(ds.ColStack, kit.CheckboxGroup(ctx, o), readout(ctx, func(t *rx.Track) string { return strings.Join(v.Get(t), ", ") }))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Legend", quote(l.sT(t, "legend")))
		g.add("Values", "topics // *rx.Signal[[]string], made with kit.NewList()")
		g.add("Options", `[]kit.Option{{Value: "drift", Label: kit.Lit("Drift")}, /* and the rest */}`)
		if lay := l.sT(t, "layout"); lay != "stack" {
			g.add("Layout", "kit.Radio"+title(lay))
		}
		if l.bT(t, "selectAll") {
			g.add("SelectAll", "true")
		}
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		g.add("Invalid", "invalid // rx.Getter[bool]")
		g.add("Error", quote(l.sT(t, "error")))
		l.addCallback(t, g, "onChange", "OnChange", "func(values []string) { /* the checked options */ }")
		return g.render("kit.CheckboxGroup(ctx, kit.CheckboxGroupOpts")
	})
}

// ---- Chip ----------------------------------------------------------------------------

func chipLab() *lab {
	return newLab("chip", "Chip", []*param{
		textParam("label", "Label", "Open readings", false).in("content"),
		textParam("icon", "Icon", "", true).in("content"),
		flagParam("selectable", "Selected", true, true).in("behaviour"),
		flagParam("removable", "Removable", true, true).in("behaviour"),
		callback("onChange", "OnChange"), callback("onRemove", "OnRemove"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.ChipOpts{Common: l.common(), Label: l.text("label"), Icon: l.s("icon"), Removable: l.b("removable")}
		if l.b("selectable") {
			o.Selected = rx.New(false)
		}
		if l.b("onChange") && l.b("selectable") {
			o.OnChange = l.logBool("OnChange")
		}
		if l.b("onRemove") && l.b("removable") {
			o.OnRemove = l.logNone("OnRemove")
		}
		return kit.Chip(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		if s := l.sT(t, "icon"); s != "" {
			g.add("Icon", strconv.Quote(s))
		}
		if l.bT(t, "selectable") {
			g.add("Selected", "selected // *rx.Signal[bool]; non-nil makes the chip a toggle")
		}
		if l.bT(t, "removable") {
			g.add("Removable", "true")
		}
		l.addCallback(t, g, "onChange", "OnChange", "func(selected bool) { /* a toggle chip was switched */ }")
		l.addCallback(t, g, "onRemove", "OnRemove", "func() { /* drop the chip */ }")
		return g.render("kit.Chip(ctx, kit.ChipOpts")
	})
}

// ---- Link ----------------------------------------------------------------------------

func linkLab() *lab {
	return newLab("link", "Link", []*param{
		textParam("label", "Label", "Read the calibration guide", false).in("content"),
		choiceParam("href", "Href", "/widgets", true, "/widgets", "https://github.com/monstercameron/GoWebFrameWerks", "none").in("content"),
		flagParam("external", "External", false, true).in("behaviour"),
		flagParam("quiet", "Quiet", false, true).in("appearance"),
		callback("onClick", "OnClick"),
		browser(onFocus, true), browser(onKey, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.LinkOpts{Common: l.common(), Label: l.text("label"), Href: hrefOf(l.s("href")), External: l.b("external"), Quiet: l.b("quiet")}
		if l.b("onClick") {
			o.OnClick = l.logNone("OnClick")
		}
		return kit.Link(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		if h := hrefOf(l.sT(t, "href")); h != "" {
			g.add("Href", strconv.Quote(h))
		}
		if l.bT(t, "external") {
			g.add("External", "true")
		}
		if l.bT(t, "quiet") {
			g.add("Quiet", "true")
		}
		l.addCallback(t, g, "onClick", "OnClick", "func() { /* before the link is followed */ }")
		return g.render("kit.Link(ctx, kit.LinkOpts")
	})
}

func hrefOf(choice string) string {
	if choice == "none" {
		return ""
	}
	return choice
}

// ---- Fieldset --------------------------------------------------------------------------

func fieldsetLab() *lab {
	return newLab("fieldset", "Fieldset", []*param{
		textParam("legend", "Legend", "Contact", false).in("content"),
		choiceParam("layout", "Layout", "stack", true, "stack", "row", "grid").in("appearance"),
		flagParam("required", "Required", false, true).in("states"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		textParam("error", "Error", "Fill in at least one way to reach you.", false).in("states"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		layout := kit.FieldsetStack
		switch l.s("layout") {
		case "row":
			layout = kit.FieldsetInline
		case "grid":
			layout = kit.FieldsetGrid
		}
		o := kit.FieldsetOpts{Common: l.common(), Legend: l.text("legend"), Layout: layout, Required: l.b("required"), Invalid: l.bFn("invalid"), Error: l.text("error"),
			Body: func(ctx context.Context) h.Node {
				return h.Fragment(
					kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "lab-fieldset-email"}, Label: kit.Lit("Email"), Kind: kit.KindEmail, Value: rx.New("")}),
					kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "lab-fieldset-phone"}, Label: kit.Lit("Phone"), Kind: kit.KindTel, Value: rx.New("")}),
					kit.Switch(ctx, kit.SwitchOpts{Common: kit.Common{ID: "lab-fieldset-sms"}, Label: kit.Lit("Text me"), On: rx.New(false)}))
			}}
		return kit.Fieldset(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Legend", quote(l.sT(t, "legend")))
		switch lay := l.sT(t, "layout"); lay {
		case "row":
			g.add("Layout", "kit.FieldsetInline")
		case "grid":
			g.add("Layout", "kit.FieldsetGrid")
		}
		if l.bT(t, "required") {
			g.add("Required", "true")
		}
		g.add("Invalid", "invalid // rx.Getter[bool]")
		g.add("Error", quote(l.sT(t, "error")))
		g.add("Body", "func(ctx context.Context) h.Node { return h.Fragment(kit.TextField(ctx, emailOpts) /* the controls */) }")
		return g.render("kit.Fieldset(ctx, kit.FieldsetOpts")
	})
}

// ---- Kbd ----------------------------------------------------------------------------------

func kbdLab() *lab {
	return newLab("kbd", "Kbd", []*param{
		textParam("keys", "Keys", "Ctrl+K", false).in("content"),
		textParam("label", "Label", "Control K", false).in("content"),
		browser(onFocus, false), browser(onKey, false), browser(onClick, true), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.KbdOpts{Common: l.common(), Keys: l.s("keys")}
		if s := l.s("label"); s != "" {
			o.Label = kit.Lit(s)
		}
		return kit.Kbd(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Keys", strconv.Quote(l.sT(t, "keys")))
		if s := l.sT(t, "label"); s != "" {
			g.add("Label", quote(s))
		}
		return g.render("kit.Kbd(ctx, kit.KbdOpts")
	})
}
