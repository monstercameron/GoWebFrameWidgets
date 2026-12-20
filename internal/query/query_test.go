package query

import "testing"

func TestEscapeAndUnescape(t *testing.T) {
	for _, tc := range []struct{ input, encoded string }{
		{input: "a-z_A.9~", encoded: "a-z_A.9~"},
		{input: "Maya & Alex", encoded: "Maya%20%26%20Alex"},
		{input: "https://example.test/?q=rent", encoded: "https%3A%2F%2Fexample.test%2F%3Fq%3Drent"},
		{input: "النفقات", encoded: "%D8%A7%D9%84%D9%86%D9%81%D9%82%D8%A7%D8%AA"},
	} {
		if got := Escape(tc.input); got != tc.encoded {
			t.Errorf("Escape(%q) = %q, want %q", tc.input, got, tc.encoded)
		}
		if got, ok := Unescape(tc.encoded); !ok || got != tc.input {
			t.Errorf("Unescape(%q) = %q, %t, want %q, true", tc.encoded, got, ok, tc.input)
		}
	}
}

func TestUnescapeUsesQueryPlusAndRejectsMalformedEscapes(t *testing.T) {
	if got, ok := Unescape("Maya+%26+Alex"); !ok || got != "Maya & Alex" {
		t.Fatalf("Unescape query value = %q, %t, want %q, true", got, ok, "Maya & Alex")
	}
	for _, raw := range []string{"%", "%A", "%XZ", "text%2"} {
		if got, ok := Unescape(raw); ok {
			t.Errorf("Unescape(%q) = %q, true, want malformed escape rejection", raw, got)
		}
	}
}
