package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

type allocationDemo struct {
	ID     int
	Name   string
	Amount string
}

// repeaterLab demonstrates controlled changes and callbacks.
func repeaterLab() *lab {
	return widgetLab("input", "repeater", "Repeater", []*param{
		toggle("blocked", "Unallocated balance", true),
	}, func(ctx context.Context, l *lab) h.Node {
		rows := rx.NewKeyedList([]allocationDemo{{ID: 1, Name: "Rent", Amount: "720"}, {ID: 2, Name: "Utilities", Amount: "85"}, {ID: 3, Name: "Food", Amount: "160"}}, func(row allocationDemo) int { return row.ID })
		nextID := rx.New(4)
		blocked := l.b("blocked")
		return wide(widgets.Repeater(ctx, widgets.RepeaterOpts[int, allocationDemo]{
			Common: demo(l), Items: rows, Key: func(row allocationDemo) int { return row.ID }, New: func() allocationDemo {
				id := nextID.Peek()
				nextID.Set(id + 1)
				return allocationDemo{ID: id, Name: "New allocation"}
			},
			Render: func(ctx context.Context, row widgets.RepeaterRow[int, allocationDemo]) h.Node {
				item := row.Value.Peek()
				name, amount := rx.New(item.Name), rx.New(item.Amount)
				rx.WatchSync(ctx, func(t *rx.Track) {
					fresh := row.Value.Get(t)
					if name.Peek() != fresh.Name {
						name.Set(fresh.Name)
					}
					if amount.Peek() != fresh.Amount {
						amount.Set(fresh.Amount)
					}
				})
				return h.Div(
					kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "allocation-name-" + strconv.Itoa(row.Key), Disabled: row.ReadOnly}, Label: kit.Lit("Allocation"), Value: name, OnInput: func(v string) { rows.UpdateKey(row.Key, func(next *allocationDemo) { next.Name = v }) }}),
					kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "allocation-amount-" + strconv.Itoa(row.Key), Disabled: row.ReadOnly}, Label: kit.Lit("Amount"), Value: amount, Kind: kit.KindNumber,
						Invalid: func(t *rx.Track) bool { return !row.Error(t).Zero() }, Error: kit.Fn(func(t *rx.Track) string { return row.Error(t).Getter(ctx)(t) }),
						OnInput: func(v string) { rows.UpdateKey(row.Key, func(next *allocationDemo) { next.Amount = v }) }}),
				)
			}, Validate: func(row allocationDemo) kit.Text {
				if row.Amount == "" {
					return kit.Lit("Enter an amount.")
				}
				return kit.Text{}
			},
			Min: 1, Max: 5, Summary: kit.Lit("Three example allocations; the remainder is supplied by the application."),
			Error: kit.Fn(func(*rx.Track) string {
				if blocked {
					return "$35.00 remains unallocated. Resolve the balance before submitting."
				}
				return ""
			}),
			Blocked: func(*rx.Track) bool { return blocked }, SubmitLabel: kit.Lit("Save allocations"), OnSubmit: func() {},
		}))
	}, func(t *rx.Track, l *lab) string {
		g := sourceFor(t, l)
		g.add("Items", "splits")
		g.add("Key", "func(row Split) int { return row.ID }")
		g.add("New", "func() Split { return Split{ID: nextID()} }")
		g.add("Render", "renderSplit")
		g.add("Validate", "validateSplit")
		g.add("Min", "1")
		g.add("Max", "5")
		g.add("Error", `kit.Lit("$35.00 remains unallocated.")`)
		g.add("Blocked", "func(t *rx.Track) bool { return unallocated.Get(t) > 0 }")
		g.add("OnSubmit", "saveSplits")
		return g.call("Repeater", "RepeaterOpts[int, Split]")
	})
}

// editablePanelLab demonstrates controlled changes and callbacks.
func editablePanelLab() *lab {
	return widgetLab("input", "editablepanel", "EditablePanel", []*param{
		toggle("dirty", "Unsaved changes", true), toggle("compact", "Compact drawer", false),
	}, func(ctx context.Context, l *lab) h.Node {
		committed := "A synthetic transaction memo"
		value := rx.New(committed)
		dirty := rx.New(false)
		saved := rx.New(false)
		return wide(widgets.EditablePanel(ctx, widgets.EditablePanelOpts{
			Common: demo(l), Title: kit.Lit("Memo"), Dirty: func(t *rx.Track) bool { return dirty.Get(t) || l.bT(t, "dirty") && !saved.Get(t) }, Compact: func(t *rx.Track) bool { return l.bT(t, "compact") }, ConfirmDiscard: true,
			Summary: func(ctx context.Context) h.Node { return h.P(h.T(committed)) },
			Editor: func(ctx context.Context) h.Node {
				return kit.TextField(ctx, kit.TextFieldOpts{Common: l.common(), Label: kit.Lit("Transaction memo"), Value: value, OnInput: func(string) { saved.Set(false); dirty.Set(true) }})
			},
			OnSave: func() bool {
				committed = value.Peek()
				dirty.Set(false)
				saved.Set(true)
				return true
			},
			OnCancel: func() {
				value.Set(committed)
				dirty.Set(false)
				saved.Set(true)
			},
		}))
	}, func(t *rx.Track, l *lab) string {
		g := sourceFor(t, l)
		g.add("Title", `kit.Lit("Memo")`)
		g.add("Summary", `func(ctx context.Context) h.Node { return summary(ctx) }`)
		g.add("Editor", `func(ctx context.Context) h.Node { return editor(ctx) }`)
		if g.has("dirty") {
			g.add("Dirty", "func(t *rx.Track) bool { return dirty.Get(t) }")
		}
		if g.has("compact") {
			g.add("Compact", "func(t *rx.Track) bool { return compact.Get(t) }")
		}
		g.add("ConfirmDiscard", "true")
		g.add("OnSave", "func() bool { return saveDraft() == nil }")
		g.add("OnCancel", "restoreDraft")
		return g.call("EditablePanel", "EditablePanelOpts")
	})
}

