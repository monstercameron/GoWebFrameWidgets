package kit

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// TextSelection is the caret and selected text of a TextField. Create it with
// NewTextSelection, pass it as TextFieldOpts.Selection, and edit the text at the
// caret from elsewhere, such as a toolbar button. One handle serves one field:
// the last TextField that takes it owns it.
//
// Offsets are rune offsets into the field's value, so "a😀b" spans 0 to 3. The
// browser counts UTF-16 code units; the conversion happens inside the handle.
// A reversed range is taken in order and an out-of-range one is clamped.
//
// Edits made through the handle are the app's actions, and like a user's
// typing they fire the field's OnInput. They respect MaxLength (Insert keeps
// the text that fits; Wrap and indenting do nothing when they do not fit),
// ReadOnly and Disabled. On a page the browser edits the field through its
// editing command, so Ctrl+Z undoes an edit. A native build, with no page, edits
// the Value signal directly and the caret moves to the end of the edit.
type TextSelection struct {
	ref        *h.ElRef
	start, end int
	field      *selectionField
}

// selectionField is the state of the TextField that a TextSelection is bound to.
type selectionField struct {
	ctx       context.Context // owner of the field, for rx.AfterCommit
	value     *rx.Signal[string]
	onInput   func(string)
	maxLength int
	readOnly  rx.Getter[bool]
	disabled  rx.Getter[bool]
	escaped   bool // Escape was pressed, so the next Tab leaves the field
}

// NewTextSelection returns a handle for TextFieldOpts.Selection.
func NewTextSelection() *TextSelection {
	return &TextSelection{ref: new(h.ElRef)}
}

// Range returns the selected rune offsets, start <= end. A collapsed caret has
// start == end. The range is read from the page when the field is mounted, so
// it stays the last selection after the field loses focus to a toolbar button.
func (s *TextSelection) Range() (start, end int) {
	if !s.bound() {
		return 0, 0
	}
	s.sync()
	return s.start, s.end
}

// Text returns the selected text.
func (s *TextSelection) Text() string {
	if !s.bound() {
		return ""
	}
	start, end := s.Range()
	return runeSlice(s.value(), start, end)
}

// Insert replaces the selected text with text, leaves the caret after it and
// focuses the field. Text past MaxLength is dropped.
func (s *TextSelection) Insert(text string) {
	if !s.editable() {
		return
	}
	start, end := s.Range()
	if room := s.room(start, end); room >= 0 {
		text = firstRunes(text, room)
	}
	at := start + utf8.RuneCountInString(text)
	s.replace(start, end, text, at, at)
}

// Wrap places before and after around the selected text. The inner text stays
// selected; with an empty selection the caret ends up between before and after.
// Wrap does nothing when the result would exceed MaxLength.
func (s *TextSelection) Wrap(before, after string) {
	if !s.editable() {
		return
	}
	start, end := s.Range()
	inner := runeSlice(s.value(), start, end)
	text := before + inner + after
	if room := s.room(start, end); room >= 0 && utf8.RuneCountInString(text) > room {
		return
	}
	from := start + utf8.RuneCountInString(before)
	s.replace(start, end, text, from, from+utf8.RuneCountInString(inner))
}

// SetRange selects the rune offsets start to end. It does not focus the field;
// call Focus for that. Offsets are clamped to the value.
func (s *TextSelection) SetRange(start, end int) {
	if !s.bound() {
		return
	}
	v := s.value()
	start, end = orderedRange(utf8.RuneCountInString(v), start, end)
	s.start, s.end = start, end
	s.ref.SetSelection(h.TextSelection{Start: utf16Of(v, start), End: utf16Of(v, end)})
}

// Focus moves keyboard focus to the field.
func (s *TextSelection) Focus() {
	if s != nil {
		s.ref.Focus()
	}
}

// bound reports whether a TextField has taken the handle.
func (s *TextSelection) bound() bool {
	return s != nil && s.field != nil
}

// editable reports whether an edit through the handle may change the value.
func (s *TextSelection) editable() bool {
	return s.bound() && !orFalse(s.field.readOnly, rx.Untracked()) && !orFalse(s.field.disabled, rx.Untracked())
}

// value returns the field's text.
func (s *TextSelection) value() string {
	return s.field.value.Peek()
}

// bind attaches the handle to a field and clamps the remembered range to its text.
func (s *TextSelection) bind(f selectionField) {
	s.field = &f
	s.start, s.end = orderedRange(utf8.RuneCountInString(f.value.Peek()), s.start, s.end)
}

// sync reads the selection from the page, if the field is mounted.
func (s *TextSelection) sync() {
	if !s.bound() {
		return
	}
	sel, ok := s.ref.Selection()
	if !ok {
		return
	}
	v := s.value()
	s.start, s.end = orderedRange(utf8.RuneCountInString(v), runeOf(v, sel.Start), runeOf(v, sel.End))
}

// attach returns the reference and the listeners that keep the remembered range
// current, for the field that takes the handle.
func (s *TextSelection) attach() []h.Item {
	update := func(h.Event) { s.sync() }
	return []h.Item{h.Ref(s.ref), h.OnSelect(update), h.OnKeyUp(update), h.OnPointerUp(update), h.OnInput(update), h.OnBlur(update)}
}

// room returns how many runes may replace the runes start to end, or -1 when
// the field has no MaxLength.
func (s *TextSelection) room(start, end int) int {
	if s.field.maxLength <= 0 {
		return -1
	}
	return s.field.maxLength - (utf8.RuneCountInString(s.value()) - (end - start))
}

