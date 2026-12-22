package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// Step is one stage of a Stepper.
type Step struct {
	Title    kit.Text
	Text     kit.Text // short line under the title
	Body     func(context.Context) h.Node
	Valid    func() bool // nil always lets the user continue
	Optional bool
	// Done, when set, decides whether the step counts as completed, in place of
	// Continue: the step is marked and read as completed while it reports true,
	// on the server render too. In a linear stepper it opens the steps after it,
	// and closes them again when it turns false; the open step stays open.
	Done rx.Getter[bool]
}

// StepperOpts parameterises Stepper.
type StepperOpts struct {
	kit.Common
	Label           kit.Text // accessible name of the list of steps
	Steps           []Step
	Value           *rx.Signal[int] // index of the open step
	NonLinear       bool            // any step can be opened at any time
	Vertical        bool
	Compact         StepperCompact  // "Step 2 of 5: Accounts" in place of the list, which it opens
	AdvanceDisabled rx.Getter[bool] // disables Continue or Finish while keeping Back available
	NoActions       bool            // you provide the buttons and set Value
	BackLabel       kit.Text
	NextLabel       kit.Text
	FinishLabel     kit.Text
	AllowSkip       bool
	SkipLabel       kit.Text
	ActionLayout    StepActionLayout
	OnChange        func(step int)
	OnInvalid       func(step int) // Continue was pressed while Valid was false, or while Done of this step, which has to come first, was false
	OnSkip          func(step int)
	OnFinish        func()
}

// StepperCompact is when a Stepper shows one line for the open step, such as
// "Step 2 of 5: Accounts" with the number completed, in place of its list of
// steps. The line is a button that opens the list.
type StepperCompact string

const (
	// StepperCompactNever always shows the list.
	StepperCompactNever StepperCompact = ""
	// StepperCompactNarrow shows the line while the stepper is narrower than
	// the small breakpoint (--fw-bp-sm), whatever the width of the screen.
	StepperCompactNarrow StepperCompact = "narrow"
	// StepperCompactAlways shows the line at every width.
	StepperCompactAlways StepperCompact = "always"
)

// StepActionLayout controls the arrangement of built-in step navigation actions.
type StepActionLayout uint8

const (
	// StepActionsGrouped keeps the actions together at the inline end.
	StepActionsGrouped StepActionLayout = iota
	// StepActionsSplit places Back at inline start and forward actions at inline end.
	StepActionsSplit
)

var (
	stepList = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; gap: var(--fw-space-xs) var(--fw-space-md); margin: 0; padding: 0; list-style: none"),
			css.AttrSel(`[data-vertical="true"]`, css.Decls("flex-direction: column")),
			// Compact: hidden until its button opens it, except in a wide container.
			css.AttrSel(`[data-compact]`, css.Decls("display: none; flex-direction: column")),
			css.AttrSel(`[data-open="true"]`, css.Decls("display: flex")),
			css.Container(atLeast("--fw-bp-sm"),
				css.AttrSel(`[data-compact="narrow"]`, css.Decls("display: flex; flex-direction: row")),
				css.AttrSel(`[data-vertical="true"]`, css.Decls("flex-direction: column"))))
	}}
	stepButton = ds.Lazy{Build: func() css.Sheet {
		return plainButton(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-2xs); border-radius: var(--fw-radius-sm)"),
			pointerHover(css.Decls("background: var(--fw-subtle-hover)")),
			css.AttrSel(`[aria-disabled="true"]`, css.Decls("cursor: default; color: var(--fw-muted)")))
	}}
	stepDot = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-grid; place-items: center; flex: none; width: var(--c-icon); height: var(--c-icon); border-radius: var(--fw-radius-full); border: var(--fw-line-heavy); font-family: var(--fw-font-display); font-weight: var(--fw-weight-semibold); animation: var(--w-completion, none)"),
			motion(css.Transition("var(--fw-transition-fill)")), ds.Calm(),
			css.AttrSel(`[data-state="done"]`, css.Decls("background: var(--fw-emerald-tint); border-color: var(--fw-emerald); --w-completion: var(--fw-anim-pop)")),
			css.AttrSel(`[data-state="current"]`, css.Decls("background: var(--fw-fg); color: var(--fw-bg); border-color: var(--fw-fg)")))
	}}
	stepTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; font-weight: var(--fw-weight-semibold)"))
	}}
	stepSub = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; font-size: var(--fw-text-xs); color: var(--fw-muted)"))
	}}
	stepPanels = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("display: grid; min-width: 0")) }}
	stepPanel  = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("grid-row: 1; grid-column: 1; min-width: 0")) }}
)

