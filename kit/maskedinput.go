package kit

import (
	"context"
	"strings"
	"unicode"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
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
	raw := func(s string) string {
		var b strings.Builder
		for _, r := range s {
			if unicode.IsDigit(r) || unicode.IsLetter(r) {
				b.WriteRune(r)
			}
		}
		return b.String()
	}
	format := func(s string) string {
		return maskedFormat(o.Mask, raw(s))
	}
	label := []h.Item{cLabel.Sheet(), h.HtmlFor(id), o.Label.Node(ctx)}
	completed := maskComplete(o.Mask, o.Value.Peek())
	items := []h.Item{cInput.Sheet(), h.ID(id), o.SizeAttr(), h.Type("text"), h.BindValueFn(func(t *rx.Track) string { return format(o.Value.Get(t)) }, func(s string) {
		v := maskedValue(o.Mask, raw(s))
		o.Value.Set(v)
		emit(o.OnInput, v)
		full := maskComplete(o.Mask, v)
		if full && !completed {
			emit(o.OnComplete, v)
		}
		completed = full
	}), h.Attr("inputmode", maskInputMode(o.Mask)), h.Attr("dir", "ltr"), h.AutoComplete("off"), h.Attr("spellcheck", "false"), h.Name(o.Name)}
	if o.Name == "" {
		items = items[:len(items)-1]
	}
	if !o.Placeholder.Zero() {
		items = append(items, o.Placeholder.Attr(ctx, "placeholder"))
	}
	if o.Required {
		items = append(items, h.Required(true))
	}
	items = append(items, o.disabledItems()...)
	return o.Themed(h.Div(cField.Sheet(), h.Label(label...), h.Input(items...), descNode(ctx, id, o.Common)), true)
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
