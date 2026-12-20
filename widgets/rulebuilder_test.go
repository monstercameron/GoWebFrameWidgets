//go:build !js || !wasm

package widgets

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestValidateRuleDraftTypedFields(t *testing.T) {
	fields := []RuleField{{ID: "amount", Kind: RuleAmount, Label: kit.Lit("Amount")}, {ID: "date", Kind: RuleDate, Label: kit.Lit("Date")}}
	triggers := []kit.Option{{Value: "created", Label: kit.Lit("Created")}}
	actions := []RuleActionSpec{{ID: "notify", Label: kit.Lit("Notify")}}
	cases := []struct {
		name  string
		draft RuleDraft
		want  int
	}{
		{name: "valid amount", draft: RuleDraft{Trigger: "created", Conditions: []RuleCondition{{Field: "amount", Operator: RuleGreater, Value: "12.5"}}, Effects: []RuleAction{{Type: "notify"}}}},
		{name: "date rejects amount operator", draft: RuleDraft{Trigger: "created", Conditions: []RuleCondition{{Field: "date", Operator: RuleGreater, Value: "2026-12-19"}}}, want: 1},
		{name: "amount rejects date operand", draft: RuleDraft{Trigger: "created", Conditions: []RuleCondition{{Field: "amount", Operator: RuleLess, Value: "soon"}}}, want: 1},
		{name: "unknown identifiers", draft: RuleDraft{Trigger: "unknown", Conditions: []RuleCondition{{Field: "gone", Operator: RuleEqual}}, Effects: []RuleAction{{Type: "gone"}}}, want: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ValidateRuleDraft(tc.draft, fields, triggers, actions)
			if len(got) != tc.want {
				t.Fatalf("got %d issues, want %d: %#v", len(got), tc.want, got)
			}
		})
	}
}

func TestRuleBuilderCancelRestoresAndPreviewIsInert(t *testing.T) {
	ctx, owner := rx.NewRootContext(context.Background())
	defer owner.Dispose()
	initial := RuleDraft{Trigger: "created", Conditions: []RuleCondition{{Field: "amount", Operator: RuleGreater, Value: "10"}}, Effects: []RuleAction{{Type: "notify", Value: "ops"}}}
	value := rx.NewEqual(initial, ruleDraftEqual)
	calls := 0
	_ = RuleBuilder(ctx, RuleBuilderOpts{Value: value, Fields: []RuleField{{ID: "amount", Kind: RuleAmount, Label: kit.Lit("Amount")}}, Triggers: []kit.Option{{Value: "created", Label: kit.Lit("Created")}}, ActionTypes: []RuleActionSpec{{ID: "notify", Label: kit.Lit("Notify")}}, OnTest: func(RuleDraft) { calls++ }, OnApply: func(RuleDraft) { calls++ }})
	if got := calls; got != 0 {
		t.Fatalf("got %d workflow calls after render, want 0", got)
	}
	if got := value.Peek().Conditions[0].Value; got != "10" {
		t.Fatalf("got initial value %q, want %q", got, "10")
	}
	if got := ruleSummary(ctx, value.Peek(), []RuleField{{ID: "amount", Kind: RuleAmount, Label: kit.Lit("Amount")}}, []RuleActionSpec{{ID: "notify", Label: kit.Lit("Notify")}}); got == "" {
		t.Fatal("got empty preview, want a readable draft summary")
	}
}

func TestMoveRuleActionPreservesOrderAndBounds(t *testing.T) {
	draft := rx.NewEqual(RuleDraft{Effects: []RuleAction{{Type: "a"}, {Type: "b"}, {Type: "c"}}}, ruleDraftEqual)
	set := func(d RuleDraft) { draft.Set(cloneRuleDraft(d)) }
	moveRuleAction(draft, set, 2, -1)
	if got := draft.Peek().Effects[1].Type; got != "c" {
		t.Fatalf("got %q at index 1, want %q", got, "c")
	}
	moveRuleAction(draft, set, 0, -1)
	if got := draft.Peek().Effects[0].Type; got != "a" {
		t.Fatalf("got %q at index 0 after bounded move, want %q", got, "a")
	}
}

func TestRestoreRuleDraftReturnsIndependentInitialSnapshot(t *testing.T) {
	initial := RuleDraft{Trigger: "created", Conditions: []RuleCondition{{Field: "amount", Operator: RuleGreater, Value: "10"}}}
	restored := restoreRuleDraft(initial)
	restored.Conditions[0].Value = "25"
	if got := initial.Conditions[0].Value; got != "10" {
		t.Fatalf("got original value %q after editing restored draft, want %q", got, "10")
	}
}
