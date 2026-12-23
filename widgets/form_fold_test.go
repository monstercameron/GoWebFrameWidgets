//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func foldFields() []Field {
	return []Field{
		{Name: "title", Label: kit.Lit("Title"), Required: true},
		{Kind: FieldHeading, Label: kit.Lit("More"), Fold: true},
		{Name: "rate", Label: kit.Lit("Rate"), Required: true},
		{Name: "note", Label: kit.Lit("Note"), Hidden: func(*rx.Track, func(string) string) bool { return true }},
		{Kind: FieldHeading, Label: kit.Lit("Plain")},
		{Name: "owner", Label: kit.Lit("Owner"), Required: true},
		{Kind: FieldHeading, Label: kit.Lit("Last"), Fold: true},
		{Name: "tail", Label: kit.Lit("Tail"), Required: true},
	}
}

func TestFormFoldRendersButtonAndGroups(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		dom, _ := mountForm(t, formTestOptions{Fields: foldFields()})
		buttons := dom.QueryAll("h4 button")
		if len(buttons) != 2 || len(dom.QueryAll("h4")) != 3 {
			t.Fatalf("got %d fold buttons in %d headings, want 2 in 3", len(buttons), len(dom.QueryAll("h4")))
		}
		first, _ := buttons[0].Attr("aria-controls")
		if v, _ := buttons[0].Attr("aria-expanded"); v != "false" || first != "order-fold-1" {
			t.Errorf("got aria-expanded %q and aria-controls %q, want false and order-fold-1", v, first)
		}
		group := dom.QueryAll("#order-fold-1")
		if len(group) != 1 {
			t.Fatalf("got %d controlled groups, want 1", len(group))
		}
		if _, hidden := group[0].Attr("hidden"); !hidden {
			t.Error("got an open group, want the fold closed at first")
		}
		if len(dom.QueryAll("#order-fold-1 #order-rate")) != 1 || len(dom.QueryAll("#order-fold-1 #order-owner")) != 0 || len(dom.QueryAll("#order-fold-1 #order-note")) != 0 {
			t.Error("want rate inside the first fold, owner outside it and the hidden note not drawn")
		}
		if _, hidden := dom.QueryAll("#order-fold-6")[0].Attr("hidden"); !hidden || len(dom.QueryAll("#order-fold-6 #order-tail")) != 1 {
			t.Error("want the last section folded and holding tail")
		}
		buttons[0].Click()
		dom.Flush()
		if v, _ := buttons[0].Attr("aria-expanded"); v != "true" {
			t.Errorf("got aria-expanded %q after a click, want true", v)
		}
		if _, hidden := dom.QueryAll("#order-fold-1")[0].Attr("hidden"); hidden {
			t.Error("got a closed group after the click")
		}
	})
}

func TestFormFoldOpensForRejectedFields(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		open, last := rx.New(false), rx.New(false)
		fields := foldFields()
		fields[1].FoldOpen, fields[6].FoldOpen = open, last
		var invalid []string
		dom, model := mountForm(t, formTestOptions{ErrorSummary: true, Fields: fields, OnInvalid: func(n []string) { invalid = n },
			OnSubmit: func(context.Context, formTestValues) error { return nil }})
		dom.QueryAll("form")[0].Submit()
		synctest.Wait()
		dom.Flush()
		if !slices.Equal(invalid, []string{"title", "rate", "owner", "tail"}) {
			t.Fatalf("got invalid %v, want folded fields still validated", invalid)
		}
		if !open.Peek() || !last.Peek() {
			t.Errorf("got folds open=%v last=%v, want both opened by their rejected fields", open.Peek(), last.Peek())
		}
		if _, hidden := dom.QueryAll("#order-fold-1")[0].Attr("hidden"); hidden {
			t.Error("got a closed group, want it open so the message shows")
		}
		if !strings.Contains(dom.Text(), "Fields to fix: 4") {
			t.Errorf("got %q, want the summary to count the folded fields", dom.Text())
		}
		if model.Peek()["rate"] != "" {
			t.Error("want a folded field to keep its value in the model")
		}
	})
}

func TestFormFoldSummaryLinkOpensFold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		open := rx.New(false)
		fields := []Field{
			{Name: "title", Label: kit.Lit("Title"), Required: true},
			{Kind: FieldHeading, Label: kit.Lit("More"), Fold: true, FoldOpen: open},
			{Name: "rate", Label: kit.Lit("Rate"), Required: true},
		}
		dom, _ := mountForm(t, formTestOptions{ErrorSummary: true, Fields: fields})
		dom.QueryAll("form")[0].Submit()
		dom.Flush()
		open.Set(false)
		dom.Flush()
		var link = dom.QueryAll(`[role="alert"] button`)
		if len(link) != 2 {
			t.Fatalf("got %d summary links, want 2", len(link))
		}
		link[1].Click()
		dom.Flush()
		if !open.Peek() {
			t.Error("got a closed fold, want the summary link to open it")
		}
	})
}

func TestFormFoldAsyncErrorOpensFold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		open := rx.New(false)
		fields := []Field{
			{Name: "title", Label: kit.Lit("Title")},
			{Kind: FieldHeading, Label: kit.Lit("More"), Fold: true, FoldOpen: open},
			{Name: "rate", Label: kit.Lit("Rate")},
		}
		dom, _ := mountForm(t, formTestOptions{Fields: fields, OnSubmit: func(context.Context, formTestValues) error {
			return formFieldError{"rate": "Too high"}
		}})
		dom.QueryAll("form")[0].Submit()
		synctest.Wait()
		dom.Flush()
		if !open.Peek() {
			t.Error("got a closed fold, want the error from OnSubmit to open it")
		}
	})
}

type formFieldError map[string]string

func (e formFieldError) Error() string                  { return "rejected" }
func (e formFieldError) FieldErrors() map[string]string { return e }

func TestFormFoldProblems(t *testing.T) {
	o := FormOpts[formTestValues]{OnSubmit: func(context.Context, formTestValues) error { return nil }}
	o.Fields = []FormField[formTestValues]{{Field: Field{Name: "a", Label: kit.Lit("A"), Fold: true}}, {Field: Field{Kind: FieldHeading, Label: kit.Lit("H"), Fold: true}}}
	got := o.plain().problems()
	if len(got) != 1 || !strings.Contains(got[0], "Fields[0]") || !strings.Contains(got[0], "FieldHeading") {
		t.Errorf("got problems %q, want one naming Fields[0] and FieldHeading", got)
	}
}
