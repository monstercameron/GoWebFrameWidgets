package kit

import (
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

func TestProblems(t *testing.T) {
	var (
		label   = Lit("Gap")
		named   = Common{ID: "x"}
		options = []Option{{Value: "a", Label: Lit("A")}, {Value: "b", Label: Lit("B")}}
		text    = func() *rx.Signal[string] { return rx.New("") }
		number  = func(v float64) *rx.Signal[float64] { return rx.New(v) }
		busy    = func(*rx.Track) bool { return false }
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

		{"radio ok", RadioGroupOpts{Legend: label, Value: rx.New("a"), Options: options}.problems(), nil},
		{"radio stray value", RadioGroupOpts{Legend: label, Value: rx.New("z"), Options: options}.problems(), []string{`"z" matches no option`}},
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

		{"color ok", ColorFieldOpts{Label: label, Value: rx.New("#D2291c"), Presets: []string{"#000000"}}.problems(), nil},
		{"color bad", ColorFieldOpts{Label: label, Value: rx.New("red"), Presets: []string{"#fff"}}.problems(), []string{`Value "red"`, "Presets[0]"}},
		{"file capture", FileFieldOpts{Label: label, Capture: "front"}.problems(), []string{`Capture "front"`}},
		{"progress indeterminate ok", ProgressOpts{Label: label, Indeterminate: true}.problems(), nil},
		{"progress nil", ProgressOpts{Label: label}.problems(), []string{"Value is nil"}},
		{"meter thresholds", MeterOpts{Label: label, Value: func(*rx.Track) float64 { return 5 }, Low: F(90), High: F(120)}.problems(),
			[]string{"High 120 is above"}},
		{"disclosure", DisclosureOpts{Common: named}.problems(), []string{"no accessible name", "Body is empty"}},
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
