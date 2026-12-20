//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestCommandDefaultMatchKeepsNormalizedSubstringBehavior(t *testing.T) {
	for _, tc := range []struct {
		text, query string
		want        bool
	}{
		{"Export log File csv download", " CSV ", true},
		{"Record reading Gauge", "record", true},
		{"Zero the dial Gauge", "gauge", true},
		{"Export log File", "delete", false},
	} {
		if got := commandDefaultMatch(tc.text, tc.query); got != tc.want {
			t.Errorf("match %q with %q = %v, want %v", tc.text, tc.query, got, tc.want)
		}
	}
}

func TestCommandPaletteHonorsCustomMatchAndListHeight(t *testing.T) {
	open := rx.New(true)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CommandPalette(ctx, CommandOpts{
			Common: kit.Common{ID: "commands"}, Open: open,
			ListHeight: PopupHeightCompact,
			Match: func(_ Command, text, query string) bool {
				return strings.HasPrefix(strings.ToLower(text), query)
			},
			Commands: []Command{
				{ID: "record", Label: kit.Lit("Record reading"), Group: kit.Lit("Gauge")},
				{ID: "export", Label: kit.Lit("Export log"), Group: kit.Lit("File"), Keywords: "csv"},
			},
		})
	})
	if len(dom.QueryAll(`[data-list-height="compact"]`)) != 1 {
		t.Fatal("compact list height was not applied to the result list")
	}
	input := dom.QueryAll("input")
	if len(input) != 1 {
		t.Fatalf("inputs = %d, want 1", len(input))
	}
	input[0].Input("record")
	options := dom.QueryAll(`[role="option"]`)
	if len(options) != 1 || !strings.Contains(options[0].Text(), "Record reading") {
		got := ""
		if len(options) > 0 {
			got = options[0].Text()
		}
		t.Fatalf("prefix match results = %q, want only Record reading", got)
	}
}

func TestCommandPaletteRunsEnabledCommandOnceAndSkipsDisabledCommand(t *testing.T) {
	open := rx.New(true)
	runs := map[string]int{}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return CommandPalette(ctx, CommandOpts{
			Common: kit.Common{ID: "commands"}, Open: open,
			Commands: []Command{
				{ID: "record", Label: kit.Lit("Record reading"), OnRun: func() { runs["record"]++ }},
				{ID: "delete", Label: kit.Lit("Delete log"), Disabled: true, OnRun: func() { runs["delete"]++ }},
			},
			OnRun: func(id string) { runs["parent-"+id]++ },
		})
	})
	input := dom.QueryAll("input")[0]
	input.Input("delete")
	options := dom.QueryAll(`[role="option"]`)
	if len(options) != 1 {
		t.Fatalf("delete results = %d, want 1 disabled result", len(options))
	}
	options[0].Click()
	input.KeyDown("ArrowDown")
	input.KeyDown("Enter")
	if runs["delete"] != 0 || runs["parent-delete"] != 0 {
		t.Fatalf("disabled command callbacks = %v, want none", runs)
	}
	input.Input("record")
	input.KeyDown("ArrowDown")
	input.KeyDown("Enter")
	if runs["record"] != 1 || runs["parent-record"] != 1 {
		t.Fatalf("record callbacks = %v, want one command and one palette callback", runs)
	}
}
