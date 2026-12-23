package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// TreeItem is a node of a Tree. A TreeSelect shows the Label alone.
type TreeItem struct {
	ID       string
	Label    kit.Text
	Icon     string // a glyph, drawn as text, such as "✓"; not an IconName
	Disabled bool
	Children []TreeItem
	// Href makes the whole row a link: Enter or a click follows it, and the
	// browser can open it in a new tab. A link is followed and not selected, so
	// it is left out of the selection; the row of the current page is marked.
	Href string
	// Detail is a quiet line below the label.
	Detail kit.Text
	// Trailing draws read-only content, such as an amount, at the end of the row.
	// It is read as part of the node's name. Links, buttons and fields do not
	// belong in it: a tree is one tab stop and its arrow keys never reach them.
	// For rows with their own actions use DataTable with SubRows.
	Trailing func(context.Context) h.Node
}

// linked reports whether the node is drawn as a link.
func (n TreeItem) linked() bool { return n.Href != "" && !n.Disabled }

// TreeOpts parameterises Tree.
type TreeOpts struct {
	kit.Common
	Label    kit.Text
	Nodes    []TreeItem
	Expanded []string // node IDs open at first
	Selected []string // node IDs selected at first
	// ExpandedIDs controls expansion when set and takes precedence over Expanded.
	// Tree changes are written back in tree order.
	ExpandedIDs *rx.Signal[[]string]
	// SelectedIDs controls selection when set and takes precedence over Selected.
	// Unknown IDs are ignored and writes use stable tree order.
	SelectedIDs *rx.Signal[[]string]
	Indent      TreeIndent
	Multi       bool               // several nodes can be selected
	Guides      bool               // lines down each level
	OnSelect    func(ids []string) // the selected node IDs, in tree order
	OnToggle    func(id string, expanded bool)
}

// TreeIndent selects the token step between nested tree levels.
type TreeIndent uint8

const (
	// TreeIndentDefault preserves the original large spacing token.
	TreeIndentDefault TreeIndent = iota
	// TreeIndentSmall uses the small spacing token.
	TreeIndentSmall
	// TreeIndentMedium uses the medium spacing token.
	TreeIndentMedium
	// TreeIndentLarge uses the large spacing token.
	TreeIndentLarge
	// TreeIndentXL uses the extra large spacing token.
	TreeIndentXL
)

var (
	treeList  = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("margin: 0; padding: 0; list-style: none")) }}
	treeGroup = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; padding: 0; padding-inline-start: var(--fw-space-lg); list-style: none"),
			css.AttrSel(`[data-guides="true"]`, css.Decls("margin-inline-start: var(--fw-space-sm); padding-inline-start: var(--fw-space-sm); border-inline-start: var(--fw-line-subtle)")),
			css.AttrSel(`[data-indent="1"]`, css.Decls("padding-inline-start: var(--fw-space-sm)")),
			css.AttrSel(`[data-indent="2"]`, css.Decls("padding-inline-start: var(--fw-space-md)")),
			css.AttrSel(`[data-indent="3"]`, css.Decls("padding-inline-start: var(--fw-space-lg)")),
			css.AttrSel(`[data-indent="4"]`, css.Decls("padding-inline-start: var(--fw-space-xl)")))
	}}
	treeRow = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; align-items: center; gap: var(--fw-space-xs); min-height: var(--c-icon); min-width: 0; padding: 0 var(--fw-space-xs); border-radius: var(--fw-radius-sm); cursor: pointer; overflow-wrap: break-word"),
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover(css.Decls("background: var(--fw-subtle-hover)")), ds.FocusRing, css.FocusVisible(css.Decls("outline-offset: calc(-1 * var(--fw-focus-width))")),
			css.AttrSel(`[aria-selected="true"]`, css.Decls("background: var(--fw-fg); color: var(--fw-bg); --w-quiet: var(--fw-bg)")),
			css.AttrSel(`[data-link="true"]`, css.Decls("color: inherit; text-decoration: none")),
			css.AttrSel(`[aria-current="page"]`, css.Decls("background: var(--fw-fg); color: var(--fw-bg); --w-quiet: var(--fw-bg)")),
			css.AttrSel(`[data-detail="true"]`, css.Decls("padding-block: var(--fw-space-2xs)")),
			css.AttrSel(`[aria-disabled="true"]`, css.Decls(disabledLook)), ds.Touch())
	}}
	treeDetail = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: block; font-size: var(--fw-text-sm); color: var(--w-quiet, var(--fw-muted))"))
	}}
	treeTrailing = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 0 1 auto; min-width: 0; text-align: end; font-variant-numeric: tabular-nums"))
	}}
	treeMark = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: none; width: var(--fw-text-lg); text-align: center; direction: ltr"),
			motion(css.Transition("var(--fw-transition-transform)")),
			css.AttrSel(`[data-point="right"]`, css.Decls("transform: rotate(calc(-2 * var(--fw-motion-turn)))")),
			css.AttrSel(`[data-point="left"]`, css.Decls("transform: rotate(calc(2 * var(--fw-motion-turn)))")))
	}}
)

