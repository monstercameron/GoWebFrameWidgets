//go:build !js || !wasm

package kit

import (
	"context"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// groupsOf builds both groups that draw their options with groupLabel.
var groupsOf = []struct {
	name, role string
	build      func(ctx context.Context, layout RadioLayout, options []Option, live rx.Getter[[]Option]) h.Node
}{
	{"RadioGroup", "radio", func(ctx context.Context, layout RadioLayout, options []Option, live rx.Getter[[]Option]) h.Node {
		return RadioGroup(ctx, RadioGroupOpts{Common: Common{ID: "g"}, Legend: Lit("Plan"), Value: rx.New(""), Layout: layout, Options: options, OptionsFn: live})
	}},
	{"CheckboxGroup", "checkbox", func(ctx context.Context, layout RadioLayout, options []Option, live rx.Getter[[]Option]) h.Node {
		return CheckboxGroup(ctx, CheckboxGroupOpts{Common: Common{ID: "g"}, Legend: Lit("Plan"), Values: NewList(), Layout: layout, Options: options, OptionsFn: live})
	}},
}

var describedLayouts = []struct {
	name   string
	layout RadioLayout
}{{"stack", RadioStack}, {"cards", RadioCards}}

func TestGroupNamesOptionAfterLabelOnly(t *testing.T) {
	options := []Option{
		{Value: "a", Label: Lit("Alpha"), Description: Lit("About alpha.")},
		{Value: "b", Label: Lit("Beta")},
		{Value: "c", Label: Lit("Gamma"), Description: Lit("About gamma."), Attrs: []h.Item{h.Aria("label", "Third")}},
	}
	for _, g := range groupsOf {
		for _, l := range describedLayouts {
			t.Run(g.name+" "+l.name, func(t *testing.T) {
				dom := testkit.Mount(t, func(ctx context.Context) h.Node { return g.build(ctx, l.layout, options, nil) })
				if got := attrOf(t, dom.ByRole(g.role, "Alpha"), "aria-describedby"); got != "g-0-desc" {
					t.Errorf("got aria-describedby %q on Alpha, want g-0-desc", got)
				}
				if got := dom.QueryAll("#g-0-desc"); len(got) != 1 || got[0].Text() != "About alpha." {
					t.Errorf("got %d descriptions of Alpha in %s, want the text once", len(got), dom.HTML())
				}
				beta := dom.ByRole(g.role, "Beta")
				if by, name := attrOf(t, beta, "aria-describedby"), attrOf(t, beta, "aria-label"); by != "" || name != "" {
					t.Errorf("got aria-describedby %q and aria-label %q without a description, want none", by, name)
				}
				if got := attrOf(t, dom.ByRole(g.role, "Third"), "value"); got != "c" {
					t.Errorf("got value %q for the option named by its Attrs, want c", got)
				}
			})
		}
	}
}

func TestGroupLiveDescriptionComesAndGoes(t *testing.T) {
	for _, g := range groupsOf {
		for _, l := range describedLayouts {
			t.Run(g.name+" "+l.name, func(t *testing.T) {
				options := rx.NewEqual([]Option{{Value: "a", Label: Lit("Alpha")}}, nil)
				dom := testkit.Mount(t, func(ctx context.Context) h.Node { return g.build(ctx, l.layout, nil, options.Get) })
				if got := dom.HTML(); strings.Contains(got, "g-0-desc") {
					t.Errorf("got %s, want no trace of a description", got)
				}
				options.Set([]Option{{Value: "a", Label: Lit("Renamed"), Description: Lit("Now described.")}})
				dom.Flush()
				if got := attrOf(t, dom.ByRole(g.role, "Renamed"), "aria-describedby"); got != "g-0-desc" {
					t.Errorf("got aria-describedby %q, want g-0-desc", got)
				}
				if got := dom.QueryAll("#g-0-desc"); len(got) != 1 || got[0].Text() != "Now described." {
					t.Errorf("got %d descriptions in %s, want the new text once", len(got), dom.HTML())
				}
				options.Set([]Option{{Value: "a", Label: Lit("Renamed")}})
				dom.Flush()
				if got := dom.HTML(); strings.Contains(got, "g-0-desc") || strings.Contains(got, "aria-label") {
					t.Errorf("got %s, want the description and its attributes gone", got)
				}
			})
		}
	}
}

func TestGroupInlineWarnsOfComputedDescription(t *testing.T) {
	if !ds.Dev {
		t.Skip("production builds do not warn")
	}
	for _, g := range groupsOf {
		for _, live := range []bool{false, true} {
			t.Run(g.name+" live="+strconv.FormatBool(live), func(t *testing.T) {
				var warnings []string
				restore := ds.SetWarnSink(func(s string) { warnings = append(warnings, s) })
				t.Cleanup(restore)
				about := rx.New("")
				options := []Option{{Value: "a", Label: Lit("Alpha"), Description: Fn(about.Get)}}
				var getter rx.Getter[[]Option]
				if live {
					getter, options = rx.Const(options), nil
				}
				dom := testkit.Mount(t, func(ctx context.Context) h.Node { return g.build(ctx, RadioInline, options, getter) })
				if len(warnings) != 0 {
					t.Errorf("got %q while the description is empty, want no warning", warnings)
				}
				about.Set("About alpha.")
				dom.Flush()
				if len(warnings) != 1 || !strings.Contains(warnings[0], g.name+` "g": the Description of option "a" is not shown`) {
					t.Errorf("got %q, want one warning that names the option", warnings)
				}
			})
		}
	}
}

func TestGroupInlineWarnsOfLiveDescription(t *testing.T) {
	if !ds.Dev {
		t.Skip("production builds do not warn")
	}
	for _, g := range groupsOf {
		t.Run(g.name, func(t *testing.T) {
			var warnings []string
			restore := ds.SetWarnSink(func(s string) { warnings = append(warnings, s) })
			t.Cleanup(restore)
			options := rx.NewEqual([]Option{{Value: "a", Label: Lit("Alpha")}}, nil)
			dom := testkit.Mount(t, func(ctx context.Context) h.Node { return g.build(ctx, RadioInline, nil, options.Get) })
			if len(warnings) != 0 {
				t.Errorf("got %q without a description, want no warning", warnings)
			}
			options.Set([]Option{{Value: "a", Label: Lit("Alpha"), Description: Lit("About alpha.")}})
			dom.Flush()
			if len(warnings) != 1 || !strings.Contains(warnings[0], g.name+` "g": the Description of option "a" is not shown`) {
				t.Errorf("got %q, want one warning that names the option", warnings)
			}
			if strings.Contains(dom.HTML(), "aria-describedby") {
				t.Errorf("got %s, want no reference to a description that is not drawn", dom.HTML())
			}
		})
	}
}
