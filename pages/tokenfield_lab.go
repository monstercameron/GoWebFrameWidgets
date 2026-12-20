package pages

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// tokenFieldLab builds the standalone TokenField lab; add it to widgetLabs.
func tokenFieldLab() *lab {
	return widgetLab("input", "tokenfield", "TokenField", []*param{
		textParam("label", "Label", "Message", false).in("content"),
		textParam("placeholder", "Placeholder", "Write or add a variable", false).in("content"),
		callback("onInput", "OnInput"), callback("onChange", "OnChange"), callback("onRemove", "OnRemove"),
	}, func(ctx context.Context, l *lab) h.Node {
		value := rx.NewEqual(widgets.TokenFieldValue{{Text: "Hello "}, {Token: &widgets.TokenFieldToken{ID: "customer.name", Label: "Customer name"}}, {Text: ", your balance is "}}, widgets.EqualTokenFieldValue)
		suggestions := []widgets.TokenFieldSuggestion{{Token: widgets.TokenFieldToken{ID: "customer.name", Label: "Customer name"}, Hint: kit.Lit("Display name")}, {Token: widgets.TokenFieldToken{ID: "account.balance", Label: "Account balance"}, Hint: kit.Lit("Current balance")}}
		o := widgets.TokenFieldOpts{Common: demo(l), Label: l.text("label"), Placeholder: l.text("placeholder"), AddLabel: kit.Msg("wg.token.insert"), RemoveLabel: kit.Msg("wg.token.remove"), Value: value, Suggestions: suggestions}
		if l.b("onInput") {
			o.OnInput = l.logValue("OnInput")
		}
		if l.b("onChange") {
			o.OnChange = func(parts widgets.TokenFieldValue) {
				l.logf("OnChange(" + strconv.Quote(widgets.SerializeTokenField(parts, nil)) + ")")
			}
		}
		if l.b("onRemove") {
			o.OnRemove = func(token widgets.TokenFieldToken) { l.logf("OnRemove(" + strconv.Quote(token.ID) + ")") }
		}
		return wide(widgets.TokenField(ctx, o))
	}, func(t *rx.Track, l *lab) string {
		g := sourceFor(t, l)
		g.str("label", "Label")
		g.str("placeholder", "Placeholder")
		g.add("Value", `value // *rx.Signal[widgets.TokenFieldValue]`)
		g.add("Suggestions", `[]widgets.TokenFieldSuggestion{{Token: widgets.TokenFieldToken{ID: "customer.name", Label: "Customer name"}}}`)
		g.add("Encode", "encodeToken // func(widgets.TokenFieldToken) string")
		g.add("Decode", "decodeToken // func(string) (widgets.TokenFieldToken, bool)")
		g.on("OnInput", "func(text string) { /* pending literal edit */ }")
		g.on("OnChange", "func(value widgets.TokenFieldValue) { /* save typed parts */ }")
		g.on("OnRemove", "func(token widgets.TokenFieldToken) { /* audit a removal */ }")
		return g.call("TokenField", "TokenFieldOpts")
	})
}

// tokenFieldRef documents the standalone TokenField API rows.
func tokenFieldRef() []refRow {
	return []refRow{
		{"Label", "kit.Text", "none", "Visible field label and accessible name.", "label"},
		{"Placeholder", "kit.Text", "none", "Prompt for literal text.", "placeholder"},
		{"AddLabel", "kit.Text", "none", "Accessible action name for inserting a suggestion.", ""},
		{"RemoveLabel", "kit.Text", "none", "Accessible action name for removing a token.", ""},
		{"Value", "*rx.Signal[widgets.TokenFieldValue]", "empty", "Ordered text and stable token parts.", ""},
		{"Suggestions", "[]widgets.TokenFieldSuggestion", "none", "Typed token choices with localized hints.", ""},
		{"Encode", "func(widgets.TokenFieldToken) string", "stable ID", "Optional app-specific stable identifier serializer.", ""},
		{"Decode", "func(string) (widgets.TokenFieldToken, bool)", "default syntax", "Optional app-specific token decoder.", ""},
		{"OnInput", "func(string)", "nil", "Called for each edit to pending literal text; it commits on Enter or blur.", ""},
		{"OnChange", "func(widgets.TokenFieldValue)", "nil", "Called after user insertion or deletion.", ""},
		{"OnRemove", "func(widgets.TokenFieldToken)", "nil", "Called with the removed stable token.", ""},
	}
}