func repeaterRef() []refRow {
	return []refRow{
		{"Items", "*rx.KeyedList[K, T]", "required", "Ordered rows. Stable keys preserve row state, errors and focus as other rows move.", ""},
		{"Key", "func(T) K", "required", "Returns each row's stable key.", ""},
		{"Render", "func(context.Context, RepeaterRow[K, T]) h.Node", "required", "Builds a row from its reactive value and index, validation message, read-only state, and row actions. Use ErrorID for aria-describedby when Error is non-empty.", ""},
		{"New", "func() T", "nil", "Creates a row when Add is available.", ""},
		{"Validate", "func(T) kit.Text", "nil", "Returns the row's error; domain rules and allocation math stay with the application.", ""},
		{"Summary", "kit.Text", "none", "Summary or aggregate status below the rows.", ""},
		{"Error", "kit.Text", "none", "Aggregate message, such as an unallocated balance; pair it with Blocked to prevent submission.", ""},
		{"AddLabel", "kit.Text", "localized", "Add-row button label.", ""},
		{"RemoveLabel", "func(K) kit.Text", "localized", "Optional per-row remove label.", ""},
		{"SubmitLabel", "kit.Text", "localized", "Submit button label when OnSubmit is set.", ""},
		{"Min", "int", "0", "Minimum row count; prevents removal below this count and blocks submit below it.", ""},
		{"Max", "int", "0 (unlimited)", "Maximum row count; hides Add when reached.", ""},
		{"ReadOnly", "rx.Getter[bool]", "nil", "Disables row actions, Add and Submit while true.", ""},
		{"Blocked", "rx.Getter[bool]", "nil", "External condition that disables Submit.", ""},
		{"OnSubmit", "func()", "nil", "Runs only when count, row validation and Blocked permit submission.", ""},
		{"OnAdd", "func(T)", "nil", "Called after a row is added.", ""},
		{"OnRemove", "func(K, T)", "nil", "Called with the stable key and removed value.", ""},
		{"OnMove", "func(K, int)", "nil", "Called with the stable key and new index.", ""},
	}
}

func editablePanelRef() []refRow {
	return []refRow{
		{"Title", "kit.Text", "required", "The single accessible heading shared by summary and editor.", ""},
		{"Summary", "func(context.Context) h.Node", "required", "Read-only summary content.", ""},
		{"Editor", "func(context.Context) h.Node", "required", "Draft-preserving editor content; only one editor is mounted at a time.", ""},
		{"Editing", "*rx.Signal[bool]", "nil (internal)", "Controlled editing state.", ""},
		{"Dirty", "rx.Getter[bool]", "nil", "Reports draft changes and gates discard confirmation.", ""},
		{"Pending", "rx.Getter[bool]", "nil", "Disables Save and Cancel and marks Save busy.", ""},
		{"Compact", "rx.Getter[bool]", "nil", "Shows the editor in a framework Drawer when true.", ""},
		{"Error", "kit.Text", "none", "Save failure displayed beside the preserved draft.", ""},
		{"EditLabel", "kit.Text", "localized", "Button label that opens the editor.", ""},
		{"EditLeading", "func(context.Context) h.Node", "nil", "Icon before EditLabel, hidden from assistive tech.", ""},
		{"SaveLabel", "kit.Text", "localized", "Save button label.", ""},
		{"SaveLeading", "func(context.Context) h.Node", "nil", "Icon before SaveLabel, hidden from assistive tech.", ""},
		{"CancelLabel", "kit.Text", "localized", "Cancel button label.", ""},
		{"CancelLeading", "func(context.Context) h.Node", "nil", "Icon before CancelLabel, hidden from assistive tech.", ""},
		{"ConfirmDiscard", "bool", "false", "Ask before discarding a dirty draft.", ""},
		{"ConfirmDiscardLabel", "kit.Text", "localized", "Confirmation prompt for a dirty draft.", ""},
		{"KeepEditingLabel", "kit.Text", "localized", "Action that dismisses the confirmation and returns focus to the editor.", ""},
		{"OnSave", "func() bool", "nil", "Returns true only when saving succeeded; false keeps the draft open.", ""},
		{"OnCancel", "func()", "nil", "Called when a clean draft is canceled or discard is confirmed.", ""},
		{"OnDiscard", "func()", "nil", "Called only after dirty discard is confirmed.", ""},
	}
}
