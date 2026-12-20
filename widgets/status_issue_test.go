//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestEmptyStateAlignmentLayoutAndIllustrationPrecedence(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return EmptyState(ctx, EmptyOpts{Common: kit.Common{ID: "empty"}, Icon: "ignored", Leading: func(context.Context) h.Node { return h.Span(h.ID("illustration"), h.T("◎")) },
			Title: kit.Lit("No readings"), Alignment: EmptyStart, Layout: EmptySideBySide, Gap: GapLG, Actions: []Action{{ID: "record", Label: kit.Lit("Record")}, {ID: "import", Label: kit.Lit("Import")}}})
	})
	root := dom.QueryAll("#empty")[0]
	if got, _ := root.Attr("data-align"); got != "start" {
		t.Errorf("alignment = %q, want start", got)
	}
	if got, _ := root.Attr("data-layout"); got != "side-by-side" {
		t.Errorf("layout = %q, want side-by-side", got)
	}
	if got := len(dom.QueryAll("#illustration")); got != 1 {
		t.Errorf("illustrations = %d, want 1", got)
	}
	if got := len(dom.QueryAll("#empty button")); got != 2 {
		t.Errorf("actions = %d, want 2", got)
	}
}

func TestBadgeAnchorHideZeroAndCountAwareRemovalName(t *testing.T) {
	count := rx.New(0)
	removed := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Badge(ctx, BadgeOpts{Common: kit.Common{ID: "badge"}, Count: count.Get, Max: 99, HideZero: true,
			Anchor: func(ctx context.Context) h.Node {
				return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "anchor"}, Label: kit.Lit("Notifications")})
			},
			OnRemove: func() { removed++ }})
	})
	if got := len(dom.QueryAll("#badge[data-badge][data-hidden='true']")); got != 1 {
		t.Errorf("hidden badge count = %d, want 1", got)
	}
	if got := len(dom.QueryAll("#anchor")); got != 1 {
		t.Errorf("operable anchors = %d, want 1", got)
	}
	if got := len(dom.QueryAll("#anchor button")); got != 0 {
		t.Errorf("nested interactive elements in anchor = %d, want 0", got)
	}
	count.Set(120)
	badge := dom.QueryAll("#badge[data-badge]")[0]
	if got := badge.Text(); !strings.HasPrefix(got, "99+") {
		t.Errorf("badge count = %q, want text beginning with 99+", got)
	}
	button := dom.QueryAll("#badge button")[0]
	if got, _ := button.Attr("aria-label"); !strings.Contains(got, "120") {
		t.Errorf("remove label = %q, want actual count", got)
	}
	button.Click()
	if removed != 1 {
		t.Errorf("remove callbacks = %d, want 1", removed)
	}
	disabled := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Badge(ctx, BadgeOpts{Common: kit.Common{ID: "disabled-badge", Disabled: func(*rx.Track) bool { return true }}, Label: kit.Lit("Alarm"),
			RemoveLabel: kit.Lit("Remove alarm"), OnRemove: func() { removed++ }})
	})
	remove := disabled.QueryAll("#disabled-badge button")[0]
	if got, _ := remove.Attr("aria-label"); got != "Remove alarm" {
		t.Errorf("custom remove label = %q, want Remove alarm", got)
	}
	remove.Click()
	if removed != 1 {
		t.Errorf("remove callbacks after disabled click = %d, want 1", removed)
	}
}

func TestAvatarGroupZeroOneAndOverflowMembers(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		members := []AvatarMember{
			{ID: "one", Name: "A very long repeated member name", Src: "/missing-avatar.svg"},
			{ID: "two", Name: "A very long repeated member name"},
			{ID: "three", Name: "Grace Hopper"},
			{ID: "four", Name: "Alan Turing"},
			{ID: "five", Name: "Margaret Hamilton"},
			{ID: "six", Name: "Katherine Johnson"},
			{ID: "seven", Name: "Barbara Liskov"},
			{ID: "eight", Name: "Donald Knuth"},
		}
		return h.Div(
			AvatarGroup(ctx, AvatarGroupOpts{Common: kit.Common{ID: "group-zero"}, Label: kit.Lit("No owners")}),
			AvatarGroup(ctx, AvatarGroupOpts{Common: kit.Common{ID: "group-one"}, Label: kit.Lit("One owner"), Members: members[:1]}),
			AvatarGroup(ctx, AvatarGroupOpts{Common: kit.Common{ID: "group-eight"}, Label: kit.Lit("Eight owners"), Members: members, MaxVisible: 3, Overlap: true}),
		)
	})
	if got := len(dom.QueryAll("#group-zero [data-avatar-member]")); got != 0 {
		t.Errorf("zero-member avatars = %d, want 0", got)
	}
	if got := len(dom.QueryAll("#group-one [data-avatar-member]")); got != 1 {
		t.Errorf("one-member avatars = %d, want 1", got)
	}
	if got := len(dom.QueryAll("#group-eight [data-avatar-member]")); got != 3 {
		t.Errorf("visible avatars = %d, want 3", got)
	}
	eight := dom.QueryAll("#group-eight")
	if len(eight) != 1 {
		t.Fatalf("eight-member groups = %d, want 1", len(eight))
	}
	if got := eight[0].Text(); !strings.Contains(got, "+5") {
		t.Errorf("overflow label = %q, want +5", got)
	}
	if got := len(dom.QueryAll(`#group-eight img[src="/missing-avatar.svg"]`)); got != 1 {
		t.Errorf("broken portrait fixtures = %d, want 1", got)
	}
}

