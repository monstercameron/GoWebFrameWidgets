package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// The Controls, Widgets and Charts pages are long, so each has the same search
// and category filter at the top of its sidebar. This file builds both for all
// three: the pages differ only in their labs, categories and message keys.
//
// A filtered deep link only mounts matching labs. Once revealed, a preview
// stays mounted and keeps its state through subsequent filters.

var (
	// The search field sticks to the top of the sidebar while the rest scrolls.
	// Below the LG breakpoint the sidebar is a plain wrapper (display: contents)
	// so the field sticks to the top of the page's scroll instead; landscape
	// phones have no room for that. The top bar sticks from the MD breakpoint, two
	// rows high below LG.
	browseSticky = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: sticky; top: 0; z-index: var(--fw-z-raised); min-width: 0; margin-block-end: calc(var(--fw-space-md) * -1); padding-block: var(--fw-space-2xs) var(--fw-space-sm); background: var(--fw-bg)"),
			css.Media(ds.BelowLG, css.Decls("top: var(--fw-size-bar-wrapped)")),
			css.Media(ds.BelowMD, css.Decls("top: 0")),
			css.Media(ds.Short, css.Decls("position: static")))
	}}
	browseBlock = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0"))
	}}
	browseCap = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("margin: 0; font-size: var(--fw-text-sm); font-weight: var(--fw-weight-semibold); color: var(--fw-fg-soft)"))
	}}
)

// browseSpec is what differs between the three pages.
type browseSpec struct {
	prefix  string                           // message and element id prefix: "ctl", "wb" or "chp"
	section string                           // section id prefix: "control", "widget" or "chart"
	kinds   []string                         // the categories, "all" first
	ctor    func(*lab) string                // the constructor a lab's code calls
	sig     func(ctor string, l *lab) string // how the constructor is written in the section head
}

// browse is the search and filter state of one workbench page.
type browse struct {
	spec   browseSpec
	items  []browseItem
	refs   []h.ElRef
	text   *rx.Signal[string] // what the search field holds
	kind   *rx.Signal[string]
	mask   *rx.Memo[string] // one byte per item, see filterItems
	said   *rx.Signal[string]
	search h.ElRef
	rc     *router.Context
	wrote  string // the URL query this page last wrote, so its own echo is ignored
}

// newBrowse builds the state for labs, starting from the URL's q and kind.
func newBrowse(ctx context.Context, rc *router.Context, spec browseSpec, labs []*lab) *browse {
	if rc == nil {
		rc = router.From(ctx)
	}
	b := &browse{spec: spec, rc: rc, refs: make([]h.ElRef, len(labs)), said: rx.New("")}
	b.items = make([]browseItem, len(labs))
	for i, l := range labs {
		ctor := spec.ctor(l)
		b.items[i] = browseItem{lab: l, ctor: ctor, doc: newSearchDoc(labTerms(l, ctor))}
	}
	q, kind := "", "all"
	if b.rc != nil {
		q, kind = b.rc.PeekQuery("q"), kindOrAll(spec.kinds, b.rc.PeekQuery("kind"))
	}
	b.text, b.kind = rx.New(q), rx.New(kind)
	b.wrote = browseRawQuery(q, kind)

	labels := make(map[string]rx.Getter[string], len(spec.kinds))
	for _, k := range spec.kinds {
		labels[k] = kit.Msg(spec.prefix + ".type." + k).Getter(ctx)
	}
	b.mask = rx.NewMemo(ctx, func(t *rx.Track) string {
		return filterItems(b.items, b.text.Get(t), b.kind.Get(t), func(kind string) string {
			if get := labels[kind]; get != nil {
				return get(t)
			}
			return ""
		})
	})
	if b.rc != nil {
		rx.Effect(ctx, b.followURL)
	}
	return b
}

// shown is how many components the query and category leave on the page.
func (b *browse) shown(t *rx.Track) int { return strings.Count(b.mask.Get(t), "1") }

// hidden is the data-hidden value of item i.
func (b *browse) hidden(i int) rx.Getter[string] {
	return func(t *rx.Track) string { return strconv.FormatBool(b.mask.Get(t)[i] != '1') }
}

