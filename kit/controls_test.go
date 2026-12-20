//go:build !js || !wasm

package kit

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func attrOf(t *testing.T, el *testkit.TestEl, name string) string {
	t.Helper()
	v, _ := el.Attr(name)
	return v
}

func TestRatingKeyboardAndPointer(t *testing.T) {
	value := rx.New(0)
	var got []int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Rating(ctx, RatingOpts{Common: Common{ID: "r"}, Label: Lit("Quality"), Value: value, Clearable: true, OnChange: func(v int) { got = append(got, v) }})
	})
	if n := len(dom.QueryAll(`[role="radio"]`)); n != 5 {
		t.Fatalf("got %d stars, want 5", n)
	}
	first := dom.ByRole("radio", "1 of 5")
	if tab := attrOf(t, first, "tabindex"); tab != "0" {
		t.Errorf("got tabindex %q on the first star with no rating, want 0", tab)
	}
	dom.ByRole("radio", "3 of 5").Click()
	if value.Peek() != 3 {
		t.Fatalf("got %d after a click on the third star, want 3", value.Peek())
	}
	if a := attrOf(t, dom.ByRole("radio", "3 of 5"), "aria-checked"); a != "true" {
		t.Errorf("got aria-checked %q, want true", a)
	}
	if tab := attrOf(t, dom.ByRole("radio", "1 of 5"), "tabindex"); tab != "-1" {
		t.Errorf("got tabindex %q on an unchosen star, want -1", tab)
	}
	dom.ByRole("radio", "3 of 5").KeyDown("ArrowRight")
	dom.ByRole("radio", "4 of 5").KeyDown("End")
	dom.ByRole("radio", "5 of 5").KeyDown("Home")
	if value.Peek() != 1 {
		t.Errorf("got %d after ArrowRight, End and Home, want 1", value.Peek())
	}
	dom.ByRole("radio", "1 of 5").Click()
	if value.Peek() != 0 {
		t.Errorf("got %d after choosing the chosen star again, want 0 (Clearable)", value.Peek())
	}
	if want := []int{3, 4, 5, 1, 0}; !slices.Equal(got, want) {
		t.Errorf("got OnChange %v, want %v", got, want)
	}
}

func TestRatingReadOnlyIgnoresInput(t *testing.T) {
	value := rx.New(2)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Rating(ctx, RatingOpts{Label: Lit("Quality"), Value: value, ReadOnly: func(*rx.Track) bool { return true }})
	})
	dom.ByRole("radio", "4 of 5").Click()
	dom.ByRole("radio", "2 of 5").KeyDown("ArrowRight")
	if value.Peek() != 2 {
		t.Errorf("got %d, want the read-only rating to stay 2", value.Peek())
	}
}

func TestPinInputTypesAndPastes(t *testing.T) {
	value := rx.New("")
	var changes []string
	done := ""
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return PinInput(ctx, PinInputOpts{Common: Common{ID: "pin"}, Label: Lit("Code"), Value: value, Length: 4,
			OnChange: func(s string) { changes = append(changes, s) }, OnComplete: func(s string) { done = s }})
	})
	cell := func(i int) *testkit.TestEl { return dom.QueryAll("#pin-" + string(rune('0'+i)))[0] }
	cell(0).Input("1")
	cell(1).Input("x") // refused: digits only
	cell(1).Input("2")
	if value.Peek() != "12" {
		t.Fatalf("got %q after typing 1, x, 2, want 12", value.Peek())
	}
	cell(0).Input("9876") // a paste fills every cell and drops the surplus
	if value.Peek() != "9876" || done != "9876" {
		t.Errorf("got value %q and completion %q after a paste, want 9876 for both", value.Peek(), done)
	}
	cell(3).KeyDown("Backspace") // the cell holds 6, so this deletes nothing itself
	cell(1).Input("")
	if value.Peek() != "976" {
		t.Errorf("got %q after clearing the second cell, want 976", value.Peek())
	}
	if len(changes) == 0 {
		t.Error("OnChange never ran")
	}
	if dir := attrOf(t, dom.QueryAll(`[role="group"]`)[0], "dir"); dir != "ltr" {
		t.Errorf("got dir %q, want ltr in every language", dir)
	}
}

