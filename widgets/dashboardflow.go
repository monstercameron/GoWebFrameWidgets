package widgets

import (
	"context"
	"maps"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// DashboardSpan is how much of a row a DashboardFlow tile takes. The zero value
// is the whole row. Below the large breakpoint a quarter is as wide as a half,
// and on phones every tile takes the whole row.
type DashboardSpan string

// The dashboard spans.
const (
	// DashboardFull takes the whole row. It is the zero value.
	DashboardFull DashboardSpan = ""
	// DashboardHalf takes half of a row.
	DashboardHalf DashboardSpan = "half"
	// DashboardQuarter takes a quarter of a row.
	DashboardQuarter DashboardSpan = "quarter"
)

// DashboardFlowTile places one tile. Its ID keys the tile: the same ID keeps its
// content, state and keyboard focus when the tile moves, changes its Span, or
// the tiles around it come and go.
type DashboardFlowTile struct {
	ID   string
	Span DashboardSpan
}

// DashboardFlowOpts parameterises DashboardFlow.
type DashboardFlowOpts struct {
	kit.Common
	// Label names the dashboard region; "Dashboard" when unset.
	Label kit.Text
	// Tiles lists the tiles in reading order. The order here is the order on the
	// page, on a phone, and for the keyboard and screen readers.
	Tiles rx.Getter[[]DashboardFlowTile]
	// Tile describes the tile with the given ID. It runs once for each ID, not when
	// the tile moves or changes its Span. Give it a Title: that is the tile's
	// heading and its name.
	Tile func(ctx context.Context, id string) PanelOpts
	// Fill makes the last tile of each row take the room that is left in it,
	// including the last row, so that no row ends in a gap.
	Fill bool
}

// dashboardFlowColumns is the number of columns the spans divide: a quarter is
// one, a half two and a full row four.
const dashboardFlowColumns = 4

var (
	dashboardFlowStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: var(--fw-space-md); min-width: 0; width: 100%"),
			css.Media(ds.BelowMD, css.Decls("grid-template-columns: minmax(0, 1fr)")))
	}}
	// dashboardFlowTileStyle reads the columns a tile takes from two properties,
	// so a change of Span or order sets a property and redraws nothing. Below the
	// large breakpoint a quarter is a half, which is why there are two.
	dashboardFlowTileStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("grid-column: span var(--w-df-wide, 4)"),
			css.Media(ds.BelowLG, css.Decls("grid-column: span var(--w-df-mid, 4)")),
			css.Media(ds.BelowMD, css.Decls("grid-column: auto")))
	}}
)

// DashboardFlow lays Panel tiles out in a grid in document order: each tile has
// an order and a width, nothing else, so the reading order, the tab order, the
// phone layout and the wide layout all agree. Tiles are keyed by ID, so moving,
// hiding or adding one leaves the others as they are, and a tile that holds the
// keyboard focus keeps it when it moves.
func DashboardFlow(ctx context.Context, o DashboardFlowOpts) h.Node {
	if ds.Dev {
		warn("DashboardFlow", o.Common, o.problems())
	}
	if o.Tiles == nil || o.Tile == nil {
		return h.Fragment()
	}
	id := o.ElementID(ctx, "dashboard-flow")
	tiles := rx.NewMemoEqual(ctx, slices.Equal[[]DashboardFlowTile], func(t *rx.Track) []DashboardFlowTile { return distinctTiles(o.Tiles(t)) })
	spans := rx.NewMemoEqual(ctx, func(a, b map[string]dashboardFlowSpans) bool { return maps.Equal(a, b) }, func(t *rx.Track) map[string]dashboardFlowSpans {
		return dashboardFlowLayout(tiles.Get(t), o.Fill)
	})
	root := &h.ElRef{}
	keepFocus(ctx, root, tiles.Get)
	common := o.Common
	common.AriaLabel = statusLabel(ctx, o.Label, kit.Msg("wg.dashboard.label"))
	items := append(box(ctx, common, id, dashboardFlowStyle.Sheet()), h.Ref(root), h.Role("region"))
	items = append(items, h.ForSlice(tiles.Get, func(tile DashboardFlowTile) string { return tile.ID }, func(a, b DashboardFlowTile) bool { return a == b },
		func(ctx context.Context, tile rx.Read[DashboardFlowTile], _ rx.Read[int]) h.Node {
			tileID := tile.Peek().ID
			panel := o.Tile(ctx, tileID)
			if ds.Dev && panel.Title.Zero() {
				warn("DashboardFlow", o.Common, []string{"tile " + strconv.Quote(tileID) + " has no Title, so it has no heading and no name; set PanelOpts.Title"})
			}
			columns := func(pick func(dashboardFlowSpans) int) rx.Getter[string] {
				return func(t *rx.Track) string { return strconv.Itoa(pick(spans.Get(t)[tileID])) }
			}
			panel.Attrs = slices.Concat(panel.Attrs, []h.Item{dashboardFlowTileStyle.Sheet(), h.Attr("data-tile-id", tileID),
				h.BindAttr("data-span", func(t *rx.Track) string { return string(tile.Get(t).Span) }),
				css.BindProp("--w-df-wide", columns(func(s dashboardFlowSpans) int { return s.wide })),
				css.BindProp("--w-df-mid", columns(func(s dashboardFlowSpans) int { return s.mid }))})
			return Panel(ctx, panel)
		}))
	return o.Themed(h.Div(items...), true)
}

