//go:build !js || !wasm

package kit

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestPinInputGroupedCanonicalValue(t *testing.T) {
	value := rx.New("")
	completed := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return PinInput(ctx, PinInputOpts{Common: Common{ID: "pin"}, Label: Lit("Code"), Name: "recovery", Value: value, Length: 6, GroupSize: 3, Separator: "–", OnComplete: func(string) { completed++ }})
	})
	inputs := dom.QueryAll("#pin-0")
	if len(inputs) != 1 {
		t.Fatalf("got %d first cells, want 1", len(inputs))
	}
	dom.QueryAll("#pin-0")[0].Input("123–456")
	if got := value.Peek(); got != "123456" {
		t.Fatalf("got canonical value %q, want 123456", got)
	}
	if completed != 1 {
		t.Fatalf("got %d completion callbacks, want 1", completed)
	}
	dom.QueryAll("#pin-0")[0].Input("")
	dom.QueryAll("#pin-0")[0].Input("654321")
	if completed != 2 {
		t.Fatalf("got %d callbacks after reset and refill, want 2", completed)
	}
	if len(dom.QueryAll(`[name="recovery"]`)) != 1 {
		t.Fatal("got other than one named canonical form value")
	}
}

func TestPinInputLocalizedDigits(t *testing.T) {
	for _, tc := range []struct{ input, want string }{{"١٢٣٤", "1234"}, {"۱۲۳۴", "1234"}, {"12–34", "1234"}} {
		value := rx.New("")
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return PinInput(ctx, PinInputOpts{Label: Lit("Code"), Value: value, Length: 4, GroupSize: 2, Separator: "–"})
		})
		dom.QueryAll("input")[0].Input(tc.input)
		if got := value.Peek(); got != tc.want {
			t.Errorf("got normalized value %q, want %q", got, tc.want)
		}
	}
}
