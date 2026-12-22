package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// StatusStageState describes one independent stage in a StatusPipeline.
type StatusStageState string

// The states available to a pipeline stage.
const (
	StatusStageUnknown  StatusStageState = "unknown"
	StatusStageReady    StatusStageState = "ready"
	StatusStageOffline  StatusStageState = "offline"
	StatusStageWorking  StatusStageState = "working"
	StatusStageFailed   StatusStageState = "failed"
	StatusStageComplete StatusStageState = "complete"
)

// StatusPipelineLayout selects the arrangement of a pipeline's stages.
type StatusPipelineLayout string

// The arrangements available to StatusPipeline.
const (
	StatusPipelineRow     StatusPipelineLayout = ""
	StatusPipelineStacked StatusPipelineLayout = "stacked"
)

// StatusPipelineAction is a local action offered by one stage. It deliberately
// has no navigation field so retry and recovery work stays in the current view.
type StatusPipelineAction struct {
	ID    string
	Label kit.Text
}

// StatusStage is one independently reactive row in a StatusPipeline. Keep ID
// stable while the stage represents the same device or service.
type StatusStage struct {
	ID        string
	Icon      IconName
	Title     kit.Text
	Value     kit.Text
	Detail    kit.Text
	Timestamp kit.Text
	Tone      Tone
	State     rx.Getter[StatusStageState]
	Action    *StatusPipelineAction
}

// StatusPipelineOpts parameterises StatusPipeline.
type StatusPipelineOpts struct {
	kit.Common
	Label    kit.Text
	Summary  kit.Text
	Stages   []StatusStage
	Layout   StatusPipelineLayout
	OnAction func(stageID, actionID string)
}

var (
	statusPipelineStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: grid; gap: var(--fw-space-sm); min-width: 0; color: var(--fw-fg); font-size: var(--c-text)"))
	}}
	statusPipelineStages = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: repeat(3, minmax(0, 1fr)); gap: var(--fw-space-sm); min-width: 0"),
			css.AttrSel(`[data-count="1"]`, css.Decls("grid-template-columns: minmax(0, 1fr)")),
			css.AttrSel(`[data-count="2"]`, css.Decls("grid-template-columns: repeat(2, minmax(0, 1fr))")),
			css.AttrSel(`[data-layout="stacked"]`, css.Decls("grid-template-columns: minmax(0, 1fr)")),
			// The attribute is always set. A plain rule would lose to the counts above.
			css.Media(ds.BelowMD, css.AttrSel(`[data-count]`, css.Decls("grid-template-columns: minmax(0, 1fr)"))))
	}}
	statusPipelineStage = ds.Lazy{Build: func() css.Sheet {
		return css.Style(append([]css.Rule{css.Decls("display: grid; grid-template-columns: auto minmax(0, 1fr); align-items: start; gap: var(--fw-space-xs) var(--fw-space-sm); min-width: 0; padding: var(--fw-space-sm); background: var(--fw-surface); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)")}, append([]css.Rule{
			css.AttrSel(`[data-state="ready"]`, css.Decls("--p-state: var(--fw-emerald); --p-tint: var(--fw-emerald-tint)")),
			css.AttrSel(`[data-state="complete"]`, css.Decls("--p-state: var(--fw-emerald); --p-tint: var(--fw-emerald-tint)")),
			css.AttrSel(`[data-state="offline"]`, css.Decls("--p-state: var(--fw-amber); --p-tint: var(--fw-amber-tint)")),
			css.AttrSel(`[data-state="working"]`, css.Decls("--p-state: var(--fw-blue); --p-tint: var(--fw-surface-alt)")),
			css.AttrSel(`[data-state="failed"]`, css.Decls("--p-state: var(--fw-rose); --p-tint: var(--fw-rose-tint)")),
			css.AttrSel(`[data-state="unknown"]`, css.Decls("--p-state: var(--fw-muted); --p-tint: var(--fw-surface-alt)")),
			css.AttrSel(`[data-tone]`, css.Decls("--p-state: var(--w-tone); --p-tint: var(--w-tint)")),
		}, toneRules()...)...)...)
	}}
	statusPipelineMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; place-items: center; width: var(--fw-size-mark); height: var(--fw-size-mark); color: var(--p-state, var(--fw-muted)); background: var(--p-tint, var(--fw-surface-alt)); border-radius: var(--fw-radius-full)"))
	}}
	statusPipelineMain = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; gap: var(--fw-space-2xs); min-width: 0"))
	}}
	statusPipelineHeading = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: baseline; gap: var(--fw-space-2xs) var(--fw-space-xs); min-width: 0; font-weight: var(--fw-weight-semibold)"))
	}}
	statusPipelineValue = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-weight: var(--fw-weight-medium); color: var(--fw-fg)"))
	}}
	statusPipelineDetail = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("color: var(--fw-muted); overflow-wrap: break-word"))
	}}
	statusPipelineActionRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("grid-column: 2; justify-self: start; padding-block-start: var(--fw-space-2xs)"))
	}}
)

