package widgets

import (
	"context"
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Slide is one slide of a Carousel.
type Slide struct {
	Label kit.Text // names the slide; "n of N" is added for screen readers
	Body  func(context.Context) h.Node
}

// CarouselOpts parameterises Carousel.
type CarouselOpts struct {
	kit.Common
	Label    kit.Text // names the carousel
	Slides   []Slide
	Value    *rx.Signal[int] // the shown slide, counting from 0; nil keeps it inside
	Autoplay bool            // turns slides by itself until paused; never under reduced motion
	Interval time.Duration   // how long each slide stays; --fw-delay-carousel when 0
	NoLoop   bool            // the first slide has no previous and the last no next
	NoDots   bool
	NoArrows bool
	OnChange func(index int)
}

var (
	carouselStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; max-width: 100%; font-size: var(--c-text); color: var(--fw-fg)")
	}}
	carouselView = ds.Lazy{Build: func() css.Sheet {
		// Presence retains the outgoing slide during the fade. Stack both in
		// the same cell so their heights never add up during a change.
		return ds.SX("display: grid; position: relative; min-width: 0; min-height: var(--fw-size-slide); background: var(--fw-surface); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md); overflow: hidden")
	}}
	carouselSlide = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("grid-row: 1; grid-column: 1; min-width: 0; box-sizing: border-box; min-height: var(--fw-size-slide); padding: var(--fw-space-md); overflow-wrap: break-word", ds.FocusRing,
			css.FocusVisible(ds.Decl("outline-offset: calc(-1 * var(--fw-focus-width))")...))
	}}
	carouselBar = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: var(--fw-space-sm)")
	}}
	carouselDots = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs)")
	}}
	carouselDot = ds.Lazy{Build: func() css.Sheet {
		return plainButton("display: grid; place-items: center; flex: none; width: var(--fw-control-icon-sm); height: var(--fw-control-icon-sm); padding: 0; border-radius: var(--fw-radius-full)",
			ds.Attr(`[aria-current="true"]`, "--w-dot-fill: var(--fw-fg); --w-dot-scale: 1"),
			pointerHover("background: var(--fw-subtle-hover)"),
			css.Disabled(css.Background("none")))
	}}
	carouselMark = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("box-sizing: border-box; width: var(--fw-space-md); height: var(--fw-space-md); border: var(--fw-line-default); border-radius: var(--fw-radius-full); background: var(--w-dot-fill, transparent)",
			motion(css.Transform("scale(var(--w-dot-scale, var(--fw-scale-flat)))"), css.Transition("var(--fw-transition-fill), var(--fw-transition-spring)")))
	}}
)