func TestPinInputAlphanumericAndMask(t *testing.T) {
	value := rx.New("")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return PinInput(ctx, PinInputOpts{Common: Common{ID: "p"}, Label: Lit("Code"), Value: value, Length: 3, Alphanumeric: true, Mask: true})
	})
	cell := dom.QueryAll("#p-0")[0]
	cell.Input("aB3")
	if value.Peek() != "aB3" {
		t.Errorf("got %q, want aB3", value.Peek())
	}
	if kind := attrOf(t, cell, "type"); kind != "password" {
		t.Errorf("got type %q, want password for a masked code", kind)
	}
}

func TestToggleGroupSingleAndMultiple(t *testing.T) {
	options := []Option{{Value: "b", Label: Lit("Bold")}, {Value: "i", Label: Lit("Italic")}, {Value: "u", Label: Lit("Underline")}}
	for _, multiple := range []bool{false, true} {
		values := NewList()
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return ToggleGroup(ctx, ToggleGroupOpts{Label: Lit("Style"), Values: values, Options: options, Multiple: multiple})
		})
		dom.ByText("Bold").Click()
		dom.ByText("Italic").Click()
		want := []string{"i"}
		if multiple {
			want = []string{"b", "i"}
		}
		if !slices.Equal(values.Peek(), want) {
			t.Errorf("Multiple=%v: got %v, want %v", multiple, values.Peek(), want)
		}
		dom.ByText("Italic").Click()
		if multiple && !slices.Equal(values.Peek(), []string{"b"}) || !multiple && len(values.Peek()) != 0 {
			t.Errorf("Multiple=%v: got %v after pressing Italic again", multiple, values.Peek())
		}
	}
}

func TestCheckboxGroupSelectAll(t *testing.T) {
	values := NewList("a")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CheckboxGroup(ctx, CheckboxGroupOpts{Common: Common{ID: "cg"}, Legend: Lit("Days"), Values: values, SelectAll: true,
			Options: []Option{{Value: "a", Label: Lit("Mon")}, {Value: "b", Label: Lit("Tue")}, {Value: "c", Label: Lit("Wed"), Disabled: true}}})
	})
	all := dom.QueryAll("#cg-all")[0]
	if m := attrOf(t, all, "aria-checked"); m != "mixed" {
		t.Errorf("got aria-checked %q with one of two enabled options chosen, want mixed", m)
	}
	all.Click()
	if !slices.Equal(values.Peek(), []string{"a", "b"}) {
		t.Errorf("got %v after Select all, want a and b (the disabled option stays out)", values.Peek())
	}
	all.Click()
	if len(values.Peek()) != 0 {
		t.Errorf("got %v after clearing all, want none", values.Peek())
	}
	dom.QueryAll("#cg-1")[0].Check(true)
	if !slices.Equal(values.Peek(), []string{"b"}) {
		t.Errorf("got %v after checking Tue, want b", values.Peek())
	}
}

func TestCheckboxGroupNameAndLimit(t *testing.T) {
	values := NewList("a")
	var calls int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CheckboxGroup(ctx, CheckboxGroupOpts{Common: Common{ID: "group"}, Name: "choices", Values: values, Max: 2,
			Options: []Option{{Value: "a", Label: Lit("A")}, {Value: "b", Label: Lit("B")}, {Value: "c", Label: Lit("C")}}, OnChange: func([]string) { calls++ }})
	})
	if got := attrOf(t, dom.QueryAll("#group-0")[0], "name"); got != "choices" {
		t.Fatalf("name %q, want choices", got)
	}
	dom.QueryAll("#group-1")[0].Check(true)
	dom.QueryAll("#group-2")[0].Check(true)
	if got := values.Peek(); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("got values %v, want [a b]", got)
	}
	if calls != 1 {
		t.Errorf("got %d change callbacks, want 1", calls)
	}
}

