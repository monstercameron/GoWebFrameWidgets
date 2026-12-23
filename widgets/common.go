package widgets

import (
	"context"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// DefaultPortal is where overlays render unless an option says otherwise. A page
// without that element gets them at the end of the body.
const DefaultPortal = "#modal-root"

// Tone is the meaning a widget's colour carries. It always comes with a glyph or
// words too, so colour is never the only signal.
type Tone string

// The tones.
const (
	ToneNeutral Tone = ""
	ToneInfo    Tone = "info"
	ToneSuccess Tone = "success"
	ToneWarning Tone = "warning"
	ToneDanger  Tone = "danger"
)

func (t Tone) glyph() string {
	switch t {
	case ToneSuccess:
		return "\u2713"
	case ToneWarning:
		return "!"
	case ToneDanger:
		return "\u00d7"
	}
	return "i"
}

func (t Tone) attr() h.Item {
	if t == ToneNeutral {
		return h.Attr("data-tone", "neutral")
	}
	return h.Attr("data-tone", string(t))
}

// Action is a button that belongs to a widget: a dialog's confirm, a panel's
// header button, an alert's retry.
type Action struct {
	ID       string // reported to OnAction
	Label    kit.Text
	Icon     string                       // a glyph, drawn as text; for a drawn icon use Leading with Icon
	Leading  func(context.Context) h.Node // an icon drawn by the caller, such as an SVG, in place of Icon
	Href     string                       // makes it a link, which for a path in the app goes through the router
	Variant  kit.Variant                  // kit.Primary by default
	Disabled rx.Getter[bool]
	Busy     rx.Getter[bool]
	Keep     bool     // leave a dialog, drawer or popover open after it
	Form     string   // the id of a form this button submits; it is a submit button, and Keep is implied
	Attrs    []h.Item // extra attributes of the button, such as a test id
	OnClick  func()
}

// actions renders the buttons. close, when given, runs after an action that does
// not Keep the surface open; report receives the action's ID.
func actions(ctx context.Context, list []Action, c kit.Common, close func(), report func(string)) []h.Item {
	items := make([]h.Item, 0, len(list))
	for _, a := range list {
		a := a
		disabled := c.Disabled
		if a.Disabled != nil {
			disabled = func(t *rx.Track) bool { return c.IsDisabled(t) || a.Disabled(t) }
		}
		spinner := kit.SpinnerNone
		if a.Busy != nil {
			spinner = kit.SpinnerRing
		}
		extra := a.Attrs
		kind := kit.TypeButton
		if a.Form != "" {
			extra = append(append([]h.Item{}, extra...), h.Attr("form", a.Form))
			kind, a.Keep = kit.TypeSubmit, true
		}
		checkGlyph(a.Icon)
		items = append(items, kit.Button(ctx, kit.ButtonOpts{
			Common:  kit.Common{Size: c.Size, SizeFn: c.SizeFn, Disabled: disabled, Attrs: extra},
			Label:   a.Label,
			Icon:    a.Icon,
			Leading: a.Leading,
			Href:    a.Href,
			Variant: a.Variant,
			Busy:    a.Busy,
			Spinner: spinner,
			Type:    kind,
			OnClick: func() {
				if a.OnClick != nil {
					a.OnClick()
				}
				if report != nil {
					report(a.ID)
				}
				if close != nil && !a.Keep {
					close()
				}
			},
		}))
	}
	return items
}

// inner is what the controls inside a widget inherit from it.
func inner(c kit.Common) kit.Common {
	motion := kit.Motion{Speed: c.Motion.Speed}
	// Nested controls inherit timing and opt-out, never the parent's
	// entrance or replay trigger.
	if c.Motion.Preset == kit.MotionNone {
		motion.Preset = kit.MotionNone
	}
	return kit.Common{Size: c.Size, SizeFn: c.SizeFn, Disabled: c.Disabled, Motion: motion}
}

// smaller is inner for the secondary buttons of a surface, such as close.
func smaller(c kit.Common) kit.Common {
	return kit.Common{Size: kit.SizeSm, Disabled: c.Disabled, Motion: inner(c).Motion}
}

// box is the attributes every widget's outer element carries.
func box(ctx context.Context, c kit.Common, id string, style h.Item) []h.Item {
	items := []h.Item{style, h.ID(id), c.SizeAttr()}
	if c.Disabled != nil {
		items = append(items, h.BindAttr("data-disabled", flag(c.Disabled)))
	}
	if !c.AriaLabel.Zero() {
		items = append(items, c.AriaLabel.Attr(ctx, "aria-label"))
	}
	if !c.Description.Zero() {
		items = append(items, h.Aria("describedby", id+"-desc"))
	}
	items = append(items, c.MotionItems()...)
	return append(items, c.Attrs...)
}

// hint is the visible description, when there is one.
func hint(ctx context.Context, c kit.Common, id string) h.Node {
	if c.Description.Zero() {
		return h.Fragment()
	}
	return h.P(hintStyle.Sheet(), h.ID(id+"-desc"), c.Description.Node(ctx))
}

// warn reports options that cannot work as written. Call it under ds.Dev.
func warn(widget string, c kit.Common, problems []string) {
	if c.ID != "" {
		widget += " " + strconv.Quote(c.ID)
	}
	for _, p := range append(c.Problems(), problems...) {
		ds.Warn("widgets." + widget + ": " + p + ".")
	}
	ds.CheckIDs()
}

func flag(get rx.Getter[bool]) rx.Getter[string] {
	return func(t *rx.Track) string { return strconv.FormatBool(get != nil && get(t)) }
}

// signal returns s, or a new signal holding def when the caller gave none.
func signal[T comparable](s *rx.Signal[T], def T) *rx.Signal[T] {
	if s == nil {
		return rx.New(def)
	}
	return s
}

// perLocale rebuilds a widget when the language changes, for the accessible
// models that copy their labels once (FRAMEWORK_ERRORS.md FW-004).
func perLocale(ctx context.Context, build func(context.Context) h.Node) h.Node {
	locale := i18n.Locale(ctx)
	return h.ForSlice(func(t *rx.Track) []string { return []string{locale(t)} },
		func(code string) string { return code },
		func(a, b string) bool { return a == b },
		func(ctx context.Context, _ rx.Read[string], _ rx.Read[int]) h.Node { return build(ctx) })
}

// sliceSignal is signal for lists, which compare element by element.
func sliceSignal[T comparable](s *rx.Signal[[]T]) *rx.Signal[[]T] {
	if s == nil {
		return rx.NewEqual([]T(nil), slices.Equal[[]T])
	}
	return s
}

// heading is an h1 to h6 at level, 3 when unset.
func heading(level int, items ...h.Item) h.Node {
	if level < 1 || level > 6 {
		level = 3
	}
	return h.Elem("h"+strconv.Itoa(level), items...)
}

// glyph is a decorative symbol, hidden from assistive technology.
func glyph(s string, items ...h.Item) h.Node {
	checkGlyph(s)
	return h.Span(append(items, h.Aria("hidden", "true"), h.T(s))...)
}

// rtl reports whether the page reads right to left.
func rtl(ctx context.Context) bool { return i18n.Dir(i18n.Locale(ctx)(rx.Untracked())) == "rtl" }

// when renders body only while cond holds.
func when(cond bool, body func() h.Node) h.Node {
	if !cond {
		return h.Fragment()
	}
	return body()
}

// text renders t as a node, and nothing when it is unset.
func text(ctx context.Context, t kit.Text, tag string, items ...h.Item) h.Node {
	if t.Zero() {
		return h.Fragment()
	}
	return h.Elem(tag, append(items, t.Node(ctx))...)
}

// content runs a body builder, which may be nil.
func content(ctx context.Context, body func(context.Context) h.Node) h.Node {
	if body == nil {
		return h.Fragment()
	}
	return body(ctx)
}
