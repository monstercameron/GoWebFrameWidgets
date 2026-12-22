package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// The suggestions under an ExpressionEditor's field: one listbox in the page
// that both the field and the list itself can drive. While a word is being
// typed the arrow keys move a highlight from the field, which keeps the focus
// (aria-activedescendant). The list is also one tab stop, so it can be reached,
// scrolled and used on its own. The field keeps its textbox role: HTML allows a
// textarea no other, and a combobox is a single line.

var expressionList = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: relative; box-sizing: border-box; min-width: 0; max-height: var(--fw-size-popup); overflow-y: auto; padding: var(--fw-space-2xs); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm)"), ds.FocusRing)
}}

var expressionGroup = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: block; padding: var(--fw-space-xs) var(--fw-space-sm); color: var(--fw-fg-soft); font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold); overflow-wrap: anywhere"))
}}

var expressionOption = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: baseline; align-content: center; column-gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-xs) var(--fw-space-sm); border-radius: var(--fw-radius-sm); cursor: pointer; overflow-wrap: anywhere"),
		pointerHover(css.Decls("background: var(--fw-subtle-hover)")),
		css.AttrSel(`[aria-selected="true"]`, css.Decls("background: var(--fw-subtle-hover); outline: var(--fw-line-focus); outline-offset: calc(-1 * var(--fw-focus-width))")),
		css.AttrSel(`[aria-disabled="true"]`, css.Decls(disabledLook)), ds.Touch())
}}

// The soft ink, not the muted one: it also has to read on a highlighted option.
var expressionNote = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("color: var(--fw-fg-soft); font-size: var(--fw-text-sm)"))
}}

// expressionSuggestion is one variable on offer. The position runs through all
// groups, in the order the arrow keys take.
type expressionSuggestion struct {
	key  string
	pos  int
	item ExpressionIdentifier
}

type expressionSuggestionGroup struct {
	name  string
	items []expressionSuggestion
}

// expressionShown is the part of the variables that is on screen.
type expressionShown struct {
	groups  []expressionSuggestionGroup
	flat    []expressionSuggestion
	matches int // every match, the hidden ones included
}

func (s expressionShown) index(key string) int {
	return slices.IndexFunc(s.flat, func(r expressionSuggestion) bool { return r.key == key })
}

// expressionSuggest finds the variables that match query. With a limit the best
// matches stay: names that begin with the query, then names that contain it,
// then groups. What is left keeps the order it was given in, under its group.
func expressionSuggest(items []ExpressionIdentifier, query string, limit int, valid func(string) bool) expressionShown {
	query = strings.ToLower(strings.TrimSpace(query))
	const ranks = 3
	var found [ranks][]int
	total := 0
	for i, item := range items {
		if !valid(item.ID) {
			continue
		}
		if r := expressionRank(item, query); r >= 0 {
			found[r] = append(found[r], i)
			total++
		}
	}
	picked := make([]int, 0, total)
	for _, indexes := range found {
		picked = append(picked, indexes...)
	}
	if limit > 0 && len(picked) > limit {
		picked = picked[:limit]
	}
	slices.Sort(picked)

	out := expressionShown{matches: total}
	uses := make(map[string]int, len(picked))
	at := make(map[string]int)
	for _, i := range picked {
		item := items[i]
		// The same variable may be listed under two groups.
		key := item.ID
		if n := uses[item.ID]; n > 0 {
			key += "\x00" + strconv.Itoa(n)
		}
		uses[item.ID]++
		g, ok := at[item.Group]
		if !ok {
			g = len(out.groups)
			at[item.Group] = g
			out.groups = append(out.groups, expressionSuggestionGroup{name: item.Group})
		}
		out.groups[g].items = append(out.groups[g].items, expressionSuggestion{key: key, item: item})
	}
	for _, g := range out.groups {
		for i := range g.items {
			g.items[i].pos = len(out.flat)
			out.flat = append(out.flat, g.items[i])
		}
	}
	return out
}

