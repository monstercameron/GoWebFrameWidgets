//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func bigBillsSteps() []FlowStep {
	return []FlowStep{
		{Kind: FlowStart, Label: kit.Lit("A bill is due")},
		{Kind: FlowCondition, Label: kit.Lit("If it is over $100"), Detail: kit.Lit("Compare with the amount in the account")},
		{Label: kit.Lit("Add a to-do"), Link: kit.Lit("yes")},
		{Kind: FlowEnd, Label: kit.Lit("Done")},
	}
}

func TestFlowStepsIsAnOrderedListWithKindLinkAndDetail(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FlowSteps(ctx, FlowStepsOpts{Common: kit.Common{ID: "bills"}, Label: kit.Lit(`Flow of "Big bills"`), Steps: bigBillsSteps()})
	})
	if dom.ByRole("list", `Flow of "Big bills"`) == nil {
		t.Fatalf("flow is not a list named by its label: %s", dom.HTML())
	}
	items := dom.QueryAll("li")
	if len(items) != 4 {
		t.Fatalf("got %d steps, want 4", len(items))
	}
	for i, want := range []string{"Start", "Condition", "Action", "End"} {
		if !strings.Contains(items[i].Text(), want) {
			t.Errorf("step %d reads %q, want its kind %q in the text", i+1, items[i].Text(), want)
		}
	}
	if got := items[1].Text(); !strings.Contains(got, "Compare with the amount") {
		t.Errorf("condition step reads %q, want its detail", got)
	}
	if got := items[2].Text(); strings.Index(got, "yes") > strings.Index(got, "Add a to-do") {
		t.Errorf("link reads %q, want the link before the step label", got)
	}
	if got := dom.QueryAll(`li[data-kind="start"]`); len(got) != 1 {
		t.Errorf("got %d start steps, want 1", len(got))
	}
	if got := dom.QueryAll(`li[data-kind="action"]`); len(got) != 1 {
		t.Errorf("the zero Kind is not FlowAction: got %d action steps, want 1", len(got))
	}
}

func TestFlowStepsLinesAndMarksAreHiddenFromAssistiveTech(t *testing.T) {
	html := testkit.Mount(t, func(ctx context.Context) h.Node {
		return FlowSteps(ctx, FlowStepsOpts{Label: kit.Lit("Flow"), Steps: bigBillsSteps()})
	}).HTML()
	if got := strings.Count(html, `aria-hidden="true"`); got != 2*len(bigBillsSteps()) {
		t.Errorf("got %d hidden decorations, want a line and a mark per step (%d)", got, 2*len(bigBillsSteps()))
	}
}

func TestFlowStepsCatalogHasEveryKeyInEveryLocale(t *testing.T) {
	keys := []string{"wg.flow.label", "wg.flow.kind.action", "wg.flow.kind.start", "wg.flow.kind.condition", "wg.flow.kind.end"}
	for _, locale := range []string{"en", "es", "ar"} {
		catalog := FlowStepsCatalog(locale)
		for _, key := range keys {
			if catalog[key] == "" {
				t.Errorf("locale %q has no %q string", locale, key)
			}
		}
	}
}

func TestFlowStepsWarnsAboutAStepWithoutALabel(t *testing.T) {
	var warnings []string
	restore := ds.SetWarnSink(func(s string) { warnings = append(warnings, s) })
	defer restore()
	testkit.Mount(t, func(ctx context.Context) h.Node {
		return FlowSteps(ctx, FlowStepsOpts{Label: kit.Lit("Flow"), Steps: []FlowStep{{Kind: FlowStart, Label: kit.Lit("Begin")}, {Kind: FlowAction}}})
	})
	if !ds.Dev {
		return
	}
	if joined := strings.Join(warnings, "\n"); !strings.Contains(joined, "each step needs a Label") {
		t.Errorf("got warnings %q, want one for the step without a label", joined)
	}
}
