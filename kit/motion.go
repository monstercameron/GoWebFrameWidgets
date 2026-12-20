package kit

import (
	"context"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/graphics"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// MotionPreset selects how an element appears. Directions describe movement.
type MotionPreset string

// MotionDefault preserves a component's built-in behavior. MotionNone skips
// the configured effect and the component's presence and reorder animations.
const (
	MotionDefault MotionPreset = ""
	MotionNone    MotionPreset = "none"
	MotionFade    MotionPreset = "fade"
	MotionScale   MotionPreset = "scale"
	MotionRise    MotionPreset = "rise"
	MotionDrop    MotionPreset = "drop"
	MotionLeft    MotionPreset = "left"
	MotionRight   MotionPreset = "right"
)

// MotionSpeed selects a duration from the design system.
type MotionSpeed string

// MotionNormal keeps the built-in duration, or the base duration for a preset.
const (
	MotionNormal MotionSpeed = ""
	MotionFast   MotionSpeed = "fast"
	MotionSlow   MotionSpeed = "slow"
)

// Motion configures a component's state changes, entrance and built-in transitions.
// With an explicit effect, changing Replay plays it again on the mounted
// element without replacing it or resetting form, focus or selection state.
type Motion struct {
	Preset MotionPreset
	Speed  MotionSpeed
	Replay rx.Getter[int]
}

func (m Motion) duration(fallback time.Duration) time.Duration {
	switch m.Speed {
	case MotionFast:
		return ds.Duration("--fw-duration-fast")
	case MotionSlow:
		return ds.Duration("--fw-duration-slow")
	}
	return fallback
}

// Transition applies the configured motion to a built-in presence transition.
// With the zero value it returns fallback unchanged.
func (c Common) Transition(fallback anim.Transition) anim.Transition {
	m := c.Motion
	switch m.Preset {
	case MotionNone:
		return anim.Transition{}
	case MotionFade, MotionScale, MotionRise, MotionDrop, MotionLeft, MotionRight:
		return ds.MotionTransition(string(m.Preset), m.duration(ds.Duration("--fw-duration-base")))
	default:
		fallback.Duration = m.duration(fallback.Duration)
		return fallback
	}
}

// ListMotion applies a preset and speed to keyed insertions, exits and moves.
// For MotionNone use h.For instead of anim.ForFLIP, which treats zero as its default duration.
func (c Common) ListMotion(opts anim.FLIPOpts) anim.FLIPOpts {
	if c.Motion.Preset == MotionNone {
		return anim.FLIPOpts{}
	}
	opts.Duration = c.Motion.duration(opts.Duration)
	if tr := c.Transition(anim.Transition{}); len(tr.Enter) > 0 {
		opts.Enter, opts.Exit = &tr, &tr
	} else if c.Motion.Speed != MotionNormal {
		if opts.Enter != nil {
			tr := c.Transition(*opts.Enter)
			opts.Enter = &tr
		}
		if opts.Exit != nil {
			tr := c.Transition(*opts.Exit)
			opts.Exit = &tr
		}
	}
	return opts
}

// MotionItems attaches the configured one-shot to the component's own element.
// Defaults add no attributes, wrappers, media observers or mount hooks.
func (c Common) MotionItems() []h.Item {
	m := c.Motion
	switch m.Preset {
	case MotionFade, MotionScale, MotionRise, MotionDrop, MotionLeft, MotionRight:
		return []h.Item{h.Attr("data-motion", string(m.Preset)), h.OnMount(m.mount)}
	default:
		return nil
	}
}

// Non-replaced inline boxes ignore transforms. Keep normal text wrapping
// unless the selected effect actually needs a transformable box.
var inlineMotion = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.AttrSel("[data-motion]", css.Decls("display: inline-block; max-width: 100%")))
}}

func (c Common) inlineMotionItems() []h.Item {
	items := c.MotionItems()
	if len(items) != 0 && c.Motion.Preset != MotionFade {
		items = append(items, inlineMotion.Sheet())
	}
	return items
}

func (m Motion) mount(ctx context.Context, el *h.ElRef) {
	reduced := anim.MotionPreference(ctx)
	var current *graphics.AnimationHandle
	stop := func() {
		if current != nil {
			current.Cancel()
			current = nil
		}
	}
	rx.OnCleanup(ctx, stop)
	first, last := true, 0
	rx.WatchSync(ctx, func(t *rx.Track) {
		key := 0
		if m.Replay != nil {
			key = m.Replay(t)
		}
		play := first || key != last
		first, last = false, key
		if reduced(t) {
			stop()
			return
		}
		if !play {
			return
		}
		stop()
		tr := ds.MotionTransition(string(m.Preset), m.duration(ds.Duration("--fw-duration-base")))
		// Reveal the content early enough to see its travel. The middle
		// keyframe only affects opacity so the transform stays continuous.
		frames := tr.Enter
		if m.Preset != MotionFade {
			frames = []graphics.Keyframe{tr.Enter[0], {"opacity": "1"}, tr.Enter[1]}
		}
		current = graphics.Animate(el, frames, graphics.AnimOptions{Duration: tr.Duration, Easing: tr.Easing, Fill: "backwards"})
	})
}
