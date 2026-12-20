//go:build !js || !wasm

package widgets

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestExpressionEditorRendersOnServer(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ExpressionEditor(ctx, ExpressionEditorOpts{Label: kit.Lit("Formula"), Draft: rx.New("a\nb"), Identifiers: []ExpressionIdentifier{{ID: "a", Name: "A"}}, CompletionLabel: kit.Lit("Variables")})
	})
	if got := dom.QueryAll("textarea")[0].Value(); got != "a\nb" {
		t.Errorf("got %q, want multiline draft", got)
	}
}
