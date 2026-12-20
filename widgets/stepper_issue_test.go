//go:build !js || !wasm

package widgets

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestStepperOptionalSkipIsDistinctFromCompletion(t *testing.T) {
	value := rx.New(0)
	valid := rx.New(false)
	invalid, skipped, finished := 0, 0, 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = withWidgetMessages(ctx)
		return Stepper(ctx, StepperOpts{Label: kit.Lit("Setup"), Value: value, AllowSkip: true, Steps: []Step{
			{Title: kit.Lit("Start")},
			{Title: kit.Lit("Measure"), Optional: true, Valid: valid.Peek},
			{Title: kit.Lit("Sign off"), Optional: true},
		}, OnInvalid: func(int) { invalid++ }, OnSkip: func(int) { skipped++ }, OnFinish: func() { finished++ }})
	})
	buttons := dom.QueryAll("button")
	buttons[4].Click()
	buttons[4].Click()
	if invalid != 1 || value.Peek() != 1 {
		t.Fatalf("invalid %d, step %d; want 1, 1", invalid, value.Peek())
	}
	dom.QueryAll("button")[5].Click()
	if skipped != 1 || value.Peek() != 2 || finished != 0 {
		t.Fatalf("skips %d, step %d, finishes %d; want 1, 2, 0", skipped, value.Peek(), finished)
	}
	if got, _ := dom.QueryAll("ol button")[1].Attr("data-fw-step-completed"); got != "" {
		t.Fatalf("skipped step completion attribute %q, want empty", got)
	}
	value.Set(1)
	valid.Set(true)
	dom.Flush()
	dom.QueryAll("button")[4].Click()
	if value.Peek() != 2 {
		t.Fatalf("step after completing skipped step %d, want 2", value.Peek())
	}
	if got, _ := dom.QueryAll("ol button")[1].Attr("data-fw-step-completed"); got != "true" {
		t.Fatalf("completed step attribute %q, want true", got)
	}
	dom.QueryAll("button")[5].Click()
	if skipped != 2 || finished != 1 {
		t.Fatalf("skips %d, finishes %d; want 2, 1", skipped, finished)
	}
}

func TestStepperNoActionsSuppressesNavigationButtons(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		ctx = withWidgetMessages(ctx)
		return Stepper(ctx, StepperOpts{Label: kit.Lit("Setup"), NoActions: true, AllowSkip: true,
			Steps: []Step{{Title: kit.Lit("Optional"), Optional: true}}})
	})
	if got := len(dom.QueryAll("button")); got != 1 {
		t.Fatalf("buttons %d, want only the step selector", got)
	}
}
