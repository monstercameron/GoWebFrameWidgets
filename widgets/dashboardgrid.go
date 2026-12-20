package widgets

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// DashboardTile is a stable dashboard panel and its persisted grid placement.
// Row and Column are one-based; spans and constraints are positive cell counts.
type DashboardTile struct {
	ID                  string
	Row, Column         int
	RowSpan, ColumnSpan int
	MinRows, MinColumns int
	MaxRows, MaxColumns int
	Label               kit.Text
	Header              func(context.Context) h.Node
	Actions             []Action
	Body                func(context.Context) h.Node
	Handle              func(context.Context) h.Node
}

// DashboardGridOpts configures an editable, responsive dashboard. A caller
// can persist OnLayoutChange snapshots and restore them as Tiles on the next load.
type DashboardGridOpts struct {
	kit.Common
	Tiles          []DashboardTile
	Columns        int
	NarrowColumns  int
	Gap            Gap
	ReadOnly       bool
	Label          kit.Text
	OnAction       func(string)
	OnLayoutChange func([]DashboardTile)
	Ref            *DashboardGridRef
}

// DashboardGridRef exposes the pending proposal and its commit/cancel actions.
type DashboardGridRef struct{ grid *dashboardGrid }

// Layout returns a copy of the currently proposed layout (or committed layout).
func (r *DashboardGridRef) Layout() []DashboardTile {
	if r == nil || r.grid == nil {
		return nil
	}
	return cloneDashboardTiles(r.grid.pending.Peek())
}

// Move proposes moving a tile by whole cells. A conflicting tile is shifted
// forward in reading order; invalid IDs and constrained moves return false.
func (r *DashboardGridRef) Move(id string, rowDelta, columnDelta int) bool {
	if r == nil || r.grid == nil || r.grid.ReadOnly {
		return false
	}
	return r.grid.propose(id, func(tile *DashboardTile) { tile.Row += rowDelta; tile.Column += columnDelta })
}

// Resize proposes a tile size change, clamped to the tile's min/max constraints.
func (r *DashboardGridRef) Resize(id string, rowsDelta, columnsDelta int) bool {
	if r == nil || r.grid == nil || r.grid.ReadOnly {
		return false
	}
	return r.grid.propose(id, func(tile *DashboardTile) {
		tile.RowSpan = clampSpan(tile.RowSpan+rowsDelta, tile.MinRows, tile.MaxRows)
		tile.ColumnSpan = clampSpan(tile.ColumnSpan+columnsDelta, tile.MinColumns, tile.MaxColumns)
	})
}

// Commit accepts the current proposal and notifies the persistence callback.
func (r *DashboardGridRef) Commit() bool {
	if r == nil || r.grid == nil || !r.grid.dirty.Peek() {
		return false
	}
	g := r.grid
	g.committed.Set(cloneDashboardTiles(g.pending.Peek()))
	g.dirty.Set(false)
	g.announcement.Set(dashboardPositionAnnouncement(g.ctx, g.pending.Peek()))
	if g.OnLayoutChange != nil {
		g.OnLayoutChange(cloneDashboardTiles(g.pending.Peek()))
	}
	return true
}

// Cancel discards pending edits and restores the last committed tile layout.
func (r *DashboardGridRef) Cancel() bool {
	if r == nil || r.grid == nil || !r.grid.dirty.Peek() {
		return false
	}
	g := r.grid
	g.pending.Set(cloneDashboardTiles(g.committed.Peek()))
	g.dirty.Set(false)
	return true
}

type dashboardGrid struct {
	DashboardGridOpts
	ctx                context.Context
	id                 string
	committed, pending *rx.Signal[[]DashboardTile]
	dirty              *rx.Signal[bool]
	selected           *rx.Signal[string]
	announcement       *rx.Signal[string]
}

var dashboardGridStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; grid-template-columns: repeat(var(--w-dg-cols), minmax(0, 1fr)); gap: var(--w-dg-gap, var(--fw-space-md)); min-width: 0; width: 100%; align-items: start"),
		css.AttrSel(`[data-gap="none"]`, css.Decls("--w-dg-gap: 0")), css.AttrSel(`[data-gap="xs"]`, css.Decls("--w-dg-gap: var(--fw-space-xs)")),
		css.AttrSel(`[data-gap="sm"]`, css.Decls("--w-dg-gap: var(--fw-space-sm)")), css.AttrSel(`[data-gap="lg"]`, css.Decls("--w-dg-gap: var(--fw-space-lg)")), css.AttrSel(`[data-gap="xl"]`, css.Decls("--w-dg-gap: var(--fw-space-xl)")),
		css.Media(ds.BelowMD, css.Decls("grid-template-columns: repeat(var(--w-dg-narrow), minmax(0, 1fr))")))
}}

var dashboardTileStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: relative; min-width: 0; min-height: var(--fw-touch-target); grid-row: var(--w-dg-row) / span var(--w-dg-rspan); grid-column: var(--w-dg-col) / span var(--w-dg-cspan); overflow-wrap: anywhere; border: var(--fw-line-default); border-radius: var(--fw-radius-md); background: var(--fw-surface); color: var(--fw-fg)"), motion(css.Transition("var(--fw-transition-fill)")),
		css.AttrSel(`[data-selected="true"]`, css.Decls("outline: var(--fw-line-focus); outline-offset: var(--fw-focus-offset)")),
		css.Media(ds.BelowMD, css.Decls("grid-row: auto; grid-column: auto")))
}}

var dashboardTileHead = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: var(--fw-space-xs); padding: var(--fw-space-sm); border-block-end: var(--fw-line-subtle); min-width: 0"))
}}

var dashboardTileBody = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("min-width: 0; padding: var(--fw-space-sm)"))
}}

// DashboardGrid renders stable keyed tiles in responsive columns. Edit handles
// are usable by pointer, touch and keyboard; arrows move and Shift+arrows resize.
func DashboardGrid(ctx context.Context, o DashboardGridOpts) h.Node {
	if o.Columns < 1 {
		o.Columns = 4
	}
	if o.NarrowColumns < 1 {
		o.NarrowColumns = 1
	}
	if o.Label.Zero() {
		o.Label = kit.Msg("wg.dashboard.label")
	}
	seen := make(map[string]int, len(o.Tiles))
	for i := range o.Tiles {
		normalizeDashboardTile(&o.Tiles[i], i)
		seen[o.Tiles[i].ID]++
		if seen[o.Tiles[i].ID] > 1 {
			o.Tiles[i].ID += "-" + strconv.Itoa(seen[o.Tiles[i].ID])
		}
		o.Tiles[i].ColumnSpan = min(o.Tiles[i].ColumnSpan, o.Columns)
		o.Tiles[i].Column = min(o.Tiles[i].Column, max(1, o.Columns-o.Tiles[i].ColumnSpan+1))
	}
	for i := range o.Tiles {
		resolveDashboardCollisions(o.Tiles, i, o.Columns)
	}
	g := &dashboardGrid{DashboardGridOpts: o, ctx: ctx, id: o.ElementID(ctx, "dashboard-grid"), committed: rx.NewEqual(cloneDashboardTiles(o.Tiles), dashboardTilesEqual), pending: rx.NewEqual(cloneDashboardTiles(o.Tiles), dashboardTilesEqual), dirty: rx.New(false), selected: rx.New(""), announcement: rx.New("")}
	if o.Ref != nil {
		o.Ref.grid = g
	}
	if o.Ref == nil {
		g.Ref = &DashboardGridRef{grid: g}
	}
	items := append(box(ctx, o.Common, g.id, dashboardGridStyle.Sheet()), h.Role("region"), o.Label.Attr(ctx, "aria-label"), h.Attr("data-columns", strconv.Itoa(o.Columns)), h.Attr("data-narrow-columns", strconv.Itoa(o.NarrowColumns)), h.Attr("data-gap", string(o.Gap)), h.Attr("aria-live", "off"), dashboardIntVar("--w-dg-cols", func(*rx.Track) int { return o.Columns }), dashboardIntVar("--w-dg-narrow", func(*rx.Track) int { return o.NarrowColumns }))
	for _, tile := range o.Tiles {
		if tile.Body == nil {
			continue
		}
		items = append(items, g.tile(ctx, tile.ID))
	}
	items = append(items, h.P(h.Role("status"), h.Attr("aria-live", "polite"), h.Text(func(t *rx.Track) string { return g.announcement.Get(t) })))
	items = append(items, h.If(func(t *rx.Track) bool { return g.dirty.Get(t) }, func(ctx context.Context) h.Node {
		return h.Div(h.Role("status"), h.Attr("aria-live", "polite"), kit.Msg("wg.dashboard.pending").Node(ctx),
			kit.Button(ctx, kit.ButtonOpts{Label: kit.Msg("wg.dashboard.save"), Variant: kit.Primary, OnClick: func() { g.Ref.Commit() }}),
			kit.Button(ctx, kit.ButtonOpts{Label: kit.Msg("wg.dashboard.cancel"), Variant: kit.Secondary, OnClick: func() { g.Ref.Cancel() }}))
	}))
	if o.Ref == nil {
		g.Ref = &DashboardGridRef{grid: g}
	} else {
		g.Ref.grid = g
	}
	return o.Themed(h.Div(items...), true)
}

