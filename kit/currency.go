package kit

import (
	"context"
	"math"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
)

// Amount is an exact monetary amount. Minor is an integer in units of 10^-Scale;
// no conversion through float64 is performed.
type Amount struct {
	Minor    int64
	Currency string
	Scale    uint8
}

// MoneyFormat formats a monetary amount for display. The callback receives the
// exact amount, currency code, scale, and locale; use it for full CLDR support.
type MoneyFormat func(minor int64, currency string, scale uint8, locale string) string

// MoneyOpts parameterises the inline Money renderer.
type MoneyOpts struct {
	Common
	Value      Amount
	ValueFn    rx.Getter[Amount] // Live amount. Takes precedence over Value.
	Locale     string
	Format     MoneyFormat
	Accounting bool
	Neutral    bool
	AriaLabel  Text
}

// Money renders an exact amount inline. Its fallback formatter uses locale
// decimal and grouping separators; applications can provide full currency
// placement and symbol rules through Format.
func Money(ctx context.Context, o MoneyOpts) h.Node {
	format := func(amount Amount) string {
		if amount.Scale > 9 {
			amount.Scale = 2
		}
		value := formatMoney(amount, o.Locale, o.Format, o.Accounting)
		if o.Neutral {
			value = strings.TrimPrefix(strings.TrimPrefix(value, "-"), "−")
			value = strings.TrimPrefix(strings.TrimSuffix(value, ")"), "(")
		}
		return value
	}
	items := []h.Item{ds.TNum}
	if o.ID != "" {
		items = append(items, h.ID(o.ID))
	}
	if o.ValueFn == nil {
		items = append(items, h.T(format(o.Value)))
	} else {
		text := rx.NewMemo(ctx, func(t *rx.Track) string { return format(o.ValueFn(t)) })
		items = append(items, h.Text(text.Get), feedback.Change(o.Common, text.Get, "fade"))
	}
	label := o.AriaLabel
	if label.Zero() {
		label = o.Common.AriaLabel
	}
	if !label.Zero() {
		// A generic span cannot expose an accessible name.
		items = append(items, h.Role("group"), label.Attr(ctx, "aria-label"))
	}
	items = append(items, o.Attrs...)
	items = append(items, o.inlineMotionItems()...)
	return o.Themed(h.Span(items...), false)
}

// CurrencyFieldOpts parameterises CurrencyField.
type CurrencyFieldOpts struct {
	Common
	Label    Text
	Value    *rx.Signal[int64]
	Draft    *rx.Signal[string] // preserves partial and invalid edits; nil creates an internal draft
	Currency string
	Scale    uint8
	Locale   string
	Required bool
	ReadOnly rx.Getter[bool]
	Invalid  rx.Getter[bool]
	Error    Text
	OnInput  func(string)
	OnChange func(int64)
}

// CurrencyField edits localized decimal text while storing exact minor units.
// Invalid and incomplete drafts remain visible and never alter Value.
func CurrencyField(ctx context.Context, o CurrencyFieldOpts) h.Node {
	if o.Value == nil {
		o.Value = rx.New(int64(0))
	}
	if o.Scale > 9 {
		o.Scale = 2
	}
	id := o.ElementID(ctx, "currency")
	draft := o.Draft
	if draft == nil {
		decimal, _ := currencySeparators(o.Locale)
		display := func(minor int64) string {
			return strings.Replace(formatMinor(minor, o.Scale), ".", decimal, 1)
		}
		draft = rx.New(display(o.Value.Peek()))
		rx.WatchSync(ctx, func(t *rx.Track) {
			minor := o.Value.Get(t)
			if parsed, ok := parseCurrency(draft.Peek(), o.Scale, o.Locale); !ok || parsed != minor {
				draft.Set(display(minor))
			}
		})
	}
	locked := func() bool { return o.IsDisabled(rx.Untracked()) || orFalse(o.ReadOnly, rx.Untracked()) }
	write := func(s string) {
		if locked() {
			return
		}
		draft.Set(s)
		if minor, ok := parseCurrency(s, o.Scale, o.Locale); ok {
			o.Value.Set(minor)
		}
	}
	invalid := func(t *rx.Track) bool {
		if orFalse(o.Invalid, t) {
			return true
		}
		raw := draft.Get(t)
		if raw == "" {
			return o.Required
		}
		_, ok := parseCurrency(raw, o.Scale, o.Locale)
		return !ok
	}
	if o.Error.Zero() {
		o.Error = Msg("kit.currency.invalid")
	}
	in := append(inputBase(ctx, id, o.Common, o.Required, invalid, true), h.Type("text"), h.Attr("inputmode", "decimal"), h.Attr("data-currency", strings.ToUpper(o.Currency)), h.BindValueFn(draft.Get, write), readOnlyItem(o.ReadOnly))
	in = append(in, valueEvents(o.OnInput, func(s string) {
		if minor, ok := parseCurrency(s, o.Scale, o.Locale); ok {
			emit(o.OnChange, minor)
		}
	})...)
	in = append(in, o.Attrs...)
	return o.Themed(h.Div(append([]h.Item{cField.Sheet(), fieldLabel(ctx, id, o.Label, o.Required), h.Input(in...), descNode(ctx, id, o.Common), errorRegion(ctx, id, invalid, o.Error, o.Common)}, o.MotionItems()...)...), true)
}