func TestStatusCountMessagesAreMergedForEveryLocale(t *testing.T) {
	for _, locale := range []string{"en", "es", "ar"} {
		catalog := Catalog(locale)
		for _, key := range []string{"wg.avatar-group.more", "wg.badge.remove-count"} {
			if got := catalog[key]; !strings.Contains(got, "{count}") {
				t.Errorf("%s[%q] = %q, want a count template", locale, key, got)
			}
		}
	}
}

func TestAvatarFallbackBackgroundAndAvatarGroupPopover(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			Avatar(ctx, AvatarOpts{Common: kit.Common{ID: "avatar"}, Name: "李", Fallback: kit.Lit("AL"), Background: ToneInfo, Status: ToneSuccess, StatusLabel: kit.Lit("Online")}),
			AvatarGroup(ctx, AvatarGroupOpts{Common: kit.Common{ID: "owners"}, Label: kit.Lit("Owners"), Summary: kit.Lit("Manage owners"), MemberPopover: true,
				MaxVisible: 1, Members: []AvatarMember{{ID: "one", Name: "Long Duplicate Name"}, {ID: "two", Name: "Long Duplicate Name"}}}),
		)
	})
	avatar := dom.QueryAll("#avatar")[0]
	if got := avatar.Text(); got != "AL" {
		t.Errorf("fallback = %q, want AL", got)
	}
	if got, _ := avatar.Attr("aria-label"); got != "李, Online" {
		t.Errorf("accessible name = %q, want name and status once", got)
	}
	if got, _ := avatar.Attr("data-background-tone"); got != "info" {
		t.Errorf("background tone = %q, want info", got)
	}
	triggers := dom.QueryAll("button#owners")
	if len(triggers) != 1 {
		t.Fatalf("picker triggers = %d, want 1", len(triggers))
	}
	trigger := triggers[0]
	if got, _ := trigger.Attr("aria-haspopup"); got != "dialog" {
		t.Errorf("picker trigger haspopup = %q, want dialog", got)
	}
	trigger.Click()
	if got := len(dom.QueryAll("[role='dialog']")); got != 1 {
		t.Errorf("open member dialogs = %d, want 1", got)
	}
	if got := len(dom.QueryAll("[role='dialog'] [role='img']")); got != 2 {
		t.Errorf("popover member avatars = %d, want 2", got)
	}
}

func TestAvatarImageFailure(t *testing.T) {
	reports := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Avatar(ctx, AvatarOpts{Common: kit.Common{ID: "avatar", AriaLabel: kit.Lit("Account")}, Src: "/missing.png", Fallback: kit.Lit("A"), Status: ToneSuccess, StatusLabel: kit.Lit("Online"),
			OnImageError: func(src string) {
				reports++
				if src != "/missing.png" {
					t.Errorf("got failed source %q, want /missing.png", src)
				}
			},
		})
	})
	image := dom.QueryAll("#avatar img")[0]
	image.DispatchEventData("error", testkit.EventData{})
	if reports != 1 || len(dom.QueryAll("#avatar img")) != 0 {
		t.Fatalf("got %d reports and %d images, want one report and no image", reports, len(dom.QueryAll("#avatar img")))
	}
	avatar := dom.QueryAll("#avatar")[0]
	if label, _ := avatar.Attr("aria-label"); label != "Account, Online" || avatar.Text() != "A" {
		t.Errorf("got label %q and fallback %q, want Account, Online and A", label, avatar.Text())
	}
}