func (g *dashboardGrid) tile(ctx context.Context, id string) h.Node {
	tile, ok := dashboardTileByID(g.pending.Peek(), id)
	if !ok {
		return h.Fragment()
	}
	items := []h.Item{dashboardTileStyle.Sheet(), h.ID(g.id + "-tile-" + id), h.Attr("data-tile-id", id), h.Attr("data-read-only", strconv.FormatBool(g.ReadOnly)),
		h.BindAttr("data-selected", func(t *rx.Track) string { return strconv.FormatBool(g.selected.Get(t) == id) }),
		dashboardIntVar("--w-dg-row", func(t *rx.Track) int { x, _ := dashboardTileByID(g.pending.Get(t), id); return max(1, x.Row) }),
		dashboardIntVar("--w-dg-col", func(t *rx.Track) int { x, _ := dashboardTileByID(g.pending.Get(t), id); return max(1, x.Column) }),
		dashboardIntVar("--w-dg-rspan", func(t *rx.Track) int { x, _ := dashboardTileByID(g.pending.Get(t), id); return max(1, x.RowSpan) }),
		dashboardIntVar("--w-dg-cspan", func(t *rx.Track) int { x, _ := dashboardTileByID(g.pending.Get(t), id); return max(1, x.ColumnSpan) })}
	if tile.Header != nil || !tile.Label.Zero() || len(tile.Actions) > 0 || tile.Handle != nil || !g.ReadOnly {
		head := []h.Item{dashboardTileHead.Sheet()}
		if tile.Header != nil {
			head = append(head, tile.Header(ctx))
		} else if !tile.Label.Zero() {
			head = append(head, h.Strong(tile.Label.Node(ctx)))
		}
		if len(tile.Actions) > 0 {
			head = append(head, h.Div(append([]h.Item{rowWrap.Sheet()}, actions(ctx, tile.Actions, g.Common, nil, g.OnAction)...)...))
		}
		if tile.Handle != nil {
			head = append(head, tile.Handle(ctx))
		}
		if !g.ReadOnly {
			head = append(head, g.handle(ctx, id))
		}
		items = append(items, h.Div(head...))
	}
	items = append(items, h.Div(dashboardTileBody.Sheet(), tile.Body(ctx)))
	items = append(items, h.If(func(t *rx.Track) bool { return !g.ReadOnly && g.selected.Get(t) == id }, func(ctx context.Context) h.Node { return g.tileControls(ctx, id) }))
	return h.Section(items...)
}

func (g *dashboardGrid) tileControls(ctx context.Context, id string) h.Node {
	makeButton := func(label, key string, run func()) h.Item {
		return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm, AriaLabel: kit.Lit(label), Attrs: []h.Item{h.Attr("data-dashboard-command", key)}}, Label: kit.Lit(label), Variant: kit.Outline, OnClick: run})
	}
	return h.Div(dashboardTileHead.Sheet(), h.Attr("role", "group"), kit.Msg("wg.dashboard.controls").Attr(ctx, "aria-label"),
		makeButton(kit.Msg("wg.dashboard.move.up").Resolve(ctx), "move-up", func() { g.Ref.Move(id, -1, 0) }), makeButton(kit.Msg("wg.dashboard.move.left").Resolve(ctx), "move-left", func() { g.Ref.Move(id, 0, -1) }),
		makeButton(kit.Msg("wg.dashboard.move.right").Resolve(ctx), "move-right", func() { g.Ref.Move(id, 0, 1) }), makeButton(kit.Msg("wg.dashboard.move.down").Resolve(ctx), "move-down", func() { g.Ref.Move(id, 1, 0) }),
		makeButton(kit.Msg("wg.dashboard.resize.taller").Resolve(ctx), "resize-taller", func() { g.Ref.Resize(id, 1, 0) }), makeButton(kit.Msg("wg.dashboard.resize.shorter").Resolve(ctx), "resize-shorter", func() { g.Ref.Resize(id, -1, 0) }),
		makeButton(kit.Msg("wg.dashboard.resize.wider").Resolve(ctx), "resize-wider", func() { g.Ref.Resize(id, 0, 1) }), makeButton(kit.Msg("wg.dashboard.resize.narrower").Resolve(ctx), "resize-narrower", func() { g.Ref.Resize(id, 0, -1) }))
}

