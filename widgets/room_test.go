//go:build !js || !wasm

package widgets

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

type refusal map[string]string

func (refusal) Error() string                    { return "refused" }
func (r refusal) FieldErrors() map[string]string { return r }

// What OnSubmit said about a field is about that submit. Pressing the button again
// with the same values asks the application again.
func TestFormAsksAgainAfterARefusedField(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		dom, _ := mountForm(t, formTestOptions{Values: formTestValues{"name": "gauge"}, Fields: []Field{{Name: "name", Label: kit.Lit("Name")}},
			OnSubmit: func(context.Context, formTestValues) error {
				if calls++; calls == 1 {
					return refusal{"name": "is taken"}
				}
				return nil
			}})
		press := func() {
			dom.QueryAll("form")[0].Submit()
			synctest.Wait()
			dom.Flush()
		}
		press()
		if !strings.Contains(dom.Text(), "is taken") {
			t.Fatalf("got %q, want the refusal at the field", dom.Text())
		}
		press()
		if calls != 2 {
			t.Errorf("got %d calls of OnSubmit after two presses, want 2", calls)
		}
		if strings.Contains(dom.Text(), "is taken") {
			t.Error("the old refusal is still there after the submit was accepted")
		}
	})
}

func TestFormShowsAPlainErrorEveryTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		dom, _ := mountForm(t, formTestOptions{Values: formTestValues{"name": "gauge"}, Fields: []Field{{Name: "name", Label: kit.Lit("Name")}},
			OnSubmit: func(context.Context, formTestValues) error { calls++; return errors.New("no connection") }})
		for range 2 {
			dom.QueryAll("form")[0].Submit()
			synctest.Wait()
			dom.Flush()
		}
		if calls != 2 {
			t.Errorf("got %d calls of OnSubmit after two presses, want 2", calls)
		}
	})
}

// Choosing in a menu inside a menu closes all of them and gives the button the focus.
func TestNestedMenuChoiceClosesEveryMenu(t *testing.T) {
	chosen := ""
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Menu(ctx, MenuOpts{Common: kit.Common{Attrs: []h.Item{h.TestID("open")}}, TriggerID: "actions", Label: kit.Lit("Actions"), OnSelect: func(id string) { chosen = id }, Items: []MenuEntry{
			{ID: "save", Label: kit.Lit("Save as"), Children: []MenuEntry{{ID: "table", Label: kit.Lit("Table"), Children: []MenuEntry{{ID: "csv", Label: kit.Lit("CSV")}}}}},
		}})
	})
	dom.ByTestID("open").Click()
	dom.Flush()
	for i := range 2 {
		parents := dom.QueryAll(`ul [aria-haspopup="menu"]`)
		if len(parents) != i+1 {
			t.Fatalf("got %d open parents, want %d", len(parents), i+1)
		}
		parents[i].Click()
		dom.Flush()
	}
	items := dom.QueryAll(`[role="menuitem"]`)
	items[len(items)-1].Click()
	dom.Flush()
	if chosen != "csv" {
		t.Fatalf("got choice %q, want csv", chosen)
	}
	if got := len(dom.QueryAll(`[aria-expanded="true"]`)); got != 0 {
		t.Errorf("got %d menus open after the choice, want none", got)
	}
}

func TestCalendarFluidPutsContentOnItsOwnLine(t *testing.T) {
	calendar := func(o CalendarOpts) string {
		o.Label, o.Month = kit.Lit("Money"), rx.New("2026-12-01")
		o.DayContent = func(_ context.Context, d a11y.CalendarDate) h.Node { return h.T("$" + d.ISO()) }
		return testkit.Mount(t, func(ctx context.Context) h.Node { return Calendar(ctx, o) }).HTML()
	}
	if got := calendar(CalendarOpts{}); strings.Contains(got, `data-fluid="true"`) {
		t.Error("a plain calendar is marked as fluid")
	}
	if got := calendar(CalendarOpts{Fluid: true}); !strings.Contains(got, `data-fluid="true"`) || !strings.Contains(got, "$2026-12-19") {
		t.Errorf("got %q, want a fluid calendar with its content", got)
	}
	if got := calendar(CalendarOpts{Fluid: true, Popup: true}); strings.Contains(got, `data-fluid="true"`) {
		t.Error("a popup follows Fluid")
	}
	if got := (CalendarOpts{Label: kit.Lit("Money"), Fluid: true, Popup: true}).problems(); len(got) != 1 || !strings.Contains(got[0], "Fluid") {
		t.Errorf("got problems %q, want one about Fluid with Popup", got)
	}
}

