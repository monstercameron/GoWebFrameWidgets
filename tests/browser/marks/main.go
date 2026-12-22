//go:build js && wasm

// Command marks renders the controls that draw a mark beside a label, with a short
// label, one that wraps and one that is a single long word, so that the browser suite
// can check that only the text gives way. The page is at "/{dir}/{mode}/{size}".
package main

import (
	"context"
	"maps"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// labels are a short label, one that wraps and one word that has to break.
func labels(rtl bool) []string {
	if rtl {
		return []string{"قصير", "مراجعة الاشتراكات والتأمين لشهر يناير 2027 مع كل العقود التي تنتهي قبل نهاية السنة",
			"المراجعةالسنويةللاشتراكاتوالتأمينوالعقودالمنتهيةقبلنهايةالسنةالماليةالحالية"}
	}
	return []string{"Short", "Subscription & insurance audit \u2014 January 2027, with every contract that ends before the year does",
		"Subscriptioninsuranceauditjanuarytwothousandtwentysevenwitheverycontract"}
}

func options(rtl, described bool) []kit.Option {
	var out []kit.Option
	for i, l := range labels(rtl) {
		o := kit.Option{Value: string(rune('a' + i)), Label: kit.Lit(l)}
		if described {
			o.Description = kit.Lit(labels(rtl)[(i+1)%3])
		}
		out = append(out, o)
	}
	return out
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.Handle("/{dir}/{mode}/{size}", func(ctx context.Context, rc *router.Context) h.Node {
		dir, mode := rc.PeekPathValue("dir"), rc.PeekPathValue("mode")
		common := func(id string) kit.Common { return kit.Common{ID: id, Size: kit.Size(rc.PeekPathValue("size"))} }
		rtl := dir == "rtl"
		items := []h.Item{h.ID("main"), ds.ColStack, h.H1(h.T("Marks"))}
		for _, l := range []struct {
			name    string
			layout  kit.RadioLayout
			columns int
		}{{"cards", kit.RadioCards, 0}, {"stack", kit.RadioStack, 0}, {"inline", kit.RadioInline, 0}, {"columns", kit.RadioCards, 3}} {
			for _, described := range []bool{false, true} {
				id := l.name
				if described {
					if l.layout == kit.RadioInline {
						continue // an inline option has no room for a description
					}
					id += "-described"
				}
				items = append(items, kit.RadioGroup(ctx, kit.RadioGroupOpts{Common: common("radio-" + id), Legend: kit.Lit("Radio " + id), Value: rx.New("b"), Layout: l.layout, CardColumns: l.columns, Options: options(rtl, described)}))
				if l.columns == 0 {
					items = append(items, kit.CheckboxGroup(ctx, kit.CheckboxGroupOpts{Common: common("check-" + id), Legend: kit.Lit("Checks " + id), Values: kit.NewList("b"), Layout: l.layout, Options: options(rtl, described)}))
				}
			}
		}
		consent := []h.Item{h.ID("checkbox"), ds.ColTight}
		switches := []h.Item{h.ID("switch"), ds.ColTight}
		for i, l := range labels(rtl) {
			for _, end := range []kit.CheckLabelPos{kit.CheckLabelStart, kit.CheckLabelEnd} {
				consent = append(consent, kit.Checkbox(ctx, kit.CheckboxOpts{Common: common(""), Label: kit.Lit(l), Checked: rx.New(i == 1), LabelPos: end, Required: true, Invalid: rx.Const(true), Error: kit.Lit(l)}))
				switches = append(switches, kit.Switch(ctx, kit.SwitchOpts{Common: common(""), Label: kit.Lit(l), On: rx.New(i == 1), LabelPos: end, OnText: kit.Lit("On"), OffText: kit.Lit("Off")}))
			}
		}
		var entries []widgets.MenuEntry
		var moves []widgets.TransferItem
		var changes []widgets.ProposedChange
		for i, o := range options(rtl, false) {
			entries = append(entries, widgets.MenuEntry{ID: o.Value, Label: o.Label, Checked: rx.Const(i == 1), Radio: i == 2})
			moves = append(moves, widgets.TransferItem{ID: o.Value, Label: o.Label})
			changes = append(changes, widgets.ProposedChange{ID: o.Value, Title: o.Label, Detail: o.Label})
		}
		items = append(items, h.Div(consent...), h.Div(switches...),
			widgets.ChangeReview(ctx, widgets.ChangeReviewOpts{Common: common("review"), Changes: rx.Const(changes)}),
			widgets.TransferList(ctx, widgets.TransferListOpts{Common: common("transfer"), Items: moves, Value: kit.NewList(), LeftLabel: kit.Lit("Left"), RightLabel: kit.Lit("Right"), MoveRight: kit.Lit("Add"), MoveLeft: kit.Lit("Remove"), MovedLabel: kit.Lit("moved")}),
			kit.MultiSelect(ctx, kit.MultiSelectOpts{Common: common("multi"), Label: kit.Lit("Multi"), Values: kit.NewList("a"), Options: options(rtl, false)}),
			widgets.Menu(ctx, widgets.MenuOpts{TriggerID: "menu", Label: kit.Lit("Menu"), Items: entries}))
		return h.Div(h.Attr("dir", dir), h.Data("theme", mode), h.Data("page", "marks"), ds.Page(),
			css.Style(css.Decls("background: var(--fw-bg); color: var(--fw-fg)")), h.Main(items...))
	})
	b := i18n.NewBundle("en")
	messages := maps.Clone(kit.Catalog("en"))
	maps.Copy(messages, widgets.Catalog("en"))
	plurals := maps.Clone(kit.Plurals("en"))
	maps.Copy(plurals, widgets.Plurals("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: messages, Plurals: plurals})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
