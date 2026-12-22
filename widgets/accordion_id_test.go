//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func helpSections(ids ...string) []Section {
	out := make([]Section, len(ids))
	for i, id := range ids {
		out[i] = Section{ID: id, Title: kit.Lit("About " + id), Body: func(context.Context) h.Node { return h.T("answer " + id) }}
	}
	return out
}

// openSections is the element IDs of the buttons whose section is open.
func openSections(dom *testkit.TestDOM) []string {
	out := []string{}
	for _, b := range dom.QueryAll(`button[aria-expanded="true"]`) {
		id, _ := b.Attr("id")
		out = append(out, id)
	}
	return out
}

func TestAccordionSectionIDNamesTheTriggerAndPanel(t *testing.T) {
	clicks := 0
	sections := append(helpSections("import"), Section{Title: kit.Lit("No ID")})
	sections[0].Attrs = []h.Item{h.Attr("data-topic", "files"), h.Click(func() { clicks++ })}
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Accordion(ctx, AccordionOpts{Common: kit.Common{ID: "help"}, Sections: sections})
	})
	named := dom.QueryAll("#import")
	if len(named) != 1 {
		t.Fatalf("elements with the section's ID: got %d, want 1 in %q", len(named), dom.HTML())
	}
	for name, want := range map[string]string{"aria-controls": "import-panel", "aria-expanded": "false", "aria-disabled": "false", "data-topic": "files"} {
		if got, _ := named[0].Attr(name); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
	panel := dom.QueryAll("#import-panel")
	if len(panel) != 1 {
		t.Fatalf("elements with the panel's ID: got %d, want 1", len(panel))
	}
	if got, _ := panel[0].Attr("aria-labelledby"); got != "import" {
		t.Errorf("aria-labelledby: got %q, want %q", got, "import")
	}
	generated, _ := dom.QueryAll("button")[1].Attr("id")
	if !strings.HasPrefix(generated, "help-") || !strings.HasSuffix(generated, "-trigger-1") {
		t.Errorf("ID of a section without one: got %q, want the generated one as before", generated)
	}
	named[0].Click()
	if got := openSections(dom); !slices.Equal(got, []string{"import"}) || clicks != 1 {
		t.Errorf("after a click: got open %v and %d calls of the listener in Attrs, want [import] and 1", got, clicks)
	}
}

func TestAccordionExpandedIDs(t *testing.T) {
	tests := []struct {
		name              string
		multiple, keepOne bool
		disabled          string
		start             []string
		click             string
		normalized, after []string
	}{
		{"opens beside the open ones", true, false, "", []string{"c"}, "a", []string{"c"}, []string{"c", "a"}},
		{"closes one", true, false, "", []string{"c", "a"}, "c", []string{"c", "a"}, []string{"a"}},
		{"keeps the ID of a section that is filtered out", true, false, "", []string{"gone", "a"}, "a", []string{"gone", "a"}, []string{"gone"}},
		{"drops repeats", true, false, "", []string{"a", "a"}, "b", []string{"a"}, []string{"a", "b"}},
		{"drops a disabled section", true, false, "b", []string{"b", "a"}, "a", []string{"a"}, []string{}},
		{"one at a time takes the first", false, false, "", []string{"b", "a"}, "c", []string{"b"}, []string{"c"}},
		{"one at a time drops a filtered-out one when another opens", false, false, "", []string{"gone"}, "a", []string{"gone"}, []string{"a"}},
		{"KeepOne opens the first section", false, true, "", nil, "a", []string{"a"}, []string{"a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			expanded := kit.NewList(tt.start...)
			var reported [][]string
			sections := helpSections("a", "b", "c")
			for i := range sections {
				sections[i].Disabled = sections[i].ID == tt.disabled
			}
			dom := testkit.Mount(t, func(ctx context.Context) h.Node {
				return Accordion(ctx, AccordionOpts{Sections: sections, Multiple: tt.multiple, KeepOne: tt.keepOne, ExpandedIDs: expanded,
					OnChangeIDs: func(open []string) { reported = append(reported, open) }})
			})
			if got := expanded.Peek(); !slices.Equal(got, tt.normalized) {
				t.Errorf("signal once rendered: got %v, want %v", got, tt.normalized)
			}
			dom.QueryAll("#" + tt.click)[0].Click()
			if got := expanded.Peek(); !slices.Equal(got, tt.after) {
				t.Errorf("signal after a click on %s: got %v, want %v", tt.click, got, tt.after)
			}
			want := [][]string{tt.after}
			if slices.Equal(tt.normalized, tt.after) {
				want = nil
			}
			if !slices.EqualFunc(reported, want, slices.Equal[[]string]) {
				t.Errorf("OnChangeIDs: got %v, want %v", reported, want)
			}
		})
	}
}

