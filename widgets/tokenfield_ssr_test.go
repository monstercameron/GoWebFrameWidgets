//go:build !js || !wasm

package widgets

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestTokenFieldRendersOnServer(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return TokenField(ctx, TokenFieldOpts{Label: kit.Lit("Message"), Suggestions: []TokenFieldSuggestion{{Token: TokenFieldToken{ID: "name", Label: "Name"}}}, AddLabel: kit.Lit("Add")})
	})
	if len(dom.QueryAll("input")) != 1 {
		t.Fatal("got no input, want one input")
	}
}