func (g *dashboardGrid) handle(ctx context.Context, id string) h.Node {
	name := id
	if tile, ok := dashboardTileByID(g.pending.Peek(), id); ok && !tile.Label.Zero() {
		name = tile.Label.Resolve(ctx)
	}
	label := kit.Msg("wg.dashboard.editTile", i18n.Arg{Key: "tile", Value: name})
	return kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm, AriaLabel: label, Attrs: []h.Item{h.OnKeyDown(func(e h.Event) {
		if g.ReadOnly {
			return
		}
		key := e.Key()
		dr, dc := 0, 0
		switch key {
		case "ArrowUp":
			dr = -1
		case "ArrowDown":
			dr = 1
		case "ArrowLeft":
			dc = -1
		case "ArrowRight":
			dc = 1
		case "Escape":
			e.PreventDefault()
			g.Ref.Cancel()
			return
		case "Enter":
			e.PreventDefault()
			g.Ref.Commit()
			return
		default:
			return
		}
		e.PreventDefault()
		if rtl(ctx) {
			dc = -dc
		}
		if e.ShiftKey() {
			if dr != 0 {
				g.Ref.Resize(id, dr, 0)
			} else {
				g.Ref.Resize(id, 0, dc)
			}
		} else {
			g.Ref.Move(id, dr, dc)
		}
	})}}, Label: kit.Msg("wg.dashboard.edit"), Variant: kit.Outline,
		OnClick: func() { g.selected.Set(id) }})
}

func (g *dashboardGrid) propose(id string, edit func(*DashboardTile)) bool {
	base := cloneDashboardTiles(g.pending.Peek())
	index := -1
	for i := range base {
		if base[i].ID == id {
			index = i
			break
		}
	}
	if index < 0 {
		return false
	}
	edit(&base[index])
	t := &base[index]
	t.Row = max(1, t.Row)
	t.Column = max(1, t.Column)
	if t.ColumnSpan < max(1, t.MinColumns) || t.RowSpan < max(1, t.MinRows) || t.ColumnSpan > positiveMax(t.MaxColumns) || t.RowSpan > positiveMax(t.MaxRows) {
		return false
	}
	if t.Column+t.ColumnSpan-1 > g.Columns {
		t.ColumnSpan = min(t.ColumnSpan, g.Columns)
		t.Column = max(1, g.Columns-t.ColumnSpan+1)
	}
	resolveDashboardCollisions(base, index, g.Columns)
	if dashboardHasOverlap(base) {
		return false
	}
	g.pending.Set(base)
	g.dirty.Set(true)
	g.selected.Set(id)
	return true
}

func normalizeDashboardTile(t *DashboardTile, i int) {
	if t.ID == "" {
		t.ID = "tile-" + strconv.Itoa(i+1)
	}
	t.Row = max(1, t.Row)
	t.Column = max(1, t.Column)
	t.RowSpan = max(1, t.RowSpan)
	t.ColumnSpan = max(1, t.ColumnSpan)
	t.MinRows = max(1, t.MinRows)
	t.MinColumns = max(1, t.MinColumns)
	if t.MaxRows <= 0 {
		t.MaxRows = 1 << 20
	}
	if t.MaxColumns <= 0 {
		t.MaxColumns = 1 << 20
	}
	t.RowSpan = clampSpan(t.RowSpan, t.MinRows, t.MaxRows)
	t.ColumnSpan = clampSpan(t.ColumnSpan, t.MinColumns, t.MaxColumns)
}
func clampSpan(v, minV, maxV int) int {
	if minV < 1 {
		minV = 1
	}
	if maxV < 1 {
		maxV = 1 << 20
	}
	return min(max(v, minV), maxV)
}
func positiveMax(v int) int {
	if v <= 0 {
		return 1 << 20
	}
	return v
}
func dashboardIntVar(name string, get func(*rx.Track) int) h.Item {
	return css.BindProp(name, func(t *rx.Track) string { return strconv.Itoa(get(t)) })
}

