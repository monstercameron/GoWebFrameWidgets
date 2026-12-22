//go:build !js || !wasm

package kit

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestTextSelectionOffsetConversion(t *testing.T) {
	tests := []struct {
		name  string
		text  string
		runes []int // rune offset -> UTF-16 offset
		units []int // UTF-16 offset -> rune offset
	}{
		{"emoji", "a😀b", []int{0, 1, 3, 4, 4}, []int{0, 1, 1, 2, 3, 3}},
		{"arabic", "مرحبا", []int{0, 1, 2, 3, 4, 5}, []int{0, 1, 2, 3, 4, 5}},
		{"combining mark", "e\u0301x", []int{0, 1, 2, 3}, []int{0, 1, 2, 3}},
		{"empty", "", []int{0, 0}, []int{0, 0}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for r, want := range tc.runes {
				if got := utf16Of(tc.text, r); got != want {
					t.Errorf("utf16Of(%q, %d) = %d, want %d", tc.text, r, got, want)
				}
			}
			for u, want := range tc.units {
				if got := runeOf(tc.text, u); got != want {
					t.Errorf("runeOf(%q, %d) = %d, want %d", tc.text, u, got, want)
				}
			}
		})
	}
}

func TestOrderedRange(t *testing.T) {
	tests := []struct {
		n, start, end int
		wantS, wantE  int
	}{
		{5, 1, 3, 1, 3},
		{5, 3, 1, 1, 3},
		{5, -2, 9, 0, 5},
		{5, 4, 4, 4, 4},
		{0, 2, 2, 0, 0},
	}
	for _, tc := range tests {
		if s, e := orderedRange(tc.n, tc.start, tc.end); s != tc.wantS || e != tc.wantE {
			t.Errorf("orderedRange(%d, %d, %d) = %d, %d, want %d, %d", tc.n, tc.start, tc.end, s, e, tc.wantS, tc.wantE)
		}
	}
}

func TestTextSelectionTextHelpers(t *testing.T) {
	if got := splice("a😀b", 1, 2, "X"); got != "aXb" {
		t.Errorf("splice over emoji = %q, want aXb", got)
	}
	if got := splice("مرحبا", 2, 1, "-"); got != "م-حبا" {
		t.Errorf("reversed splice = %q, want م-حبا", got)
	}
	if got := runeSlice("a😀b", 1, 3); got != "😀b" {
		t.Errorf("runeSlice = %q, want 😀b", got)
	}
	for _, tc := range []struct {
		s    string
		n    int
		want string
	}{{"😀😀x", 1, "😀"}, {"😀😀x", 0, ""}, {"😀😀x", -1, ""}, {"😀😀x", 9, "😀😀x"}} {
		if got := firstRunes(tc.s, tc.n); got != tc.want {
			t.Errorf("firstRunes(%q, %d) = %q, want %q", tc.s, tc.n, got, tc.want)
		}
	}
}

func TestIndentLines(t *testing.T) {
	tests := []struct {
		name             string
		text             string
		start, end       int
		outdent          bool
		wantText         string
		wantFrom, wantTo int
		wantChanged      bool
	}{
		{"indent two lines", "one\ntwo", 0, 7, false, "\tone\n\ttwo", 0, 7, true},
		{"indent the caret's line", "one\ntwo", 5, 5, false, "\ttwo", 4, 7, true},
		{"end at a line start leaves that line", "one\ntwo", 0, 4, false, "\tone", 0, 3, true},
		{"indent an emoji line", "😀\nx", 0, 1, false, "\t😀", 0, 1, true},
		{"outdent tab and spaces", "\tone\n    two\nthree", 0, 18, true, "one\ntwo\nthree", 0, 18, true},
		{"outdent a middle line", "a\n\tb", 3, 4, true, "b", 2, 4, true},
		{"outdent with nothing to remove", "one", 0, 3, true, "one", 0, 3, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			text, from, to, changed := indentLines(tc.text, tc.start, tc.end, tc.outdent)
			if text != tc.wantText || from != tc.wantFrom || to != tc.wantTo || changed != tc.wantChanged {
				t.Errorf("indentLines = %q %d %d %v, want %q %d %d %v", text, from, to, changed, tc.wantText, tc.wantFrom, tc.wantTo, tc.wantChanged)
			}
		})
	}
}

