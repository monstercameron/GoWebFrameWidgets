package kit

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// RatingOpts parameterises Rating.
type RatingOpts struct {
	Common
	Label              Text
	Value              *rx.Signal[int]                                        // 0 means no rating yet
	Fractional         *rx.Signal[float64]                                    // when set, enables fractional values and takes precedence over Value
	Step               float64                                                // fractional increment; 0 defaults to 0.5 when Fractional is set
	Symbol             RatingSymbol                                           // RatingStars (default), RatingHearts or RatingCircles
	RenderSymbol       func(index int, active bool) h.Node                    // optional custom visual; accessible labels remain text
	ValueLabel         func(ctx context.Context, value float64, max int) Text // localized accessible name for each choice
	Max                int                                                    // number of stars; 0 means 5
	ReadOnly           rx.Getter[bool]                                        // shows the rating without letting it change
	Clearable          bool                                                   // choosing the current rating again, or Delete, goes back to none
	Required           bool
	Invalid            rx.Getter[bool]
	Error              Text
	OnChange           func(int)     // the user chose a rating; 0 when cleared
	OnInput            func(float64) // a rating value was selected
	OnFractionalChange func(float64) // called for fractional selections when Fractional is set
}

// RatingSymbol selects a built-in visual scale for Rating.
type RatingSymbol uint8

const (
	// RatingStars uses the traditional star glyphs.
	RatingStars RatingSymbol = iota
	// RatingHearts uses heart glyphs.
	RatingHearts
	// RatingCircles uses filled and empty circles.
	RatingCircles
)

