// Package feedback animates changes to an existing component part without
// replacing it or replaying its parent entrance.
package feedback

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/graphics"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// Options resolves a component's preset, speed and motion opt-out.
type Options interface {
	Transition(anim.Transition) anim.Transition
}

// Change plays on a distinct value after mount, including changes made by
// a controlling signal outside the component.
func Change[T comparable](opts Options, get rx.Getter[T], fallback string) h.Item {
	return observe(opts, get, fallback, func(T) bool { return true })
}

// Enter plays only when the observed state becomes active.
func Enter(opts Options, get rx.Getter[bool], fallback string) h.Item {
	return observe(opts, get, fallback, func(active bool) bool { return active })
}

func observe[T comparable](opts Options, get rx.Getter[T], fallback string, play func(T) bool) h.Item {
	if get == nil {
		return nil
	}
	tr := opts.Transition(ds.MotionTransition(fallback, ds.Duration("--fw-duration-moderate")))
	if len(tr.Enter) == 0 {
		return nil
	}
	// The part already exists. Keep it legible throughout a state change,
	// especially for a thumb whose position is transitioning independently.
	first := tr.Enter[0]
	if first["scale"] != "" || strings.HasPrefix(first["transform"], "scale(") {
		delete(first, "opacity")
		delete(tr.Enter[len(tr.Enter)-1], "opacity")
		tr.Easing = ds.Value("--fw-ease-spring")
	} else {
		first["opacity"] = ds.Value("--fw-opacity-pulse")
	}
	return h.OnMount(func(ctx context.Context, el *h.ElRef) {
		reduced := anim.MotionPreference(ctx)
		var last T
		initialized := false
		var current *graphics.AnimationHandle
		stop := func() {
			if current != nil {
				current.Cancel()
				current = nil
			}
		}
		rx.OnCleanup(ctx, stop)
		rx.WatchSync(ctx, func(t *rx.Track) {
			next := get(t)
			changed := initialized && next != last
			last, initialized = next, true
			if reduced(t) {
				stop()
				return
			}
			if !changed {
				return
			}
			stop()
			if play(next) {
				current = graphics.Animate(el, tr.Enter, graphics.AnimOptions{Duration: tr.Duration, Easing: tr.Easing, Fill: "backwards"})
			}
		})
	})
}
