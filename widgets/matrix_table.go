package widgets

import (
	"cmp"
	"context"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// MatrixCell is one value in a MatrixRow.
type MatrixCell struct {
	Text   string // the value shown, and the text that sorting reads
	Detail string // a second, quieter line under Text
	Tone   Tone   // a status such as over a limit; it also draws a glyph, so colour is not the only signal
	Label  string // the accessible text when it differs from Text, such as "1,240 of 1,200"
	// Sort is what sorting compares when SortByValue is set on the table, such as
	// an amount in cents.
	Sort int64
}

// compare orders two cells by their text, or by Sort with the cells that hold
// nothing after the others.
func (c MatrixCell) compare(other MatrixCell, byValue bool) int {
	if !byValue {
		return compareText(c.Text, other.Text)
	}
	if empty := c == (MatrixCell{}); empty != (other == MatrixCell{}) {
		if empty {
			return 1
		}
		return -1
	}
	return cmp.Compare(c.Sort, other.Sort)
}

// MatrixRow is a stable, optionally grouped row in a MatrixTable.
type MatrixRow struct {
	ID       string
	ParentID string
	Label    kit.Text
	// Values are plain cell texts, one per period and one more for Summary. They
	// are used only when Cells is empty.
	Values []string
	// Cells takes precedence over Values. A cell that is missing for a period
	// is drawn empty, and a cell beyond the last column is not drawn.
	Cells []MatrixCell
	Group bool
	// Total marks a row that adds up the rows above it. Sorting leaves it where it
	// is and does not move a row past it, and it is drawn like a table footer. A
	// subtotal takes the ParentID of the rows it adds up.
	Total bool
}

// MatrixPeriod names one column in a period comparison.
type MatrixPeriod struct {
	ID    string
	Label kit.Text
	Band  string
	// Current marks the period in progress: its header has aria-current="date"
	// and its column is tinted.
	Current bool
}

// cellAt is the cell for the column at index, taken from Cells when the row
// has any and from Values otherwise.
func (r MatrixRow) cellAt(index int) MatrixCell {
	if len(r.Cells) > 0 {
		if index < len(r.Cells) {
			return r.Cells[index]
		}
		return MatrixCell{}
	}
	if index < len(r.Values) {
		return MatrixCell{Text: r.Values[index]}
	}
	return MatrixCell{}
}

// MatrixTableOpts configures an accessible, expandable period comparison.
type MatrixTableOpts struct {
	kit.Common
	Label        kit.Text
	Rows         *rx.Signal[[]MatrixRow]
	Periods      []MatrixPeriod
	Collapsed    *rx.Signal[[]string]
	SortBy       *rx.Signal[string]
	SortByValue  bool               // sorting compares MatrixCell.Sort instead of the texts
	Unsorted     bool               // the headings are plain text and the rows keep their order
	ActivePeriod *rx.Signal[string] // selected period, shown alone on narrow screens
	// Summary is one more column after the periods, for a sum. Its cell is
	// Cells[len(Periods)]. It sorts, takes the keyboard and reports its ID to
	// OnActivate as a period does, and on narrow screens it is the last step.
	Summary    *MatrixPeriod
	OnActivate func(rowID, periodID string)
	Numeric    bool  // tabular figures, aligned to the end so that amounts can be compared
	Align      Align // where the period headings and their cells sit; the row labels stay at the start
	// PrintPeriods prints the periods in pieces of so many, one below the other,
	// each with the row labels. 0 prints them side by side on the width of the sheet.
	// Every period is on paper either way, and every row that is not collapsed.
	PrintPeriods int
	// FullHeight removes the inner max-height and vertical scrollbar so all rows
	// and totals remain visible while horizontal scrolling stays enabled.
	FullHeight bool
	// Compact narrows period columns to --fw-size-col-cell-compact so more
	// periods fit side by side on wide screens.
	Compact bool
	// ScrollToCurrent scrolls the table horizontally on mount so the period
	// marked Current is centered inside the table scroll box.
	ScrollToCurrent bool
}

// align is where the period columns sit, with the end as the start of a Numeric table.
func (o MatrixTableOpts) align() Align {
	if o.Numeric && o.Align == AlignStart {
		return AlignEnd
	}
	return o.Align
}

// matrixColumn is a period or the summary, with the index of its cell in a row.
type matrixColumn struct {
	MatrixPeriod
	cell    int
	summary bool
}

// columns lists the periods that are drawn and then the summary.
func (o MatrixTableOpts) columns() []matrixColumn {
	out := make([]matrixColumn, 0, matrixPeriodLimit+1)
	for i, p := range o.Periods[:min(len(o.Periods), matrixPeriodLimit)] {
		out = append(out, matrixColumn{MatrixPeriod: p, cell: i})
	}
	if o.Summary != nil {
		out = append(out, matrixColumn{MatrixPeriod: *o.Summary, cell: len(o.Periods), summary: true})
	}
	return out
}

// matrixNarrow is a narrow screen, where one period shows at a time. A sheet of
// paper is as narrow, and shows them all.
func matrixNarrow() string { return "screen and " + ds.BelowMD }

const matrixPaper = "print"

// The scrolling box is the grid, and the heading and every row take its columns
// through subgrid, so one label cannot move the cells of its own row.
var matrixTableSheet = ds.Lazy{Build: func() css.Sheet {
	rules := []css.Rule{css.Decls("display: grid; max-width: 100%; min-width: 0; max-height: var(--fw-size-panel-tall); overflow: auto; border: var(--fw-line-default); border-radius: var(--fw-radius-md)"),
		css.AttrSel(`[data-full-height="true"]`, css.Decls("max-height: none; overflow-y: visible; overflow-x: auto")),
		css.AttrSel(`[data-compact="true"]`, css.Decls("--w-m-col: var(--fw-size-col-cell-compact)"))}
	for count := 1; count <= matrixPeriodLimit+1; count++ {
		rules = append(rules, css.AttrSel(`[data-m-periods="`+strconv.Itoa(count)+`"]`, css.Decls("grid-template-columns: minmax(max-content, 1fr) repeat("+strconv.Itoa(count)+", var(--w-m-col, var(--fw-size-col-cell)))")))
	}
	return css.Style(append(rules, css.Media(matrixNarrow(), css.AttrSel(`[data-m-periods]`, css.Decls("grid-template-columns: minmax(0, 1fr) minmax(0, 1fr)"))),
		css.Media(matrixPaper, css.Decls("max-height: none; overflow: visible")), matrixPaperColumns(), css.Media(matrixPaper, css.AttrSel(`[data-m-pieces="true"]`, css.Decls("display: none"))))...)
}}

// matrixPaperColumns fits every period on the width of the sheet.
func matrixPaperColumns() css.Rule {
	rules := make([]css.Rule, 0, matrixPeriodLimit+1)
	for count := 1; count <= matrixPeriodLimit+1; count++ {
		rules = append(rules, css.AttrSel(`[data-m-periods="`+strconv.Itoa(count)+`"]`, css.Decls("grid-template-columns: auto repeat("+strconv.Itoa(count)+", minmax(0, 1fr))")))
	}
	return css.Media(matrixPaper, rules...)
}

// matrixGridSheet is the heading, the group of rows and each row: a full line of
// the table's own columns. The rows are isolated, so their labels, which stay at the
// start of the line, scroll under the heading and not over it.
var matrixGridSheet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: grid; grid-column: 1 / -1; grid-template-columns: subgrid"),
		css.AttrSel(`[role="rowgroup"]`, css.Decls("isolation: isolate")),
		css.AttrSel(`[data-head="true"]`, css.Decls("position: sticky; top: 0; z-index: var(--fw-z-raised); background: var(--fw-surface-alt)")),
		css.Media(matrixPaper, css.AttrSel(`[role="row"]`, css.Decls("position: static; break-inside: avoid"))))
}}
var matrixCellSheet = ds.Lazy{Build: func() css.Sheet {
	rules := []css.Rule{css.Decls("min-width: 0; overflow-wrap: anywhere; padding: var(--fw-space-xs) var(--fw-space-sm); border-bottom: var(--fw-line-subtle); background: var(--fw-surface); color: var(--fw-fg)"), ds.FocusRing, css.AttrSel(`[data-band="true"]`, css.Decls("background: var(--fw-surface-alt)")), css.AttrSel(`[scope]`, css.Decls("font-weight: var(--fw-weight-regular)")), css.AttrSel(`[data-group="true"]`, css.Decls("font-weight: var(--fw-weight-semibold)")), css.AttrSel(`[data-rowhead="true"]`, css.Decls("position: sticky; inset-inline-start: 0; z-index: var(--fw-z-raised); min-width: var(--fw-size-col-name-min); background: var(--fw-surface)")), css.AttrSel(`[data-head="true"]`, css.Decls("background: var(--fw-surface-alt)")),
		css.AttrSel(`[data-total="true"]`, css.Decls("border-top: var(--fw-line-default); background: var(--fw-surface-alt); font-weight: var(--fw-weight-semibold)")),
		css.AttrSel(`[data-summary="true"]`, css.Decls("border-inline-start: var(--fw-line-default); font-weight: var(--fw-weight-semibold)")),
		css.AttrSel(`[data-current="true"]`, css.Decls("background: var(--fw-accent-tint)")),
		css.AttrSel(`[data-align="start"]`, css.Decls("text-align: start")), css.AttrSel(`[data-align="center"]`, css.Decls("text-align: center")), css.AttrSel(`[data-align="end"]`, css.Decls("text-align: end")),
		css.AttrSel(`[data-numeric="true"]`, css.Decls("font-variant-numeric: tabular-nums")),
		css.Media(matrixNarrow(), css.AttrSel(`[data-mobile-hidden="true"]`, css.Decls("display: none")), css.AttrSel(`[data-rowhead="true"]`, css.Decls("min-width: 0"))),
		css.Media(matrixPaper, css.Decls("padding: var(--fw-space-2xs) var(--fw-space-xs); font-size: var(--fw-text-xs)"), css.AttrSel(`[data-rowhead="true"]`, css.Decls("position: static; min-width: 0")))}
	return css.Style(append(rules, toneRules()...)...)
}}

