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
		choiceParam("minLength", "MinLength", "0", true, "0", "2", "3").in("behaviour"),
		callback("onInput", "OnInput"), callback("onSearch", "OnSearch"), callback("onSearchReason", "OnSearchReason"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := rx.New("")
		o := kit.SearchFieldOpts{Common: l.common(), Label: l.text("label"), Value: v, Placeholder: l.text("placeholder"), Clearable: l.b("clearable"),
			Submit: l.b("submit"), Loading: l.bFn("loading"), Debounce: ms(l.s("debounce")), MinLength: int(floatOf(l.s("minLength")))}
		if l.b("onInput") {
			o.OnInput = l.logValue("OnInput")
		}
		if l.b("onSearch") {
			o.OnSearch = l.logValue("OnSearch")
		}
		if l.b("onSearchReason") {
			o.OnSearchReason = func(query string, reason kit.SearchTrigger) {
				l.logf("OnSearchReason(" + strconv.Quote(query) + ", " + string(reason) + ")")
			}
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
		if n := l.sT(t, "minLength"); n != "0" {
			g.add("MinLength", n)
		}
		l.addCallback(t, g, "onInput", "OnInput", "func(query string) { /* every keystroke */ }")
		l.addCallback(t, g, "onSearch", "OnSearch", "func(query string) { /* Enter, the button, a pause or clear */ }")
		l.addCallback(t, g, "onSearchReason", "OnSearchReason", "func(query string, reason kit.SearchTrigger) { /* inspect the trigger */ }")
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
		flagParam("fractional", "Fractional", false, true).in("content"),
		flagParam("required", "Required", false, true).in("states"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		textParam("error", "Error", "Give a rating to continue.", false).in("states"),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := rx.New(3)
		o := kit.RatingOpts{Common: l.common(), Label: l.text("label"), Value: v, Max: int(floatOf(l.s("max"))), Clearable: l.b("clearable"),
			ReadOnly: l.bFn("readOnly"), Required: l.b("required"), Invalid: l.bFn("invalid"), Error: l.text("error")}
		if l.b("fractional") {
			o.Value = nil
			o.Fractional = rx.New(min(3.5, float64(o.Max)))
			o.Step = 0.5
			o.Symbol = kit.RatingHearts
		}
		if l.b("onInput") {
			o.OnInput = l.logNumber("OnInput")
		}
		if l.b("onChange") {
			if o.Fractional != nil {
				o.OnFractionalChange = l.logNumber("OnFractionalChange")
			} else {
				o.OnChange = l.logInt("OnChange")
			}
		}
		display := func(t *rx.Track) string {
			if o.Fractional != nil {
				return strconv.FormatFloat(o.Fractional.Get(t), 'f', -1, 64)
			}
			return strconv.Itoa(v.Get(t))
		}
		return h.Div(ds.ColStack, kit.Rating(ctx, o), readout(ctx, display))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		if !l.bT(t, "fractional") {
			g.add("Value", "stars // *rx.Signal[int]")
		}
		if l.bT(t, "onInput") {
			g.add("OnInput", "func(value float64) { /* selected value */ }")
		}
		if l.bT(t, "fractional") {
			g.add("Fractional", "score // *rx.Signal[float64]")
			g.add("Step", "0.5")
			g.add("Symbol", "kit.RatingHearts")
		}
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
		if l.bT(t, "fractional") {
			l.addCallback(t, g, "onChange", "OnFractionalChange", "func(score float64) { /* zero when cleared */ }")
		} else {
			l.addCallback(t, g, "onChange", "OnChange", "func(stars int) { /* zero when cleared */ }")
		}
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
		choiceParam("step", "Step", "1", true, "0.1", "1", "5", "10").in("range"),
		choiceParam("minGap", "MinGap", "0", true, "0", "5", "20").in("range"),
		choiceParam("maxGap", "MaxGap", "0", true, "0", "20", "50").in("range"),
		choiceParam("policy", "Policy", "clamp", true, "clamp", "push").in("range"),
		flagParam("locked", "Locked", false, true).in("behaviour"),
		flagParam("marks", "Marks", true, true).in("range"),
		choiceParam("valuePosition", "ValuePosition", "end", true, "end", "below", "hidden").in("content"),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		min, max := floatOf(l.s("min")), floatOf(l.s("max"))
		low, high := rx.New(min+(max-min)/4), rx.New(max-(max-min)/4)
		policy := kit.RangeClamp
		if l.s("policy") == "push" {
			policy = kit.RangePush
		}
		o := kit.RangeSliderOpts{Common: l.common(), Label: l.text("label"), Low: low, High: high, Min: min, Max: max, Step: floatOf(l.s("step")),
			MinGap: floatOf(l.s("minGap")), MaxGap: floatOf(l.s("maxGap")), Policy: policy, Locked: l.b("locked")}
		if l.b("marks") {
			for _, v := range []float64{min, (min + max) / 2, max} {
				o.Marks = append(o.Marks, kit.SliderMark{Value: v, Label: kit.Lit(strconv.FormatFloat(v, 'f', -1, 64))})
			}
		}
		switch l.s("valuePosition") {
		case "below":
			o.ValuePosition = kit.SliderValueBelow
		case "hidden":
			o.ValuePosition = kit.SliderValueHidden
		}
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
		if m := l.sT(t, "maxGap"); m != "0" {
			g.add("MaxGap", m)
		}
		if l.sT(t, "policy") == "push" {
			g.add("Policy", "kit.RangePush")
		}
		if l.bT(t, "locked") {
			g.add("Locked", "true")
		}
		if l.bT(t, "marks") {
			lo, hi := floatOf(l.sT(t, "min")), floatOf(l.sT(t, "max"))
			var marks []string
			for _, v := range []float64{lo, (lo + hi) / 2, hi} {
				value := strconv.FormatFloat(v, 'f', -1, 64)
				marks = append(marks, "{Value: "+value+", Label: "+quote(value)+"}")
			}
			g.add("Marks", "[]kit.SliderMark{"+strings.Join(marks, ", ")+"}")
		}
		switch l.sT(t, "valuePosition") {
		case "below":
			g.add("ValuePosition", "kit.SliderValueBelow")
		case "hidden":
			g.add("ValuePosition", "kit.SliderValueHidden")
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
		flagParam("loadError", "LoadError", false, false).in("states"),
		textParam("loadErrorText", "LoadErrorText", "Couldn't load results.", true).in("states"),
		flagParam("live", "OptionsFn", false, true).in("behaviour"),
		flagParam("loading", "Loading", false, false).in("states"),
		flagParam("filter", "Filter", false, true).in("behaviour"),
		flagParam("rich", "OptionContent", false, true).in("content"),
		flagParam("allowCustom", "AllowCustom", false, true).in("behaviour"),
		flagParam("required", "Required", false, true).in("states"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		textParam("error", "Error", "Choose a destination.", false).in("states"),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := rx.New("")
		rows := rx.NewEqual(cityOptions(), nil)
		o := kit.ComboboxOpts{Common: l.common(), Label: l.text("label"), Value: v, Options: cityOptions(), Placeholder: l.text("placeholder"),
			AllowCustom: l.b("allowCustom"), Required: l.b("required"), Invalid: l.bFn("invalid"), Error: l.text("error"), Filter: l.b("filter"), Loading: l.bFn("loading"), LoadError: l.bFn("loadError")}
		if l.b("live") {
			o.OptionsFn = rows.Get
		}
		if l.b("rich") {
			o.OptionLabel = func(op kit.Option) string { return op.Label.Resolve(ctx) }
			o.OptionContent = func(_ context.Context, op kit.Option) h.Node { return h.Span(ds.Muted, h.T("· "+op.Value)) }
		}
		if s := l.s("loadErrorText"); s != "" {
			o.LoadErrorText = kit.Lit(s)
		}
		if s := l.s("noResults"); s != "" {
			o.NoResults = kit.Lit(s)
		}
		if l.b("live") || l.b("onInput") {
			o.OnInput = func(query string) {
				if l.b("onInput") {
					l.logValue("OnInput")(query)
				}
				if l.b("live") {
					rows.Set(filterCities(query))
				}
			}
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
		if l.bT(t, "live") {
			g.add("OptionsFn", "func(t *rx.Track) []kit.Option { return latestOptions.Get(t) } // publish only if the query sequence is still current")
		}
		if l.bT(t, "loading") {
			g.add("Loading", "loading.Get")
		}
		if l.bT(t, "loadError") {
			g.add("LoadError", "loadError.Get")
		}
		if s := l.sT(t, "loadErrorText"); s != "" {
			g.add("LoadErrorText", quote(s))
		}
		if l.bT(t, "filter") {
			g.add("Filter", "true")
		}
		if l.bT(t, "rich") {
			g.add("OptionLabel", "func(op kit.Option) string { return op.Label.Resolve(ctx) }")
			g.add("OptionContent", "func(ctx context.Context, op kit.Option) h.Node { return h.Span(ds.Muted, h.T(op.Value)) }")
		}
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
		l.addCallback(t, g, "onInput", "OnInput", "func(query string) { requestID.Set(requestID.Peek()+1); id := requestID.Peek(); search(query, func(rows []kit.Option) { if requestID.Peek() == id { latestOptions.Set(rows) } }) }")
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
		flagParam("loadError", "LoadError", false, false).in("states"),
		textParam("loadErrorText", "LoadErrorText", "Couldn't load results.", true).in("states"),
		choiceParam("max", "Max", "0", true, "0", "2", "3").in("behaviour"),
		flagParam("live", "OptionsFn", false, true).in("behaviour"),
		flagParam("loading", "Loading", false, false).in("states"),
		flagParam("filter", "Filter", false, true).in("behaviour"),
		flagParam("dropMissing", "DropMissing", false, true).in("behaviour"),
		choiceParam("chipLimit", "ChipLimit", "0", true, "0", "2", "3").in("behaviour"),
		flagParam("noBatch", "NoBatch", false, true).in("behaviour"),
		flagParam("required", "Required", false, true).in("states"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		textParam("error", "Error", "Choose at least one.", false).in("states"),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := kit.NewList("ber")
		rows := rx.NewEqual(cityOptions(), nil)
		o := kit.MultiSelectOpts{Common: l.common(), Label: l.text("label"), Values: v, Options: cityOptions(), Placeholder: l.text("placeholder"),
			Max: int(floatOf(l.s("max"))), Required: l.b("required"), Invalid: l.bFn("invalid"), Error: l.text("error"), Loading: l.bFn("loading"),
			ChipLimit: int(floatOf(l.s("chipLimit"))), Filter: l.b("filter"), DropMissing: l.b("dropMissing"), LoadError: l.bFn("loadError"), NoBatch: l.b("noBatch")}
		if s := l.s("loadErrorText"); s != "" {
			o.LoadErrorText = kit.Lit(s)
		}
		if l.b("live") {
			o.OptionsFn = rows.Get
		}
		if s := l.s("noResults"); s != "" {
			o.NoResults = kit.Lit(s)
		}
		if l.b("onChange") {
			o.OnChange = l.logList("OnChange")
		}
		if l.b("live") {
			o.OnInput = func(query string) {
				if l.b("onInput") {
					l.logValue("OnInput")(query)
				}
				rows.Set(filterCities(query))
			}
		} else if l.b("onInput") {
			o.OnInput = l.logValue("OnInput")
		}
		return h.Div(ds.ColStack, kit.MultiSelect(ctx, o), readout(ctx, func(t *rx.Track) string { return strings.Join(v.Get(t), ", ") }))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Values", "cities // *rx.Signal[[]string], made with kit.NewList()")
		g.add("Options", cityOptionsCode)
		if l.bT(t, "live") {
			g.add("OptionsFn", "func(t *rx.Track) []kit.Option { return latestOptions.Get(t) } // discard results for older queries")
		}
		if l.bT(t, "loading") {
			g.add("Loading", "loading.Get")
		}
		if l.bT(t, "loadError") {
			g.add("LoadError", "loadError.Get")
		}
		if s := l.sT(t, "loadErrorText"); s != "" {
			g.add("LoadErrorText", quote(s))
		}
		if l.bT(t, "dropMissing") {
			g.add("DropMissing", "true")
		}
		if l.bT(t, "filter") {
			g.add("Filter", "true")
		}
		if l.sT(t, "chipLimit") != "0" {
			g.add("ChipLimit", l.sT(t, "chipLimit"))
		}
		if l.bT(t, "noBatch") {
			g.add("NoBatch", "true")
		}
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
		l.addCallback(t, g, "onInput", "OnInput", "func(query string) { requestID.Set(requestID.Peek()+1); id := requestID.Peek(); search(query, func(rows []kit.Option) { if requestID.Peek() == id { latestOptions.Set(rows) } }) }")
		l.addCallback(t, g, "onChange", "OnChange", "func(values []string) { /* added, removed or batch changed */ }")
		return g.render("kit.MultiSelect(ctx, kit.MultiSelectOpts")
	})
}

func filterCities(query string) []kit.Option {
	if query == "" {
		return cityOptions()
	}
	var matches []kit.Option
	for _, op := range cityOptions() {
		if strings.Contains(strings.ToLower(op.Label.Resolve(context.Background())), strings.ToLower(query)) {
			matches = append(matches, op)
		}
	}
	return matches
}

// ---- Pin input -------------------------------------------------------------------

func pinLab() *lab {
	return newLab("pin", "PinInput", []*param{
		textParam("label", "Label", "Verification code", false).in("content"),
		choiceParam("length", "Length", "6", true, "4", "6", "8").in("content"),
		flagParam("alphanumeric", "Alphanumeric", false, true).in("behaviour"),
		flagParam("mask", "Mask", false, true).in("behaviour"),
		textParam("name", "Name", "verification", false).in("content"),
		choiceParam("groupSize", "GroupSize", "0", true, "0", "2", "3", "4").in("appearance"),
		textParam("separator", "Separator", "–", false).in("appearance"),
		flagParam("required", "Required", false, true).in("states"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		textParam("error", "Error", "That code is not right.", false).in("states"),
		callback("onChange", "OnChange"), callback("onComplete", "OnComplete"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := rx.New("")
		o := kit.PinInputOpts{Common: l.common(), Label: l.text("label"), Value: v, Length: int(floatOf(l.s("length"))), Alphanumeric: l.b("alphanumeric"),
			Name: l.s("name"), GroupSize: int(floatOf(l.s("groupSize"))), Separator: l.s("separator"),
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
		if l.sT(t, "name") != "" {
			g.add("Name", strconv.Quote(l.sT(t, "name")))
		}
		if l.sT(t, "groupSize") != "0" {
			g.add("GroupSize", l.sT(t, "groupSize"))
			g.add("Separator", strconv.Quote(l.sT(t, "separator")))
		}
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
		flagParam("joined", "Joined", false, true).in("appearance"),
		flagParam("requireOne", "RequireOne", false, true).in("behaviour"),
		choiceParam("minimum", "MinSelections", "0", true, "0", "1", "2").in("behaviour"),
		choiceParam("maximum", "MaxSelections", "0", true, "0", "1", "2").in("behaviour"),
		choiceParam("orientation", "Orientation", "horizontal", true, "horizontal", "vertical").in("appearance"),
		flagParam("equalWidth", "EqualWidth", false, true).in("appearance"),
		flagParam("rtl", "RightToLeft", false, true).in("appearance"),
		callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		v := kit.NewList("b")
		orientation := kit.Horizontal
		if l.s("orientation") == "vertical" {
			orientation = kit.Vertical
		}
		o := kit.ToggleGroupOpts{Common: l.common(), Label: l.text("label"), Values: v, Multiple: l.b("multiple"), Wrap: l.b("wrap"), Joined: l.b("joined"), RequireOne: l.b("requireOne"), MinSelections: int(floatOf(l.s("minimum"))), MaxSelections: int(floatOf(l.s("maximum"))), Orientation: orientation, EqualWidth: l.b("equalWidth"), RightToLeft: l.b("rtl"),
			Options: []kit.Option{{Value: "b", Label: kit.Lit("Bold"), Leading: func(ctx context.Context) h.Node { return h.Span(h.T("B")) }}, {Value: "i", Label: kit.Lit("Italic")}, {Value: "u", Label: kit.Lit("Underline")},
				{Value: "s", Label: kit.Lit("Strike"), Disabled: true}}}
		if l.b("onChange") {
			o.OnChange = l.logList("OnChange")
		}
		return h.Div(ds.ColStack, wideStyle.Sheet(), kit.ToggleGroup(ctx, o), readout(ctx, func(t *rx.Track) string { return strings.Join(v.Get(t), ", ") }))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Values", "style // *rx.Signal[[]string], made with kit.NewList()")
		g.add("Options", `[]kit.Option{{Value: "b", Label: kit.Lit("Bold"), Leading: func(ctx context.Context) h.Node { return h.Span(h.T("B")) }}, /* and the rest */}`)
		if l.bT(t, "multiple") {
			g.add("Multiple", "true")
		}
		if l.bT(t, "wrap") {
			g.add("Wrap", "true")
		}
		if l.bT(t, "joined") {
			g.add("Joined", "true")
		}
		if l.bT(t, "requireOne") {
			g.add("RequireOne", "true")
		}
		if l.sT(t, "minimum") != "0" {
			g.add("MinSelections", l.sT(t, "minimum"))
		}
		if l.sT(t, "maximum") != "0" {
			g.add("MaxSelections", l.sT(t, "maximum"))
		}
		if l.sT(t, "orientation") == "vertical" {
			g.add("Orientation", "kit.Vertical")
		}
		if l.bT(t, "equalWidth") {
			g.add("EqualWidth", "true")
		}
		if l.bT(t, "rtl") {
			g.add("RightToLeft", "true")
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
		flagParam("live", "OptionsFn", false, true).in("behaviour"),
		textParam("name", "Name", "topics", true),
		choiceParam("min", "Min", "0", true, "0", "1"),
		choiceParam("max", "Max", "0", true, "0", "2", "3").in("behaviour"),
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
		options := []kit.Option{{Value: "drift", Label: kit.Lit("Drift"), Description: kit.Lit("A reading leaves its band.")}, {Value: "service", Label: kit.Lit("Service due"), Description: kit.Lit("A gauge needs calibration.")}, {Value: "sync", Label: kit.Lit("Sync errors"), Description: kit.Lit("A device failed to report.")}, {Value: "news", Label: kit.Lit("Product news"), Disabled: true}}
		o := kit.CheckboxGroupOpts{Common: l.common(), Legend: l.text("legend"), Values: v, Layout: layout, SelectAll: l.b("selectAll"), Name: l.s("name"), Min: l.num("min"), Max: l.num("max"), Options: options,
			Required: l.b("required"), Invalid: l.bFn("invalid"), Error: l.text("error"),
		}
		var change h.Node = h.Fragment()
		if l.b("live") {
			available := rx.NewEqual(options, nil)
			o.Options = nil
			o.OptionsFn = available.Get
			change = kit.Button(ctx, kit.ButtonOpts{Label: kit.Lit("Toggle sync alerts"), Variant: kit.Ghost, OnClick: func() {
				if len(available.Peek()) == len(options) {
					available.Set(options[:2])
				} else {
					available.Set(options)
				}
			}})
		}
		if l.b("onChange") {
			o.OnChange = l.logList("OnChange")
		}
		return h.Div(ds.ColStack, kit.CheckboxGroup(ctx, o), change, readout(ctx, func(t *rx.Track) string { return strings.Join(v.Get(t), ", ") }))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Legend", quote(l.sT(t, "legend")))
		g.add("Values", "topics // *rx.Signal[[]string], made with kit.NewList()")
		g.add("Name", strconv.Quote(l.sT(t, "name")))
		if n := l.sT(t, "min"); n != "0" {
			g.add("Min", n)
		}
		if n := l.sT(t, "max"); n != "0" {
			g.add("Max", n)
		}
		if l.bT(t, "live") {
			g.add("OptionsFn", "available.Get")
		} else {
			g.add("Options", `[]kit.Option{{Value: "drift", Label: kit.Lit("Drift"), Description: kit.Lit("A reading leaves its band.")}, /* and the rest */}`)
		}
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
		choiceParam("tone", "Tone", "neutral", true, "neutral", "success", "warning", "error").in("appearance"),
		flagParam("solid", "Emphasis", false, true).in("appearance"),
		textParam("maxText", "MaxText", "", true).in("content"),
		flagParam("slots", "Leading (avatar and count)", false, true).in("content"),
		callback("onChange", "OnChange"), callback("onRemove", "OnRemove"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.ChipOpts{Common: l.common(), Label: l.text("label"), Icon: l.s("icon"), Removable: l.b("removable"), Tone: kit.ChipTone(l.s("tone")), MaxText: l.num("maxText")}
		if l.b("slots") {
			o.Leading = func(context.Context) h.Node { return h.Span(h.T("A")) }
			o.Trailing = func(context.Context) h.Node { return h.Span(h.Aria("hidden", "true"), h.T("3")) }
			o.RemoveLabel = kit.Lit("Remove selected reading")
		}
		if l.b("solid") {
			o.Emphasis = kit.ChipSolid
		}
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
		if tone := l.sT(t, "tone"); tone != "neutral" {
			g.add("Tone", "kit.Chip"+title(tone))
		}
		if l.bT(t, "solid") {
			g.add("Emphasis", "kit.ChipSolid")
		}
		if max := l.num("maxText"); max > 0 {
			g.add("MaxText", strconv.Itoa(max))
		}
		if l.bT(t, "slots") {
			g.add("Leading", "func(context.Context) h.Node { return h.Span(h.T(\"A\")) }")
			g.add("Trailing", "func(context.Context) h.Node { return h.Span(h.T(\"3\")) }")
			g.add("RemoveLabel", "kit.Lit(\"Remove selected reading\")")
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
		flagParam("hrefFn", "HrefFn", false, true).in("content"),
		flagParam("external", "External", false, true).in("behaviour"),
		flagParam("quiet", "Quiet", false, true).in("appearance"),
		flagParam("inherit", "Inherit", false, true).in("appearance"),
		flagParam("standalone", "Standalone", false, true).in("appearance"),
		flagParam("noMark", "NoMark", false, true).in("appearance"),
		choiceParam("target", "Target", "default", true, "default", "self", "blank", "parent", "top").in("behaviour"),
		choiceParam("rel", "Rel", "default", true, "default", "noopener", "noreferrer", "external", "nofollow").in("behaviour"),
		textParam("download", "Download", "", true).in("behaviour"),
		callback("onClick", "OnClick"),
		browser(onFocus, true), browser(onKey, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.LinkOpts{Common: l.common(), Label: l.text("label"), External: l.b("external"), Quiet: l.b("quiet"), Inherit: l.b("inherit"), Standalone: l.b("standalone"), NoMark: l.b("noMark"), Download: l.s("download")}
		if l.b("hrefFn") {
			o.HrefFn = func(t *rx.Track) string { return hrefOf(l.sT(t, "href")) }
		} else {
			o.Href = hrefOf(l.s("href"))
		}
		o.Rel = kit.LinkRel(l.enum("rel", "default"))
		switch l.s("target") {
		case "self":
			o.Target = kit.LinkSelf
		case "blank":
			o.Target = kit.LinkBlank
		case "parent":
			o.Target = kit.LinkParent
		case "top":
			o.Target = kit.LinkTop
		}
		if l.b("onClick") {
			o.OnClick = l.logNone("OnClick")
		}
		return kit.Link(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		if l.bT(t, "hrefFn") {
			g.add("HrefFn", "rx.Const("+strconv.Quote(hrefOf(l.sT(t, "href")))+")")
		} else if h := hrefOf(l.sT(t, "href")); h != "" {
			g.add("Href", strconv.Quote(h))
		}
		if l.bT(t, "external") {
			g.add("External", "true")
		}
		if l.bT(t, "quiet") {
			g.add("Quiet", "true")
		}
		if l.bT(t, "inherit") {
			g.add("Inherit", "true")
		}
		if l.bT(t, "standalone") {
			g.add("Standalone", "true")
		}
		if l.bT(t, "noMark") {
			g.add("NoMark", "true")
		}
		if target := l.sT(t, "target"); target != "default" {
			g.add("Target", "kit.Link"+title(target))
		}
		if rel := map[string]string{"noopener": "kit.LinkNoOpener", "noreferrer": "kit.LinkNoReferrer", "external": "kit.LinkExternalRel", "nofollow": "kit.LinkNoFollow"}[l.sT(t, "rel")]; rel != "" {
			g.add("Rel", rel)
		}
		if download := l.sT(t, "download"); download != "" {
			g.add("Download", strconv.Quote(download))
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
		choiceParam("columns", "Columns", "2", true, "0", "2", "3", "4").in("appearance"),
		choiceParam("gap", "Gap", "default", true, "default", "compact", "roomy").in("appearance"),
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
		gap := kit.FieldsetGapDefault
		if l.s("gap") == "compact" {
			gap = kit.FieldsetGapCompact
		} else if l.s("gap") == "roomy" {
			gap = kit.FieldsetGapRoomy
		}
		cols := int(floatOf(l.s("columns")))
		o := kit.FieldsetOpts{Common: l.common(), Legend: l.text("legend"), Layout: layout, Columns: cols, Gap: gap, Required: l.b("required"), Invalid: l.bFn("invalid"), Error: l.text("error"),
			Body: func(ctx context.Context) h.Node {
				return h.Fragment(
					kit.FieldsetSpan(2, kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "lab-fieldset-address"}, Label: kit.Lit("Address"), Value: rx.New("")})),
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
		if c := l.sT(t, "columns"); c != "0" {
			g.add("Columns", c)
		}
		if gap := l.sT(t, "gap"); gap == "compact" {
			g.add("Gap", "kit.FieldsetGapCompact")
		} else if gap == "roomy" {
			g.add("Gap", "kit.FieldsetGapRoomy")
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
		textParam("keys", "Keys", "Ctrl+K", true).in("content"),
		textParam("label", "Label", "Control K", true).in("content"),
		choiceParam("platform", "Platform", "default", true, "default", "mac", "windows").in("appearance"),
		textParam("sequence", "Steps", "", true).in("content"),
		browser(onFocus, false), browser(onKey, false), browser(onClick, true), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		o := kit.KbdOpts{Common: l.common(), Keys: l.s("keys"), Platform: kit.KbdPlatform(l.enum("platform", "default"))}
		if s := l.s("label"); s != "" {
			o.Label = kit.Lit(s)
		}
		if second := l.s("sequence"); second != "" {
			o.Steps = []kit.KbdStep{kit.Chord(o.Keys, o.Label), kit.Chord(second, kit.Lit(second))}
			o.Keys, o.Label = "", kit.Text{}
		}
		return kit.Kbd(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		keys, label := l.sT(t, "keys"), l.sT(t, "label")
		if seq := l.sT(t, "sequence"); seq != "" {
			g.add("Steps", "[]kit.KbdStep{kit.Chord("+strconv.Quote(keys)+", "+quote(label)+"), kit.Chord("+strconv.Quote(seq)+", "+quote(seq)+")}")
		} else {
			g.add("Keys", strconv.Quote(keys))
			if label != "" {
				g.add("Label", quote(label))
			}
		}
		if p := l.sT(t, "platform"); p != "default" {
			g.add("Platform", "kit.KbdPlatform"+title(p))
		}
		return g.render("kit.Kbd(ctx, kit.KbdOpts")
	})
}