var stepActions = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; justify-content: flex-end; gap: var(--fw-space-sm); padding-block-start: var(--fw-space-md); min-width: 0"),
		css.AttrSel(`[data-layout="split"]`, css.Decls("justify-content: space-between")),
		css.Media(ds.BelowMD, css.Decls("flex-direction: column; align-items: stretch")))
}}

// Stepper walks through stages in order, one panel at a time.
func Stepper(ctx context.Context, o StepperOpts) h.Node {
	if ds.Dev {
		warn("Stepper", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "steps")
	current := signal(o.Value, 0)
	defs := make([]a11y.StepDef, len(o.Steps))
	for i, s := range o.Steps {
		defs[i] = a11y.StepDef{ID: id + "-" + strconv.Itoa(i), Label: s.Title.Resolve(ctx), Optional: s.Optional}
	}
	// Not Linear: the model cannot be told from outside that a step is completed,
	// so its order check would ignore Done. stepGate checks the order instead
	// (FRAMEWORK_ERRORS.md FW-057).
	steps := stepGate{Stepper: a11y.NewStepper(ctx, a11y.StepperOptions{Steps: defs, InitialStep: current.Peek(), OnChange: func(i int) {
		current.Set(i)
		if o.OnChange != nil {
			o.OnChange(i)
		}
	}}), steps: o.Steps, linear: !o.NonLinear}
	compact := newStepLine(ctx, o, id, steps)
	// Code can move between steps by setting Value.
	rx.WatchSync(ctx, func(t *rx.Track) {
		if i := current.Get(t); i >= 0 && i < len(defs) && steps.ActiveIndexSignal().Peek() != i {
			steps.ActiveIndexSignal().Set(i)
		}
	})

	list := append([]h.Item{stepList.Sheet()}, compact.list()...)
	if o.Vertical {
		list = append(list, h.Attr("data-vertical", "true"))
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	if !name.Zero() {
		list = append(list, name.Attr(ctx, "aria-label"))
	}
	// Keep every aria-controls target, but reserve just one row while the
	// previous step leaves and the next one enters.
	panels := []h.Item{stepPanels.Sheet()}
	for i, s := range o.Steps {
		i, s := i, s
		state := func(t *rx.Track) string {
			switch {
			case steps.ActiveIndex(t) == i:
				return "current"
			case steps.done(t, i):
				return "done"
			}
			return "todo"
		}
		button := []h.Item{stepButton.Sheet(), h.Type("button"), o.SizeAttr(), steps.trigger(i, compact.picked),
			h.Span(stepDot.Sheet(), h.Aria("hidden", "true"), h.BindAttr("data-state", state), h.Text(func(t *rx.Track) string {
				// A step that Done calls completed says so while it is open too.
				if state(t) == "done" || s.Done != nil && s.Done(t) {
					return "\u2713"
				}
				return strconv.Itoa(i + 1)
			})),
			h.Span(compact.name(i), h.Span(stepTitle.Sheet(), s.Title.Node(ctx)), text(ctx, s.Text, "span", stepSub.Sheet()),
				when(s.Optional, func() h.Node { return h.Span(stepSub.Sheet(), kit.Msg("wg.optional").Node(ctx)) }),
				h.If(func(t *rx.Track) bool { return steps.done(t, i) }, func(context.Context) h.Node {
					return h.Span(ds.SrOnly, kit.Msg("wg.completed").Node(ctx))
				}))}
		if o.Disabled != nil {
			button = append(button, h.DisabledIf(o.Disabled))
		}
		list = append(list, h.Li(h.Button(button...)))
		panels = append(panels, h.Div(stepPanel.Sheet(), h.ID(steps.PanelID(i)), h.Role("group"), h.Aria("labelledby", compact.nameID(i)),
			h.BindBoolAttr("inert", func(t *rx.Track) bool { return steps.ActiveIndex(t) != i }),
			anim.If(func(t *rx.Track) bool { return steps.ActiveIndex(t) == i }, o.Transition(ds.FadeTrans), func(ctx context.Context) h.Node {
				return content(ctx, s.Body)
			})))
	}

	items := box(ctx, o.Common, id, root.Sheet())
	items = append(items, compact.wrap(ctx, h.Ol(list...)), hint(ctx, o.Common, id))
	items = append(items, h.Div(panels...))
	if !o.NoActions {
		or := func(t kit.Text, key string) kit.Text {
			if t.Zero() {
				return kit.Msg(key)
			}
			return t
		}
		// next opens the step after i, or reports the step that has to come first.
		next := func(i int) {
			if b := steps.blocker(rx.Untracked(), i+1); b < 0 {
				steps.Next()
			} else if o.OnInvalid != nil && o.Steps[b].Done != nil {
				o.OnInvalid(b)
			}
		}
		last := func(t *rx.Track) bool { return steps.ActiveIndex(t) == len(o.Steps)-1 }
		nextText, finishText := or(o.NextLabel, "wg.continue").Getter(ctx), or(o.FinishLabel, "wg.finish").Getter(ctx)
		advance := inner(o.Common)
		advance.Disabled = func(t *rx.Track) bool { return o.IsDisabled(t) || o.AdvanceDisabled != nil && o.AdvanceDisabled(t) }
		actions := []h.Item{stepActions.Sheet()}
		if o.ActionLayout == StepActionsSplit {
			actions = append(actions, h.Attr("data-layout", "split"))
		}
		items = append(items, h.Div(append(actions,
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: func(t *rx.Track) bool { return o.IsDisabled(t) || steps.ActiveIndex(t) == 0 }},
				Label: or(o.BackLabel, "wg.back"), Variant: kit.Secondary, OnClick: func() { steps.Prev() }}),
			kit.Button(ctx, kit.ButtonOpts{Common: advance, Label: kit.Fn(func(t *rx.Track) string {
				if last(t) {
					return finishText(t)
				}
				return nextText(t)
			}), OnClick: func() {
				i := steps.ActiveIndexSignal().Peek()
				if i < 0 || i >= len(o.Steps) {
					return
				}
				if valid := o.Steps[i].Valid; valid != nil && !valid() {
					if o.OnInvalid != nil {
						o.OnInvalid(i)
					}
					return
				}
				steps.CompleteCurrent()
				if i == len(o.Steps)-1 {
					if o.OnFinish != nil {
						o.OnFinish()
					}
					return
				}
				next(i)
			}}),
			h.If(func(t *rx.Track) bool {
				i := steps.ActiveIndex(t)
				return o.AllowSkip && i >= 0 && i < len(o.Steps) && o.Steps[i].Optional
			}, func(context.Context) h.Node {
				return kit.Button(ctx, kit.ButtonOpts{Common: inner(o.Common), Label: or(o.SkipLabel, "wg.skip-step"), Variant: kit.Secondary, OnClick: func() {
					i := steps.ActiveIndexSignal().Peek()
					if i < 0 || i >= len(o.Steps) || !o.Steps[i].Optional {
						return
					}
					if o.OnSkip != nil {
						o.OnSkip(i)
					}
					if i == len(o.Steps)-1 {
						if o.OnFinish != nil {
							o.OnFinish()
						}
						return
					}
					next(i)
				}})
			}))...))
	}
	return o.Themed(h.Div(items...), true)
}
