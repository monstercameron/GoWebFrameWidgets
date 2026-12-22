//go:build js && wasm

// Command radio renders the RadioGroup and CheckboxGroup layouts, and a form's
// radio field, with described options, so the browser suite can read the name and description that Chromium
// computes for each option, and check where the description is drawn. The page's
// hash picks the direction, the colour mode and the size: "#/rtl/dark/md".
package main

import (
	"context"
	"maps"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/validate"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func options(rtl bool) []kit.Option {
	if rtl {
		return []kit.Option{
			{Value: "all", Label: kit.Lit("كل الديون أولاً"), Description: kit.Lit("أول 1000 دولار، ثم كل دين ما عدا المنزل، ثم مدخرات تكفي من ثلاثة إلى ستة أشهر من النفقات.")},
			{Value: "both", Label: kit.Lit("الاثنان معاً"), Description: kit.Lit("النصف للديون والنصف للمدخرات.")},
			{Value: "plain", Label: kit.Lit("بلا خطة")},
			{Value: "off", Label: kit.Lit("غير متاح"), Description: kit.Lit("يحتاج إلى حساب مرتبط."), Disabled: true},
		}
	}
	return []kit.Option{
		{Value: "all", Label: kit.Lit("All debts first"), Description: kit.Lit("A first $1,000, then every debt but the house, then savings that cover three to six months of expenses.")},
		{Value: "both", Label: kit.Lit("Both at once"), Description: kit.Lit("Half to debts and half to savings.")},
		{Value: "plain", Label: kit.Lit("No plan")},
		{Value: "off", Label: kit.Lit("Linked accounts"), Description: kit.Lit("Needs a linked account."), Disabled: true},
	}
}

type answers struct{ Split string }

// form asks one FieldRadio question whose options explain themselves.
func form(ctx context.Context, size kit.Size, options []kit.Option) h.Node {
	model := validate.NewTypedForm(ctx, answers{Split: "both"})
	split := validate.RegisterField(model, "split", rx.NewLens(
		func(a answers) string { return a.Split }, func(a *answers, v string) { a.Split = v }))
	binding := widgets.BindTypedField(split.StringAdapter(func(v string) (string, error) { return v, nil }, func(v string) string { return v }))
	return widgets.Form(ctx, widgets.FormOpts[answers]{Common: kit.Common{ID: "form", Size: size}, Model: model, OnSubmit: func(context.Context, answers) error { return nil },
		Fields: []widgets.FormField[answers]{{Field: widgets.Field{Name: "split", Kind: widgets.FieldRadio, Label: kit.Lit("How to split it"), Options: options}, Binding: binding}}})
}

