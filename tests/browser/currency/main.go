//go:build js && wasm

// Command currency renders a CurrencyField with a sum evaluator inside a form, for
// the browser checks of typing, the preview, Enter, blur and form submit.
package main

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// amount reads an en-US amount with at most two decimals into minor units.
func amount(s string) (int64, bool) {
	whole, frac, found := strings.Cut(s, ".")
	if whole == "" || found && (frac == "" || len(frac) > 2) {
		return 0, false
	}
	n, err := strconv.ParseUint(whole+frac+strings.Repeat("0", 2-len(frac)), 10, 62)
	return int64(n), err == nil
}

// sum adds and subtracts amounts such as 12+8.50. Text with no operator is not a sum.
func sum(text string) (int64, bool) {
	var total int64
	op, ops, start := byte('+'), 0, 0
	for i := 0; i <= len(text); i++ {
		if i < len(text) && text[i] != '+' && text[i] != '-' {
			continue
		}
		minor, ok := amount(text[start:i])
		if !ok {
			return 0, false
		}
		if op == '-' {
			minor = -minor
		}
		total += minor
		if i < len(text) {
			op = text[i]
			ops++
		}
		start = i + 1
	}
	return total, ops > 0
}

func main() {
	mux := router.New()
	minor := rx.New(int64(1000))
	log := rx.New("")
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		field := kit.CurrencyField(ctx, kit.CurrencyFieldOpts{
			Common: kit.Common{ID: "amount", Attrs: []h.Item{h.Attr("name", "amount")}}, Label: kit.Lit("Amount"), Value: minor, Currency: "USD", Scale: 2,
			Evaluate: sum,
			OnInput:  func(s string) { log.Update(func(l string) string { return l + "input:" + s + "|" }) },
			OnChange: func(v int64) {
				log.Update(func(l string) string { return l + "change:" + strconv.FormatInt(v, 10) + "|" })
			},
		})
		return h.Main(h.ID("page"),
			h.Form(h.ID("form"), field, h.Button(h.ID("save"), h.Type("submit"), h.T("Save"))),
			h.P(h.ID("minor"), h.Text(func(t *rx.Track) string { return strconv.FormatInt(minor.Get(t), 10) })),
			h.P(h.ID("log"), h.Text(log.Get)),
			h.P(h.ID("elsewhere"), h.T("Elsewhere")))
	})
	bundle := i18n.NewBundle("en")
	bundle.AddCatalog("en", i18n.Catalog{Messages: kit.CatalogEN(), Plurals: kit.Plurals("en")})
	theme := ds.Config{}
	cfg := i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: bundle}
	if err := app.New(mux, app.WithGlobalCSS(theme.Globals()...), app.WithI18n(cfg)).Mount("#app"); err != nil {
		println(err.Error())
	}
}
