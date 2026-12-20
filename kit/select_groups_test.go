//go:build !js || !wasm

package kit

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestDynamicSelectGroupsAndSearchContext(t *testing.T) {
	rows := rx.NewEqual([]Option{{Value: "a", Label: Lit("Alpha"), Group: Lit("Letters")}, {Value: "b", Label: Lit("Beta"), Group: Lit("Letters")}}, nil)
	value := rx.New("a")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			Select(ctx, SelectOpts{Common: Common{ID: "native"}, Label: Lit("Native"), Value: value, OptionsFn: rows.Get}),
			Select(ctx, SelectOpts{Common: Common{ID: "search"}, Label: Lit("Search"), Value: value, OptionsFn: rows.Get, Searchable: true}),
		)
	})
	groups := dom.QueryAll("#native optgroup")
	if len(groups) != 1 {
		t.Fatalf("native optgroups %d, want 1", len(groups))
	}
	if label, _ := groups[0].Attr("label"); label != "Letters" {
		t.Fatalf("native group label %q, want Letters", label)
	}
	user := testkit.NewUser(dom.Env())
	input := dom.QueryAll("#search")[0]
	user.Click(input)
	user.Press(input, "ArrowDown")
	dom.Flush()
	options := dom.QueryAll("[role=option]")
	if len(options) == 0 || options[0].Text() != "Letters · Alpha" {
		t.Fatalf("search group context missing: %s", dom.HTML())
	}
}