// expressionRank is how well a variable matches a lower-case query: 0 is best,
// -1 is no match.
func expressionRank(item ExpressionIdentifier, query string) int {
	id, name := strings.ToLower(item.ID), strings.ToLower(item.Name)
	switch {
	case strings.HasPrefix(id, query) || strings.HasPrefix(name, query):
		return 0
	case strings.Contains(id, query) || strings.Contains(name, query):
		return 1
	case strings.Contains(strings.ToLower(item.Group), query):
		return 2
	}
	return -1
}

func expressionWordRune(r rune) bool {
	return r == '_' || r == '.' || unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r)
}

// expressionWordStart is where the word that ends at the caret begins.
func expressionWordStart(s string, caret int) int {
	for caret > 0 {
		r, size := utf8.DecodeLastRuneInString(s[:caret])
		if !expressionWordRune(r) {
			break
		}
		caret -= size
	}
	return caret
}

// expressionComplete puts token, the text of the variable id, at a UTF-8 byte
// range. At a bare caret it replaces the word being typed: the one the
// suggestions were filtered by, or one that a "$", a "${" or the beginning of
// the token's own form already marks as a variable, or the first words of a
// token that has more than one. The returned caret is after the token.
func expressionComplete(s string, start, end int, query, token, id string) (string, int) {
	start = expressionClampBoundary(s, start)
	end = max(start, expressionClampBoundary(s, end))
	if start == end {
		word := expressionWordStart(s, start)
		opener, closer := "", ""
		if i := strings.Index(token, id); i >= 0 {
			opener, closer = token[:i], token[i+len(id):]
		}
		mark := expressionMark(s[:word], opener)
		typed := expressionTyped(s[:start], token)
		if typed <= start-word+len(mark) {
			typed = 0
		}
		if typed > 0 || mark != "" || query != "" && s[word:start] == query {
			for end < len(s) {
				r, size := utf8.DecodeRuneInString(s[end:])
				if !expressionWordRune(r) {
					break
				}
				end += size
			}
			// A form that was opened may be closed already.
			if typed > 0 {
				end += expressionTail(s[end:], token)
				return s[:start-typed] + token + s[end:], start - typed + len(token)
			}
			if mark == opener && opener != "" && strings.HasPrefix(s[end:], closer) {
				end += len(closer)
			} else if mark == "${" && strings.HasPrefix(s[end:], "}") {
				end++
			}
			start = word - len(mark)
		}
	}
	return s[:start] + token + s[end:], start + len(token)
}

// expressionTyped is the length of the longest beginning of token, short of all
// of it, that before ends with in any case: "net in" for "net income".
func expressionTyped(before, token string) int {
	for n := min(len(token)-1, len(before)); n > 0; n-- {
		at := len(before) - n
		if !utf8.RuneStart(token[n]) || !utf8.RuneStart(before[at]) || !strings.EqualFold(before[at:], token[:n]) {
			continue
		}
		first, _ := utf8.DecodeRuneInString(token)
		if expressionWordRune(first) && expressionWordStart(before, at) != at {
			continue // the end of a longer word
		}
		return n
	}
	return 0
}

// expressionTail is how much of after closes the form of token already.
func expressionTail(after, token string) int {
	if tail := token[strings.LastIndexFunc(token, expressionWordRune)+1:]; strings.HasPrefix(after, tail) {
		return len(tail)
	}
	return 0
}

// expressionMark is the longest sign of a variable at the end of before.
func expressionMark(before, opener string) string {
	mark := ""
	for n := len(opener); n > 0; n-- {
		if strings.HasSuffix(before, opener[:n]) {
			mark = opener[:n]
			break
		}
	}
	for _, sign := range [...]string{"${", "$"} {
		if len(sign) > len(mark) && strings.HasSuffix(before, sign) {
			mark = sign
		}
	}
	return mark
}

// expressionView is what the list was asked to show. open asks for it before
// anything is typed.
type expressionView struct {
	query string
	open  bool
}

