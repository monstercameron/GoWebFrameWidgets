package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// TreeSelectOpts parameterises TreeSelect.
type TreeSelectOpts struct {
	kit.Common
	Label          kit.Text
	Placeholder    kit.Text
	Nodes          []TreeItem
	LazyIDs        []string
	LoadChildren   func(id string) []TreeItem
	SelectedIDs    *rx.Signal[[]string]
	ExpandedIDs    *rx.Signal[[]string]
	Multiple       bool
	SummaryLimit   int
	ClearLabel     kit.Text
	CreateLabel    kit.Text
	DuplicateLabel kit.Text
	OnCreate       func(label string) (id string)
	OnChange       func([]string)
}

var treeSelectRoot = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: relative; display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0"))
}}

var treeSelectPanel = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: absolute; z-index: var(--fw-z-overlay); inset-inline: 0; top: 100%; display: flex; flex-direction: column; gap: var(--fw-space-xs); max-height: var(--fw-size-panel); overflow: auto; padding: var(--fw-space-sm); border: var(--fw-line-default); border-radius: var(--fw-radius-md); background: var(--fw-surface); box-shadow: var(--fw-shadow-float)"))
}}

var treeSelectOption = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-xs); min-height: var(--fw-touch-target); padding-inline-start: var(--fw-space-sm); border-radius: var(--fw-radius-sm); cursor: pointer; overflow-wrap: anywhere"),
		css.Hover(css.Decls("background: var(--fw-subtle-hover)")), ds.FocusRing,
		css.AttrSel(`[aria-disabled="true"]`, css.Decls(disabledLook)), css.AttrSel(`[aria-checked="mixed"]`, css.Decls("background: var(--fw-accent-tint)")), ds.Touch())
}}

