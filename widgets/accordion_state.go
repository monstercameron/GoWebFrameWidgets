package widgets

import (
	"context"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// AccordionRef reveals the sections of a rendered Accordion. Pass its address in
// AccordionOpts.Ref. The zero value is ready to use, and the accordions of one page
// can share it.
type AccordionRef struct {
	accordions []*accordion
	// pending is the section to reveal once an accordion that has it is rendered.
	pending string
}

// Reveal opens the section with the ID, scrolls its heading to the top, clear of a
// sticky bar, and moves the focus to it. It can be called at any time: before the
// accordion is rendered, from the page's builder or its h.OnMount, the section is
// revealed as the page appears. The scroll is smooth, but not on a page that just
// appeared or under reduced motion.
//
// A disabled section is scrolled to and stays closed. Like any change made by code,
// Reveal updates Expanded and ExpandedIDs and does not call OnChange. An empty ID
// does nothing, so an absent query parameter can be passed as it is. In development
// an ID that no section has is reported.
func (r *AccordionRef) Reveal(id string) {
	if r == nil || id == "" {
		return
	}
	r.pending = id
	for _, a := range r.accordions {
		if r.take(a) {
			return
		}
	}
	if len(r.accordions) > 0 {
		r.expire(r.accordions[0].ctx)
	}
}

// attach adds an accordion until its owner is disposed, and reveals the pending
// section if the accordion has it.
func (r *AccordionRef) attach(a *accordion) {
	r.accordions = append(r.accordions, a)
	rx.OnCleanup(a.ctx, func() {
		r.accordions = slices.DeleteFunc(r.accordions, func(b *accordion) bool { return b == a })
	})
	if r.pending != "" && !r.take(a) {
		r.expire(a.ctx)
	}
}

// take reveals the pending section if a has it, and reports whether it did.
func (r *AccordionRef) take(a *accordion) bool {
	i := slices.Index(a.ids, r.pending)
	if i < 0 {
		return false
	}
	r.pending = ""
	a.reveal(i)
	return true
}

// expire gives up on the pending section in the next task. Until then the change
// under way can still render it: another accordion of the page, or the same one
// without its filter.
func (r *AccordionRef) expire(ctx context.Context) {
	id := r.pending
	nextTask(ctx, func() {
		if r.pending != id {
			return
		}
		r.pending = ""
		if ds.Dev {
			ds.Warn("widgets.Accordion: Reveal(" + strconv.Quote(id) + ") found no section with that ID, so nothing is opened.")
		}
	})
}

// accordion is the state of one rendered Accordion.
type accordion struct {
	AccordionOpts
	ctx   context.Context
	model *a11y.Accordion
	ids   []string // of the buttons; a section without its own ID has a generated one
	refs  []*h.ElRef
	// syncing is on while the model follows a signal, which is no change to report,
	// and revealing while code opens a section, which no user did.
	syncing, revealing bool
	fresh              bool   // rendered in this task
	moving             []bool // the sections that are growing or shrinking
	target             int    // the section to scroll to again once they are still, or -1
	smooth             bool   // how to scroll to it
}

func newAccordion(ctx context.Context, o AccordionOpts, id string) *accordion {
	n := len(o.Sections)
	a := &accordion{AccordionOpts: o, ctx: ctx, ids: make([]string, n), refs: make([]*h.ElRef, n), moving: make([]bool, n), target: -1, fresh: true}
	for i, s := range o.Sections {
		a.refs[i] = &h.ElRef{}
		// The first of two sections with one ID keeps it.
		if !slices.Contains(a.ids, s.ID) {
			a.ids[i] = s.ID
		}
	}
	collapsible := !o.KeepOne
	initial := a.wanted(rx.Untracked())
	a.model = a11y.NewAccordion(ctx, n, a11y.AccordionOptions{
		Multiple: o.Multiple, Collapsible: &collapsible, InitialOpen: initial, IDPrefix: id, OnChange: a.changed, DisabledFn: a.disabled,
	})
	for i, key := range a.ids {
		if key == "" {
			a.ids[i] = a.model.TriggerID(i)
		}
	}
	if a.controlled() {
		rx.WatchSync(ctx, a.follow)
	}
	nextTask(ctx, func() { a.fresh = false })
	if o.Ref != nil {
		o.Ref.attach(a)
	}
	return a
}

func (a *accordion) controlled() bool { return a.Expanded != nil || a.ExpandedIDs != nil }

func (a *accordion) disabled(i int, t *rx.Track) bool {
	return a.Sections[i].Disabled || a.IsDisabled(t)
}

// wanted is the sections that the options ask to be open, without those that
// cannot be.
func (a *accordion) wanted(t *rx.Track) []int {
	open := a.Open
	switch {
	case a.ExpandedIDs != nil:
		open = nil
		for _, id := range a.ExpandedIDs.Get(t) {
			if i := slices.Index(a.ids, id); i >= 0 && id != "" {
				open = append(open, i)
			}
		}
	case a.Expanded != nil:
		open = a.Expanded.Get(t)
	}
	return accordionNormalize(open, len(a.Sections), a.Multiple, a.KeepOne && a.controlled(), func(i int) bool { return a.disabled(i, t) })
}

// follow makes the model and the signal agree with what the signal asks for.
func (a *accordion) follow(t *rx.Track) {
	next := a.wanted(t)
	// Writing the signal runs follow again inside this one.
	was := a.syncing
	a.syncing = true
	defer func() { a.syncing = was }()
	a.store(next)
	// Open first: with KeepOne the model refuses to close the last open section.
	for _, i := range next {
		a.model.Expand(i)
	}
	for i := range a.Sections {
		if !slices.Contains(next, i) {
			a.model.Collapse(i)
		}
	}
}

// changed takes the open sections from the model.
func (a *accordion) changed(open []int) {
	if a.syncing {
		return
	}
	a.store(open)
	if a.revealing {
		return
	}
	if a.OnChange != nil {
		a.OnChange(slices.Clone(open))
	}
	if a.OnChangeIDs != nil {
		if a.ExpandedIDs != nil {
			a.OnChangeIDs(slices.Clone(a.ExpandedIDs.Peek()))
		} else {
			a.OnChangeIDs(accordionIDs(nil, a.ids, open, a.Multiple))
		}
	}
}

// store writes the open sections to the signal that controls them.
func (a *accordion) store(open []int) {
	switch {
	case a.ExpandedIDs != nil:
		if ids := accordionIDs(a.ExpandedIDs.Peek(), a.ids, open, a.Multiple); !slices.Equal(ids, a.ExpandedIDs.Peek()) {
			a.ExpandedIDs.Set(ids)
		}
	case a.Expanded != nil:
		if !slices.Equal(open, a.Expanded.Peek()) {
			a.Expanded.Set(slices.Clone(open))
		}
	}
}

// panelID is the element ID of the content of section i.
func (a *accordion) panelID(i int) string {
	if a.ids[i] == a.model.TriggerID(i) {
		return a.model.PanelID(i)
	}
	return a.ids[i] + "-panel"
}

// trigger makes a button open and close section i. It is a11y.Accordion.Trigger
// with an element ID of our own, which that one cannot take (FW-057).
func (a *accordion) trigger(i int) h.Item {
	enabled := func() bool { return !a.disabled(i, rx.Untracked()) }
	return h.Group(
		h.ID(a.ids[i]),
		h.Ref(a.refs[i]),
		h.BindAttr("aria-expanded", flag(rx.At(a.model.IsExpanded, i))),
		h.Aria("controls", a.panelID(i)),
		h.BindAttr("aria-disabled", flag(func(t *rx.Track) bool { return a.disabled(i, t) })),
		h.Click(func() {
			if enabled() {
				a.model.Toggle(i)
			}
		}),
		h.OnKeyDown(func(e h.Event) {
			if e.DefaultPrevented() || e.CtrlKey() || e.MetaKey() || e.AltKey() || !a.model.HandleKeyDown(i, e.Key()) {
				return
			}
			e.PreventDefault()
			if at := a.model.FocusedIndex(rx.Untracked()); at >= 0 && at != i {
				a.refs[at].Focus()
			}
		}))
}

// reveal opens section i, and in the next task scrolls to its button and focuses
// it. By then the router has moved the scroll and the focus to the top of a page
// that has just been opened.
func (a *accordion) reveal(i int) {
	a.target = -1
	a.revealing = true
	a.model.Expand(i)
	a.revealing = false
	smooth := !a.fresh && a.Motion.Preset != kit.MotionNone && !anim.MotionPreference(a.ctx)(rx.Untracked())
	nextTask(a.ctx, func() {
		scrollToMark(a.refs[i], smooth)
		if slices.Contains(a.moving, true) {
			a.target, a.smooth = i, smooth
		}
	})
}

// setMoving records whether section i is growing or shrinking. When the last one is
// still, the revealed section is scrolled to once more: a section that closed above
// it has moved it, and the page may only now be long enough.
func (a *accordion) setMoving(i int, moving bool) {
	a.moving[i] = moving
	if a.target < 0 || slices.Contains(a.moving, true) {
		return
	}
	target, behavior := a.refs[a.target], "instant"
	if a.smooth {
		behavior = "smooth"
	}
	a.target = -1
	nextTask(a.ctx, func() { target.ScrollIntoView(h.ScrollOpts{Behavior: behavior, Block: "start"}) })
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

// accordionIDs is the open sections by ID: first those of prev that are open still,
// in its order, then the others. An ID of prev that no section has is kept, unless
// only one section can be open and another one is.
func accordionIDs(prev, ids []string, open []int, multiple bool) []string {
	out := make([]string, 0, len(prev)+len(open))
	for _, id := range prev {
		i := slices.Index(ids, id)
		keep := slices.Contains(open, i)
		if i < 0 {
			keep = multiple || len(open) == 0
		}
		if keep && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	for _, i := range open {
		if !slices.Contains(out, ids[i]) {
			out = append(out, ids[i])
		}
	}
	return out
}