func TestChipToggleAndRemove(t *testing.T) {
	selected := rx.New(false)
	removed := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Chip(ctx, ChipOpts{Label: Lit("Open"), Selected: selected, Removable: true, OnRemove: func() { removed++ }})
	})
	dom.ByRole("button", "Remove Open").Click()
	if removed != 1 {
		t.Errorf("got %d removals, want 1", removed)
	}
	dom.QueryAll(`[aria-pressed]`)[0].Click()
	if !selected.Peek() {
		t.Error("got an unselected chip after a click, want selected")
	}
}

func TestSearchFieldSearchesOnEnterAndClear(t *testing.T) {
	value := rx.New("")
	var searched []string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return SearchField(ctx, SearchFieldOpts{Common: Common{ID: "s"}, Label: Lit("Find"), Value: value, Clearable: true, Submit: true,
			OnSearch: func(q string) { searched = append(searched, q) }})
	})
	in := dom.ByRole("searchbox")
	in.Input("gauge")
	in.KeyDown("Enter")
	dom.ByRole("button", "Search").Click()
	dom.ByRole("button", "Clear").Click()
	if want := []string{"gauge", "gauge", ""}; !slices.Equal(searched, want) {
		t.Errorf("got searches %q, want %q", searched, want)
	}
	if value.Peek() != "" {
		t.Errorf("got value %q after clear, want empty", value.Peek())
	}
	if !dom.ByRole("search").Exists() {
		t.Error("the field is not in a search landmark")
	}
}

func TestRangeSliderKeepsTheThumbsApart(t *testing.T) {
	low, high := rx.New(20.0), rx.New(60.0)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return RangeSlider(ctx, RangeSliderOpts{Common: Common{ID: "rs"}, Label: Lit("Price"), Low: low, High: high, MinGap: 10})
	})
	dom.QueryAll("#rs-low")[0].Input("75")
	if low.Peek() != 50 {
		t.Errorf("got low %v after dragging past high less the gap, want 50", low.Peek())
	}
	dom.QueryAll("#rs-high")[0].Input("45")
	if high.Peek() != 60 {
		t.Errorf("got high %v after dragging below low plus the gap, want 60 (50+10)", high.Peek())
	}
	if name := attrOf(t, dom.QueryAll("#rs-low")[0], "aria-label"); name != "Price Minimum" {
		t.Errorf("got name %q, want %q", name, "Price Minimum")
	}
}

func TestRangeSliderBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name          string
		lower, locked bool
		policy        RangePolicy
		gap, limit    float64
		input         string
		low, high     float64
	}{
		{"locked upper end", true, true, RangeClamp, 0, 0, "1", 0.6, 1},
		{"locked lower end", false, true, RangeClamp, 0, 0, "0", 0, 0.4},
		{"gap exceeds scale", true, false, RangeClamp, 2, 0, "0.8", 0, 1},
		{"fractional minimum", true, false, RangeClamp, 0.21, 0, "0.5", 0.3, 0.6},
		{"fractional maximum", false, false, RangeClamp, 0, 0.39, "1", 0.2, 0.5},
		{"minimum takes priority", false, false, RangeClamp, 0.5, 0.3, "1", 0.2, 0.7},
		{"push upper", true, false, RangePush, 0.3, 0, "1", 0.7, 1},
		{"push lower", false, false, RangePush, 0.3, 0, "0", 0, 0.3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			low, high := rx.New(0.2), rx.New(0.6)
			inputs, commits := 0, 0
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return RangeSlider(ctx, RangeSliderOpts{Common: Common{ID: "rs"}, Label: Lit("Interval"), Low: low, High: high, Max: 1, Step: 0.1, MinGap: tc.gap, MaxGap: tc.limit, Policy: tc.policy, Locked: tc.locked,
					OnInput: func(a, b float64) { inputs++ }, OnChange: func(a, b float64) { commits++ }})
			})
			id := "#rs-high"
			if tc.lower {
				id = "#rs-low"
			}
			thumb := dom.QueryAll(id)[0]
			thumb.Input(tc.input)
			thumb.Change(tc.input)
			if low.Peek() != tc.low || high.Peek() != tc.high || inputs != 1 || commits != 1 {
				t.Fatalf("got [%v,%v] and %d inputs, %d commits, want [%v,%v] and one each", low.Peek(), high.Peek(), inputs, commits, tc.low, tc.high)
			}
		})
	}
}

