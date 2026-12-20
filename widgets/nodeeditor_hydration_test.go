//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestNodeEditorSSRHydration(t *testing.T) {
	mux := router.New()
	connected := 0
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return NodeEditor(ctx, NodeEditorOpts{
			Common: kit.Common{ID: "graph"}, Label: kit.Lit("Graph builder"),
			Nodes: []EditorNode{
				{ID: "source", Label: kit.Lit("Source"), Outputs: []NodePort{{ID: "value", Label: kit.Lit("Value"), Type: "number", Direction: PortOutput}}},
				{ID: "output", Label: kit.Lit("Output"), Inputs: []NodePort{{ID: "value", Label: kit.Lit("Value"), Type: "number"}}},
			},
			OnConnect: func(EditorEdge) { connected++ },
		})
	})
	application := app.New(mux)
	ssr := testkit.RenderSSR(t, application, "/")
	if !strings.Contains(ssr.HTML, `aria-label="Graph builder"`) || !strings.Contains(ssr.HTML, `data-node="source"`) {
		t.Fatalf("SSR missing graph label or connection inspector: %s", ssr.HTML)
	}
	dom := testkit.RoundTripHydrate(t, application, "/")
	if got := dom.ByRole("region", "Graph builder"); got == nil {
		t.Fatal("hydrated node editor region was not found")
	}
	dom.ByRole("button", "Choose an output port. Source · Value").Click()
	dom.ByRole("button", "Choose a compatible input port. Output · Value").Click()
	if connected != 1 {
		t.Fatalf("pointer port workflow made %d connections, want 1", connected)
	}
}
