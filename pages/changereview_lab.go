package pages

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func changeReviewLab() *lab {
	params := []*param{
		content("label", "Label", "Suggested categories"),
		content("problem", "Problem (last change)", "This record was deleted."),
		toggle("excluded", "Excluded (one left out)", true),
		toggle("apply", "Apply (own words)", false),
	}
	return widgetLab("data", "changereview", "ChangeReview", events(params, "OnApply", "OnReject"),
		func(ctx context.Context, l *lab) h.Node {
			field := func(name, before, after string) widgets.ChangedField {
				f := widgets.ChangedField{Name: kit.Lit(name), After: kit.Lit(after)}
				if before != "" {
					f.Before = kit.Lit(before)
				}
				return f
			}
			changes := []widgets.ProposedChange{
				{ID: "aldi", Title: kit.Lit("Aldi, Dec 19"), Detail: kit.Lit("Matches 14 earlier records"), Fields: []widgets.ChangedField{field("Category", "", "Groceries")}},
				{ID: "shell", Title: kit.Lit("Shell, Dec 18"), Fields: []widgets.ChangedField{field("Category", "Travel", "Fuel"), field("Note", "Card 204", "Company car")}},
				{ID: "rent", Title: kit.Lit("Rent, Dec 1"), Fields: []widgets.ChangedField{field("Category", "Other", "Housing")}, Problem: l.text("problem")},
			}
			excluded := rx.NewEqual([]string(nil), slices.Equal[[]string])
			if l.b("excluded") {
				excluded.Set([]string{"shell"})
			}
			o := widgets.ChangeReviewOpts{Common: demo(l), Label: l.text("label"), Changes: rx.Const(changes), Excluded: excluded, OnApply: func([]string) {}}
			if l.b("apply") {
				o.Apply = func(count int) kit.Text { return kit.Lit("Set categories (" + strconv.Itoa(count) + ")") }
			}
			if l.b("onApply") {
				o.OnApply = func(ids []string) { l.logf("OnApply(" + strconv.Quote(strings.Join(ids, ",")) + ")") }
			}
			if l.b("onReject") {
				o.OnReject = func() { l.logf("OnReject()") }
			}
			return wide(widgets.ChangeReview(ctx, o))
		},
		func(t *rx.Track, l *lab) string {
			g := sourceFor(t, l)
			g.str("label", "Label")
			problem := ""
			if v := g.val("problem"); v != "" {
				problem = ", Problem: " + quote(v)
			}
			g.add("Changes", `rx.Const([]widgets.ProposedChange{
		{ID: "aldi", Title: kit.Lit("Aldi, Dec 19"), Detail: kit.Lit("Matches 14 earlier records"), Fields: []widgets.ChangedField{{Name: kit.Lit("Category"), After: kit.Lit("Groceries")}}},
		{ID: "shell", Title: kit.Lit("Shell, Dec 18"), Fields: []widgets.ChangedField{{Name: kit.Lit("Category"), Before: kit.Lit("Travel"), After: kit.Lit("Fuel")}, {Name: kit.Lit("Note"), Before: kit.Lit("Card 204"), After: kit.Lit("Company car")}}},
		{ID: "rent", Title: kit.Lit("Rent, Dec 1"), Fields: []widgets.ChangedField{{Name: kit.Lit("Category"), Before: kit.Lit("Other"), After: kit.Lit("Housing")}}`+problem+`},
	})`)
			if g.has("excluded") {
				g.add("Excluded", "excluded // the IDs left out, such as shell")
			}
			if g.has("apply") {
				g.add("Apply", `func(count int) kit.Text { return kit.Lit("Set categories (" + strconv.Itoa(count) + ")") }`)
			}
			g.on("OnApply", "func(ids []string) { /* make these changes, then take them out of Changes */ }")
			g.on("OnReject", "func() { /* drop every change */ }")
			return g.call("ChangeReview", "ChangeReviewOpts")
		})
}

// changeReviewRef documents every ChangeReviewOpts field.
func changeReviewRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "Proposed changes", "Names the group.", "label"},
		{"Changes", "rx.Getter[[]widgets.ProposedChange]", "none (says there is nothing to review)", "ID, Title, Detail, Fields (Name, Before and After) and Problem. A change with a Problem is shown and cannot be chosen; an unset Before or After reads \"empty\".", "problem"},
		{"Excluded", "*rx.Signal[[]string]", "nil (kept inside)", "IDs of the changes left out. An ID that is not in Changes is ignored and kept.", "excluded"},
		{"Apply", "func(count int) kit.Text", "Make {count} changes", "The words of the apply button, given how many changes are left. The button is disabled at zero.", "apply"},
		{"OnApply", "func(ids []string)", "nil", "The apply button was pressed, with the IDs left, in the order of Changes.", "onApply"},
		{"OnReject", "func()", "nil (no button)", "Reject all was pressed.", "onReject"},
	}
}