// matrixLabelSheet bounds what a row label asks for: the widest one sets the name
// column for every row, and one wider than this wraps.
var matrixLabelSheet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: block; max-width: var(--fw-size-col-name)"), css.Media(matrixNarrow(), css.Decls("max-width: none")))
}}
var matrixLineSheet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; align-items: center; gap: var(--fw-space-xs); min-width: 0"),
		css.AttrSel(`[data-align="center"]`, css.Decls("justify-content: center")), css.AttrSel(`[data-align="end"]`, css.Decls("justify-content: flex-end")))
}}
var matrixValueSheet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: relative; display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0"))
}}
var matrixDetailSheet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("color: var(--fw-fg-soft)"),
		css.AttrSel(`[data-tone="danger"]`, css.Decls("color: var(--fw-rose-hi)")),
		css.AttrSel(`[data-tone="warning"]`, css.Decls("color: var(--fw-amber-hi)")),
		css.AttrSel(`[data-tone="success"]`, css.Decls("color: var(--fw-emerald-hi)")),
		css.AttrSel(`[data-tone="info"]`, css.Decls("color: var(--fw-blue)")))
}}

// matrixPeriodLimit is the most periods a MatrixTable draws: a year of months.
const matrixPeriodLimit = 12

// MatrixTable compares period values across expandable, stable row keys.
func MatrixTable(ctx context.Context, o MatrixTableOpts) h.Node {
	if ds.Dev {
		warn("MatrixTable", o.Common, o.problems())
	}
	columns := o.columns()
	if o.Collapsed == nil {
		o.Collapsed = rx.NewEqual([]string{}, func(a, b []string) bool { return slices.Equal(a, b) })
	}
	if o.SortBy == nil {
		o.SortBy = rx.New("")
	}
	if o.Rows == nil {
		o.Rows = rx.NewEqual([]MatrixRow{}, nil)
	}
	if o.ActivePeriod == nil {
		active := ""
		if len(columns) > 0 {
			active = columns[0].ID
		}
		o.ActivePeriod = rx.New(active)
	}
	visible := func(t *rx.Track) []MatrixRow {
		source := o.Rows.Get(t)
		rows := make([]MatrixRow, 0, len(source))
		hidden := map[string]bool{}
		collapsed := map[string]bool{}
		for _, id := range o.Collapsed.Get(t) {
			collapsed[id] = true
		}
		for _, row := range source {
			if row.ParentID != "" && hidden[row.ParentID] {
				hidden[row.ID] = true
				continue
			}
			rows = append(rows, row)
			if row.Group && collapsed[row.ID] {
				hidden[row.ID] = true
			}
		}
		if o.Unsorted {
			return rows
		}
		return sortedMatrixRows(rows, columns, o.SortBy.Get(t), o.SortByValue)
	}
	align, numeric := string(o.align()), strconv.FormatBool(o.Numeric)
	gridID := o.ElementID(ctx, "matrix-table")
	gridRef := &h.ElRef{}
	var currentRef *h.ElRef
	head := []h.Item{matrixGridSheet.Sheet(), h.Attr("role", "row"), h.Attr("data-head", "true")}
	corner := []h.Item{matrixCellSheet.Sheet(), h.ID(gridID + "-row-label"), h.Attr("role", "columnheader"), h.Attr("data-head", "true"), h.Attr("data-rowhead", "true")}
	if !o.Unsorted {
		corner = append(corner, h.Attr("aria-sort", "none"))
	}
	head = append(head, h.Div(append(corner, h.Span(matrixLabelSheet.Sheet(), o.Label.Node(ctx)))...))
	periodRefs := make([]*h.ElRef, len(columns))
	for i := range periodRefs {
		periodRefs[i] = &h.ElRef{}
	}
	controls := h.Div(matrixMobileControlsSheet.Sheet(), h.Attr("data-matrix-controls", "true"),
		matrixStep(ctx, o, columns, -1, "wg.matrix.previous"),
		h.Span(h.Aria("live", "polite"), h.Text(func(t *rx.Track) string { return activeMatrixLabel(ctx, o, columns, t) })),
		matrixStep(ctx, o, columns, 1, "wg.matrix.next"))
	for i, p := range columns {
		p := p
		index := i
		periodRef := periodRefs[i]
		band := "false"
		if p.Band != "" {
			band = "true"
		}
		attrs := []h.Item{matrixCellSheet.Sheet(), h.ID(gridID + "-period-" + strconv.Itoa(index)), h.Attr("role", "columnheader"), h.Attr("data-head", "true"), h.Attr("data-band", band), h.Attr("data-align", align), h.Attr("data-numeric", numeric), h.Attr("data-current", strconv.FormatBool(p.Current))}
		if p.Current {
			attrs = append(attrs, h.Aria("current", "date"))
			if o.ScrollToCurrent && currentRef == nil {
				currentRef = &h.ElRef{}
				attrs = append(attrs, h.Ref(currentRef))
			}
		}
		attrs = append(attrs, h.Attr("data-summary", strconv.FormatBool(p.summary)), h.Attr("data-period-key", p.ID), h.BindAttr("data-mobile-hidden", func(t *rx.Track) string { return strconv.FormatBool(o.ActivePeriod.Get(t) != p.ID) }))
		name := h.BindAttr("aria-label", func(t *rx.Track) string {
			label := p.Label.Getter(ctx)(t)
			if p.Band != "" {
				return p.Band + " " + label
			}
			return label
		})
		if o.Unsorted {
			head = append(head, h.Div(append(attrs, name, p.Label.Node(ctx))...))
			continue
		}
		head = append(head, h.Div(append(attrs, h.BindAttr("aria-sort", func(t *rx.Track) string {
			if o.SortBy.Get(t) == p.ID {
				return "ascending"
			}
			return "none"
		}), h.Button(plainButton(css.Decls("width: 100%; padding: 0; text-align: inherit"), css.Media(matrixPaper, css.Decls("font-size: inherit"))), h.Ref(periodRef), h.Type("button"), name, h.BindAttr("aria-pressed", func(t *rx.Track) string { return strconv.FormatBool(o.ActivePeriod.Get(t) == p.ID) }), h.Click(func() {
			o.ActivePeriod.Set(p.ID)
			if o.SortBy.Peek() == p.ID {
				o.SortBy.Set("")
			} else {
				o.SortBy.Set(p.ID)
			}
		}), h.OnKeyDown(func(e h.Event) {
			delta := 0
			switch e.Key() {
			case "ArrowRight":
				delta = 1
			case "ArrowLeft":
				delta = -1
			case "Home":
				delta = -index
			case "End":
				delta = len(periodRefs) - 1 - index
			default:
				return
			}
			if rtl(ctx) && (e.Key() == "ArrowLeft" || e.Key() == "ArrowRight") {
				delta = -delta
			}
			next := index + delta
			if next >= 0 && next < len(periodRefs) {
				e.PreventDefault()
				o.ActivePeriod.Set(columns[next].ID)
				rx.AfterCommit(ctx, periodRefs[next].Focus)
			}
		}), p.Label.Node(ctx)))...))
	}
	groupRefs := map[string]*h.ElRef{}
	body := h.Div(matrixGridSheet.Sheet(), h.Attr("role", "rowgroup"), h.ForSlice(func(t *rx.Track) []MatrixRow { return visible(t) }, func(row MatrixRow) string { return row.ID }, func(a, b MatrixRow) bool { return matrixRowsEqual(ctx, a, b) }, func(ctx context.Context, item rx.Read[MatrixRow], rowIndex rx.Read[int]) h.Node {
		rowID := item.Peek().ID
		rowLabelID := a11y.UseID(ctx, "matrix-row")
		items := []h.Item{matrixGridSheet.Sheet(), h.Attr("role", "row"), h.Attr("data-row-key", rowID)}
		total := func(t *rx.Track) string { return strconv.FormatBool(item.Get(t).Total) }
		label := []h.Item{matrixCellSheet.Sheet(), h.BindAttr("data-total", total), h.ID(rowLabelID), h.Attr("role", "rowheader"), h.Attr("data-rowhead", "true"), h.BindAttr("data-group", func(t *rx.Track) string { return strconv.FormatBool(item.Get(t).Group) }), h.Attr("tabindex", "0")}
		if item.Peek().Group {
			groupRef := groupRefs[rowID]
			if groupRef == nil {
				groupRef = &h.ElRef{}
				groupRefs[rowID] = groupRef
			}
			label = append(label, h.Ref(groupRef), feedback.Change(o.Common, func(t *rx.Track) bool { return slices.Contains(o.Collapsed.Get(t), rowID) }, "fade"), h.BindAttr("aria-expanded", func(t *rx.Track) string { return strconv.FormatBool(!slices.Contains(o.Collapsed.Get(t), rowID)) }), h.OnKeyDown(func(e h.Event) {
				if e.Key() == "Enter" || e.Key() == " " {
					e.PreventDefault()
					toggleMatrixGroup(o.Collapsed, rowID, groupRef)
				}
			}), h.Click(func() {
				toggleMatrixGroup(o.Collapsed, rowID, groupRef)
			}))
		}
		items = append(items, h.Div(append(label, h.Span(matrixLabelSheet.Sheet(), h.Text(func(t *rx.Track) string { return item.Get(t).Label.Getter(ctx)(t) })))...))
		for i, p := range columns {
			index := i
			p := p
			activate := func() {
				if o.OnActivate != nil && !o.IsDisabled(rx.Untracked()) {
					o.OnActivate(rowID, p.ID)
				}
			}
			valueID := rowLabelID + "-value-" + strconv.Itoa(index)
			items = append(items, h.Div(matrixCellSheet.Sheet(), h.Attr("role", "gridcell"), h.Attr("aria-labelledby", rowLabelID+" "+gridID+"-period-"+strconv.Itoa(index)+" "+valueID), h.Attr("data-period-key", p.ID), h.Attr("data-align", align), h.Attr("data-numeric", numeric), h.Attr("data-summary", strconv.FormatBool(p.summary)), h.BindAttr("data-total", total), h.Attr("data-current", strconv.FormatBool(p.Current)), h.BindAttr("data-tone", func(t *rx.Track) string { return toneName(item.Get(t).cellAt(p.cell).Tone) }), h.BindAttr("data-mobile-hidden", func(t *rx.Track) string { return strconv.FormatBool(o.ActivePeriod.Get(t) != p.ID) }), h.Attr("tabindex", "0"), h.Click(activate), h.OnKeyDown(func(e h.Event) {
				if o.IsDisabled(rx.Untracked()) {
					return
				}
				row, col := rowIndex.Peek(), index
				switch e.Key() {
				case "ArrowUp":
					row--
				case "ArrowDown":
					row++
				case "ArrowRight", "ArrowLeft":
					if (e.Key() == "ArrowRight") != rtl(ctx) {
						col++
					} else {
						col--
					}
				case "Home":
					col = 0
				case "End":
					col = len(columns) - 1
				default:
					if e.Key() == "Enter" || e.Key() == " " {
						e.PreventDefault()
						activate()
					}
					return
				}
				e.PreventDefault()
				if row < 0 || col < 0 || col >= len(columns) {
					return
				}
				cells := gridRef.FindAll(`[role="gridcell"]`)
				target := row*len(columns) + col
				if target < len(cells) {
					o.ActivePeriod.Set(columns[col].ID)
					rx.AfterCommit(ctx, cells[target].Focus)
				}
			}), matrixValue(item, p.cell, valueID, align)))
		}
		return h.Div(items...)
	}))
	label := o.Label
	if !o.AriaLabel.Zero() {
		label = o.AriaLabel
	}
	gridItems := append(box(ctx, o.Common, gridID, matrixTableSheet.Sheet()), h.Ref(gridRef), h.Role("grid"), h.Attr("data-m-periods", strconv.Itoa(len(columns))), h.Attr("data-m-pieces", strconv.FormatBool(o.PrintPeriods > 0)))
	if o.FullHeight {
		gridItems = append(gridItems, h.Attr("data-full-height", "true"))
	}
	if o.Compact {
		gridItems = append(gridItems, h.Attr("data-compact", "true"))
	}
	if o.ScrollToCurrent && currentRef != nil {
		cur := currentRef
		gridItems = append(gridItems, h.OnMount(func(context.Context, *h.ElRef) {
			scrollMatrixCurrentIntoView(gridRef, cur)
		}))
	}
	grid := h.Div(append(gridItems, label.Attr(ctx, "aria-label"), h.Div(head...), body)...)
	pieces := h.Fragment()
	if o.PrintPeriods > 0 {
		pieces = matrixPieces(ctx, o, columns, visible)
	}
	return o.Themed(h.Div(controls, grid, pieces, hint(ctx, o.Common, gridID)), true)
}

