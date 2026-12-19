//go:build !js || !wasm

package kit

import (
	"context"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func attr(el any, name string) string {
	v, _ := el.(interface{ GetAttr(string) (string, bool) }).GetAttr(name)
	return v
}

// Controls are put side by side and nested by people who did not write them, so
// these tests hold the rules that make that safe.

func TestSameLabelDoesNotMeanSameID(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		text := TextFieldOpts{Label: Lit("Email")}
		radio := RadioGroupOpts{Legend: Lit("Plan"), Options: []Option{{Value: "a", Label: Lit("A")}}}
		return h.Div(TextField(ctx, text), TextField(ctx, text), RadioGroup(ctx, radio), RadioGroup(ctx, radio))
	})
	seen := map[string]bool{}
	for _, el := range dom.QueryAllHandles("input") {
		id := attr(el, "id")
		if id == "" || seen[id] {
			t.Errorf("input id %q is empty or used twice", id)
		}
		seen[id] = true
	}
	names := map[string]bool{}
	for _, el := range dom.QueryAllHandles(`input[type="radio"]`) {
		names[attr(el, "name")] = true
	}
	if len(names) != 2 {
		t.Errorf("got radio group names %v, want one per group", names)
	}
}

func TestKitStringsReadAsEnglishWithoutACatalogue(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return TextField(ctx, TextFieldOpts{Label: Lit("Name"), Value: rx.New("x"), Clearable: true})
	})
	buttons := dom.QueryAllHandles("button")
	if len(buttons) != 1 {
		t.Fatalf("got %d buttons, want the clear button", len(buttons))
	}
	if label := attr(buttons[0], "aria-label"); label != "Clear" {
		t.Errorf("got clear button name %q, want %q", label, "Clear")
	}
}

func TestLockedFieldsOfferNoClearButton(t *testing.T) {
	yes := func(*rx.Track) bool { return true }
	for name, o := range map[string]TextFieldOpts{
		"disabled":  {Common: Common{Disabled: yes}},
		"read only": {ReadOnly: yes},
	} {
		t.Run(name, func(t *testing.T) {
			o.Label, o.Value, o.Clearable = Lit("Name"), rx.New("x"), true
			dom := testkit.Mount(t, func(ctx context.Context) h.Node { return TextField(ctx, o) })
			if n := len(dom.QueryAllHandles("button")); n != 0 {
				t.Errorf("got %d buttons, want none", n)
			}
		})
	}
}

// Space between controls belongs to whatever lays them out, so no kit style may
// set a margin. A legend cannot take part in a gap, so it alone may.
func TestKitSetsNoMargins(t *testing.T) {
	margin := regexp.MustCompile(`margin[a-z-]*:\s*([^;"]+)`)
	files, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !strings.HasSuffix(f.Name(), ".go") || strings.HasSuffix(f.Name(), "_test.go") {
			continue
		}
		src, err := os.ReadFile(f.Name())
		if err != nil {
			t.Fatal(err)
		}
		exempt := false // inside the cLegend declaration, which spans two lines
		for line := range strings.Lines(string(src)) {
			if strings.Contains(line, "cLegend ") {
				exempt = true
				continue
			}
			if exempt {
				exempt = false
				continue
			}
			for _, m := range margin.FindAllStringSubmatch(line, -1) {
				if strings.TrimSpace(m[1]) != "0" {
					t.Errorf("%s: %q adds space around a control; use gap in the parent", f.Name(), m[0])
				}
			}
		}
	}
}