func TestAccordionExpandedIDsSurviveAFilter(t *testing.T) {
	expanded, all := kit.NewList("import"), rx.New(true)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		list := func(ids ...string) func(context.Context) h.Node {
			return func(ctx context.Context) h.Node {
				return Accordion(ctx, AccordionOpts{Sections: helpSections(ids...), Multiple: true, ExpandedIDs: expanded})
			}
		}
		return h.Div(h.If(all.Get, list("start", "import", "export")), h.If(rx.Not(all.Get), list("export")))
	})
	all.Set(false)
	dom.Flush()
	dom.QueryAll("#export")[0].Click()
	if got := openSections(dom); !slices.Equal(got, []string{"export"}) {
		t.Errorf("open while filtered: got %v, want [export]", got)
	}
	all.Set(true)
	dom.Flush()
	if got := openSections(dom); !slices.Equal(got, []string{"import", "export"}) {
		t.Errorf("open without the filter: got %v, want [import export]", got)
	}
}

// OnChangeIDs reports the sections by ID when nothing controls them.
func TestAccordionOnChangeIDsUncontrolled(t *testing.T) {
	var ids []string
	var at []int
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Accordion(ctx, AccordionOpts{Sections: helpSections("a", "b"), Multiple: true, Open: []int{1},
			OnChange: func(open []int) { at = open }, OnChangeIDs: func(open []string) { ids = open }})
	})
	dom.QueryAll("#a")[0].Click()
	if !slices.Equal(ids, []string{"a", "b"}) || !slices.Equal(at, []int{0, 1}) {
		t.Errorf("got %v and %v, want [a b] and [0 1]", ids, at)
	}
}

// A write that replaces the open section leaves only the new one open, also when
// the model does not let the last open section close.
func TestAccordionKeepOneFollowsAReplacedSection(t *testing.T) {
	expanded := rx.NewEqual([]int{0}, slices.Equal[[]int])
	calls := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Accordion(ctx, AccordionOpts{Sections: helpSections("a", "b"), Multiple: true, KeepOne: true, Expanded: expanded, OnChange: func([]int) { calls++ }})
	})
	expanded.Set([]int{1})
	if got := openSections(dom); !slices.Equal(got, []string{"b"}) || calls != 0 {
		t.Errorf("got open %v and %d calls of OnChange, want [b] and 0", got, calls)
	}
}

func TestAccordionReveal(t *testing.T) {
	tests := []struct {
		name     string
		multiple bool
		disabled bool
		reveal   string
		want     []string
	}{
		{"opens the section and closes the other", false, false, "c", []string{"c"}},
		{"opens it beside the others", true, false, "c", []string{"a", "c"}},
		{"leaves an open one open", true, false, "a", []string{"a"}},
		{"cannot open a disabled one", true, true, "c", []string{"a"}},
		{"ignores an unknown ID", true, false, "nope", []string{"a"}},
		{"ignores no ID", true, false, "", []string{"a"}},
	}
	for _, tt := range tests {
		for _, when := range []string{"before the accordion is built", "as the page mounts", "later"} {
			t.Run(tt.name+" "+when, func(t *testing.T) {
				expanded, calls := kit.NewList("a"), 0
				ref := &AccordionRef{}
				sections := helpSections("a", "b", "c")
				sections[2].Disabled = tt.disabled
				dom := testkit.Mount(t, func(ctx context.Context) h.Node {
					if when == "before the accordion is built" {
						ref.Reveal(tt.reveal)
					}
					return h.Div(h.OnMount(func(context.Context, *h.ElRef) {
						if when == "as the page mounts" {
							ref.Reveal(tt.reveal)
						}
					}), Accordion(ctx, AccordionOpts{Sections: sections, Multiple: tt.multiple, ExpandedIDs: expanded, Ref: ref,
						OnChange: func([]int) { calls++ }, OnChangeIDs: func([]string) { calls++ }}))
				})
				if when == "later" {
					ref.Reveal(tt.reveal)
				}
				dom.Flush()
				if got := openSections(dom); !slices.Equal(got, tt.want) {
					t.Errorf("open: got %v, want %v", got, tt.want)
				}
				if got := slices.Sorted(slices.Values(expanded.Peek())); !slices.Equal(got, tt.want) {
					t.Errorf("ExpandedIDs: got %v, want %v", got, tt.want)
				}
				if calls != 0 {
					t.Errorf("callbacks for a change by code: got %d, want 0", calls)
				}
			})
		}
	}
}