func TestComboboxCustomTextAndOptions(t *testing.T) {
	value := rx.New("")
	var changed []string
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Combobox(ctx, ComboboxOpts{Common: Common{ID: "cx"}, Label: Lit("City"), Value: value, AllowCustom: true,
			Options:  []Option{{Value: "ber", Label: Lit("Berlin")}, {Value: "bog", Label: Lit("Bogota")}},
			OnChange: func(v string) { changed = append(changed, v) }})
	})
	in := dom.ByRole("combobox")
	in.Input("Atlantis")
	in.KeyDown("Enter")
	if value.Peek() != "Atlantis" {
		t.Errorf("got %q, want the typed text to be the value", value.Peek())
	}
	in.Input("bog")
	if opts := dom.QueryAll(`[role="option"]`); len(opts) != 1 {
		t.Errorf("got %d options for the query bog, want 1", len(opts))
	}
	dom.ByRole("option", "Bogota").Click()
	if value.Peek() != "bog" {
		t.Errorf("got %q after choosing Bogota, want bog", value.Peek())
	}
	in.Input("zzz")
	if dom.ByText("No matches").Exists() == false {
		t.Error("no message when nothing matches")
	}
	if want := []string{"Atlantis", "bog"}; !slices.Equal(changed, want) {
		t.Errorf("got OnChange %q, want %q", changed, want)
	}
}

func TestMultiSelectAddsRemovesAndLimits(t *testing.T) {
	values := NewList()
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return MultiSelect(ctx, MultiSelectOpts{Common: Common{ID: "ms"}, Label: Lit("Tags"), Values: values, Max: 2,
			Options: []Option{{Value: "a", Label: Lit("Alpha")}, {Value: "b", Label: Lit("Beta")}, {Value: "c", Label: Lit("Gamma")}}})
	})
	in := dom.ByRole("combobox")
	in.KeyDown("ArrowDown")
	dom.ByRole("option", "Alpha").Click()
	dom.ByRole("option", "Beta").Click()
	dom.ByRole("option", "Gamma").Click()
	if !slices.Equal(values.Peek(), []string{"a", "b"}) {
		t.Fatalf("got %v, want a and b (Max is 2)", values.Peek())
	}
	if !dom.ByText("Maximum of 2 reached").Exists() {
		t.Error("the limit was not announced")
	}
	if got := attrOf(t, dom.QueryAll(`[role="option"]`)[0], "aria-selected"); got != "true" {
		t.Errorf("got aria-selected %q on a chosen option, want true", got)
	}
	dom.ByRole("button", "Remove Alpha").Click()
	if !slices.Equal(values.Peek(), []string{"b"}) {
		t.Errorf("got %v after removing Alpha, want b", values.Peek())
	}
	in.KeyDown("Backspace")
	if len(values.Peek()) != 0 {
		t.Errorf("got %v after Backspace in the empty field, want none", values.Peek())
	}
}

func TestLinkExternalAndDisabled(t *testing.T) {
	disabled := rx.New(false)
	calls := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			Link(ctx, LinkOpts{Common: Common{ID: "local", Disabled: disabled.Get}, Label: Lit("Local"), Href: "/local", OnClick: func() { calls++ }}),
			Link(ctx, LinkOpts{Common: Common{ID: "x"}, Label: Lit("Docs"), Href: "https://example.com/docs", External: true}),
			Link(ctx, LinkOpts{Common: Common{ID: "n"}, Label: Lit("Nowhere")}))
	})
	ext := dom.QueryAll("#x")[0]
	if v := attrOf(t, ext, "target"); v != "_blank" {
		t.Errorf("got target %q, want _blank", v)
	}
	if v := attrOf(t, ext, "rel"); !strings.Contains(v, "noopener") {
		t.Errorf("got rel %q, want noopener", v)
	}
	if !strings.Contains(ext.Text(), "opens in a new tab") {
		t.Errorf("got %q, want the spoken new tab hint", ext.Text())
	}
	if tag := dom.QueryAll("#n")[0]; attrOf(t, tag, "href") != "" {
		t.Error("a link with no Href has an href")
	}
	for _, off := range []bool{false, true, false} {
		disabled.Set(off)
		dom.Flush()
		el := dom.QueryAll("#local")[0]
		if _, ok := el.Attr("href"); ok == off {
			t.Errorf("disabled %v, href present %v", off, ok)
		}
		el.Click()
	}
	if calls != 2 {
		t.Errorf("got %d callbacks, want 2", calls)
	}
}

