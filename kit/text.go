package kit

import (
	"context"
	"strconv"
	"strings"
	"sync"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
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

// Lits is a literal for each of the strings, for the label lists that charts
// and lists take.
func Lits(s ...string) []Text {
	out := make([]Text, len(s))
	for i, v := range s {
		out[i] = Lit(v)
	}
	return out
}

// Fn is a reactive string computed from signals; it is not translated.
func Fn(get rx.Getter[string]) Text { return Text{fn: get} }

// Zero reports whether the text is unset.
func (t Text) Zero() bool { return t.key == "" && t.lit == "" && t.fn == nil }

// Literal returns the string of a literal text. It reports false for a
// catalogue key, a computed text and an unset one, so a caller can compare
// only what it can know.
func (t Text) Literal() (string, bool) {
	if t.key != "" || t.fn != nil || t.lit == "" {
		return "", false
	}
	return t.lit, true
}

// Getter returns a reactive string that follows the active locale.
func (t Text) Getter(ctx context.Context) rx.Getter[string] {
	if t.fn != nil {
		return t.fn
	}
	if t.key == "" {
		s := t.lit
		return func(*rx.Track) string { return s }
	}
	get := i18n.BindT(ctx, t.key, t.args...)
	return func(tr *rx.Track) string { return shownText(t.key, get(tr), t.args) }
}

// Resolve returns the string for the current locale (not reactive).
func (t Text) Resolve(ctx context.Context) string {
	if t.fn != nil {
		return t.fn(rx.Untracked())
	}
	if t.key == "" {
		return t.lit
	}
	return shownText(t.key, i18n.T(ctx, t.key, t.args...), t.args)
}

// fallbacks are the catalogues that stand in, in English, for keys an app has
// not merged, by key prefix.
var fallbacks = map[string]func() map[string]string{"kit.": sync.OnceValue(CatalogEN)}

// Fallback lets the English text of a package's catalogue stand in for its keys
// under prefix when the app has not merged it, so the screen shows words and not
// keys. Call it from an init function. The English catalogue is read once,
// on first use, so a missing bundle does not rebuild it for every label.
func Fallback(prefix string, catalog func(locale string) map[string]string) {
	fallbacks[prefix] = sync.OnceValue(func() map[string]string { return catalog("en") })
}

// shownText is what a catalogue lookup puts on screen. A missing message gives
// back its key; the fallback catalogue's English text stands in for it.
func shownText(key, got string, args []i18n.Arg) string {
	got = checkKey(key, got)
	if got != key {
		return got
	}
	for prefix, catalog := range fallbacks {
		if !strings.HasPrefix(key, prefix) {
			continue
		}
		if s, ok := catalog()[key]; ok {
			for _, a := range args {
				s = strings.ReplaceAll(s, "{"+a.Key+"}", a.Value)
			}
			return s
		}
	}
	return got
}

// checkKey warns when a catalogue lookup gave back the key, which is what a
// missing message looks like.
func checkKey(key, got string) string {
	if ds.Dev && got == key {
		ds.Warn("kit.Msg(" + strconv.Quote(key) + "): no message for this key in the bundle. Add it to the catalogue in every locale.")
	}
	return got
}

// Node renders the text as a reactive text node.
func (t Text) Node(ctx context.Context) h.Node { return h.Text(t.Getter(ctx)) }

// Attr renders the text as a reactive attribute.
func (t Text) Attr(ctx context.Context, name string) h.Item { return h.BindAttr(name, t.Getter(ctx)) }

// same reports whether two texts are the same literal or catalogue key.
func (t Text) same(u Text) bool {
	return t.key == u.key && t.lit == u.lit && t.fn == nil && u.fn == nil
}