func formatMinor(v int64, scale uint8) string {
	neg := v < 0
	// Avoid overflowing on MinInt64.
	mag := uint64(v)
	if neg {
		mag = uint64(-(v + 1)) + 1
	}
	whole := mag / pow10(scale)
	frac := mag % pow10(scale)
	s := strconv.FormatUint(whole, 10)
	if scale > 0 {
		digits := strconv.FormatUint(frac, 10)
		s += "." + strings.Repeat("0", int(scale)-len(digits)) + digits
	}
	if neg {
		s = "-" + s
	}
	return s
}

func pow10(scale uint8) uint64 {
	n := uint64(1)
	for i := uint8(0); i < scale; i++ {
		n *= 10
	}
	return n
}

func currencySeparators(locale string) (decimal, group string) {
	l := strings.ToLower(locale)
	if strings.HasPrefix(l, "de") || strings.HasPrefix(l, "es") || strings.HasPrefix(l, "fr") || strings.HasPrefix(l, "it") || strings.HasPrefix(l, "pt") || strings.HasPrefix(l, "ru") || strings.HasPrefix(l, "ar") {
		return ",", "."
	}
	return ".", ","
}

func parseCurrency(s string, scale uint8, locale string) (int64, bool) {
	if scale > 9 {
		return 0, false
	}
	s = strings.TrimSpace(strings.ReplaceAll(s, "−", "-"))
	if s == "" {
		return 0, false
	}
	decimal, group := currencySeparators(locale)
	s = strings.ReplaceAll(s, "\u00a0", group)
	s = strings.ReplaceAll(s, "\u202f", group)
	if strings.HasPrefix(strings.ToLower(locale), "ar") {
		var b strings.Builder
		for _, r := range s {
			switch r {
			case '\u066b':
				r = ','
			case '\u066c':
				r = '.'
			}
			if r >= '٠' && r <= '٩' {
				r = '0' + (r - '٠')
			}
			if r >= '۰' && r <= '۹' {
				r = '0' + (r - '۰')
			}
			b.WriteRune(r)
		}
		s = b.String()
	}
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	}
	if s == "" || strings.ContainsAny(s, "+-eE") {
		return 0, false
	}
	parts := strings.Split(s, decimal)
	if len(parts) > 2 || parts[0] == "" {
		return 0, false
	}
	frac := ""
	if len(parts) == 2 {
		frac = parts[1]
		if frac == "" || len(frac) > int(scale) {
			return 0, false
		}
	}
	// Reject misplaced grouping rather than silently changing an amount.
	if strings.Contains(parts[0], group) {
		digits := strings.Split(parts[0], group)
		if len(digits[0]) == 0 || len(digits[0]) > 3 {
			return 0, false
		}
		for _, block := range digits[1:] {
			if len(block) != 3 {
				return 0, false
			}
		}
		parts[0] = strings.Join(digits, "")
	}
	for _, p := range []string{parts[0], frac} {
		for _, r := range p {
			if r < '0' || r > '9' {
				return 0, false
			}
		}
	}
	whole, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return 0, false
	}
	fv := uint64(0)
	if frac != "" {
		fv, err = strconv.ParseUint(frac, 10, 64)
		if err != nil {
			return 0, false
		}
	}
	// A single digit in the fractional part denotes tenths at every scale.
	fv *= pow10(scale - uint8(len(frac)))
	base := pow10(scale)
	limit := uint64(math.MaxInt64)
	if neg {
		limit++
	}
	if fv > limit || whole > (limit-fv)/base {
		return 0, false
	}
	total := whole*base + fv
	if neg {
		if total > uint64(math.MaxInt64)+1 {
			return 0, false
		}
		if total == uint64(math.MaxInt64)+1 {
			return math.MinInt64, true
		}
		return -int64(total), true
	}
	if total > math.MaxInt64 {
		return 0, false
	}
	return int64(total), true
}

func formatMoney(m Amount, locale string, formatter MoneyFormat, accounting bool) string {
	if formatter != nil {
		return formatter(m.Minor, m.Currency, m.Scale, locale)
	}
	s := formatMinor(m.Minor, m.Scale)
	decimal, group := currencySeparators(locale)
	negative := strings.HasPrefix(s, "-")
	if negative {
		s = s[1:]
	}
	parts := strings.SplitN(s, ".", 2)
	whole := parts[0]
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + group + whole[i:]
	}
	s = whole
	if len(parts) == 2 {
		s += decimal + parts[1]
	}
	if m.Currency != "" {
		s += " " + strings.ToUpper(m.Currency)
	}
	if negative {
		if accounting {
			s = "(" + s + ")"
		} else {
			s = "−" + s
		}
	}
	return s
}
