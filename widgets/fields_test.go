//go:build !js || !wasm

package widgets

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
	"github.com/monstercameron/GoWebFrameWerks/validate"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func mountFields(t *testing.T, initial formTestValues, fields []Field, o FieldsOpts[formTestValues]) (*testkit.TestDOM, *validate.TypedForm[formTestValues]) {
	t.Helper()
	var model *validate.TypedForm[formTestValues]
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		model, o.Fields = formTestModel(ctx, initial, fields)
		o.Model = model
		return Fields(ctx, o)
	})
	return dom, model
}

func TestFieldsDrawsControlsWithoutAForm(t *testing.T) {
	var edits []string
	dom, model := mountFields(t, formTestValues{"price": "2"}, []Field{
		{Name: "price", Kind: FieldNumber, Label: kit.Lit("Price")},
		{Name: "unit", Label: kit.Lit("Unit"), Hidden: func(_ *rx.Track, values func(string) string) bool { return values("price") == "2" }},
	}, FieldsOpts[formTestValues]{Common: kit.Common{ID: "calc", AriaLabel: kit.Lit("Calculator")}, Columns: 2,
		OnChange: func(name, value string) { edits = append(edits, name+"="+value) }})
	if n := len(dom.QueryAll("form")) + len(dom.QueryAll(`button[type="submit"]`)); n != 0 {
		t.Errorf("got %d forms and submit buttons, want none", n)
	}
	if got, _ := dom.QueryAll("#calc")[0].Attr("role"); got != "group" {
		t.Errorf("got role %q on a named Fields, want group", got)
	}
	if len(dom.QueryAll("#calc-unit")) != 0 {
		t.Error("the hidden field is drawn")
	}
	dom.QueryAll("#calc-price")[0].Input("3")
	dom.Flush()
	if got := model.Peek()["price"]; got != "3" || !slices.Equal(edits, []string{"price=3"}) {
		t.Errorf("got model %q and edits %v, want 3 and one edit", got, edits)
	}
	if len(dom.QueryAll("#calc-unit")) != 1 {
		t.Error("the field is still hidden after the value it follows changed")
	}
	model.Reset()
	dom.Flush()
	if got := dom.QueryAll("#calc-price")[0].Value(); got != "2" || len(edits) != 1 {
		t.Errorf("got %q and edits %v after a reset in code, want 2 and no new edit", got, edits)
	}
}

func TestFieldsShowsErrorsWhileChecked(t *testing.T) {
	checked, locked := rx.New(false), rx.New(false)
	dom, model := mountFields(t, formTestValues{"max": "5"}, []Field{
		{Name: "name", Label: kit.Lit("Name"), Required: true},
		{Name: "min", Kind: FieldNumber, Label: kit.Lit("Min"), Validate: func(value string, values func(string) string) kit.Text {
			if len(value) > 0 && value > values("max") {
				return kit.Lit("Above the maximum")
			}
			return kit.Text{}
		}},
		{Name: "max", Kind: FieldNumber, Label: kit.Lit("Max")},
		{Name: "gone", Label: kit.Lit("Gone"), Required: true, Hidden: func(*rx.Track, func(string) string) bool { return true }},
		{Name: "off", Label: kit.Lit("Off"), Required: true, Disabled: locked.Get},
	}, FieldsOpts[formTestValues]{Common: kit.Common{ID: "r"}, Checked: checked.Get})
	const required = "This field is required."
	wrong := func() string {
		dom.Flush()
		var ids []string
		for _, el := range dom.QueryAll(`[aria-invalid="true"]`) {
			id, _ := el.Attr("id")
			ids = append(ids, id)
		}
		return strings.Join(ids, " ")
	}
	if got := wrong(); got != "" || strings.Contains(dom.Text(), required) {
		t.Fatalf("got %q marked before Checked, want none", got)
	}
	checked.Set(true)
	if got := wrong(); got != "r-name r-off" || !strings.Contains(dom.Text(), required) {
		t.Fatalf("got %q marked, want the visible empty fields: %s", got, dom.Text())
	}
	locked.Set(true)
	dom.QueryAll("#r-name")[0].Input("Ada")
	if got := wrong(); got != "" {
		t.Errorf("got %q marked after the edit and the lock, want none", got)
	}
	dom.QueryAll("#r-min")[0].Input("4")
	dom.QueryAll("#r-max")[0].Input("3")
	if got := wrong(); got != "r-min" || !strings.Contains(dom.Text(), "Above the maximum") {
		t.Errorf("got %q marked, want min checked again when max changes", got)
	}
	dom.QueryAll("#r-max")[0].Input("1e")
	if got := wrong(); !strings.Contains(got, "r-max") || !strings.Contains(dom.Text(), "Enter a number.") {
		t.Errorf("got %q marked, want the unfinished number", got)
	}
	model.Reset()
	if got := wrong(); got != "r-name" {
		t.Errorf("got %q marked after a reset in code, want the empty name", got)
	}
	checked.Set(false)
	if got := wrong(); got != "" || strings.Contains(dom.Text(), required) {
		t.Errorf("got %q marked after Checked turned false, want none", got)
	}
}

