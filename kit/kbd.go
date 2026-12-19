package kit

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// KbdOpts parameterises Kbd.
type KbdOpts struct {
	Common
	Keys  string // the key or the combination, with + between keys: "Ctrl+K"
	Label Text   // what a screen reader says instead of the keys, for example "Control K"
}

// Kbd renders a key or a key combination in the shape of a keycap, using the
// kbd element with one nested element for each key. Key names are shown as
// written; give Label to have them spoken in the active language.
func Kbd(ctx context.Context, o KbdOpts) h.Node {
	if ds.Dev {
		warn("Kbd", o.Common, o.Label, o.problems())
	}
	id := o.ElementID(ctx, "kb")
	keys := splitKeys(o.Keys)
	shown := make([]h.Item, 0, len(keys)*2+2)
	shown = append(shown, cKbdGroup.Sheet(), h.ID(id), o.SizeAttr())
	spoken := !o.Label.Zero()
	for i, k := range keys {
		if k == "" {
			continue
		}
		if i > 0 {
			shown = append(shown, h.Span(cKbdJoin.Sheet(), h.Aria("hidden", "true"), h.T("+")))
		}
		cap := []h.Item{cKbd.Sheet(), h.T(k)}
		if spoken {
			cap = append(cap, h.Aria("hidden", "true"))
		}
		shown = append(shown, h.Elem("kbd", cap...))
	}
	if spoken {
		shown = append(shown, h.Span(ds.SrOnly, o.Label.Node(ctx)))
	}
	shown = append(shown, o.Attrs...)
	return o.Themed(h.Elem("kbd", shown...), false)
}

var (
	cKbdGroup = ds.Lazy{Build: func() css.Sheet {
		return csx(ownSize+"display: inline-flex; align-items: center; gap: var(--fw-space-2xs); font-family: var(--fw-font-code); font-size: var(--fw-text-sm); color: var(--fw-fg)",
			ds.Attr(`[data-size="sm"]`, "font-size: var(--fw-text-xs)"), ds.Attr(`[data-size="lg"]`, "font-size: var(--fw-text-base)"))
	}}
	cKbd = ds.Lazy{Build: func() css.Sheet {
		return ds.SX("display: inline-block; min-width: var(--fw-size-keycap); padding: 0 var(--fw-space-xs); font: inherit; line-height: var(--fw-leading-normal); text-align: center; color: var(--fw-fg); background: var(--fw-surface-alt); border: var(--fw-line-default); border-bottom-width: var(--fw-border-width-strong); border-radius: var(--fw-radius-sm)")
	}}
	cKbdJoin = ds.Lazy{Build: func() css.Sheet { return ds.SX("color: var(--fw-muted)") }}
)

// splitKeys splits "Ctrl+K" into its keys. A plus that stands for the key
// itself ("Ctrl++", or "+" alone) is kept as a key.
func splitKeys(s string) []string {
	var out []string
	for s != "" {
		i := strings.IndexByte(s[1:], '+')
		if i < 0 {
			out = append(out, s)
			break
		}
		out = append(out, s[:i+1])
		s = s[i+2:]
	}
	return out
}