// followURL applies a query or category that arrived from the URL, for
// example through the back button. What the page wrote itself is skipped, so
// typing is never overwritten by an older URL.
func (b *browse) followURL(ctx context.Context, t *rx.Track) {
	q, kind := b.rc.Query(t, "q"), kindOrAll(b.spec.kinds, b.rc.Query(t, "kind"))
	raw := browseRawQuery(q, kind)
	if raw == b.wrote {
		return
	}
	b.wrote = raw
	b.text.Set(strings.TrimSpace(q))
	b.kind.Set(kind)
	b.announce(ctx)
}

// commit writes the query and category to the URL and announces the count.
// Typing replaces the history entry; choosing a category adds one.
func (b *browse) commit(ctx context.Context, replace bool) {
	raw := browseRawQuery(b.text.Peek(), b.kind.Peek())
	if b.rc != nil && raw != b.wrote {
		b.wrote = raw
		target := b.rc.Location(rx.Untracked()).Path
		if raw != "" {
			target += "?" + raw
		}
		opts := []router.NavOption{router.WithScroll(false)}
		if replace {
			opts = append(opts, router.WithReplace())
		}
		b.rc.Navigate(target, opts...)
	}
	b.announce(ctx)
}

// announce puts "12 of 55 controls shown", in the current language, in the
// polite live region.
func (b *browse) announce(ctx context.Context) {
	n := strings.Count(b.mask.Peek(), "1")
	b.said.Set(i18n.Plural(ctx, b.spec.prefix+".shown", float64(n), i18n.Str("total", strconv.Itoa(len(b.items)))))
}

// reset clears the query and the category and puts focus back in the field.
func (b *browse) reset(ctx context.Context) {
	b.text.Set("")
	b.kind.Set("all")
	b.commit(ctx, false)
	b.search.Focus()
}

// searchBlock is the search field at the top of the sidebar. It sticks while
// the sidebar scrolls and, on phones, where the sidebar sits above the
// components, while the page does.
func (b *browse) searchBlock(ctx context.Context) h.Node {
	p := b.spec.prefix

	// A "/" focuses the search unless a field already has the focus. The
	// selector matches the page's body only while no editable element is focused.
	h.DelegateDocument(ctx, "keydown", "body:not(:has(input:focus, textarea:focus, select:focus, [contenteditable]:focus))", func(e h.Event) {
		if e.Key() != "/" || e.CtrlKey() || e.MetaKey() || e.AltKey() || e.IsComposing() {
			return
		}
		e.PreventDefault()
		b.search.Focus()
	})

	return h.Div(browseSticky.Sheet(), h.ID(p+"-browse"),
		kit.SearchField(ctx, kit.SearchFieldOpts{
			Common:      kit.Common{ID: p + "-search", Size: kit.SizeSm, Description: kit.Msg("browse.hint"), Attrs: []h.Item{h.Ref(&b.search)}},
			Label:       kit.Msg(p + ".search"),
			Placeholder: kit.Msg("browse.placeholder"),
			Value:       b.text,
			Clearable:   true,
			Debounce:    ds.Duration("--fw-delay-search"),
			OnSearch:    func(string) { b.commit(ctx, true) },
		}))
}

// filterBlock is the categories, the count and the live region that announces
// the count, under the search field.
func (b *browse) filterBlock(ctx context.Context) h.Node {
	p := b.spec.prefix
	kindOpts := make([]kit.Option, len(b.spec.kinds))
	for i, k := range b.spec.kinds {
		kindOpts[i] = kit.Option{Value: k, Label: kit.Msg(p + ".type." + k)}
	}
	count := i18n.BindPlural(ctx, p+".shown", func(t *rx.Track) float64 { return float64(b.shown(t)) },
		i18n.Str("total", strconv.Itoa(len(b.items))))
	return h.Div(browseBlock.Sheet(),
		h.Div(ds.ColTight,
			h.P(browseCap.Sheet(), kit.Msg(p+".filter").Node(ctx)),
			kit.Segmented(ctx, kit.SegmentedOpts{Common: kit.Common{ID: p + "-category", Size: kit.SizeSm}, Label: kit.Msg(p + ".filter"),
				Value: b.kind, Options: kindOpts, Wrap: true, OnChange: func(string) { b.commit(ctx, false) }})),
		h.P(wbCount.Sheet(), h.ID(p+"-count"), h.Text(count)),
		h.P(ds.SrOnly, h.ID(p+"-live"), h.Role("status"), h.Aria("live", "polite"), h.Aria("atomic", "true"), h.Text(b.said.Get)))
}

