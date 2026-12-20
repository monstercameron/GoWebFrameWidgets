package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// TransferItem is an entry that can be moved between TransferList panes.
type TransferItem struct {
	ID       string
	Label    kit.Text
	Disabled bool
}

// TransferListOpts parameterises TransferList.
type TransferListOpts struct {
	kit.Common
	Items      []TransferItem
	Value      *rx.Signal[[]string]
	LeftLabel  kit.Text
	RightLabel kit.Text
	MoveRight  kit.Text
	MoveLeft   kit.Text
	MovedLabel kit.Text
	OnChange   func([]string)
	OnMove     func(moved int, toRight bool)
}

var transferListSheet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr); align-items: center; gap: var(--fw-space-md); min-width: 0"),
		css.Media(ds.BelowMD, css.Decls("grid-template-columns: minmax(0, 1fr)")),
		css.AttrSel("[data-disabled='true']", css.Decls("opacity: var(--fw-opacity-disabled)")))
}}

var transferPane = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("min-width: 0; padding: var(--fw-space-sm); border: var(--fw-line-default); border-radius: var(--fw-radius-md)"))
}}

var transferItems = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs); max-height: var(--fw-size-panel); overflow: auto; margin: 0; padding: 0; list-style: none"))
}}

// TransferList moves enabled items between two named sets while keeping the
// caller's value order stable. Disabled items remain in their current set.
func TransferList(ctx context.Context, o TransferListOpts) h.Node {
	id := o.ElementID(ctx, "transfer")
	if o.Value == nil {
		o.Value = rx.NewEqual([]string{}, func(a, b []string) bool { return slices.Equal(a, b) })
	}
	leftPicked := rx.NewEqual([]string{}, func(a, b []string) bool { return slices.Equal(a, b) })
	rightPicked := rx.NewEqual([]string{}, func(a, b []string) bool { return slices.Equal(a, b) })
	leftQuery, rightQuery, status := rx.New(""), rx.New(""), rx.New("")
	move := func(toRight bool) {
		if o.IsDisabled(rx.Untracked()) {
			return
		}
		current := o.Value.Peek()
		picked := rightPicked.Peek()
		if toRight {
			picked = leftPicked.Peek()
		}
		if len(picked) == 0 {
			return
		}
		picked = slices.DeleteFunc(slices.Clone(picked), func(id string) bool {
			for _, item := range o.Items {
				if item.ID == id {
					return item.Disabled
				}
			}
			return true
		})
		if len(picked) == 0 {
			return
		}
		set := make(map[string]bool, len(current)+len(picked))
		for _, id := range current {
			set[id] = true
		}
		if toRight {
			for _, id := range picked {
				set[id] = true
			}
		} else {
			for _, id := range picked {
				delete(set, id)
			}
		}
		next := make([]string, 0, len(set))
		for _, item := range o.Items {
			if set[item.ID] {
				next = append(next, item.ID)
			}
		}
		o.Value.Set(next)
		leftPicked.Set([]string{})
		rightPicked.Set([]string{})
		if o.OnChange != nil {
			o.OnChange(slices.Clone(next))
		}
		if o.OnMove != nil {
			o.OnMove(len(picked), toRight)
		}
		status.Set(strconv.Itoa(len(picked)) + " " + o.MovedLabel.Resolve(ctx))
	}
	pane := func(label kit.Text, filter *rx.Signal[[]string], query *rx.Signal[string], right bool) h.Node {
		items := make([]h.Item, 0, len(o.Items))
		for _, item := range o.Items {
			item := item
			visible := func(t *rx.Track) bool {
				inRight := slices.Contains(o.Value.Get(t), item.ID)
				return inRight == right && strings.Contains(strings.ToLower(item.Label.Resolve(ctx)), strings.ToLower(strings.TrimSpace(query.Get(t))))
			}
			checked := rx.New(slices.Contains(filter.Peek(), item.ID))
			common := inner(o.Common)
			common.ID = id + "-" + item.ID
			common.Disabled = func(t *rx.Track) bool { return o.IsDisabled(t) || item.Disabled }
			control := kit.Checkbox(ctx, kit.CheckboxOpts{Common: common, Label: item.Label, Checked: checked, OnChange: func(on bool) {
				if on {
					filter.Set(append(slices.Clone(filter.Peek()), item.ID))
					return
				}
				filter.Set(slices.DeleteFunc(slices.Clone(filter.Peek()), func(id string) bool { return id == item.ID }))
			}})
			row := h.If(visible, func(context.Context) h.Node {
				return h.Li(control)
			})
			items = append(items, h.Item(row))
		}
		searchCommon := inner(o.Common)
		if right {
			searchCommon.ID = id + "-right-search"
		} else {
			searchCommon.ID = id + "-left-search"
		}
		return h.Section(transferPane.Sheet(), h.H3(label.Node(ctx)), kit.SearchField(ctx, kit.SearchFieldOpts{Common: searchCommon, Label: label, Value: query}), h.Ul(append([]h.Item{transferItems.Sheet()}, items...)...))
	}
	left, right := pane(o.LeftLabel, leftPicked, leftQuery, false), pane(o.RightLabel, rightPicked, rightQuery, true)
	leftCommon, rightCommon := inner(o.Common), inner(o.Common)
	leftCommon.ID, rightCommon.ID = id+"-move-right", id+"-move-left"
	leftCommon.Disabled = func(t *rx.Track) bool { return o.IsDisabled(t) || len(leftPicked.Get(t)) == 0 }
	rightCommon.Disabled = func(t *rx.Track) bool { return o.IsDisabled(t) || len(rightPicked.Get(t)) == 0 }
	buttons := h.Div(kit.Button(ctx, kit.ButtonOpts{Common: leftCommon, Label: o.MoveRight, Variant: kit.Secondary, OnClick: func() { move(true) }}),
		kit.Button(ctx, kit.ButtonOpts{Common: rightCommon, Label: o.MoveLeft, Variant: kit.Secondary, OnClick: func() { move(false) }}))
	items := box(ctx, o.Common, id, transferListSheet.Sheet())
	items = append(items, left, buttons, right, h.Span(feedback.Change(o.Common, func(t *rx.Track) int { return len(o.Value.Get(t)) }, "fade"), h.Role("status"), h.Aria("live", "polite"), h.Text(func(t *rx.Track) string { return status.Get(t) })), hint(ctx, o.Common, id))
	return o.Themed(h.Div(items...), true)
}
