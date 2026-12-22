package widgets

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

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

// Numbering chooses whether IndexList uses supplied numbers, row ordinals or no number track.
type Numbering string

const (
	// NumberSupplied displays each item's Number when provided.
	NumberSupplied Numbering = "supplied"
	// NumberOrdinal displays one-based row ordinals.
	NumberOrdinal Numbering = "ordinal"
	// NumberNone hides numbers and gives the text the full row width.
	NumberNone Numbering = "none"
)

// TagPlacement selects where tags appear relative to an index entry.
type TagPlacement string

const (
	// TagsResponsive keeps tags beside the entry on wide screens and below on narrow screens.
	TagsResponsive TagPlacement = "responsive"
	// TagsBelow places tags below the title and text at every width.
	TagsBelow TagPlacement = "below"
	// TagsHidden omits tags.
	TagsHidden TagPlacement = "hidden"
)

// IndexPadding selects token-based row padding.
type IndexPadding string

const (
	// IndexPaddingDefault preserves the standard index spacing.
	IndexPaddingDefault IndexPadding = ""
	// IndexPaddingCompact uses the compact spacing token.
	IndexPaddingCompact IndexPadding = "compact"
)

// IndexListOpts parameterises IndexList.
type IndexListOpts struct {
	kit.Common
	Label        kit.Text // names the list for screen readers
	Items        []IndexItem
	Numbering    Numbering
	TagPlacement TagPlacement
	RowPadding   IndexPadding
	Limit        int                       // entries shown while closed; 0 shows every entry
	MoreLabel    func(hidden int) kit.Text // nil reads "Show {count} more" in the locale
	LessLabel    kit.Text                  // zero reads "Show less"
	Open         *rx.Signal[bool]          // whether the entries past Limit show; nil keeps it inside
	OnToggle     func(open bool)           // the user opened or closed the entries past Limit
}

