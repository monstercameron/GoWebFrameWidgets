package widgets

import (
	"context"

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
	// ID names the section for links, AccordionOpts.ExpandedIDs and
	// AccordionRef.Reveal. It is the element ID of the section's button, so
	// "#<ID>" scrolls to it, and "<ID>-panel" is that of its content. It must be
	// unique on the page and stay with the section when the list is filtered. Empty
	// gives the button a generated ID that follows the section's position.
	ID       string
	Title    kit.Text
	Badge    kit.Text
	Disabled bool
	Body     func(context.Context) h.Node
	// Attrs are extra items of the section's button, such as an h.Ref or a listener.
	// Set the element ID with ID, not here.
	Attrs []h.Item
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
	// ExpandedIDs controls the open sections by Section.ID and takes precedence over
	// Expanded and Open. An ID that no section has stays in the signal, so a section
	// that a filter takes out of Sections is open again when it comes back. With one
	// section open at a time, opening another drops such an ID. Make the signal with
	// kit.NewList.
	ExpandedIDs *rx.Signal[[]string]
	Multiple    bool // several can be open at once
	KeepOne     bool // the last open section cannot be closed
	Flush       bool // no outer border
	Marker      Marker
	// MarkerSide places the marker at the logical start or end; end is the default.
	MarkerSide MarkerSide
	// ContentPadding sets the inset of open section content; nil follows control size.
	ContentPadding *Padding
	HeadingLevel   int // 2 to 6; 3 when unset
	// OnChange reports the open section indices after the user opened or closed one.
	OnChange func(open []int)
	// OnChangeIDs reports the same change by Section.ID. With ExpandedIDs it is the
	// signal's new value.
	OnChangeIDs func(open []string)
	// Ref reveals a section from code. Several accordions of a page can share one.
	Ref *AccordionRef
}

// accPad is the inset of a heading and its content. The sides give way in a narrow
// place, so that large letters have the room.
const accPad = "padding: var(--c-pad); padding-inline: min(var(--c-px), var(--fw-pad-narrow))"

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
		return plainButton(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); width: 100%; min-height: var(--c-icon); "+accPad+"; font-weight: var(--fw-weight-semibold)"), pointerHover(css.Decls("background: var(--fw-subtle-hover)")),
			// A link, Reveal and the arrow keys bring the button clear of a sticky bar.
			css.Decls("scroll-margin-top: calc(var(--w-bar-margin, var(--fw-size-bar)) + var(--fw-space-sm))"),
			css.Media(belowSplit(), css.Decls("scroll-margin-top: calc(var(--w-bar-margin, var(--fw-size-bar-wrapped)) + var(--fw-space-sm))")))
	}}
	// The badge goes below the title when both do not fit beside the marker.
	accLabel = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex: 1; flex-wrap: wrap; align-items: center; gap: var(--fw-space-2xs) var(--fw-space-sm); min-width: 0"))
	}}
	// A closed chevron points along the text and an open one down, as the marker of
	// a kit.Disclosure does.
	accMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; width: var(--fw-text-lg); text-align: center; color: var(--fw-muted)"),
			motion(css.Transition("var(--fw-transition-transform)")),
			css.AttrSel(`[data-turn="true"]`, css.Decls("transform: rotate(var(--fw-motion-turn))")),
			css.AttrSel(`[data-up="false"]`, css.Decls("transform: rotate(calc(-2 * var(--w-dir, 1) * var(--fw-motion-turn)))")))
	}}
	accContent = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls(accPad+"; color: var(--fw-fg-soft); line-height: var(--fw-leading-normal)"),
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

// Accordion stacks sections that open and close under their headings. Give each
// Section an ID to link to it, to control it with ExpandedIDs and to bring the
// reader to it with an AccordionRef.
func Accordion(ctx context.Context, o AccordionOpts) h.Node {
	if ds.Dev {
		warn("Accordion", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "acc")
	a := newAccordion(ctx, o, id)
	items := box(ctx, o.Common, id, accRoot.Sheet())
	if o.Flush {
		items = append(items, h.Attr("data-flush", "true"))
	}
	items = append(items, hint(ctx, o.Common, id))
	for i, s := range o.Sections {
		i, s := i, s
		open := rx.At(a.model.IsExpanded, i)
		button := []h.Item{accButton.Sheet(), h.Type("button"), o.SizeAttr(), a.trigger(i)}
		if s.Disabled || o.Disabled != nil {
			button = append(button, h.DisabledIf(func(t *rx.Track) bool { return s.Disabled || o.IsDisabled(t) }))
		}
		button = append(button, s.Attrs...)
		label := h.Span(accLabel.Sheet(), h.Span(words.Sheet(), s.Title.Node(ctx)), text(ctx, s.Badge, "span", tabBadge.Sheet()))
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
		button = append(button, label)
		if o.MarkerSide != MarkerSideStart {
			button = append(button, marker...)
		}
		first := "false"
		if i == 0 {
			first = "true"
		}
		items = append(items, h.Div(accItem.Sheet(), h.Attr("data-first", first),
			heading(o.HeadingLevel, accHead.Sheet(), h.Button(button...)),
			h.Div(h.ID(a.panelID(i)), h.Role("region"), h.Aria("labelledby", a.ids[i]),
				revealWatched(open, o.Common, func(moving bool) { a.setMoving(i, moving) }, func(ctx context.Context) h.Node {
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

// reveal expands an intrinsic-height track. A large fixed max-height lets
// short panels snap open and delays the start of their closing animation.
// Only clip during motion, so focus rings and popups can escape an open panel.
func reveal(open rx.Getter[bool], c kit.Common, render func(context.Context) h.Node) h.Node {
	return revealWatched(open, c, nil, render)
}

// revealWatched is reveal that reports, when moving is not nil, that the track
// starts to grow or shrink and that it is still again or gone.
func revealWatched(open rx.Getter[bool], c kit.Common, moving func(bool), render func(context.Context) h.Node) h.Node {
	if c.Motion.Preset == kit.MotionNone {
		return h.If(open, render)
	}
	tr := c.Transition(anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-moderate")), anim.WithEasing(ds.Value("--fw-ease"))))
	tr.Enter[0]["gridTemplateRows"] = "0fr"
	tr.Enter[1]["gridTemplateRows"] = "1fr"
	tr.Exit[0]["gridTemplateRows"] = "1fr"
	tr.Exit[1]["gridTemplateRows"] = "0fr"
	return anim.Presence(open, tr, func(ctx context.Context, phase rx.Read[anim.Phase]) h.Node {
		if moving != nil {
			rx.WatchSync(ctx, func(t *rx.Track) { moving(phase.Get(t) != anim.PhaseEntered) })
			rx.OnCleanup(ctx, func() { moving(false) })
		}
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