// replace swaps the runes start to end for text, selects the runes selStart to
// selEnd of the new value and reports the change to the field. On a page the
// browser makes the edit, so it joins the undo stack and fires input; without
// a page the Value signal is set and the selection is restored after the commit,
// because a new value moves the caret to the end.
func (s *TextSelection) replace(start, end int, text string, selStart, selEnd int) {
	v := s.value()
	next := splice(v, start, end, text)
	s.ref.Focus()
	if next == v {
		s.start, s.end = selStart, selEnd
		s.ref.SetSelection(h.TextSelection{Start: utf16Of(v, selStart), End: utf16Of(v, selEnd)})
		return
	}
	if insertInDOM(s.ref, utf16Of(v, start), utf16Of(v, end), text) {
		s.start, s.end = selStart, selEnd
		s.ref.SetSelection(h.TextSelection{Start: utf16Of(next, selStart), End: utf16Of(next, selEnd)})
		return
	}
	f := s.field
	f.value.Set(next)
	emit(f.onInput, next)
	s.start, s.end = selStart, selEnd
	rx.AfterCommit(f.ctx, func() {
		s.ref.SetSelection(h.TextSelection{Start: utf16Of(next, selStart), End: utf16Of(next, selEnd)})
	})
}

// indent adds a tab to every line the selection touches, or removes one when
// outdent is set. A collapsed caret that indents gets a tab instead. Outdenting
// removes a leading tab, or up to four leading spaces.
func (s *TextSelection) indent(outdent bool) {
	if !s.editable() {
		return
	}
	start, end := s.Range()
	if !outdent && start == end {
		s.Insert("\t")
		return
	}
	text, from, to, changed := indentLines(s.value(), start, end, outdent)
	if !changed {
		return
	}
	if room := s.room(from, to); room >= 0 && utf8.RuneCountInString(text) > room {
		return
	}
	s.replace(from, to, text, from, from+utf8.RuneCountInString(text))
}

// tabKey applies TabIndents to a keydown in a multiline field. Escape arms the
// handle so the next Tab or Shift+Tab is left to the browser, which moves focus
// out of the field; any other key disarms it.
func (s *TextSelection) tabKey(e h.Event) {
	if e.IsComposing() || !s.bound() {
		return
	}
	switch e.Key() {
	case "Shift", "Control", "Alt", "Meta":
		return
	case "Escape":
		s.field.escaped = true
		return
	}
	leave := s.field.escaped
	s.field.escaped = false
	if e.Key() != "Tab" || leave || e.CtrlKey() || e.AltKey() || e.MetaKey() {
		return
	}
	e.PreventDefault()
	s.indent(e.ShiftKey())
}

// utf16Len is the number of UTF-16 code units that encode r.
func utf16Len(r rune) int {
	if r >= 0x10000 {
		return 2
	}
	return 1
}

// utf16Of converts a rune offset of s to a UTF-16 code-unit offset. Offsets
// outside s are clamped.
func utf16Of(s string, r int) int {
	units := 0
	for _, c := range s {
		if r <= 0 {
			break
		}
		units += utf16Len(c)
		r--
	}
	return units
}

// runeOf converts a UTF-16 code-unit offset of s to a rune offset. An offset
// inside a surrogate pair maps to that character, and offsets outside s are
// clamped.
func runeOf(s string, u int) int {
	units, n := 0, 0
	for _, c := range s {
		if u < units+utf16Len(c) {
			return n
		}
		units += utf16Len(c)
		n++
	}
	return n
}

// orderedRange clamps a rune range to the n runes of a value and puts it in
// order.
func orderedRange(n, start, end int) (int, int) {
	start, end = min(max(start, 0), n), min(max(end, 0), n)
	if end < start {
		start, end = end, start
	}
	return start, end
}

// splice returns v with the runes start to end replaced by text.
func splice(v string, start, end int, text string) string {
	r := []rune(v)
	start, end = orderedRange(len(r), start, end)
	return string(r[:start]) + text + string(r[end:])
}

// runeSlice returns the runes start to end of v.
func runeSlice(v string, start, end int) string {
	r := []rune(v)
	start, end = orderedRange(len(r), start, end)
	return string(r[start:end])
}

// firstRunes returns the first n runes of s, or nothing when n is not positive.
func firstRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	for i := range s {
		if n == 0 {
			return s[:i]
		}
		n--
	}
	return s
}

// indentLines adds or removes one tab on each line that the runes start to end
// touch. A selection that ends at the start of a line leaves that line alone.
// It returns the new text of those lines, the rune range it replaces, and
// whether any line changed.
func indentLines(v string, start, end int, outdent bool) (text string, from, to int, changed bool) {
	r := []rune(v)
	start, end = orderedRange(len(r), start, end)
	if end > start && r[end-1] == '\n' {
		end--
	}
	from = start
	for from > 0 && r[from-1] != '\n' {
		from--
	}
	to = end
	for to < len(r) && r[to] != '\n' {
		to++
	}
	lines := strings.Split(string(r[from:to]), "\n")
	for i, line := range lines {
		if !outdent {
			lines[i] = "\t" + line
			changed = true
			continue
		}
		if n := leadingIndent(line); n > 0 {
			lines[i] = line[n:]
			changed = true
		}
	}
	return strings.Join(lines, "\n"), from, to, changed
}

// leadingIndent returns the length of the tab or spaces that outdenting removes
// from the start of line: one tab, or up to four spaces.
func leadingIndent(line string) int {
	if strings.HasPrefix(line, "\t") {
		return 1
	}
	n := 0
	for n < len(line) && n < 4 && line[n] == ' ' {
		n++
	}
	return n
}
