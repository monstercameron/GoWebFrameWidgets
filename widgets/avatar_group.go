package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// AvatarMember is one person represented in an AvatarGroup.
type AvatarMember struct {
	ID          string
	Name        string
	Src         string
	AriaLabel   kit.Text
	Status      Tone
	StatusLabel kit.Text
}

// AvatarGroupOpts parameterises AvatarGroup.
type AvatarGroupOpts struct {
	kit.Common
	Label         kit.Text
	Members       []AvatarMember
	MaxVisible    int
	Overlap       bool
	Gap           Gap
	Summary       kit.Text
	Unassigned    func(context.Context) h.Node
	MemberPopover bool
	OnOpenChange  func(open bool)
}

var (
	avatarGroupStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: inline-flex; align-items: center; max-width: 100%; min-width: 0; gap: var(--c-avatar-gap, var(--fw-space-md))"),
			css.AttrSel(`[data-gap="xs"]`, css.Decls("--c-avatar-gap: var(--fw-space-xs)")),
			css.AttrSel(`[data-gap="sm"]`, css.Decls("--c-avatar-gap: var(--fw-space-sm)")),
			css.AttrSel(`[data-gap="md"]`, css.Decls("--c-avatar-gap: var(--fw-space-md)")),
			css.AttrSel(`[data-gap="lg"]`, css.Decls("--c-avatar-gap: var(--fw-space-lg)")),
			css.AttrSel(`[data-gap="xl"]`, css.Decls("--c-avatar-gap: var(--fw-space-xl)")),
			css.AttrSel(`[data-gap="none"]`, css.Decls("--c-avatar-gap: 0")),
			css.AttrSel(`[data-overlap="true"]`, css.Decls("gap: 0")))
	}}
	avatarOverlap = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; inline-size: calc(var(--c-icon) - var(--fw-space-sm))"))
	}}
	avatarGroupCount = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-grid; place-items: center; flex: none; min-width: var(--c-icon); min-height: var(--c-icon); padding-inline: var(--fw-space-2xs); border-radius: var(--fw-radius-full); background: var(--fw-surface-alt); color: var(--fw-fg); border: var(--fw-line-subtle); font-size: var(--fw-text-sm); font-variant-numeric: tabular-nums"))
	}}
	avatarGroupList = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0"))
	}}
	avatarGroupRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-sm); min-width: 0; overflow-wrap: anywhere"))
	}}
)

// AvatarGroup shows a compact set of people, with an optional keyboard
// accessible popover for the full member list.
func AvatarGroup(ctx context.Context, o AvatarGroupOpts) h.Node {
	if ds.Dev {
		p := named(o.Label, o.AriaLabel)
		ids := make([]string, len(o.Members))
		for i, member := range o.Members {
			ids[i] = member.ID
		}
		if len(o.Members) > 0 {
			p = append(p, duplicated("AvatarMember", ids)...)
		}
		warn("AvatarGroup", o.Common, p)
	}
	max := o.MaxVisible
	if max <= 0 {
		max = 4
	}
	if max > len(o.Members) {
		max = len(o.Members)
	}
	id := o.ElementID(ctx, "avatars")
	group := func(ctx context.Context, all bool) h.Node {
		visible := max
		if all {
			visible = len(o.Members)
		}
		groupID := id
		if o.MemberPopover {
			groupID += "-summary"
		}
		items := []h.Item{avatarGroupStyle.Sheet(), o.SizeAttr(), h.ID(groupID), h.Attr("data-gap", string(o.Gap)), h.Role("group")}
		if !o.MemberPopover {
			items = append(o.MotionItems(), items...)
		}
		name := o.Label
		if !o.AriaLabel.Zero() {
			name = o.AriaLabel
		}
		if !name.Zero() {
			items = append(items, name.Attr(ctx, "aria-label"))
		}
		if o.Overlap {
			items = append(items, h.Attr("data-overlap", "true"))
		}
		for i := 0; i < visible; i++ {
			member := o.Members[i]
			common := kit.Common{Size: o.Size, SizeFn: o.SizeFn, Mode: o.Mode, AriaLabel: member.AriaLabel}
			avatar := Avatar(ctx, AvatarOpts{Common: common, Name: member.Name, Src: member.Src, Status: member.Status, StatusLabel: member.StatusLabel})
			memberItems := []h.Item{h.Data("avatar-member", member.ID), avatar}
			if o.Overlap && i+1 < visible {
				memberItems = append(memberItems, avatarOverlap.Sheet())
			}
			items = append(items, h.Span(memberItems...))
		}
		if !all && len(o.Members) > visible {
			remaining := len(o.Members) - visible
			label := localizedCount(ctx, "wg.avatar-group.more", func(*rx.Track) int { return remaining })
			items = append(items, h.Span(avatarGroupCount.Sheet(), h.Role("img"), h.BindAttr("aria-label", label), h.T("+"+strconv.Itoa(remaining))))
		}
		if o.Unassigned != nil && !o.MemberPopover {
			items = append(items, h.Span(o.Unassigned(ctx)))
		}
		if !o.MemberPopover && !o.Summary.Zero() {
			items = append(items, h.Span(ds.Soft, o.Summary.Node(ctx)))
		}
		return h.Span(items...)
	}
	if !o.MemberPopover {
		return o.Themed(group(ctx, false), false)
	}
	return Popover(ctx, PopoverOpts{
		Common: o.Common, Label: o.Label, Title: o.Label, OnOpenChange: o.OnOpenChange,
		Trigger: func(ctx context.Context, attrs []h.Item) h.Node {
			label := o.Summary
			if label.Zero() {
				label = o.Label
			}
			return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Mode: o.Mode, AriaLabel: o.AriaLabel, Attrs: attrs}, Label: label,
				Leading: func(ctx context.Context) h.Node { return group(ctx, false) }})
		},
		Body: func(ctx context.Context) h.Node {
			rows := []h.Item{avatarGroupList.Sheet()}
			for _, member := range o.Members {
				member := member
				rows = append(rows, h.Div(avatarGroupRow.Sheet(), Avatar(ctx, AvatarOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Mode: o.Mode, AriaLabel: member.AriaLabel}, Name: member.Name,
					Src: member.Src, Status: member.Status, StatusLabel: member.StatusLabel}), h.Span(grow.Sheet(), h.T(member.Name))))
			}
			if o.Unassigned != nil {
				rows = append(rows, h.Div(avatarGroupRow.Sheet(), o.Unassigned(ctx)))
			}
			return h.Div(rows...)
		},
	})
}