func matrixStep(ctx context.Context, o MatrixTableOpts, columns []matrixColumn, delta int, key string) h.Node {
	return kit.Button(ctx, kit.ButtonOpts{
		Common: kit.Common{Size: kit.SizeSm, Disabled: func(t *rx.Track) bool {
			if o.IsDisabled(t) || len(columns) == 0 {
				return true
			}
			active := o.ActivePeriod.Get(t)
			return delta < 0 && active == columns[0].ID || delta > 0 && active == columns[len(columns)-1].ID
		}},
		Variant: kit.Secondary, Label: kit.Msg(key), OnClick: func() { moveMatrixPeriod(o.ActivePeriod, columns, delta) },
	})
}

var matrixMobileControlsSheet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: none; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: var(--fw-space-xs)"), css.Media(matrixNarrow(), css.Decls("display: flex")))
}}

func activeMatrixLabel(ctx context.Context, o MatrixTableOpts, columns []matrixColumn, t *rx.Track) string {
	active := o.ActivePeriod.Get(t)
	for _, p := range columns {
		if p.ID == active {
			return p.Label.Getter(ctx)(t)
		}
	}
	return ""
}

func moveMatrixPeriod(active *rx.Signal[string], columns []matrixColumn, delta int) {
	for i, p := range columns {
		if p.ID == active.Peek() {
			next := i + delta
			if next >= 0 && next < len(columns) {
				active.Set(columns[next].ID)
			}
			return
		}
	}
}

