package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// nodeEditorLab is a standalone entry for the widget lab registry.
func nodeEditorLab() *lab {
	params := []*param{content("label", "Label", "Node editor"), toggle("readOnly", "ReadOnly", false)}
	return widgetLab("data", "nodeeditor", "NodeEditor", events(params, "OnChange", "OnConnect", "OnDisconnect"),
		func(ctx context.Context, l *lab) h.Node {
			nodes, edges := nodeEditorFixture()
			o := widgets.NodeEditorOpts{Common: demo(l), Label: l.text("label"), Nodes: nodes, Edges: edges, ReadOnly: l.bFn("readOnly")}
			if l.b("onChange") {
				o.OnChange = func(nodes []widgets.EditorNode, edges []widgets.EditorEdge) {
					l.logf("OnChange(nodes=" + strconv.Itoa(len(nodes)) + ", edges=" + strconv.Itoa(len(edges)) + ")")
				}
			}
			if l.b("onConnect") {
				o.OnConnect = func(edge widgets.EditorEdge) { l.logf("OnConnect(" + edge.ID + ")") }
			}
			if l.b("onDisconnect") {
				o.OnDisconnect = func(edge widgets.EditorEdge) { l.logf("OnDisconnect(" + edge.ID + ")") }
			}
			return wide(widgets.NodeEditor(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Nodes", `[]widgets.EditorNode{
				{ID: "source", Label: kit.Lit("Monthly total"), X: 1, Y: 1, Outputs: []widgets.NodePort{{ID: "value", Label: kit.Lit("Amount"), Type: "number", Direction: widgets.PortOutput}}},
				{ID: "output", Label: kit.Lit("Preview"), X: 3, Y: 1, Inputs: []widgets.NodePort{{ID: "value", Label: kit.Lit("Amount"), Type: "number"}}, Details: func(ctx context.Context) h.Node { return h.Output(h.T("Synthetic preview: $1,240")) }},
				{ID: "format", Label: kit.Lit("Format amount"), X: 2, Y: 3, Inputs: []widgets.NodePort{{ID: "amount", Label: kit.Lit("Amount"), Type: "number"}}, Outputs: []widgets.NodePort{{ID: "text", Label: kit.Lit("Formatted text"), Type: "text", Direction: widgets.PortOutput}}},
			}`)
			g.add("Edges", `nil`)
			if g.has("readOnly") {
				g.add("ReadOnly", "rx.Const(true)")
			}
			g.on("OnChange", "func(nodes []widgets.EditorNode, edges []widgets.EditorEdge) { /* persist the proposed snapshot */ }")
			g.on("OnConnect", "func(edge widgets.EditorEdge) { /* evaluate or record the connection */ }")
			g.on("OnDisconnect", "func(edge widgets.EditorEdge) { /* remove the host-side connection */ }")
			return g.call("NodeEditor", "NodeEditorOpts")
		})
}

func nodeEditorFixture() ([]widgets.EditorNode, []widgets.EditorEdge) {
	return []widgets.EditorNode{
		{ID: "source", Label: kit.Lit("Monthly total"), X: 1, Y: 1, Outputs: []widgets.NodePort{{ID: "value", Label: kit.Lit("Amount"), Type: "number", Direction: widgets.PortOutput}}},
		{ID: "output", Label: kit.Lit("Preview"), X: 3, Y: 1, Inputs: []widgets.NodePort{{ID: "value", Label: kit.Lit("Amount"), Type: "number"}}, Details: func(context.Context) h.Node { return h.Output(h.T("Synthetic preview: $1,240")) }},
		{ID: "format", Label: kit.Lit("Format amount"), X: 2, Y: 3, Inputs: []widgets.NodePort{{ID: "amount", Label: kit.Lit("Amount"), Type: "number"}}, Outputs: []widgets.NodePort{{ID: "text", Label: kit.Lit("Formatted text"), Type: "text", Direction: widgets.PortOutput}}},
	}, nil
}
