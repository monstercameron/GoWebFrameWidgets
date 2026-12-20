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
	Keys     string // the key or the combination, with + between keys: "Ctrl+K"
	Label    Text   // what a screen reader says instead of the keys, for example "Control K"
	Steps    []KbdStep
	Platform KbdPlatform
}

// KbdStep is one chord in a shortcut sequence.
type KbdStep struct {
	Keys  []string
	Label Text
}

// KbdPlatform selects modifier names for a platform.
type KbdPlatform string

const (
	KbdPlatformDefault KbdPlatform = ""
	KbdPlatformMac     KbdPlatform = "mac"
	KbdPlatformWindows KbdPlatform = "windows"
)

// Kbd renders a key or a key combination in the shape of a keycap, using the
// kbd element with one nested element for each key. Key names are shown as
// written; give Label to have them spoken in the active language.
func Kbd(ctx context.Context, o KbdOpts) h.Node {
	if ds.Dev {
		warn("Kbd", o.Common, o.Label, o.problems())
	}
	id := o.ElementID(ctx, "kb")
	steps := o.Steps
	if len(steps) == 0 {
		keys := splitKeys(o.Keys)
		step := KbdStep{}
		for _, key := range keys {
			if key == "Plus" {
				key = "+"
			}
			if o.Platform == KbdPlatformMac {
				switch key {
				case "Ctrl", "Control":
					key = "⌃"
				case "Alt":
					key = "⌥"
				case "Shift":
					key = "⇧"
				case "Meta", "Cmd", "Command":
					key = "⌘"
				}
			}
			step.Keys = append(step.Keys, key)
		}
		step.Label = o.Label
		steps = []KbdStep{step}
	}
	shown := make([]h.Item, 0, len(o.Keys)*2+len(steps)*2+4)
	shown = append(shown, cKbdGroup.Sheet(), h.ID(id), o.SizeAttr())
	spoken := !o.Label.Zero() || !o.AriaLabel.Zero()
	for _, step := range steps {
		spoken = spoken || !step.Label.Zero()
	}
	var names []string
	for si, step := range steps {
		if si > 0 {
			shown = append(shown, h.Span(cKbdJoin.Sheet(), h.Aria("hidden", "true"), h.T("→")))
		}
		if !step.Label.Zero() {
			names = append(names, step.Label.Resolve(ctx))
		}
		for ki, key := range step.Keys {
			if ki > 0 {
				shown = append(shown, h.Span(cKbdJoin.Sheet(), h.Aria("hidden", "true"), h.T("+")))
			}
			cap := []h.Item{cKbd.Sheet(), h.T(key)}
			if spoken {
				cap = append(cap, h.Aria("hidden", "true"))
			}
			shown = append(shown, h.Kbd(cap...))
		}
	}
	if !o.AriaLabel.Zero() {
		shown = append(shown, h.Aria("label", o.AriaLabel.Resolve(ctx)))
	} else {
		if !o.Label.Zero() {
			names = append([]string{o.Label.Resolve(ctx)}, names...)
		}
		if len(names) > 0 {
			shown = append(shown, h.Span(ds.SrOnly, h.T(strings.Join(names, ", "))))
		}
	}
	shown = append(shown, describedBy(id, o.Common, false))
	if !o.Description.Zero() {
		shown = append(shown, h.Span(ds.SrOnly, h.ID(descID(id)), o.Description.Node(ctx)))
	}
	shown = append(shown, o.Attrs...)
	return o.Themed(h.Kbd(shown...), false)
}

var (
	cKbdGroup = ds.Lazy{Build: func() css.Sheet {
		return csx(ownSize+"display: inline-flex; align-items: center; flex-wrap: wrap; gap: var(--fw-space-2xs); font-family: var(--fw-font-code); font-size: var(--fw-text-sm); color: var(--fw-fg)",
			css.AttrSel(`[data-size="sm"]`, css.Decls("font-size: var(--fw-text-xs)")), css.AttrSel(`[data-size="lg"]`, css.Decls("font-size: var(--fw-text-base)")))
	}}
	cKbd = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-block; min-width: var(--fw-size-keycap); padding: 0 var(--fw-space-xs); font: inherit; line-height: var(--fw-leading-normal); text-align: center; color: var(--fw-fg); background: var(--fw-surface-alt); border: var(--fw-line-default); border-bottom-width: var(--fw-border-width-strong); border-radius: var(--fw-radius-sm)"))
	}}
	cKbdJoin = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("color: var(--fw-muted)")) }}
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
