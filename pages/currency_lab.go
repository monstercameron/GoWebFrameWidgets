package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// currencyLab provides a synthetic exact-money field and its copyable example.
func currencyLab() *lab {
	return newLab("currency", "Currency", []*param{
		textParam("label", "Label", "Transfer amount", false).in("content"),
		choiceParam("currency", "Currency", "USD", true, "USD", "EUR", "JPY", "KWD").in("content"),
		choiceParam("scale", "Scale", "2", true, "0", "2", "3").in("content"),
		choiceParam("locale", "Locale", "en-US", true, "en-US", "de-DE", "fr-FR", "ar").in("content"),
		flagParam("invalid", "Invalid", false, false).in("states"),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		scale, _ := strconv.ParseUint(l.s("scale"), 10, 8)
		minor := rx.New(int64(123456))
		o := kit.CurrencyFieldOpts{Common: l.common(), Label: l.text("label"), Value: minor, Currency: l.s("currency"), Scale: uint8(scale), Locale: l.s("locale"), Invalid: l.bFn("invalid"), Error: kit.Msg("kit.currency.invalid")}
		if l.b("onInput") {
			o.OnInput = l.logValue("OnInput")
		}
		if l.b("onChange") {
			o.OnChange = func(v int64) { l.logf("OnChange(" + strconv.FormatInt(v, 10) + ")") }
		}
		return h.Div(ds.ColStack,
			kit.CurrencyField(ctx, o),
			readout(ctx, func(t *rx.Track) string { return strconv.FormatInt(minor.Get(t), 10) }),
			h.Key(minor.Get, func(ctx context.Context, value int64) h.Node {
				return kit.Money(ctx, kit.MoneyOpts{Value: kit.Amount{Minor: value, Currency: l.s("currency"), Scale: uint8(scale)}, Locale: l.s("locale")})
			}))
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("Label", quote(l.sT(t, "label")))
		g.add("Value", "minorUnits // *rx.Signal[int64]")
		g.add("Draft", "draft // *rx.Signal[string]")
		g.add("Currency", strconv.Quote(l.sT(t, "currency")))
		g.add("Scale", l.sT(t, "scale"))
		g.add("Locale", strconv.Quote(l.sT(t, "locale")))
		if l.bT(t, "invalid") {
			g.add("Invalid", "invalid // rx.Getter[bool]")
			g.add("Error", quote("Enter a valid amount."))
		}
		if l.bT(t, "onInput") {
			g.add("OnInput", "func(text string) { /* keep the editable draft */ }")
		}
		if l.bT(t, "onChange") {
			g.add("OnChange", "func(minor int64) { /* submit exact minor units */ }")
		}
		return g.render("kit.CurrencyField(ctx, kit.CurrencyFieldOpts")
	})
}

// moneyLab exposes the inline formatter, accounting and transfer-neutral modes.
func moneyLab() *lab {
	return newLab("money", "Money display", []*param{
		choiceParam("minor", "ValueFn (minor units)", "-123456", false, "-123456", "0", "543210").in("content"),
		choiceParam("currency", "Value (currency)", "USD", true, "USD", "EUR", "JPY", "KWD").in("content"),
		choiceParam("locale", "Locale", "en-US", true, "en-US", "de-DE", "fr-FR", "ar").in("content"),
		choiceParam("scale", "Value (scale)", "2", true, "0", "2", "3").in("content"),
		flagParam("accounting", "Accounting", false, true).in("content"),
		flagParam("neutral", "Neutral", false, true).in("content"),
		browser(onFocus, true), browser(onKey, false), browser(onClick, false), browser(onPointer, false),
	}, func(ctx context.Context, l *lab) h.Node {
		scale, _ := strconv.ParseUint(l.s("scale"), 10, 8)
		return kit.Money(ctx, kit.MoneyOpts{Common: l.common(), ValueFn: func(t *rx.Track) kit.Amount {
			minor, _ := strconv.ParseInt(l.sT(t, "minor"), 10, 64)
			return kit.Amount{Minor: minor, Currency: l.s("currency"), Scale: uint8(scale)}
		}, Locale: l.s("locale"), Accounting: l.b("accounting"), Neutral: l.b("neutral")})
	}, func(t *rx.Track, l *lab) string {
		g := &literal{}
		g.add("Common", l.commonCode(t))
		g.add("ValueFn", "amount.Get")
		g.add("Locale", strconv.Quote(l.sT(t, "locale")))
		if l.bT(t, "accounting") {
			g.add("Accounting", "true")
		}
		if l.bT(t, "neutral") {
			g.add("Neutral", "true")
		}
		return "amount := rx.New(kit.Amount{Minor: " + l.sT(t, "minor") + ", Currency: " + strconv.Quote(l.sT(t, "currency")) + ", Scale: " + l.sT(t, "scale") + "})\n" + g.render("kit.Money(ctx, kit.MoneyOpts")
	})
}

// currencyReferenceRows documents the standalone CurrencyField and Money API rows.
func currencyReferenceRows() map[string][]refRow {
	return map[string][]refRow{
		"currency": {
			{"Label", "kit.Text", "none", "Accessible field label.", "label"},
			{"Required", "bool", "false", "Requires a nonempty amount.", ""},
			{"ReadOnly", "rx.Getter[bool]", "nil", "Prevents edits while allowing focus.", ""},
			{"Invalid", "rx.Getter[bool]", "nil", "Reports validation state.", "invalid"},
			{"Error", "kit.Text", "localized amount error", "Feedback while invalid or when a draft cannot be represented exactly.", ""},
			{"Value", "*rx.Signal[int64]", "zero signal", "Exact minor units; no float conversion.", ""},
			{"Draft", "*rx.Signal[string]", "internal", "Preserves incomplete and invalid localized text.", ""},
			{"Currency", "string", `""`, "ISO 4217 code for metadata and Money display.", ""},
			{"Scale", "uint8", "0", "Decimal places in one major unit; supported range 0 through 9.", ""},
			{"Locale", "string", `"en-US"`, "Controls decimal and grouping separators during input.", ""},
			{"OnInput", "func(string)", "nil", "Every user edit, including partial drafts.", ""},
			{"OnChange", "func(int64)", "nil", "Valid exact minor units only.", ""},
		},
		"money": {
			{"ValueFn", "rx.Getter[kit.Amount]", "nil", "Live amount. Overrides Value and animates changes to the displayed text.", "minor"},
			{"Value", "kit.Amount", "zero", "Exact minor units with ISO currency code and decimal scale.", ""},
			{"Locale", "string", `""`, "Locale used by the fallback decimal and grouping formatter.", ""},
			{"Format", "kit.MoneyFormat", "nil", "Host formatter for currency symbols, placement and complete locale rules.", ""},
			{"Accounting", "bool", "false", "Wraps negative values in parentheses.", ""},
			{"Neutral", "bool", "false", "Omits the amount sign for transfer-neutral display.", ""},
			{"AriaLabel", "kit.Text", "none", "Optional spoken label for the rendered amount.", ""},
		},
	}
}