// empty is the notice shown while nothing matches.
func (b *browse) empty(ctx context.Context) h.Node {
	return h.If(func(t *rx.Track) bool { return b.shown(t) == 0 }, func(ctx context.Context) h.Node {
		return widgets.EmptyState(ctx, widgets.EmptyOpts{
			Common: kit.Common{ID: b.spec.prefix + "-empty"}, Bordered: true, HeadingLevel: 2,
			Title: kit.Msg("browse.empty.title"), Text: kit.Msg("browse.empty.text"),
			Actions: []widgets.Action{{ID: "clear", Label: kit.Msg("browse.clear"), Variant: kit.Secondary, OnClick: func() { b.reset(ctx) }}},
		})
	})
}

// index is the sidebar list of components. Entries the search hides stay in
// the list, hidden, so the list is never rebuilt.
func (b *browse) index(ctx context.Context) h.Node {
	entries := []h.Item{index.Sheet()}
	for i, it := range b.items {
		ref := &b.refs[i]
		entries = append(entries, h.Li(indexItem.Sheet(), labHidden.Sheet(), h.BindAttr("data-hidden", b.hidden(i)),
			h.Button(indexBtn.Sheet(), h.Type("button"), h.Click(func() { ref.ScrollIntoView(h.ScrollOpts{Block: "start"}) }),
				h.Span(indexName.Sheet(), h.T(it.lab.name)), h.Span(indexCtor.Sheet(), h.T(it.ctor)))))
	}
	var names, issue string
	switch b.spec.section {
	case "control":
		names = "MaskedInput · DurationField · CurrencyField · Money · SignaturePad · TimeZoneSelect"
		issue = "29"
	case "widget":
		names = "TokenField · FilterBar · UploadQueue · TreeSelect · DataGrid · SortableList · SplitButton · ImageGallery · TransferList"
		issue = "87"
	case "chart":
		names = "Combo · BoxPlot · Waterfall · RangeBand · Treemap · Candlestick · Sankey"
		issue = "99"
	default:
		return h.Ul(entries...)
	}
	return h.Fragment(h.Ul(entries...), h.Div(sideBlock.Sheet(),
		h.P(sideTitle.Sheet(), kit.Msg("layout.roadmap").Node(ctx)),
		h.P(sideNote.Sheet(), h.Attr("dir", "ltr"), h.T(names)),
		kit.Link(ctx, kit.LinkOpts{Label: kit.Msg("layout.priorities"), External: true, Href: "https://github.com/monstercameron/GoWebFrameWidgets/issues/" + issue})))
}

// sections is the column of components, each in a section of its own.
func (b *browse) sections(ctx context.Context, copy copyCode) h.Node {
	items := []h.Item{controls.Sheet(), b.empty(ctx)}
	for i, it := range b.items {
		l := it.lab
		title := b.spec.section + "-" + l.id + "-title"
		items = append(items, h.Section(ctlSect.Sheet(), labHidden.Sheet(), h.ID(b.spec.section+"-"+l.id), h.Aria("labelledby", title), h.Ref(&b.refs[i]),
			h.Attr("data-category", l.category), h.BindAttr("data-hidden", b.hidden(i)),
			h.Div(ctlHead.Sheet(),
				h.H2(ctlTitle.Sheet(), h.ID(title), h.T(l.name)),
				h.Code(ctlSig.Sheet(), h.T(b.spec.sig(it.ctor, l))),
				h.Span(ctlParams.Sheet(), h.Span(kit.Msg("ctl.params").Node(ctx)), h.Span(ds.TNum, h.T(strconv.Itoa(len(l.params)))))),
			b.preview(ctx, i, copy)))
	}
	return h.Div(items...)
}

func (b *browse) preview(ctx context.Context, i int, copy copyCode) h.Node {
	build := func(ctx context.Context) h.Node {
		return b.items[i].lab.form(ctx, func(*rx.Track) bool { return true }, copy)
	}
	if b.mask.Peek()[i] == '1' {
		return build(ctx)
	}
	mounted := rx.New(false)
	rx.WatchSync(ctx, func(t *rx.Track) {
		if !mounted.Peek() && b.mask.Get(t)[i] == '1' {
			mounted.Set(true)
		}
	})
	return h.If(mounted.Get, build)
}

// withKinds sets each lab's category from kinds, which maps lab ids to them.
func withKinds(labs []*lab, kinds map[string]string) []*lab {
	for _, l := range labs {
		l.category = kinds[l.id]
	}
	return labs
}