func dashboardTilesEqual(a, b []DashboardTile) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Row != b[i].Row || a[i].Column != b[i].Column || a[i].RowSpan != b[i].RowSpan || a[i].ColumnSpan != b[i].ColumnSpan {
			return false
		}
	}
	return true
}

func cloneDashboardTiles(in []DashboardTile) []DashboardTile {
	return append([]DashboardTile(nil), in...)
}
func dashboardTileByID(tiles []DashboardTile, id string) (DashboardTile, bool) {
	for _, t := range tiles {
		if t.ID == id {
			return t, true
		}
	}
	return DashboardTile{}, false
}
func dashboardOverlap(a, b DashboardTile) bool {
	return a.Column < b.Column+b.ColumnSpan && b.Column < a.Column+a.ColumnSpan && a.Row < b.Row+b.RowSpan && b.Row < a.Row+a.RowSpan
}
func dashboardHasOverlap(tiles []DashboardTile) bool {
	for i := range tiles {
		for j := i + 1; j < len(tiles); j++ {
			if dashboardOverlap(tiles[i], tiles[j]) {
				return true
			}
		}
	}
	return false
}
func resolveDashboardCollisions(tiles []DashboardTile, moving, columns int) {
	if columns < 1 {
		columns = 1
	}
	for pass := 0; pass < len(tiles)*2; pass++ {
		changed := false
		for i := range tiles {
			if i == moving {
				continue
			}
			if dashboardOverlap(tiles[moving], tiles[i]) {
				tiles[i].Column = 1
				tiles[i].Row = max(tiles[i].Row, tiles[moving].Row+tiles[moving].RowSpan)
				changed = true
			}
			for j := range tiles {
				if j == i || j == moving {
					continue
				}
				if dashboardOverlap(tiles[i], tiles[j]) {
					tiles[i].Column = 1
					tiles[i].Row = max(tiles[i].Row, tiles[j].Row+tiles[j].RowSpan)
					changed = true
				}
			}
		}
		if !changed {
			return
		}
	}
}

// DashboardLayoutKey serializes positions for persistence without content or callbacks.
func DashboardLayoutKey(tiles []DashboardTile) string {
	var b strings.Builder
	for i, t := range tiles {
		if i > 0 {
			b.WriteByte(';')
		}
		b.WriteString(t.ID)
		b.WriteByte(':')
		b.WriteString(strconv.Itoa(t.Row))
		b.WriteByte(',')
		b.WriteString(strconv.Itoa(t.Column))
		b.WriteByte(',')
		b.WriteString(strconv.Itoa(t.RowSpan))
		b.WriteByte(',')
		b.WriteString(strconv.Itoa(t.ColumnSpan))
	}
	return b.String()
}

func dashboardPositionAnnouncement(ctx context.Context, tiles []DashboardTile) string {
	if len(tiles) == 0 {
		return kit.Msg("wg.dashboard.saved", i18n.Arg{Key: "positions", Value: ""}).Resolve(ctx)
	}
	positions := make([]string, 0, len(tiles))
	for _, tile := range tiles {
		name := tile.ID
		if !tile.Label.Zero() {
			name = tile.Label.Resolve(ctx)
		}
		positions = append(positions, kit.Msg("wg.dashboard.position", i18n.Arg{Key: "name", Value: name}, i18n.Arg{Key: "row", Value: strconv.Itoa(tile.Row)}, i18n.Arg{Key: "column", Value: strconv.Itoa(tile.Column)}).Resolve(ctx))
	}
	return kit.Msg("wg.dashboard.saved", i18n.Arg{Key: "positions", Value: strings.Join(positions, "; ")}).Resolve(ctx)
}
