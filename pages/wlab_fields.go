package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/validate"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// orderLine is the record of the Fields lab, a calculator with nothing to submit.
type orderLine struct {
	Price, Quantity, Percent float64
	Reduced                  bool
}

func (l orderLine) total() float64 {
	sum := l.Price * l.Quantity
	if l.Reduced {
		sum -= sum * l.Percent / 100
	}
	return sum
}

func fieldsLab() *lab {
	return widgetLab("input", "fields", "Fields", events([]*param{
		choose("columns", "Columns", "2", "1", "2", "3"),
		flagParam("fold", "Field.Fold", false, true).in("behaviour"),
		flagParam("checked", "Checked", false, false).in("states"),
	}, "OnChange"), func(ctx context.Context, l *lab) h.Node {
		model := validate.NewTypedForm(ctx, orderLine{Price: 12.5, Quantity: 4, Percent: 10})
		number := func(name string, get func(orderLine) float64, set func(*orderLine, float64)) widgets.TypedBinding[orderLine] {
			return widgets.BindTypedField(validate.FloatFieldAdapter(validate.RegisterField(model, name, rx.NewLens(get, set))))
		}
		reduced := validate.RegisterField(model, "reduced", rx.NewLens(func(v orderLine) bool { return v.Reduced }, func(v *orderLine, b bool) { v.Reduced = b })).StringAdapter(
			func(s string) (bool, error) { return s == "true", nil },
			func(b bool) string {
				if b {
					return "true"
				}
				return ""
			})
		o := widgets.FieldsOpts[orderLine]{Common: demo(l), Model: model, Columns: l.num("columns"), Checked: l.bFn("checked"), Fields: []widgets.FormField[orderLine]{
			{Field: widgets.Field{Name: "price", Kind: widgets.FieldNumber, Label: kit.Lit("Price (€)"), Required: true, Min: kit.F(0)}, Binding: number("price", func(v orderLine) float64 { return v.Price }, func(v *orderLine, n float64) { v.Price = n })},
			{Field: widgets.Field{Name: "quantity", Kind: widgets.FieldNumber, Label: kit.Lit("Quantity"), Required: true, Min: kit.F(1), Max: kit.F(99)}, Binding: number("quantity", func(v orderLine) float64 { return v.Quantity }, func(v *orderLine, n float64) { v.Quantity = n })},
		}}
		if l.b("fold") {
			o.Fields = append(o.Fields, widgets.FormField[orderLine]{Field: widgets.Field{Kind: widgets.FieldHeading, Label: kit.Lit("Discount"), Fold: true}})
		}
		o.Fields = append(o.Fields,
			widgets.FormField[orderLine]{Field: widgets.Field{Name: "reduced", Kind: widgets.FieldSwitch, Label: kit.Lit("Give a discount")}, Binding: widgets.BindTypedField(reduced)},
			widgets.FormField[orderLine]{Field: widgets.Field{Name: "percent", Kind: widgets.FieldNumber, Label: kit.Lit("Discount (%)"), Required: true, Min: kit.F(0), Max: kit.F(100),
				Hidden: func(_ *rx.Track, values func(string) string) bool { return values("reduced") != "true" }}, Binding: number("percent", func(v orderLine) float64 { return v.Percent }, func(v *orderLine, n float64) { v.Percent = n })})
		if l.b("onChange") {
			log := l.logValue("OnChange")
			o.OnChange = func(name, value string) { log(name + "=" + value) }
		}
		return wide(widgets.Stack(ctx, widgets.StackOpts{Items: []func(context.Context) h.Node{
			func(ctx context.Context) h.Node { return widgets.Fields(ctx, o) },
			func(ctx context.Context) h.Node {
				return h.P(ds.Strong, flush.Sheet(), h.Role("status"), h.ID("demo-fields-total"), h.Text(func(t *rx.Track) string {
					return "Total: " + strconv.FormatFloat(model.Value(t).total(), 'f', 2, 64) + " €"
				}))
			},
		}}))
	}, func(t *rx.Track, l *lab) string {
		g := sourceFor(t, l)
		g.add("Model", "line")
		code := orderLineFieldsCode
		if g.has("fold") {
			code = strings.Replace(code, "\t\t{Field: widgets.Field{Name: \"reduced\"", "\t\t{Field: widgets.Field{Kind: widgets.FieldHeading, Label: kit.Lit(\"Discount\"), Fold: true}},\n\t\t{Field: widgets.Field{Name: \"reduced\"", 1)
		}
		g.add("Fields", code)
		g.number("columns", "Columns", "1")
		if g.has("checked") {
			g.add("Checked", "rx.Const(true)")
		}
		g.on("OnChange", "func(name, value string) { /* as the user types */ }")
		return orderLineModelCode + g.call("Fields", "FieldsOpts[OrderLine]")
	})
}

