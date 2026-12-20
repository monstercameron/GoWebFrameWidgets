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

func TestCarouselDisabledGuardsPendingAdvanceAndDots(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		disabled, value := rx.New(false), rx.New(0)
		changes := 0
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return Carousel(ctx, CarouselOpts{Common: kit.Common{ID: "reg-carousel", Disabled: disabled.Get}, Value: value, Autoplay: true, Interval: time.Second,
				Slides: []Slide{{Body: func(context.Context) h.Node { return h.T("one") }}, {Body: func(context.Context) h.Node { return h.T("two") }}}, OnChange: func(int) { changes++ }})
		})
		dots := dom.QueryAll("button[aria-current]")
		if len(dots) != 2 {
			t.Fatalf("got %d dots, want 2", len(dots))
		}
		disabled.Set(true)
		dots[1].Click()
		dom.QueryAll("#reg-carousel-viewport")[0].KeyDown("ArrowRight")
		<-time.After(time.Second)
		synctest.Wait()
		if got := value.Peek(); got != 0 {
			t.Errorf("got slide %d while disabled, want 0", got)
		}
		if changes != 0 {
			t.Errorf("got %d changes while disabled, want 0", changes)
		}
	})
}
