//go:build !js || !wasm

package kit

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

// Server output must show the content whatever the trigger: nothing is held
// back until the running client prepares it.
func TestMotionInViewServerOutputIsVisible(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		c := Common{Motion: Motion{Preset: MotionRise, Trigger: MotionInView}}
		return h.Div(append(c.MotionItems(), h.T("late"))...)
	})
	el := dom.QueryAll("div")[0]
	if got := attrOf(t, el, "data-motion"); got != "rise" {
		t.Errorf("got data-motion %q, want rise", got)
	}
	if _, ok := el.Attr("data-motion-wait"); ok {
		t.Error("server output holds the element back, want it visible")
	}
	if style, _ := el.Attr("style"); style != "" {
		t.Errorf("got inline style %q, want none", style)
	}
}