// One reference serves every accordion of a page, and forgets one that is gone.
func TestAccordionRefIsShared(t *testing.T) {
	ref, shown := &AccordionRef{}, rx.New(true)
	ref.Reveal("d")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			h.If(shown.Get, func(ctx context.Context) h.Node {
				return Accordion(ctx, AccordionOpts{Sections: helpSections("a", "b"), Ref: ref})
			}),
			Accordion(ctx, AccordionOpts{Sections: helpSections("c", "d"), Ref: ref}))
	})
	if got := openSections(dom); !slices.Equal(got, []string{"d"}) {
		t.Fatalf("revealed before the page: got %v, want [d]", got)
	}
	ref.Reveal("b")
	if got := openSections(dom); !slices.Equal(got, []string{"b", "d"}) {
		t.Errorf("revealed in the first: got %v, want [b d]", got)
	}
	shown.Set(false)
	dom.Flush()
	if got := len(ref.accordions); got != 1 {
		t.Errorf("accordions of the reference after one is gone: got %d, want 1", got)
	}
}

// A section revealed by the page's builder is open in the server's HTML, and the
// client takes that HTML over.
func TestAccordionRevealOnTheServer(t *testing.T) {
	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, rc *router.Context) h.Node {
		ref := &AccordionRef{}
		ref.Reveal(rc.PeekQuery("open"))
		return h.Div(
			Accordion(ctx, AccordionOpts{Sections: helpSections("a", "b"), Ref: ref}),
			Accordion(ctx, AccordionOpts{Sections: helpSections("c", "d"), Ref: ref}))
	})
	a := app.New(mux)
	html := testkit.RenderSSR(t, a, "/?open=d").HTML
	if !strings.Contains(html, "answer d") || strings.Count(html, `aria-expanded="true"`) != 1 {
		t.Errorf("got %q, want only section d open", html)
	}
	if got := openSections(testkit.RoundTripHydrate(t, a, "/?open=d")); !slices.Equal(got, []string{"d"}) {
		t.Errorf("open after hydration: got %v, want [d]", got)
	}
}

func TestAccordionProblems(t *testing.T) {
	tests := []struct {
		name string
		opts AccordionOpts
		want string // part of the only problem; empty for none
	}{
		{"no IDs", AccordionOpts{Sections: []Section{{Title: kit.Lit("One")}}}, ""},
		{"IDs with everything", AccordionOpts{Sections: helpSections("a", "b"), ExpandedIDs: kit.NewList("filtered-out"), OnChangeIDs: func([]string) {}, Ref: &AccordionRef{}}, ""},
		{"repeated ID", AccordionOpts{Sections: helpSections("a", "b", "a")}, `Sections[2].ID "a" is used by an earlier section`},
		{"space in an ID", AccordionOpts{Sections: helpSections("a b")}, "cannot contain spaces"},
		{"ExpandedIDs without an ID", AccordionOpts{Sections: append(helpSections("a"), Section{Title: kit.Lit("One")}), ExpandedIDs: kit.NewList()}, "need an ID in every Section"},
		{"Ref without IDs", AccordionOpts{Sections: []Section{{Title: kit.Lit("One")}}, Ref: &AccordionRef{}}, "set Section.ID"},
		{"both signals", AccordionOpts{Sections: helpSections("a"), Expanded: rx.NewEqual([]int{}, slices.Equal[[]int]), ExpandedIDs: kit.NewList()}, "Expanded is ignored"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.opts.problems()
			if tt.want == "" && len(got) > 0 || tt.want != "" && (len(got) != 1 || !strings.Contains(got[0], tt.want)) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
	// Two sections with one ID still give valid HTML.
	defer ds.SetWarnSink(func(string) {})()
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return Accordion(ctx, AccordionOpts{Sections: helpSections("a", "a")})
	})
	if got := len(dom.QueryAll("#a")); got != 1 {
		t.Errorf("elements with the repeated ID: got %d, want 1", got)
	}
}
