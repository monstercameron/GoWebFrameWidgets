//go:build !js || !wasm

package kit

import (
	"context"
	"math"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestCurrencyParseExact(t *testing.T) {
	cases := []struct {
		name, text, locale string
		scale              uint8
		want               int64
		ok                 bool
	}{
		{"tenths in cents", "1.2", "en-US", 2, 120, true},
		{"hundredths in mills", "-0,05", "de-DE", 3, -50, true},
		{"Arabic punctuation", "\u0661\u066c\u0662\u0663\u0664\u066b\u0665", "ar", 2, 123450, true},
		{"malformed thousands", "1,2", "en-US", 2, 0, false},
		{"group in fraction", "1.2,3", "en-US", 2, 0, false},
		{"overflow after padding", "92233720368547758.1", "en-US", 2, 0, false},
		{"zero decimal", "1234", "en-US", 0, 1234, true},
		{"two decimal", "1,234.56", "en-US", 2, 123456, true},
		{"three decimal", "12,345.678", "en-US", 3, 12345678, true},
		{"localized negative", "−1.234,50", "de-DE", 2, -123450, true},
		{"arabic digits and narrow space", "١ ٢٣٤,٥٠", "ar", 2, 123450, true},
		{"large exact", "90071992547409.93", "en-US", 2, 9007199254740993, true},
		{"minimum int", "-92233720368547758.08", "en-US", 2, math.MinInt64, true},
		{"excess precision", "1.001", "en-US", 2, 0, false},
		{"partial", "12.", "en-US", 2, 0, false},
		{"overflow", "92233720368547758.08", "en-US", 2, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := parseCurrency(tc.text, tc.scale, tc.locale)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("parseCurrency() = %d, %v; want %d, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestCurrencyRoundTripAndMoney(t *testing.T) {
	for _, tc := range []struct {
		minor int64
		scale uint8
		want  string
	}{{0, 0, "0"}, {12, 2, "0.12"}, {-1200, 3, "-1.200"}, {math.MinInt64, 2, "-92233720368547758.08"}} {
		got := formatMinor(tc.minor, tc.scale)
		parsed, ok := parseCurrency(got, tc.scale, "en-US")
		if !ok || parsed != tc.minor {
			t.Fatalf("round-trip %q = %d, %v; want %d", got, parsed, ok, tc.minor)
		}
	}
	if got := formatMoney(Amount{Minor: -123456, Currency: "USD", Scale: 2}, "en-US", nil, false); got != "−1,234.56 USD" {
		t.Fatalf("formatMoney() = %q, want %q", got, "−1,234.56 USD")
	}
	if got := formatMoney(Amount{Minor: -123456, Currency: "USD", Scale: 2}, "en-US", nil, true); got != "(1,234.56 USD)" {
		t.Fatalf("accounting format = %q", got)
	}
}

func TestCurrencyFieldPreservesPartialDraft(t *testing.T) {
	value := rx.New(int64(1234))
	draft := rx.New("12.34")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CurrencyField(ctx, CurrencyFieldOpts{Common: Common{ID: "amount"}, Label: Lit("Amount"), Value: value, Draft: draft, Currency: "USD", Scale: 2})
	})
	input := dom.QueryAll("#amount")[0]
	input.Input("12.")
	if draft.Peek() != "12." || value.Peek() != 1234 {
		t.Fatalf("partial edit changed: draft %q, minor %d", draft.Peek(), value.Peek())
	}
	input.Input("12.35")
	if value.Peek() != 1235 {
		t.Fatalf("minor units = %d, want 1235", value.Peek())
	}
}

func TestCurrencyFieldLocalizedDraft(t *testing.T) {
	value := rx.New(int64(1234))
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CurrencyField(ctx, CurrencyFieldOpts{Common: Common{ID: "amount"}, Label: Lit("Amount"), Value: value, Currency: "EUR", Scale: 2, Locale: "de-DE", Required: true})
	})
	input := dom.QueryAll("#amount")[0]
	for _, tc := range []struct {
		edit    string
		minor   int64
		invalid string
	}{
		{"1.2", 1234, "true"},
		{"", 1234, "true"},
		{"12,", 1234, "true"},
		{"12,5", 1250, "false"},
		{"1.250,01", 125001, "false"},
	} {
		input.Input(tc.edit)
		if got := value.Peek(); got != tc.minor {
			t.Errorf("after %q minor = %d, want %d", tc.edit, got, tc.minor)
		}
		if got := attr(dom.QueryAllHandles("#amount")[0], "aria-invalid"); got != tc.invalid {
			t.Errorf("after %q invalid = %q, want %q", tc.edit, got, tc.invalid)
		}
	}
}

func TestMoneyLiveAmount(t *testing.T) {
	value := rx.New(Amount{Minor: -123456, Currency: "USD", Scale: 2})
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Money(ctx, MoneyOpts{
			Common: Common{Motion: Motion{Preset: MotionRise}},
			Value:  Amount{Minor: 3}, ValueFn: value.Get, Accounting: true,
		})
	})
	node := dom.QueryAll("[data-motion]")[0]
	if got := node.Text(); got != "(1,234.56 USD)" {
		t.Fatalf("initial amount = %q", got)
	}
	value.Set(Amount{Minor: 98765001, Currency: "KWD", Scale: 3})
	dom.Flush()
	if got := node.Text(); got != "98,765.001 KWD" {
		t.Fatalf("updated amount = %q", got)
	}
}
