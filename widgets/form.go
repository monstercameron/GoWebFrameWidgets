package widgets

import (
	"context"
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/validate"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// FieldKind is which control a form field uses.
type FieldKind string

// The field kinds.
const (
	FieldText     FieldKind = ""
	FieldEmail    FieldKind = "email"
	FieldPassword FieldKind = "password"
	FieldTel      FieldKind = "tel"
	FieldURL      FieldKind = "url"
	FieldSearch   FieldKind = "search"
	FieldTextarea FieldKind = "textarea"
	FieldNumber   FieldKind = "number"
	FieldSelect   FieldKind = "select"
	FieldCombobox FieldKind = "combobox" // a select that filters as you type
	FieldRadio    FieldKind = "radio"
	FieldCheckbox FieldKind = "checkbox" // its value is "true" or ""
	FieldSwitch   FieldKind = "switch"   // its value is "true" or ""
	FieldDate     FieldKind = "date"
	FieldTime     FieldKind = "time"
	FieldSlider   FieldKind = "slider"
	FieldColor    FieldKind = "color"
	FieldHeading  FieldKind = "heading" // titles the fields after it
)

var fieldKinds = []FieldKind{FieldText, FieldEmail, FieldPassword, FieldTel, FieldURL, FieldSearch, FieldTextarea, FieldNumber, FieldSelect,
	FieldCombobox, FieldRadio, FieldCheckbox, FieldSwitch, FieldDate, FieldTime, FieldSlider, FieldColor, FieldHeading}

// Field is one question of a Form.
type Field struct {
	Name                 string
	Kind                 FieldKind
	Label                kit.Text
	Help                 kit.Text
	Placeholder          kit.Text
	Required             bool
	Options              []kit.Option // select, combobox and radio; a radio field shows each Description below its label
	MinLength, MaxLength int
	Min, Max             *float64 // number and slider
	Step                 float64
	Default              string
	Autocomplete         string
	Span                 int // columns it takes; 0 is one, -1 the whole row
	// Disabled skips control validation and preserves the model value.
	Disabled rx.Getter[bool]
	// Hidden removes the field from display and control validation while
	// it reports true. values reads any field, including hidden fields.
	Hidden func(t *rx.Track, values func(name string) string) bool
	// Validate returns what is wrong with value, or the zero Text. values reads
	// the other fields.
	Validate func(value string, values func(name string) string) kit.Text
	// Render replaces the built-in control while retaining form state,
	// validation, accessibility IDs, reset and change reporting.
	Render func(context.Context, FieldBinding) h.Node
	// Fold, on a FieldHeading, folds the fields up to the next heading. The
	// heading stays a heading and holds a button with aria-expanded and
	// aria-controls. Folded fields keep their values, stay registered and are
	// still validated, unlike Hidden ones, but leave the tab order and the
	// accessibility tree. A rejected field opens its fold before it takes focus.
	Fold bool
	// FoldOpen controls and reports whether the fold is open. Nil keeps the
	// state inside the form, closed at first.
	FoldOpen *rx.Signal[bool]
}

// FieldBinding is the stable contract given to a custom form field renderer.
type FieldBinding struct {
	ID, HelpID, ErrorID string
	Label, Help         kit.Text
	Value               rx.Read[string]
	Disabled            rx.Getter[bool]
	Error               func(*rx.Track) kit.Text
	Ref                 *h.ElRef
	Set                 func(string)
}

// FormOpts parameterises Form.
type FormOpts[T any] struct {
	kit.Common
	Title             kit.Text
	Text              kit.Text
	Model             *validate.TypedForm[T]
	Fields            []FormField[T]
	Columns           int // 1 to 3; phones always use one
	RowGap, ColumnGap Gap
	Live              bool     // check each field as it changes, not only on submit
	ErrorSummary      bool     // list what is wrong above the fields
	SubmitLabel       kit.Text // "Submit" when unset
	ResetLabel        kit.Text // set it to show a reset button
	CancelLabel       kit.Text // set it to show a cancel button
	Busy              rx.Getter[bool]
	// OnSubmit runs outside the event handler with the whole record as it
	// stood at acceptance. Reset and unmount cancel the save context.
	// Return an error with FieldErrors() map[string]string to mark fields.
	OnSubmit  func(context.Context, T) error
	OnInvalid func(names []string)
	OnReset   func()
	OnCancel  func()
	OnChange  func(name, value string)
}

// check is what is wrong with one value.
func check(f Field, value string, values func(string) string) kit.Text {
	blank := strings.TrimSpace(value) == ""
	if f.Required && blank {
		return kit.Msg("wg.err.required")
	}
	const bad = "bad"
	n := func(v int) i18n.Arg { return i18n.Str("n", strconv.Itoa(v)) }
	if !blank {
		switch {
		case f.Kind == FieldEmail && validate.Email(bad)(value) != "":
			return kit.Msg("wg.err.email")
		case f.Kind == FieldURL && validate.URL(bad)(value) != "":
			return kit.Msg("wg.err.url")
		case f.MinLength > 0 && validate.MinLen(f.MinLength, bad)(value) != "":
			return kit.Msg("wg.err.minlength", n(f.MinLength))
		case f.MaxLength > 0 && validate.MaxLen(f.MaxLength, bad)(value) != "":
			return kit.Msg("wg.err.maxlength", n(f.MaxLength))
		}
		if f.Kind == FieldNumber || f.Kind == FieldSlider {
			v, err := strconv.ParseFloat(value, 64)
			number := func(x float64) i18n.Arg { return i18n.Str("n", strconv.FormatFloat(x, 'f', -1, 64)) }
			switch {
			case err != nil || math.IsNaN(v) || math.IsInf(v, 0) || strings.ContainsAny(value, "_xX"):
				return kit.Msg("wg.err.number")
			case finiteBound(f.Min) && v < *f.Min:
				return kit.Msg("wg.err.min", number(*f.Min))
			case finiteBound(f.Max) && v > *f.Max:
				return kit.Msg("wg.err.max", number(*f.Max))
			}
		}
	}
	if f.Validate != nil {
		return f.Validate(value, values)
	}
	return kit.Text{}
}

// formControl keeps a direct reference for focus and validity checks. Field
// names such as "items[0].qty" need not be valid CSS identifiers.
type formControl struct {
	ref   h.ElRef
	cell  h.ElRef // the control with its label and messages
	label kit.Text
}

// focus moves the focus to the control and shows it with its label and its message.
func (c *formControl) focus() {
	if !c.ref.IsConnected() {
		return
	}
	el := &c.ref
	// A radio group's own element takes no focus: go to the choice, or the first option.
	for _, sel := range []string{`input[type="radio"]:checked:enabled`, `input[type="radio"]:enabled`} {
		if in := c.ref.Find(sel); in != nil {
			el = in
			break
		}
	}
	el.Focus()
	c.cell.ScrollIntoView(h.ScrollOpts{Block: "nearest"})
}

func (o FormOpts[T]) change(c *formControl, f FormField[T], value string, state *formState) {
	if state.busy.Peek() {
		return
	}
	if !o.active(rx.Untracked(), f, state) {
		return
	}
	if f.Binding.Set != nil {
		f.Binding.Set(value)
	}
	state.Set(f.Name, value)
	if o.Live || !state.Error(rx.Untracked(), f.Name).Zero() {
		state.SetError(f.Name, f.check(c, state))
	}
	if o.OnChange != nil {
		o.OnChange(f.Name, value)
	}
}

func (c *formControl) check(f Field, value string, values func(string) string) kit.Text {
	// A native number input reports "" for both a cleared value and an
	// unfinished edit such as "1e". Only the latter invalidates an optional
	// empty control. Check just that case so step mismatch never masks a
	// more specific validation message.
	if f.Kind == FieldNumber && value == "" && !f.Required && c.ref.Closest("input:invalid") != nil {
		return kit.Msg("wg.err.number")
	}
	return check(f, value, values)
}

var (
	formStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-md); min-width: 0; font-size: var(--c-text); color: var(--fw-fg)"))
	}}
	formGrid = ds.Lazy{Build: func() css.Sheet {
		rules := append(formGapAttrs("row-gap", "--w-row-gap"), formGapAttrs("column-gap", "--w-column-gap")...)
		return css.Style(append([]css.Rule{css.Decls("display: grid; grid-template-columns: repeat(var(--w-columns, 1), minmax(0, 1fr)); row-gap: var(--w-row-gap, var(--fw-space-md)); column-gap: var(--w-column-gap, var(--fw-space-md)); align-items: start")}, append([]css.Rule{css.AttrSel(`[data-columns="2"]`, css.Decls("--w-columns: 2")), css.AttrSel(`[data-columns="3"]`, css.Decls("--w-columns: 3")),
			css.Media(ds.BelowMD, css.AttrSel(`[data-columns]`, css.Decls("--w-columns: 1")))}, rules...)...)...)
	}}
	// A scroll to a field or a message stops clear of a sticky bar.
	formTarget = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("scroll-margin-block: calc(var(--fw-size-bar) + var(--fw-space-sm)) var(--fw-space-sm)"),
			css.Media(belowSplit(), css.Decls("scroll-margin-top: calc(var(--fw-size-bar-wrapped) + var(--fw-space-sm))")))
	}}
	formCell = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0"), formTarget.Sheet(),
			css.AttrSel(`[data-span="2"]`, css.Decls("grid-column: span 2")), css.AttrSel(`[data-span="all"]`, css.Decls("grid-column: 1 / -1")),
			css.Media(ds.BelowMD, css.AttrSel(`[data-span]`, css.Decls("grid-column: 1 / -1"))))
	}}
	formHeading = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; padding-bottom: var(--fw-space-2xs); font-family: var(--fw-font-display); font-size: var(--fw-text-lg); font-weight: var(--fw-weight-semibold); border-bottom: var(--fw-line-subtle)"))
	}}
	formSummary = ds.Lazy{Build: func() css.Sheet {
		return css.Style(colTight.Sheet(), formTarget.Sheet(),
			css.Decls("padding: var(--fw-space-sm) var(--fw-space-md); background: var(--fw-rose-tint); border: var(--fw-border-width) solid var(--fw-rose); border-radius: var(--fw-radius-md)"))
	}}
	formFold = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: contents"), css.AttrSel(`[hidden]`, css.Decls("display: none")))
	}}
	formFoldButton = ds.Lazy{Build: func() css.Sheet {
		return plainButton(css.Decls("display: flex; align-items: center; justify-content: space-between; gap: var(--fw-space-sm); width: 100%; padding: 0; font-size: inherit; border-radius: var(--fw-radius-sm)"))
	}}
	summaryLink = ds.Lazy{Build: func() css.Sheet {
		return plainButton(css.Decls("padding: 0; text-decoration: underline; border-radius: var(--fw-radius-sm)"))
	}}
)

