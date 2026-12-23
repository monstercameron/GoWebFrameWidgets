//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// currents lists the elements that the server marks at an address, as ID and state.
func currents(t *testing.T, at string, node func(context.Context) h.Node) []string {
	t.Helper()
	mux := router.New()
	mux.Handle(at, func(ctx context.Context, _ *router.Context) h.Node { return node(ctx) })
	var out []string
	for _, tag := range strings.Split(testkit.RenderSSR(t, app.New(mux), at).HTML, "<")[1:] {
		tag, _, _ = strings.Cut(tag, ">")
		_, state, ok := strings.Cut(tag, `aria-current="`)
		if !ok || !strings.HasPrefix(tag, "a ") && !strings.HasPrefix(tag, "button ") {
			continue
		}
		state, _, _ = strings.Cut(state, `"`)
		href := "button"
		if _, rest, link := strings.Cut(tag, `href="`); link {
			href, _, _ = strings.Cut(rest, `"`)
		}
		if state != "false" {
			out = append(out, href+" "+state)
		}
	}
	return out
}

func pathIn(paths ...string) func(string) bool {
	return func(path string) bool { return slices.Contains(paths, path) }
}

func TestNavRailWithinMarksThePageOfAnother(t *testing.T) {
	items := []NavItem{
		{ID: "home", Label: kit.Lit("Home"), Icon: "*", Href: "/"},
		{ID: "money", Label: kit.Lit("Money"), Icon: "*", Href: "/money", Within: pathIn("/duplicates", "/bills")},
		{ID: "bills", Label: kit.Lit("Bills"), Icon: "*", Href: "/bills"},
		{ID: "later", Label: kit.Lit("Later"), Icon: "*", Href: "/later", Within: pathIn("/duplicates")},
	}
	groups := []NavGroup{{ID: "main", Label: kit.Lit("Main"), Items: items}}
	for _, tt := range []struct {
		at   string
		want []string
	}{
		{"/money", []string{"/money page"}},
		{"/duplicates", []string{"/money true"}},
		{"/bills", []string{"/bills page"}},
		{"/other", nil},
	} {
		for name, o := range map[string]NavRailOpts{"Groups": {Groups: groups}, "GroupsFn": {GroupsFn: rx.Const(groups)}} {
			if got := currents(t, tt.at, func(ctx context.Context) h.Node { return NavRail(ctx, o) }); !slices.Equal(got, tt.want) {
				t.Errorf("%s at %s: got %q, want %q", name, tt.at, got, tt.want)
			}
		}
	}
}

func TestBottomBarWithinMarksThePageOfAnother(t *testing.T) {
	items := []BottomBarItem{
		{ID: "home", Label: kit.Lit("Home"), Icon: "*", Href: "/"},
		{ID: "money", Label: kit.Lit("Money"), Icon: "*", Href: "/money", Within: pathIn("/duplicates")},
		{ID: "more", Label: kit.Lit("More"), Icon: "*", OnClick: func() {}, Within: pathIn("/duplicates", "/reports", "/money")},
	}
	for _, tt := range []struct {
		at   string
		want []string
	}{
		{"/money", []string{"/money page"}},
		{"/duplicates", []string{"/money true"}},
		{"/reports", []string{"button true"}},
	} {
		if got := currents(t, tt.at, func(ctx context.Context) h.Node { return BottomBar(ctx, BottomBarOpts{Items: items}) }); !slices.Equal(got, tt.want) {
			t.Errorf("at %s: got %q, want %q", tt.at, got, tt.want)
		}
	}
}

func TestWithinOnACommandIsReported(t *testing.T) {
	for name, got := range map[string][]string{
		"NavRail": NavRailOpts{Label: kit.Lit("Main"), Groups: []NavGroup{{Label: kit.Lit("Main"), Items: []NavItem{
			{ID: "new", Label: kit.Lit("New"), Icon: "+", Href: "/new", Command: true, Within: pathIn("/")}}}}}.problems(),
		"BottomBar": BottomBarOpts{Items: []BottomBarItem{{ID: "new", Label: kit.Lit("New"), Icon: "+", Href: "/new", Command: true, Within: pathIn("/")}}}.problems(),
	} {
		if len(got) != 1 || !strings.Contains(got[0], "Within") {
			t.Errorf("%s: got problems %q, want one about Within", name, got)
		}
	}
}