// Tree shows a hierarchy that opens and closes, with the arrow keys and
// type-ahead of a file browser.
func Tree(ctx context.Context, o TreeOpts) h.Node {
	if ds.Dev {
		warn("Tree", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "tree")
	locale := i18n.Locale(ctx)
	labels := make(map[string]kit.Text)
	links := make(map[string]bool)
	// Every row has its element from the start: a change of the selection can read
	// the map on another goroutine while the rows are drawn.
	rowRefs := make(map[string]*h.ElRef)
	var model func(nodes []TreeItem) []a11y.TreeNode
	model = func(nodes []TreeItem) []a11y.TreeNode {
		out := make([]a11y.TreeNode, len(nodes))
		for i, n := range nodes {
			labels[n.ID] = n.Label
			rowRefs[n.ID] = &h.ElRef{}
			if n.linked() {
				links[n.ID] = true
			}
			out[i] = a11y.TreeNode{ID: n.ID, Disabled: n.Disabled, Children: model(n.Children)}
		}
		return out
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	initialExpanded, initialSelected := o.Expanded, o.Selected
	if o.ExpandedIDs != nil {
		initialExpanded = o.ExpandedIDs.Peek()
	}
	if o.SelectedIDs != nil {
		initialSelected = o.SelectedIDs.Peek()
	}
	nodes := model(o.Nodes)
	if len(links) > 0 {
		initialSelected = slices.DeleteFunc(slices.Clone(initialSelected), func(id string) bool { return links[id] })
	}
	var syncing bool
	var tree *a11y.TreeView
	var onSelect func(id string, selected bool)
	if o.OnSelect != nil || o.SelectedIDs != nil {
		onSelect = func(id string, selected bool) {
			if syncing {
				return
			}
			picked := treeSelectedOrder(o.Nodes, tree)
			if o.SelectedIDs != nil {
				o.SelectedIDs.Set(picked)
			}
			if o.OnSelect != nil {
				o.OnSelect(picked)
			}
		}
	}
	onToggle := o.OnToggle
	if o.ExpandedIDs != nil || o.SelectedIDs != nil || onToggle != nil {
		wrappedToggle := func(id string, expanded bool) {
			if syncing {
				return
			}
			if o.ExpandedIDs != nil {
				o.ExpandedIDs.Set(treeExpandedOrder(o.Nodes, tree))
			}
			if onToggle != nil {
				onToggle(id, expanded)
			}
		}
		tree = a11y.NewTreeView(ctx, a11y.TreeOptions{Nodes: nodes, MultiSelect: o.Multi, InitialExpanded: initialExpanded, InitialSelected: initialSelected, OnSelect: onSelect, OnToggle: wrappedToggle})
	} else {
		tree = a11y.NewTreeView(ctx, a11y.TreeOptions{Nodes: nodes, MultiSelect: o.Multi, InitialExpanded: initialExpanded, InitialSelected: initialSelected, OnSelect: onSelect, OnToggle: onToggle})
	}
	if o.ExpandedIDs != nil || o.SelectedIDs != nil {
		rx.WatchSync(ctx, func(t *rx.Track) {
			wantExp, wantSel := initialExpanded, initialSelected
			if o.ExpandedIDs != nil {
				wantExp = o.ExpandedIDs.Get(t)
			}
			if o.SelectedIDs != nil {
				wantSel = o.SelectedIDs.Get(t)
			}
			syncing = true
			defer func() { syncing = false }()
			if o.ExpandedIDs != nil {
				wantExp = treeIDsInOrder(o.Nodes, wantExp, true)
				if !slices.Equal(o.ExpandedIDs.Peek(), wantExp) {
					o.ExpandedIDs.Set(wantExp)
				}
			}
			if o.SelectedIDs != nil {
				wantSel = treeIDsInOrder(o.Nodes, wantSel, false)
				if !o.Multi && len(wantSel) > 1 {
					wantSel = wantSel[:1]
				}
				if !slices.Equal(o.SelectedIDs.Peek(), wantSel) {
					o.SelectedIDs.Set(wantSel)
				}
			}
			previousFocus := tree.FocusedIDSignal().Peek()
			syncTreeIDs(o.Nodes, tree, wantExp, wantSel, o.Multi)
			if focused := tree.FocusedIDSignal().Peek(); focused != "" && focused != previousFocus {
				if ref := rowRefs[focused]; ref != nil && ref.IsConnected() {
					ref.Focus()
				}
			}
		})
	}
	selected := func(t *rx.Track, id string) bool {
		if o.SelectedIDs == nil {
			return tree.IsSelected(t, id)
		}
		for _, picked := range o.SelectedIDs.Get(t) {
			if picked == id {
				return true
			}
		}
		return false
	}
	var tops h.ElRef
	if len(links) > 0 {
		// The model moves the focus to the rows it draws itself, and a link row is
		// drawn here because the model would select it on Enter instead of
		// following it. So follow the model onto a link while the tree has focus.
		rx.WatchSync(ctx, func(t *rx.Track) {
			id := tree.FocusedID(t)
			if ref := rowRefs[id]; links[id] && ref != nil && tops.Find(":focus").IsConnected() {
				ref.Focus()
			}
		})
	}
	guides := "false"
	if o.Guides {
		guides = "true"
	}
	// Keep one model across locale and disabled changes. The passive view
	// exposes its current selection without installing interaction handlers.
	var rows func(ctx context.Context, nodes []TreeItem, level int, disabled bool) []h.Item
	rows = func(ctx context.Context, nodes []TreeItem, level int, disabled bool) []h.Item {
		out := make([]h.Item, 0, len(nodes))
		for _, n := range nodes {
			n := n
			open := func(t *rx.Track) bool { return tree.IsExpanded(t, n.ID) }
			mark := []h.Item{treeMark.Sheet(), h.Aria("hidden", "true")}
			if len(n.Children) != 0 {
				mark = append(mark, h.T("\u25be"), h.BindAttr("data-point", func(t *rx.Track) string {
					if open(t) {
						return "down"
					}
					if i18n.Dir(locale(t)) == "rtl" {
						return "left"
					}
					return "right"
				}))
			}
			if !disabled && !n.Disabled && len(n.Children) != 0 {
				mark = append(mark, h.On("click", func(e h.Event) {
					e.StopPropagation()
					e.PreventDefault() // the row may be a link
					tree.FocusedIDSignal().Set(n.ID)
					tree.Toggle(n.ID)
				}))
			}
			row := []h.Item{treeRow.Sheet(), o.SizeAttr(), h.Data("node", n.ID)}
			link := n.linked() && !disabled
			if link {
				row = append(row, h.Attr("data-link", "true"), h.Role("treeitem"), h.ID(tree.NodeID(n.ID)), h.Aria("level", strconv.Itoa(level)),
					h.BindAttr("tabindex", func(t *rx.Track) string {
						if tree.FocusedID(t) == n.ID {
							return "0"
						}
						return "-1"
					}),
					h.OnFocus(func(h.Event) { tree.FocusedIDSignal().Set(n.ID) }),
					h.OnKeyDown(func(e h.Event) {
						if e.Key() == "Enter" || e.AltKey() || e.CtrlKey() || e.MetaKey() || e.ShiftKey() {
							return // the browser follows the link, or opens it elsewhere
						}
						if e.Key() == " " {
							e.PreventDefault() // a link has no selection to change, and the page should stay put
							return
						}
						if tree.HandleKeyDown(e.Key()) {
							e.PreventDefault()
							e.StopPropagation()
						}
					}))
				if len(n.Children) != 0 {
					row = append(row, h.BindAttr("aria-expanded", flag(open)))
				}
			} else if disabled {
				row = append(row, h.Role("treeitem"), h.ID(tree.NodeID(n.ID)), h.Aria("disabled", "true"),
					h.Aria("level", strconv.Itoa(level)), h.BindAttr("aria-selected", flag(func(t *rx.Track) bool { return selected(t, n.ID) })))
				if len(n.Children) != 0 {
					row = append(row, h.BindAttr("aria-expanded", flag(open)))
				}
			} else {
				row = append(row, tree.Item(n.ID), h.BindAttr("aria-selected", flag(func(t *rx.Track) bool { return selected(t, n.ID) })))
			}
			row = append(row, h.Span(mark...))
			if n.Icon != "" {
				row = append(row, glyph(n.Icon))
			}
			text := []h.Item{grow.Sheet(), n.Label.Node(ctx)}
			if !n.Detail.Zero() {
				row = append(row, h.Attr("data-detail", "true"))
				text = append(text, h.T(" "), h.Span(treeDetail.Sheet(), n.Detail.Node(ctx)))
			}
			row = append(row, h.Ref(rowRefs[n.ID]), h.Span(text...))
			if n.Trailing != nil {
				row = append(row, h.T(" "), h.Span(treeTrailing.Sheet(), n.Trailing(ctx)))
			}
			li := []h.Item{h.Role("none")}
			if link {
				li = append(li, router.Link(n.Href, row...))
			} else {
				li = append(li, h.Div(row...))
			}
			if len(n.Children) > 0 {
				li = append(li, reveal(open, o.Common, func(ctx context.Context) h.Node {
					group := []h.Item{treeGroup.Sheet(), h.Role("group"), h.Attr("data-guides", guides)}
					if o.Indent != TreeIndentDefault {
						group = append(group, h.Attr("data-indent", strconv.Itoa(int(o.Indent))))
					}
					return h.Ul(append(group, rows(ctx, n.Children, level+1, disabled)...)...)
				}))
			}
			out = append(out, h.Li(li...))
		}
		return out
	}
	list := func(ctx context.Context, disabled bool) h.Node {
		attrs := []h.Item{treeList.Sheet(), h.Ref(&tops), tree.Tree(), name.Attr(ctx, "aria-label")}
		if disabled {
			attrs = append(attrs, h.Aria("disabled", "true"))
		} else {
			attrs = append(attrs, treeSearch(ctx, tree, labels))
		}
		return h.Ul(append(attrs, rows(ctx, o.Nodes, 1, disabled)...)...)
	}
	items := box(ctx, o.Common, id, root.Sheet())
	items = append(items, hint(ctx, o.Common, id), h.IfElse(o.Disabled,
		func(ctx context.Context) h.Node { return list(ctx, true) },
		func(ctx context.Context) h.Node { return list(ctx, false) }))
	return o.Themed(h.Div(items...), true)
}

// treeSearch resolves the current language on each keypress. Only mounted
// nodes participate, so a label in a collapsed branch cannot take focus.
func treeSearch(ctx context.Context, tree *a11y.TreeView, labels map[string]kit.Text) h.Item {
	var list h.ElRef
	return h.Group(h.Ref(&list), h.OnKeyDown(func(e h.Event) {
		if e.IsComposing() || e.AltKey() || e.CtrlKey() || e.MetaKey() || e.Key() == " " || utf8.RuneCountInString(e.Key()) != 1 {
			return
		}
		key := strings.ToLower(e.Key())
		nodes := list.FindAll("[role=treeitem]")
		start := 0
		for i, el := range nodes {
			if el.Data("node") == tree.FocusedIDSignal().Peek() {
				start = i + 1
				break
			}
		}
		for i := range nodes {
			el := nodes[(start+i)%len(nodes)]
			id := el.Data("node")
			if strings.HasPrefix(strings.ToLower(labels[id].Resolve(ctx)), key) {
				e.PreventDefault()
				tree.FocusedIDSignal().Set(id)
				el.Focus()
				break
			}
		}
	}))
}

// inTreeOrder lists the picked IDs in the order the nodes are drawn.
func inTreeOrder(nodes []TreeItem, picked map[string]bool) []string {
	out := make([]string, 0, len(picked))
	for _, n := range nodes {
		if picked[n.ID] {
			out = append(out, n.ID)
		}
		out = append(out, inTreeOrder(n.Children, picked)...)
	}
	return out
}

func treeExpandedOrder(nodes []TreeItem, tree *a11y.TreeView) []string {
	picked := make(map[string]bool)
	var walk func([]TreeItem)
	walk = func(items []TreeItem) {
		for _, item := range items {
			if tree.IsExpanded(rx.Untracked(), item.ID) {
				picked[item.ID] = true
			}
			walk(item.Children)
		}
	}
	walk(nodes)
	return inTreeOrder(nodes, picked)
}

func treeSelectedOrder(nodes []TreeItem, tree *a11y.TreeView) []string {
	picked := make(map[string]bool)
	var walk func([]TreeItem)
	walk = func(items []TreeItem) {
		for _, item := range items {
			if tree.IsSelected(rx.Untracked(), item.ID) {
				picked[item.ID] = true
			}
			walk(item.Children)
		}
	}
	walk(nodes)
	return inTreeOrder(nodes, picked)
}

func treeIDsInOrder(nodes []TreeItem, ids []string, branchesOnly bool) []string {
	want := make(map[string]bool, len(ids))
	for _, id := range ids {
		want[id] = true
	}
	var walk func([]TreeItem) []string
	walk = func(items []TreeItem) []string {
		out := make([]string, 0, len(want))
		for _, item := range items {
			if want[item.ID] && (!branchesOnly || len(item.Children) > 0) && (branchesOnly || !item.Disabled && !item.linked()) {
				out = append(out, item.ID)
			}
			out = append(out, walk(item.Children)...)
		}
		return out
	}
	return walk(nodes)
}

func syncTreeIDs(nodes []TreeItem, tree *a11y.TreeView, expanded, selected []string, multi bool) {
	wantExpanded, wantSelected := make(map[string]bool, len(expanded)), make(map[string]bool, len(selected))
	for _, id := range expanded {
		wantExpanded[id] = true
	}
	for _, id := range selected {
		wantSelected[id] = true
	}
	var visit func([]TreeItem)
	visit = func(items []TreeItem) {
		for _, item := range items {
			if len(item.Children) > 0 && tree.IsExpanded(rx.Untracked(), item.ID) != wantExpanded[item.ID] {
				tree.Toggle(item.ID)
			}
			visit(item.Children)
		}
	}
	visit(nodes)
	for _, id := range treeSelectedOrder(nodes, tree) {
		if !wantSelected[id] {
			tree.Select(id)
		}
	}
	for _, id := range inTreeOrder(nodes, wantSelected) {
		if !tree.IsSelected(rx.Untracked(), id) {
			tree.Select(id)
			if !multi {
				break
			}
		}
	}
	if focused := tree.FocusedIDSignal().Peek(); focused != "" && !treeVisible(nodes, tree, focused) {
		if parent := treeVisibleParent(nodes, tree, focused); parent != "" {
			tree.FocusedIDSignal().Set(parent)
		}
	}
}

func treeVisible(nodes []TreeItem, tree *a11y.TreeView, target string) bool {
	var walk func([]TreeItem) bool
	walk = func(items []TreeItem) bool {
		for _, item := range items {
			if item.ID == target {
				return true
			}
			if tree.IsExpanded(rx.Untracked(), item.ID) && walk(item.Children) {
				return true
			}
		}
		return false
	}
	return walk(nodes)
}

func treeVisibleParent(nodes []TreeItem, tree *a11y.TreeView, target string) string {
	var contains func([]TreeItem, string) bool
	contains = func(items []TreeItem, id string) bool {
		for _, item := range items {
			if item.ID == id || contains(item.Children, id) {
				return true
			}
		}
		return false
	}
	var walk func([]TreeItem) (string, bool)
	walk = func(items []TreeItem) (string, bool) {
		for _, item := range items {
			if item.ID == target {
				return "", true
			}
			if !tree.IsExpanded(rx.Untracked(), item.ID) && contains(item.Children, target) {
				return item.ID, true
			}
			if tree.IsExpanded(rx.Untracked(), item.ID) {
				if found, ok := walk(item.Children); ok {
					return found, true
				}
			}
		}
		return "", false
	}
	parent, _ := walk(nodes)
	return parent
}