// TreeSelect is a searchable hierarchical picker. Matching descendants retain
// their ancestor path, while controlled selections remain intact during search.
func TreeSelect(ctx context.Context, o TreeSelectOpts) h.Node {
	selected := o.SelectedIDs
	if selected == nil {
		selected = rx.NewEqual([]string{}, func(a, b []string) bool { return slices.Equal(a, b) })
	}
	expanded := o.ExpandedIDs
	if expanded == nil {
		expanded = rx.NewEqual([]string{}, func(a, b []string) bool { return slices.Equal(a, b) })
	}
	open, query := rx.New(false), rx.New("")
	createError := rx.New(false)
	loadVersion := rx.New(0)
	loaded := make(map[string][]TreeItem)
	lazy := make(map[string]bool, len(o.LazyIDs))
	for _, id := range o.LazyIDs {
		lazy[id] = true
	}
	trigger := &h.ElRef{}
	id := o.ElementID(ctx, "treesel")
	panelID := id + "-panel"
	rowRefs := make(map[string]*h.ElRef)
	var flatIDs []string
	selectedText := func(t *rx.Track) string {
		_ = loadVersion.Get(t)
		ids := selected.Get(t)
		labels := make(map[string]string, len(o.Nodes))
		var walk func([]TreeItem, string)
		walk = func(nodes []TreeItem, path string) {
			for _, n := range nodes {
				name := n.Label.Resolve(ctx)
				full := name
				if path != "" {
					full = path + " / " + name
				}
				labels[n.ID] = full
				walk(n.Children, full)
			}
		}
		walk(o.Nodes, "")
		for _, nodes := range loaded {
			walk(nodes, "")
		}
		out := make([]string, 0, len(ids))
		for _, id := range ids {
			label := labels[id]
			if label == "" {
				label = id
			}
			out = append(out, label)
		}
		if len(out) == 0 {
			return o.Placeholder.Resolve(ctx)
		}
		limit := o.SummaryLimit
		if limit < 1 {
			limit = 2
		}
		if len(out) > limit {
			return strings.Join(out[:limit], ", ") + " +" + strconv.Itoa(len(out)-limit)
		}
		return strings.Join(out, ", ")
	}
	change := func(ids []string) {
		if !o.Multiple && len(ids) > 1 {
			ids = ids[len(ids)-1:]
		}
		selected.Set(ids)
		if o.OnChange != nil {
			o.OnChange(slices.Clone(ids))
		}
	}
	toggleBranch := func(id string) {
		current := slices.Clone(expanded.Peek())
		if slices.Contains(current, id) {
			current = slices.DeleteFunc(current, func(openID string) bool { return openID == id })
		} else {
			current = append(current, id)
			if lazy[id] && o.LoadChildren != nil {
				loaded[id] = o.LoadChildren(id)
				loadVersion.Set(loadVersion.Peek() + 1)
			}
		}
		expanded.Set(current)
	}
	var rows func([]TreeItem, rx.Getter[string], bool) []h.Item
	rows = func(nodes []TreeItem, parentPath rx.Getter[string], disabled bool) []h.Item {
		out := make([]h.Item, 0, len(nodes))
		for _, item := range nodes {
			item := item
			if rowRefs[item.ID] == nil {
				rowRefs[item.ID] = &h.ElRef{}
			}
			if !slices.Contains(flatIDs, item.ID) {
				flatIDs = append(flatIDs, item.ID)
			}
			label := item.Label.Getter(ctx)
			fullPathAt := func(t *rx.Track) string {
				name := label(t)
				if parentPath == nil || parentPath(t) == "" {
					return name
				}
				return parentPath(t) + " / " + name
			}
			blocked := disabled || item.Disabled
			match := func(t *rx.Track) bool {
				q := strings.ToLower(strings.TrimSpace(query.Get(t)))
				return q == "" || strings.Contains(strings.ToLower(fullPathAt(t)), q)
			}
			picked := func(t *rx.Track) bool { return slices.Contains(selected.Get(t), item.ID) }
			isExpanded := func(t *rx.Track) bool { return slices.Contains(expanded.Get(t), item.ID) }
			childrenItems := item.Children
			if loadedItems, ok := loaded[item.ID]; ok {
				childrenItems = loadedItems
			}
			hasChildren := len(childrenItems) > 0 || lazy[item.ID]
			mixed := func(t *rx.Track) bool {
				_ = loadVersion.Get(t)
				ids := selected.Get(t)
				all, any := true, false
				var descendants []string
				var walk func([]TreeItem)
				walk = func(children []TreeItem) {
					for _, child := range children {
						if child.Disabled {
							continue
						}
						descendants = append(descendants, child.ID)
						walk(child.Children)
					}
				}
				walk(childrenItems)
				if len(descendants) == 0 {
					return false
				}
				for _, id := range descendants {
					has := slices.Contains(ids, id)
					any = any || has
					all = all && has
				}
				return any && !all
			}
			visible := func(t *rx.Track) bool {
				_ = loadVersion.Get(t)
				q := strings.TrimSpace(query.Get(t))
				if q == "" {
					return true
				}
				if match(t) {
					return true
				}
				return treeSelectHasMatch(childrenItems, fullPathAt, q, ctx)
			}
			labelNode := h.Span(h.Text(fullPathAt))
			row := h.IfElse(visible, func(context.Context) h.Node {
				return h.Div(treeSelectOption.Sheet(), h.Role("treeitem"), h.BindAttr("aria-checked", func(t *rx.Track) string {
					if mixed(t) {
						return "mixed"
					}
					if picked(t) {
						return "true"
					}
					return "false"
				}), h.BindAttr("aria-disabled", flag(rx.Const(blocked))), h.BindAttr("aria-expanded", func(t *rx.Track) string {
					if !hasChildren {
						return ""
					}
					return flag(rx.Const(isExpanded(t)))(t)
				}), h.Attr("tabindex", "0"), h.Ref(rowRefs[item.ID]), h.OnKeyDown(func(e h.Event) {
					switch e.Key() {
					case "Enter", " ":
						e.PreventDefault()
						selectTreeItem(item, blocked, o, selected, change)
					case "ArrowRight":
						if hasChildren && !isExpanded(rx.Untracked()) {
							e.PreventDefault()
							toggleBranch(item.ID)
						}
					case "ArrowLeft":
						if hasChildren && isExpanded(rx.Untracked()) {
							e.PreventDefault()
							toggleBranch(item.ID)
						}
					case "ArrowDown", "ArrowUp", "Home", "End":
						e.PreventDefault()
						at := slices.Index(flatIDs, item.ID)
						step, target := 1, at+1
						if e.Key() == "ArrowUp" {
							step, target = -1, at-1
						}
						if e.Key() == "Home" {
							step, target = 1, 0
						}
						if e.Key() == "End" {
							step, target = -1, len(flatIDs)-1
						}
						for target >= 0 && target < len(flatIDs) {
							if ref := rowRefs[flatIDs[target]]; ref != nil && ref.IsConnected() {
								ref.Focus()
								break
							}
							target += step
						}
					}
				}), h.On("click", func(e h.Event) {
					if blocked || o.IsDisabled(rx.Untracked()) {
						return
					}
					selectTreeItem(item, blocked, o, selected, change)
				}), labelNode)
			}, func(context.Context) h.Node { return h.Span() })
			entry := []h.Item{row}
			if hasChildren {
				entry = append(entry, h.Button(h.Type("button"), feedback.Change(o.Common, isExpanded, "scale"), h.Aria("label", item.Label.Resolve(ctx)), h.BindAttr("aria-expanded", func(t *rx.Track) string { return flag(rx.Const(isExpanded(t)))(t) }), h.On("click", func(e h.Event) {
					e.StopPropagation()
					toggleBranch(item.ID)
				}), h.T("⌄")), h.IfElse(func(t *rx.Track) bool {
					_ = loadVersion.Get(t)
					return strings.TrimSpace(query.Get(t)) != "" || isExpanded(t)
				}, func(context.Context) h.Node {
					current := item.Children
					if loadedItems, ok := loaded[item.ID]; ok {
						current = loadedItems
					}
					nested := rows(current, fullPathAt, blocked)
					if len(nested) == 0 {
						return h.Span()
					}
					return h.Div(append([]h.Item{h.Role("group")}, nested...)...)
				}, func(context.Context) h.Node { return h.Span() }))
			}
			out = append(out, h.Item(h.Div(append([]h.Item{h.Role("none")}, entry...)...)))
		}
		return out
	}
	panel := anim.Presence(open.Get, o.Transition(ds.FadeTrans), func(ctx context.Context, phase rx.Read[anim.Phase]) h.Node {
		search := kit.SearchField(ctx, kit.SearchFieldOpts{Common: kit.Common{ID: id + "-search", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Mode: o.Mode}, Label: o.Label, Value: query, OnInput: func(string) { createError.Set(false) }})
		content := []h.Item{search, h.Div(append([]h.Item{h.Role("tree")}, rows(o.Nodes, nil, false)...)...)}
		if o.OnCreate != nil && !o.CreateLabel.Zero() {
			content = append(content, h.Button(h.Type("button"), o.CreateLabel.Attr(ctx, "aria-label"), h.On("click", func(h.Event) {
				name := strings.TrimSpace(query.Peek())
				if name == "" {
					return
				}
				var duplicate bool
				var walk func([]TreeItem)
				walk = func(nodes []TreeItem) {
					for _, item := range nodes {
						duplicate = duplicate || strings.EqualFold(strings.TrimSpace(item.Label.Resolve(ctx)), name)
						walk(item.Children)
					}
				}
				walk(o.Nodes)
				for _, nodes := range loaded {
					walk(nodes)
				}
				if duplicate {
					createError.Set(true)
					return
				}
				id := o.OnCreate(name)
				if id == "" {
					return
				}
				var duplicateID bool
				var findID func([]TreeItem)
				findID = func(nodes []TreeItem) {
					for _, item := range nodes {
						duplicateID = duplicateID || item.ID == id
						findID(item.Children)
					}
				}
				findID(o.Nodes)
				for _, nodes := range loaded {
					findID(nodes)
				}
				if duplicateID {
					createError.Set(true)
					return
				}
				createError.Set(false)
				change(append(slices.Clone(selected.Peek()), id))
				open.Set(false)
				trigger.Focus()
			}), o.CreateLabel.Node(ctx)))
			if !o.DuplicateLabel.Zero() {
				content = append(content, anim.IfInOut(createError.Get, o.Transition(ds.FadeTrans), anim.Transition{}, func(context.Context) h.Node { return h.P(h.Role("alert"), o.DuplicateLabel.Node(ctx)) }))
			}
		}
		if !o.ClearLabel.Zero() {
			content = append(content, h.Button(h.Type("button"), h.On("click", func(h.Event) { change([]string{}) }), o.ClearLabel.Node(ctx)))
		}
		return h.Div(append([]h.Item{treeSelectPanel.Sheet(), h.ID(panelID), h.BindBoolAttr("inert", func(t *rx.Track) bool { return phase.Get(t) == anim.PhaseExiting }), h.OnKeyDown(func(e h.Event) {
			if e.Key() == "Escape" {
				e.PreventDefault()
				open.Set(false)
				trigger.Focus()
			}
		})}, content...)...)
	})
	summary := rx.NewMemo(ctx, selectedText)
	triggerCommon := o.Common
	triggerCommon.ID = ""
	triggerCommon.Attrs = append(triggerCommon.Attrs, feedback.Change(o.Common, summary.Get, "fade"), h.Ref(trigger), o.Label.Attr(ctx, "aria-label"), h.Aria("haspopup", "tree"), h.ID(id), h.Attr("aria-controls", panelID), h.BindAttr("aria-expanded", flag(open.Get)))
	triggerButton := kit.Button(ctx, kit.ButtonOpts{Common: triggerCommon, Label: kit.Fn(summary.Get), Variant: kit.Outline, OnClick: func() { open.Set(!open.Peek()) }, Events: kit.ButtonEvents{OnKeyDown: func(e h.Event) {
		if e.Key() == "Escape" {
			open.Set(false)
			trigger.Focus()
		}
	}}})
	return o.Themed(h.Div(treeSelectRoot.Sheet(), h.Span(o.Label.Node(ctx)), triggerButton, panel, hint(ctx, o.Common, id)), true)
}

