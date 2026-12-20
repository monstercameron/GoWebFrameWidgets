//go:build !js || !wasm

package widgets

import (
	"context"
	"strconv"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestTableFooterScopes(t *testing.T) {
	type bill struct {
		id, state string
		cents     int64
	}
	for _, keyed := range []bool{false, true} {
		for _, scope := range []TotalsScope{TotalsAll, TotalsMatched, TotalsPage} {
			t.Run(string(scope)+"/keyed="+strconv.FormatBool(keyed), func(t *testing.T) {
				values := []bill{{"a", "paid", 1}, {"b", "due", 2}, {"c", "paid", 4}, {"d", "paid", 8}}
				key := func(b bill) string { return b.id }
				list := rx.NewKeyedList(values, key)
				rows := rx.NewEqual(values, nil)
				status := rx.New("paid")
				query := rx.New("")
				dom := testkit.Mount(t, func(ctx context.Context) h.Node {
					opts := DataTableOpts[bill]{Rows: rows, Key: key, Title: kit.Lit("Bills"), PageSize: 2, WindowRows: 1, TotalsScope: scope, Query: query, FacetValues: map[string]*rx.Signal[string]{"state": status},
						Columns: []Column[bill]{
							{ID: "id", Value: key, Title: kit.Lit("ID"), FooterCell: func(ctx context.Context, f TableFooter[bill]) h.Node {
								if f.Scope != scope {
									t.Errorf("got scope %q, want %q", f.Scope, scope)
								}
								return h.Text(func(t *rx.Track) string {
									s := ""
									for b := range f.Rows(t) {
										s += b.id
									}
									return s
								})
							}},
							{ID: "state", Title: kit.Lit("State"), Value: func(b bill) string { return b.state }, Facet: true, FooterCell: func(ctx context.Context, f TableFooter[bill]) h.Node {
								sum := SumColumn(ctx, f, func(b bill) int64 { return b.cents })
								return h.Text(func(t *rx.Track) string { return strconv.FormatInt(sum(t), 10) })
							}},
						}}
					if keyed {
						opts.Source = KeyedTableRows(list, key, func(id string) string { return id })
						opts.Rows = nil
					}
					return DataTable(withWidgetMessages(ctx), opts)
				})
				check := func(all, matched, page string) {
					t.Helper()
					want := map[TotalsScope]string{TotalsAll: all, TotalsMatched: matched, TotalsPage: page}[scope]
					if got := dom.QueryAll("tfoot tr")[0].Text(); got != want {
						t.Fatalf("got footer %q, want %q", got, want)
					}
				}
				check("abcd15", "acd13", "ac5")
				dom.QueryAll("div[data-windowed='true']")[0].KeyDown("End")
				check("abcd15", "acd13", "ac5")
				dom.QueryAll("nav button")[2].Click()
				check("abcd15", "acd13", "d8")
				if keyed {
					list.UpdateKey("d", func(v *bill) { v.cents = 16 })
				} else {
					rows.Set([]bill{{"a", "paid", 1}, {"b", "due", 2}, {"c", "paid", 4}, {"d", "paid", 16}})
				}
				check("abcd23", "acd21", "d16")
				query.Set("dollar")
				check("abcd23", "0", "0")
				query.Set("c")
				check("abcd23", "c4", "c4")
			})
		}
	}
}

func TestKeyedTableFooterReadsOnlyChangedBlock(t *testing.T) {
	type bill struct{ id, amount int }
	values := make([]bill, 10000)
	for i := range values {
		values[i] = bill{i, 1}
	}
	key := func(v bill) int { return v.id }
	list := rx.NewKeyedList(values, key)
	reads := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Table(ctx, TableOpts[bill]{Title: kit.Lit("Invoices"), Source: KeyedTableRows(list, key, strconv.Itoa), WindowRows: 10,
			Columns: []Column[bill]{{ID: "id", Title: kit.Lit("Bill"), Value: func(b bill) string { return strconv.Itoa(b.id) }, FooterCell: func(ctx context.Context, f TableFooter[bill]) h.Node {
				total := SumColumn(ctx, f, func(v bill) int { reads++; return v.amount })
				return h.Text(func(t *rx.Track) string { return strconv.Itoa(total(t)) })
			}}}})
	})
	reads = 0
	dom.QueryAll("div[data-windowed='true']")[0].KeyDown("End")
	if reads != 0 {
		t.Fatalf("got %d footer reads while scrolling, want 0", reads)
	}
	list.UpdateKey(100, func(v *bill) { v.amount = 5 })
	if got := dom.QueryAll("tfoot tr")[0].Text(); got != "10004" || reads >= len(values) {
		t.Fatalf("got total %s with %d reads, want 10004 from a partial update", got, reads)
	}
	list.RemoveKey(100)
	if got := dom.QueryAll("tfoot tr")[0].Text(); got != "9999" {
		t.Fatalf("got total %s, want 9999 after deletion", got)
	}
}
