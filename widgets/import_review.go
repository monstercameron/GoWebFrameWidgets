package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func importReviewPanel(ctx context.Context, o ImportWizardOpts, summary rx.Getter[importSummary]) h.Node {
	s := o.State
	last := func(t *rx.Track) int { return max(0, s.rows.Len(t)-1) / o.PageSize }
	page := func(t *rx.Track) int { return min(max(s.Page.Get(t), 0), last(t)) }
	rx.WatchSync(ctx, func(t *rx.Track) {
		if n := page(t); n != s.Page.Peek() {
			s.Page.Set(n)
		}
	})
	// Only page and structural changes reconcile the table. Each cell reads
	// its own row signal, including a replacement handle for a reused key.
	type handle = rx.KeyedRow[string, ImportRow]
	visible := func(t *rx.Track) []handle {
		if s.badIDs.Get(t) {
			return nil
		}
		start := page(t) * o.PageSize
		end := start + min(o.PageSize, s.rows.Len(t)-start)
		return s.rows.RowsRangeSnapshot(t, start, end)
	}
	accepted := kit.Msg("wg.import.accepted").Getter(ctx)
	invalid := kit.Msg("wg.import.needs-review").Getter(ctx)
	excluded := kit.Msg("wg.import.excluded").Getter(ctx)
	status := func(t *rx.Track) string {
		counts := summary(t)
		if counts.badIDs {
			return kit.Msg("wg.import.ids").Getter(ctx)(t)
		}
		return accepted(t) + ": " + strconv.Itoa(counts.accepted) + " \u00b7 " + invalid(t) + ": " + strconv.Itoa(counts.invalid) + " \u00b7 " + excluded(t) + ": " + strconv.Itoa(counts.excluded)
	}
	headers := []h.Item{h.Th(h.Attr("scope", "col"), kit.Msg("wg.import.row").Node(ctx))}
	for _, column := range o.Columns {
		headers = append(headers, h.Th(h.Attr("scope", "col"), column.Title.Node(ctx)))
	}
	headers = append(headers, h.Th(h.Attr("scope", "col"), kit.Msg("wg.import.duplicates").Node(ctx)))
	body := h.ForSlice(visible, func(r handle) string { return r.Key }, nil, func(ctx context.Context, ref rx.Read[handle], _ rx.Read[int]) h.Node {
		id := ref.Peek().Key
		row := func(t *rx.Track) ImportRow { return ref.Get(t).Item.Get(t) }
		cells := []h.Item{h.Th(h.Attr("scope", "row"), h.T(id))}
		for _, col := range o.Columns {
			cells = append(cells, h.Td(importCellStyle.Sheet(), h.Key(func(t *rx.Track) string {
				return s.Mappings.Get(t)[col.ID]
			}, func(ctx context.Context, field string) h.Node {
				if field == "" {
					return h.Span(ds.Muted, h.T("\u2014"))
				}
				return importCell(ctx, o, row, col, field)
			})))
		}
		duplicate := h.If(func(t *rx.Track) bool { return row(t).Duplicate }, func(ctx context.Context) h.Node {
			include := kit.Msg("wg.import.include").Getter(ctx)
			exclude := kit.Msg("wg.import.exclude").Getter(ctx)
			action := func(t *rx.Track) string {
				if row(t).Included {
					return exclude(t)
				}
				return include(t)
			}
			common := inner(o.Common)
			common.AriaLabel = kit.Fn(func(t *rx.Track) string { return action(t) + " " + id })
			return kit.Button(ctx, kit.ButtonOpts{Common: common, Label: kit.Fn(action), OnClick: func() { s.includeDuplicate(id, !row(rx.Untracked()).Included) }})
		})
		return h.Tr(append(cells, h.Td(duplicate))...)
	})
	previous, next := inner(o.Common), inner(o.Common)
	previous.Disabled = func(t *rx.Track) bool { return o.IsDisabled(t) || page(t) == 0 }
	next.Disabled = func(t *rx.Track) bool { return o.IsDisabled(t) || page(t) >= last(t) }
	return h.Div(h.P(h.Role("status"), h.Text(status)),
		h.Div(importTableScroll.Sheet(), h.Table(h.Caption(kit.Msg("wg.import.review").Node(ctx)), h.Thead(h.Tr(headers...)), h.Tbody(body))),
		h.Div(ds.RowWrap,
			kit.Button(ctx, kit.ButtonOpts{Common: previous, Label: kit.Msg("wg.import.previous-batch"), OnClick: func() { s.Page.Set(max(0, page(rx.Untracked())-1)) }}),
			h.Span(ds.TNum, h.Text(func(t *rx.Track) string { return strconv.Itoa(page(t)+1) + " / " + strconv.Itoa(last(t)+1) })),
			kit.Button(ctx, kit.ButtonOpts{Common: next, Label: kit.Msg("wg.import.next-batch"), OnClick: func() { s.Page.Set(min(last(rx.Untracked()), page(rx.Untracked())+1)) }})))
}

func importCell(ctx context.Context, o ImportWizardOpts, row rx.Getter[ImportRow], column ImportColumn, field string) h.Node {
	id := row(rx.Untracked()).ID
	value := rx.New(row(rx.Untracked()).Values[field])
	rx.WatchSync(ctx, func(t *rx.Track) { value.Set(row(t).Values[field]) })
	common := inner(o.Common)
	label := column.Title.Getter(ctx)
	common.AriaLabel = kit.Fn(func(t *rx.Track) string { return label(t) + " " + id })
	return kit.TextField(ctx, kit.TextFieldOpts{
		Common: common, Label: column.Title, Value: value,
		Invalid: func(t *rx.Track) bool { return !row(t).Errors[field].Zero() },
		Error:   kit.Fn(func(t *rx.Track) string { return row(t).Errors[field].Getter(ctx)(t) }),
		OnInput: func(next string) {
			if o.IsDisabled(rx.Untracked()) {
				return
			}
			var problem kit.Text
			if o.ValidateCell != nil {
				problem = o.ValidateCell(id, field, next)
			}
			o.State.edit(id, field, next, problem)
		},
	})
}