func matrixRowsEqual(ctx context.Context, a, b MatrixRow) bool {
	return a.ID == b.ID && a.ParentID == b.ParentID && a.Group == b.Group && a.Total == b.Total && slices.Equal(a.Values, b.Values) && slices.Equal(a.Cells, b.Cells) && a.Label.Getter(ctx)(rx.Untracked()) == b.Label.Getter(ctx)(rx.Untracked())
}

// toneName is the data-tone value of a cell; a neutral cell is named, as Tone.attr names it.
func toneName(t Tone) string {
	if t == ToneNeutral {
		return "neutral"
	}
	return string(t)
}

// matrixToneGlyph avoids the close/delete cross (×) next to numeric amounts.
func matrixToneGlyph(t Tone) string {
	if t == ToneDanger {
		return "\u25b2"
	}
	return t.glyph()
}

// matrixValue draws the cell at index: a status glyph, the text, and a detail
// line. When the cell has a Label, the text is hidden from assistive technology
// and the Label is read in its place.
func matrixValue(item rx.Read[MatrixRow], index int, id, align string) h.Node {
	cell := func(t *rx.Track) MatrixCell { return item.Get(t).cellAt(index) }
	named := h.Group()
	if id != "" {
		named = h.ID(id)
	}
	return h.Div(matrixValueSheet.Sheet(), named,
		h.Div(matrixLineSheet.Sheet(), h.Attr("data-align", align),
			h.If(func(t *rx.Track) bool { return cell(t).Tone != ToneNeutral }, func(context.Context) h.Node {
				return h.Span(toneMark.Sheet(), h.Aria("hidden", "true"), h.Text(func(t *rx.Track) string { return matrixToneGlyph(cell(t).Tone) }))
			}),
			h.Span(h.BindAttr("aria-hidden", func(t *rx.Track) string { return strconv.FormatBool(cell(t).Label != "") }), h.Text(func(t *rx.Track) string { return cell(t).Text })),
			h.If(func(t *rx.Track) bool { return cell(t).Label != "" }, func(context.Context) h.Node {
				return h.Span(ds.SrOnly, h.Text(func(t *rx.Track) string { return cell(t).Label }))
			})),
		h.If(func(t *rx.Track) bool { return cell(t).Detail != "" }, func(context.Context) h.Node {
			// Toned cells color their detail line to match; neutral cells use soft
			// text because muted is too faint on the current-period tint.
			return h.Span(matrixDetailSheet.Sheet(), h.BindAttr("data-tone", func(t *rx.Track) string { return toneName(cell(t).Tone) }), h.Text(func(t *rx.Track) string { return cell(t).Detail }))
		}))
}