// Carousel shows one slide at a time, with previous and next buttons and a dot
// for each slide. Turning by itself is off by default and under reduced motion;
// when on it pauses while the pointer or focus is inside and always has a
// button that stops it.
func Carousel(ctx context.Context, o CarouselOpts) h.Node {
	if ds.Dev {
		warn("Carousel", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "carousel")
	n := len(o.Slides)
	cur := rx.New(0)
	if o.Value != nil {
		cur = o.Value
	}
	reduced := anim.MotionPreference(ctx)
	playing := rx.New(o.Autoplay && !reduced(rx.Untracked()))
	playDisabled := func(t *rx.Track) bool { return n < 2 || reduced(t) || o.IsDisabled(t) }
	autoplay := func(t *rx.Track) bool { return playing.Get(t) && !playDisabled(t) }
	hovered, inside := rx.New(false), rx.New(false)
	set := func(i int) {
		if n == 0 || o.IsDisabled(rx.Untracked()) {
			return
		}
		i = (i%n + n) % n
		if cur.Peek() == i {
			return
		}
		cur.Set(i)
		if o.OnChange != nil {
			o.OnChange(i)
		}
	}
	step := func(by int) {
		next := cur.Peek() + by
		if o.NoLoop && (next < 0 || next >= n) {
			return
		}
		set(next)
	}
	interval := o.Interval
	if interval <= 0 {
		interval = ds.Duration("--fw-delay-carousel")
	}
	if o.Autoplay {
		rx.Effect(ctx, func(ctx context.Context, t *rx.Track) {
			if !autoplay(t) || hovered.Get(t) || inside.Get(t) {
				return
			}
			cur.Get(t) // a manual change restarts the wait
			rx.After(ctx, interval, func() {
				if o.NoLoop && cur.Peek() == n-1 {
					playing.Set(false)
					return
				}
				step(1)
			})
		})
	}
	locale := i18n.Locale(ctx)
	of := func(t *rx.Track, i int) string {
		locale(t)
		return kit.Msg("wg.slideof", i18n.Str("n", strconv.Itoa(i+1)), i18n.Str("total", strconv.Itoa(n))).Resolve(ctx)
	}
	prev, next := "‹", "›"
	if rtl(ctx) {
		prev, next = next, prev
	}
	atStart := func(t *rx.Track) bool { return o.NoLoop && cur.Get(t) == 0 }
	atEnd := func(t *rx.Track) bool { return o.NoLoop && cur.Get(t) >= n-1 }
	arrow := func(key, icon string, by int, off rx.Getter[bool]) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: func(t *rx.Track) bool { return o.IsDisabled(t) || off(t) }},
			Label: kit.Msg(key), Icon: icon, IconOnly: true, Variant: kit.Secondary, OnClick: func() { step(by) }})
	}

	slides := make([]h.Item, 0, n+1)
	slides = append(slides, carouselView.Sheet(), h.ID(id+"-viewport"), h.OnPointerEnter(func(h.Event) { hovered.Set(true) }), h.OnPointerLeave(func(h.Event) { hovered.Set(false) }),
		h.OnFocusIn(func(h.Event) { inside.Set(true) }), h.OnFocusOut(func(h.Event) { inside.Set(false) }),
		h.BindAttr("aria-live", func(t *rx.Track) string {
			if autoplay(t) && !hovered.Get(t) && !inside.Get(t) {
				return "off"
			}
			return "polite"
		}), h.OnKeyDown(func(e h.Event) {
			if o.IsDisabled(rx.Untracked()) {
				return
			}
			switch e.Key() {
			case "ArrowLeft":
				step(map[bool]int{true: 1, false: -1}[rtl(ctx)])
			case "ArrowRight":
				step(map[bool]int{true: -1, false: 1}[rtl(ctx)])
			default:
				return
			}
			e.PreventDefault()
		}))
	for i, s := range o.Slides {
		i, s := i, s
		shown := func(t *rx.Track) bool { return cur.Get(t) == i }
		slides = append(slides, anim.If(shown, ds.FadeTrans, func(slideCtx context.Context) h.Node {
			attrs := []h.Item{carouselSlide.Sheet(), h.ID(id + "-slide-" + strconv.Itoa(i)), h.Role("group"), kit.Msg("wg.slide").Attr(ctx, "aria-roledescription"), h.TabIndex(0),
				h.BindAttr("aria-label", func(t *rx.Track) string {
					if s.Label.Zero() {
						return of(t, i)
					}
					return s.Label.Getter(ctx)(t) + ", " + of(t, i)
				})}
			return h.Div(append(attrs, content(slideCtx, s.Body))...)
		}))
	}

	controls := []h.Item{carouselBar.Sheet()}
	if !o.NoArrows {
		controls = append(controls, h.Div(rowWrap.Sheet(), arrow("wg.prevslide", prev, -1, atStart), arrow("wg.nextslide", next, 1, atEnd)))
	}
	if o.Autoplay {
		controls = append(controls, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: playDisabled},
			Variant: kit.Ghost, Pressed: autoplay, Icon: "⏯",
			Label: kit.Fn(func(t *rx.Track) string {
				locale(t)
				if autoplay(t) {
					return kit.Msg("wg.pause").Resolve(ctx)
				}
				return kit.Msg("wg.play").Resolve(ctx)
			}), OnClick: func() { playing.Set(!playing.Peek()) }}))
	}
	if !o.NoDots && n > 1 {
		dots := []h.Item{carouselDots.Sheet(), h.Role("group"), kit.Msg("wg.slides").Attr(ctx, "aria-label")}
		for i := range o.Slides {
			i := i
			dots = append(dots, h.Button(carouselDot.Sheet(), h.Type("button"), h.Attr("data-size", "md"), h.Aria("controls", id+"-viewport"),
				h.BindAttr("aria-label", func(t *rx.Track) string { return of(t, i) }),
				h.BindAttr("aria-current", func(t *rx.Track) string { return strconv.FormatBool(cur.Get(t) == i) }),
				h.DisabledIf(o.Disabled), h.Click(func() { set(i) }), h.Span(carouselMark.Sheet(), h.Aria("hidden", "true"))))
		}
		controls = append(controls, h.Div(dots...))
	}
	items := box(ctx, o.Common, id, carouselStyle.Sheet())
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	items = append(items, h.Role("region"), kit.Msg("wg.carousel").Attr(ctx, "aria-roledescription"))
	if !name.Zero() {
		items = append(items, name.Attr(ctx, "aria-label"))
	}
	items = append(items, h.Div(slides...), h.Div(controls...), hint(ctx, o.Common, id))
	return o.Themed(h.Div(items...), true)
}
