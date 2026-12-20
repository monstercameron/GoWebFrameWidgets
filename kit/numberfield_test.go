//go:build !js || !wasm

package kit

import (
	"context"
	"math"
	"slices"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func mountNumber(t *testing.T, o NumberFieldOpts) (*testkit.TestDOM, *testkit.TestEl) {
	t.Helper()
	o.ID, o.Label = "amount", Lit("Amount")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(NumberField(ctx, o), h.Button(h.T("Next")))
	})
	return dom, dom.QueryAll("#amount")[0]
}

func TestNumberFieldRawEdits(t *testing.T) {
	raw, value := rx.New(""), rx.New(7.0)
	var edits []string
	var commits []float64
	dom, input := mountNumber(t, NumberFieldOpts{
		Value: value, RawValue: raw, Min: F(1), Max: F(10),
		OnInput:  func(s string) { edits = append(edits, s) },
		OnChange: func(v float64) { commits = append(commits, v) },
	})
	if got := input.Value(); got != "" {
		t.Fatalf("got initial text %q, want empty", got)
	}
	user := testkit.NewUser(dom.Env())
	user.Click(input)
	for _, s := range []string{"1.", "1.05", "1.0", "1.07", "1.070"} {
		input.Input(s)
		if got := input.Value(); got != s || raw.Peek() != s {
			t.Errorf("got text %q and raw value %q, want %q", got, raw.Peek(), s)
		}
	}
	input.Change("1.070")
	user.Tab()
	if got := input.Value(); got != "1.070" {
		t.Errorf("got committed text %q, want 1.070", got)
	}
	for _, s := range []string{"0", "11", "NaN", "+Inf", "-Inf", "1e309", ""} {
		user.Click(input)
		input.Input(s)
		input.Change(s)
		user.Tab()
		if got := raw.Peek(); got != s {
			t.Errorf("got raw value after blur %q, want %q", got, s)
		}
	}
	if !slices.Equal(commits, []float64{1.07}) {
		t.Errorf("got commits %v, want [1.07]", commits)
	}
	if got := value.Peek(); got != 7 {
		t.Errorf("got overridden Value %v, want 7", got)
	}
	raw.Set("2.00")
	value.Set(8)
	dom.Flush()
	if got := input.Value(); got != "2.00" {
		t.Errorf("got text after external update %q, want 2.00", got)
	}
	want := []string{"1.", "1.05", "1.0", "1.07", "1.070", "0", "11", "NaN", "+Inf", "-Inf", "1e309", ""}
	if !slices.Equal(edits, want) {
		t.Errorf("got input events %q, want %q", edits, want)
	}
}

func TestNumberFieldNumericEdits(t *testing.T) {
	value := rx.New(2.0)
	var commits []float64
	dom, input := mountNumber(t, NumberFieldOpts{
		Value: value, Min: F(1), Max: F(5),
		OnChange: func(v float64) { commits = append(commits, v) },
	})
	user := testkit.NewUser(dom.Env())
	user.Click(input)
	input.Input("1.05")
	input.Input("1.0")
	if got := input.Value(); got != "1.0" || value.Peek() != 1 {
		t.Errorf("got text %q and number %v, want 1.0 and 1", got, value.Peek())
	}
	user.Type(input, "7")
	if got := value.Peek(); got != 1.07 {
		t.Errorf("got number %v, want 1.07", got)
	}
	user.Clear(input)
	user.Tab()
	if got := input.Value(); got != "" || value.Peek() != 1.07 {
		t.Errorf("got blurred text %q and number %v, want empty and 1.07", got, value.Peek())
	}
	for _, v := range []string{"NaN", "-Inf", "Inf", "1e400", "0x1p2", "1_2"} {
		input.Change(v)
		if got := value.Peek(); got != 1.07 {
			t.Errorf("after %q got number %v, want 1.07", v, got)
		}
	}
	value.Set(3)
	dom.Flush()
	if got := input.Value(); got != "3" {
		t.Errorf("got programmatic text %q, want 3", got)
	}
	input.Change("0")
	if value.Peek() != 1 || input.Value() != "1" {
		t.Errorf("got %v (%q), want clamped to 1", value.Peek(), input.Value())
	}
	user.Click(input)
	input.Input("6")
	user.Tab()
	if got := value.Peek(); got != 5 || input.Value() != "5" {
		t.Errorf("got %v (%q), want clamped to 5 on blur", got, input.Value())
	}
	if !slices.Equal(commits, []float64{1}) {
		t.Errorf("got native change events %v, want [1]", commits)
	}
}