func toggleMatrixGroup(collapsed *rx.Signal[[]string], id string, group *h.ElRef) {
	now := slices.Clone(collapsed.Peek())
	if slices.Contains(now, id) {
		now = slices.DeleteFunc(now, func(value string) bool { return value == id })
	} else {
		now = append(now, id)
	}
	collapsed.Set(now)
	if group != nil {
		group.Focus()
	}
}

// sortedMatrixRows sorts each run of neighbours with the same parent by their cell
// in one column. A group or a total ends a run and stays where it is.
func sortedMatrixRows(rows []MatrixRow, columns []matrixColumn, columnID string, byValue bool) []MatrixRow {
	out := slices.Clone(rows)
	at := slices.IndexFunc(columns, func(c matrixColumn) bool { return c.ID == columnID })
	if at < 0 {
		return out
	}
	cell := columns[at].cell
	fixed := func(r MatrixRow) bool { return r.Group || r.Total }
	for start := 0; start < len(out); {
		if fixed(out[start]) {
			start++
			continue
		}
		end := start + 1
		for end < len(out) && !fixed(out[end]) && out[end].ParentID == out[start].ParentID {
			end++
		}
		slices.SortStableFunc(out[start:end], func(a, b MatrixRow) int { return a.cellAt(cell).compare(b.cellAt(cell), byValue) })
		start = end
	}
	return out
}
