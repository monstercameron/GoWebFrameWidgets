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
			transport := rx.New(widgets.StatusStageOffline)
			offline := kit.Msg("lab.pipeline.offline").Getter(ctx)
			ready := kit.Msg("lab.pipeline.ready").Getter(ctx)
			stages := []widgets.StatusStage{
				{ID: "local", Icon: widgets.IconDevice, Title: kit.Msg("lab.pipeline.local"), Value: kit.Msg("lab.pipeline.ready"), State: rx.Const(widgets.StatusStageReady), Tone: widgets.ToneSuccess},
				{ID: "transport", Icon: widgets.IconRefresh, Title: kit.Msg("lab.pipeline.transport"), Value: kit.Fn(func(t *rx.Track) string {
					if transport.Get(t) == widgets.StatusStageReady {
						return ready(t)
					}
					return offline(t)
				}), State: transport.Get},
				{ID: "remote", Icon: widgets.IconCloud, Title: kit.Msg("lab.pipeline.remote"), Value: kit.Msg("lab.pipeline.unknown"), State: rx.Const(widgets.StatusStageUnknown)},
			}
			if l.b("retry") {
				stages[1].Action = &widgets.StatusPipelineAction{ID: "retry", Label: kit.Msg("lab.pipeline.retry")}
			}
			if l.s("stages") == "2" {
				stages = stages[:2]
			}
			layout := widgets.StatusPipelineRow
			if l.s("layout") == "stacked" {
				layout = widgets.StatusPipelineStacked
			}
			o := widgets.StatusPipelineOpts{Common: demo(l), Label: l.text("label"), Summary: l.text("summary"), Stages: stages, Layout: layout}
			o.OnAction = func(stageID, actionID string) {
				if stageID == "transport" && actionID == "retry" {
					transport.Set(widgets.StatusStageReady)
				}
				if l.b("onAction") {
					l.logf("OnAction(" + stageID + ", " + actionID + ")")
				}
			}
			return widgets.StatusPipeline(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.str("summary", "Summary")
			stages := `[]widgets.StatusStage{
    {ID: "local", Icon: widgets.IconDevice, Title: kit.Lit("This device"), Value: kit.Lit("Ready"), State: rx.Const(widgets.StatusStageReady), Tone: widgets.ToneSuccess},
    {ID: "transport", Icon: widgets.IconRefresh, Title: kit.Lit("Transport"), State: transport.Get,
     Value: kit.Fn(func(t *rx.Track) string {
      if transport.Get(t) == widgets.StatusStageReady { return "Ready" }
      return "Offline"
     }),`
			if g.has("retry") {
				stages += `Action: &widgets.StatusPipelineAction{ID: "retry", Label: kit.Lit("Retry connection")},`
				g.add("OnAction", `func(stageID, actionID string) {
     if stageID == "transport" && actionID == "retry" {
      transport.Set(widgets.StatusStageReady)
     }
    }`)
			}
			stages += "},"
			if g.val("stages") == "3" {
				stages += `
    {ID: "remote", Icon: widgets.IconCloud, Title: kit.Lit("Remote service"), Value: kit.Lit("Unknown"), State: rx.Const(widgets.StatusStageUnknown)},`
			}
			g.add("Stages", stages+"\n}")
			if g.val("layout") == "stacked" {
				g.add("Layout", "widgets.StatusPipelineStacked")
			}
			return "transport := rx.New(widgets.StatusStageOffline)\n" + g.call("StatusPipeline", "StatusPipelineOpts")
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
