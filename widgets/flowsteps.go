package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// FlowKind says what a step of a flow does. Each kind has its own outline and
// its name is in the text, so the kind never depends on colour alone.
type FlowKind uint8

const (
	// FlowAction is an ordinary step that does something. It is the zero value.
	FlowAction FlowKind = iota
	// FlowStart is the step that begins the flow.
	FlowStart
	// FlowCondition is a check whose answer decides the next step.
	FlowCondition
	// FlowEnd is the step that finishes the flow.
	FlowEnd
)

// FlowStep is one step of a FlowSteps list. Link is the text on the line that
// leads into this step, such as "yes" after a condition. Detail is optional.
type FlowStep struct {
	Kind   FlowKind
	Label  kit.Text
	Detail kit.Text
	Link   kit.Text
}

// FlowStepsOpts parameterises FlowSteps.
type FlowStepsOpts struct {
	kit.Common
	Label kit.Text
	Steps []FlowStep
}

// flowKindKeys names each FlowKind in the catalogue.
var flowKindKeys = [...]string{"action", "start", "condition", "end"}

func (k FlowKind) key() string {
	if int(k) >= len(flowKindKeys) {
		return flowKindKeys[FlowAction]
	}
	return flowKindKeys[k]
}

var (
	flowStepsList = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; margin: 0; padding: 0; list-style: none; min-width: 0; color: var(--fw-fg); background: var(--fw-bg); print-color-adjust: exact"))
	}}
	flowStepsStep = ds.Lazy{Build: func() css.Sheet {
		// Two explicit rows make grid-row: 1 / -1 span both, the link row and the step row.
		return css.Style(css.Decls("display: grid; grid-template-columns: auto minmax(0, 1fr); grid-template-rows: auto auto; column-gap: var(--fw-space-sm); min-width: 0"))
	}}
	// flowStepsLine is the decorative line into a step. It is a border, not a
	// background, so forced-colors mode keeps it.
	flowStepsLine = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("grid-column: 1; grid-row: 1 / -1; justify-self: center; width: 0; border-inline-start: var(--fw-line-default)"),
			css.AttrSel(`[data-first="true"]`, css.Decls("grid-row: 2 / -1")),
			css.AttrSel(`[data-last="true"]`, css.Decls("grid-row: 1")))
	}}
	flowStepsMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("grid-column: 1; grid-row: 2; align-self: start; box-sizing: border-box; width: var(--fw-size-mark); height: var(--fw-size-mark); border: var(--fw-border-width-strong) solid var(--fw-fg); border-radius: var(--fw-radius-sm); background: var(--fw-bg)"),
			css.AttrSel(`[data-kind="start"]`, css.Decls("border-radius: var(--fw-radius-full)")),
			css.AttrSel(`[data-kind="condition"]`, css.Decls("border-style: dashed")),
			css.AttrSel(`[data-kind="end"]`, css.Decls("border: var(--fw-border-width-accent) double var(--fw-fg); border-radius: var(--fw-radius-full)")))
	}}
	flowStepsLink = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("grid-column: 2; grid-row: 1; justify-self: start; padding-block-end: var(--fw-space-2xs); font-weight: var(--fw-weight-semibold); color: var(--fw-muted); overflow-wrap: anywhere"))
	}}
	flowStepsBody = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("grid-column: 2; grid-row: 2; display: grid; gap: var(--fw-space-2xs); min-width: 0; padding-block-end: var(--fw-space-md); overflow-wrap: anywhere"))
	}}
	flowStepsKind = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-size: var(--fw-text-sm); color: var(--fw-muted)"))
	}}
	flowStepsLabel = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-weight: var(--fw-weight-semibold)"))
	}}
)

// FlowSteps draws a short, linear flow as an ordered list, top to bottom, with
// a line between steps. Each step names its kind in the text. Use it for a
// flow that does not branch. When a flow branches, use NodeEditor with ReadOnly.
func FlowSteps(ctx context.Context, o FlowStepsOpts) h.Node {
	if ds.Dev {
		var p []string
		for _, step := range o.Steps {
			if step.Label.Zero() {
				p = append(p, "each step needs a Label")
			}
			if int(step.Kind) >= len(flowKindKeys) {
				p = append(p, "a step Kind must be one of the FlowKind values")
			}
		}
		warn("FlowSteps", o.Common, p)
	}
	id := o.ElementID(ctx, "flow")
	common := o.Common
	common.AriaLabel = statusLabel(ctx, o.Label, kit.Msg("wg.flow.label"))
	items := append(box(ctx, common, id, flowStepsList.Sheet()), h.Role("list"))
	for i, step := range o.Steps {
		items = append(items, flowStep(ctx, step, i == 0, i == len(o.Steps)-1))
	}
	return o.Themed(h.Div(colTight.Sheet(), h.Ol(items...), hint(ctx, o.Common, id)), true)
}

// flowStep is one list item: the line into the step, its mark, the link text
// beside the line, and the kind and label. Lines and marks are hidden from
// assistive technology; the text carries the meaning.
func flowStep(ctx context.Context, step FlowStep, first, last bool) h.Node {
	kind := step.Kind.key()
	items := []h.Item{flowStepsStep.Sheet(), h.Attr("data-kind", kind),
		h.Span(flowStepsLine.Sheet(), h.Aria("hidden", "true"), h.Attr("data-first", strconv.FormatBool(first)), h.Attr("data-last", strconv.FormatBool(last))),
		h.Span(flowStepsMark.Sheet(), h.Aria("hidden", "true"), h.Attr("data-kind", kind))}
	if !step.Link.Zero() {
		items = append(items, h.Span(flowStepsLink.Sheet(), step.Link.Node(ctx)))
	}
	body := []h.Item{flowStepsBody.Sheet(), h.Span(flowStepsKind.Sheet(), kit.Msg("wg.flow.kind."+kind).Node(ctx)), h.Strong(flowStepsLabel.Sheet(), step.Label.Node(ctx))}
	if !step.Detail.Zero() {
		body = append(body, h.Span(bodyStyle.Sheet(), step.Detail.Node(ctx)))
	}
	return h.Li(append(items, h.Div(body...))...)
}
