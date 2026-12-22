package kit

import (
	"context"
	"maps"
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/graphics"
	"github.com/monstercameron/GoWebFrameWerks/web/observers"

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
	// MotionSettle scales the content up from a slight shrink, as an image
	// settling into place.
	MotionSettle MotionPreset = "settle"
)

// MotionTrigger selects when a preset plays.
type MotionTrigger string

// MotionOnMount plays the preset as soon as the element mounts. It is the zero value.
// MotionInView plays it once, when the element first enters the viewport.
const (
	MotionOnMount MotionTrigger = ""
	MotionInView  MotionTrigger = "in-view"
)

// staggerSteps caps the stagger: child k waits k steps, up to this many, so a
// long list finishes within a fraction of a second.
const staggerSteps = 8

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
//
// Trigger moves the entrance to the first time the element enters the
// viewport. Content below the fold is held transparent only by the running
// client, and only while motion is allowed; it is shown at once on focus and
// when reduced motion is switched on.
//
// Stagger plays the entrance on the component's direct children, one after
// another, instead of on the component itself, such as the items of a Stack.
// A component that wraps its items in an inner element marks that element with
// data-motion-items, as widgets.Container and widgets.Grid do, and the effect
// plays on the children of it.
// A long list is capped at [staggerSteps] steps of --fw-delay-stagger.
//
// Lift raises the element on hover and focus-visible, behind a hover-capable
// pointer and the motion preference. It suits linked cards and images, and it
// works without a Preset.
type Motion struct {
	Preset  MotionPreset
	Speed   MotionSpeed
	Trigger MotionTrigger
	Stagger bool
	Lift    bool
	Replay  rx.Getter[int]
}

// animates reports whether the preset plays an entrance.
func (m Motion) animates() bool {
	switch m.Preset {
	case MotionFade, MotionScale, MotionSettle, MotionRise, MotionDrop, MotionLeft, MotionRight:
		return true
	}
	return false
}