// expressionCompleter keeps the suggestions of one editor.
type expressionCompleter struct {
	ctx          context.Context
	id           string
	field        *h.ElRef
	snapshot     func() expressionSnapshot
	insert       func(ExpressionIdentifier, string) // the variable and the word it completes
	isDisabled   rx.Getter[bool]
	suggestEmpty bool

	view   *rx.Signal[expressionView]
	active *rx.Signal[string] // the highlighted suggestion's key
	shown  *rx.Memo[expressionShown]
	list   h.ElRef
	seen   expressionSnapshot // the draft and caret the view was made for
	typing bool               // the arrow keys belong to the list, not to the caret
}

func newExpressionCompleter(ctx context.Context, o ExpressionEditorOpts, id string, field *h.ElRef, snapshot func() expressionSnapshot) *expressionCompleter {
	identifiers := o.IdentifiersFn
	if identifiers == nil {
		identifiers = rx.Const(o.Identifiers)
	}
	c := &expressionCompleter{ctx: ctx, id: id, field: field, snapshot: snapshot, isDisabled: o.IsDisabled,
		suggestEmpty: o.SuggestEmpty == nil || *o.SuggestEmpty,
		view:         rx.New(expressionView{}), active: rx.New("")}
	c.shown = rx.NewMemoEqual(ctx, func(a, b expressionShown) bool { return false }, func(t *rx.Track) expressionShown {
		v := c.view.Get(t)
		if v.query == "" && !v.open && !c.suggestEmpty {
			return expressionShown{}
		}
		return expressionSuggest(identifiers(t), v.query, o.MaxSuggestions, o.validID)
	})
	return c
}

// follow filters the list by the word at the caret. typed says that the user
// changed the draft; moving the caret alone never opens a closed list, which
// would make the page jump, and gives the arrow keys back to the caret.
func (c *expressionCompleter) follow(typed bool) {
	cur := c.snapshot()
	if !typed && cur == c.seen {
		return
	}
	query := expressionCaretWord(cur)
	if !typed && !c.suggestEmpty {
		query = ""
	}
	c.seen = cur
	c.typing = typed && query != ""
	c.active.Set("")
	c.view.Set(expressionView{query: query})
}

func expressionCaretWord(cur expressionSnapshot) string {
	if cur.start != cur.end {
		return ""
	}
	caret := expressionUTF16ToByte(cur.source, cur.start)
	return cur.source[expressionWordStart(cur.source, caret):caret]
}

// reset forgets the word: seen is the state it was completed in, or the zero
// value to read the word again when the caret next moves.
func (c *expressionCompleter) reset(seen expressionSnapshot) {
	c.seen, c.typing = seen, false
	c.active.Set("")
	c.view.Set(expressionView{})
}

// dismiss gives the keys back to the field and closes a list that is not
// always there.
func (c *expressionCompleter) dismiss() {
	c.typing = false
	c.active.Set("")
	if !c.suggestEmpty {
		c.view.Set(expressionView{})
	}
}

// highlight moves to a position, going round at the ends.
func (c *expressionCompleter) highlight(pos int) bool {
	rows := c.shown.Peek().flat
	if len(rows) == 0 {
		return false
	}
	c.active.Set(rows[(pos+len(rows))%len(rows)].key)
	rx.AfterCommit(c.ctx, func() {
		c.list.Find(`[aria-selected="true"]`).ScrollIntoView(h.ScrollOpts{Block: "nearest"})
	})
	return true
}

// step moves the highlight by one; from no highlight it enters at an end.
func (c *expressionCompleter) step(by int) bool {
	at := c.shown.Peek().index(c.active.Peek())
	if at < 0 && by < 0 {
		at = 0
	}
	return c.highlight(at + by)
}

// choose inserts the highlighted variable and reports whether there was one.
func (c *expressionCompleter) choose() bool {
	shown := c.shown.Peek()
	i := shown.index(c.active.Peek())
	if i < 0 {
		return false
	}
	c.insert(shown.flat[i].item, c.view.Peek().query)
	return true
}

