package widgets

import (
	"context"
	"slices"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// TokenFieldPart is either literal text or a stable, typed token reference.
type TokenFieldPart struct {
	Text  string
	Token *TokenFieldToken
}

// TokenFieldToken is a token's stable identity and accessible display name.
type TokenFieldToken struct {
	ID, Label string
}

// TokenFieldValue is an ordered sequence of text and token parts.
type TokenFieldValue []TokenFieldPart

type tokenFieldEntry struct {
	index int
	part  TokenFieldPart
}

// TokenFieldSuggestion is a selectable token with an optional localized hint.
type TokenFieldSuggestion struct {
	Token TokenFieldToken
	Hint  kit.Text
}

// TokenFieldOpts parameterises TokenField.
type TokenFieldOpts struct {
	kit.Common
	Label, Placeholder, AddLabel, RemoveLabel kit.Text
	Value                                     *rx.Signal[TokenFieldValue]
	Suggestions                               []TokenFieldSuggestion
	Encode                                    func(TokenFieldToken) string
	Decode                                    func(string) (TokenFieldToken, bool)
	OnInput                                   func(string)
	OnChange                                  func(TokenFieldValue)
	OnRemove                                  func(TokenFieldToken)
}

var tokenFieldBox = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: center; gap: var(--fw-space-xs); min-width: 0; padding: var(--fw-space-xs); background: var(--fw-surface-elev); border: var(--fw-line-default); border-radius: var(--fw-radius-sm)"))
}}
var tokenFieldChip = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: inline-flex; align-items: center; gap: var(--fw-space-2xs); max-width: 100%; min-width: 0; padding: 0 var(--fw-space-xs); overflow-wrap: anywhere; color: var(--fw-fg); background: var(--fw-surface-alt); border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm)"))
}}
var tokenFieldInput = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("flex: 1; min-width: var(--fw-size-chip-input); padding: var(--fw-space-xs); color: var(--fw-fg); background: transparent; border: 0; font: inherit"), ds.FocusRing, ds.Touch())
}}
var tokenFieldAction = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("min-width: var(--fw-touch-target); min-height: var(--fw-touch-target); padding: var(--fw-space-2xs) var(--fw-space-xs); color: var(--fw-fg); background: var(--fw-surface-alt); border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm); font: inherit"), ds.FocusRing, ds.Touch(), css.Hover(css.Decls("background: var(--fw-surface-hover)")), css.Disabled(css.Decls("opacity: var(--fw-opacity-disabled); cursor: not-allowed")))
}}