func TestFieldsShowsErrorsFromTheModel(t *testing.T) {
	dom, model := mountFields(t, formTestValues{"code": "A1"}, []Field{{Name: "code", Label: kit.Lit("Code")}},
		FieldsOpts[formTestValues]{Common: kit.Common{ID: "r"}, Checked: rx.Const(true)})
	model.ApplyRPCError(formTestFieldErrors{"code": "Already used"})
	dom.Flush()
	if !strings.Contains(dom.Text(), "Already used") {
		t.Fatalf("got %q, want the error the server gave", dom.Text())
	}
	dom.QueryAll("#r-code")[0].Input("A2")
	dom.Flush()
	if strings.Contains(dom.Text(), "Already used") {
		t.Error("the server's error is still there after an edit")
	}
}

func TestFieldsFoldOpensForANewError(t *testing.T) {
	checked, open := rx.New(false), rx.New(false)
	dom, _ := mountFields(t, nil, []Field{
		{Kind: FieldHeading, Label: kit.Lit("More"), Fold: true, FoldOpen: open},
		{Name: "rate", Label: kit.Lit("Rate"), Required: true},
		{Name: "note", Label: kit.Lit("Note")},
	}, FieldsOpts[formTestValues]{Common: kit.Common{ID: "r"}, Checked: checked.Get})
	button := dom.QueryAll("h4 button")[0]
	if v, _ := button.Attr("aria-expanded"); v != "false" {
		t.Fatalf("got aria-expanded %q, want the fold closed at first", v)
	}
	checked.Set(true)
	dom.Flush()
	if v, _ := button.Attr("aria-expanded"); v != "true" || !open.Peek() {
		t.Errorf("got aria-expanded %q, want the fold of the wrong field open", v)
	}
	button.Click()
	dom.QueryAll("#r-note")[0].Input("x")
	dom.Flush()
	if open.Peek() {
		t.Error("the fold opened again for an error it had shown already")
	}
}

func TestFieldsFoldStaysClosedForFieldsNotChecked(t *testing.T) {
	open := rx.New(false)
	mountFields(t, nil, []Field{
		{Kind: FieldHeading, Label: kit.Lit("More"), Fold: true, FoldOpen: open},
		{Name: "gone", Label: kit.Lit("Gone"), Required: true, Hidden: func(*rx.Track, func(string) string) bool { return true }},
		{Name: "off", Label: kit.Lit("Off"), Required: true, Disabled: rx.Const(true)},
	}, FieldsOpts[formTestValues]{Checked: rx.Const(true)})
	if open.Peek() {
		t.Error("a hidden or disabled field opened the fold, want neither checked")
	}
}

type fieldsLine struct {
	id    int
	parts formTestValues
}

