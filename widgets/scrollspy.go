package widgets

import (
	"context"
	"math"
	"slices"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// fragmentLink splits a link to a section of this page into the path it is on
// and the section's ID. A link to another site, or one without a fragment, is
// not one.
func fragmentLink(href string) (path, frag string, ok bool) {
	if strings.Contains(href, "://") || strings.HasPrefix(href, "//") {
		return "", "", false
	}
	path, frag, found := strings.Cut(href, "#")
	if !found || frag == "" {
		return "", "", false
	}
	return path, frag, true
}

// onLinkPath reports whether a link's path is the current one. A link with
// only a fragment is on whichever page it sits on.
func onLinkPath(linkPath, current string) bool {
	return linkPath == "" || linkPath == current
}

// hasSectionLink reports whether any link names a section of a page.
func hasSectionLink(links []NavLink) bool {
	for _, l := range links {
		if _, _, ok := fragmentLink(l.Href); ok {
			return true
		}
	}
	return false
}

// sectionsOn returns the sections the scroll spy follows: the fragments of the
// links that are on the current path and have no explicit Current.
func sectionsOn(current string, links []NavLink) []string {
	var ids []string
	for _, l := range links {
		path, frag, ok := fragmentLink(l.Href)
		if ok && l.Current == nil && onLinkPath(path, current) && !slices.Contains(ids, frag) {
			ids = append(ids, frag)
		}
	}
	return ids
}

// spySection returns the index of the section being read: the last one whose
// top has passed line, or the last one in the document at the end of the page.
// tops holds each section's top edge in viewport pixels, NaN where the page has
// no such section. It returns -1 when no section has passed line.
func spySection(tops []float64, line float64, atEnd bool) int {
	best := -1
	for i, top := range tops {
		if math.IsNaN(top) || (!atEnd && top > line) {
			continue
		}
		if best < 0 || top > tops[best] {
			best = i
		}
	}
	return best
}

// watchScrollSpy keeps section set to the section being read, among the
// sections the links name on the router's current path. While no link names a
// section on that path it attaches nothing and does no work.
func watchScrollSpy(ctx context.Context, rc *router.Context, links []NavLink, section *rx.Signal[string]) {
	var stop func()
	rx.WatchSync(ctx, func(t *rx.Track) {
		if stop != nil {
			stop()
			stop = nil
		}
		section.Set("")
		ids := sectionsOn(rc.Path(t), links)
		if len(ids) == 0 {
			return
		}
		update := func() {
			tops, line, atEnd := sectionTops(ids)
			if i := spySection(tops, line, atEnd); i >= 0 {
				section.Set(ids[i])
			} else {
				section.Set("")
			}
		}
		stop = listenSections(update)
	})
	rx.OnCleanup(ctx, func() {
		if stop != nil {
			stop()
		}
	})
}