// TokenField edits a sequence of text and typed tokens. Serialization is plain
// text and is never interpreted as HTML.
func TokenField(ctx context.Context, o TokenFieldOpts) h.Node {
	if o.Value == nil {
		o.Value = rx.NewEqual(TokenFieldValue{}, EqualTokenFieldValue)
	}
	id := o.ElementID(ctx, "tokens")
	draft := rx.New("")
	fieldLabel := o.Label
	if fieldLabel.Zero() {
		fieldLabel = o.AriaLabel
	}
	addLabel, removeLabel := o.AddLabel, o.RemoveLabel
	if addLabel.Zero() {
		addLabel = kit.Msg("wg.token.insert")
	}
	if removeLabel.Zero() {
		removeLabel = kit.Msg("wg.token.remove")
	}
	entries := rx.NewKeyedList(tokenFieldEntries(o.Value.Peek()), func(entry tokenFieldEntry) int { return entry.index })
	rx.WatchSync(ctx, func(t *rx.Track) { rx.Reconcile(ctx, entries, tokenFieldEntries(o.Value.Get(t))) })
	add := func(token TokenFieldToken) {
		if token.ID == "" || o.IsDisabled(rx.Untracked()) {
			return
		}
		parts := tokenFieldAppendText(o.Value.Peek(), draft.Peek())
		parts = append(parts, TokenFieldPart{Token: &TokenFieldToken{ID: token.ID, Label: token.Label}})
		draft.Set("")
		o.Value.Set(parts)
		if o.OnChange != nil {
			o.OnChange(tokenFieldClone(parts))
		}
	}
	commitText := func() {
		if draft.Peek() == "" || o.IsDisabled(rx.Untracked()) {
			return
		}
		parts := tokenFieldAppendText(o.Value.Peek(), draft.Peek())
		draft.Set("")
		o.Value.Set(parts)
		if o.OnChange != nil {
			o.OnChange(tokenFieldClone(parts))
		}
	}
	remove := func(index int) {
		if o.IsDisabled(rx.Untracked()) {
			return
		}
		parts := tokenFieldClone(o.Value.Peek())
		if index < 0 || index >= len(parts) || parts[index].Token == nil {
			return
		}
		token := *parts[index].Token
		parts = append(parts[:index], parts[index+1:]...)
		o.Value.Set(parts)
		if o.OnRemove != nil {
			o.OnRemove(token)
		}
		if o.OnChange != nil {
			o.OnChange(tokenFieldClone(parts))
		}
	}
	items := append(o.MotionItems(), tokenFieldBox.Sheet(), h.ID(id), o.SizeAttr(), h.Aria("label", fieldLabel.Resolve(ctx)))
	if !o.Label.Zero() {
		items = append(items, h.Label(h.HtmlFor(id+"-input"), o.Label.Node(ctx)))
	}
	renderRow := func(_ context.Context, row rx.Read[tokenFieldEntry], _ rx.Read[int]) h.Node {
		entry := row.Peek()
		i, part := entry.index, entry.part
		if part.Token == nil {
			return h.Span(h.T(part.Text))
		}
		index, token := i, *part.Token
		chip := []h.Item{tokenFieldChip.Sheet(), h.T(token.Label)}
		chip = append(chip, h.Button(tokenFieldAction.Sheet(), h.Type("button"), h.Aria("label", removeLabel.Resolve(ctx)+" "+token.Label), h.DisabledIf(o.IsDisabled), h.On("click", func(h.Event) { remove(index) }), h.T("×")))
		return h.Span(chip...)
	}
	transition := anim.Scale(anim.WithDuration(ds.Duration("--fw-duration-moderate")))
	rows := motionRows(o.Common, entries, anim.FLIPOpts{Duration: ds.Duration("--fw-duration-slow"), Easing: ds.Value("--fw-ease"), Enter: &transition, Exit: &transition, PopLayout: true}, renderRow)
	items = append(items, rows)
	field := []h.Item{tokenFieldInput.Sheet(), h.ID(id + "-input"), h.BindValue(draft), o.Placeholder.Attr(ctx, "placeholder"), h.DisabledIf(o.IsDisabled), h.OnInput(func(e h.Event) {
		if o.IsDisabled(rx.Untracked()) {
			return
		}
		draft.Set(e.Value())
		if o.OnInput != nil {
			o.OnInput(e.Value())
		}
	}), h.OnPaste(func(e h.Event) {
		if o.IsDisabled(rx.Untracked()) || !strings.Contains(e.DataText(), "[[") {
			return
		}
		e.PreventDefault()
		parts := tokenFieldAppendText(o.Value.Peek(), draft.Peek())
		parts = append(parts, ParseTokenField(e.DataText(), o.Decode)...)
		parts = tokenFieldNormalize(parts)
		draft.Set("")
		o.Value.Set(parts)
		if o.OnChange != nil {
			o.OnChange(tokenFieldClone(parts))
		}
	}), h.OnBlur(func(h.Event) { commitText() }), h.OnKeyDown(func(e h.Event) {
		if e.Key() == "Enter" && draft.Peek() != "" {
			e.PreventDefault()
			if suggestion, ok := tokenFieldMatch(o.Suggestions, draft.Peek()); ok {
				add(suggestion)
			} else {
				commitText()
			}
		}
		if e.Key() == "Backspace" && draft.Peek() == "" {
			for i := len(o.Value.Peek()) - 1; i >= 0; i-- {
				if o.Value.Peek()[i].Token != nil {
					remove(i)
					break
				}
			}
		}
	})}
	items = append(items, h.Input(field...))
	if len(o.Suggestions) > 0 {
		for _, suggestion := range o.Suggestions {
			item := suggestion
			items = append(items, h.Button(tokenFieldAction.Sheet(), h.Type("button"), h.Aria("label", addLabel.Resolve(ctx)+" "+item.Token.Label), item.Hint.Attr(ctx, "title"), h.DisabledIf(o.IsDisabled), h.T(item.Token.Label), h.On("click", func(h.Event) { add(item.Token) })))
		}
	}
	items = append(items, hint(ctx, o.Common, id))
	return o.Themed(h.Div(items...), true)
}

// SerializeTokenField writes literal text and stable IDs using an escaped form.
func SerializeTokenField(value TokenFieldValue, encode func(TokenFieldToken) string) string {
	var out strings.Builder
	for _, part := range value {
		if part.Token == nil {
			writeTokenFieldEscaped(&out, part.Text, false)
			continue
		}
		id := part.Token.ID
		if encode != nil {
			id = encode(*part.Token)
		}
		out.WriteString("[[")
		writeTokenFieldEscaped(&out, id, true)
		out.WriteString("]]")
	}
	return out.String()
}

