//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// stepsWith is one step for each signal, with Done read from it.
func stepsWith(done ...*rx.Signal[bool]) []Step {
	steps := make([]Step, len(done))
	for i, d := range done {
		steps[i] = Step{Title: kit.Lit("Step title " + strconv.Itoa(i+1))}
		if d != nil {
			steps[i].Done = d.Get
		}
	}
	return steps
}

func mountStepper(t *testing.T, o StepperOpts) *testkit.TestDOM {
	t.Helper()
	o.Common = kit.Common{ID: "s"}
	o.Label = kit.Lit("Setup")
	return testkit.Mount(t, func(ctx context.Context) h.Node { return Stepper(withWidgetMessages(ctx), o) })
}

// stepStates is each step in the list as c(urrent), d(one) and l(ocked).
func stepStates(dom *testkit.TestDOM) []string {
	var out []string
	for _, b := range dom.QueryAll("ol button") {
		s := ""
		if v, _ := b.Attr("aria-current"); v == "step" {
			s += "c"
		}
		if strings.Contains(b.Text(), "completed") {
			s += "d"
		}
		if v, _ := b.Attr("aria-disabled"); v == "true" {
			s += "l"
		}
		out = append(out, s)
	}
	return out
}

func TestStepperDoneOnFirstRender(t *testing.T) {
	tests := []struct {
		name  string
		done  []bool
		value int
		opts  StepperOpts
		want  []string
	}{
		{"linear, none done", []bool{false, false, false}, 0, StepperOpts{}, []string{"c", "l", "l"}},
		{"linear, two done", []bool{true, true, false, false}, 0, StepperOpts{}, []string{"cd", "d", "", "l"}},
		{"linear, a gap locks what follows", []bool{true, false, true, false}, 0, StepperOpts{}, []string{"cd", "", "dl", "l"}},
		{"opened by address past a step not done", []bool{false, true, false}, 2, StepperOpts{}, []string{"", "dl", "c"}},
		{"any order", []bool{false, true, false}, 2, StepperOpts{NonLinear: true}, []string{"", "d", "c"}},
		{"no actions", []bool{true, false, false}, 1, StepperOpts{NoActions: true}, []string{"d", "c", "l"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			signals := make([]*rx.Signal[bool], len(tc.done))
			for i, d := range tc.done {
				signals[i] = rx.New(d)
			}
			tc.opts.Steps, tc.opts.Value = stepsWith(signals...), rx.New(tc.value)
			if got := stepStates(mountStepper(t, tc.opts)); !slices.Equal(got, tc.want) {
				t.Errorf("got steps %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStepperDoneTurnsFalseAgain(t *testing.T) {
	first, value := rx.New(true), rx.New(1)
	dom := mountStepper(t, StepperOpts{Steps: stepsWith(first, rx.New(true), nil), Value: value, NoActions: true})
	if got, want := stepStates(dom), []string{"d", "cd", ""}; !slices.Equal(got, want) {
		t.Fatalf("got steps %q, want %q", got, want)
	}
	first.Set(false)
	dom.Flush()
	if got, want := stepStates(dom), []string{"", "cd", "l"}; !slices.Equal(got, want) {
		t.Errorf("after Done turned false: got steps %q, want %q", got, want)
	}
	if value.Peek() != 1 {
		t.Errorf("got open step %d, want 1: the open step must stay open", value.Peek())
	}
	dom.QueryAll("ol button")[2].Click()
	if value.Peek() != 1 {
		t.Errorf("got open step %d after pressing a locked step, want 1", value.Peek())
	}
	first.Set(true)
	dom.Flush()
	dom.QueryAll("ol button")[2].Click()
	if value.Peek() != 2 {
		t.Errorf("got open step %d after pressing an opened step, want 2", value.Peek())
	}
}

func TestStepperContinueFollowsDone(t *testing.T) {
	saved, value := rx.New(false), rx.New(0)
	var invalid []int
	finished := 0
	steps := stepsWith(saved, rx.New(false))
	dom := mountStepper(t, StepperOpts{Steps: steps, Value: value, OnInvalid: func(i int) { invalid = append(invalid, i) }, OnFinish: func() { finished++ }})
	advance := func() { dom.QueryAll("button")[3].Click() }
	advance()
	if value.Peek() != 0 || !slices.Equal(invalid, []int{0}) {
		t.Fatalf("got step %d and OnInvalid %v while not done, want 0 and [0]", value.Peek(), invalid)
	}
	if got, want := stepStates(dom), []string{"c", "l"}; !slices.Equal(got, want) {
		t.Errorf("got steps %q, want %q: Continue must not complete a step with Done", got, want)
	}
	saved.Set(true)
	dom.Flush()
	advance()
	if value.Peek() != 1 {
		t.Fatalf("got step %d after Done, want 1", value.Peek())
	}
	advance()
	if finished != 1 {
		t.Errorf("got %d finishes, want 1: Finish does not wait for Done of the last step", finished)
	}
}

func TestStepperBackPastAStepNotDone(t *testing.T) {
	value := rx.New(2)
	dom := mountStepper(t, StepperOpts{Steps: stepsWith(rx.New(false), nil, nil), Value: value})
	dom.QueryAll("button")[3].Click()
	if value.Peek() != 1 {
		t.Errorf("got step %d after Back, want 1", value.Peek())
	}
}

func TestStepperCompact(t *testing.T) {
	value, done := rx.New(1), rx.New(true)
	dom := mountStepper(t, StepperOpts{Steps: stepsWith(done, nil, nil), Value: value, Compact: StepperCompactAlways, NoActions: true})
	line := dom.QueryAll("#s-line")[0]
	expect := func(what, text, expanded string) {
		t.Helper()
		got, _ := line.Attr("aria-expanded")
		open, _ := dom.QueryAll("#s-list")[0].Attr("data-open")
		if line.Text() != text || got != expanded || open != expanded {
			t.Errorf("%s: got %q, expanded %q, list %q; want %q, %q", what, line.Text(), got, open, text, expanded)
		}
	}
	expect("at first", "Step 2 of 3: Step title 2 1 of 3 completed\u25be", "false")
	line.Click()
	expect("opened", "Step 2 of 3: Step title 2 1 of 3 completed\u25be", "true")
	dom.QueryAll("ol button")[2].Click()
	expect("a locked step", "Step 2 of 3: Step title 2 1 of 3 completed\u25be", "true")
	dom.QueryAll("ol button")[0].Click()
	expect("picked", "Step 1 of 3: Step title 1 1 of 3 completed\u25be", "false")
	line.Click()
	done.Set(false)
	value.Set(1)
	dom.Flush()
	expect("moved by code", "Step 2 of 3: Step title 2 0 of 3 completed\u25be", "false")
	if got, want := stepStates(dom), []string{"", "c", "l"}; !slices.Equal(got, want) {
		t.Errorf("got steps %q in the compact list, want %q", got, want)
	}
}

func TestStepperCompactOff(t *testing.T) {
	for _, o := range []StepperOpts{{Steps: stepsWith(nil, nil)}, {Compact: StepperCompactAlways}, {Steps: stepsWith(nil), Compact: "sometimes"}} {
		if got := mountStepper(t, o).QueryAll("#s-line"); len(got) != 0 {
			t.Errorf("Compact %q with %d steps: got a compact line, want none", o.Compact, len(o.Steps))
		}
	}
}

func TestStepperProblems(t *testing.T) {
	tests := []struct {
		name string
		o    StepperOpts
		want string
	}{
		{"fine", StepperOpts{Steps: stepsWith(nil), Compact: StepperCompactNarrow}, ""},
		{"no steps", StepperOpts{}, "Steps is empty"},
		{"no title", StepperOpts{Steps: []Step{{}}}, "Steps[0] has no Title"},
		{"unknown compact", StepperOpts{Steps: stepsWith(nil), Compact: "sometimes"}, "Compact"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := strings.Join(tc.o.problems(), "\n")
			if tc.want == "" && got != "" || !strings.Contains(got, tc.want) {
				t.Errorf("got problems %q, want %q", got, tc.want)
			}
		})
	}
}

func TestStepperDoneOnTheServerAndHydrated(t *testing.T) {
	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		return Stepper(ctx, StepperOpts{Common: kit.Common{ID: "s"}, Label: kit.Lit("Setup"), Compact: StepperCompactNarrow, NoActions: true, Value: rx.New(2),
			Steps: stepsWith(rx.New(true), rx.New(true), rx.New(false), rx.New(false))})
	})
	a := widgetTestApp(mux)
	html := testkit.RenderSSR(t, a, "/").HTML
	if got := strings.Count(html, `data-fw-step-completed="true"`); got != 2 {
		t.Errorf("got %d completed steps in the server render, want 2", got)
	}
	if !strings.Contains(html, "Step 3 of 4: Step title 3") || !strings.Contains(html, "2 of 4 completed") {
		t.Errorf("got %q, want the open step and the count in the server render", html)
	}
	dom := testkit.RoundTripHydrate(t, a, "/")
	if got, want := stepStates(dom), []string{"d", "d", "c", "l"}; !slices.Equal(got, want) {
		t.Errorf("got steps %q after hydration, want %q", got, want)
	}
}
