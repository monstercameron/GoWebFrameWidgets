package widgets

import (
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestExpressionCompleteReplacesTheWordAtTheCaret(t *testing.T) {
	for _, tc := range []struct {
		name, source string // | is the caret, or both ends of a selection
		query, token string
		want         string // | is the caret
	}{
		{"braces at an empty caret", "x + | + y", "", "${tax}", "x + ${tax}| + y"},
		{"braces replace a bare word", "round(ta|)", "ta", "${tax}", "round(${tax}|)"},
		{"braces replace a dollar word", "x + $ta|", "ta", "${tax}", "x + ${tax}|"},
		{"braces replace an open form", "x + ${ta|", "ta", "${tax}", "x + ${tax}|"},
		{"braces replace a closed form", "${ta|} + 1", "ta", "${tax}", "${tax}| + 1"},
		{"braces replace the rest of the word", "${ta|riff} + 1", "ta", "${tax}", "${tax}| + 1"},
		{"a dismissed marked word is still replaced", "$ta|", "", "${tax}", "${tax}|"},
		{"a lone marker is replaced", "${|", "", "${tax}", "${tax}|"},
		{"bare in the middle", "round(ta| - cost)", "ta", "tax", "round(tax| - cost)"},
		{"bare replaces the rest of the word", "round(t|a - cost)", "t", "tax", "round(tax| - cost)"},
		{"bare replaces a marker", "x + ${ta|}", "ta", "tax", "x + tax|"},
		{"bare after comparison signs", "a>=ta|", "ta", "tax", "a>=tax|"},
		{"bare next to a word that was not the query", "income|", "", "tax", "incometax|"},
		{"own form", "a + [ta|]", "ta", "[tax]", "a + [tax]|"},
		{"own form not opened", "a + ta|", "ta", "[tax]", "a + [tax]|"},
		{"a call as the form", `var("ta|")`, "ta", `var("tax")`, `var("tax")|`},
		{"a word after other letters", "🧮 + ñu|", "ñu", "tax", "🧮 + tax|"},
		{"a selection keeps its surroundings", "in|co|me", "", "tax", "intax|me"},
		{"a name of two words", "x + Net in|", "in", "net income", "x + net income|"},
		{"the end of a longer word is not the name", "planet in|", "in", "net income", "planet net income|"},
		{"a form around another name", "x + [Check|] + 1", "Check", "[Checking account]", "x + [Checking account]| + 1"},
		{"two words in a form", "[Checking acc|", "acc", "[Checking account]", "[Checking account]|"},
		{"a call that has the ID in its name", "tab(ta|)", "ta", "tab(ta1)", "tab(ta1)|"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parts := strings.Split(tc.source, "|")
			start, end := len(parts[0]), len(parts[0])
			if len(parts) == 3 {
				end += len(parts[1])
			}
			got, caret := expressionComplete(strings.Join(parts, ""), start, end, tc.query, tc.token, "tax")
			if marked := got[:caret] + "|" + got[caret:]; marked != tc.want {
				t.Errorf("got %q, want %q", marked, tc.want)
			}
		})
	}
}

func TestExpressionSuggest(t *testing.T) {
	items := []ExpressionIdentifier{
		{ID: "net_income", Name: "Net income", Group: "Results"},
		{ID: "gross_income", Name: "Gross income", Group: "Results"},
		{ID: "rent", Name: "Rent", Group: "Income and costs"},
		{ID: "income", Name: "Income", Group: "Cash flow"},
		{ID: "9lives", Name: "Invalid income"},
		{ID: "salary", Name: "Income from work", Group: "Results"},
	}
	for _, tc := range []struct {
		name, query string
		limit       int
		want        []string
		matches     int
	}{
		{"everything, grouped", "", 0, []string{"net_income", "gross_income", "salary", "rent", "income"}, 5},
		{"capped, nothing typed", "", 2, []string{"net_income", "gross_income"}, 5},
		{"any case", "INCOME", 0, []string{"net_income", "gross_income", "salary", "rent", "income"}, 5},
		{"the best matches stay", "inc", 2, []string{"income", "salary"}, 5},
		{"a group matches last", "inc", 4, []string{"net_income", "gross_income", "salary", "income"}, 5},
		{"limit above the matches", "rent", 9, []string{"rent"}, 1},
		{"no match", "xyz", 3, nil, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shown := expressionSuggest(items, tc.query, tc.limit, IsExpressionIdentifierID)
			var got []string
			for i, row := range shown.flat {
				got = append(got, row.item.ID)
				if row.pos != i {
					t.Errorf("%s: got position %d, want %d", row.key, row.pos, i)
				}
			}
			if !slices.Equal(got, tc.want) || shown.matches != tc.matches {
				t.Errorf("got %v of %d, want %v of %d", got, shown.matches, tc.want, tc.matches)
			}
		})
	}
}

func TestExpressionSuggestKeysRepeatedVariables(t *testing.T) {
	shown := expressionSuggest([]ExpressionIdentifier{{ID: "a", Group: "One"}, {ID: "a", Group: "Two"}}, "", 0, IsExpressionIdentifierID)
	if len(shown.flat) != 2 || shown.flat[0].key == shown.flat[1].key {
		t.Errorf("got %+v, want two rows with their own keys", shown.flat)
	}
}

func TestExpressionEditorProblems(t *testing.T) {
	label, one := kit.Lit("Formula"), []ExpressionIdentifier{{ID: "a"}}
	bare := func(item ExpressionIdentifier) string { return item.ID }
	for _, tc := range []struct {
		name string
		opts ExpressionEditorOpts
		want string
	}{
		{"fine", ExpressionEditorOpts{Label: label, Identifiers: one, Token: bare, MaxSuggestions: 3}, ""},
		{"no name", ExpressionEditorOpts{}, "accessible name"},
		{"negative", ExpressionEditorOpts{Label: label, Identifiers: one, MaxSuggestions: -1}, "MaxSuggestions is negative"},
		{"both sources", ExpressionEditorOpts{Label: label, Identifiers: one, IdentifiersFn: rx.Const(one)}, "both set"},
		{"no source", ExpressionEditorOpts{Label: label, Token: bare}, "do nothing"},
		{"bad ID", ExpressionEditorOpts{Label: label, Identifiers: []ExpressionIdentifier{{ID: "a b"}}}, "not offered"},
		{"any ID with Token", ExpressionEditorOpts{Label: label, Identifiers: []ExpressionIdentifier{{ID: "a b"}}, Token: bare}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := strings.Join(tc.opts.problems(), "; ")
			if tc.want == "" && got != "" || !strings.Contains(got, tc.want) {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
