package kit

import (
	"context"
	"slices"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/web/intl"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// Parts shared by the controls that group several inputs or keep a list.

// legendNode is a group's legend, with the required marker for sighted users
// and a spoken hint for screen readers.
// The hint for screen readers has the ID that requiredHint points at.
func legendNode(ctx context.Context, id string, label Text, required bool) h.Node {
	items := []h.Item{cLegend.Sheet(), label.Node(ctx)}
	if required {
		items = append(items, h.Span(cReq.Sheet(), h.Aria("hidden", "true"), h.T(" *")), h.Span(ds.SrOnly, h.ID(reqID(id)), Msg("kit.required").Node(ctx)))
	}
	return h.Legend(items...)
}

func reqID(id string) string { return id + "-req" }

// requiredHint is the extra aria-describedby id of a required group whose role
// is group, which ARIA gives no required state. The legend says "required" as
// part of the group's name; an AriaLabel replaces that name, so the group is
// described by the legend's hint instead.
func requiredHint(id string, c Common, required bool) []string {
	if !required || c.AriaLabel.Zero() {
		return nil
	}
	return []string{reqID(id)}
}

// rtl reports whether the page reads right to left, which decides what the
// arrow keys mean along a row.
func rtl(ctx context.Context) bool { return i18n.Dir(i18n.Locale(ctx)(rx.Untracked())) == "rtl" }

// nameOf is the text that names a control: the accessible label when it has
// one, else the visible label.
func nameOf(aria, label Text) Text {
	if aria.Zero() {
		return label
	}
	return aria
}

// with returns list with v added when on and removed when not, keeping the
// order of first selection. It never changes list itself.
func with(list []string, v string, on bool) []string {
	has := slices.Contains(list, v)
	switch {
	case on && !has:
		return append(slices.Clone(list), v)
	case !on && has:
		return slices.DeleteFunc(slices.Clone(list), func(s string) bool { return s == v })
	}
	return list
}

// NewList makes the signal that MultiSelect, CheckboxGroup and ToggleGroup keep
// their chosen values in. A plain rx.New cannot hold a slice, because slices
// cannot be compared.
func NewList(initial ...string) *rx.Signal[[]string] {
	return rx.NewEqual(initial, slices.Equal[[]string])
}

// listSignal returns the signal, or a fresh empty one when nothing was given.
func listSignal(s *rx.Signal[[]string]) *rx.Signal[[]string] {
	if s == nil {
		return NewList()
	}
	return s
}

// labelOf is the label of the option with the value, or the value itself.
func labelOf(options []Option, value string) (Text, bool) {
	for _, o := range options {
		if o.Value == value {
			return o.Label, true
		}
	}
	return Lit(value), false
}

// filled is a message whose placeholders take reactive values. The catalogue
// lookup keeps each "{name}" as written and the values go in on every read, so
// the text follows both the language and the numbers.
func filled(ctx context.Context, key string, names []string, values func(t *rx.Track) []string) rx.Getter[string] {
	args := make([]i18n.Arg, len(names))
	for i, n := range names {
		args[i] = i18n.Str(n, "{"+n+"}")
	}
	msg := Msg(key, args...).Getter(ctx)
	return func(t *rx.Track) string {
		s, vals := msg(t), values(t)
		for i, n := range names {
			s = strings.ReplaceAll(s, "{"+n+"}", vals[i])
		}
		return s
	}
}

func countID(id string) string { return id + "-count" }

// localNumber formats a number for the active language, with its digits, and
// follows a language switch because it reads the locale through the track.
func localNumber(ctx context.Context) func(t *rx.Track, v float64) string {
	locale := i18n.Locale(ctx)
	return func(t *rx.Track, v float64) string { return intl.FormatNumber(locale(t), v, intl.NumberOptions{}) }
}

// percent shows a fraction as a percentage in the active language, so the
// digits and the sign are the ones that language uses.
func percent(ctx context.Context, fraction rx.Getter[float64]) rx.Getter[string] {
	locale := i18n.Locale(ctx)
	return func(t *rx.Track) string {
		return intl.FormatNumber(locale(t), fraction(t), intl.NumberOptions{Style: "percent", MaximumFractionDigits: 0})
	}
}

// numberText shows a value as a number in the active language.
func numberText(ctx context.Context, value rx.Getter[float64]) rx.Getter[string] {
	number := localNumber(ctx)
	return func(t *rx.Track) string { return number(t, value(t)) }
}
