package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// IndexItem is one entry of an IndexList.
type IndexItem struct {
	Number kit.Text // a figure in the margin, such as "03"
	Title  kit.Text // the entry's name; it is the link's text
	Text   kit.Text // a line saying what is behind the link
	Tags   []string // short names in the code face, such as the packages the entry shows
	Href   string   // a path in this app or a full URL
}

// IndexListOpts parameterises IndexList.
type IndexListOpts struct {
	kit.Common
	Label kit.Text // names the list for screen readers
	Items []IndexItem
}

var (
	indexStyle = ds.Lazy{Build: func() css.Sheet {
		return sized("display: flex; flex-direction: column; min-width: 0; margin: 0; padding: 0; list-style: none; border-top: var(--fw-line-rule); font-size: var(--c-text); color: var(--fw-fg)")
	}}
	indexRow = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: grid; font-size: var(--fw-text-body); grid-template-columns: var(--fw-cols-index); gap: var(--fw-space-index); min-width: 0; padding: var(--fw-pad-index); color: var(--fw-fg); text-decoration: none; border-bottom: var(--fw-line-subtle)",
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover("background: var(--fw-subtle-hover)"), ds.FocusRing, ds.Touch(),
			css.Media(below("--fw-bp-index"), ds.Decl("grid-template-columns: var(--fw-cols-index-narrow)")...))
	}}
	indexNumber = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("font-family: var(--fw-font-display); font-size: var(--fw-text-figure); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-normal); color: var(--fw-muted); font-variant-numeric: tabular-nums; letter-spacing: var(--fw-tracking-numeric)")
	}}
	indexMain = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0")
	}}
	indexTitle = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("font-size: var(--fw-text-lg); font-weight: var(--fw-weight-semibold)")
	}}
	indexText = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("font-size: var(--fw-text-base); color: var(--fw-fg-soft); max-width: var(--fw-size-measure)")
	}}
	indexTags = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: flex; flex-wrap: wrap; align-content: start; gap: var(--fw-space-xs); min-width: 0",
			css.Media(below("--fw-bp-index"), ds.Decl("grid-column: 2")...))
	}}
	indexTag = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: inline-flex; align-items: center; padding: var(--fw-pad-tag); border-radius: var(--fw-radius-xs); font-family: var(--fw-font-code); font-size: var(--fw-text-xs); line-height: var(--fw-leading-normal); background: var(--fw-surface-alt); color: var(--fw-fg-soft); border: var(--fw-line-subtle)")
	}}
)

// IndexList is a ruled index of linked entries: a figure in the margin, a title
// with a line of text, and tags. Each row is one link, so the whole row is the
// target.
func IndexList(ctx context.Context, o IndexListOpts) h.Node {
	if ds.Dev {
		var p []string
		if len(o.Items) == 0 {
			p = append(p, "Items is empty")
		}
		for i, it := range o.Items {
			if it.Title.Zero() {
				p = append(p, "Items["+strconv.Itoa(i)+"] has no Title, so its link has no name")
			}
			if it.Href == "" {
				p = append(p, "Items["+strconv.Itoa(i)+"] has no Href")
			}
		}
		warn("IndexList", o.Common, p)
	}
	id := o.ElementID(ctx, "index")
	items := box(ctx, o.Common, id, indexStyle.Sheet())
	if !o.Label.Zero() && o.AriaLabel.Zero() {
		items = append(items, o.Label.Attr(ctx, "aria-label"))
	}
	for _, it := range o.Items {
		main := []h.Item{indexMain.Sheet(), text(ctx, it.Title, "span", indexTitle.Sheet()), text(ctx, it.Text, "span", indexText.Sheet())}
		row := []h.Item{indexRow.Sheet(), text(ctx, it.Number, "span", indexNumber.Sheet()), h.Span(main...)}
		if len(it.Tags) > 0 {
			tags := []h.Item{indexTags.Sheet()}
			for _, t := range it.Tags {
				tags = append(tags, h.Span(indexTag.Sheet(), h.T(t)))
			}
			row = append(row, h.Span(tags...))
		}
		items = append(items, h.Li(router.Link(it.Href, row...)))
	}
	return o.Themed(h.Ul(items...), true)
}
