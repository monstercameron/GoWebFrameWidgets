package pages

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// flowStepsLab is the standalone lab for a linear flow that does not branch.
func flowStepsLab() *lab {
	params := []*param{
		textParam("label", "Label", `Flow of "Big bills"`, false),
		toggle("detail", "Show detail", true),
		toggle("link", "Show link", true),
	}
	return widgetLab("data", "flowsteps", "FlowSteps", params,
		func(ctx context.Context, l *lab) h.Node {
			return widgets.FlowSteps(ctx, widgets.FlowStepsOpts{Common: demo(l), Label: l.text("label"), Steps: flowStepsDemo(l.b("detail"), l.b("link"))})
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Steps", flowStepsCode(g.has("detail"), g.has("link")))
			return g.call("FlowSteps", "FlowStepsOpts")
		})
}

// flowStepsDemo is the synthetic bill flow the lab shows.
func flowStepsDemo(detail, link bool) []widgets.FlowStep {
	steps := []widgets.FlowStep{
		{Kind: widgets.FlowStart, Label: kit.Lit("A bill is due")},
		{Kind: widgets.FlowCondition, Label: kit.Lit("If it is over $100")},
		{Label: kit.Lit("Add a to-do")},
		{Kind: widgets.FlowEnd, Label: kit.Lit("Done")},
	}
	if detail {
		steps[1].Detail = kit.Lit("Compare with the amount in the account")
	}
	if link {
		steps[2].Link = kit.Lit("yes")
	}
	return steps
}

// flowStepsCode writes the step list shown in the generated code.
func flowStepsCode(detail, link bool) string {
	conditionDetail, stepLink := "", ""
	if detail {
		conditionDetail = `, Detail: kit.Lit("Compare with the amount in the account")`
	}
	if link {
		stepLink = `, Link: kit.Lit("yes")`
	}
	return `[]widgets.FlowStep{
	{Kind: widgets.FlowStart, Label: kit.Lit("A bill is due")},
	{Kind: widgets.FlowCondition, Label: kit.Lit("If it is over $100")` + conditionDetail + `},
	{Label: kit.Lit("Add a to-do")` + stepLink + `},
	{Kind: widgets.FlowEnd, Label: kit.Lit("Done")},
}`
}

// flowStepsRef documents widgets.FlowStepsOpts and the FlowStep it holds.
func flowStepsRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", `"Flow"`, "Accessible name of the list. A blank label uses the localized default.", "label"},
		{"Steps", "[]widgets.FlowStep", "none", "Ordered steps, drawn top to bottom. Each has a Kind: FlowAction (the zero value), FlowStart, FlowCondition or FlowEnd. The kind is read out with the step. Label is required. Detail is optional text under the label. Link is text on the line into the step, such as yes after a condition.", "detail"},
	}
}