// problems reports settings that do nothing with the chosen Preset.
func (m Motion) problems() []string {
	p := unknown("Motion.Preset", m.Preset, MotionDefault, MotionNone, MotionFade, MotionScale, MotionSettle, MotionRise, MotionDrop, MotionLeft, MotionRight)
	p = append(p, unknown("Motion.Trigger", m.Trigger, MotionOnMount, MotionInView)...)
	if !m.animates() {
		if m.Trigger != MotionOnMount {
			p = append(p, "Motion.Trigger "+strconv.Quote(string(m.Trigger))+" plays nothing without a Preset; set Preset or remove Trigger")
		}
		if m.Stagger {
			p = append(p, "Motion.Stagger staggers nothing without a Preset; set Preset or remove Stagger")
		}
	}
	return p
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
	case MotionFade, MotionScale, MotionSettle, MotionRise, MotionDrop, MotionLeft, MotionRight:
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

// MotionItems attaches the configured effects to the component's own element.
// Defaults add no attributes, wrappers, media observers or mount hooks.
func (c Common) MotionItems() []h.Item {
	m := c.Motion
	var items []h.Item
	if m.animates() {
		run := &motionRun{show: func() {}}
		items = append(items, h.Attr("data-motion", string(m.Preset)), h.OnMount(func(ctx context.Context, el *h.ElRef) { m.mount(ctx, el, run) }))
		if m.Trigger == MotionInView {
			// Focus shows content that is still waiting for the viewport.
			items = append(items, h.On("focusin", func(h.Event) { run.show() }))
		}
	}
	if m.Lift && m.Preset != MotionNone {
		items = append(items, h.Attr("data-lift", "true"), liftSheet.Sheet())
	}
	return items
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

// liftSheet raises a linked element on pointer hover or keyboard focus.
var liftSheet = ds.Lazy{Build: func() css.Sheet {
	lift := css.Decls("transform: translateY(var(--fw-motion-lift))")
	return css.Style(css.AttrSel(`[data-lift="true"]`, motion(css.Transition("transform var(--fw-transition-control)"), pointerHover(lift), css.FocusVisible(lift))))
}}

// motionRun is what one MotionItems call shares between its mount hook and its
// focus listener. show does nothing until the mount hook sets it.
type motionRun struct{ show func() }

// targets are the elements the effect plays on: the component, or its direct
// children when Stagger is set.
func (m Motion) targets(el *h.ElRef) []*h.ElRef {
	if !m.Stagger {
		return []*h.ElRef{el}
	}
	if items := el.FindAll(":scope > [data-motion-items] > *"); len(items) > 0 {
		return items
	}
	return el.FindAll(":scope > *")
}

func (m Motion) mount(ctx context.Context, el *h.ElRef, run *motionRun) {
	reduced := anim.MotionPreference(ctx)
	var running []*graphics.AnimationHandle
	var prepared []*h.ElRef
	var unobserve context.CancelFunc
	stop := func() {
		for _, a := range running {
			a.Cancel()
		}
		running = nil
	}
	// show makes waiting content visible again without playing the effect.
	show := func() {
		if unobserve != nil {
			unobserve()
			unobserve = nil
		}
		for _, t := range prepared {
			t.SetData("motion-wait", "")
		}
		prepared = nil
	}
	run.show = show
	rx.OnCleanup(ctx, func() {
		stop()
		show()
	})
	play := func() {
		stop()
		running = m.animate(m.targets(el))
		show()
	}

	first, last := true, 0
	rx.WatchSync(ctx, func(t *rx.Track) {
		key := 0
		if m.Replay != nil {
			key = m.Replay(t)
		}
		replay := !first && key != last
		start := first
		first, last = false, key
		if reduced(t) {
			stop()
			show()
			return
		}
		switch {
		case replay:
			play()
		case !start:
		case m.Trigger != MotionInView:
			play()
		case belowFold(ctx, el):
			ictx, cancel := context.WithCancel(ctx)
			seen, ok := observeIntersection(ictx, el)
			if !ok {
				cancel()
				return
			}
			prepared = m.targets(el)
			for _, t := range prepared {
				t.SetData("motion-wait", "true")
			}
			unobserve = cancel
			rx.WatchSync(ictx, func(t *rx.Track) {
				if seen(t).IsIntersecting {
					play()
				}
			})
		}
	})
}

// animate starts the preset on each element. A stagger delays each element by
// its index, capped at staggerSteps, and fills backwards so it waits hidden.
func (m Motion) animate(els []*h.ElRef) []*graphics.AnimationHandle {
	tr := ds.MotionTransition(string(m.Preset), m.duration(ds.Duration("--fw-duration-base")))
	// Reveal the content early enough to see its travel. The middle
	// keyframe only affects opacity so the transform stays continuous.
	frames := tr.Enter
	if m.Preset != MotionFade {
		frames = []graphics.Keyframe{tr.Enter[0], {"opacity": "1"}, tr.Enter[1]}
	}
	step := ds.Duration("--fw-delay-stagger")
	handles := make([]*graphics.AnimationHandle, 0, len(els))
	for i, el := range els {
		var delay time.Duration
		if m.Stagger {
			delay = time.Duration(min(i, staggerSteps)) * step
		}
		opts := graphics.AnimOptions{Duration: tr.Duration, Easing: tr.Easing, Fill: "backwards"}
		kf := frames
		if delay > 0 {
			kf = withDelay(frames, delay, tr.Duration, tr.Easing)
			opts.Duration, opts.Easing = delay+tr.Duration, "linear"
		}
		handles = append(handles, graphics.Animate(el, kf, opts))
	}
	return handles
}

// withDelay holds the first frame for delay, then runs the frames over
// duration. The hold is part of the one animation, so nothing is left behind
// when it ends. The easing goes on each frame: on the whole animation it would
// bend the hold too, and the steps of a stagger would come out uneven.
func withDelay(frames []graphics.Keyframe, delay, duration time.Duration, easing string) []graphics.Keyframe {
	hold := float64(delay) / float64(delay+duration)
	at := func(f graphics.Keyframe, offset string) graphics.Keyframe {
		kf := maps.Clone(f)
		kf["offset"], kf["easing"] = offset, easing
		return kf
	}
	out := []graphics.Keyframe{at(frames[0], "0")}
	for i, f := range frames {
		out = append(out, at(f, strconv.FormatFloat(hold+(1-hold)*float64(i)/float64(len(frames)-1), 'f', 4, 64)))
	}
	return out
}

// belowFold reports whether el starts beneath the visible part of the window.
func belowFold(ctx context.Context, el *h.ElRef) bool {
	return el.BoundingRect().Top >= observers.ViewportSize(ctx)(rx.Untracked()).Height
}
