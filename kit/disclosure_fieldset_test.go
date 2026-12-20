//go:build !js || !wasm

package kit

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestDisclosureControlledMountPolicies(t *testing.T) {
	for _, mode := range []DisclosureMount{DisclosureEager, DisclosureLazyOnce, DisclosureDisposeOnClose} {
		t.Run(string(rune('0'+mode)), func(t *testing.T) {
			state := rx.New(false)
			builds := 0
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return Disclosure(ctx, DisclosureOpts{Common: Common{ID: "controlled"}, Summary: Lit("Details"), State: state, Mount: mode,
					Body: func(context.Context) h.Node { builds++; return h.T("body") }})
			})
			if mode != DisclosureEager && builds != 0 {
				t.Fatalf("got %d builds before opening, want 0", builds)
			}
			state.Set(true)
			dom.Flush()
			if builds != 1 {
				t.Fatalf("got %d body builds after opening, want 1", builds)
			}
			state.Set(false)
			dom.Flush()
			state.Set(true)
			dom.Flush()
			want := 1
			if mode == DisclosureDisposeOnClose {
				want = 2
			}
			if builds != want {
				t.Errorf("got %d body builds, want %d", builds, want)
			}
		})
	}
}

func TestFieldsetSpanAndGridOptions(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Fieldset(ctx, FieldsetOpts{Common: Common{ID: "grid"}, Legend: Lit("Contact"), Layout: FieldsetGrid, Columns: 2,
			Body: func(context.Context) h.Node { return FieldsetSpan(2, h.T("Address")) }})
	})
	if got := attrOf(t, dom.QueryAll(`[data-layout="grid"]`)[0], "data-columns"); got != "2" {
		t.Errorf("got columns %q, want 2", got)
	}
	if got := attrOf(t, dom.QueryAll(`[data-fieldset-span]`)[0], "data-fieldset-span"); got != "2" {
		t.Errorf("got span %q, want 2", got)
	}
}