func TestTextSelectionNoFieldDoesNotPanic(t *testing.T) {
	var nilSel *TextSelection
	for _, s := range []*TextSelection{nilSel, NewTextSelection()} {
		s.Insert("x")
		s.Wrap("**", "**")
		s.SetRange(1, 2)
		s.Focus()
		s.indent(true)
		if start, end := s.Range(); start != 0 || end != 0 {
			t.Errorf("Range = %d, %d, want 0, 0", start, end)
		}
		if got := s.Text(); got != "" {
			t.Errorf("Text = %q, want empty", got)
		}
	}
}

// mountEditor mounts a multiline field with the handle and returns the DOM and
// the field's element.
func mountEditor(t *testing.T, sel *TextSelection, value *rx.Signal[string], o TextFieldOpts) (*testkit.TestDOM, *testkit.TestEl, *[]string) {
	t.Helper()
	var input []string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		o.Common.ID = "body"
		o.Label = Lit("Body")
		o.Multiline = true
		o.Value = value
		o.Selection = sel
		o.OnInput = func(s string) { input = append(input, s) }
		return TextField(ctx, o)
	})
	return dom, dom.QueryAll("#body")[0], &input
}

func TestTextSelectionEdits(t *testing.T) {
	tests := []struct {
		name       string
		value      string
		start, end int
		max        int
		readOnly   bool
		edit       func(*TextSelection)
		want       string
		wantRange  [2]int
		wantText   string
		wantInput  bool
	}{
		{name: "insert at a caret after an emoji", value: "a😀b", start: 2, end: 2,
			edit: func(s *TextSelection) { s.Insert("X") }, want: "a😀Xb", wantRange: [2]int{3, 3}, wantInput: true},
		{name: "insert replaces the selection", value: "a😀b", start: 1, end: 2,
			edit: func(s *TextSelection) { s.Insert("é") }, want: "aéb", wantRange: [2]int{2, 2}, wantInput: true},
		{name: "insert keeps what fits MaxLength", value: "abc", start: 3, end: 3, max: 4,
			edit: func(s *TextSelection) { s.Insert("xyz") }, want: "abcx", wantRange: [2]int{4, 4}, wantInput: true},
		{name: "insert with no room changes nothing", value: "abcd", start: 0, end: 0, max: 4,
			edit: func(s *TextSelection) { s.Insert("x") }, want: "abcd", wantRange: [2]int{0, 0}},
		{name: "wrap keeps the inner text selected", value: "😀 b", start: 2, end: 3,
			edit: func(s *TextSelection) { s.Wrap("**", "**") }, want: "😀 **b**", wantRange: [2]int{4, 5}, wantText: "b", wantInput: true},
		{name: "wrap with an empty selection puts the caret between", value: "ab", start: 2, end: 2,
			edit: func(s *TextSelection) { s.Wrap("**", "**") }, want: "ab****", wantRange: [2]int{4, 4}, wantInput: true},
		{name: "wrap that does not fit MaxLength changes nothing", value: "abc", start: 2, end: 3, max: 4,
			edit: func(s *TextSelection) { s.Wrap("**", "**") }, want: "abc", wantRange: [2]int{2, 3}, wantText: "c"},
		{name: "reversed range is taken in order", value: "a😀b", start: 3, end: 1,
			edit: func(s *TextSelection) { s.Insert("X") }, want: "aX", wantRange: [2]int{2, 2}, wantInput: true},
		{name: "out of range clamps", value: "abc", start: -5, end: 99,
			edit: func(s *TextSelection) { s.Wrap("[", "]") }, want: "[abc]", wantRange: [2]int{1, 4}, wantText: "abc", wantInput: true},
		{name: "read only changes nothing", value: "abc", start: 1, end: 1, readOnly: true,
			edit: func(s *TextSelection) { s.Insert("X") }, want: "abc", wantRange: [2]int{1, 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sel := NewTextSelection()
			value := rx.New(tc.value)
			var o TextFieldOpts
			o.MaxLength = tc.max
			if tc.readOnly {
				o.ReadOnly = func(*rx.Track) bool { return true }
			}
			dom, field, input := mountEditor(t, sel, value, o)
			sel.SetRange(tc.start, tc.end)
			tc.edit(sel)
			dom.Flush()

			if got := value.Peek(); got != tc.want {
				t.Errorf("value = %q, want %q", got, tc.want)
			}
			if start, end := sel.Range(); [2]int{start, end} != tc.wantRange {
				t.Errorf("range = %d, %d, want %d, %d", start, end, tc.wantRange[0], tc.wantRange[1])
			}
			if got := sel.Text(); got != tc.wantText {
				t.Errorf("Text = %q, want %q", got, tc.wantText)
			}
			if got := len(*input) > 0; got != tc.wantInput {
				t.Errorf("OnInput fired %v, want %v", got, tc.wantInput)
			}
			caret, ok := field.Selection()
			if want := utf16Of(tc.want, tc.wantRange[0]); !ok || caret.Start != want {
				t.Errorf("caret at UTF-16 %d (ok %v), want %d", caret.Start, ok, want)
			}
		})
	}
}

