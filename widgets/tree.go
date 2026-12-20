package widgets

import (
	"context"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// TreeItem is a node of a Tree.
type TreeItem struct {
	ID       string
	Label    kit.Text
	Icon     string
	Disabled bool
	Children []TreeItem
}

// TreeOpts parameterises Tree.
type TreeOpts struct {
	kit.Common
	Label    kit.Text
	Nodes    []TreeItem
	Expanded []string           // node IDs open at first
	Selected []string           // node IDs selected at first
	Multi    bool               // several nodes can be selected
	Guides   bool               // lines down each level
	OnSelect func(ids []string) // the selected node IDs, in tree order
	OnToggle func(id string, expanded bool)
}

var (
	treeList  = ds.Lazy{Build: func() css.Sheet { return ds.SX("margin: 0; padding: 0; list-style: none") }}
	treeGroup = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("margin: 0; padding: 0; padding-inline-start: var(--fw-space-lg); list-style: none",
			ds.Attr(`[data-guides="true"]`, "margin-inline-start: var(--fw-space-sm); padding-inline-start: var(--fw-space-sm); border-inline-start: var(--fw-line-subtle)"))
	}}
	treeRow = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; align-items: center; gap: var(--fw-space-xs); min-height: var(--c-icon); min-width: 0; padding: 0 var(--fw-space-xs); border-radius: var(--fw-radius-sm); cursor: pointer; overflow-wrap: break-word",
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover("background: var(--fw-subtle-hover)"), ds.FocusRing, css.FocusVisible(ds.Decl("outline-offset: calc(-1 * var(--fw-focus-width))")...),
			ds.Attr(`[aria-selected="true"]`, "background: var(--fw-fg); color: var(--fw-bg)"),
			ds.Attr(`[aria-disabled="true"]`, disabledLook), ds.Touch())
	}}
	treeMark = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("flex: none; width: var(--fw-text-lg); text-align: center; direction: ltr",
			motion(css.Transition("var(--fw-transition-transform)")),
			ds.Attr(`[data-point="right"]`, "transform: rotate(calc(-2 * var(--fw-motion-turn)))"),
			ds.Attr(`[data-point="left"]`, "transform: rotate(calc(2 * var(--fw-motion-turn)))"))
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
	var model func(nodes []TreeItem) []a11y.TreeNode
	model = func(nodes []TreeItem) []a11y.TreeNode {
		out := make([]a11y.TreeNode, len(nodes))
		for i, n := range nodes {
			labels[n.ID] = n.Label
			out[i] = a11y.TreeNode{ID: n.ID, Disabled: n.Disabled, Children: model(n.Children)}
		}
		return out
	}
	name := o.Label
	if !o.AriaLabel.Zero() {
		name = o.AriaLabel
	}
	var onSelect func(id string, selected bool)
	if o.OnSelect != nil {
		picked := map[string]bool{}
		for _, id := range o.Selected {
			picked[id] = true
		}
		onSelect = func(id string, selected bool) {
			if !o.Multi {
				clear(picked)
			}
			if selected {
				picked[id] = true
			} else {
				delete(picked, id)
			}
			o.OnSelect(inTreeOrder(o.Nodes, picked))
		}
	}
	tree := a11y.NewTreeView(ctx, a11y.TreeOptions{Nodes: model(o.Nodes), MultiSelect: o.Multi,
		InitialExpanded: o.Expanded, InitialSelected: o.Selected, OnSelect: onSelect, OnToggle: o.OnToggle})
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
					tree.FocusedIDSignal().Set(n.ID)
					tree.Toggle(n.ID)
				}))
			}
			row := []h.Item{treeRow.Sheet(), o.SizeAttr(), h.Data("node", n.ID)}
			if disabled {
				row = append(row, h.Role("treeitem"), h.ID(tree.NodeID(n.ID)), h.Aria("disabled", "true"),
					h.Aria("level", strconv.Itoa(level)), h.BindAttr("aria-selected", flag(func(t *rx.Track) bool { return tree.IsSelected(t, n.ID) })))
				if len(n.Children) != 0 {
					row = append(row, h.BindAttr("aria-expanded", flag(open)))
				}
			} else {
				row = append(row, tree.Item(n.ID))
			}
			row = append(row, h.Span(mark...))
			if n.Icon != "" {
				row = append(row, glyph(n.Icon))
			}
			li := []h.Item{h.Role("none"), h.Div(append(row, h.Span(grow.Sheet(), n.Label.Node(ctx)))...)}
			if len(n.Children) > 0 {
				li = append(li, anim.If(open, anim.Collapse(anim.WithDistance(int(ds.Pixels("--fw-motion-collapse-sm")))), func(ctx context.Context) h.Node {
					return h.Ul(append([]h.Item{treeGroup.Sheet(), h.Role("group"), h.Attr("data-guides", guides)}, rows(ctx, n.Children, level+1, disabled)...)...)
				}))
			}
			out = append(out, h.Li(li...))
		}
		return out
	}
	list := func(ctx context.Context, disabled bool) h.Node {
		attrs := []h.Item{treeList.Sheet(), tree.Tree(), name.Attr(ctx, "aria-label")}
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