func treeSelectHasMatch(nodes []TreeItem, parentPath rx.Getter[string], query string, ctx context.Context) bool {
	for _, item := range nodes {
		label := item.Label.Getter(ctx)
		full := func(t *rx.Track) string {
			name := label(t)
			if parentPath == nil || parentPath(t) == "" {
				return name
			}
			return parentPath(t) + " / " + name
		}
		if strings.Contains(strings.ToLower(full(rx.Untracked())), strings.ToLower(query)) || treeSelectHasMatch(item.Children, full, query, ctx) {
			return true
		}
	}
	return false
}

func selectTreeItem(item TreeItem, blocked bool, o TreeSelectOpts, selected *rx.Signal[[]string], change func([]string)) {
	if blocked || o.IsDisabled(rx.Untracked()) {
		return
	}
	current := slices.Clone(selected.Peek())
	if slices.Contains(current, item.ID) {
		remove := map[string]bool{item.ID: true}
		var descendants func([]TreeItem)
		descendants = func(nodes []TreeItem) {
			for _, child := range nodes {
				if child.Disabled {
					continue
				}
				remove[child.ID] = true
				descendants(child.Children)
			}
		}
		descendants(item.Children)
		current = slices.DeleteFunc(current, func(id string) bool { return remove[id] })
	} else {
		current = append(current, item.ID)
		if o.Multiple {
			var descendants func([]TreeItem)
			descendants = func(nodes []TreeItem) {
				for _, child := range nodes {
					if child.Disabled {
						continue
					}
					if !slices.Contains(current, child.ID) {
						current = append(current, child.ID)
					}
					descendants(child.Children)
				}
			}
			descendants(item.Children)
		}
	}
	change(current)
}
