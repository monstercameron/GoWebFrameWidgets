package kit

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// Orientation controls the primary direction used by grouped controls.
type Orientation uint8

const (
	// Horizontal is the zero-value orientation.
	Horizontal Orientation = iota
	// Vertical stacks choices and maps arrow navigation to up and down.
	Vertical
)

func rovingItems(opts []Option, orientation Orientation, rightToLeft bool, refs []*h.ElRef, focus *rx.Signal[int], focused *rx.Signal[string], index int) []h.Item {
	return []h.Item{
		h.Ref(refs[index]),
		h.BindAttr("tabindex", func(t *rx.Track) string {
			active := focus.Get(t)
			if active < 0 {
				active = firstEnabled(opts)
			}
			if active == index && !opts[index].Disabled {
				return "0"
			}
			return "-1"
		}),
		h.OnKeyDown(func(e h.Event) {
			if e.AltKey() || e.CtrlKey() || e.MetaKey() {
				return
			}
			next, prev := "ArrowRight", "ArrowLeft"
			if orientation == Vertical {
				next, prev = "ArrowDown", "ArrowUp"
			} else if rightToLeft {
				next, prev = prev, next
			}
			target := -1
			switch e.Key() {
			case next:
				target = nextEnabled(opts, index, 1)
			case prev:
				target = nextEnabled(opts, index, -1)
			case "Home":
				target = firstEnabled(opts)
			case "End":
				target = lastEnabled(opts)
			default:
				return
			}
			if target < 0 {
				return
			}
			e.PreventDefault()
			focus.Set(target)
			focused.Set(opts[target].Value)
			refs[target].Focus()
		}),
	}
}

func focusedOption(opts []Option, value string) int {
	if value == "" {
		return -1
	}
	for i, option := range opts {
		if option.Value == value && !option.Disabled {
			return i
		}
	}
	return -1
}

func nextEnabled(opts []Option, start, step int) int {
	for distance := 1; distance <= len(opts); distance++ {
		i := (start + step*distance) % len(opts)
		if i < 0 {
			i += len(opts)
		}
		if !opts[i].Disabled {
			return i
		}
	}
	return -1
}

func firstEnabled(opts []Option) int { return enabledFrom(opts, -1, 1) }
func lastEnabled(opts []Option) int  { return enabledFrom(opts, len(opts), -1) }
func selectedOption(opts []Option, value string) int {
	for i, option := range opts {
		if option.Value == value && !option.Disabled {
			return i
		}
	}
	return firstEnabled(opts)
}
func enabledFrom(opts []Option, start, step int) int {
	for i := start + step; i >= 0 && i < len(opts); i += step {
		if !opts[i].Disabled {
			return i
		}
	}
	return -1
}

func orientationName(o Orientation) string {
	if o == Vertical {
		return "vertical"
	}
	return "horizontal"
}

func optionContent(ctx context.Context, opt Option) h.Node {
	if opt.Leading == nil {
		return h.Span(cText.Sheet(), opt.Label.Node(ctx))
	}
	return h.Span(css.Style(css.Decls("display: inline-flex; align-items: center; gap: var(--fw-space-xs)")), h.Span(h.Aria("hidden", "true"), opt.Leading(ctx)), h.Span(cText.Sheet(), opt.Label.Node(ctx)))
}

// segmentedSheets returns the sheets of a group and of its buttons.
func segmentedSheets(wrap, joined bool) (group, button css.Sheet) {
	switch {
	case wrap && joined:
		return cJoined.Sheet(), cJoinedBtn.Sheet()
	case wrap:
		return cChips.Sheet(), cChipBtn.Sheet()
	}
	return cGroup.Sheet(), cGroupBtn.Sheet()
}

func segmentedToggleLayout(o Orientation, wrap, equal bool) h.Item {
	if o == Vertical {
		decl := "display: flex; flex-direction: column; overflow-x: visible; overflow-y: auto"
		if equal {
			decl += "; align-items: stretch"
		}
		return css.Style(css.Decls(decl))
	}
	if !equal {
		return nil
	}
	if wrap {
		return css.Style(css.Decls("display: grid; grid-template-columns: repeat(auto-fit, minmax(0, 1fr))"))
	}
	return css.Style(css.Decls("display: grid; grid-auto-flow: column; grid-auto-columns: 1fr"))
}