func TestNumberFieldSteps(t *testing.T) {
	readOnly, disabled := rx.New(false), rx.New(false)
	raw := rx.New("")
	var edits []string
	var commits []float64
	dom, input := mountNumber(t, NumberFieldOpts{
		Common: Common{Disabled: disabled.Get}, ReadOnly: readOnly.Get, RawValue: raw,
		Min: F(1), Max: F(1.25), Step: 0.1, Steppers: true,
		OnInput:  func(s string) { edits = append(edits, s) },
		OnChange: func(v float64) { commits = append(commits, v) },
	})
	up, down := dom.QueryAll("#amount-inc")[0], dom.QueryAll("#amount-dec")[0]
	user := testkit.NewUser(dom.Env())
	user.Click(up)
	user.Click(down)
	user.Click(up)
	user.Click(up)
	user.Click(up)
	user.Click(up)
	if _, ok := up.Attr("disabled"); !ok || input.Value() != "1.25" {
		t.Errorf("got disabled=%v and text %q, want disabled at 1.25", ok, input.Value())
	}
	for _, lock := range []*rx.Signal[bool]{readOnly, disabled} {
		lock.Set(true)
		dom.Flush()
		if _, ok := down.Attr("disabled"); !ok {
			t.Error("got enabled stepper while locked, want disabled")
		}
		user.Click(down)
		lock.Set(false)
		dom.Flush()
	}
	user.Click(down)
	if got := raw.Peek(); got != "1.15" {
		t.Errorf("got stepped raw value %q, want 1.15", got)
	}
	if want := []string{"1", "1.1", "1.2", "1.25", "1.15"}; !slices.Equal(edits, want) {
		t.Errorf("got step edits %q, want %q", edits, want)
	}
	if want := []float64{1, 1.1, 1.2, 1.25, 1.15}; !slices.Equal(commits, want) {
		t.Errorf("got step commits %v, want %v", commits, want)
	}
}

func TestNumberFieldStepPrecision(t *testing.T) {
	for _, tc := range []struct {
		name              string
		value, step, want float64
	}{
		{"decimal", 0.2, 0.1, 0.3},
		{"small step", 1e-11, 1e-11, 2e-11},
		{"preserve precision", 0.123456789123, 0.1, 0.223456789123},
		{"overflow", math.MaxFloat64, math.MaxFloat64, math.MaxFloat64},
		{"invalid step", 2, math.Inf(1), 3},
		{"nan step", 2, math.NaN(), 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := rx.New(tc.value)
			dom, _ := mountNumber(t, NumberFieldOpts{Value: value, Step: tc.step, Steppers: true})
			dom.QueryAll("#amount-inc")[0].Click()
			if got := value.Peek(); got != tc.want {
				t.Errorf("got stepped value %v, want %v", got, tc.want)
			}
		})
	}
}

func TestNumberFieldLocalizedPrecision(t *testing.T) {
	for _, tc := range []struct {
		text, locale string
		want         float64
	}{
		{"1,25", "de-DE", 1.25}, {"-١٫٥", "ar", -1.5}, {"-۱۲٫۵", "fa", -12.5},
	} {
		got, ok := parseLocalizedNumber(tc.text, tc.locale)
		if !ok || got != tc.want {
			t.Errorf("parseLocalizedNumber(%q, %q) = %v, %v; want %v, true", tc.text, tc.locale, got, ok, tc.want)
		}
	}
	value := rx.New(0.0)
	precision := 2
	var inputEdits, changes int
	dom, input := mountNumber(t, NumberFieldOpts{Value: value, Step: 0.1, Precision: &precision, Steppers: true,
		OnInput: func(string) { inputEdits++ }, OnChange: func(float64) { changes++ }})
	for i := 0; i < 10; i++ {
		dom.QueryAll("#amount-inc")[0].Click()
	}
	if got := value.Peek(); got != 1 {
		t.Errorf("got value %v, want exact 1", got)
	}
	if got := input.Value(); got != "1.00" {
		t.Errorf("got displayed value %q, want 1.00", got)
	}
	if inputEdits != 10 || changes != 10 {
		t.Errorf("got %d input and %d change callbacks, want 10 each", inputEdits, changes)
	}
	_ = dom
}

