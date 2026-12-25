//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestIssues335To341Widgets(t *testing.T) {
	type item struct {
		id  string
		val string
	}

	// #335 reactive RowsFn, PageSizeFn, TabularStart + #337 Leading/HeaderCell.
	src := rx.NewEqual([]item{{"1", "10"}, {"2", "20"}, {"3", "30"}}, nil)
	pageSize := rx.New(2)
	pageNum := rx.New(1)

	domTbl := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Table(ctx, TableOpts[item]{
			Common:     kit.Common{ID: "tbl"},
			RowsFn:     src.Get,
			PageSizeFn: pageSize.Get,
			Page:       pageNum,
			Key:        func(r item) string { return r.id },
			Columns: []Column[item]{
				{ID: "id", Title: kit.Lit("ID"), Leading: func(context.Context) h.Node { return h.T("#") }, Value: func(r item) string { return r.id }, TabularStart: true},
				{ID: "val", Title: kit.Lit("Val"), HeaderCell: func(context.Context) h.Node { return h.Span(h.ID("hdr-custom"), h.T("Value*")) }, Value: func(r item) string { return r.val }},
			},
		})
	})
	if len(domTbl.QueryAll("#hdr-custom")) != 1 {
		t.Fatal("expected custom HeaderCell")
	}
	if len(domTbl.QueryAll("tbody tr")) != 2 {
		t.Fatalf("expected 2 rows on page 1, got %d", len(domTbl.QueryAll("tbody tr")))
	}
	pageSize.Set(3)
	domTbl.Flush()
	if len(domTbl.QueryAll("tbody tr")) != 3 {
		t.Fatalf("expected 3 rows after PageSizeFn=3, got %d", len(domTbl.QueryAll("tbody tr")))
	}
	firstTD := domTbl.QueryAll("tbody tr td")[0]
	num, _ := firstTD.Attr("data-numeric")
	align, _ := firstTD.Attr("data-align")
	if num != "true" || align == "end" {
		t.Fatalf("TabularStart td attrs mismatch: numeric=%q align=%q", num, align)
	}

	// #335 DataTable NoAllOption omits "Every row" option.
	domDT := testkit.Mount(t, func(ctx context.Context) h.Node {
		return DataTable(ctx, DataTableOpts[item]{
			Common:      kit.Common{ID: "dt"},
			RowsFn:      src.Get,
			Key:         func(r item) string { return r.id },
			PageSizes:   []int{5, 10},
			NoAllOption: true,
			Columns: []Column[item]{
				{ID: "id", Title: kit.Lit("ID"), Value: func(r item) string { return r.id }},
			},
		})
	})
	for _, opt := range domDT.QueryAll("option") {
		val, _ := opt.Attr("value")
		if val == "0" || strings.Contains(opt.Text(), "Every row") {
			t.Fatalf("NoAllOption leaked every-row option: value=%q text=%q", val, opt.Text())
		}
	}

	// #341 Popover and Tooltip forward Leading/Trailing to default trigger button.
	domPop := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			Popover(ctx, PopoverOpts{
				Common:   kit.Common{ID: "pop"},
				Label:    kit.Lit("Share"),
				Leading:  func(context.Context) h.Node { return h.Span(h.ID("pop-lead"), h.T("S")) },
				Trailing: func(context.Context) h.Node { return h.Span(h.ID("pop-trail"), h.T("v")) },
				Body:     func(context.Context) h.Node { return h.T("body") },
			}),
			Tooltip(ctx, TooltipOpts{
				Common:  kit.Common{ID: "tip"},
				Text:    kit.Lit("Help text"),
				Label:   kit.Lit("Info"),
				Leading: func(context.Context) h.Node { return h.Span(h.ID("tip-lead"), h.T("?")) },
			}),
		)
	})
	if len(domPop.QueryAll("#pop-lead")) != 1 || len(domPop.QueryAll("#pop-trail")) != 1 {
		t.Fatal("Popover missing Leading/Trailing slot")
	}
	if len(domPop.QueryAll("#tip-lead")) != 1 {
		t.Fatal("Tooltip missing Leading slot")
	}
}
