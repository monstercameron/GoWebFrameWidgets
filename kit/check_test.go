package kit

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func TestProblems(t *testing.T) {
	var (
		label     = Lit("Gap")
		named     = Common{ID: "x"}
		options   = []Option{{Value: "a", Label: Lit("A")}, {Value: "b", Label: Lit("B")}}
		described = []Option{{Value: "a", Label: Lit("A")}, {Value: "b", Label: Lit("B"), Description: Lit("About B.")}}
		text      = func() *rx.Signal[string] { return rx.New("") }
		number    = func(v float64) *rx.Signal[float64] { return rx.New(v) }
		busy      = func(*rx.Track) bool { return false }
	)
	// want lists a fragment of each expected problem, in order. None means the
	// options are fine and nothing may be reported.
	tests := []struct {
		name string
		got  []string
		want []string
	}{
		{"button ok", ButtonOpts{Label: label}.problems(), nil},
		{"button busy ok", ButtonOpts{Label: label, Busy: busy, BusyLabel: label, Spinner: SpinnerRing}.problems(), nil},
		{"button unnamed", ButtonOpts{}.problems(), []string{"no accessible name"}},
		{"button blank icon", ButtonOpts{Label: label, IconOnly: true}.problems(), []string{"Icon is empty"}},
		{"button bad enum", ButtonOpts{Common: Common{Size: "large"}, Label: label, HoverFX: "float"}.problems(), []string{`Size "large"`, `HoverFX "float"`}},
		{"button bad variant", ButtonOpts{Label: label, Variant: 9}.problems(), []string{"Variant 9"}},
		{"button link options", ButtonOpts{Label: label, Href: "/", Type: TypeSubmit, Pressed: busy}.problems(), []string{"toggle", "Type is ignored"}},
		{"button inert options", ButtonOpts{Label: label, Target: "_blank", OnLongPress: func() {}, BusyLabel: label, ConfirmWindow: 1}.problems(),
			[]string{"Target", "OnLongPress never fires", "ConfirmWindow", "BusyLabel"}},
		{"button description without id", ButtonOpts{Common: Common{Description: label}, Label: label}.problems(), []string{"Common.ID"}},

		{"checkbox ok", CheckboxOpts{Label: label, Checked: rx.New(false)}.problems(), nil},
		{"checkbox nil and unseen error", CheckboxOpts{Label: label, Error: label}.problems(), []string{"Checked is nil", "without Invalid"}},
		{"switch nil", SwitchOpts{Label: label}.problems(), []string{"On is nil"}},

		{"image ok", ImageOpts{Src: "/a.jpg", Alt: label, Width: 800, Height: 600, Aspect: ImageAspect16x10, Position: ImagePositionTop}.problems(), nil},
		{"image no alt or size", ImageOpts{Src: "/a.jpg"}.problems(), []string{"Alt is empty", "Width and Height"}},
		{"image decorative with alt", ImageOpts{Src: "/a.jpg", Alt: label, Decorative: true, Width: 1, Height: 1}.problems(), []string{"Alt is ignored with Decorative"}},
		{"image without src", ImageOpts{Alt: label, Width: 1, Height: 1}.problems(), []string{"Src is empty"}},
		{"image preview", ImageOpts{Preview: rx.Const(h.PreviewURL{}), Alt: label, Width: 1, Height: 1}.problems(), nil},
		{"image preview and src", ImageOpts{Preview: rx.Const(h.PreviewURL{}), Src: "/a.jpg", Priority: true, Alt: label, Width: 1, Height: 1}.problems(), []string{"are ignored with Preview", "Priority has no effect"}},
		{"image bad aspect", ImageOpts{Src: "/a.jpg", Alt: label, Width: 1, Height: 1, Aspect: "7-3"}.problems(), []string{`Aspect "7-3"`}},
		{"image narrow without dark", ImageOpts{Src: "/a.jpg", DarkNarrowSrc: "/p.jpg", Alt: label, Width: 1, Height: 1}.problems(), []string{"DarkNarrowSrc is ignored"}},
		{"image sizes without widths", ImageOpts{Src: "/a.jpg", Sizes: "100vw", Alt: label, Width: 1, Height: 1}.problems(), []string{"Sizes is ignored"}},
		{"radio ok", RadioGroupOpts{Legend: label, Value: rx.New("a"), Options: options}.problems(), nil},
		{"radio stray value", RadioGroupOpts{Legend: label, Value: rx.New("z"), Options: options}.problems(), []string{`"z" matches no option`}},
		{"radio inline description", RadioGroupOpts{Legend: label, Value: rx.New("a"), Options: described, Layout: RadioInline}.problems(), []string{`option "b" is not shown`}},
		{"radio stack description ok", RadioGroupOpts{Legend: label, Value: rx.New("a"), Options: described}.problems(), nil},
		{"radio inline empty description ok", RadioGroupOpts{Legend: label, Value: rx.New("a"), Options: []Option{{Value: "a", Label: label, Description: Fn(rx.Const(""))}}, Layout: RadioInline}.problems(), nil},
		{"segmented bad options", SegmentedOpts{Label: label, Value: text(), Options: []Option{{Value: "a"}, {Value: "a", Label: label}}}.problems(),
			[]string{"Options[0] has no Label", "repeats the Value"}},
		{"segmented empty", SegmentedOpts{Label: label, Value: text()}.problems(), []string{"Options is empty"}},
		{"select with placeholder ok", SelectOpts{Label: label, Value: text(), Options: options, Placeholder: label}.problems(), nil},
		{"select without placeholder", SelectOpts{Label: label, Value: text(), Options: options}.problems(), []string{"no Placeholder"}},

		{"text ok", TextFieldOpts{Label: label, Value: text(), Kind: KindPassword, Revealable: true}.problems(), nil},
		{"text lengths", TextFieldOpts{Label: label, Value: text(), MinLength: 9, MaxLength: 3}.problems(), []string{"MinLength"}},
		{"text multiline", TextFieldOpts{Label: label, Value: text(), Multiline: true, Kind: KindEmail, Clearable: true}.problems(), []string{"Clearable", "Kind is ignored"}},

		{"date ok", DateFieldOpts{Label: label, Value: rx.New("2026-12-19"), Min: "2026-01-01"}.problems(), nil},
		{"date format", DateFieldOpts{Label: label, Value: rx.New("19/12/2026")}.problems(), []string{"date format"}},
		{"date range", DateFieldOpts{Label: label, Value: text(), Min: "2026-12-31", Max: "2026-01-01"}.problems(), []string{"Min is after Max"}},
		{"time past midnight ok", DateFieldOpts{Label: label, Kind: DateClock, Value: text(), Min: "22:00", Max: "06:00"}.problems(), nil},

		{"number ok", NumberFieldOpts{Label: label, Value: number(5), Min: F(0), Max: F(10)}.problems(), nil},
		{"number outside", NumberFieldOpts{Label: label, Value: number(11), Max: F(10)}.problems(), []string{"above the maximum 10"}},
		{"number reversed", NumberFieldOpts{Label: label, Value: number(1), Min: F(9), Max: F(1), Step: -1}.problems(), []string{"Min is greater", "Step is negative"}},
		{"slider unset range ok", SliderOpts{Label: label, Value: number(50)}.problems(), nil},
		{"slider reversed", SliderOpts{Label: label, Value: number(1), Min: 10, Max: 5}.problems(), []string{"greater than Min"}},
		{"slider outside", SliderOpts{Label: label, Value: number(101)}.problems(), []string{"above the maximum 100"}},

		{"currency mode ok", CurrencyFieldOpts{InputMode: "numeric"}.problems(), nil},
		{"currency mode case", CurrencyFieldOpts{InputMode: "TEXT"}.problems(), nil},
		{"currency mode bad", CurrencyFieldOpts{InputMode: "number"}.problems(), []string{`InputMode "number"`}},
		{"color ok", ColorFieldOpts{Label: label, Value: rx.New("#D2291c"), Presets: []string{"#000000"}}.problems(), nil},
		{"color bad", ColorFieldOpts{Label: label, Value: rx.New("red"), Presets: []string{"#fff"}}.problems(), []string{`Value "red"`, "Presets[0]"}},
		{"file capture", FileFieldOpts{Label: label, Capture: "front"}.problems(), []string{`Capture "front"`}},
		{"progress indeterminate ok", ProgressOpts{Label: label, Indeterminate: true}.problems(), nil},
		{"progress nil", ProgressOpts{Label: label}.problems(), []string{"Value is nil"}},
		{"meter thresholds", MeterOpts{Label: label, Value: func(*rx.Track) float64 { return 5 }, Low: F(90), High: F(120)}.problems(),
			[]string{"High 120 is above"}},
		{"meter target without text", MeterOpts{Label: label, Value: func(*rx.Track) float64 { return 5 }, Target: rx.Const(4.0)}.problems(), []string{"set TargetText"}},
		{"meter target with text", MeterOpts{Label: label, Value: func(*rx.Track) float64 { return 5 }, Target: rx.Const(4.0), TargetText: Lit("Day 4")}.problems(), nil},
		{"disclosure", DisclosureOpts{Common: named}.problems(), []string{"no accessible name", "Body is empty"}},

		{"search ok", SearchFieldOpts{Label: label, Value: text(), Submit: true, Debounce: 1, OnSearch: func(string) {}}.problems(), nil},
		{"search inert", SearchFieldOpts{Label: label, Value: text(), Submit: true, Debounce: 1}.problems(), []string{"Debounce does nothing", "Submit shows a button"}},
		{"search nil and negative", SearchFieldOpts{Debounce: -1}.problems(), []string{"no accessible name", "Value is nil", "Debounce is negative"}},

		{"rating ok", RatingOpts{Label: label, Value: rx.New(3), Max: 5}.problems(), nil},
		{"rating bad", RatingOpts{Label: label, Value: rx.New(7), Max: 5, Error: label}.problems(), []string{"Value 7 is outside 0 to 5", "without Invalid"}},
		{"rating too many", RatingOpts{Label: label, Value: rx.New(0), Max: 40}.problems(), []string{"Max 40"}},
		{"rating nil", RatingOpts{Label: label, Max: -1}.problems(), []string{"Max is negative", "Value is nil"}},

		{"range ok", RangeSliderOpts{Label: label, Low: number(10), High: number(90), MinGap: 5}.problems(), nil},
		{"range crossed", RangeSliderOpts{Label: label, Low: number(80), High: number(20)}.problems(), []string{"Low is greater than High"}},
		{"range nil", RangeSliderOpts{Label: label, MinGap: -1, Step: -1}.problems(), []string{"Low is nil", "High is nil", "Step is negative", "MinGap is negative"}},
		{"range gap too wide", RangeSliderOpts{Label: label, Low: number(0), High: number(100), MinGap: 100}.problems(), []string{"MinGap is as wide"}},
		{"range reversed", RangeSliderOpts{Label: label, Min: 10, Max: 5}.problems(), []string{"greater than Min"}},

		{"combobox ok", ComboboxOpts{Label: label, Value: text(), Options: options}.problems(), nil},
		{"combobox custom ok", ComboboxOpts{Label: label, Value: rx.New("anything"), AllowCustom: true}.problems(), nil},
		{"combobox empty", ComboboxOpts{Label: label, Value: text()}.problems(), []string{"Options is empty and AllowCustom is off"}},
		{"combobox stray", ComboboxOpts{Label: label, Value: rx.New("z"), Options: options}.problems(), []string{`"z" matches no option`}},

		{"multiselect ok", MultiSelectOpts{Label: label, Values: NewList("a"), Options: options, Max: 2}.problems(), nil},
		{"multiselect bad", MultiSelectOpts{Label: label, Values: NewList("a", "a", "z"), Options: options, Max: 2}.problems(), []string{`repeats "a"`, `"z", which matches no option`, "more than Max 2"}},
		{"multiselect nil", MultiSelectOpts{Max: -1}.problems(), []string{"no accessible name", "Options is empty", "Values is nil", "Max is negative"}},

		{"pin ok", PinInputOpts{Label: label, Value: rx.New("123"), Length: 4}.problems(), nil},
		{"pin letters", PinInputOpts{Label: label, Value: rx.New("12ab"), Length: 3}.problems(), []string{"characters the cells refuse", "longer than Length 3"}},
		{"pin alphanumeric ok", PinInputOpts{Label: label, Value: rx.New("12ab"), Length: 4, Alphanumeric: true}.problems(), nil},
		{"pin size", PinInputOpts{Label: label, Value: text(), Length: 40}.problems(), []string{"Length 40"}},

		{"toggle ok", ToggleGroupOpts{Label: label, Values: NewList("a"), Options: options}.problems(), nil},
		{"toggle single holds many", ToggleGroupOpts{Label: label, Values: NewList("a", "b"), Options: options}.problems(), []string{"Multiple is off"}},
		{"toggle description", ToggleGroupOpts{Common: Common{Description: label}, Label: label, Values: NewList(), Options: options}.problems(), []string{"Description is not shown"}},

		{"checkboxes ok", CheckboxGroupOpts{Legend: label, Values: NewList("b"), Options: options, SelectAll: true}.problems(), nil},
		{"checkboxes inline description", CheckboxGroupOpts{Legend: label, Values: NewList(), Options: described, Layout: RadioInline}.problems(), []string{`option "b" is not shown`}},
		{"checkboxes bad", CheckboxGroupOpts{Legend: label, Values: NewList("z"), Options: options[:1], SelectAll: true, Layout: 7}.problems(), []string{"Layout 7", "matches no option", "SelectAll needs"}},

		{"chip ok", ChipOpts{Label: label, Removable: true, OnRemove: func() {}}.problems(), nil},
		{"chip inert", ChipOpts{Label: label, Removable: true, OnChange: func(bool) {}, OnRemove: nil}.problems(), []string{"Removable shows a remove button", "OnChange never fires"}},
		{"chip remove without flag", ChipOpts{Label: label, OnRemove: func() {}}.problems(), []string{"OnRemove never fires"}},

		{"link ok", LinkOpts{Label: label, Href: "/docs"}.problems(), nil},
		{"link external ok", LinkOpts{Label: label, Href: "https://example.com", External: true}.problems(), nil},
		{"link no href", LinkOpts{Label: label}.problems(), []string{"Href is empty"}},
		{"link url not external", LinkOpts{Label: label, Href: "https://example.com"}.problems(), []string{"no hint; set External for a new tab, or Target: kit.LinkSelf"}},
		{"link url kept in tab", LinkOpts{Label: label, Href: "https://example.com", Target: LinkSelf}.problems(), nil},
		{"button badge icon only", ButtonOpts{Label: label, Icon: "x", IconOnly: true, Badge: Lit("3")}.problems(), []string{"remove Badge or IconOnly"}},
		{"link path external", LinkOpts{Label: label, Href: "/docs", External: true}.problems(), []string{"External is set"}},

		{"fieldset ok", FieldsetOpts{Legend: label, Body: func(context.Context) h.Node { return h.T("x") }}.problems(), nil},
		{"fieldset empty", FieldsetOpts{Layout: "wide", Error: label}.problems(), []string{"no accessible name", `Layout "wide"`, "Body is empty", "without Invalid"}},

		{"kbd ok", KbdOpts{Keys: "Ctrl+K"}.problems(), nil},
		{"kbd bad", KbdOpts{Keys: "Ctrl K"}.problems(), []string{"space"}},
		{"kbd empty", KbdOpts{}.problems(), []string{"Keys is empty"}},

		{"text rows ok", TextFieldOpts{Label: label, Value: text(), Multiline: true, Rows: 4, AutoGrow: true}.problems(), nil},
		{"text rows single line", TextFieldOpts{Label: label, Value: text(), Rows: 4, AutoGrow: true}.problems(), []string{"Rows and AutoGrow apply only"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if len(tt.got) != len(tt.want) {
				t.Fatalf("got %q, want %d problem(s) like %q", tt.got, len(tt.want), tt.want)
			}
			for i, w := range tt.want {
				if !strings.Contains(tt.got[i], w) {
					t.Errorf("got %q, want it to mention %q", tt.got[i], w)
				}
			}
		})
	}
}

func TestDateFits(t *testing.T) {
	tests := []struct {
		kind DateKind
		in   string
		want bool
	}{
		{DateDay, "2026-02-30", false},
		{DateClock, "09:30:15", true},
		{DateLocal, "2026-12-19T09:30", true},
		{DateMonth, "2026-13", false},
		{DateWeek, "2026-W51", true},
		{DateWeek, "2026-W54", false},
	}
	for _, tt := range tests {
		if got := dateFits(tt.kind, tt.in); got != tt.want {
			t.Errorf("dateFits(%s, %q) got %v, want %v", tt.kind, tt.in, got, tt.want)
		}
	}
}