func TestFieldsetDisablesItsControls(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Fieldset(ctx, FieldsetOpts{Common: Common{ID: "fs", Disabled: func(*rx.Track) bool { return true }}, Legend: Lit("Contact"),
			Body: func(ctx context.Context) h.Node { return TextField(ctx, TextFieldOpts{Label: Lit("Email")}) }})
	})
	if _, ok := dom.QueryAll("fieldset")[0].Attr("disabled"); !ok {
		t.Error("the fieldset is not disabled")
	}
}

func TestKbdSplitsCombinations(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"Ctrl+K", []string{"Ctrl", "K"}}, {"Esc", []string{"Esc"}}, {"Ctrl++", []string{"Ctrl", "+"}}, {"+", []string{"+"}}, {"", nil},
	}
	for _, tt := range tests {
		if got := splitKeys(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("splitKeys(%q) got %q, want %q", tt.in, got, tt.want)
		}
	}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node { return Kbd(ctx, KbdOpts{Keys: "Ctrl+K", Label: Lit("Control K")}) })
	if n := len(dom.QueryAll("kbd")); n != 3 {
		t.Errorf("got %d kbd elements, want 3 (the group and two keys)", n)
	}
}

func TestTextFieldRowsAndAutoGrow(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return TextField(ctx, TextFieldOpts{Common: Common{ID: "ta"}, Label: Lit("Notes"), Multiline: true, Rows: 6, AutoGrow: true, MaxLength: 10})
	})
	ta := dom.QueryAll("#ta")[0]
	if v := attrOf(t, ta, "rows"); v != "6" {
		t.Errorf("got rows %q, want 6", v)
	}
	if v := attrOf(t, ta, "data-grow"); v != "true" {
		t.Errorf("got data-grow %q, want true", v)
	}
	if v := attrOf(t, ta, "aria-describedby"); !strings.Contains(v, "ta-count") {
		t.Errorf("got aria-describedby %q, want the counter in it", v)
	}
}

func TestCatalogsHaveTheSameKeys(t *testing.T) {
	en := Catalog("en")
	for _, locale := range []string{"es", "ar"} {
		other := Catalog(locale)
		if len(other) != len(en) {
			t.Errorf("%s has %d messages, en has %d", locale, len(other), len(en))
		}
		for key := range en {
			if other[key] == "" {
				t.Errorf("%s has no message for %s", locale, key)
			}
		}
	}
}

func TestNoMatchesKeepsTheListAndTheText(t *testing.T) {
	options := []Option{{Value: "ber", Label: Lit("Berlin")}, {Value: "cai", Label: Lit("Cairo")}}
	builders := map[string]func(ctx context.Context) h.Node{
		"combobox": func(ctx context.Context) h.Node {
			return Combobox(ctx, ComboboxOpts{Label: Lit("City"), Value: rx.New(""), Options: options})
		},
		"multiselect": func(ctx context.Context) h.Node {
			return MultiSelect(ctx, MultiSelectOpts{Label: Lit("Cities"), Values: NewList(), Options: options})
		},
		"select": func(ctx context.Context) h.Node {
			return Select(ctx, SelectOpts{Label: Lit("City"), Value: rx.New(""), Options: options, Searchable: true})
		},
	}
	for name, build := range builders {
		t.Run(name, func(t *testing.T) {
			dom := testkit.Mount(t, build)
			in := dom.ByRole("combobox")
			in.Input("zzz")
			if v := attrOf(t, in, "aria-expanded"); v != "true" {
				t.Fatalf("got aria-expanded %q after typing, want true", v)
			}
			if n := len(dom.QueryAll(`[role="listbox"]`)); n != 1 {
				t.Errorf("got %d listboxes while expanded with no match, want 1", n)
			}
			if id := attrOf(t, in, "aria-controls"); len(dom.QueryAll("#"+id)) != 1 {
				t.Errorf("aria-controls %q points at nothing", id)
			}
			if n := len(dom.QueryAll(`[aria-live="polite"]`)); n == 0 {
				t.Error("no polite live region")
			}
			if !dom.ByText("No matches").Exists() {
				t.Error("the no-matches message is not shown")
			}
			in.KeyDown("ArrowDown")
			in.KeyDown("Enter")
			if got := in.Value(); got != "zzz" {
				t.Errorf("got %q after ArrowDown and Enter, want the typed text kept", got)
			}
		})
	}
}

