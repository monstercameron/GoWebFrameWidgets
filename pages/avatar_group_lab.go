package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// avatarGroupLab is the standalone live lab for the shared-ownership widget.
// The registry owner can add it to widgetLabs when the new widget is ready.
func avatarGroupLab() *lab {
	params := []*param{
		content("label", "Label", "Household members"),
		choose("members", "Members", "4", "0", "1", "4", "8"),
		choose("maxVisible", "MaxVisible", "3", "1", "3", "5"),
		choose("gap", "Gap", "md", "xs", "sm", "md", "lg", "xl"),
		toggle("overlap", "Overlap", true),
		toggle("brokenPortrait", "BrokenPortrait", false),
		toggle("unassigned", "Unassigned", false),
		toggle("memberPopover", "MemberPopover", true),
		content("summary", "Summary", "Manage owners"),
	}
	return widgetLab("feedback", "avatargroup", "AvatarGroup", events(params, "OnOpenChange"),
		func(ctx context.Context, l *lab) h.Node {
			members := syntheticAvatarMembers(l.num("members"), l.b("brokenPortrait"))
			o := widgets.AvatarGroupOpts{Common: demo(l), Label: l.text("label"), Members: members,
				MaxVisible: l.num("maxVisible"), Gap: gapFromLab(l.s("gap")), Overlap: l.b("overlap"), MemberPopover: l.b("memberPopover"), Summary: l.text("summary"),
			}
			if l.b("unassigned") {
				o.Unassigned = func(context.Context) h.Node { return h.Span(ds.Soft, h.T("Unassigned")) }
			}
			if l.b("onOpenChange") {
				o.OnOpenChange = func(open bool) { l.logf("OnOpenChange(" + strconv.FormatBool(open) + ")") }
			}
			return widgets.AvatarGroup(ctx, o)
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			g.add("Members", avatarGroupMembersCode(l.num("members"), g.has("brokenPortrait")))
			g.number("maxVisible", "MaxVisible", "4")
			g.from("gap", "Gap", map[string]string{"xs": "widgets.GapXS", "sm": "widgets.GapSM", "md": "widgets.GapMD", "lg": "widgets.GapLG", "xl": "widgets.GapXL"})
			g.yes("overlap", "Overlap")
			if g.has("unassigned") {
				g.add("Unassigned", `func(context.Context) h.Node { return h.Span(ds.Soft, h.T("Unassigned")) }`)
			}
			g.yes("memberPopover", "MemberPopover")
			g.str("summary", "Summary")
			g.on("OnOpenChange", "func(open bool) { /* picker opened or closed */ }")
			return g.call("AvatarGroup", "AvatarGroupOpts")
		})
}

func gapFromLab(value string) widgets.Gap {
	if value == "md" {
		return widgets.GapMD
	}
	return widgets.Gap(value)
}

func avatarGroupMembersCode(n int, brokenPortrait bool) string {
	members := syntheticAvatarMembers(n, brokenPortrait)
	code := "[]widgets.AvatarMember{"
	for i, member := range members {
		if i > 0 {
			code += ", "
		}
		code += "{ID: " + strconv.Quote(member.ID) + ", Name: " + strconv.Quote(member.Name) + "}"
		if member.Src != "" {
			code = code[:len(code)-1] + ", Src: " + strconv.Quote(member.Src) + "}"
		}
	}
	return code + "}"
}

func syntheticAvatarMembers(n int, brokenPortrait ...bool) []widgets.AvatarMember {
	names := []string{"Ada Lovelace", "Grace Hopper", "Alan Turing", "Margaret Hamilton", "Katherine Johnson", "Edsger Dijkstra", "Barbara Liskov", "Donald Knuth"}
	if n < 0 {
		n = 0
	}
	if n > len(names) {
		n = len(names)
	}
	members := make([]widgets.AvatarMember, n)
	for i := range n {
		members[i] = widgets.AvatarMember{ID: []string{"ada", "grace", "alan", "margaret", "katherine", "edsger", "barbara", "donald"}[i], Name: names[i]}
	}
	if len(members) > 0 && len(brokenPortrait) > 0 && brokenPortrait[0] {
		members[0].Src = "/missing-avatar.svg"
	}
	return members
}