// key handles a key pressed in the field and reports whether the list took it.
// With nothing highlighted Enter is a new line, and the arrow keys move the
// caret unless a word is being typed.
func (c *expressionCompleter) key(e h.Event) bool {
	if e.Key() == " " && e.CtrlKey() {
		c.seen = c.snapshot()
		c.view.Set(expressionView{query: expressionCaretWord(c.seen), open: true})
		c.typing = c.highlight(0)
		return c.typing
	}
	if e.CtrlKey() || e.MetaKey() || e.AltKey() || e.ShiftKey() {
		return false
	}
	shown := c.shown.Peek()
	busy := len(shown.flat) > 0 && (c.typing || shown.index(c.active.Peek()) >= 0)
	switch e.Key() {
	case "ArrowDown":
		return busy && c.step(1)
	case "ArrowUp":
		return busy && c.step(-1)
	case "Enter":
		return c.choose()
	case "Escape":
		if busy {
			c.dismiss()
		}
		return busy
	}
	return false
}

// listKey handles a key pressed while the list itself has the focus.
func (c *expressionCompleter) listKey(e h.Event) bool {
	if e.CtrlKey() || e.MetaKey() || e.AltKey() || c.isDisabled(rx.Untracked()) {
		return false
	}
	switch e.Key() {
	case "ArrowDown":
		return c.step(1)
	case "ArrowUp":
		return c.step(-1)
	case "Home":
		return c.highlight(0)
	case "End":
		return c.highlight(-1)
	case "Enter", " ":
		return c.choose()
	case "Escape":
		c.field.Focus()
		c.dismiss()
		return true
	}
	return false
}

func (c *expressionCompleter) optionID(pos int) string {
	return c.id + "-option-" + strconv.Itoa(pos)
}

// activeID binds aria-activedescendant, on the field and on the list.
func (c *expressionCompleter) activeID() h.Item {
	return h.BindAttr("aria-activedescendant", func(t *rx.Track) string {
		if i := c.shown.Get(t).index(c.active.Get(t)); i >= 0 {
			return c.optionID(i)
		}
		return ""
	})
}

func (c *expressionCompleter) isOpen(t *rx.Track) bool { return len(c.shown.Get(t).flat) > 0 }

// fieldItems tie the field to the list.
func (c *expressionCompleter) fieldItems() []h.Item {
	return []h.Item{h.Aria("autocomplete", "list"), h.Aria("keyshortcuts", "Control+Space"), c.activeID(),
		h.BindAttr("aria-controls", func(t *rx.Track) string {
			if c.isOpen(t) {
				return c.id + "-variables"
			}
			return ""
		}),
		h.OnFocus(func(h.Event) { c.active.Set("") })}
}

// around puts the list under the field. The focus may move between the two;
// leaving both ends the completion.
func (c *expressionCompleter) around(field h.Node, label kit.Text) h.Node {
	var cancel func()
	pressed, left := false, false
	leave := func() { cancel = rx.After(c.ctx, ds.Duration("--fw-delay-short"), c.dismiss) }
	stay := func() {
		left = false
		if cancel != nil {
			cancel()
			cancel = nil
		}
	}
	release := func() {
		pressed = false
		if left {
			left = false
			leave()
		}
	}
	return h.Div(expressionPanel.Sheet(),
		h.OnFocusIn(func(h.Event) { stay() }),
		h.OnFocusOut(func(h.Event) {
			// The next element takes the focus after this event, and a list that
			// closed before then could not be it.
			stay()
			// A list that closed during a press would move the pressed button away
			// from the pointer, and there would be no click.
			if left = pressed; !left {
				leave()
			}
		}),
		h.OnWindow("pointerdown", func(h.Event) { pressed = true }, h.Capture()),
		h.OnWindow("pointerup", func(h.Event) { release() }, h.Capture()),
		h.OnWindow("pointercancel", func(h.Event) { release() }, h.Capture()),
		field, h.If(c.isOpen, func(ctx context.Context) h.Node { return c.listbox(ctx, label) }), c.status())
}