const orderLineModelCode = `type OrderLine struct {
	Price, Quantity, Percent float64
	Reduced                  bool
}
line := validate.NewTypedForm(ctx, OrderLine{Price: 12.5, Quantity: 4, Percent: 10}) // read the record with line.Value(t)
price := validate.RegisterField(line, "price", rx.NewLens(func(v OrderLine) float64 { return v.Price }, func(v *OrderLine, n float64) { v.Price = n }))
quantity := validate.RegisterField(line, "quantity", rx.NewLens(func(v OrderLine) float64 { return v.Quantity }, func(v *OrderLine, n float64) { v.Quantity = n }))
percent := validate.RegisterField(line, "percent", rx.NewLens(func(v OrderLine) float64 { return v.Percent }, func(v *OrderLine, n float64) { v.Percent = n }))
reduced := validate.RegisterField(line, "reduced", rx.NewLens(func(v OrderLine) bool { return v.Reduced }, func(v *OrderLine, b bool) { v.Reduced = b })).StringAdapter(
	func(s string) (bool, error) { return s == "true", nil },
	func(b bool) string {
		if b {
			return "true"
		}
		return ""
	})
`

const orderLineFieldsCode = `[]widgets.FormField[OrderLine]{
		{Field: widgets.Field{Name: "price", Kind: widgets.FieldNumber, Label: kit.Lit("Price (€)"), Required: true, Min: kit.F(0)}, Binding: widgets.BindTypedField(validate.FloatFieldAdapter(price))},
		{Field: widgets.Field{Name: "quantity", Kind: widgets.FieldNumber, Label: kit.Lit("Quantity"), Required: true, Min: kit.F(1), Max: kit.F(99)}, Binding: widgets.BindTypedField(validate.FloatFieldAdapter(quantity))},
		{Field: widgets.Field{Name: "reduced", Kind: widgets.FieldSwitch, Label: kit.Lit("Give a discount")}, Binding: widgets.BindTypedField(reduced)},
		{Field: widgets.Field{Name: "percent", Kind: widgets.FieldNumber, Label: kit.Lit("Discount (%)"), Required: true, Min: kit.F(0), Max: kit.F(100),
			Hidden: func(_ *rx.Track, values func(string) string) bool { return values("reduced") != "true" }}, Binding: widgets.BindTypedField(validate.FloatFieldAdapter(percent))},
	}`

func fieldsRef() []refRow {
	return []refRow{
		{"Model", "*validate.TypedForm[T]", "required", "Owner of the typed record. Read the record with Model.Value(t); it holds the last value that could be parsed.", ""},
		{"Fields", "[]widgets.FormField[T]", "required", "The same fields a Form takes: each pairs a widgets.Field with a Binding from widgets.BindTypedField. Hidden, Disabled, Validate, Render, Fold and Span work as they do there.", "fold"},
		{"Columns", "int", "1", "1 to 3; phones always use one.", ""},
		{"HeadingLevel", "int", "4", "Heading level of FieldHeading rows, including folded headings; 0 uses 4.", ""},
		{"Checked", "rx.Getter[bool]", "nil", "Shows what is wrong while true and follows each edit. Nil shows nothing; rx.Const(true) checks from the start.", ""},
		{"OnChange", "func(name, value string)", "nil", "The person changed a field.", ""},
	}
}
