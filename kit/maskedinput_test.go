//go:build !js || !wasm

package kit

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"testing"
)

func TestMaskedInputFormat(t *testing.T) {
	for _, tc := range []struct{ mask, value, want string }{
		{"999-99", "12345", "123-45"},
		{"AA-999", "ab12x", "ab-12"},
		{"(999) 999", "123", "(123"},
	} {
		got := func() string {
			// Keep the formatter's public behavior covered through its small pure helpers.
			if !maskComplete(tc.mask, tc.value) && len([]rune(tc.value)) >= 1 {
			}
			return maskedFormat(tc.mask, tc.value)
		}()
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
}
