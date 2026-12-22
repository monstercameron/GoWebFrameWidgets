//go:build !js || !wasm

package kit

import (
	"context"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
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

// testSum adds and subtracts en-US amounts with two decimals, such as 12+8.50.
// It needs an operator, so a plain amount is not a sum.
func testSum(s string) (int64, bool) {
	var terms []string
	var signs []int64
	start, sign := 0, int64(1)
	for i := 0; i < len(s); i++ {
		if s[i] != '+' && s[i] != '-' {
			continue
		}
		if i == start {
			return 0, false
		}
		terms, signs = append(terms, s[start:i]), append(signs, sign)
		sign = 1
		if s[i] == '-' {
			sign = -1
		}
		start = i + 1
	}
	if len(terms) == 0 || start == len(s) {
		return 0, false
	}
	terms, signs = append(terms, s[start:]), append(signs, sign)
	var total int64
	for i, term := range terms {
		minor, ok := parseCurrency(term, 2, "en-US")
		if !ok {
			return 0, false
		}
		total += signs[i] * minor
	}
	return total, true
}

func TestTestSum(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want int64
		ok   bool
	}{
		{"12+8.50", 2050, true},
		{"10-2.5+0.05", 755, true},
		{"12+", 0, false},
		{"+12", 0, false},
		{"12", 0, false},
		{"1,2+3", 0, false},
	} {
		got, ok := testSum(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("testSum(%q) = %d, %v; want %d, %v", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestCurrencyFieldEvaluate(t *testing.T) {
	value := rx.New(int64(1000))
	var events []string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CurrencyField(ctx, CurrencyFieldOpts{
			Common: Common{ID: "amount"}, Label: Lit("Amount"), Value: value, Currency: "USD", Scale: 2,
			Evaluate: testSum,
			OnInput:  func(s string) { events = append(events, "input "+s) },
			OnChange: func(minor int64) { events = append(events, "change "+strconv.FormatInt(minor, 10)) },
		})
	})
	input := dom.QueryAll("#amount")[0]
	preview := func() string { return dom.QueryAll("#amount-prev")[0].Text() }

	if got, _ := input.Attr("inputmode"); got != "text" {
		t.Errorf("inputmode = %q, want text when Evaluate is set", got)
	}
	input.Input("12+8.50")
	if value.Peek() != 1000 || !slicesEqual(events, []string{"input 12+8.50"}) {
		t.Fatalf("typing a sum committed: minor %d, events %q", value.Peek(), events)
	}
	if got, _ := input.Attr("aria-invalid"); got != "false" {
		t.Errorf("aria-invalid = %q while a sum evaluates, want false", got)
	}
	if got := preview(); got != "= 20.50" {
		t.Errorf("preview = %q, want %q", got, "= 20.50")
	}
	if got, _ := input.Attr("aria-describedby"); got != "amount-err amount-prev" {
		t.Errorf("aria-describedby = %q, want amount-err amount-prev", got)
	}

	events = nil
	input.KeyDown("Enter")
	if value.Peek() != 2050 {
		t.Errorf("Enter committed minor %d, want 2050", value.Peek())
	}
	if want := []string{"input 20.50", "change 2050"}; !slicesEqual(events, want) {
		t.Errorf("events = %q, want %q", events, want)
	}
	if got := preview(); got != "" {
		t.Errorf("preview after Enter = %q, want empty", got)
	}

	input.Input("12+")
	if got, _ := input.Attr("aria-invalid"); got != "false" {
		t.Errorf("aria-invalid = %q while a sum is typed, want false", got)
	}
	input.KeyDown("Enter")
	if got, _ := input.Attr("aria-invalid"); got != "true" {
		t.Errorf("aria-invalid = %q for an unfinished sum after Enter, want true", got)
	}
	if value.Peek() != 2050 {
		t.Errorf("an unfinished sum changed minor to %d", value.Peek())
	}

	input.Input("5.5")
	events = nil
	input.KeyDown("Enter")
	if value.Peek() != 550 || len(events) != 0 {
		t.Errorf("a plain amount on Enter: minor %d, events %q; want 550 and none", value.Peek(), events)
	}
}

func TestCurrencyFieldWithoutEvaluateKeepsHTML(t *testing.T) {
	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		return CurrencyField(ctx, CurrencyFieldOpts{Common: Common{ID: "amount"}, Label: Lit("Amount"), Value: rx.New(int64(1)), Currency: "USD", Scale: 2})
	})
	ssr := testkit.RenderSSR(t, app.New(mux), "/")
	for _, bad := range []string{"amount-prev", `inputmode="text"`, "amount-err amount-prev"} {
		if strings.Contains(ssr.HTML, bad) {
			t.Errorf("without Evaluate the field renders %q", bad)
		}
	}
	if !strings.Contains(ssr.HTML, `inputmode="decimal"`) || !strings.Contains(ssr.HTML, `aria-describedby="amount-err"`) {
		t.Errorf("without Evaluate the field lost its attributes: %s", ssr.HTML)
	}
}

func TestCurrencyFieldEvaluateSSRHasPreviewRegion(t *testing.T) {
	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		return CurrencyField(ctx, CurrencyFieldOpts{Common: Common{ID: "amount"}, Label: Lit("Amount"), Value: rx.New(int64(1)), Currency: "USD", Scale: 2, Evaluate: testSum, InputMode: "numeric"})
	})
	ssr := testkit.RenderSSR(t, app.New(mux), "/")
	for _, want := range []string{`id="amount-prev"`, `inputmode="numeric"`, `aria-describedby="amount-err amount-prev"`} {
		if !strings.Contains(ssr.HTML, want) {
			t.Errorf("SSR HTML lacks %s", want)
		}
	}
}

func slicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
