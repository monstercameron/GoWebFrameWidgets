package widgets

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// SkipLinkOpts parameterises SkipLink.
type SkipLinkOpts struct {
	kit.Common
	// Target is the ID of the element the link skips to, with or without the "#".
	// The element must be able to take focus, so give it tabindex="-1"; AppShell's
	// main does. "main" when unset.
	Target string
	Label  kit.Text // the link text; "Skip to content" when unset
}

// skipLinkSheet hides the link above the page until it takes focus, then shows it
// at the top of the page, over the top bar.
var skipLinkSheet = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("position: absolute; inset-inline-start: var(--fw-space-md); top: calc(-1 * var(--fw-size-bar)); z-index: var(--fw-z-toast); padding: var(--fw-pad-control-md); background: var(--fw-surface-elev); color: var(--fw-fg); border: var(--fw-line-default); border-radius: var(--fw-radius-sm); font-family: var(--fw-font-body); font-size: var(--fw-text-md); font-weight: var(--fw-weight-medium); text-decoration: none"),
		css.Focus(css.Decls("top: var(--fw-space-sm)")), ds.FocusRing)
}}

// SkipLink is the first link on a page: it jumps a keyboard or screen-reader user
// past the navigation to Target. It is an ordinary anchor, so before the client
// loads, and without JavaScript, the browser moves to the target itself. Once the
// client runs, it moves focus to the target and does not change the fragment,
// which a hash-routed app would read as a route.
func SkipLink(ctx context.Context, o SkipLinkOpts) h.Node {
	target := strings.TrimPrefix(o.Target, "#")
	if target == "" {
		target = "main"
	}
	if ds.Dev {
		var p []string
		if strings.ContainsAny(target, " \t\r\n") {
			p = append(p, "Target is an element ID, so it cannot contain spaces")
		}
		warn("SkipLink", o.Common, p)
	}
	label := o.Label
	if label.Zero() {
		label = kit.Msg("wg.skip")
	}
	id := o.ElementID(ctx, "skip")
	items := append(box(ctx, o.Common, id, skipLinkSheet.Sheet()), h.Href("#"+target), h.On("click", func(ev h.Event) {
		ev.PreventDefault()
		focusByID(target)
	}), label.Node(ctx))
	return o.Themed(h.A(items...), false)
}