var (
	indexStyle = ds.Lazy{Build: func() css.Sheet {
		return kit.SizedSheet(css.Decls("display: flex; flex-direction: column; min-width: 0; margin: 0; padding: 0; list-style: none; border-top: var(--fw-line-rule); font-size: var(--c-text); color: var(--fw-fg)"))
	}}
	indexRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; font-size: var(--fw-text-body); grid-template-columns: var(--fw-cols-index); gap: var(--fw-space-index); min-width: 0; padding: var(--fw-pad-index); color: var(--fw-fg); text-decoration: none; border-bottom: var(--fw-line-subtle)"),
			css.AttrSel(`[data-numbered="false"]`, css.Decls("grid-template-columns: minmax(0, 1fr)")),
			css.AttrSel(`[data-padding="compact"]`, css.Decls("padding-block: var(--fw-space-xs)")),
			motion(css.Transition("var(--fw-transition-fill)")),
			pointerHover(css.Decls("background: var(--fw-subtle-hover)")), ds.FocusRing, ds.Touch(),
			css.Media(below("--fw-bp-index"), css.Decls("grid-template-columns: var(--fw-cols-index-narrow)")),
			css.Media(below("--fw-bp-index"), css.AttrSel(`[data-numbered="false"]`, css.Decls("grid-template-columns: minmax(0, 1fr)"))))
	}}
	indexNumber = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-family: var(--fw-font-display); font-size: var(--fw-text-figure); font-weight: var(--fw-weight-semibold); line-height: var(--fw-leading-normal); color: var(--fw-muted); font-variant-numeric: tabular-nums; letter-spacing: var(--fw-tracking-numeric)"))
	}}
	indexMain = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-xs); min-width: 0"))
	}}
	indexTitle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-size: var(--fw-text-lg); font-weight: var(--fw-weight-semibold)"))
	}}
	indexText = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("font-size: var(--fw-text-base); color: var(--fw-fg-soft); max-width: var(--fw-size-measure)"))
	}}
	indexTags = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-content: start; gap: var(--fw-space-xs); min-width: 0"),
			css.AttrSel(`[data-tag-placement="below"]`, css.Decls("grid-column: 2; grid-row: 2")),
			css.AttrSel(`[data-numbered="false"]`, css.Decls("grid-column: 1; grid-row: 2")),
			css.Media(below("--fw-bp-index"), css.Decls("grid-column: 2")),
			css.Media(below("--fw-bp-index"), css.AttrSel(`[data-numbered="false"]`, css.Decls("grid-column: 1; grid-row: 2"))))
	}}
	indexTag = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-flex; align-items: center; padding: var(--fw-pad-tag); border-radius: var(--fw-radius-xs); font-family: var(--fw-font-code); font-size: var(--fw-text-xs); line-height: var(--fw-leading-normal); background: var(--fw-surface-alt); color: var(--fw-fg-soft); border: var(--fw-line-subtle)"))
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
		if o.Numbering != "" && o.Numbering != NumberSupplied && o.Numbering != NumberOrdinal && o.Numbering != NumberNone {
			p = append(p, "Numbering must be NumberSupplied, NumberOrdinal or NumberNone")
		}
		if o.TagPlacement != "" && o.TagPlacement != TagsResponsive && o.TagPlacement != TagsBelow && o.TagPlacement != TagsHidden {
			p = append(p, "TagPlacement must be TagsResponsive, TagsBelow or TagsHidden")
		}
		if o.RowPadding != IndexPaddingDefault && o.RowPadding != IndexPaddingCompact {
			p = append(p, "RowPadding must be IndexPaddingDefault or IndexPaddingCompact")
		}
		p = append(p, capProblems(o.Limit, o.Open != nil)...)
		warn("IndexList", o.Common, p)
	}
	id := o.ElementID(ctx, "index")
	if o.Numbering == "" {
		o.Numbering = NumberSupplied
	}
	if o.Numbering != NumberSupplied && o.Numbering != NumberOrdinal && o.Numbering != NumberNone {
		o.Numbering = NumberSupplied
	}
	if o.TagPlacement == "" {
		o.TagPlacement = TagsResponsive
	}
	if o.TagPlacement != TagsResponsive && o.TagPlacement != TagsBelow && o.TagPlacement != TagsHidden {
		o.TagPlacement = TagsResponsive
	}
	if o.RowPadding != IndexPaddingCompact {
		o.RowPadding = IndexPaddingDefault
	}
	items := box(ctx, o.Common, id, indexStyle.Sheet())
	items = append(items, h.Attr("data-numbering", string(o.Numbering)))
	more := newShowMore(o.Open, o.Limit, o.OnToggle)
	items = append(items, more.rowsFocus()...)
	more.watch(ctx, nil)
	if !o.Label.Zero() && o.AriaLabel.Zero() {
		items = append(items, o.Label.Attr(ctx, "aria-label"))
	}
	for i, it := range o.Items {
		main := []h.Item{indexMain.Sheet(), text(ctx, it.Title, "span", indexTitle.Sheet()), text(ctx, it.Text, "span", indexText.Sheet())}
		number := it.Number
		if o.Numbering == NumberOrdinal {
			number = kit.Lit(strconv.Itoa(i + 1))
		}
		row := []h.Item{indexRow.Sheet(), h.Attr("data-numbered", strconv.FormatBool(o.Numbering != NumberNone && !number.Zero())), h.Attr("data-tag-placement", string(o.TagPlacement)), h.Attr("data-padding", string(o.RowPadding))}
		if o.Numbering != NumberNone && !number.Zero() {
			row = append(row, text(ctx, number, "span", indexNumber.Sheet()))
		}
		row = append(row, h.Span(main...))
		if o.TagPlacement != TagsHidden && len(it.Tags) > 0 {
			tags := []h.Item{indexTags.Sheet(), h.Attr("data-numbered", strconv.FormatBool(o.Numbering != NumberNone && !number.Zero())), h.Attr("data-tag-placement", string(o.TagPlacement))}
			for _, t := range it.Tags {
				tags = append(tags, h.Span(indexTag.Sheet(), h.T(t)))
			}
			row = append(row, h.Span(tags...))
		}
		entry := []h.Item{router.Link(it.Href, row...)}
		if more.limit > 0 && i >= more.limit {
			entry = append(entry, h.HiddenIf(func(t *rx.Track) bool { return !more.shown(i, t) }))
		}
		items = append(items, h.Li(entry...))
	}
	if more.limit <= 0 {
		return o.Themed(h.Ul(items...), true)
	}
	moreButton := h.Fragment()
	if hidden := len(o.Items) - more.limit; hidden > 0 {
		moreButton = more.control(ctx, o.Common, id, id, func(*rx.Track) int { return hidden }, o.MoreLabel, o.LessLabel)
	}
	return o.Themed(h.Div(h.Ul(items...), moreButton), true)
}
