//go:build !js || !wasm

package kit

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestDynamicSearchableSelectRefreshAndMissingPolicy(t *testing.T) {
	value := rx.New("b")
	rows := rx.NewEqual([]Option{{Value: "a", Label: Lit("Alpha"), Group: Lit("Letters")}, {Value: "b", Label: Lit("Beta"), Group: Lit("Letters")}}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Select(ctx, SelectOpts{Common: Common{ID: "pick"}, Label: Lit("Pick"), Value: value, OptionsFn: rows.Get, Searchable: true, Clearable: true, ClearMissing: true})
	})
	input := dom.QueryAll("#pick")[0]
	if input.Value() != "Beta" {
		t.Fatalf("initial label %q, want Beta", input.Value())
	}
	input.Input("Be")
	user := testkit.NewUser(dom.Env())
	user.Press(input, "ArrowDown")
	oldActive, _ := input.Attr("aria-activedescendant")
	rows.Set([]Option{{Value: "c", Label: Lit("Celsius")}})
	dom.Flush()
	if value.Peek() != "" {
		t.Fatalf("removed selection %q, want empty", value.Peek())
	}
	if got := dom.QueryAll("[role=option]"); len(got) != 0 {
		t.Fatalf("stale options remain: %s", dom.HTML())
	}
	if oldActive != "" {
		if stale := dom.QueryAll("#" + oldActive); len(stale) != 0 {
			t.Fatalf("removed active option still referenced: %s", oldActive)
		}
	}
}
