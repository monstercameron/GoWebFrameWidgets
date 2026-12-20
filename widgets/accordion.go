package widgets

import (
	"context"
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Marker is the sign that a section opens.
type Marker string

// The markers.
const (
	MarkerPlus    Marker = ""
	MarkerChevron Marker = "chevron"
	MarkerNone    Marker = "none"
)

// Section is one part of an Accordion.
type Section struct {
	Title    kit.Text
	Badge    kit.Text
	Disabled bool
	Body     func(context.Context) h.Node
}

// MarkerSide selects the logical edge that holds an Accordion marker.
type MarkerSide string

// The logical Accordion marker sides.
const (
	// MarkerSideEnd places the marker at the logical end.
	MarkerSideEnd MarkerSide = ""
	// MarkerSideStart places the marker at the logical start.
	MarkerSideStart MarkerSide = "start"
)

// AccordionOpts parameterises Accordion.
type AccordionOpts struct {
	kit.Common
	Sections []Section
	Open     []int // sections open at first
	// Expanded controls the open section indices and takes precedence over Open.
	Expanded *rx.Signal[[]int]
	Multiple bool // several can be open at once
	KeepOne  bool // the last open section cannot be closed
	Flush    bool // no outer border
	Marker   Marker
	// MarkerSide places the marker at the logical start or end; end is the default.
	MarkerSide MarkerSide
	// ContentPadding sets the inset of open section content; nil follows control size.
	ContentPadding *Padding
	HeadingLevel   int // 2 to 6; 3 when unset
	OnChange       func(open []int)
}

var (
	accRoot = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; min-width: 0; max-width: 100%; overflow-wrap: break-word; font-size: var(--c-text); color: var(--fw-fg); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)"),
			css.AttrSel(`[data-flush="true"]`, css.Decls("border: none; border-radius: 0")))
	}}
	accItem = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0"), css.AttrSel(`[data-first="false"]`, css.Decls("border-top: var(--fw-line-subtle)")))
	}}
	accHead   = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("margin: 0; font: inherit")) }}
	accButton = ds.Lazy{Build: func() css.Sheet {
		return plainButton(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); width: 100%; min-height: var(--c-icon); padding: var(--c-pad); font-weight: var(--fw-weight-semibold)"), pointerHover(css.Decls("background: var(--fw-subtle-hover)")))
	}}
	accMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; width: var(--fw-text-lg); text-align: center; color: var(--fw-muted)"),
			motion(css.Transition("var(--fw-transition-transform)")),
			css.AttrSel(`[data-turn="true"]`, css.Decls("transform: rotate(var(--fw-motion-turn))")),
			css.AttrSel(`[data-up="true"]`, css.Decls("transform: rotate(calc(4 * var(--fw-motion-turn)))")))
	}}
	accContent = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("padding: var(--c-pad); color: var(--fw-fg-soft); line-height: var(--fw-leading-normal)"),
			css.AttrSel(`[data-pad="none"]`, css.Decls("padding: 0")),
			css.AttrSel(`[data-pad="sm"]`, css.Decls("padding: var(--fw-space-xs)")),
			css.AttrSel(`[data-pad="md"]`, css.Decls("padding: var(--fw-space-md)")),
			css.AttrSel(`[data-pad="lg"]`, css.Decls("padding: var(--fw-space-lg)")))
	}}
)

// chevron keeps the same glyph in place while its section opens or closes.
func chevron(open rx.Getter[bool]) h.Node {
	return glyph("\u25be", accMark.Sheet(), h.BindAttr("data-up", flag(open)))
}

