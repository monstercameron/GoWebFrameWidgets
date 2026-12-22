package kit

import (
	"context"
	"math"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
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
	// InputMode is the inputmode attribute, which chooses the keyboard a phone
	// shows. Empty means "decimal", or "text" when Evaluate is set, because the
	// decimal keypad has no + or -. A value that is not an inputmode keyword is
	// reported in development.
	InputMode string
	// Evaluate turns text that is not a plain amount, such as a sum, into minor
	// units. It returns ok false for text it cannot read. While it returns ok
	// the draft is not invalid, and a preview under the field shows the answer.
	// Text that nothing can read yet, such as "12+", is an error only after Enter
	// or blur, so the error does not flash while a sum is typed. Enter and blur
	// replace the text with the answer and commit Value. This package ships no
	// evaluator; the application supplies one. Evaluate runs on each edit, so keep
	// it quick and free of side effects.
	Evaluate func(text string) (minor int64, ok bool)
	OnInput  func(string)
	OnChange func(int64)
}

// CurrencyField edits localized decimal text while storing exact minor units.
// Invalid and incomplete drafts remain visible and never alter Value.
func CurrencyField(ctx context.Context, o CurrencyFieldOpts) h.Node {
	if ds.Dev {
		warn("CurrencyField", o.Common, o.Label, o.problems())
	}
	if o.Value == nil {
		o.Value = rx.New(int64(0))
	}
	if o.Scale > 9 {
		o.Scale = 2
	}
	id := o.ElementID(ctx, "currency")
	decimal, _ := currencySeparators(o.Locale)
	display := func(minor int64) string {
		return strings.Replace(formatMinor(minor, o.Scale), ".", decimal, 1)
	}
	draft := o.Draft
	if draft == nil {
		draft = rx.New(display(o.Value.Peek()))
		rx.WatchSync(ctx, func(t *rx.Track) {
			minor := o.Value.Get(t)
			if parsed, ok := parseCurrency(draft.Peek(), o.Scale, o.Locale); !ok || parsed != minor {
				draft.Set(display(minor))
			}
		})
	}
	// evaluate reads text that is not a plain amount. The preview and the answer
	// both come from here, so they cannot disagree.
	evaluate := func(raw string) (int64, bool) {
		if o.Evaluate == nil || strings.TrimSpace(raw) == "" {
			return 0, false
		}
		if _, plain := parseCurrency(raw, o.Scale, o.Locale); plain {
			return 0, false
		}
		return o.Evaluate(raw)
	}
	preview := func(raw string) string {
		minor, ok := evaluate(raw)
		if !ok {
			return ""
		}
		return Msg("kit.currency.preview", i18n.Str("amount", display(minor))).Resolve(ctx)
	}
	// The preview is drawn at once. Its spoken form waits for typing to pause, so
	// a sum is not announced on every keystroke.
	announced := rx.New("")
	pause := func() {}
	if o.Evaluate != nil {
		pause = rx.Debounce(ctx, ds.Duration("--fw-delay-search"), func() { announced.Set(preview(draft.Peek())) })
	}
	// applied is the text that Enter or blur last wrote. The change event that the
	// browser fires for that same write is not reported a second time.
	applied := ""
	// typing holds back the error for text that may become a sum.
	typing := rx.New(false)
	locked := func() bool { return o.IsDisabled(rx.Untracked()) || orFalse(o.ReadOnly, rx.Untracked()) }
	write := func(s string) {
		if locked() {
			return
		}
		applied = ""
		draft.Set(s)
		if minor, ok := parseCurrency(s, o.Scale, o.Locale); ok {
			o.Value.Set(minor)
		}
		if o.Evaluate != nil {
			typing.Set(true)
			if preview(s) == "" {
				announced.Set("")
			} else {
				pause()
			}
		}
	}
	// apply replaces a sum with its answer and fires the callbacks a typed amount
	// fires: OnInput for the new text, then OnChange for the committed value.
	apply := func() {
		typing.Set(false)
		minor, ok := evaluate(draft.Peek())
		if !ok || locked() {
			return
		}
		text := display(minor)
		applied = text
		announced.Set("")
		draft.Set(text)
		o.Value.Set(minor)
		emit(o.OnInput, text)
		emit(o.OnChange, minor)
	}
	invalid := func(t *rx.Track) bool {
		if orFalse(o.Invalid, t) {
			return true
		}
		raw := draft.Get(t)
		if raw == "" {
			return o.Required
		}
		if _, ok := evaluate(raw); ok || typing.Get(t) {
			return false
		}
		_, ok := parseCurrency(raw, o.Scale, o.Locale)
		return !ok
	}
	if o.Error.Zero() {
		o.Error = Msg("kit.currency.invalid")
	}
	mode := o.InputMode
	var described []string
	if o.Evaluate != nil {
		described = []string{previewID(id)}
		if mode == "" {
			mode = "text"
		}
	}
	if mode == "" {
		mode = "decimal"
	}
	in := append(inputBase(ctx, id, o.Common, o.Required, invalid, true, described...), h.Type("text"), h.Attr("inputmode", mode), h.Attr("data-currency", strings.ToUpper(o.Currency)), h.BindValueFn(draft.Get, write), readOnlyItem(o.ReadOnly))
	in = append(in, valueEvents(o.OnInput, func(s string) {
		if applied != "" && s == applied {
			applied = ""
			return
		}
		if minor, ok := parseCurrency(s, o.Scale, o.Locale); ok {
			emit(o.OnChange, minor)
		}
	})...)
	if o.Evaluate != nil {
		in = append(in,
			h.OnKeyDown(func(e h.Event) {
				if e.Key() == "Enter" && !e.IsComposing() {
					apply()
				}
			}),
			h.OnBlur(func(h.Event) { apply() }))
	}
	in = append(in, o.Attrs...)
	items := []h.Item{cField.Sheet(), fieldLabel(ctx, id, o.Label, o.Required), h.Input(in...), descNode(ctx, id, o.Common), errorRegion(ctx, id, invalid, o.Error, o.Common)}
	if o.Evaluate != nil {
		items = append(items,
			h.P(cHint.Sheet(), h.ID(previewID(id)), h.Text(func(t *rx.Track) string { return preview(draft.Get(t)) })),
			h.Span(ds.SrOnly, h.Aria("live", "polite"), h.Text(announced.Get)))
	}
	return o.Themed(h.Div(append(items, o.MotionItems()...)...), true)
}

// previewID is the id of the line that shows the answer of an Evaluate.
func previewID(id string) string { return id + "-prev" }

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
