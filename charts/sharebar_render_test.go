//go:build !js || !wasm

package charts

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// renderShareBar mounts a ShareBar and returns its markup.
func renderShareBar(t *testing.T, o func(ctx context.Context) ShareBarOpts) string {
	t.Helper()
	return testkit.Mount(t, func(ctx context.Context) h.Node { return ShareBar(ctx, o(ctx)) }).HTML()
}

func threeEqualShares() []Share {
	return []Share{
		{ID: "food", Label: kit.Lit("Food"), Value: 1},
		{ID: "rent", Label: kit.Lit("Rent"), Value: 1, Tone: ToneWarning},
		{ID: "gift", Label: kit.Lit("Gift"), Value: 1},
	}
}

func TestShareBarLegendCarriesNameTextAndWholePercentage(t *testing.T) {
	html := renderShareBar(t, func(context.Context) ShareBarOpts {
		return ShareBarOpts{Label: kit.Lit("Spend"), Shares: rx.Const(threeEqualShares())}
	})
	for _, want := range []string{"<ul", `role="list"`, "Food: 1, 34%", "Rent: 1, 33%", "Gift: 1, 33%"} {
		if !strings.Contains(html, want) {
			t.Errorf("markup lacks %q", want)
		}
	}
	if strings.Contains(html, "<button") {
		t.Error("entries are buttons without OnPick, want plain text")
	}
}

func TestShareBarStripIsHiddenFromScreenReaders(t *testing.T) {
	html := renderShareBar(t, func(context.Context) ShareBarOpts {
		return ShareBarOpts{Label: kit.Lit("Spend"), Shares: rx.Const(threeEqualShares())}
	})
	if !strings.Contains(html, `aria-hidden="true"><span`) {
		t.Errorf("the strip is not aria-hidden: %s", html)
	}
	if !strings.Contains(html, `data-tone="warning"`) {
		t.Error("a Tone is not drawn on its part")
	}
}

func TestShareBarOnPickMakesEntriesButtons(t *testing.T) {
	html := renderShareBar(t, func(context.Context) ShareBarOpts {
		return ShareBarOpts{Label: kit.Lit("Spend"), Shares: rx.Const(threeEqualShares()), OnPick: func(string) {}}
	})
	if got := strings.Count(html, "<button"); got != 3 {
		t.Errorf("got %d buttons, want one for each part", got)
	}
	if !strings.Contains(html, "Rent: 1, 33%") {
		t.Error("a button's name lacks the share's text")
	}
}

func TestShareBarTextReplacesFormattedValue(t *testing.T) {
	html := renderShareBar(t, func(context.Context) ShareBarOpts {
		return ShareBarOpts{Label: kit.Lit("Spend"), Shares: rx.Const([]Share{{ID: "rent", Label: kit.Lit("Rent"), Value: 1200, Text: kit.Lit("$1,200")}})}
	})
	if !strings.Contains(html, "Rent: $1,200, 100%") {
		t.Errorf("Text does not replace the value in the legend: %s", html)
	}
}

func TestShareBarCountsBadValuesAsZero(t *testing.T) {
	html := renderShareBar(t, func(context.Context) ShareBarOpts {
		return ShareBarOpts{Label: kit.Lit("Spend"), Shares: rx.Const([]Share{
			{ID: "rent", Label: kit.Lit("Rent"), Value: 3},
			{ID: "bad", Label: kit.Lit("Bad"), Value: math.NaN()},
			{ID: "neg", Label: kit.Lit("Negative"), Value: -2},
		})}
	})
	for _, want := range []string{"Rent: 3, 100%", "Bad: 0, 0%", "Negative: 0, 0%"} {
		if !strings.Contains(html, want) {
			t.Errorf("markup lacks %q", want)
		}
	}
}

func TestShareBarEmptyStateForNoOrZeroShares(t *testing.T) {
	for name, shares := range map[string][]Share{
		"no shares": nil,
		"all zero":  {{ID: "a", Label: kit.Lit("A")}, {ID: "b", Label: kit.Lit("B")}},
	} {
		t.Run(name, func(t *testing.T) {
			html := renderShareBar(t, func(context.Context) ShareBarOpts {
				return ShareBarOpts{Label: kit.Lit("Spend"), Shares: rx.Const(shares)}
			})
			if !strings.Contains(html, "No data to show") {
				t.Error("no empty state")
			}
			if strings.Contains(html, "<ul") {
				t.Error("an empty bar still draws its legend")
			}
		})
	}
}

func TestShareBarLegendPlacement(t *testing.T) {
	list := func(pos LegendPos) string {
		return renderShareBar(t, func(context.Context) ShareBarOpts {
			return ShareBarOpts{Label: kit.Lit("Spend"), Shares: rx.Const(threeEqualShares()), Legend: pos}
		})
	}
	bottom, top := list(LegendAuto), list(LegendTop)
	if strings.Index(bottom, "<ul") < strings.Index(bottom, `aria-hidden="true"`) {
		t.Error("the default legend is not below the strip")
	}
	if strings.Index(top, "<ul") > strings.Index(top, `aria-hidden="true"`) {
		t.Error("LegendTop does not put the legend above the strip")
	}
	hidden := list(LegendNone)
	if !strings.Contains(hidden, "<ul") || !strings.Contains(hidden, "Food: 1, 34%") {
		t.Error("LegendNone removes the list that screen readers need")
	}
}

func TestShareBarNamesAnUnlabelledPart(t *testing.T) {
	html := renderShareBar(t, func(context.Context) ShareBarOpts {
		return ShareBarOpts{Label: kit.Lit("Spend"), Shares: rx.Const([]Share{{ID: "a", Value: 1}, {ID: "b", Value: 1}})}
	})
	if !strings.Contains(html, "Part 2: 1, 50%") {
		t.Errorf("an unlabelled part is not named by its position: %s", html)
	}
}

func TestShareBarFollowsItsDataAndTakesRepeatedIDs(t *testing.T) {
	shares := rx.NewEqual([]Share{{ID: "a", Label: kit.Lit("A"), Value: 1}, {ID: "a", Label: kit.Lit("B"), Value: 3}}, func(a, b []Share) bool { return false })
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ShareBar(ctx, ShareBarOpts{Label: kit.Lit("Spend"), Shares: shares.Get, OnPick: func(string) {}})
	})
	for _, step := range []struct {
		shares []Share
		want   []string
	}{
		{shares.Peek(), []string{"A: 1, 25%", "B: 3, 75%"}},
		{[]Share{{ID: "b", Label: kit.Lit("B"), Value: 1}, {ID: "a", Label: kit.Lit("A"), Value: 1, Tone: ToneDanger}}, []string{"B: 1, 50%", "A: 1, 50%", `data-tone="danger"`}},
		{nil, []string{"No data to show"}},
		{[]Share{{ID: "c", Label: kit.Lit("C"), Value: 2}}, []string{"C: 2, 100%"}},
	} {
		shares.Set(step.shares)
		html := dom.HTML()
		for _, want := range step.want {
			if !strings.Contains(html, want) {
				t.Errorf("markup lacks %q after %d shares", want, len(step.shares))
			}
		}
		if got := strings.Count(html, "<button"); got != len(step.shares) {
			t.Errorf("got %d buttons, want %d", got, len(step.shares))
		}
	}
}
