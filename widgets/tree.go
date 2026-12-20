package widgets

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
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
		return sized("display: flex; align-items: center; gap: var(--fw-space-xs); min-height: var(--c-icon); min-width: 0; padding: 0 var(--fw-space-xs); border-radius: var(--fw-radius-sm); cursor: pointer; overflow-wrap: break-word; transition: var(--fw-transition-fill)",
			ds.Hover("background: var(--fw-subtle-hover)"), ds.FocusRing, css.FocusVisible(ds.Decl("outline-offset: calc(-1 * var(--fw-focus-width))")...),
			ds.Attr(`[aria-selected="true"]`, "background: var(--fw-fg); color: var(--fw-bg)"),
			ds.Attr(`[aria-disabled="true"]`, disabledLook), ds.Touch())
	}}
	treeMark = ds.Lazy{Build: func() css.Sheet { return ds.SX("flex: none; width: var(--fw-text-lg); text-align: center") }}
)

// Tree shows a hierarchy that opens and closes, with the arrow keys and
// type-ahead of a file browser.
func Tree(ctx context.Context, o TreeOpts) h.Node {
	o.ID = o.ElementID(ctx, "tree")
	return perLocale(ctx, func(ctx context.Context) h.Node { return tree(ctx, o) })
}

func tree(ctx context.Context, o TreeOpts) h.Node {
	if ds.Dev {
		warn("Tree", o.Common, o.problems())
	}
	id := o.ElementID(ctx, "tree")
	disabled := o.IsDisabled(rx.Untracked())
	var model func(nodes []TreeItem) []a11y.TreeNode
	model = func(nodes []TreeItem) []a11y.TreeNode {
		out := make([]a11y.TreeNode, len(nodes))
		for i, n := range nodes {
			out[i] = a11y.TreeNode{ID: n.ID, Label: n.Label.Resolve(ctx), Disabled: n.Disabled || disabled, Children: model(n.Children)}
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
	tree := a11y.NewTreeView(ctx, a11y.TreeOptions{Nodes: model(o.Nodes), Label: name.Resolve(ctx), MultiSelect: o.Multi,
		InitialExpanded: o.Expanded, InitialSelected: o.Selected, OnSelect: onSelect, OnToggle: o.OnToggle})
	closed := "\u25b8"
	if rtl(ctx) {
		closed = "\u25c2"
	}
	guides := "false"
	if o.Guides {
		guides = "true"
	}
	var rows func(nodes []TreeItem) []h.Item
	rows = func(nodes []TreeItem) []h.Item {
		out := make([]h.Item, 0, len(nodes))
		for _, n := range nodes {
			n := n
			open := func(t *rx.Track) bool { return tree.IsExpanded(t, n.ID) }
			mark := h.Span(treeMark.Sheet(), h.Aria("hidden", "true"), h.Text(func(t *rx.Track) string {
				switch {
				case len(n.Children) == 0:
					return ""
				case open(t):
					return "\u25be"
				}
				return closed
			}))
			row := []h.Item{treeRow.Sheet(), o.SizeAttr(), tree.Item(n.ID), mark}
			if n.Icon != "" {
				row = append(row, glyph(n.Icon))
			}
			li := []h.Item{h.Role("none"), h.Div(append(row, h.Span(grow.Sheet(), n.Label.Node(ctx)))...)}
			if len(n.Children) > 0 {
				li = append(li, anim.If(open, anim.Collapse(anim.WithDistance(int(ds.Pixels("--fw-motion-collapse-sm")))), func(context.Context) h.Node {
					return h.Ul(append([]h.Item{treeGroup.Sheet(), h.Role("group"), h.Attr("data-guides", guides)}, rows(n.Children)...)...)
				}))
			}
			out = append(out, h.Li(li...))
		}
		return out
	}
	list := []h.Item{treeList.Sheet(), tree.Tree(), name.Attr(ctx, "aria-label")}
	items := box(ctx, o.Common, id, root.Sheet())
	items = append(items, hint(ctx, o.Common, id), h.Ul(append(list, rows(o.Nodes)...)...))
	return o.Themed(h.Div(items...), true)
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
