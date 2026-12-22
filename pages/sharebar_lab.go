package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/charts"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ShareBarLab is the standalone ShareBar lab for merging into chartLabs.
func ShareBarLab() *lab {
	return newLab("sharebar", "ShareBar", chartEvents([]*param{
		cText("label", "Label", "Spending by category"),
		cChoice("shares", "Example", "budget", "budget", "equal", "tiny", "empty"),
		legendParam(),
	}, "OnPick"), func(ctx context.Context, l *lab) h.Node {
		o := charts.ShareBarOpts{Common: cdemo(l), Label: l.txt("label"), Shares: rx.Const(shareBarLabData(l.s("shares"))), Legend: legends[l.s("legend")]}
		if l.b("onPick") {
			o.OnPick = func(id string) { l.logf("OnPick(" + strconv.Quote(id) + ")") }
		}
		return cwide(charts.ShareBar(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := chartSource(t, l)
		g.str("label", "Label")
		g.add("Shares", shareBarLabCode(l.sT(t, "shares")))
		g.from("legend", "Legend", legendCode)
		g.on("OnPick", "func(id string) { /* show the items of that part */ }")
		return g.call("ShareBar")
	})
}

// shareBarLabData is the example list of the chosen data set.
func shareBarLabData(example string) []charts.Share {
	switch example {
	case "equal":
		return []charts.Share{{ID: "a", Label: kit.Lit("Food"), Value: 10}, {ID: "b", Label: kit.Lit("Rent"), Value: 10}, {ID: "c", Label: kit.Lit("Travel"), Value: 10}}
	case "tiny":
		return []charts.Share{{ID: "rent", Label: kit.Lit("Rent"), Value: 1000}, {ID: "fee", Label: kit.Lit("Bank fee"), Value: 1}, {ID: "gift", Label: kit.Lit("Gift"), Value: 0}}
	case "empty":
		return nil
	}
	return []charts.Share{
		{ID: "rent", Label: kit.Lit("Rent"), Value: 1200},
		{ID: "food", Label: kit.Lit("Food"), Value: 620},
		{ID: "travel", Label: kit.Lit("Travel"), Value: 340, Tone: charts.ToneWarning},
		{ID: "fun", Label: kit.Lit("Fun"), Value: 90},
	}
}

// shareBarLabCode is the Go literal of shareBarLabData.
func shareBarLabCode(example string) string {
	switch example {
	case "equal":
		return `rx.Const([]charts.Share{{ID:"a",Label:kit.Lit("Food"),Value:10},{ID:"b",Label:kit.Lit("Rent"),Value:10},{ID:"c",Label:kit.Lit("Travel"),Value:10}})`
	case "tiny":
		return `rx.Const([]charts.Share{{ID:"rent",Label:kit.Lit("Rent"),Value:1000},{ID:"fee",Label:kit.Lit("Bank fee"),Value:1},{ID:"gift",Label:kit.Lit("Gift"),Value:0}})`
	case "empty":
		return `rx.Const([]charts.Share{})`
	}
	return `rx.Const([]charts.Share{{ID:"rent",Label:kit.Lit("Rent"),Value:1200},{ID:"food",Label:kit.Lit("Food"),Value:620},{ID:"travel",Label:kit.Lit("Travel"),Value:340,Tone:charts.ToneWarning},{ID:"fun",Label:kit.Lit("Fun"),Value:90}})`
}

// ShareBarReference documents every public ShareBar option for the API table.
func ShareBarReference() []refRow {
	return []refRow{
		r("Label", "kit.Text", "none", "Visible caption and accessible name of the bar.", "label"),
		r("Shares", "rx.Getter[[]charts.Share]", "required", "The parts in drawing order. Each has an ID, a Label, a Value, an optional Text and an optional Tone. Negative, NaN and infinite values count as zero.", "shares"),
		r("OnPick", "func(string)", "nil", "Makes each legend entry a button that reports the part's ID. Without it the entries are plain text.", "onPick"),
		r("Legend", "charts.LegendPos", "LegendAuto", "Where the list of parts sits. None keeps it for screen readers only.", "legend"),
	}
}
