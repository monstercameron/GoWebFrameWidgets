package kit

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// MaskedInputOpts configures an input whose display is formatted from a raw value.
type MaskedInputOpts struct {
	Common
	Label       Text
	Name        string
	Value       *rx.Signal[string]
	Mask        string // 9 accepts a digit, A accepts a letter, and other runes are literals
	Placeholder Text
	Required    bool
	OnInput     func(raw string)
	OnComplete  func(raw string)
}

// MaskedInput renders an input with a typed mask. Its signal and callbacks contain
// only accepted characters; the submitted value is canonical and unformatted.
func MaskedInput(ctx context.Context, o MaskedInputOpts) h.Node {
	if o.Value == nil {
		o.Value = rx.New("")
	}
	id := o.ElementID(ctx, "masked")
	label := []h.Item{cLabel.Sheet(), h.HtmlFor(id), o.Label.Node(ctx)}
	ref := &h.ElRef{}
	// Reapply formatting even when a rejected keystroke leaves the raw
	// signal unchanged. During IME composition the browser owns the draft.
	display := rx.NewEqual("", func(a, b string) bool { return false })
	rx.WatchSync(ctx, func(t *rx.Track) { display.Set(maskedFormat(o.Mask, o.Value.Get(t))) })
	composing := false
	edit := func(e h.Event) {
		if composing || e.IsComposing() {
			return
		}
		value := e.Value()
		sel, ok := ref.Selection()
		raw := maskedValue(o.Mask, value)
		old := o.Value.Peek()
		if raw != old {
			o.Value.Set(raw)
			emit(o.OnInput, raw)
			if !maskComplete(o.Mask, old) && maskComplete(o.Mask, raw) {
				emit(o.OnComplete, raw)
			}
		} else if value != display.Peek() {
			display.Set(maskedFormat(o.Mask, raw))
		}
		if ok {
			// Selection offsets use UTF-16, even for non-BMP letters.
			pos := maskedCaret(o.Mask, value, sel.Start)
			rx.AfterCommit(ctx, func() {
				if o.Value.Peek() == raw {
					ref.SetSelection(h.TextSelection{Start: pos, End: pos})
				}
			})
		}
	}
	items := []h.Item{cInput.Sheet(), h.ID(id), h.Ref(ref), o.SizeAttr(), h.Type("text"),
		h.BindValueFn(display.Get, nil), h.OnInput(edit),
		h.On("compositionstart", func(h.Event) { composing = true }),
		h.On("compositionend", func(e h.Event) { composing = false; edit(e) }),
		h.OnKeyDown(func(e h.Event) {
			if composing || e.IsComposing() || e.CtrlKey() || e.MetaKey() || e.AltKey() || (e.Key() != "Backspace" && e.Key() != "Delete") {
				return
			}
			if sel, ok := ref.Selection(); ok && sel.Start == sel.End {
				if next := maskDeletion(o.Mask, display.Peek(), sel.Start, e.Key() == "Backspace"); next != sel {
					ref.SetSelection(next)
				}
			}
		}),
		h.Attr("inputmode", maskInputMode(o.Mask)), h.Attr("dir", "ltr"), h.AutoComplete("off"), h.Attr("spellcheck", "false")}
	if !o.Placeholder.Zero() {
		items = append(items, o.Placeholder.Attr(ctx, "placeholder"))
	}
	if o.Required {
		items = append(items, h.Required(true))
	}
	items = append(items, o.disabledItems()...)
	field := []h.Item{h.Input(items...)}
	if o.Name != "" {
		field = append(field, h.Input(h.Type("hidden"), h.Name(o.Name), h.BindValueFn(o.Value.Get, nil), h.DisabledIf(o.IsDisabled)))
	}
	parts := []h.Item{cField.Sheet(), h.Label(label...)}
	parts = append(parts, field...)
	parts = append(parts, descNode(ctx, id, o.Common))
	parts = append(parts, feedback.Enter(o.Common, func(t *rx.Track) bool { return maskComplete(o.Mask, o.Value.Get(t)) }, "scale"))
	parts = append(parts, o.MotionItems()...)
	return o.Themed(h.Div(parts...), true)
}

func maskedFormat(mask, value string) string {
	rs := []rune(value)
	var b strings.Builder
	j := 0
	for _, m := range mask {
		if m != '9' && m != 'A' {
			if j < len(rs) {
				b.WriteRune(m)
			}
			continue
		}
		for j < len(rs) && !maskAccept(m, rs[j]) {
			j++
		}
		if j >= len(rs) {
			break
		}
		b.WriteRune(rs[j])
		j++
	}
	return b.String()
}

func maskedValue(mask, value string) string {
	rs := []rune(value)
	out := make([]rune, 0, len(rs))
	j := 0
	for _, m := range mask {
		if m != '9' && m != 'A' {
			continue
		}
		for j < len(rs) && !maskAccept(m, rs[j]) {
			j++
		}
		if j == len(rs) {
			break
		}
		out = append(out, rs[j])
		j++
	}
	return string(out)
}

func maskAccept(kind, r rune) bool {
	if kind == '9' {
		return unicode.IsDigit(r)
	}
	return unicode.IsLetter(r)
}
func maskInputMode(mask string) string {
	for _, r := range mask {
		if r == 'A' {
			return "text"
		}
	}
	return "numeric"
}
func maskComplete(mask, value string) bool {
	n := 0
	for _, r := range mask {
		if r == '9' || r == 'A' {
			n++
		}
	}
	return n > 0 && len([]rune(value)) >= n
}

// maskedCaret counts accepted slots before the caret and then counts the
// formatted code units. A middle edit must not jump to the end of the field.
func maskedCaret(mask, text string, offset int) int {
	prefix := text
	for i, r := range text {
		offset -= utf16.RuneLen(r)
		if offset < 0 {
			prefix = text[:i]
			break
		}
	}
	return len(utf16.Encode([]rune(maskedFormat(mask, maskedValue(mask, prefix)))))
}

// maskDeletion extends a native deletion across a separator so the browser
// deletes one editable character and keeps its own undo history.
func maskDeletion(mask, display string, caret int, backward bool) h.TextSelection {
	sel := h.TextSelection{Start: caret, End: caret}
	pattern := []rune(mask)
	offset, lastSlot := 0, 0
	for i, r := range []rune(display) {
		if i >= len(pattern) {
			break
		}
		next := offset + utf16.RuneLen(r)
		slot := pattern[i] == '9' || pattern[i] == 'A'
		if backward && next == caret && !slot {
			sel.Start = lastSlot
			break
		}
		if !backward && offset >= caret && slot {
			if offset > caret {
				sel.End = next
			}
			break
		}
		if slot {
			lastSlot = offset
		}
		offset = next
	}
	return sel
}