func TestNumberFieldLocaleInput(t *testing.T) {
	value := rx.New(0.0)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = i18n.WithLocale(ctx, "de-DE")
		return NumberField(ctx, NumberFieldOpts{Common: Common{ID: "localized"}, Label: Lit("Amount"), Value: value})
	})
	input := dom.QueryAll("#localized")[0]
	input.Input("-1,25")
	if got := value.Peek(); got != -1.25 {
		t.Errorf("got parsed value %v, want -1.25", got)
	}
	input.Input("-")
	if got := value.Peek(); got != -1.25 {
		t.Errorf("got value while negative draft is incomplete %v, want last valid -1.25", got)
	}
	input.Change("-1,25")
	if got := value.Peek(); got != -1.25 || input.Value() != "-1,25" {
		t.Errorf("got committed value %v and text %q, want -1.25 and localized text", got, input.Value())
	}
}

func TestNumberFieldValidateBounds(t *testing.T) {
	value := rx.New(2.0)
	precision := 2
	dom, input := mountNumber(t, NumberFieldOpts{Value: value, Min: F(0), Max: F(3), Precision: &precision, Bounds: NumberBoundsValidate})
	input.Input("4.20")
	input.Change("4.20")
	if got := value.Peek(); got != 2 || input.Value() != "4.20" {
		t.Errorf("got value %v and draft %q, want 2 and 4.20", got, input.Value())
	}
	input.Input("1.239")
	input.Change("1.239")
	if got := value.Peek(); got != 1.24 || input.Value() != "1.24" {
		t.Errorf("got value %v and draft %q, want 1.24 and 1.24", got, input.Value())
	}
	_ = dom
}

func TestNumberFieldClampRawBounds(t *testing.T) {
	raw := rx.New("2")
	var changes []float64
	_, input := mountNumber(t, NumberFieldOpts{RawValue: raw, Min: F(0), Max: F(3), Bounds: NumberBoundsClamp,
		OnChange: func(v float64) { changes = append(changes, v) }})
	input.Change("4.2")
	if got := raw.Peek(); got != "3" {
		t.Errorf("got clamped raw value %q, want 3", got)
	}
	if len(changes) != 1 || changes[0] != 3 {
		t.Errorf("got changes %v, want [3]", changes)
	}
}

func TestNumberFieldArrowStepping(t *testing.T) {
	value := rx.New(1.0)
	dom, input := mountNumber(t, NumberFieldOpts{Value: value, Step: 0.25, Min: F(0), Max: F(2)})
	user := testkit.NewUser(dom.Env())
	user.Click(input)
	user.Press(input, "ArrowUp")
	if got := value.Peek(); got != 1.25 {
		t.Errorf("got value after ArrowUp %v, want 1.25", got)
	}
	user.Press(input, "ArrowDown")
	if got := value.Peek(); got != 1 {
		t.Errorf("got value after ArrowDown %v, want 1", got)
	}
}

func TestNumberFieldRoundingModes(t *testing.T) {
	for _, tc := range []struct {
		mode NumberRounding
		want float64
	}{{NumberRoundHalfAway, 1.3}, {NumberRoundHalfEven, 1.2}, {NumberRoundTowardZero, 1.2}} {
		if got := roundNumber(1.25, 1, tc.mode); got != tc.want {
			t.Errorf("roundNumber(1.25, 1, %v) = %v, want %v", tc.mode, got, tc.want)
		}
	}
}

func TestNumberFieldInvalidBounds(t *testing.T) {
	t.Run("nonfinite", func(t *testing.T) {
		value := rx.New(math.NaN())
		dom, input := mountNumber(t, NumberFieldOpts{
			Value: value, Min: F(math.Inf(1)), Max: F(math.NaN()), Steppers: true,
		})
		if got := input.Value(); got != "" {
			t.Errorf("got initial number %q, want empty", got)
		}
		for _, name := range []string{"min", "max"} {
			if v, ok := input.Attr(name); ok {
				t.Errorf("got %s=%q, want no nonfinite bound", name, v)
			}
		}
		dom.QueryAll("#amount-inc")[0].Click()
		if got := value.Peek(); got != 1 {
			t.Errorf("got first step %v, want 1", got)
		}
	})
	t.Run("reversed", func(t *testing.T) {
		raw := rx.New("2")
		dom, input := mountNumber(t, NumberFieldOpts{
			RawValue: raw, Min: F(3), Max: F(1), Steppers: true,
			OnChange: func(v float64) { t.Errorf("got commit %v, want no valid value", v) },
		})
		input.Change("0")
		for _, id := range []string{"#amount-inc", "#amount-dec"} {
			if _, ok := dom.QueryAll(id)[0].Attr("disabled"); !ok {
				t.Errorf("got enabled %s, want disabled for an impossible range", id)
			}
		}
	})
}
