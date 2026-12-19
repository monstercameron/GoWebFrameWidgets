//go:build !js || !wasm

package pages

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// A token nobody can find gets reinvented as a literal, so the tokens page
// lists every one.
func TestTokensPageListsEveryToken(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return TokensPage(ctx, nil) })
	page := dom.HTML()
	for _, tk := range append(ds.Themed(), ds.Fixed()...) {
		if !strings.Contains(page, ">"+tk.Name+"<") {
			t.Errorf("%s is not listed", tk.Name)
		}
	}
}