// Rating renders a row of stars as a radio group: Tab reaches the chosen star,
// the arrow keys move and choose, Home and End jump to the ends. Each star is
// named "3 of 5", so the choice is spoken in the active language.
func Rating(ctx context.Context, o RatingOpts) h.Node {
	if ds.Dev {
		warn("Rating", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New(0)
	}
	if o.Fractional != nil {
		return fractionalRating(ctx, o)
	}
	n := o.Max
	if n <= 0 {
		n = 5
	}
	id := o.ElementID(ctx, "rt")
	labelID := id + "-label"
	locked := func(t *rx.Track) bool { return orFalse(o.Disabled, t) || orFalse(o.ReadOnly, t) }
	hover := rx.New(0)
	refs := make([]h.ElRef, n)
	rightward := !rtl(ctx)

	set := func(v int) {
		if v < 0 || v > n || o.Value.Peek() == v {
			return
		}
		o.Value.Set(v)
		emit(o.OnInput, float64(v))
		emit(o.OnChange, v)
	}
	// Choosing the star that is already chosen clears it, when that is allowed.
	choose := func(v int) {
		if locked(rx.Untracked()) {
			return
		}
		if v == o.Value.Peek() && o.Clearable {
			v = 0
		}
		set(v)
	}
	move := func(from, to int) {
		if to < 1 || to > n {
			return
		}
		set(to)
		refs[to-1].Focus()
	}
	max := strconv.Itoa(n)

	stars := []h.Item{cStars.Sheet(), h.Role("radiogroup"), h.Aria("labelledby", labelID), h.BindAttr("aria-readonly", boolStr(func(t *rx.Track) bool { return orFalse(o.ReadOnly, t) })),
		h.OnPointerLeave(func(h.Event) { hover.Set(0) })}
	if !o.AriaLabel.Zero() {
		stars = append(stars, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	if o.Required {
		stars = append(stars, h.Aria("required", "true"))
	}
	if o.Invalid != nil {
		stars = append(stars, h.BindAttr("aria-invalid", boolStr(o.Invalid)))
	}
	stars = append(stars, describedBy(id, o.Common, o.Invalid != nil && !o.Error.Zero()))
	for i := 1; i <= n; i++ {
		i := i
		lit := func(t *rx.Track) bool {
			if v := hover.Get(t); v > 0 && !locked(t) {
				return i <= v
			}
			return i <= o.Value.Get(t)
		}
		name := Msg("kit.rating.value", i18n.Int("value", i), i18n.Str("max", max))
		star := []h.Item{cStar.Sheet(), h.ID(id + "-" + strconv.Itoa(i)), h.Type("button"), h.Role("radio"), o.SizeAttr(), h.Ref(&refs[i-1]), name.Attr(ctx, "aria-label"),
			h.BindAttr("aria-checked", func(t *rx.Track) string { return cbState(o.Value.Get(t) == i) }),
			// Only one star is in the tab order: the chosen one, or the first.
			h.BindAttr("tabindex", func(t *rx.Track) string {
				if v := o.Value.Get(t); v == i || (v == 0 && i == 1) {
					return "0"
				}
				return "-1"
			}),
			h.BindAttr("data-on", func(t *rx.Track) string { return cbState(lit(t)) }),
			h.Click(func() { choose(i) }),
			h.OnMouseEnter(func(h.Event) { hover.Set(i) }),
			h.OnKeyDown(func(e h.Event) {
				if locked(rx.Untracked()) || e.CtrlKey() || e.MetaKey() || e.AltKey() {
					return
				}
				next, prev := i+1, i-1
				if !rightward {
					// Along the row the arrows follow the reading direction.
					next, prev = prev, next
				}
				switch e.Key() {
				case "ArrowRight":
					move(i, next)
				case "ArrowLeft":
					move(i, prev)
				case "ArrowDown":
					move(i, i+1)
				case "ArrowUp":
					move(i, i-1)
				case "Home":
					move(i, 1)
				case "End":
					move(i, n)
				case "Delete", "Backspace":
					if !o.Clearable {
						return
					}
					set(0)
				default:
					return
				}
				e.PreventDefault()
			}),
		}
		glyphItems := []h.Item{cStarGlyph.Sheet(), h.Aria("hidden", "true"), h.Text(func(t *rx.Track) string {
			if lit(t) {
				return "\u2605"
			}
			return "\u2606"
		})}
		if n <= 12 {
			glyphItems = append(glyphItems, feedback.Change(o.Common, func(t *rx.Track) bool { return o.Value.Get(t) >= i }, "scale"))
		}
		star = append(star, h.Span(glyphItems...))
		star = append(star, o.disabledItems()...)
		stars = append(stars, h.Button(star...))
	}
	label := []h.Item{cLabel.Sheet(), h.ID(labelID), o.Label.Node(ctx)}
	if o.Required {
		label = append(label, h.Span(cReq.Sheet(), h.Aria("hidden", "true"), h.T(" *")), h.Span(ds.SrOnly, Msg("kit.required").Node(ctx)))
	}
	row := []h.Item{cStarRow.Sheet(), h.Div(stars...)}
	if o.Clearable {
		row = append(row, h.Button(cStarClear.Sheet(), h.Type("button"), h.ID(id+"-clear"), o.SizeAttr(), Msg("kit.rating.clear").Attr(ctx, "aria-label"),
			h.Click(func() { set(0) }),
			h.BindBoolAttr("hidden", func(t *rx.Track) bool { return o.Value.Get(t) == 0 || locked(t) }),
			h.T("\u00d7")))
	}
	return o.Themed(h.Div(append([]h.Item{cField.Sheet(), h.Span(label...), h.Div(row...), descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error, o.Common)}, o.MotionItems()...)...), false)
}

var (
	cStarRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-xs); min-width: 0"))
	}}
	cStars = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("display: inline-flex; flex-wrap: wrap; min-width: 0")) }}
	cStar  = ds.Lazy{Build: func() css.Sheet {
		return touchSheet(css.Decls(ownSize+"min-width: var(--c-icon); min-height: var(--c-icon); display: inline-grid; place-items: center; padding: 0; font: inherit; font-size: var(--fw-text-xl); line-height: var(--fw-leading-none); color: var(--fw-border-strong); background: none; border: none; border-radius: var(--fw-radius-sm); cursor: pointer"),
			motion(css.Transition("var(--fw-transition-fill)")),
			css.AttrSel(`[data-on="true"]`, css.Decls("color: var(--fw-fg); --c-star-scale: var(--fw-scale-pop)")),
			css.AttrSel(`[data-size="lg"]`, css.Decls("font-size: var(--fw-text-2xl)")),
			css.AttrSel(`[data-size="sm"]`, css.Decls("font-size: var(--fw-text-lg)")),
			ds.FocusRing, css.Disabled(css.Decls(ctlDisabled+"; --c-star-scale: 1")))
	}}
	// Only the glyph grows. The hit target and keyboard ring stay fixed.
	cStarGlyph = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0"), motion(css.Transition("var(--fw-transition-spring)"), css.Transform("scale(var(--c-star-scale, 1))")))
	}}
	cStarClear = ds.Lazy{Build: func() css.Sheet {
		return touchSheet(css.Decls(ownSize+"min-width: var(--c-icon); display: inline-grid; place-items: center; padding: 0; font: inherit; font-size: var(--fw-text-xl); color: var(--fw-muted); background: none; border: none; border-radius: var(--fw-radius-sm); cursor: pointer"),
			pointerHover(css.Decls("color: var(--fw-fg); background: var(--fw-subtle-hover)")), ds.FocusRing, pressFeedback())
	}}
)