// Accordion stacks sections that open and close under their headings.
func Accordion(ctx context.Context, o AccordionOpts) h.Node {
	if ds.Dev {
		warn("Accordion", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "acc")
	collapsible := !o.KeepOne
	initial := o.Open
	if o.Expanded != nil {
		initial = o.Expanded.Peek()
	}
	initial = accordionNormalize(initial, len(o.Sections), o.Multiple, o.KeepOne && o.Expanded != nil, func(i int) bool { return o.Sections[i].Disabled || o.IsDisabled(rx.Untracked()) })
	if o.Expanded != nil && !slices.Equal(o.Expanded.Peek(), initial) {
		o.Expanded.Set(initial)
	}
	syncing := false
	acc := a11y.NewAccordion(ctx, len(o.Sections), a11y.AccordionOptions{
		Multiple: o.Multiple, Collapsible: &collapsible, InitialOpen: initial, IDPrefix: id, OnChange: func(open []int) {
			if syncing {
				return
			}
			if o.Expanded != nil {
				o.Expanded.Set(slices.Clone(open))
			}
			if o.OnChange != nil {
				o.OnChange(slices.Clone(open))
			}
		},
		DisabledFn: func(i int, t *rx.Track) bool { return o.Sections[i].Disabled || o.IsDisabled(t) },
	})
	if o.Expanded != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			next := accordionNormalize(o.Expanded.Get(t), len(o.Sections), o.Multiple, o.KeepOne, func(i int) bool { return o.Sections[i].Disabled || o.IsDisabled(t) })
			if !slices.Equal(o.Expanded.Get(rx.Untracked()), next) {
				syncing = true
				o.Expanded.Set(next)
				syncing = false
			}
			for i := range o.Sections {
				isOpen := slices.Contains(next, i)
				if acc.IsExpanded(rx.Untracked(), i) == isOpen {
					continue
				}
				syncing = true
				if isOpen {
					acc.Expand(i)
				} else {
					acc.Collapse(i)
				}
				syncing = false
			}
		})
	}
	items := box(ctx, o.Common, id, accRoot.Sheet())
	if o.Flush {
		items = append(items, h.Attr("data-flush", "true"))
	}
	items = append(items, hint(ctx, o.Common, id))
	for i, s := range o.Sections {
		i, s := i, s
		open := rx.At(acc.IsExpanded, i)
		button := []h.Item{accButton.Sheet(), h.Type("button"), o.SizeAttr(), acc.Trigger(i)}
		if s.Disabled || o.Disabled != nil {
			button = append(button, h.DisabledIf(func(t *rx.Track) bool { return s.Disabled || o.IsDisabled(t) }))
		}
		label := []h.Item{h.Span(grow.Sheet(), s.Title.Node(ctx)), text(ctx, s.Badge, "span", tabBadge.Sheet())}
		marker := []h.Item{}
		switch o.Marker {
		case MarkerPlus:
			marker = append(marker, h.Span(accMark.Sheet(), h.Aria("hidden", "true"), h.BindAttr("data-turn", flag(open)), h.T("+")))
		case MarkerChevron:
			marker = append(marker, chevron(open))
		}
		if o.MarkerSide == MarkerSideStart {
			button = append(button, marker...)
		}
		button = append(button, label...)
		if o.MarkerSide != MarkerSideStart {
			button = append(button, marker...)
		}
		first := "false"
		if i == 0 {
			first = "true"
		}
		items = append(items, h.Div(accItem.Sheet(), h.Attr("data-first", first),
			heading(o.HeadingLevel, accHead.Sheet(), h.Button(button...)),
			h.Div(h.ID(acc.PanelID(i)), h.Role("region"), h.Aria("labelledby", acc.TriggerID(i)),
				reveal(open, o.Common, func(ctx context.Context) h.Node {
					part := []h.Item{accContent.Sheet()}
					if o.ContentPadding != nil {
						part = append(part, h.Attr("data-pad", string(*o.ContentPadding)))
					}
					part = append(part, content(ctx, s.Body))
					return h.Div(part...)
				}))))
	}
	return o.Themed(h.Div(items...), true)
}

func accordionNormalize(open []int, count int, multiple, keepOne bool, disabled func(int) bool) []int {
	seen := make([]bool, count)
	out := make([]int, 0, min(len(open), count))
	for _, i := range open {
		if i < 0 || i >= count || seen[i] || disabled(i) {
			continue
		}
		seen[i] = true
		out = append(out, i)
		if !multiple {
			break
		}
	}
	if keepOne && len(out) == 0 {
		for i := 0; i < count; i++ {
			if !disabled(i) {
				return []int{i}
			}
		}
	}
	return out
}

// reveal expands an intrinsic-height track. A large fixed max-height lets
// short panels snap open and delays the start of their closing animation.
// Only clip during motion, so focus rings and popups can escape an open panel.
func reveal(open rx.Getter[bool], c kit.Common, render func(context.Context) h.Node) h.Node {
	if c.Motion.Preset == kit.MotionNone {
		return h.If(open, render)
	}
	tr := c.Transition(anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-moderate")), anim.WithEasing(ds.Value("--fw-ease"))))
	tr.Enter[0]["gridTemplateRows"] = "0fr"
	tr.Enter[1]["gridTemplateRows"] = "1fr"
	tr.Exit[0]["gridTemplateRows"] = "1fr"
	tr.Exit[1]["gridTemplateRows"] = "0fr"
	return anim.Presence(open, tr, func(ctx context.Context, phase rx.Read[anim.Phase]) h.Node {
		return h.Div(revealGrid.Sheet(),
			h.BindBoolAttr("inert", func(t *rx.Track) bool { return phase.Get(t) == anim.PhaseExiting }),
			h.Div(revealTrack.Sheet(), h.BindAttr("data-clipped", flag(func(t *rx.Track) bool { return phase.Get(t) != anim.PhaseEntered })), render(ctx)))
	})
}

var (
	revealGrid  = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("display: grid; grid-template-rows: 1fr; min-width: 0")) }}
	revealTrack = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; min-height: 0"), css.AttrSel(`[data-clipped="true"]`, css.Decls("overflow: clip")))
	}}
)
