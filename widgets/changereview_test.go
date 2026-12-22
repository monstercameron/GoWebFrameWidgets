//go:build !js || !wasm

package widgets

import (
	"context"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func mountReview(t *testing.T, o ChangeReviewOpts) *testkit.TestDOM {
	t.Helper()
	o.Common.ID = "review"
	return testkit.Mount(t, func(ctx context.Context) h.Node { return ChangeReview(ctx, o) })
}

func category(id, title, before, after string) ProposedChange {
	return ProposedChange{ID: id, Title: kit.Lit(title), Fields: []ChangedField{{Name: kit.Lit("Category"), Before: kit.Lit(before), After: kit.Lit(after)}}}
}

func threeChanges() []ProposedChange {
	return []ProposedChange{category("aldi", "Aldi, Dec 19", "no category", "Groceries"), category("shell", "Shell, Dec 18", "Travel", "Fuel"), category("rent", "Rent, Dec 1", "Other", "Housing")}
}

func isDisabled(q *testkit.TestEl) bool {
	_, off := q.Attr("disabled")
	return off
}

// yesNo is the checkbox of the change with that title, or nil. testkit counts the
// drawn tick into a name, so the title is only part of it.
func yesNo(dom *testkit.TestDOM, title string) *testkit.TestEl {
	for _, box := range dom.QueryAll(`[role="checkbox"]`) {
		if strings.HasSuffix(box.Text(), title) {
			return box
		}
	}
	return nil
}

func TestChangeReviewLeavesOneOutWithOnePress(t *testing.T) {
	var applied []string
	excluded := chosen()
	dom := mountReview(t, ChangeReviewOpts{Changes: rx.Const(threeChanges()), Excluded: excluded, OnApply: func(ids []string) { applied = ids }})
	if got := len(dom.QueryAll(`[role="checkbox"][aria-checked="true"]`)); got != 3 {
		t.Fatalf("got %d changes chosen at first, want 3", got)
	}
	yesNo(dom, "Shell, Dec 18").Click()
	if got := excluded.Peek(); !slices.Equal(got, []string{"shell"}) {
		t.Fatalf("excluded = %q, want shell", got)
	}
	dom.Flush()
	if got := dom.ByRole("status").Text(); got != "2 of 3 chosen" {
		t.Errorf("status = %q, want 2 of 3 chosen", got)
	}
	dom.ByRole("button", "Make 2 changes").Click()
	if want := []string{"aldi", "rent"}; !slices.Equal(applied, want) {
		t.Fatalf("OnApply got %q, want %q", applied, want)
	}
	yesNo(dom, "Shell, Dec 18").Click()
	if got := excluded.Peek(); len(got) != 0 {
		t.Fatalf("excluded = %q after a second press, want none", got)
	}
}

func TestChangeReviewApplyButtonCountsAndIsDisabledAtZero(t *testing.T) {
	excluded := chosen()
	called := false
	dom := mountReview(t, ChangeReviewOpts{Changes: rx.Const(threeChanges()), Excluded: excluded, OnApply: func([]string) { called = true }})
	for _, tc := range []struct {
		excluded []string
		label    string
		disabled bool
	}{
		{nil, "Make 3 changes", false},
		{[]string{"aldi", "rent"}, "Make 1 change", false},
		{[]string{"aldi", "rent", "shell"}, "Make 0 changes", true},
		{[]string{"gone", "aldi", "gone"}, "Make 2 changes", false},
	} {
		excluded.Set(tc.excluded)
		dom.Flush()
		button := dom.ByRole("button", tc.label)
		if !button.Exists() {
			t.Fatalf("excluded %q: no button named %q in %q", tc.excluded, tc.label, dom.HTML())
		}
		if got := isDisabled(button); got != tc.disabled {
			t.Errorf("excluded %q: disabled = %t, want %t", tc.excluded, got, tc.disabled)
		}
		if tc.disabled {
			button.Click()
			if called {
				t.Error("the disabled button called OnApply")
			}
		}
	}
}

func TestChangeReviewKeepsExcludedIDsThatAreNotInTheList(t *testing.T) {
	changes := rx.NewEqual(threeChanges(), func(a, b []ProposedChange) bool { return false })
	excluded := chosen("shell", "gone")
	dom := mountReview(t, ChangeReviewOpts{Changes: changes.Get, Excluded: excluded, OnApply: func([]string) {}})
	changes.Set(threeChanges()[:1])
	dom.Flush()
	if got := dom.ByRole("status").Text(); got != "1 of 1 chosen" {
		t.Errorf("status = %q without shell, want 1 of 1 chosen", got)
	}
	yesNo(dom, "Aldi, Dec 19").Click()
	if got, want := excluded.Peek(), []string{"shell", "gone", "aldi"}; !slices.Equal(got, want) {
		t.Fatalf("excluded = %q, want %q", got, want)
	}
	changes.Set(threeChanges())
	dom.Flush()
	if state, _ := yesNo(dom, "Shell, Dec 18").Attr("aria-checked"); state != "false" {
		t.Errorf("shell came back with aria-checked = %q, want false", state)
	}
}

func TestChangeReviewProblemIsShownAndNotSelectable(t *testing.T) {
	list := threeChanges()
	list[1].Problem = kit.Lit("The record was deleted.")
	changes := rx.NewEqual(list, func(a, b []ProposedChange) bool { return false })
	var applied []string
	dom := mountReview(t, ChangeReviewOpts{Changes: changes.Get, OnApply: func(ids []string) { applied = ids }})
	if yesNo(dom, "Shell, Dec 18") != nil {
		t.Error("a change with a Problem has a checkbox")
	}
	for _, want := range []string{"Shell, Dec 18", "The record was deleted.", "Fuel"} {
		if !strings.Contains(dom.HTML(), want) {
			t.Errorf("got %q, want it to show %q", dom.HTML(), want)
		}
	}
	if got := dom.ByRole("status").Text(); got != "2 of 2 chosen" {
		t.Errorf("status = %q, want 2 of 2 chosen", got)
	}
	dom.ByRole("button", "Make 2 changes").Click()
	if want := []string{"aldi", "rent"}; !slices.Equal(applied, want) {
		t.Errorf("OnApply got %q, want %q", applied, want)
	}
	changes.Set(threeChanges())
	dom.Flush()
	if yesNo(dom, "Shell, Dec 18") == nil {
		t.Error("no checkbox after the Problem went away")
	}
}

func TestChangeReviewBeforeAndAfterAreWordsThatDescribeTheCheckbox(t *testing.T) {
	list := threeChanges()[:1]
	list[0].Fields = append(list[0].Fields, ChangedField{Name: kit.Lit("Note"), After: kit.Lit("Weekly shop")})
	dom := mountReview(t, ChangeReviewOpts{Changes: rx.Const(list), OnApply: func([]string) {}})
	id, _ := yesNo(dom, "Aldi, Dec 19").Attr("aria-describedby")
	body := dom.QueryAll("#" + id)
	if id == "" || len(body) != 1 {
		t.Fatalf("aria-describedby = %q matches %d elements, want 1", id, len(body))
	}
	text := strings.Join(strings.Fields(body[0].Text()), " ")
	for _, want := range []string{"Category Before: no category \u2192 After: Groceries", "Note Before: empty \u2192 After: Weekly shop"} {
		if !strings.Contains(text, want) {
			t.Errorf("got %q, want it to contain %q", text, want)
		}
	}
	if !strings.Contains(dom.HTML(), `aria-hidden="true">`) {
		t.Errorf("got %q, want the arrow hidden from assistive technology", dom.HTML())
	}
}

func TestChangeReviewFollowsANewVersionOfAChange(t *testing.T) {
	changes := rx.NewEqual(threeChanges(), func(a, b []ProposedChange) bool { return false })
	dom := mountReview(t, ChangeReviewOpts{Changes: changes.Get, OnApply: func([]string) {}})
	next := threeChanges()
	next[0] = category("aldi", "Aldi, Dec 20", "no category", "Household")
	next[0].Detail = kit.Lit("From the import")
	changes.Set(next)
	dom.Flush()
	html := dom.HTML()
	for _, want := range []string{"Aldi, Dec 20", "Household", "From the import"} {
		if !strings.Contains(html, want) {
			t.Errorf("got %q, want it to contain %q", html, want)
		}
	}
	if strings.Contains(html, "Groceries") {
		t.Error("the old value is still shown")
	}
}

func TestChangeReviewRejectAll(t *testing.T) {
	if mountReview(t, ChangeReviewOpts{Changes: rx.Const(threeChanges())}).ByRole("button", "Reject all").Exists() {
		t.Error("Reject all shows without OnReject")
	}
	rejected := 0
	dom := mountReview(t, ChangeReviewOpts{Changes: rx.Const(threeChanges()), OnReject: func() { rejected++ }})
	dom.ByRole("button", "Reject all").Click()
	if rejected != 1 {
		t.Errorf("OnReject ran %d times, want 1", rejected)
	}
}

func TestChangeReviewWithNothingToReview(t *testing.T) {
	for name, changes := range map[string]rx.Getter[[]ProposedChange]{"nil": nil, "empty": rx.Const([]ProposedChange{})} {
		t.Run(name, func(t *testing.T) {
			dom := mountReview(t, ChangeReviewOpts{Changes: changes, OnReject: func() {}})
			if !strings.Contains(dom.HTML(), "No changes to review") {
				t.Errorf("got %q, want it to say there is nothing", dom.HTML())
			}
			for _, label := range []string{"Reject all", "Make 0 changes"} {
				if !isDisabled(dom.ByRole("button", label)) {
					t.Errorf("%s is enabled, want it disabled", label)
				}
			}
		})
	}
}

func TestChangeReviewDisabledLocksEverything(t *testing.T) {
	dom := mountReview(t, ChangeReviewOpts{Common: kit.Common{Disabled: rx.Const(true)}, Changes: rx.Const(threeChanges()), OnReject: func() {}, OnApply: func([]string) {}})
	if got := len(dom.QueryAll("button")) - len(dom.QueryAll("button[disabled]")); got != 0 {
		t.Errorf("%d buttons are enabled, want none", got)
	}
}

func TestChangeReviewApplyWords(t *testing.T) {
	dom := mountReview(t, ChangeReviewOpts{Changes: rx.Const(threeChanges()), Apply: func(n int) kit.Text { return kit.Lit(strings.Repeat("x", n) + " go") }})
	if !dom.ByRole("button", "xxx go").Exists() {
		t.Fatalf("got %q, want the Apply words", dom.HTML())
	}
}

func TestChangeReviewApplyPlurals(t *testing.T) {
	many := func(n int) []ProposedChange {
		out := make([]ProposedChange, n)
		for i := range out {
			id := strings.Repeat("i", i+1)
			out[i] = category(id, id, "a", "b")
		}
		return out
	}
	for _, tc := range []struct {
		locale string
		count  int
		want   string
	}{
		{"en", 1, "Make 1 change"}, {"en", 11, "Make 11 changes"},
		{"es", 1, "Hacer 1 cambio"}, {"es", 11, "Hacer 11 cambios"},
		{"ar", 0, "لا تغييرات لإجرائها"}, {"ar", 1, "إجراء تغيير واحد"}, {"ar", 2, "إجراء تغييرين"},
		{"ar", 3, "إجراء 3 تغييرات"}, {"ar", 11, "إجراء 11 تغييرًا"}, {"ar", 100, "إجراء 100 تغيير"},
	} {
		b := i18n.NewBundle("en")
		messages := maps.Clone(kit.Catalog(tc.locale))
		maps.Copy(messages, Catalog(tc.locale))
		b.AddCatalog(tc.locale, i18n.Catalog{Messages: messages, Plurals: Plurals(tc.locale)})
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return ChangeReview(i18n.WithBundle(i18n.WithLocale(ctx, tc.locale), b), ChangeReviewOpts{Changes: rx.Const(many(tc.count))})
		})
		if !dom.ByRole("button", tc.want).Exists() {
			t.Errorf("%s with %d: no button named %q", tc.locale, tc.count, tc.want)
		}
	}
}

