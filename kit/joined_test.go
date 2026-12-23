//go:build !js || !wasm

package kit

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestJoinedIsOneStripOnEveryRow(t *testing.T) {
	options := []Option{{Value: "a", Label: Lit("A")}, {Value: "b", Label: Lit("B")}}
	class := func(node func(context.Context) h.Node) string {
		dom := testkit.Mount(t, node)
		return attrOf(t, dom.QueryAll("#span")[0], "class")
	}
	for name, group := range map[string]func(wrap, joined bool) string{
		"Segmented": func(wrap, joined bool) string {
			return class(func(ctx context.Context) h.Node {
				return Segmented(ctx, SegmentedOpts{Common: Common{ID: "span"}, Label: Lit("Span"), Value: rx.New("a"), Options: options, Wrap: wrap, Joined: joined})
			})
		},
		"ToggleGroup": func(wrap, joined bool) string {
			return class(func(ctx context.Context) h.Node {
				return ToggleGroup(ctx, ToggleGroupOpts{Common: Common{ID: "span"}, Label: Lit("Span"), Values: NewList("a"), Options: options, Wrap: wrap, Joined: joined})
			})
		},
	} {
		if group(true, true) == group(true, false) {
			t.Errorf("%s: Joined does not change a wrapping group", name)
		}
		if group(false, true) != group(false, false) {
			t.Errorf("%s: Joined changes a group on one line", name)
		}
	}
}

func TestJoinedProblems(t *testing.T) {
	for _, tt := range []struct {
		joined, wrap, equal bool
		want                string
	}{
		{false, false, true, ""},
		{true, true, false, ""},
		{true, false, false, "without Wrap"},
		{true, true, true, "EqualWidth has no effect"},
	} {
		if got := strings.Join(joinedProblems(tt.joined, tt.wrap, tt.equal), " "); !strings.Contains(got, tt.want) || tt.want == "" && got != "" {
			t.Errorf("Joined %v, Wrap %v, EqualWidth %v: got %q, want %q", tt.joined, tt.wrap, tt.equal, got, tt.want)
		}
	}
}

func TestFullHex(t *testing.T) {
	for _, tt := range []struct {
		in, want string
		ok       bool
	}{
		{"#1f4fbf", "#1f4fbf", true},
		{" #1F4FBF ", "#1f4fbf", true},
		{"#abc", "#aabbcc", true},
		{"#ab", "#ab", false},
		{"1f4fbf", "1f4fbf", false},
		{"#xyz", "#xxyyzz", false},
		{"", "", false},
	} {
		if got, ok := fullHex(tt.in); got != tt.want || ok != tt.ok {
			t.Errorf("fullHex(%q) = %q, %v, want %q, %v", tt.in, got, ok, tt.want, tt.ok)
		}
	}
}

// The text beside the swatch follows the value, but never changes under the
// person who types in it.
func TestColorFieldTextFollowsTheValue(t *testing.T) {
	value := rx.New("#1f4fbf")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return ColorField(ctx, ColorFieldOpts{Common: Common{ID: "color"}, Label: Lit("Accent"), Value: value, Editable: true})
	})
	text := dom.QueryAll("#color-hex")[0]
	shows := func(want, when string) {
		t.Helper()
		dom.Flush()
		if got := text.Value(); got != want {
			t.Errorf("%s: the text is %q, want %q", when, got, want)
		}
	}
	value.Set("#00aa00")
	shows("#00aa00", "set by the application")
	text.DispatchEventData("focus", testkit.EventData{})
	text.Input("#abc")
	if got := value.Peek(); got != "#aabbcc" {
		t.Errorf("got value %q while typing, want #aabbcc", got)
	}
	shows("#abc", "while typing")
	text.DispatchEventData("blur", testkit.EventData{})
	shows("#aabbcc", "after typing")
}

func TestAnUnnamedFieldDrawsNoLabel(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return TextField(ctx, TextFieldOpts{Common: Common{ID: "find", AriaLabel: Lit("Find")}, Value: rx.New("")})
	})
	if got := len(dom.QueryAll("label")); got != 0 {
		t.Errorf("got %d label elements for a field named by AriaLabel, want none", got)
	}
}