func TestLitsMakesOneLiteralEach(t *testing.T) {
	got := Lits("Mon", "Tue")
	if len(got) != 2 || got[0].Zero() || got[1].Zero() {
		t.Fatalf("got %d texts, want 2 literals", len(got))
	}
	if got := Lits(); len(got) != 0 {
		t.Errorf("got %d texts, want none", len(got))
	}
}

// A group has its own public ID. Individual targets keep their suffixes
// so focus management and existing selectors continue to work.
func TestControlCommonIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, role, part string
		render           func(context.Context, Common) h.Node
	}{
		{"money", "", "", func(ctx context.Context, c Common) h.Node {
			return Money(ctx, MoneyOpts{Common: c, Value: Amount{Minor: 1250, Currency: "USD", Scale: 2}})
		}},
		{"rating", "radiogroup", "-1", func(ctx context.Context, c Common) h.Node {
			return Rating(ctx, RatingOpts{Common: c, Label: Lit("Stars"), Value: rx.New(0)})
		}},
		{"fractional", "radiogroup", "-1", func(ctx context.Context, c Common) h.Node {
			return Rating(ctx, RatingOpts{Common: c, Label: Lit("Stars"), Fractional: rx.New(0.5), Step: 0.5})
		}},
		{"range", "group", "-low", func(ctx context.Context, c Common) h.Node {
			return RangeSlider(ctx, RangeSliderOpts{Common: c, Label: Lit("Range"), Low: rx.New(1.0), High: rx.New(3.0)})
		}},
		{"pin", "group", "-0", func(ctx context.Context, c Common) h.Node {
			return PinInput(ctx, PinInputOpts{Common: c, Label: Lit("PIN"), Value: rx.New("")})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			label := rx.New("Custom name")
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return tc.render(ctx, Common{ID: "sample", AriaLabel: Fn(label.Get), Attrs: []h.Item{h.Attr("data-test", "extra")}})
			})
			matches := dom.QueryAll("#sample")
			if len(matches) != 1 {
				t.Fatalf("got %d matches for the supplied ID, want 1", len(matches))
			}
			if tc.role != "" && attrOf(t, matches[0], "role") != tc.role {
				t.Errorf("got role %q, want %q", attrOf(t, matches[0], "role"), tc.role)
			}
			if tc.part != "" && len(dom.QueryAll("#sample"+tc.part)) != 1 {
				t.Errorf("missing child #sample%s", tc.part)
			}
			if n := len(dom.QueryAll(`[data-test="extra"]`)); n != 1 {
				t.Errorf("got %d copies of custom attribute, want 1", n)
			}
			label.Set("Updated")
			dom.Flush()
			if got := attrOf(t, matches[0], "aria-label"); got != "Updated" || attrOf(t, matches[0], "aria-labelledby") != "" {
				t.Errorf("got aria-label %q, want Updated without a competing label reference", got)
			}
			if tc.role != "" {
				label.Set(" ")
				dom.Flush()
				visible := dom.QueryAll("#sample-label")[0].Text()
				if got := attrOf(t, matches[0], "aria-label"); got != visible || got == "" {
					t.Errorf("got fallback name %q, want %q", got, visible)
				}
			}
		})
	}
}