func TestMatrixPrintsInPieces(t *testing.T) {
	months := func(n int) []MatrixPeriod {
		out := make([]MatrixPeriod, n)
		for i := range out {
			id := string(rune('a' + i))
			out[i] = MatrixPeriod{ID: id, Label: kit.Lit(id)}
		}
		return out
	}
	row := MatrixRow{ID: "food", Label: kit.Lit("Food"), Values: []string{"1", "2", "3", "4", "5", "6"}}
	for _, tt := range []struct {
		name    string
		every   int
		summary bool
		want    string
	}{
		{"none", 0, false, ""},
		{"even", 2, false, "Tab Tcd Te"},
		{"summary with the last", 3, true, "Tabc Tdeyear"},
		{"summary after a full piece", 5, true, "Tabcdeyear"},
		{"more than there are", 12, false, "Tabcde"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				o := MatrixTableOpts{Label: kit.Lit("T"), Rows: rx.NewEqual([]MatrixRow{row}, nil), Periods: months(5), PrintPeriods: tt.every}
				if tt.summary {
					o.Summary = &MatrixPeriod{ID: "year", Label: kit.Lit("year")}
				}
				return MatrixTable(ctx, o)
			})
			var got []string
			for _, head := range dom.QueryAll("[data-matrix-print] thead tr") {
				got = append(got, head.Text())
			}
			if s := strings.Join(got, " "); s != tt.want {
				t.Errorf("got pieces %q, want %q", s, tt.want)
			}
		})
	}
	if got := strings.Join((MatrixTableOpts{Label: kit.Lit("T"), Periods: months(2), PrintPeriods: -1}).problems(), " "); !strings.Contains(got, "PrintPeriods") {
		t.Errorf("got problems %q, want one about PrintPeriods", got)
	}
}

// The name of a drawn icon in a field for a glyph would be put on the page as a word.
func TestGlyphFieldReportsAnIconName(t *testing.T) {
	if !ds.Dev {
		t.Skip("a production build does not warn")
	}
	var got []string
	defer ds.SetWarnSink(func(s string) { got = append(got, s) })()
	testkit.Mount(t, func(ctx context.Context) h.Node {
		return EmptyState(ctx, EmptyOpts{Title: kit.Lit("Nothing"), Icon: "✓"})
	})
	if s := strings.Join(got, " "); strings.Contains(s, "glyph") {
		t.Fatalf("got warnings %q for a glyph, want none", got)
	}
	testkit.Mount(t, func(ctx context.Context) h.Node {
		return EmptyState(ctx, EmptyOpts{Title: kit.Lit("Nothing"), Icon: string(IconCheck)})
	})
	if s := strings.Join(got, " "); !strings.Contains(s, `Icon "check" is drawn as that word`) {
		t.Errorf("got warnings %q, want one about the icon name", got)
	}
}

func TestNavBarSaysWhetherItSticks(t *testing.T) {
	for _, sticky := range []bool{true, false} {
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return NavBar(ctx, NavBarOpts{Brand: kit.Lit("Site"), Sticky: sticky})
		})
		if got := strings.Contains(dom.HTML(), "data-navbar-sticky"); got != sticky {
			t.Errorf("Sticky %v: got data-navbar-sticky %v", sticky, got)
		}
	}
}