func formGapAttrs(attr, variable string) []css.Rule {
	return []css.Rule{css.AttrSel(`[data-`+attr+`="none"]`, css.Decls(variable+": 0")), css.AttrSel(`[data-`+attr+`="xs"]`, css.Decls(variable+": var(--fw-space-xs)")), css.AttrSel(`[data-`+attr+`="sm"]`, css.Decls(variable+": var(--fw-space-sm)")), css.AttrSel(`[data-`+attr+`="md"]`, css.Decls(variable+": var(--fw-space-md)")), css.AttrSel(`[data-`+attr+`="lg"]`, css.Decls(variable+": var(--fw-space-lg)")), css.AttrSel(`[data-`+attr+`="xl"]`, css.Decls(variable+": var(--fw-space-xl)"))}
}

func (o FormOpts[T]) disabledDuringSubmit(f Field, state *formState) rx.Getter[bool] {
	disabled := o.fieldDisabled(f)
	if o.OnSubmit == nil {
		return disabled
	}
	return func(t *rx.Track) bool { return state.busy.Get(t) || disabled != nil && disabled(t) }
}

// Form renders and validates fields bound to a typed record. Model is
// required. Hidden and disabled controls skip validation and retain their
// values in the record. Use a value type or immutable reference fields in T.
func Form[T any](ctx context.Context, o FormOpts[T]) h.Node {
	if o.Model == nil {
		return h.Fragment()
	}
	if ds.Dev {
		warn("Form", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "form")
	state := &formState{}
	asyncEnabled := o.OnSubmit != nil
	if asyncEnabled {
		if owner, ok := rx.OwnerFromContext(ctx); ok && owner != nil {
			owner.OnCleanup(func() { state.cancelTask(ctx) })
		}
	}
	state.init()
	// Observe the record as well as drafts. A programmatic update or a
	// partial edit can invalidate an outstanding response independently.
	var revision atomic.Uint64
	if asyncEnabled {
		rx.WatchSync(ctx, func(t *rx.Track) { o.Model.Value(t); revision.Add(1) })
	}
	for _, f := range o.Fields {
		state.prepare(f.Field)
		if f.named() && f.Binding.Value != nil {
			draft := state.Value(f.Name)
			rx.WatchSync(ctx, func(t *rx.Track) {
				draft.Set(f.Binding.Value.Get(t))
				revision.Add(1)
			})
		}
	}
	controls := make(map[string]*formControl, len(o.Fields))
	// A fold holds the fields after its heading, up to the next heading.
	folds := make(map[int]*rx.Signal[bool])
	foldOf := make(map[string]int)
	fold := -1
	for i, f := range o.Fields {
		switch {
		case f.Kind == FieldHeading:
			fold = -1
			if f.Fold {
				fold = i
				folds[i] = f.FoldOpen
				if folds[i] == nil {
					folds[i] = rx.New(false)
				}
			}
		case fold >= 0 && f.named():
			foldOf[f.Name] = fold
		}
	}
	// Both wait for the commit: until then a control may still be in a closed fold,
	// or disabled by the save, and take no focus.
	openFolds := func(names []string) {
		for _, name := range names {
			if i, ok := foldOf[name]; ok {
				folds[i].Set(true)
			}
		}
	}
	reject := func(names []string) {
		openFolds(names)
		rx.AfterCommit(ctx, controls[names[0]].focus)
	}
	var submitRef, messageRef h.ElRef
	// saveFailed shows what went wrong: the first refused field, or the message above
	// the fields. The save disabled the control that had the focus, so give the focus
	// back too, unless the person has moved it on.
	saveFailed := func(from focusHolder, names []string) {
		openFolds(names)
		rx.AfterCommit(ctx, func() {
			if from.moved() {
				return
			}
			if len(names) > 0 {
				controls[names[0]].focus()
				if !focusGone() {
					return
				}
			}
			from.takeBack()
			if focusGone() {
				submitRef.Focus()
			}
			messageRef.ScrollIntoView(h.ScrollOpts{Block: "nearest"})
		})
	}
	submit := func() {
		if state.busy.Peek() || o.IsDisabled(rx.Untracked()) || o.Busy != nil && o.Busy(rx.Untracked()) {
			return
		}
		var wrong []string
		for _, f := range o.Fields {
			if !f.named() {
				continue
			}
			if !o.active(rx.Untracked(), f, state) {
				state.SetError(f.Name, kit.Text{})
				continue
			}
			why := f.check(controls[f.Name], state)
			state.SetError(f.Name, why)
			if !why.Zero() {
				wrong = append(wrong, f.Name)
			}
		}
		if len(wrong) > 0 {
			if o.OnInvalid != nil {
				o.OnInvalid(wrong)
			}
			reject(wrong)
			return
		}
		if asyncEnabled {
			accepted := revision.Load()
			snapshot := o.Model.Peek()
			from := focusNow()
			taskID, taskCtx, started := state.startTask(ctx)
			if !started {
				return
			}
			app.Go(taskCtx, func(taskCtx context.Context) {
				err := o.OnSubmit(taskCtx, snapshot)
				var fieldErrors map[string]kit.Text
				formError := kit.Text{}
				if err != nil {
					var provider interface{ FieldErrors() map[string]string }
					if errors.As(err, &provider) {
						fieldErrors = make(map[string]kit.Text)
						for name, message := range provider.FieldErrors() {
							for _, field := range o.Fields {
								if field.Name == name && o.active(rx.Untracked(), field, state) && message != "" {
									fieldErrors[name] = kit.Lit(message)
									break
								}
							}
						}
					}
					if len(fieldErrors) == 0 {
						formError = kit.Lit(err.Error())
					}
				}
				if accepted != revision.Load() {
					if state.finishTask(ctx, taskID, kit.Text{}, nil) && err != nil {
						saveFailed(from, nil)
					}
					return
				}
				if !state.finishTask(ctx, taskID, formError, fieldErrors) {
					return
				}
				names := make([]string, 0, len(fieldErrors))
				if len(fieldErrors) > 0 {
					o.Model.ApplyRPCError(err)
					for _, field := range o.Fields {
						if _, ok := fieldErrors[field.Name]; ok {
							names = append(names, field.Name)
						}
					}
					if o.OnInvalid != nil {
						o.OnInvalid(names)
					}
				}
				if err != nil {
					saveFailed(from, names)
				}
			})
		}
	}

	grid := []h.Item{formGrid.Sheet(), h.Attr("data-columns", strconv.Itoa(min(max(o.Columns, 1), 3))), h.Attr("data-row-gap", string(o.RowGap)), h.Attr("data-column-gap", string(o.ColumnGap))}
	// group collects the cells of the fold being drawn; endFold puts them in the grid.
	var group []h.Item
	endFold := func() {
		if group != nil {
			grid = append(grid, h.Div(group...))
			group = nil
		}
	}
	for i, f := range o.Fields {
		if f.Kind != FieldHeading {
			controls[f.Name] = &formControl{label: f.Label}
		}
		span := "1"
		switch {
		case f.Kind == FieldHeading || f.Span < 0:
			span = "all"
		case f.Span > 1 && o.Columns > 1:
			span = "2"
			if f.Span >= o.Columns {
				span = "all"
			}
		}
		cell := func(ctx context.Context) h.Node {
			if f.Kind == FieldHeading {
				if open := folds[i]; open != nil {
					return h.H4(formHeading.Sheet(), h.Button(formFoldButton.Sheet(), h.Type("button"), h.Aria("controls", id+"-fold-"+strconv.Itoa(i)),
						h.BindAttr("aria-expanded", func(t *rx.Track) string { return strconv.FormatBool(open.Get(t)) }),
						h.Click(func() { open.Set(!open.Peek()) }), f.Label.Node(ctx), chevron(open.Get)))
				}
				return h.H4(formHeading.Sheet(), f.Label.Node(ctx))
			}
			if f.Render != nil {
				value := state.Value(f.Name)
				return f.Render(ctx, FieldBinding{ID: id + "-" + f.Name, HelpID: id + "-" + f.Name + "-desc", ErrorID: id + "-" + f.Name + "-err", Label: f.Label, Help: f.Help, Value: value, Disabled: o.disabledDuringSubmit(f.Field, state), Error: func(t *rx.Track) kit.Text { return state.Error(t, f.Name) }, Ref: &controls[f.Name].ref, Set: func(v string) { o.change(controls[f.Name], f, v, state) }})
			}
			return o.field(ctx, f, state, id+"-"+f.Name, controls[f.Name])
		}
		cellItems := []h.Item{formCell.Sheet(), h.Attr("data-span", span)}
		if c := controls[f.Name]; c != nil && f.Kind != FieldHeading {
			cellItems = append(cellItems, h.Ref(&c.cell))
		}
		cellItems = slices.Clip(cellItems)
		var node h.Node
		if f.Hidden == nil {
			node = h.Div(append(cellItems, cell(ctx))...)
		} else {
			node = h.If(func(t *rx.Track) bool { return !state.hidden(t, f.Field) }, func(ctx context.Context) h.Node {
				return h.Div(append(cellItems, cell(ctx))...)
			})
		}
		if f.Kind == FieldHeading {
			endFold()
		}
		if group != nil {
			group = append(group, node)
		} else {
			grid = append(grid, node)
		}
		if open := folds[i]; open != nil {
			group = []h.Item{formFold.Sheet(), h.ID(id + "-fold-" + strconv.Itoa(i)), h.BindBoolAttr("hidden", func(t *rx.Track) bool {
				// Without its heading there is no button to open the fold.
				return !open.Get(t) && !state.hidden(t, f.Field)
			})}
		}
	}
	endFold()

	items := box(ctx, o.Common, id, formStyle.Sheet())
	items = append(items, h.Attr("novalidate", ""), h.Submit(submit))
	if !o.Title.Zero() {
		items = append(items, h.Aria("labelledby", id+"-title"), h.H3(titleStyle.Sheet(), h.ID(id+"-title"), o.Title.Node(ctx)))
	}
	items = append(items, text(ctx, o.Text, "p", subStyle.Sheet()), hint(ctx, o.Common, id))
	items = append(items, anim.IfInOut(func(t *rx.Track) bool { return !state.formError.Get(t).Zero() }, o.Transition(ds.FadeTrans), anim.Transition{}, func(ctx context.Context) h.Node {
		return h.P(formSummary.Sheet(), h.Ref(&messageRef), h.Role("alert"), h.Text(state.formError.Get(rx.Untracked()).Getter(ctx)))
	}))
	if o.ErrorSummary {
		errors := rx.NewMemoEqual(ctx, slices.Equal[[]string], func(t *rx.Track) []string {
			var names []string
			for _, f := range o.Fields {
				if !state.Error(t, f.Name).Zero() && o.active(t, f, state) {
					names = append(names, f.Name)
				}
			}
			return names
		})
		items = append(items, anim.IfInOut(func(t *rx.Track) bool { return len(errors.Get(t)) > 0 }, o.Transition(ds.FadeTrans), anim.Transition{}, func(ctx context.Context) h.Node {
			count := h.Text(func(t *rx.Track) string {
				n := strconv.Itoa(len(errors.Get(t)))
				return kit.Msg("wg.err.summary", i18n.Str("n", n)).Getter(ctx)(t)
			})
			links := h.ForSlice(errors.Get, func(s string) string { return s }, func(a, b string) bool { return a == b },
				func(ctx context.Context, row rx.Read[string], _ rx.Read[int]) h.Node {
					name := row.Peek()
					label := controls[name].label
					if label.Zero() {
						label = kit.Lit(name)
					}
					return h.Div(h.Button(summaryLink.Sheet(), h.Type("button"), h.Attr("data-size", "md"), h.Click(func() { reject([]string{name}) }), label.Node(ctx)))
				})
			return h.Div(formSummary.Sheet(), h.Role("alert"), h.Strong(ds.Strong, count), links)
		}))
	}
	items = append(items, h.Div(grid...))

	submitLabel := o.SubmitLabel
	if submitLabel.Zero() {
		submitLabel = kit.Msg("wg.submit")
	}
	buttons := []h.Item{rowEnd.Sheet()}
	if !o.CancelLabel.Zero() {
		buttons = append(buttons, kit.Button(ctx, kit.ButtonOpts{Common: inner(o.Common), Label: o.CancelLabel, Variant: kit.Ghost, OnClick: o.OnCancel}))
	}
	if !o.ResetLabel.Zero() {
		buttons = append(buttons, kit.Button(ctx, kit.ButtonOpts{Common: inner(o.Common), Label: o.ResetLabel, Variant: kit.Secondary, OnClick: func() {
			state.Reset(ctx)
			o.Model.Reset()
			if o.OnReset != nil {
				o.OnReset()
			}
		}}))
	}
	busy := o.Busy
	if asyncEnabled {
		busy = func(t *rx.Track) bool { return state.busy.Get(t) || (o.Busy != nil && o.Busy(t)) }
	}
	submitCommon := inner(o.Common)
	submitCommon.Attrs = []h.Item{h.Ref(&submitRef)}
	submitOpts := kit.ButtonOpts{Common: submitCommon, Label: submitLabel, Type: kit.TypeSubmit, Busy: busy}
	if busy != nil {
		submitOpts.Spinner = kit.SpinnerRing
	}
	buttons = append(buttons, kit.Button(ctx, submitOpts))
	items = append(items, h.Div(buttons...))
	return o.Themed(h.Form(items...), true)
}

// field draws one question with the kit control for its kind, keeping the
// control and the form's text value the same.
func (o FormOpts[T]) field(ctx context.Context, f FormField[T], state *formState, id string, control *formControl) h.Node {
	value := state.Value(f.Name)
	c := kit.Common{ID: id, Size: o.Size, SizeFn: o.SizeFn, Disabled: o.disabledDuringSubmit(f.Field, state), Description: f.Help, Attrs: []h.Item{h.Ref(&control.ref)}}
	invalid := func(t *rx.Track) bool { return !c.IsDisabled(t) && !state.Error(t, f.Name).Zero() }
	why := kit.Fn(func(t *rx.Track) string {
		e := state.Error(t, f.Name)
		if e.Zero() {
			return ""
		}
		return e.Getter(ctx)(t)
	})
	// changed reports the user's edit and, when the form checks live or the field
	// is already marked wrong, checks it again.
	changed := func(v string) { o.change(control, f, v, state) }
	// below is the error line for controls that have none of their own.
	below := func(control h.Node) h.Node {
		return h.Fragment(control, h.Div(h.Aria("live", "polite"), h.If(invalid, func(ctx context.Context) h.Node {
			return h.P(tagError.Sheet(), h.Text(why.Getter(ctx)))
		})))
	}
	// Sliders and toggles mirror the text value with typed signals.
	slider := func() *rx.Signal[float64] {
		n := rx.New(0.0)
		rx.WatchSync(ctx, func(t *rx.Track) {
			v, err := strconv.ParseFloat(value.Get(t), 64)
			if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
				v = 0
				if finiteBound(f.Min) {
					v = *f.Min
				}
			}
			n.Set(v)
		})
		return n
	}
	yes := func() *rx.Signal[bool] {
		b := rx.New(false)
		rx.WatchSync(ctx, func(t *rx.Track) { b.Set(value.Get(t) == "true") })
		return b
	}
	truth := func(v bool) {
		if v {
			changed("true")
		} else {
			changed("")
		}
	}
	formatted := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

	switch f.Kind {
	case FieldNumber:
		if !f.Placeholder.Zero() {
			c.Attrs = append(c.Attrs, f.Placeholder.Attr(ctx, "placeholder"))
		}
		return kit.NumberField(ctx, kit.NumberFieldOpts{Common: c, Label: f.Label, RawValue: value, Min: f.Min, Max: f.Max, Step: f.Step, Required: f.Required, Steppers: true,
			Invalid: invalid, Error: why, OnInput: changed})
	case FieldSlider:
		opts := kit.SliderOpts{Common: c, Label: f.Label, Value: slider(), Step: f.Step, OnInput: func(v float64) { changed(formatted(v)) }}
		if finiteBound(f.Min) {
			opts.Min = *f.Min
		}
		if finiteBound(f.Max) {
			opts.Max = *f.Max
		}
		return below(kit.Slider(ctx, opts))
	case FieldSelect, FieldCombobox:
		return kit.Select(ctx, kit.SelectOpts{Common: c, Label: f.Label, Value: value, Options: f.Options, Placeholder: f.Placeholder, Required: f.Required,
			Searchable: f.Kind == FieldCombobox, Invalid: invalid, Error: why, OnChange: changed})
	case FieldRadio:
		return below(kit.RadioGroup(ctx, kit.RadioGroupOpts{Common: c, Legend: f.Label, Value: value, Options: f.Options, Required: f.Required, OnChange: changed}))
	case FieldCheckbox:
		return kit.Checkbox(ctx, kit.CheckboxOpts{Common: c, Label: f.Label, Checked: yes(), Required: f.Required, Invalid: invalid, Error: why, OnChange: truth})
	case FieldSwitch:
		return below(kit.Switch(ctx, kit.SwitchOpts{Common: c, Label: f.Label, On: yes(), OnChange: truth}))
	case FieldDate, FieldTime:
		kind := kit.DateDay
		if f.Kind == FieldTime {
			kind = kit.DateClock
		}
		return kit.DateField(ctx, kit.DateFieldOpts{Common: c, Label: f.Label, Kind: kind, Value: value, Required: f.Required, Invalid: invalid, Error: why, OnChange: changed, OnInput: changed})
	case FieldColor:
		return below(kit.ColorField(ctx, kit.ColorFieldOpts{Common: c, Label: f.Label, Value: value, ShowHex: true, OnInput: changed}))
	}
	kind := kit.TextKind(f.Kind)
	if f.Kind == FieldText || f.Kind == FieldTextarea {
		kind = kit.KindText
	}
	return kit.TextField(ctx, kit.TextFieldOpts{Common: c, Label: f.Label, Value: value, Kind: kind, Multiline: f.Kind == FieldTextarea, Placeholder: f.Placeholder,
		Required: f.Required, MaxLength: f.MaxLength, Autocomplete: f.Autocomplete, Revealable: f.Kind == FieldPassword, Invalid: invalid, Error: why, OnInput: changed})
}