func TestTextSelectionTabKeys(t *testing.T) {
	tab := testkit.EventData{Key: "Tab"}
	shiftTab := testkit.EventData{Key: "Tab", ShiftKey: true}
	escape := testkit.EventData{Key: "Escape"}
	type step struct {
		key      testkit.EventData
		prevents bool
	}
	tests := []struct {
		name       string
		value      string
		start, end int
		steps      []step
		want       string
		wantRange  [2]int
	}{
		{name: "tab indents the selected lines", value: "one\ntwo", start: 0, end: 7,
			steps: []step{{tab, true}}, want: "\tone\n\ttwo", wantRange: [2]int{0, 9}},
		{name: "shift tab outdents them", value: "\tone\n\ttwo", start: 0, end: 9,
			steps: []step{{shiftTab, true}}, want: "one\ntwo", wantRange: [2]int{0, 7}},
		{name: "tab at a caret inserts a tab", value: "ab", start: 1, end: 1,
			steps: []step{{tab, true}}, want: "a\tb", wantRange: [2]int{2, 2}},
		{name: "escape then tab leaves the field", value: "ab", start: 1, end: 1,
			steps: []step{{escape, false}, {tab, false}}, want: "ab", wantRange: [2]int{1, 1}},
		{name: "escape then shift tab leaves the field", value: "ab", start: 1, end: 1,
			steps: []step{{escape, false}, {shiftTab, false}}, want: "ab", wantRange: [2]int{1, 1}},
		{name: "a modifier key keeps escape armed", value: "ab", start: 1, end: 1,
			steps: []step{{escape, false}, {testkit.EventData{Key: "Shift"}, false}, {tab, false}}, want: "ab", wantRange: [2]int{1, 1}},
		{name: "another key disarms escape", value: "ab", start: 1, end: 1,
			steps: []step{{escape, false}, {testkit.EventData{Key: "x"}, false}, {tab, true}}, want: "a\tb", wantRange: [2]int{2, 2}},
		{name: "ctrl tab is left to the browser", value: "ab", start: 1, end: 1,
			steps: []step{{testkit.EventData{Key: "Tab", CtrlKey: true}, false}}, want: "ab", wantRange: [2]int{1, 1}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sel := NewTextSelection()
			value := rx.New(tc.value)
			dom, field, _ := mountEditor(t, sel, value, TextFieldOpts{TabIndents: true})
			sel.SetRange(tc.start, tc.end)
			for i, s := range tc.steps {
				if got := field.DispatchEventData("keydown", s.key); got != s.prevents {
					t.Errorf("step %d (%s) prevented = %v, want %v", i, s.key.Key, got, s.prevents)
				}
			}
			dom.Flush()
			if got := value.Peek(); got != tc.want {
				t.Errorf("value = %q, want %q", got, tc.want)
			}
			if start, end := sel.Range(); [2]int{start, end} != tc.wantRange {
				t.Errorf("range = %d, %d, want %d, %d", start, end, tc.wantRange[0], tc.wantRange[1])
			}
		})
	}
}

func TestTextFieldWithoutMultilineLeavesTabAlone(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return TextField(ctx, TextFieldOpts{Common: Common{ID: "line"}, Label: Lit("Line"), Value: rx.New("ab"), TabIndents: true})
	})
	if got := dom.QueryAll("#line")[0].DispatchEventData("keydown", testkit.EventData{Key: "Tab"}); got {
		t.Error("Tab was prevented on a single-line field")
	}
}
