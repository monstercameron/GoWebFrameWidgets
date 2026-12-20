package pages

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// statusPipelineLab is the standalone lab for independently changing stages.
func statusPipelineLab() *lab {
	params := []*param{
		choiceParam("layout", "Layout", "row", true, "row", "stacked"),
		choose("stages", "Stages", "3", "2", "3"),
		textParam("label", "Label", "Device and service status", false),
		textParam("summary", "Summary", "Local changes are safe while remote sync is unavailable.", false),
		flagParam("retry", "Show retry action", true, true),
	}
	return widgetLab("feedback", "statuspipeline", "StatusPipeline", events(params, "OnAction"),
		func(ctx context.Context, l *lab) h.Node {
			remote := rx.New(widgets.StatusStageUnknown)
			stages := []widgets.StatusStage{
				{ID: "local", Icon: widgets.IconDevice, Title: kit.Lit("This device"), Value: kit.Lit("Ready"), Detail: kit.Lit("Changes are saved on this device."), State: func(*rx.Track) widgets.StatusStageState { return widgets.StatusStageReady }, Tone: widgets.ToneSuccess},
				{ID: "transport", Icon: widgets.IconCloudOff, Title: kit.Lit("Transport"), Value: kit.Lit("Offline"), Detail: kit.Lit("The network connection is unavailable."), State: func(*rx.Track) widgets.StatusStageState { return widgets.StatusStageOffline }, Tone: widgets.ToneWarning,
					Action: func() *widgets.StatusPipelineAction {
						if l.b("retry") {
							return &widgets.StatusPipelineAction{ID: "retry", Label: kit.Lit("Retry connection")}
						}
						return nil
					}()},
				{ID: "remote", Icon: widgets.IconCloud, Title: kit.Lit("Remote service"), Value: kit.Fn(func(t *rx.Track) string {
					if remote.Get(t) == widgets.StatusStageReady {
						return "Connected"
					}
					return "Unknown"
				}), Detail: kit.Lit("The service has not confirmed its latest state."), State: remote.Get, Tone: widgets.ToneNeutral},
			}
			if l.s("stages") == "2" {
				stages = stages[:2]
			}
			layout := widgets.StatusPipelineRow
			if l.s("layout") == "stacked" {
				layout = widgets.StatusPipelineStacked
			}
			o := widgets.StatusPipelineOpts{Common: demo(l), Label: l.text("label"), Summary: l.text("summary"), Stages: stages, Layout: layout}
			if l.b("onAction") {
				o.OnAction = func(stageID, actionID string) { l.logf("OnAction(" + stageID + ", " + actionID + ")") }
			}
			return widgets.StatusPipeline(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.str("summary", "Summary")
			stages := `[]widgets.StatusStage{
				{ID: "local", Icon: widgets.IconDevice, Title: kit.Lit("This device"), Value: kit.Lit("Ready"), State: func(*rx.Track) widgets.StatusStageState { return widgets.StatusStageReady }, Tone: widgets.ToneSuccess},
				{ID: "transport", Icon: widgets.IconCloudOff, Title: kit.Lit("Transport"), Value: kit.Lit("Offline"), State: func(*rx.Track) widgets.StatusStageState { return widgets.StatusStageOffline }, Tone: widgets.ToneWarning, `
			if l.bT(t, "retry") {
				stages += `Action: &widgets.StatusPipelineAction{ID: "retry", Label: kit.Lit("Retry connection")}, `
			}
			stages += `},`
			if l.sT(t, "stages") == "3" {
				stages += `
				{ID: "remote", Icon: widgets.IconCloud, Title: kit.Lit("Remote service"), Value: kit.Lit("Unknown"), State: func(*rx.Track) widgets.StatusStageState { return widgets.StatusStageUnknown }},
				`
			}
			stages += `
			}`
			g.add("Stages", stages)
			if l.sT(t, "layout") == "stacked" {
				g.add("Layout", "widgets.StatusPipelineStacked")
			}
			if l.bT(t, "onAction") && l.bT(t, "retry") {
				g.on("OnAction", "func(stageID, actionID string) { /* retry this stage without navigating */ }")
			}
			return g.call("StatusPipeline", "StatusPipelineOpts")
		})
}

// statusPipelineRef documents the public pipeline options for the widget lab.
func statusPipelineRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "none", "Accessible name for the group of independent stages; Common.AriaLabel can provide the name instead.", "label"},
		{"Summary", "kit.Text", "none", "Optional context before the stages.", "summary"},
		{"Stages", "[]widgets.StatusStage", "none", "Ordered stages. Each uses a stable ID, Icon, Title, Value, Detail, Timestamp, Tone, reactive State and optional local Action. The lab selects two or three synthetic stages.", "stages"},
		{"Layout", "widgets.StatusPipelineLayout", "StatusPipelineRow", "StatusPipelineRow or StatusPipelineStacked; narrow screens stack automatically.", "layout"},
		{"OnAction", "func(stageID, actionID string)", "nil", "A stage-local action was activated; the API has no navigation action.", "onAction"},
	}
}
