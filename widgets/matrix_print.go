package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

var (
	// matrixPiecesSheet holds the tables that only paper shows.
	matrixPiecesSheet = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: none"), css.Media(matrixPaper, css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-lg)")))
	}}
	matrixPieceSheet = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("width: 100%; table-layout: fixed; border: var(--fw-line-default); border-collapse: collapse; text-align: start"))
	}}
	matrixPieceName = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("width: var(--fw-size-col-name-min)")) }}
	matrixPieceRow  = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("break-inside: avoid")) }}
)

// matrixPieces draws the periods as plain tables of PrintPeriods each, for paper.
// The browser repeats the heading of a table on every sheet it goes over. The
// summary stands at the end of the last piece.
func matrixPieces(ctx context.Context, o MatrixTableOpts, columns []matrixColumn, rows rx.Getter[[]MatrixRow]) h.Node {
	periods := len(columns)
	if o.Summary != nil {
		periods--
	}
	align, numeric := string(o.align()), strconv.FormatBool(o.Numeric)
	pieces := []h.Item{matrixPiecesSheet.Sheet(), h.Attr("data-matrix-print", "true")}
	for from := 0; from < periods || from == 0; from += o.PrintPeriods {
		to := from + o.PrintPeriods
		if to >= periods {
			to = len(columns)
		}
		part := columns[from:to]
		label := o.Label
		if !o.AriaLabel.Zero() {
			label = o.AriaLabel
		}
		head := []h.Item{matrixPieceRow.Sheet(), h.Th(matrixCellSheet.Sheet(), matrixPieceName.Sheet(), h.Attr("scope", "col"), h.Attr("data-head", "true"), h.Attr("data-align", "start"), o.Label.Node(ctx))}
		for _, p := range part {
			head = append(head, h.Th(matrixCellSheet.Sheet(), h.Attr("scope", "col"), h.Attr("data-head", "true"), h.Attr("data-align", align), h.Attr("data-numeric", numeric), h.Attr("data-summary", strconv.FormatBool(p.summary)), p.Label.Node(ctx)))
		}
		body := h.Tbody(h.ForSlice(rows, func(row MatrixRow) string { return row.ID }, func(a, b MatrixRow) bool { return matrixRowsEqual(ctx, a, b) }, func(ctx context.Context, item rx.Read[MatrixRow], _ rx.Read[int]) h.Node {
			total := func(t *rx.Track) string { return strconv.FormatBool(item.Get(t).Total) }
			row := []h.Item{matrixPieceRow.Sheet(), h.Th(matrixCellSheet.Sheet(), h.Attr("scope", "row"), h.Attr("data-align", "start"), h.BindAttr("data-total", total),
				h.BindAttr("data-group", func(t *rx.Track) string { return strconv.FormatBool(item.Get(t).Group) }), h.Text(func(t *rx.Track) string { return item.Get(t).Label.Getter(ctx)(t) }))}
			for _, p := range part {
				row = append(row, h.Td(matrixCellSheet.Sheet(), h.Attr("data-align", align), h.Attr("data-numeric", numeric), h.Attr("data-summary", strconv.FormatBool(p.summary)), h.BindAttr("data-total", total),
					h.BindAttr("data-tone", func(t *rx.Track) string { return toneName(item.Get(t).cellAt(p.cell).Tone) }), matrixValue(item, p.cell, "", align)))
			}
			return h.Tr(row...)
		}))
		pieces = append(pieces, h.Table(matrixPieceSheet.Sheet(), label.Attr(ctx, "aria-label"), h.Thead(h.Tr(head...)), body))
		if to == len(columns) {
			break
		}
	}
	return h.Div(pieces...)
}
