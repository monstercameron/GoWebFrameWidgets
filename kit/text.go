package kit

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// Text is a string that is a literal, a localized catalogue message, or a
// reactive value computed from signals.
type Text struct {
	key, lit string
	args     []i18n.Arg
	fn       rx.Getter[string]
}

// Msg references a catalogue message by key.
func Msg(key string, args ...i18n.Arg) Text { return Text{key: key, args: args} }

// Lit is a literal, untranslated string.
func Lit(s string) Text { return Text{lit: s} }

// Fn is a reactive string computed from signals; it is not translated.
func Fn(get rx.Getter[string]) Text { return Text{fn: get} }

// Zero reports whether the text is unset.
func (t Text) Zero() bool { return t.key == "" && t.lit == "" && t.fn == nil }

// Getter returns a reactive string that follows the active locale.
func (t Text) Getter(ctx context.Context) rx.Getter[string] {
	if t.fn != nil {
		return t.fn
	}
	if t.key == "" {
		s := t.lit
		return func(*rx.Track) string { return s }
	}
	return i18n.BindT(ctx, t.key, t.args...)
}

// Resolve returns the string for the current locale (not reactive).
func (t Text) Resolve(ctx context.Context) string {
	if t.fn != nil {
		return t.fn(rx.Untracked())
	}
	if t.key == "" {
		return t.lit
	}
	return i18n.T(ctx, t.key, t.args...)
}

// Node renders the text as a reactive text node.
func (t Text) Node(ctx context.Context) h.Node { return h.Text(t.Getter(ctx)) }

// Attr renders the text as a reactive attribute.
func (t Text) Attr(ctx context.Context, name string) h.Item { return h.BindAttr(name, t.Getter(ctx)) }

// same reports whether two texts are the same literal or catalogue key.
func (t Text) same(u Text) bool {
	return t.key == u.key && t.lit == u.lit && t.fn == nil && u.fn == nil
}