// StatusPipeline shows ordered device or service states that can change
// independently without implying that the user advances through a sequence.
func StatusPipeline(ctx context.Context, o StatusPipelineOpts) h.Node {
	if ds.Dev {
		p := unknownValue("Layout", o.Layout, StatusPipelineRow, StatusPipelineStacked)
		seen := make(map[string]bool, len(o.Stages))
		for _, stage := range o.Stages {
			if stage.ID == "" || seen[stage.ID] {
				p = append(p, "Stages need non-empty unique IDs")
				continue
			}
			seen[stage.ID] = true
			if stage.Title.Zero() || stage.Value.Zero() {
				p = append(p, "each stage needs a Title and Value")
			}
			if stage.Action != nil && (stage.Action.ID == "" || stage.Action.Label.Zero()) {
				p = append(p, "a stage action needs an ID and Label")
			}
		}
		warn("StatusPipeline", o.Common, p)
	}
	id := o.ElementID(ctx, "pipeline")
	common := o.Common
	fallback := statusLabel(ctx, o.AriaLabel, kit.Msg("wg.pipeline"))
	common.AriaLabel = statusLabel(ctx, o.Label, fallback)
	items := append(box(ctx, common, id, statusPipelineStyle.Sheet()), h.Role("group"))
	if !o.Summary.Zero() {
		items = append(items, h.P(bodyStyle.Sheet(), o.Summary.Node(ctx)))
	}
	rows := []h.Item{statusPipelineStages.Sheet(), h.Attr("data-layout", string(o.Layout)), h.Attr("data-count", strconv.Itoa(len(o.Stages)))}
	for _, stage := range o.Stages {
		stage := stage
		state := stage.State
		if state == nil {
			state = func(*rx.Track) StatusStageState { return StatusStageUnknown }
		}
		row := []h.Item{statusPipelineStage.Sheet(), feedback.Change(o.Common, func(t *rx.Track) StatusStageState { return state(t) }, "fade"), h.Attr("data-stage", stage.ID), h.BindAttr("data-state", func(t *rx.Track) string {
			return string(state(t))
		})}
		if stage.Tone != ToneNeutral {
			row = append(row, stage.Tone.attr())
		}
		icon := stage.Icon
		if icon == "" {
			icon = IconInfo
		}
		row = append(row, h.Span(statusPipelineMark.Sheet(), Icon(ctx, IconOpts{Common: kit.Common{Size: kit.SizeSm}, Name: icon, Decorative: true})))
		main := []h.Item{statusPipelineMain.Sheet(), h.Div(statusPipelineHeading.Sheet(), stage.Title.Node(ctx), h.Span(statusPipelineValue.Sheet(), h.Role("status"), stage.Title.Attr(ctx, "aria-label"), h.Aria("live", "polite"), h.Aria("atomic", "true"), stage.Value.Node(ctx)))}
		if !stage.Detail.Zero() {
			main = append(main, h.P(statusPipelineDetail.Sheet(), stage.Detail.Node(ctx)))
		}
		if !stage.Timestamp.Zero() {
			main = append(main, h.P(statusPipelineDetail.Sheet(), stage.Timestamp.Node(ctx)))
		}
		row = append(row, h.Div(main...))
		if stage.Action != nil && !stage.Action.Label.Zero() {
			act := *stage.Action
			row = append(row, h.Div(statusPipelineActionRow.Sheet(), kit.Button(ctx, kit.ButtonOpts{
				Common: smaller(o.Common), Label: act.Label, Variant: kit.Ghost,
				OnClick: func() {
					if o.OnAction != nil {
						o.OnAction(stage.ID, act.ID)
					}
				},
			})))
		}
		rows = append(rows, h.Article(row...))
	}
	items = append(items, h.Div(rows...))
	items = append(items, hint(ctx, o.Common, id))
	return o.Themed(h.Div(items...), true)
}
