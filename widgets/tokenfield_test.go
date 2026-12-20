package widgets

import (
	"reflect"
	"testing"
)

func TestTokenFieldRoundTripAndSafeLiteralText(t *testing.T) {
	value := TokenFieldValue{{Text: "before [[literal]] \\"}, {Token: &TokenFieldToken{ID: "customer]]\\name", Label: "Customer"}}, {Text: " after"}}
	encoded := SerializeTokenField(value, nil)
	got := ParseTokenField(encoded, nil)
	want := TokenFieldValue{{Text: "before [[literal]] \\"}, {Token: &TokenFieldToken{ID: "customer]]\\name", Label: "customer]]\\name"}}, {Text: " after"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v (encoded %q)", got, want, encoded)
	}
}

func TestTokenFieldDeletePreservesAdjacentText(t *testing.T) {
	value := TokenFieldValue{{Text: "before "}, {Token: &TokenFieldToken{ID: "x", Label: "X"}}, {Text: " after"}}
	got := DeleteTokenFieldToken(value, 1)
	want := TokenFieldValue{{Text: "before  after"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
	if value[1].Token.ID != "x" {
		t.Fatal("got mutated input, want original token preserved")
	}
}

func TestTokenFieldInsertAtStablePartBoundary(t *testing.T) {
	value := TokenFieldValue{{Text: "prefix"}, {Token: &TokenFieldToken{ID: "old", Label: "Old"}}, {Text: "suffix"}}
	got := InsertTokenFieldToken(value, 1, TokenFieldToken{ID: "new", Label: "New"})
	if len(got) != 4 || got[1].Token == nil || got[1].Token.ID != "new" || got[2].Token == nil || got[2].Token.ID != "old" {
		t.Errorf("got %#v, want new token inserted before old token", got)
	}
}

func TestTokenFieldEnterMatchesExactSuggestionOnly(t *testing.T) {
	suggestions := []TokenFieldSuggestion{{Token: TokenFieldToken{ID: "customer.name", Label: "Customer name"}}}
	if got, ok := tokenFieldMatch(suggestions, "customer"); ok || got.ID != "" {
		t.Errorf("got %v, %v, want no substring match", got, ok)
	}
	if got, ok := tokenFieldMatch(suggestions, "Customer name"); !ok || got.ID != "customer.name" {
		t.Errorf("got %v, %v, want exact suggestion", got, ok)
	}
}

func TestTokenFieldCustomTypedHooks(t *testing.T) {
	value := TokenFieldValue{{Token: &TokenFieldToken{ID: "acct/7", Label: "Account"}}}
	encoded := SerializeTokenField(value, func(token TokenFieldToken) string { return "v1:" + token.ID })
	got := ParseTokenField(encoded, func(raw string) (TokenFieldToken, bool) {
		if len(raw) < 3 || raw[:3] != "v1:" {
			return TokenFieldToken{}, false
		}
		return TokenFieldToken{ID: raw[3:], Label: "Resolved"}, true
	})
	if len(got) != 1 || got[0].Token == nil || got[0].Token.ID != "acct/7" || got[0].Token.Label != "Resolved" {
		t.Errorf("got %#v, want decoded typed token", got)
	}
}
