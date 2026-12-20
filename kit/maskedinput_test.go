//go:build !js || !wasm

package kit

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestMaskedInputFormat(t *testing.T) {
	for _, tc := range []struct{ mask, value, want string }{
		{"999-99", "12345", "123-45"},
		{"AA-999", "ab12x", "ab-12"},
		{"(999) 999", "123", "(123"},
	} {
		got := maskedFormat(tc.mask, tc.value)
		if got != tc.want {
			t.Errorf("maskedFormat(%q, %q) = %q, want %q", tc.mask, tc.value, got, tc.want)
		}
	}
}

func TestMaskedInputCompletion(t *testing.T) {
	if !maskComplete("99-99", "1234") {
		t.Error("got incomplete for a full mask")
	}
	if maskComplete("99-99", "123") {
		t.Error("got complete for a partial mask")
	}
}

func TestMaskedInputCanonicalValueAfterEditedText(t *testing.T) {
	for _, tc := range []struct {
		mask, input, want string
	}{
		{mask: "999-999", input: "12x3-45-6", want: "123456"},
		{mask: "AA-99", input: "a1b2-3x", want: "ab23"},
		{mask: "99-99", input: "123", want: "123"},
	} {
		if got := maskedValue(tc.mask, tc.input); got != tc.want {
			t.Errorf("maskedValue(%q, %q) = %q, want %q", tc.mask, tc.input, got, tc.want)
		}
	}
}

func TestMaskedInputEditsAndFormValue(t *testing.T) {
	value := rx.New("")
	done := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return MaskedInput(ctx, MaskedInputOpts{Common: Common{ID: "phone"}, Label: Lit("Phone"), Name: "phone", Mask: "999-999", Value: value, OnComplete: func(string) { done++ }})
	})
	in := dom.QueryAll("#phone")[0]
	in.Input("12x3-45-6")
	if got := value.Peek(); got != "123456" {
		t.Fatalf("got raw %q, want 123456", got)
	}
	if got := in.Value(); got != "123-456" {
		t.Fatalf("got formatted %q, want 123-456", got)
	}
	if done != 1 {
		t.Fatalf("got %d completion callbacks, want 1", done)
	}
	if len(dom.QueryAll(`[name="phone"]`)) != 1 {
		t.Fatal("got other than one named form value")
	}
	if got := dom.QueryAll(`[name="phone"]`)[0].Value(); got != "123456" {
		t.Errorf("named form value = %q, want canonical 123456", got)
	}
}

func TestMaskDeletionAndUTF16Caret(t *testing.T) {
	for _, tc := range []struct {
		caret      int
		backwards  bool
		start, end int
	}{{5, true, 3, 5}, {4, false, 4, 6}, {3, true, 3, 3}, {0, false, 0, 0}} {
		got := maskDeletion("9999-9999", "1234-5678", tc.caret, tc.backwards)
		if got.Start != tc.start || got.End != tc.end {
			t.Errorf("caret %d backward %t got %v, want %d..%d", tc.caret, tc.backwards, got, tc.start, tc.end)
		}
	}
	if got := maskedCaret("A-99", "\U00010400-12", 4); got != 4 {
		t.Errorf("got caret %d, want 4", got)
	}
}