func TestFieldsIDsAreUniqueInRepeaterLines(t *testing.T) {
	lines := rx.NewKeyedListEqual([]fieldsLine{{1, formTestValues{"kind": "a"}}, {2, formTestValues{"kind": "a"}}}, func(l fieldsLine) int { return l.id }, nil)
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		repeater := func(ctx context.Context, _ FieldBinding) h.Node {
			return Repeater(ctx, RepeaterOpts[int, fieldsLine]{Items: lines, Key: func(l fieldsLine) int { return l.id }, New: func() fieldsLine { return fieldsLine{3, formTestValues{"kind": "a"}} },
				Render: func(ctx context.Context, row RepeaterRow[int, fieldsLine]) h.Node {
					model, fields := formTestModel(ctx, row.Value.Peek().parts, []Field{
						{Name: "kind", Kind: FieldRadio, Label: kit.Lit("Kind"), Options: []kit.Option{{Value: "a", Label: kit.Lit("A")}, {Value: "b", Label: kit.Lit("B")}}},
						{Kind: FieldHeading, Label: kit.Lit("More"), Fold: true},
						{Name: "note", Label: kit.Lit("Note")},
					})
					return Fields(ctx, FieldsOpts[formTestValues]{Common: kit.Common{Description: kit.Lit("Line " + strconv.Itoa(row.Key))}, Model: model, Fields: fields})
				}})
		}
		model, fields := formTestModel(ctx, nil, []Field{{Name: "note", Label: kit.Lit("Note")}, {Name: "lines", Label: kit.Lit("Lines"), Render: repeater}})
		return Form(ctx, FormOpts[formTestValues]{Model: model, Fields: fields})
	})
	lines.Append(fieldsLine{3, formTestValues{"kind": "a"}})
	dom.Flush()
	if got := len(dom.QueryAll("form")); got != 1 {
		t.Errorf("got %d forms, want only the outer one", got)
	}
	if got := len(dom.QueryAll(`[type="submit"]`)); got != 1 {
		t.Errorf("got %d submit buttons, want only the outer form's", got)
	}
	ids, groups := map[string]bool{}, map[string]int{}
	for _, el := range dom.QueryAll("[id]") {
		id, _ := el.Attr("id")
		if ids[id] {
			t.Errorf("id %q is used twice", id)
		}
		ids[id] = true
	}
	for _, el := range dom.QueryAll(`input[type="radio"]`) {
		name, _ := el.Attr("name")
		groups[name]++
	}
	if len(groups) != 3 {
		t.Errorf("got radio groups %v, want one for each of 3 lines", groups)
	}
	for _, attr := range []string{"for", "aria-describedby", "aria-controls", "aria-labelledby"} {
		for _, el := range dom.QueryAll("[" + attr + "]") {
			v, _ := el.Attr(attr)
			for _, id := range strings.Fields(v) {
				// An error line is named before it exists.
				if !ids[id] && !strings.HasSuffix(id, "-err") {
					t.Errorf("%s names %q, which is not on the page", attr, id)
				}
			}
		}
	}
}

func TestFieldsProblems(t *testing.T) {
	model := validate.NewTypedForm(context.Background(), formTestValues{})
	for _, tc := range []struct {
		name string
		opts FieldsOpts[formTestValues]
		want string
	}{
		{"no model", FieldsOpts[formTestValues]{Fields: []FormField[formTestValues]{{Field: Field{Name: "a", Label: kit.Lit("A")}}}}, "Model is nil"},
		{"no fields", FieldsOpts[formTestValues]{Model: model}, "Fields is empty"},
		{"bad field", FieldsOpts[formTestValues]{Model: model, Fields: []FormField[formTestValues]{{Field: Field{Name: "a"}}}}, "Fields[0] has no Label"},
		{"fine", FieldsOpts[formTestValues]{Model: model, Fields: []FormField[formTestValues]{{Field: Field{Name: "a", Label: kit.Lit("A")}}}}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := strings.Join(tc.opts.plain().fieldsProblems(), "; "); !strings.Contains(got, tc.want) || tc.want == "" && got != "" {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
