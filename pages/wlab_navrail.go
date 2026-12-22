package pages

import (
	"context"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// railPage is a page that a person made in the demo of NavRailOpts.GroupsFn.
type railPage struct {
	id      int
	renamed bool
}

// railPages are the pages a person made, as a rail that follows data shows them.
type railPages struct {
	list *rx.Signal[[]railPage]
	made int
}

func newRailPages() *railPages {
	return &railPages{list: rx.NewEqual([]railPage{{id: 1}, {id: 2}}, slices.Equal[[]railPage]), made: 2}
}

// groups puts the pages in a group of their own after the fixed ones.
func (p *railPages) groups(t *rx.Track, fixed []widgets.NavGroup) []widgets.NavGroup {
	own := widgets.NavGroup{ID: "own", Label: kit.Msg("w.rail.own")}
	for _, page := range p.list.Get(t) {
		key := "w.rail.page"
		if page.renamed {
			key = "w.rail.renamed"
		}
		own.Items = append(own.Items, widgets.NavItem{ID: "page-" + strconv.Itoa(page.id), Label: kit.Msg(key, i18n.Int("n", page.id)), Icon: "\u25c7"})
	}
	return append(slices.Clone(fixed), own)
}

var railPagesStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-wrap: wrap; gap: var(--fw-space-xs); min-width: 0"))
}}

// buttons change the pages while the rail is on screen.
func (p *railPages) buttons(ctx context.Context) h.Node {
	button := func(id, label string, change func([]railPage) []railPage) h.Node {
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "demo-rail-" + id, Size: kit.SizeSm}, Variant: kit.Secondary, Label: kit.Msg(label),
			OnClick: func() { p.list.Set(change(slices.Clone(p.list.Peek()))) }})
	}
	return h.Div(railPagesStyle.Sheet(),
		button("add", "w.rail.add", func(list []railPage) []railPage {
			p.made++
			return append(list, railPage{id: p.made})
		}),
		button("rename", "w.rail.rename", func(list []railPage) []railPage {
			if len(list) > 0 {
				list[0].renamed = !list[0].renamed
			}
			return list
		}),
		button("reverse", "w.rail.reverse", func(list []railPage) []railPage {
			slices.Reverse(list)
			return list
		}),
		button("remove", "w.rail.remove", func(list []railPage) []railPage {
			return list[:max(0, len(list)-1)]
		}))
}