func (c *expressionCompleter) listbox(ctx context.Context, label kit.Text) h.Node {
	return h.Div(expressionList.Sheet(), h.Ref(&c.list), h.ID(c.id+"-variables"), h.Role("listbox"), h.TabIndex(0), label.Attr(ctx, "aria-label"), c.activeID(),
		h.BindAttr("aria-disabled", flag(c.isDisabled)),
		// A press must not take the focus, and the selection, from the field.
		h.On("mousedown", func(h.Event) {}, h.Prevent()),
		h.OnFocus(func(h.Event) {
			if c.active.Peek() == "" {
				c.highlight(0)
			}
		}),
		h.OnKeyDown(func(e h.Event) {
			if c.listKey(e) {
				e.PreventDefault()
				e.StopPropagation()
			}
		}),
		h.ForSlice(func(t *rx.Track) []expressionSuggestionGroup { return c.shown.Get(t).groups },
			func(g expressionSuggestionGroup) string { return g.name }, func(a, b expressionSuggestionGroup) bool { return false },
			func(ctx context.Context, group rx.Read[expressionSuggestionGroup], _ rx.Read[int]) h.Node {
				rows := h.ForSlice(func(t *rx.Track) []expressionSuggestion { return group.Get(t).items },
					func(r expressionSuggestion) string { return r.key }, func(a, b expressionSuggestion) bool { return false }, c.option)
				name := group.Peek().name
				if name == "" {
					return h.Div(h.Role("presentation"), rows)
				}
				return h.Div(h.Role("group"), h.Aria("label", name), h.Span(expressionGroup.Sheet(), h.Aria("hidden", "true"), h.T(name)), rows)
			}))
}

func (c *expressionCompleter) option(ctx context.Context, row rx.Read[expressionSuggestion], _ rx.Read[int]) h.Node {
	return h.Div(expressionOption.Sheet(), h.Role("option"),
		h.BindAttr("id", func(t *rx.Track) string { return c.optionID(row.Get(t).pos) }),
		h.BindAttr("aria-selected", flag(func(t *rx.Track) bool { return c.active.Get(t) == row.Get(t).key })),
		h.BindAttr("aria-disabled", flag(c.isDisabled)),
		h.On("click", func(h.Event) {
			if !c.isDisabled(rx.Untracked()) {
				c.insert(row.Peek().item, c.view.Peek().query)
			}
		}),
		h.Span(h.Text(func(t *rx.Track) string {
			item := row.Get(t).item
			if item.Name == "" {
				return item.ID
			}
			return item.Name
		})), h.T(" "),
		h.Span(expressionNote.Sheet(), h.Text(func(t *rx.Track) string { return row.Get(t).item.Description.Getter(ctx)(t) })))
}

// status says how many matches a limit hides, and to a screen reader how many
// there are for the word being typed.
func (c *expressionCompleter) status() h.Node {
	hidden := func(t *rx.Track) int {
		s := c.shown.Get(t)
		return s.matches - len(s.flat)
	}
	matches := func(t *rx.Track) int {
		if c.view.Get(t).query == "" || hidden(t) > 0 {
			return 0
		}
		return c.shown.Get(t).matches
	}
	return h.Div(h.Role("status"),
		h.Span(expressionNote.Sheet(), h.Text(expressionCount(c.ctx, "wg.expression.more", hidden))),
		h.Span(ds.SrOnly, h.Text(expressionCount(c.ctx, "wg.expression.matches", matches))))
}

// expressionCount reads a plural message, and nothing for a count of zero.
func expressionCount(ctx context.Context, key string, count rx.Getter[int]) rx.Getter[string] {
	plural := i18n.BindPlural(ctx, key, func(t *rx.Track) float64 { return float64(count(t)) })
	return func(t *rx.Track) string {
		n := count(t)
		if n == 0 {
			return ""
		}
		if s := plural(t); s != key {
			return s
		}
		// No catalogue: the same English fallback Msg has.
		forms := Plurals("en")[key]
		form := forms.Other
		if n == 1 {
			form = forms.One
		}
		return strings.ReplaceAll(form, "{count}", strconv.Itoa(n))
	}
}
