package kit

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// PinInputOpts parameterises PinInput.
type PinInputOpts struct {
	Common
	Label        Text
	Name         string             // submits one canonical value for the whole code
	Value        *rx.Signal[string] // the characters entered so far, without gaps
	Length       int                // number of cells; 0 means 6
	GroupSize    int                // visual group width; 0 means one group
	Separator    string             // visual separator; empty uses no separator
	Alphanumeric bool               // letters and digits; otherwise digits only
	Mask         bool               // hide what is typed, like a password
	Required     bool
	Invalid      rx.Getter[bool]
	Error        Text
	OnChange     func(string) // called when the canonical value changes; rejected and repeated values do not call it
	OnComplete   func(string) // called when an incomplete code becomes complete; replacing a complete code does not call it
}

// PinInput renders a one-time code as one cell per character. Typing moves on
// to the next cell, Backspace goes back, the arrow keys, Home and End move
// between cells, and pasting a whole code fills them all. The group is always
// left to right, because a code is read in that order in every language.
func PinInput(ctx context.Context, o PinInputOpts) h.Node {
	if ds.Dev {
		warn("PinInput", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New("")
	}
	n := o.Length
	if n <= 0 {
		n = 6
	}
	id := o.ElementID(ctx, "pin")
	labelID := id + "-label"
	refs := make([]h.ElRef, n)
	allowed := func(r rune) bool {
		if r >= '0' && r <= '9' {
			return true
		}
		if r >= '\u0660' && r <= '\u0669' {
			r -= '\u0660' - '0'
		}
		if r >= '\u06f0' && r <= '\u06f9' {
			r -= '\u06f0' - '0'
		}
		if r >= '0' && r <= '9' {
			return true
		}
		return o.Alphanumeric && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z')
	}
	clean := func(s string) []rune {
		out := make([]rune, 0, len(s))
		for _, r := range s {
			if o.Separator != "" && string(r) == o.Separator {
				continue
			}
			if r >= '\u0660' && r <= '\u0669' {
				r -= '\u0660' - '0'
			}
			if r >= '\u06f0' && r <= '\u06f9' {
				r -= '\u06f0' - '0'
			}
			if r == ' ' || r == '-' || r == '\u2010' || r == '\u2011' || r == '\u2013' || r == '\u2014' {
				continue
			}
			if allowed(r) {
				out = append(out, r)
			}
		}
		return out
	}
	// The value is kept clean, so a value set by code cannot show a character
	// the cells would refuse.
	current := func() []rune {
		r := clean(o.Value.Peek())
		if len(r) > n {
			r = r[:n]
		}
		return r
	}
	write := func(r []rune) {
		s := string(r)
		if s == o.Value.Peek() {
			return
		}
		wasComplete := len(current()) == n
		o.Value.Set(s)
		emit(o.OnChange, s)
		full := len(r) == n
		if full && !wasComplete {
			emit(o.OnComplete, s)
		}
	}
	focus := func(i int) { refs[min(max(i, 0), n-1)].Focus() }

	// typed handles what a cell holds after an edit: nothing (deleted), one
	// character, or a pasted run that fills this cell and the ones after it.
	typed := func(i int, raw string) {
		cur := current()
		got := clean(raw)
		old := ""
		if i < len(cur) {
			old = string(cur[i])
		}
		switch {
		case len(got) == 0:
			if i < len(cur) {
				write(append(append([]rune{}, cur[:i]...), cur[i+1:]...))
			}
		case len(got) == 2 && old != "" && (string(got[0]) == old || string(got[1]) == old):
			// One more character typed into a full cell replaces it.
			ch := got[1]
			if string(got[0]) != old {
				ch = got[0]
			}
			next := append([]rune{}, cur...)
			next[i] = ch
			write(next)
			focus(i + 1)
		default:
			// A pasted run replaces from this cell on; a single character
			// replaces or fills this cell.
			next := append([]rune{}, cur[:min(i, len(cur))]...)
			next = append(next, got...)
			if len(got) == 1 && i < len(cur) {
				next = append(next, cur[i+1:]...)
			}
			if len(next) > n {
				next = next[:n]
			}
			write(next)
			focus(min(i+len(got), n-1))
		}
	}

	name := o.Label.Getter(ctx)
	kind := "text"
	if o.Mask {
		kind = "password"
	}
	cells := make([]h.Item, 0, n+4)
	cells = append(cells, cPinRow.Sheet(), h.Role("group"), h.Aria("labelledby", labelID), h.Attr("dir", "ltr"))
	if !o.AriaLabel.Zero() {
		cells = append(cells, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	cells = append(cells, describedBy(id, o.Common, o.Invalid != nil && !o.Error.Zero()))
	for i := range n {
		i := i
		cell := Msg("kit.cell", i18n.Int("index", i+1), i18n.Int("count", n)).Getter(ctx)
		in := []h.Item{cPin.Sheet(), h.ID(id + "-" + strconv.Itoa(i)), h.Type(kind), o.SizeAttr(), h.Ref(&refs[i]),
			h.Attr("inputmode", map[bool]string{true: "text", false: "numeric"}[o.Alphanumeric]),
			h.Attr("autocomplete", "one-time-code"), h.Attr("autocapitalize", "off"), h.Attr("spellcheck", "false"),
			h.BindAttr("aria-label", func(t *rx.Track) string { return name(t) + " " + cell(t) }),
			h.BindValueFn(func(t *rx.Track) string {
				if r := clean(o.Value.Get(t)); i < len(r) && i < n {
					return string(r[i])
				}
				return ""
			}, func(raw string) { typed(i, raw) }),
			h.OnFocus(func(h.Event) { refs[i].Select() }),
			h.OnKeyDown(func(e h.Event) {
				if e.CtrlKey() || e.MetaKey() || e.AltKey() {
					return
				}
				switch e.Key() {
				case "Backspace":
					// An empty cell has nothing to delete: take back the one before.
					if cur := current(); i >= len(cur) && i > 0 {
						write(cur[:len(cur)-1])
						focus(i - 1)
						e.PreventDefault()
					}
				case "ArrowLeft":
					focus(i - 1)
				case "ArrowRight":
					focus(i + 1)
				case "Home":
					focus(0)
				case "End":
					focus(n - 1)
				default:
					return
				}
				e.PreventDefault()
			})}
		if o.Required {
			in = append(in, h.Required(true))
		}
		if o.Invalid != nil {
			in = append(in, h.BindAttr("aria-invalid", boolStr(o.Invalid)))
		}
		in = append(in, o.disabledItems()...)
		if i == 0 {
			in = append(in, o.Attrs...)
		}
		cells = append(cells, h.Input(in...))
		if o.GroupSize > 0 && (i+1)%o.GroupSize == 0 && i+1 < n && o.Separator != "" {
			cells = append(cells, h.Span(cPinSep.Sheet(), h.Aria("hidden", "true"), h.T(o.Separator)))
		}
	}
	if o.Name != "" {
		cells = append(cells, h.Input(h.Type("hidden"), h.Name(o.Name), h.BindValue(o.Value)))
	}
	label := []h.Item{cLabel.Sheet(), h.ID(labelID), o.Label.Node(ctx)}
	if o.Required {
		label = append(label, h.Span(cReq.Sheet(), h.Aria("hidden", "true"), h.T(" *")), h.Span(ds.SrOnly, Msg("kit.required").Node(ctx)))
	}
	complete := func(t *rx.Track) bool { return len(clean(o.Value.Get(t))) >= n }
	return o.Themed(h.Div(append([]h.Item{cField.Sheet(), h.Span(label...), h.Div(cells...), descNode(ctx, id, o.Common), errorRegion(ctx, id, o.Invalid, o.Error, o.Common), feedback.Enter(o.Common, complete, "scale")}, o.MotionItems()...)...), false)
}

var (
	cPinRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; gap: var(--fw-space-xs); min-width: 0"))
	}}
	cPin = ds.Lazy{Build: func() css.Sheet {
		return touchSheet(css.Decls("flex: 0 1 var(--fw-size-pin); min-width: var(--c-icon); width: var(--fw-size-pin); max-width: 100%; min-height: var(--c-icon); padding: var(--fw-space-xs) 0; text-align: center; font-family: var(--fw-font-code); font-size: var(--fw-text-xl); font-weight: var(--fw-weight-semibold); color: var(--fw-fg); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); outline: none"),
			motion(css.Transition("var(--fw-transition-focus)")),
			pointerHover(css.Decls("border-color: var(--fw-fg)")),
			css.Focus(css.Decls("border-color: var(--fw-focus); box-shadow: var(--fw-focus-halo)")),
			css.AttrSel(`[aria-invalid="true"]`, css.Decls("border-color: var(--fw-red)")),
			css.Disabled(css.Decls(ctlDisabled+"; border-color: var(--fw-border-strong)")))
	}}
)

var cPinSep = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("align-self: center; color: var(--fw-muted); font-family: var(--fw-font-code)"))
}}