func TestChangeReviewProblems(t *testing.T) {
	if got := (ChangeReviewOpts{Changes: rx.Const(threeChanges()), OnApply: func([]string) {}}).problems(); len(got) != 0 {
		t.Errorf("got problems %q for a correct use, want none", got)
	}
	got := append(ChangeReviewOpts{}.problems(), ChangeReviewOpts{Changes: rx.Const([]ProposedChange{{ID: "a"}, {ID: "a"}})}.problems()...)
	for _, want := range []string{"Changes is nil", "OnApply is nil", `"a" has no Title`, `"a" has no Fields`, "needs its own ID"} {
		if !slices.ContainsFunc(got, func(p string) bool { return strings.Contains(p, want) }) {
			t.Errorf("got problems %q, want one containing %q", got, want)
		}
	}
}

func TestChangeReviewCatalogIsTranslated(t *testing.T) {
	en := ChangeReviewCatalog("en")
	for _, locale := range []string{"es", "ar"} {
		catalog := ChangeReviewCatalog(locale)
		for key := range en {
			if catalog[key] == "" || catalog[key] == en[key] {
				t.Errorf("%s: %s is %q, want a translation", locale, key, catalog[key])
			}
		}
	}
}

// Proposals come from outside, so an ID can be there twice, also after the first
// render. The page stays up, and what is applied is what is shown.
func TestChangeReviewLeavesOutARepeatedID(t *testing.T) {
	changes := rx.NewEqual([]ProposedChange(nil), func(a, b []ProposedChange) bool { return false })
	var applied []string
	dom := mountReview(t, ChangeReviewOpts{Changes: changes.Get, OnApply: func(ids []string) { applied = ids }})
	changes.Set([]ProposedChange{category("a", "First", "x", "y"), category("a", "Second", "x", "z"), category("b", "Third", "x", "y")})
	dom.Flush()
	if got := len(dom.QueryAll("li")); got != 2 {
		t.Fatalf("rows: got %d, want 2", got)
	}
	if got := dom.Text(); !strings.Contains(got, "First") || strings.Contains(got, "Second") {
		t.Errorf("got %q, want the first change with the ID and not the second", got)
	}
	buttons := dom.QueryAll("button")
	apply := buttons[len(buttons)-1]
	if got := apply.Text(); got != "Make 2 changes" {
		t.Errorf("apply button: got %q, want %q", got, "Make 2 changes")
	}
	apply.Click()
	if want := []string{"a", "b"}; !slices.Equal(applied, want) {
		t.Errorf("applied: got %v, want %v", applied, want)
	}
}
