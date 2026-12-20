package kit

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

func fractionalRating(ctx context.Context, o RatingOpts) h.Node {
	n := o.Max
	if n <= 0 {
		n = 5
	}
	step := o.Step
	if step <= 0 || step > 1 {
		step = 0.5
	}
	count := int(float64(n)/step + 0.000001)
	id := o.ElementID(ctx, "rt")
	labelID := id + "-label"
	locked := func(t *rx.Track) bool { return orFalse(o.Disabled, t) || orFalse(o.ReadOnly, t) }
	refs := make([]h.ElRef, count)
	current := func(t *rx.Track) float64 { return o.Fractional.Get(t) }
	set := func(v float64) {
		if locked(rx.Untracked()) || o.Fractional.Peek() == v {
			return
		}
		o.Fractional.Set(v)
		emit(o.OnInput, v)
		if o.OnFractionalChange != nil {
			o.OnFractionalChange(v)
		}
	}
	group := []h.Item{cStars.Sheet(), h.Role("radiogroup"), h.Aria("labelledby", labelID)}
	if !o.AriaLabel.Zero() {
		group = append(group, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	for i := 1; i <= count; i++ {
		i := i
		v := float64(i) * step
		text := strconv.FormatFloat(v, 'f', -1, 64) + " of " + strconv.Itoa(n)
		name := Lit(text)
		if o.ValueLabel != nil {
			name = o.ValueLabel(ctx, v, n)
		}
		glyph := "☆"
		if o.Symbol == RatingHearts {
			glyph = "♡"
		}
		if o.Symbol == RatingCircles {
			glyph = "○"
		}
		if current(rx.Untracked()) >= v {
			glyph = "★"
			if o.Symbol == RatingHearts {
				glyph = "♥"
			}
			if o.Symbol == RatingCircles {
				glyph = "●"
			}
		}
		var content h.Item = h.T(glyph)
		if o.RenderSymbol != nil {
			content = o.RenderSymbol(i, current(rx.Untracked()) >= v)
		}
		if count <= 12 {
			content = h.Span(content, feedback.Change(o.Common, func(t *rx.Track) bool { return current(t) >= v }, "scale"))
		}
		button := []h.Item{cStar.Sheet(), h.ID(id + "-" + strconv.Itoa(i)), h.Type("button"), h.Role("radio"), o.SizeAttr(), h.Ref(&refs[i-1]), name.Attr(ctx, "aria-label"),
			h.BindAttr("aria-checked", func(t *rx.Track) string { return cbState(current(t) == v) }),
			h.BindAttr("tabindex", func(t *rx.Track) string {
				if current(t) == v || (current(t) == 0 && i == 1) {
					return "0"
				}
				return "-1"
			}),
			h.BindAttr("data-on", func(t *rx.Track) string { return cbState(current(t) >= v) }),
			h.Click(func() { set(v) }),
			h.OnKeyDown(func(e h.Event) {
				if locked(rx.Untracked()) {
					return
				}
				next := i + 1
				if !rtl(ctx) && e.Key() == "ArrowRight" || rtl(ctx) && e.Key() == "ArrowLeft" {
					next = i + 1
				}
				switch e.Key() {
				case "ArrowRight", "ArrowLeft", "ArrowUp":
					if next <= count {
						set(float64(next) * step)
						refs[next-1].Focus()
					}
				case "ArrowDown":
					if i > 1 {
						set(float64(i-1) * step)
						refs[i-2].Focus()
					}
				case "Home":
					set(step)
					refs[0].Focus()
				case "End":
					set(float64(count) * step)
					refs[count-1].Focus()
				default:
					return
				}
				e.PreventDefault()
			}), content}
		button = append(button, o.disabledItems()...)
		group = append(group, h.Button(button...))
	}
	label := h.Span(cLabel.Sheet(), h.ID(labelID), o.Label.Node(ctx))
	return o.Themed(h.Div(append([]h.Item{cField.Sheet(), label, h.Div(group...), descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error, o.Common)}, o.MotionItems()...)...), false)
}
