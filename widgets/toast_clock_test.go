//go:build !js || !wasm

package widgets

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// The time of every toast stands still while the pointer or the focus is on one of
// them, and starts again, from the beginning, when both are gone.
func TestToastTimeStandsStillWhileInUse(t *testing.T) {
	for _, tt := range []struct{ name, enter, leave string }{
		{"pointer", "pointerenter", "pointerleave"},
		{"focus", "focusin", "focusout"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var toasts *Toaster
				dom := testkit.Mount(t, func(ctx context.Context) h.Node {
					toasts = NewToaster(ctx, ToasterOpts{Common: kit.Common{ID: "alerts"}, Duration: 5 * time.Second})
					return h.Div(h.Div(h.ID("modal-root")), toasts.Node(ctx))
				})
				up := func(want int, when string) {
					t.Helper()
					synctest.Wait()
					dom.Flush()
					if got := toasts.Count(rx.Untracked()); got != want {
						t.Fatalf("%s: got %d toasts, want %d", when, got, want)
					}
				}
				toasts.Show(Toast{ID: "one", Title: kit.Lit("One")})
				toasts.Show(Toast{ID: "two", Title: kit.Lit("Two"), Duration: 8 * time.Second})
				dom.Flush()
				card := dom.QueryAll("#one")[0]
				<-time.After(3 * time.Second)
				card.DispatchEventData(tt.enter, testkit.EventData{})
				<-time.After(time.Minute)
				up(2, "a minute in use")
				card.DispatchEventData(tt.leave, testkit.EventData{})
				<-time.After(4 * time.Second)
				up(2, "four seconds after")
				<-time.After(2 * time.Second)
				up(1, "six seconds after")
				<-time.After(3 * time.Second)
				up(0, "nine seconds after")
			})
		})
	}
}

// A toast that is dismissed under the pointer does not hold the others for ever.
func TestToastDismissedInUseLetsTheRestGo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var toasts *Toaster
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			toasts = NewToaster(ctx, ToasterOpts{Common: kit.Common{ID: "alerts"}, Duration: 5 * time.Second})
			return h.Div(h.Div(h.ID("modal-root")), toasts.Node(ctx))
		})
		toasts.Show(Toast{ID: "one", Title: kit.Lit("One")})
		toasts.Show(Toast{ID: "two", Title: kit.Lit("Two")})
		dom.Flush()
		dom.QueryAll("#one")[0].DispatchEventData("pointerenter", testkit.EventData{})
		toasts.Dismiss("one")
		dom.Flush()
		<-time.After(6 * time.Second)
		synctest.Wait()
		dom.Flush()
		if got := toasts.Count(rx.Untracked()); got != 0 {
			t.Errorf("got %d toasts, want none", got)
		}
	})
}
