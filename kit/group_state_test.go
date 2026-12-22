//go:build !js || !wasm

package kit

import (
	"context"
	"slices"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

// formStateRoles lists the roles ARIA 1.2 lets carry each form state. axe
// still accepts aria-invalid everywhere, so this is stricter than axe.
var formStateRoles = map[string][]string{
	"aria-required": {"checkbox", "combobox", "gridcell", "listbox", "radiogroup", "searchbox", "spinbutton", "switch", "textbox", "tree"},
	"aria-invalid":  {"checkbox", "combobox", "gridcell", "listbox", "radiogroup", "searchbox", "slider", "spinbutton", "switch", "textbox", "tree"},
	"aria-readonly": {"checkbox", "combobox", "grid", "gridcell", "listbox", "radiogroup", "searchbox", "slider", "spinbutton", "switch", "textbox"},
}

// roleOf is the role of an element that carries a form state. Inputs without an
// ARIA role of their own, such as dates and files, count as text boxes.
func roleOf(t *testing.T, el *testkit.TestEl, tag string) string {
	t.Helper()
	if role := attrOf(t, el, "role"); role != "" {
		return role
	}
	switch kind := attrOf(t, el, "type"); {
	case tag == "fieldset":
		return "group"
	case tag == "select":
		return "combobox"
	case tag == "input" && (kind == "checkbox" || kind == "radio"):
		return kind
	case tag == "input" && kind == "range":
		return "slider"
	case tag == "input" || tag == "textarea":
		return "textbox"
	}
	return tag
}

func TestFormStatesSitOnRolesThatSupportThem(t *testing.T) {
	c, label, yes, wrong := Common{ID: "x"}, Lit("Account"), rx.Const(true), Lit("Choose one.")
	options := []Option{{Value: "a", Label: Lit("A")}, {Value: "b", Label: Lit("B")}}
	for name, build := range map[string]func(context.Context) h.Node{
		"RadioGroup": func(ctx context.Context) h.Node {
			return RadioGroup(ctx, RadioGroupOpts{Common: c, Legend: label, Value: rx.New(""), Options: options, Required: true, Invalid: yes, Error: wrong})
		},
		"CheckboxGroup": func(ctx context.Context) h.Node {
			return CheckboxGroup(ctx, CheckboxGroupOpts{Common: c, Legend: label, Values: NewList(), Options: options, SelectAll: true, Required: true, Invalid: yes, Error: wrong})
		},
		"Fieldset": func(ctx context.Context) h.Node {
			return Fieldset(ctx, FieldsetOpts{Common: c, Legend: label, Body: func(context.Context) h.Node { return h.T("body") }, Required: true, Invalid: yes, Error: wrong})
		},
		"Checkbox": func(ctx context.Context) h.Node {
			return Checkbox(ctx, CheckboxOpts{Common: c, Label: label, Checked: rx.New(false), Required: true, Invalid: yes, Error: wrong})
		},
		"Switch": func(ctx context.Context) h.Node {
			return Switch(ctx, SwitchOpts{Common: c, Label: label, On: rx.New(false), ReadOnly: yes, Invalid: yes, Error: wrong})
		},
		"Rating": func(ctx context.Context) h.Node {
			return Rating(ctx, RatingOpts{Common: c, Label: label, Value: rx.New(0), ReadOnly: yes, Required: true, Invalid: yes, Error: wrong})
		},
		"PinInput": func(ctx context.Context) h.Node {
			return PinInput(ctx, PinInputOpts{Common: c, Label: label, Value: rx.New(""), Required: true, Invalid: yes, Error: wrong})
		},
		"Select": func(ctx context.Context) h.Node {
			return Select(ctx, SelectOpts{Common: c, Label: label, Value: rx.New(""), Options: options, Required: true, Invalid: yes, Error: wrong})
		},
		"Select searchable": func(ctx context.Context) h.Node {
			return Select(ctx, SelectOpts{Common: c, Label: label, Value: rx.New(""), Options: options, Searchable: true, Required: true, Invalid: yes, Error: wrong})
		},
		"Combobox": func(ctx context.Context) h.Node {
			return Combobox(ctx, ComboboxOpts{Common: c, Label: label, Value: rx.New(""), Options: options, Required: true, Invalid: yes, Error: wrong})
		},
		"MultiSelect": func(ctx context.Context) h.Node {
			return MultiSelect(ctx, MultiSelectOpts{Common: c, Label: label, Values: NewList(), Options: options, Required: true, Invalid: yes, Error: wrong})
		},
		"TextField": func(ctx context.Context) h.Node {
			return TextField(ctx, TextFieldOpts{Common: c, Label: label, Value: rx.New(""), ReadOnly: yes, Required: true, Invalid: yes, Error: wrong})
		},
		"NumberField": func(ctx context.Context) h.Node {
			return NumberField(ctx, NumberFieldOpts{Common: c, Label: label, RawValue: rx.New(""), ReadOnly: yes, Required: true, Invalid: yes, Error: wrong, Steppers: true})
		},
	} {
		t.Run(name, func(t *testing.T) {
			dom := testkit.Mount(t, build)
			for state, roles := range formStateRoles {
				for _, tag := range []string{"fieldset", "div", "span", "label", "button", "select", "textarea", "input"} {
					for _, el := range dom.QueryAll(tag + "[" + state + "]") {
						if role := roleOf(t, el, tag); !slices.Contains(roles, role) {
							t.Errorf("got %s on <%s> with the role %s, which does not support it", state, tag, role)
						}
					}
				}
			}
		})
	}
}

func TestRadioGroupIsARequiredRadiogroup(t *testing.T) {
	for _, required := range []bool{false, true} {
		dom := testkit.Mount(t, func(ctx context.Context) h.Node {
			return RadioGroup(ctx, RadioGroupOpts{Common: Common{ID: "g"}, Legend: Lit("Account"), Value: rx.New(""), Options: []Option{{Value: "a", Label: Lit("A")}},
				Required: required, Invalid: rx.Const(true), Error: Lit("Choose one.")})
		})
		group := dom.QueryAll("#g")[0]
		if got := attrOf(t, group, "role"); got != "radiogroup" {
			t.Errorf("got role %q, want radiogroup", got)
		}
		if got := attrOf(t, group, "aria-required") == "true"; got != required {
			t.Errorf("got aria-required %v, want %v", got, required)
		}
		if got := attrOf(t, group, "aria-invalid"); got != "true" {
			t.Errorf("got aria-invalid %q on the group, want true", got)
		}
	}
}

// A group role has no required state, so its text says it: in the legend that
// names the group, or in the description when AriaLabel replaces that name.
func TestGroupSaysRequiredWithAriaLabel(t *testing.T) {
	for name, build := range map[string]func(context.Context, Common, bool) h.Node{
		"CheckboxGroup": func(ctx context.Context, c Common, required bool) h.Node {
			return CheckboxGroup(ctx, CheckboxGroupOpts{Common: c, Legend: Lit("Days"), Values: NewList(), Options: []Option{{Value: "a", Label: Lit("A")}}, Required: required})
		},
		"Fieldset": func(ctx context.Context, c Common, required bool) h.Node {
			return Fieldset(ctx, FieldsetOpts{Common: c, Legend: Lit("Days"), Body: func(context.Context) h.Node { return h.T("body") }, Required: required})
		},
	} {
		for _, tc := range []struct {
			name     string
			aria     Text
			required bool
			want     string
		}{
			{"legend", Text{}, true, "g-desc"},
			{"aria-label", Lit("Days to deliver"), true, "g-desc g-req"},
			{"aria-label optional", Lit("Days to deliver"), false, "g-desc"},
		} {
			t.Run(name+" "+tc.name, func(t *testing.T) {
				dom := testkit.Mount(t, func(ctx context.Context) h.Node {
					return build(ctx, Common{ID: "g", AriaLabel: tc.aria, Description: Lit("Any day.")}, tc.required)
				})
				if got := attrOf(t, dom.QueryAll("#g")[0], "aria-describedby"); got != tc.want {
					t.Errorf("got aria-describedby %q, want %q", got, tc.want)
				}
				if hint := dom.QueryAll("#g-req"); tc.required && (len(hint) != 1 || hint[0].Text() == "") {
					t.Errorf("got %d required hints, want one with text", len(hint))
				}
			})
		}
	}
}
