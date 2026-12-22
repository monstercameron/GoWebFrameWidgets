package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// stepGate is the framework's stepper with completion that can come from
// outside, through Step.Done, and the linear order that follows from it.
type stepGate struct {
	*a11y.Stepper
	steps  []Step
	linear bool
}

// done reports whether step i counts as completed.
func (g stepGate) done(t *rx.Track, i int) bool {
	if done := g.steps[i].Done; done != nil {
		return done(t)
	}
	return g.IsCompleted(t, i)
}

// blocker is the first step that has to be completed before step i opens, or -1.
func (g stepGate) blocker(t *rx.Track, i int) int {
	if !g.linear {
		return -1
	}
	for j := range min(i, len(g.steps)) {
		if !g.steps[j].Optional && !g.done(t, j) {
			return j
		}
	}
	return -1
}

// trigger is a11y.Stepper.Step with the gate's order and completion. The open
// step is never marked disabled, even when an earlier one is not done. opened
// runs after a press that leaves step i open.
func (g stepGate) trigger(i int, opened func()) h.Item {
	return h.Items(h.ID(g.StepID(i)), h.Aria("controls", g.PanelID(i)),
		h.BindAttr("aria-current", func(t *rx.Track) string {
			if g.ActiveIndex(t) == i {
				return "step"
			}
			return ""
		}),
		h.BindAttr("aria-disabled", func(t *rx.Track) string {
			if g.ActiveIndex(t) != i && g.blocker(t, i) >= 0 {
				return "true"
			}
			return ""
		}),
		h.BindAttr("data-fw-step-completed", func(t *rx.Track) string {
			if g.done(t, i) {
				return "true"
			}
			return ""
		}),
		h.Click(func() {
			if g.ActiveIndexSignal().Peek() != i && g.blocker(rx.Untracked(), i) >= 0 {
				return
			}
			g.GoTo(i)
			opened()
		}))
}

var (
	// The size container is only this box: as a container, a box around the
	// panels would misplace fixed popups opened inside them.
	stepHead = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0"),
			css.AttrSel(`[data-compact="narrow"]`, css.Decls("container-type: inline-size")))
	}}
	stepLineButton = ds.Lazy{Build: func() css.Sheet {
		return plainButton(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); width: 100%; min-width: 0; min-height: var(--c-icon); padding: var(--fw-space-2xs) var(--fw-space-sm); border: var(--fw-line-default); border-radius: var(--fw-radius-sm)"),
			pointerHover(css.Decls("background: var(--fw-subtle-hover)")),
			css.Container(atLeast("--fw-bp-sm"), css.AttrSel(`[data-compact="narrow"]`, css.Decls("display: none"))))
	}}
)

// stepLine is the compact form of a Stepper: a button that names the open step
// and opens the list. The list stays the one list of steps, so the open step
// keeps aria-current and completed steps stay named so. Without open it is off
// and adds nothing.
type stepLine struct {
	o     StepperOpts
	id    string
	steps stepGate
	open  *rx.Signal[bool]
	ref   *h.ElRef
}

func newStepLine(ctx context.Context, o StepperOpts, id string, steps stepGate) stepLine {
	if len(o.Steps) == 0 || o.Compact != StepperCompactNarrow && o.Compact != StepperCompactAlways {
		return stepLine{steps: steps}
	}
	l := stepLine{o: o, id: id, steps: steps, open: rx.New(false), ref: &h.ElRef{}}
	// The list has done its job once another step is open, however it opened.
	rx.WatchSync(ctx, func(t *rx.Track) {
		steps.ActiveIndex(t)
		l.open.Set(false)
	})
	return l
}

// list is what the list of steps carries.
func (l stepLine) list() []h.Item {
	if l.open == nil {
		return nil
	}
	return []h.Item{h.ID(l.id + "-list"), h.Attr("data-compact", string(l.o.Compact)), h.BindAttr("data-open", flag(l.open.Get))}
}

// nameID is the element that names the panel of step i: its button, or, where the
// list can be hidden, the text in the button. A hidden element gives its whole
// content to the name, the decorative number included.
func (l stepLine) nameID(i int) string {
	if l.open == nil {
		return l.steps.StepID(i)
	}
	return l.steps.StepID(i) + "-text"
}

// name is what the text of step i carries.
func (l stepLine) name(i int) h.Item {
	if l.open == nil {
		return h.Items()
	}
	return h.ID(l.nameID(i))
}

// picked closes the list. The focus was in it, so it goes to the button, which
// now names the step picked. In a wide container the button is not displayed
// and the focus stays where it is.
func (l stepLine) picked() {
	if l.open == nil {
		return
	}
	l.open.Set(false)
	l.ref.Focus()
}

// wrap puts the button before the list.
func (l stepLine) wrap(ctx context.Context, list h.Node) h.Node {
	if l.open == nil {
		return list
	}
	compact := h.Attr("data-compact", string(l.o.Compact))
	total := i18n.Int("total", len(l.o.Steps))
	titles := make([]rx.Getter[string], len(l.o.Steps))
	for i, s := range l.o.Steps {
		titles[i] = s.Title.Getter(ctx)
	}
	now := func(t *rx.Track) string {
		i := l.steps.ActiveIndex(t)
		if i < 0 || i >= len(titles) {
			return ""
		}
		return kit.Msg("wg.stepof", i18n.Int("n", i+1), total, i18n.Str("title", titles[i](t))).Getter(ctx)(t)
	}
	count := func(t *rx.Track) string {
		n := 0
		for i := range l.steps.steps {
			if l.steps.done(t, i) {
				n++
			}
		}
		return kit.Msg("wg.stepsdone", i18n.Int("n", n), total).Getter(ctx)(t)
	}
	// Disabled leaves the button alone: it only shows which steps are done, as
	// the list does, and the steps in the list are locked.
	button := h.Button(stepLineButton.Sheet(), compact, h.Type("button"), l.o.SizeAttr(), h.ID(l.id+"-line"), h.Ref(l.ref),
		h.Aria("controls", l.id+"-list"), h.BindAttr("aria-expanded", flag(l.open.Get)),
		h.Click(func() { l.open.Set(!l.open.Peek()) }),
		h.Span(grow.Sheet(), h.Span(stepTitle.Sheet(), h.Text(now)), h.T(" "), h.Span(stepSub.Sheet(), h.Text(count))),
		chevron(l.open.Get))
	return h.Div(stepHead.Sheet(), compact, button, list)
}