func main() {
	mux := router.New(router.WithHashMode())
	mux.Handle("/{dir}/{mode}/{size}", func(ctx context.Context, rc *router.Context) h.Node {
		dir, mode, size := rc.PeekPathValue("dir"), rc.PeekPathValue("mode"), kit.Size(rc.PeekPathValue("size"))
		opts := options(dir == "rtl")
		live := rx.NewEqual([]kit.Option{{Value: "x", Label: kit.Lit("Live option")}}, nil)
		plain := []kit.Option{{Value: "a", Label: kit.Lit("One")}, {Value: "b", Label: kit.Lit("Two")}}
		word := func(ltr, rtl string) kit.Text {
			if dir == "rtl" {
				return kit.Lit(rtl)
			}
			return kit.Lit(ltr)
		}
		named := []kit.Option{{Value: "n", Label: kit.Lit("Visible"), Description: kit.Lit("Told apart by its attributes."), Attrs: []h.Item{h.Aria("label", "Visible, renamed")}}}
		radio := func(id string, layout kit.RadioLayout, columns int, options []kit.Option, live rx.Getter[[]kit.Option]) h.Node {
			return kit.RadioGroup(ctx, kit.RadioGroupOpts{Common: kit.Common{ID: id, Size: size}, Legend: kit.Lit("Radio " + id), Value: rx.New(""), Layout: layout, CardColumns: columns, Options: options, OptionsFn: live})
		}
		checks := func(id string, layout kit.RadioLayout) h.Node {
			return kit.CheckboxGroup(ctx, kit.CheckboxGroupOpts{Common: kit.Common{ID: id, Size: size}, Legend: kit.Lit("Checks " + id), Values: kit.NewList(), Layout: layout, SelectAll: true, Options: opts})
		}
		return h.Div(h.Attr("dir", dir), h.Data("theme", mode), h.Data("page", "radio"), ds.Page(),
			h.Main(h.ID("main"), ds.ColStack, h.H1(h.T("Choice groups")),
				radio("radio-cards", kit.RadioCards, 0, opts, nil),
				checks("check-cards", kit.RadioCards),
				radio("radio-stack", kit.RadioStack, 0, opts, nil),
				checks("check-stack", kit.RadioStack),
				radio("radio-inline", kit.RadioInline, 0, plain, nil),
				radio("radio-columns", kit.RadioCards, 3, opts, nil),
				radio("radio-live-cards", kit.RadioCards, 0, nil, live.Get),
				radio("radio-live-stack", kit.RadioStack, 0, nil, live.Get),
				radio("radio-named", kit.RadioCards, 0, named, nil),
				form(ctx, size, opts),
				kit.RadioGroup(ctx, kit.RadioGroupOpts{Common: kit.Common{ID: "radio-required", Size: size}, Legend: word("Account", "الحساب"), Value: rx.New(""), Options: opts, Required: true,
					Invalid: rx.Const(true), Error: word("Choose an account.", "اختر حساباً.")}),
				radio("radio-optional", kit.RadioInline, 0, plain, nil),
				kit.CheckboxGroup(ctx, kit.CheckboxGroupOpts{Common: kit.Common{ID: "check-required", Size: size}, Legend: word("Days", "الأيام"), Values: kit.NewList(), Options: plain, Required: true,
					Invalid: rx.Const(true), Error: word("Choose a day.", "اختر يوماً.")}),
				kit.CheckboxGroup(ctx, kit.CheckboxGroupOpts{Common: kit.Common{ID: "check-renamed", Size: size, AriaLabel: word("Days to deliver", "أيام التسليم")}, Legend: word("Days", "الأيام"), Values: kit.NewList(), Options: plain, Required: true}),
				kit.Fieldset(ctx, kit.FieldsetOpts{Common: kit.Common{ID: "fieldset-required", Size: size, AriaLabel: word("Delivery address", "عنوان التسليم")}, Legend: word("Address", "العنوان"), Required: true,
					Invalid: rx.Const(true), Error: word("Enter the street.", "أدخل الشارع."), Body: func(ctx context.Context) h.Node {
						return kit.TextField(ctx, kit.TextFieldOpts{Common: kit.Common{ID: "street", Size: size}, Label: word("Street", "الشارع"), Value: rx.New(""), Required: true, Invalid: rx.Const(true)})
					}}),
				widgets.TagInput(ctx, widgets.TagInputOpts{Common: kit.Common{ID: "tags", Size: size}, Label: word("Tags", "الوسوم"), Tags: kit.NewList(),
					Validate: func(string) kit.Text { return word("Not this one.", "ليس هذا.") }}),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "describe"}, Label: kit.Lit("Describe"), OnClick: func() {
					live.Set([]kit.Option{{Value: "x", Label: kit.Lit("Live option"), Description: kit.Lit("Described now.")}})
				}}),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: "undescribe"}, Label: kit.Lit("Remove the description"), OnClick: func() {
					live.Set([]kit.Option{{Value: "x", Label: kit.Lit("Live option")}})
				}})))
	})
	b := i18n.NewBundle("en")
	messages := maps.Clone(kit.Catalog("en"))
	maps.Copy(messages, widgets.Catalog("en"))
	b.AddCatalog("en", i18n.Catalog{Messages: messages, Plurals: kit.Plurals("en")})
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