// ParseTokenField parses the default [[stable-id]] syntax, preserving malformed
// or unresolved token text literally. A custom decoder owns application types.
func ParseTokenField(source string, decode func(string) (TokenFieldToken, bool)) TokenFieldValue {
	parts := make(TokenFieldValue, 0, 4)
	var text strings.Builder
	for i := 0; i < len(source); {
		if source[i] == '\\' && i+1 < len(source) {
			text.WriteByte(source[i+1])
			i += 2
			continue
		}
		if !strings.HasPrefix(source[i:], "[[") {
			text.WriteByte(source[i])
			i++
			continue
		}
		id, end, ok := readTokenFieldID(source, i+2)
		if !ok {
			text.WriteString(source[i:])
			break
		}
		if text.Len() > 0 {
			parts = append(parts, TokenFieldPart{Text: text.String()})
			text.Reset()
		}
		token := TokenFieldToken{ID: id, Label: id}
		valid := id != ""
		if decode != nil {
			token, valid = decode(id)
		}
		if valid && token.ID != "" {
			parts = append(parts, TokenFieldPart{Token: &token})
		} else {
			text.WriteString(source[i:end])
		}
		i = end
	}
	if text.Len() > 0 {
		parts = append(parts, TokenFieldPart{Text: text.String()})
	}
	return parts
}

func writeTokenFieldEscaped(out *strings.Builder, value string, token bool) {
	for i := 0; i < len(value); i++ {
		if value[i] == '\\' || token && value[i] == ']' || !token && value[i] == '[' && strings.HasPrefix(value[i:], "[[") {
			out.WriteByte('\\')
		}
		out.WriteByte(value[i])
	}
}

func readTokenFieldID(source string, start int) (string, int, bool) {
	var id strings.Builder
	for i := start; i < len(source); i++ {
		if source[i] == '\\' && i+1 < len(source) {
			id.WriteByte(source[i+1])
			i++
			continue
		}
		if strings.HasPrefix(source[i:], "]]") {
			return id.String(), i + 2, true
		}
		id.WriteByte(source[i])
	}
	return "", len(source), false
}

// DeleteTokenFieldToken removes the token at index and joins its neighbouring
// text parts, preserving their literal ordering.
func DeleteTokenFieldToken(value TokenFieldValue, index int) TokenFieldValue {
	parts := tokenFieldClone(value)
	if index < 0 || index >= len(parts) || parts[index].Token == nil {
		return parts
	}
	parts = append(parts[:index], parts[index+1:]...)
	return tokenFieldNormalize(parts)
}

// InsertTokenFieldToken inserts a cloned token at a part boundary.
func InsertTokenFieldToken(value TokenFieldValue, index int, token TokenFieldToken) TokenFieldValue {
	parts := tokenFieldClone(value)
	if token.ID == "" {
		return parts
	}
	if index < 0 {
		index = 0
	}
	if index > len(parts) {
		index = len(parts)
	}
	parts = append(parts, TokenFieldPart{})
	copy(parts[index+1:], parts[index:])
	parts[index] = TokenFieldPart{Token: &TokenFieldToken{ID: token.ID, Label: token.Label}}
	return tokenFieldNormalize(parts)
}

func tokenFieldAppendText(value TokenFieldValue, text string) TokenFieldValue {
	parts := tokenFieldClone(value)
	if text != "" {
		parts = append(parts, TokenFieldPart{Text: text})
	}
	return tokenFieldNormalize(parts)
}

func tokenFieldEntries(value TokenFieldValue) []tokenFieldEntry {
	entries := make([]tokenFieldEntry, len(value))
	for i, part := range value {
		entries[i] = tokenFieldEntry{index: i, part: part}
	}
	return entries
}

func tokenFieldMatch(suggestions []TokenFieldSuggestion, query string) (TokenFieldToken, bool) {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return TokenFieldToken{}, false
	}
	for _, suggestion := range suggestions {
		if strings.EqualFold(suggestion.Token.Label, query) || strings.EqualFold(suggestion.Token.ID, query) {
			return suggestion.Token, true
		}
	}
	return TokenFieldToken{}, false
}

func tokenFieldClone(value TokenFieldValue) TokenFieldValue {
	parts := make(TokenFieldValue, len(value))
	for i, part := range value {
		parts[i] = part
		if part.Token != nil {
			token := *part.Token
			parts[i].Token = &token
		}
	}
	return parts
}

func tokenFieldNormalize(value TokenFieldValue) TokenFieldValue {
	parts := make(TokenFieldValue, 0, len(value))
	for _, part := range value {
		if part.Token != nil {
			token := *part.Token
			parts = append(parts, TokenFieldPart{Token: &token})
			continue
		}
		if part.Text == "" {
			continue
		}
		if len(parts) > 0 && parts[len(parts)-1].Token == nil {
			parts[len(parts)-1].Text += part.Text
		} else {
			parts = append(parts, TokenFieldPart{Text: part.Text})
		}
	}
	return parts
}

// EqualTokenFieldValue compares token identities and labels as well as text.
func EqualTokenFieldValue(a, b TokenFieldValue) bool {
	return slices.EqualFunc(a, b, func(left, right TokenFieldPart) bool {
		if left.Token == nil || right.Token == nil {
			return left.Token == nil && right.Token == nil && left.Text == right.Text
		}
		return left.Token.ID == right.Token.ID && left.Token.Label == right.Token.Label
	})
}
