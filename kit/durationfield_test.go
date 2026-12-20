//go:build !js || !wasm

package kit

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestDurationFieldSSRAndDefaults(t *testing.T) {
	value := rx.New(27*time.Hour + 125*time.Millisecond)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return DurationField(ctx, DurationFieldOpts{Label: Lit("Elapsed"), Value: value,
			Presets: []DurationPreset{{Value: 27 * time.Hour, Label: Lit("27 hours")}}})
	})
	if got := dom.ByRole("textbox", "Elapsed").Value(); got != "27h0m0.125s" {
		t.Errorf("got %q, want 27h0m0.125s", got)
	}
	if !strings.Contains(dom.Text(), "27 hours") {
		t.Errorf("got text %q, want preset label", dom.Text())
	}
	dom.ByRole("combobox", "Elapsed").Change("27h0m0s")
	if got := value.Peek(); got != 27*time.Hour {
		t.Errorf("got %s, want 27h0m0s", got)
	}
}

func TestDurationFieldProblems(t *testing.T) {
	if got := (DurationFieldOpts{Label: Lit("Elapsed"), Value: rx.New(time.Duration(0))}).problems(); len(got) != 0 {
		t.Fatalf("got %v, want no problems", got)
	}
}
