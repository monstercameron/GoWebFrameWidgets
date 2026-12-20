//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestNodeEditorRestoresLiveInspector(t *testing.T) {
	var ref NodeEditorRef
	locked := rx.New(false)
	node := func(id, label string) EditorNode {
		return EditorNode{ID: id, Label: kit.Lit(label), Details: func(context.Context) h.Node { return h.Output(h.T("Selected " + label)) }}
	}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return NodeEditor(ctx, NodeEditorOpts{Common: kit.Common{Disabled: locked.Get}, Ref: &ref, Nodes: []EditorNode{node("a", "Alpha"), node("b", "Beta")}})
	})
	for _, label := range []string{"Alpha", "Beta"} {
		dom.ByRole("button", label).Click()
		if got := dom.QueryAll("output"); len(got) != 1 || got[0].Text() != "Selected "+label {
			t.Fatalf("selected %s, got %q", label, dom.Text())
		}
	}
	ref.Restore(EditorSnapshot{Nodes: []EditorNode{node("b", "Updated")}})
	dom.Flush()
	if got := dom.Text(); !strings.Contains(got, "Selected Updated") || strings.Contains(got, "Beta") {
		t.Fatalf("restored inspector has stale details: %s", got)
	}
	locked.Set(true)
	dom.Flush()
	for _, el := range dom.QueryAll("button") {
		if _, ok := el.Attr("disabled"); !ok {
			t.Errorf("enabled button %q on disabled graph", el.Text())
		}
	}
	ref.Restore(EditorSnapshot{Nodes: []EditorNode{node("a", "Alpha")}})
	if got := ref.Selected(); got != "" {
		t.Errorf("got orphaned selection %q after restore", got)
	}
}
