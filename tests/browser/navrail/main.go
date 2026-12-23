//go:build js && wasm

// Command navrail renders a NavRail over groups that change, longer than the
// screen. The browser suite changes them with input events on a field that never has
// the focus, because a press on a button would take the focus out of the rail.
package main

import (
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

type page struct {
	id, name, href, icon, badge string
	drawn, disabled, command    bool
}

type group struct {
	id, name string
	pages    []page
}

func start() []group {
	fixed, own := group{id: "main", name: "Main"}, group{id: "own", name: "Your pages"}
	for i := range 30 {
		n := strconv.Itoa(i)
		fixed.pages = append(fixed.pages, page{id: "m" + n, name: "Section " + n, icon: "\u25a3", href: "/m" + n})
	}
	for i := range 10 {
		n := strconv.Itoa(i)
		own.pages = append(own.pages, page{id: "p" + n, name: "Page " + n, icon: "\u25c7"})
	}
	return []group{fixed, {id: "none", name: "Nothing here"}, own}
}

// change applies one edit, written as a verb and its arguments, to a copy.
func change(groups []group, edit string) []group {
	out := make([]group, len(groups))
	for i, g := range groups {
		out[i] = group{g.id, g.name, slices.Clone(g.pages)}
	}
	args := strings.Split(edit, ":")
	find := func(id string) (g, i int) {
		for g := range out {
			if i := slices.IndexFunc(out[g].pages, func(p page) bool { return p.id == id }); i >= 0 {
				return g, i
			}
		}
		panic("no page " + id)
	}
	switch args[0] {
	case "add": // add:group:position:id
		g := slices.IndexFunc(out, func(g group) bool { return g.id == args[1] })
		at, _ := strconv.Atoi(args[2])
		out[g].pages = slices.Insert(out[g].pages, at, page{id: args[3], name: "New " + args[3], icon: "\u25c7"})
	case "remove": // remove:id
		g, i := find(args[1])
		out[g].pages = slices.Delete(out[g].pages, i, i+1)
	case "clear": // clear:group
		g := slices.IndexFunc(out, func(g group) bool { return g.id == args[1] })
		out[g].pages = nil
	case "set": // set:id:field:value
		g, i := find(args[1])
		p := &out[g].pages[i]
		switch args[2] {
		case "name":
			p.name = args[3]
		case "href":
			p.href = args[3]
		case "icon":
			p.icon = args[3]
		case "badge":
			p.badge = args[3]
		case "drawn":
			p.drawn = true
		case "command":
			p.command = args[3] == "true"
		case "disabled":
			p.disabled = true
		}
	case "move": // move:id:group:position
		g, i := find(args[1])
		p := out[g].pages[i]
		out[g].pages = slices.Delete(out[g].pages, i, i+1)
		to := slices.IndexFunc(out, func(g group) bool { return g.id == args[2] })
		at, _ := strconv.Atoi(args[3])
		out[to].pages = slices.Insert(out[to].pages, at, p)
	case "reverse": // reverse:group
		g := slices.IndexFunc(out, func(g group) bool { return g.id == args[1] })
		slices.Reverse(out[g].pages)
	case "groups":
		slices.Reverse(out)
	}
	return out
}

func main() {
	never := func(a, b []group) bool { return false }
	data := rx.NewEqual(start(), never)
	mux := router.New(router.WithHashMode())
	page := func(ctx context.Context, _ *router.Context) h.Node {
		done, mode := rx.New(""), rx.New("light")
		edit := h.OnInput(func(e h.Event) {
			switch verb, arg, _ := strings.Cut(e.Value(), ":"); verb {
			case "mode":
				mode.Set(arg)
			case "lang":
				i18n.SetLocale(ctx, arg)
			default:
				data.Set(change(data.Peek(), e.Value()))
			}
		})
		rail := widgets.NavRail(ctx, widgets.NavRailOpts{Common: kit.Common{ID: "rail"}, Collapsible: true, StickyOffset: widgets.StickyOffsetZero, Value: rx.New("p1"),
			GroupsFn: func(t *rx.Track) []widgets.NavGroup {
				var out []widgets.NavGroup
				for _, g := range data.Get(t) {
					group := widgets.NavGroup{ID: g.id, Label: kit.Lit(g.name)}
					for _, p := range g.pages {
						item := widgets.NavItem{ID: p.id, Label: kit.Lit(p.name), Icon: p.icon, Href: p.href, Disabled: p.disabled, Command: p.command, OnClick: func() { done.Set(p.id + " " + p.name) }}
						if p.badge != "" {
							item.Badge = kit.Lit(p.badge)
						}
						if p.drawn {
							item.Leading = func(ctx context.Context) h.Node {
								return widgets.Icon(ctx, widgets.IconOpts{Common: kit.Common{Size: kit.SizeSm}, Name: widgets.IconClock, Decorative: true})
							}
						}
						group.Items = append(group.Items, item)
					}
					out = append(out, group)
				}
				return out
			}})
		return h.Div(h.ID("root"), h.BindAttr("data-theme", mode.Get), ds.Page(),
			widgets.AppShell(ctx, widgets.AppShellOpts{Side: func(context.Context) h.Node { return rail },
				Main: func(context.Context) h.Node {
					return h.Div(h.H1(h.T("A page")), h.Input(h.ID("edit"), h.Aria("label", "Edit"), edit), h.P(h.ID("done"), h.Text(done.Get)), h.Button(h.ID("outside"), h.Type("button"), h.T("Outside")))
				}}))
	}
	mux.HandleIndex(page)
	mux.Handle("/m1", page)
	mux.Handle("/folded", func(ctx context.Context, _ *router.Context) h.Node {
		openA := rx.New(false)
		collapsed := rx.New(false)
		picked := rx.New("")
		groups := rx.NewEqual([]widgets.NavGroup{
			{ID: "ga", Label: kit.Lit("Folded"), Collapsible: true, Open: openA, Items: []widgets.NavItem{
				{ID: "f1", Label: kit.Lit("Alpha"), Icon: "\u25c7", OnClick: func() { picked.Set("f1") }},
				{ID: "f2", Label: kit.Lit("Beta"), Icon: "\u25c7", OnClick: func() { picked.Set("f2") }},
			}},
		}, nil)
		return h.Div(ds.Page(),
			widgets.NavRail(ctx, widgets.NavRailOpts{
				Common:      kit.Common{ID: "folded-rail"},
				Collapsible: true,
				Collapsed:   collapsed,
				GroupsFn:    groups.Get,
			}),
			h.Span(h.ID("folded-picked"), h.Text(picked.Get)),
		)
	})
	b := i18n.NewBundle("en")
	for _, locale := range []string{"en", "ar"} {
		catalog := maps.Clone(kit.Catalog(locale))
		maps.Copy(catalog, widgets.Catalog(locale))
		plurals := kit.Plurals(locale)
		maps.Copy(plurals, widgets.Plurals(locale))
		b.AddCatalog(locale, i18n.Catalog{Messages: catalog, Plurals: plurals})
	}
	if err := app.New(mux, app.WithGlobalCSS(ds.Globals()...), app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en", "ar"}, Bundle: b})).Mount("#app"); err != nil {
		println(err.Error())
	}
}
