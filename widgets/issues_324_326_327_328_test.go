//go:build !js || !wasm

package widgets

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestIssue324ToasterConcurrentShowAndDismissRaceFree(t *testing.T) {
	var toaster *Toaster
	testkit.Mount(t, func(ctx context.Context) h.Node {
		toaster = NewToaster(ctx, ToasterOpts{Max: 4})
		return toaster.Node(ctx)
	})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := range 60 {
			toaster.Show(Toast{ID: "t-" + strconv.Itoa(i%6), Title: kit.Lit("Hi")})
		}
	}()
	go func() {
		defer wg.Done()
		for i := range 60 {
			toaster.Dismiss("t-" + strconv.Itoa(i%6))
		}
	}()
	wg.Wait()
}

func TestIssue326CalendarMultiSelectAndOnPress(t *testing.T) {
	chosen := rx.NewEqual(map[string]bool{
		"2026-12-03": true,
		"2026-12-05": true,
	}, nil)
	var presses []CalendarPress
	month := rx.New("2026-12-01")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Calendar(ctx, CalendarOpts{
			Label: kit.Lit("Tx"),
			Month: month,
			Selected: func(tr *rx.Track, day a11y.CalendarDate) bool {
				return chosen.Get(tr)[day.ISO()]
			},
			OnPress: func(p CalendarPress) {
				presses = append(presses, p)
			},
		})
	})

	grid := dom.QueryAll(`[role="grid"]`)[0]
	if got, _ := grid.Attr("aria-multiselectable"); got != "true" {
		t.Errorf("aria-multiselectable got %q, want true", got)
	}
	if got := len(dom.QueryAll(`[aria-selected="true"]`)); got != 2 {
		t.Errorf("aria-selected count got %d, want 2", got)
	}

	cell := dom.QueryAll(`[data-date="2026-12-04"]`)[0]
	cell.DispatchEventData("keydown", testkit.EventData{Key: "Enter", CtrlKey: true, ShiftKey: true})
	if len(presses) != 1 || presses[0] != (CalendarPress{Date: "2026-12-04", Ctrl: true, Shift: true}) {
		t.Errorf("OnPress after keydown got %+v", presses)
	}

	if prevented := cell.DispatchEventData("mousedown", testkit.EventData{ShiftKey: true}); !prevented {
		t.Errorf("shift+mousedown should preventDefault to avoid text selection")
	}

	cell.Click()
	if len(presses) != 2 || presses[1].Date != "2026-12-04" {
		t.Errorf("OnPress after click got %+v", presses)
	}
}

func TestIssue327MatrixTableOptionsAndDangerDetailTone(t *testing.T) {
	rows := rx.NewEqual([]MatrixRow{{
		ID:    "food",
		Label: kit.Lit("Food"),
		Cells: []MatrixCell{
			{Text: "$540", Detail: "$40 over", Tone: ToneDanger},
			{Text: "$400", Detail: "ok"},
		},
	}}, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return MatrixTable(ctx, MatrixTableOpts{
			Label:           kit.Lit("Budgets"),
			Rows:            rows,
			FullHeight:      true,
			Compact:         true,
			ScrollToCurrent: true,
			Periods: []MatrixPeriod{
				{ID: "jan", Label: kit.Lit("Jan")},
				{ID: "feb", Label: kit.Lit("Feb"), Current: true},
			},
		})
	})

	grid := dom.QueryAll(`[role="grid"]`)[0]
	if got, _ := grid.Attr("data-full-height"); got != "true" {
		t.Errorf("data-full-height got %q, want true", got)
	}
	if got, _ := grid.Attr("data-compact"); got != "true" {
		t.Errorf("data-compact got %q, want true", got)
	}
	cells := dom.QueryAll(`[role="gridcell"]`)
	if txt := cells[0].Text(); strings.Contains(txt, "\u00d7") || !strings.Contains(txt, "\u25b2") {
		t.Errorf("danger cell text got %q, want triangle glyph without ×", txt)
	}
	detailDanger := dom.QueryAll(`[role="gridcell"] [data-tone="danger"]`)
	if len(detailDanger) != 1 || detailDanger[0].Text() != "$40 over" {
		t.Errorf("danger detail element missing tone: got %d matches", len(detailDanger))
	}
}

func TestIssue328CardHoverCardBreadcrumbsUseRouterLinkInHashMode(t *testing.T) {
	mux := router.New(router.WithHashMode())
	mux.Handle("/", func(ctx context.Context, _ *router.Context) h.Node {
		return h.Div(
			Card(ctx, CardOpts{Title: kit.Lit("Arch"), Href: "/uarch"}),
			HoverCard(ctx, HoverCardOpts{Label: kit.Lit("Peek"), Title: kit.Lit("Info"), Href: "/peek"}),
			Breadcrumbs(ctx, BreadcrumbsOpts{
				Items: []Crumb{
					{Label: kit.Lit("Home"), Href: "/home"},
					{Label: kit.Lit("Here")},
				},
			}),
		)
	})
	mux.Handle("/uarch", func(context.Context, *router.Context) h.Node { return h.Div(h.T("uarch")) })
	mux.Handle("/peek", func(context.Context, *router.Context) h.Node { return h.Div(h.T("peek")) })
	mux.Handle("/home", func(context.Context, *router.Context) h.Node { return h.Div(h.T("home")) })

	a := app.New(mux)
	env := testkit.New(t, testkit.WithApp(a), testkit.InitialURL("/"))
	dom := env.MountApp()
	want := map[string]bool{"#/uarch": false, "#/peek": false, "#/home": false}
	for _, a := range dom.QueryAll("a") {
		if href, ok := a.Attr("href"); ok {
			if _, tracked := want[href]; tracked {
				want[href] = true
			}
		}
	}
	for href, found := range want {
		if !found {
			t.Errorf("hash-mode link %q not found on rendered anchors", href)
		}
	}
}