// keepFocus gives the focus back to the element in root that had it when the
// order of the list in root changes.
// A browser drops the focus of a node that is moved in the document, so the
// element is noted as the list changes, before the nodes move, and focused again
// once they have.
func keepFocus[T any](ctx context.Context, root *h.ElRef, order rx.Getter[T]) {
	rx.WatchSync(ctx, func(t *rx.Track) {
		order(t)
		if root.Find(":focus") == nil {
			return
		}
		held := focusNow()
		rx.AfterCommit(ctx, held.takeBack)
	})
}

// distinctTiles drops a tile without an ID and a later tile with an ID that is
// already used: the first one keeps it.
func distinctTiles(in []DashboardFlowTile) []DashboardFlowTile {
	out := make([]DashboardFlowTile, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, tile := range in {
		if tile.ID != "" && !seen[tile.ID] {
			seen[tile.ID] = true
			out = append(out, tile)
		}
	}
	return out
}

// dashboardFlowSpans is the number of columns a tile takes on a wide screen and
// between the medium and large breakpoints.
type dashboardFlowSpans struct{ wide, mid int }

// dashboardFlowLayout works out the columns of every tile. Tiles fill a row from
// the start, and one that does not fit starts the next row, which is how the
// browser places them. With fill, the last tile of each row, the last row
// included, also takes what is left of its row. Each layout is packed on its own:
// quarters are halves below the large breakpoint, so the rows differ.
func dashboardFlowLayout(tiles []DashboardFlowTile, fill bool) map[string]dashboardFlowSpans {
	wide, mid := dashboardFlowPack(tiles, fill, 1), dashboardFlowPack(tiles, fill, 2)
	out := make(map[string]dashboardFlowSpans, len(tiles))
	for i, tile := range tiles {
		out[tile.ID] = dashboardFlowSpans{wide[i], mid[i]}
	}
	return out
}

// dashboardFlowPack returns the columns of each tile when a quarter takes the
// given number of columns.
func dashboardFlowPack(tiles []DashboardFlowTile, fill bool, quarter int) []int {
	out := make([]int, len(tiles))
	used, last := 0, -1
	for i, tile := range tiles {
		width := dashboardFlowColumns
		switch tile.Span {
		case DashboardHalf:
			width = dashboardFlowColumns / 2
		case DashboardQuarter:
			width = quarter
		}
		if used+width > dashboardFlowColumns {
			if fill && last >= 0 {
				out[last] += dashboardFlowColumns - used
			}
			used = 0
		}
		out[i] = width
		used += width
		last = i
	}
	if fill && last >= 0 {
		out[last] += dashboardFlowColumns - used
	}
	return out
}
