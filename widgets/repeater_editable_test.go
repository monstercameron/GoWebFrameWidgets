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

type repeaterTestRow struct {
	ID    int
	Value string
}

func TestRepeaterKeepsKeyedRowsAndBlocksSubmission(t *testing.T) {
	rows := rx.NewKeyedList([]repeaterTestRow{{ID: 1, Value: "A"}, {ID: 2, Value: ""}, {ID: 3, Value: "C"}}, func(row repeaterTestRow) int { return row.ID })
	blocked := rx.New(true)
	submits := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Repeater(ctx, RepeaterOpts[int, repeaterTestRow]{
			Common: kit.Common{ID: "repeat"}, Items: rows, Key: func(row repeaterTestRow) int { return row.ID }, Min: 1, Max: 4,
			New: func() repeaterTestRow { return repeaterTestRow{ID: 4} }, Validate: func(row repeaterTestRow) kit.Text {
				if row.Value == "" {
					return kit.Lit("Value is required.")
				}
				return kit.Text{}
			},
			Render: func(ctx context.Context, row RepeaterRow[int, repeaterTestRow]) h.Node {
				return h.Input(h.ID("row-"+strconv.Itoa(row.Key)), h.Type("text"), h.Value(row.Value.Peek().Value), h.OnInput(func(e h.Event) {
					rows.UpdateKey(row.Key, func(next *repeaterTestRow) { next.Value = e.Value() })
				}))
			}, Blocked: blocked.Get, Error: kit.Fn(func(t *rx.Track) string {
				if blocked.Get(t) {
					return "Balance remains."
				}
				return ""
			}),
			OnSubmit: func() { submits++ },
		})
	})

	if got := dom.QueryAll(`#repeat [role="alert"]`); len(got) != 2 {
		t.Fatalf("validation and external errors = %d, want 2", len(got))
	}
	inputs := dom.QueryAll(`#repeat input`)
	testkit.NewUser(dom.Env()).Click(inputs[1])
	dom.QueryAll(`#repeat button`)[5].Click()
	dom.Flush()
	if got, want := rows.PeekAll(), []repeaterTestRow{{1, "A"}, {3, "C"}}; !equalRepeaterRows(got, want) {
		t.Fatalf("rows after remove = %v, want %v", got, want)
	}
	rows.Append(repeaterTestRow{ID: 2, Value: ""})
	dom.Flush()
	testkit.NewUser(dom.Env()).Click(dom.QueryAll("#row-2")[0])
	if !rows.MoveKey(3, 0) {
		t.Fatal("MoveKey returned false")
	}
	dom.Flush()
	if got, want := dom.FocusedID(), "row-2"; got != want {
		t.Fatalf("focused row after reorder = %q, want %q", got, want)
	}
	if got, want := rows.PeekAll(), []repeaterTestRow{{3, "C"}, {1, "A"}, {2, ""}}; !equalRepeaterRows(got, want) {
		t.Fatalf("rows after restore and move = %v, want %v", got, want)
	}
	if got := len(dom.QueryAll(`#row-2`)); got != 1 {
		t.Fatalf("restored row control count = %d, want 1", got)
	}
	if got := len(dom.QueryAll(`#repeat [data-row] [role="alert"]`)); got != 1 {
		t.Fatalf("restored row validation messages = %d, want 1", got)
	}
	dom.QueryAll(`#repeat button`)[len(dom.QueryAll(`#repeat button`))-1].Click()
	if submits != 0 {
		t.Fatalf("blocked submit count = %d, want 0", submits)
	}
	blocked.Set(false)
	dom.Flush()
	dom.QueryAll(`#row-2`)[0].Input("B")
	dom.Flush()
	if got := len(dom.QueryAll(`#repeat [data-row] [role="alert"]`)); got != 0 {
		t.Fatalf("row validation messages after correction = %d, want 0", got)
	}
	dom.QueryAll(`#repeat button`)[len(dom.QueryAll(`#repeat button`))-1].Click()
	if submits != 1 {
		t.Fatalf("submit count = %d, want 1", submits)
	}
}

func equalRepeaterRows(a, b []repeaterTestRow) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestEditablePanelPreservesFailedDraftAndReturnsFocus(t *testing.T) {
	draft, dirty := rx.New("original"), rx.New(false)
	editing := rx.New(false)
	saveOK := false
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return EditablePanel(ctx, EditablePanelOpts{Common: kit.Common{ID: "edit"}, Title: kit.Lit("Memo"), Editing: editing, Dirty: dirty.Get, ConfirmDiscard: true,
			Summary: func(ctx context.Context) h.Node { return h.P(h.Text(draft.Get)) },
			Editor: func(ctx context.Context) h.Node {
				return h.Input(h.ID("memo"), h.Type("text"), h.BindValue(draft), h.OnInput(func(h.Event) { dirty.Set(true) }))
			},
			Error: kit.Fn(func(*rx.Track) string {
				if !saveOK {
					return "Save failed; draft kept."
				}
				return ""
			}),
			OnSave: func() bool { return saveOK }, OnCancel: func() { draft.Set("original"); dirty.Set(false) },
		})
	})
	open := dom.QueryAll("#edit-trigger")[0]
	open.Click()
	dom.Flush()
	if got, want := dom.FocusedID(), "edit-editor"; got != want {
		t.Fatalf("focus after open = %q, want editor ID %q", got, want)
	}
	dom.QueryAll("#memo")[0].Input("draft text")
	dom.QueryAll("#edit-save")[0].Click()
	dom.Flush()
	if got := draft.Peek(); got != "draft text" || !editing.Peek() {
		t.Fatalf("failed save draft/state = %q/%t, want preserved/true", got, editing.Peek())
	}
	dom.QueryAll("#edit-cancel")[0].Click()
	dom.Flush()
	if got := len(dom.QueryAll("#edit-confirm-discard")); got != 1 {
		t.Fatalf("dirty cancel prompts = %d, want 1", got)
	}
	dom.QueryAll("#edit-keep")[0].Click()
	dom.Flush()
	dom.QueryAll("#edit-cancel")[0].Click()
	dom.Flush()
	dom.QueryAll("#edit-discard")[0].Click()
	dom.Flush()
	if got, want := draft.Peek(), "original"; got != want {
		t.Fatalf("draft after confirmed cancel = %q, want %q", got, want)
	}
	if got, want := dom.FocusedID(), "edit-trigger"; got != want {
		t.Fatalf("focus after cancel = %q, want panel trigger ID %q", got, want)
	}
}
