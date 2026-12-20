package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// ruleBuilderLab builds the standalone RuleBuilder lab; add it to widgetLabs.
func ruleBuilderLab() *lab {
	return widgetLab("input", "rulebuilder", "RuleBuilder", events(nil, "OnTest", "OnApply"),
		func(ctx context.Context, l *lab) h.Node {
			value := rx.NewEqual(widgets.RuleDraft{Trigger: "invoice", Join: widgets.RuleAll,
				Conditions: []widgets.RuleCondition{{Field: "amount", Operator: widgets.RuleGreater, Value: "100"}},
				Effects:    []widgets.RuleAction{{Type: "notify", Value: "finance@example.test"}}}, nil)
			o := widgets.RuleBuilderOpts{Common: demo(l), Label: kit.Lit("Synthetic invoice workflow draft"), Value: value,
				Fields:      []widgets.RuleField{{ID: "amount", Kind: widgets.RuleAmount, Label: kit.Lit("Invoice amount")}, {ID: "issued", Kind: widgets.RuleDate, Label: kit.Lit("Issue date")}, {ID: "memo", Kind: widgets.RuleText, Label: kit.Lit("Memo")}},
				Triggers:    []kit.Option{{Value: "invoice", Label: kit.Lit("Invoice created")}, {Value: "review", Label: kit.Lit("Review requested")}},
				ActionTypes: []widgets.RuleActionSpec{{ID: "notify", Label: kit.Lit("Send notification")}, {ID: "tag", Label: kit.Lit("Add review tag")}}}
			if l.b("onTest") {
				o.OnTest = func(d widgets.RuleDraft) { l.logf("OnTest(" + strconv.Quote(d.Trigger) + ")") }
			}
			if l.b("onApply") {
				o.OnApply = func(d widgets.RuleDraft) { l.logf("OnApply(" + strconv.Quote(d.Trigger) + ")") }
			}
			return widgets.RuleBuilder(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.add("Label", `kit.Lit("Synthetic invoice workflow draft")`)
			g.add("Fields", `[]widgets.RuleField{{ID:"amount", Kind:widgets.RuleAmount, Label:kit.Lit("Invoice amount")}, {ID:"issued", Kind:widgets.RuleDate, Label:kit.Lit("Issue date")}, {ID:"memo", Kind:widgets.RuleText, Label:kit.Lit("Memo")}}`)
			g.add("Triggers", `[]kit.Option{{Value:"invoice", Label:kit.Lit("Invoice created")}, {Value:"review", Label:kit.Lit("Review requested")}}`)
			g.add("ActionTypes", `[]widgets.RuleActionSpec{{ID:"notify", Label:kit.Lit("Send notification")}, {ID:"tag", Label:kit.Lit("Add review tag")}}`)
			g.add("Value", `rx.NewEqual(widgets.RuleDraft{Trigger:"invoice", Join:widgets.RuleAll, Conditions:[]widgets.RuleCondition{{Field:"amount", Operator:widgets.RuleGreater, Value:"100"}}, Effects:[]widgets.RuleAction{{Type:"notify", Value:"finance@example.test"}}}, nil)`)
			g.on("OnTest", `func(d widgets.RuleDraft) { /* inspect a validated draft; no workflow runs */ }`)
			g.on("OnApply", `func(d widgets.RuleDraft) { /* explicitly apply this validated draft */ }`)
			return g.call("RuleBuilder", "RuleBuilderOpts")
		})
}

// RuleBuilderReference documents every public RuleBuilder option for catalogue merging.
func RuleBuilderReference() []refRow {
	return []refRow{
		{"Label", "kit.Text", "none", "Accessible name for the rule editor.", ""},
		{"Fields", "[]widgets.RuleField", "none", "Typed condition fields; changing field resets its operator and operand.", ""},
		{"Triggers", "[]kit.Option", "none", "Allowed trigger IDs and localized labels.", ""},
		{"ActionTypes", "[]widgets.RuleActionSpec", "none", "Allowed ordered action types and localized labels.", ""},
		{"Value", "*rx.Signal[widgets.RuleDraft]", "nil (kept inside)", "Two-way inert rule draft state.", ""},
		{"TestLabel", "kit.Text", "catalogue default", "Names the explicit validation/test action.", ""},
		{"ApplyLabel", "kit.Text", "catalogue default", "Names the explicit apply action.", ""},
		{"CancelLabel", "kit.Text", "catalogue default", "Names the action that restores the initial draft.", ""},
		{"Validate", "func(widgets.RuleDraft) []widgets.RuleIssue", "nil", "Adds application validation; called only by Test or Apply.", ""},
		{"OnTest", "func(widgets.RuleDraft)", "nil", "Receives a validated snapshot after the visitor activates Test.", "onTest"},
		{"OnApply", "func(widgets.RuleDraft)", "nil", "Receives a validated snapshot after the visitor activates Apply.", "onApply"},
		{"OnCancel", "func()", "nil", "Reports cancellation after restoring the initial draft.", ""},
	}
}
