package kit

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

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

// Chord parses one shortcut step. A literal plus is written as "+" or
// "Ctrl++". An empty label uses the unmodified key names for speech.
func Chord(keys string, label Text) KbdStep {
	return KbdStep{Keys: splitKeys(keys), Label: label}
}

// Kbd renders a shortcut as one or more chords. Steps takes precedence over
// Keys. AriaLabel names the whole sequence, followed in precedence by Label,
// then each step's label or key names. Keycaps and separators are decorative.
func Kbd(ctx context.Context, o KbdOpts) h.Node {
	if ds.Dev {
		warn("Kbd", o.Common, o.Label, o.problems())
	}
	id := o.ElementID(ctx, "kb")
	steps := o.Steps
	if len(steps) == 0 {
		steps = []KbdStep{Chord(o.Keys, Text{})}
	}
	shown := []h.Item{cKbdGroup.Sheet(), h.ID(id), o.SizeAttr(), h.Attr("dir", "ltr")}
	for i, step := range steps {
		chord := []h.Item{cChord.Sheet(), h.Aria("hidden", "true")}
		if i > 0 {
			chord = append(chord, h.Span(cKbdJoin.Sheet(), h.T("\u2192")))
		}
		for j, key := range step.Keys {
			if j > 0 {
				chord = append(chord, h.Span(cKbdJoin.Sheet(), h.T("+")))
			}
			chord = append(chord, h.Kbd(cKbd.Sheet(), h.T(keycap(key, o.Platform))))
		}
		shown = append(shown, h.Span(chord...))
	}
	name := shortcutName(ctx, o, steps)
	if !o.Description.Zero() || !o.AriaLabel.Zero() {
		// A plain kbd has a generic role and cannot carry an accessible name.
		shown = append(shown, h.Role("group"), name.Attr(ctx, "aria-label"), describedBy(id, o.Common, false))
	} else {
		shown = append(shown, h.Span(ds.SrOnly, h.Attr("dir", "auto"), name.Node(ctx)))
	}
	if !o.Description.Zero() {
		shown = append(shown, h.Span(h.Hidden(true), h.ID(descID(id)), o.Description.Node(ctx)))
	}
	shown = append(shown, o.Attrs...)
	shown = append(shown, o.MotionItems()...)
	return o.Themed(h.Kbd(shown...), false)
}

func shortcutName(ctx context.Context, o KbdOpts, steps []KbdStep) Text {
	if !o.AriaLabel.Zero() {
		return o.AriaLabel
	}
	if !o.Label.Zero() {
		return o.Label
	}
	labels := make([]rx.Getter[string], len(steps))
	for i, step := range steps {
		label := step.Label
		if label.Zero() {
			label = Lit(strings.Join(step.Keys, " + "))
		}
		labels[i] = label.Getter(ctx)
	}
	return Fn(func(t *rx.Track) string {
		var b strings.Builder
		for _, get := range labels {
			if label := get(t); label != "" {
				if b.Len() > 0 {
					b.WriteString(", ")
				}
				b.WriteString(label)
			}
		}
		return b.String()
	})
}

func keycap(key string, platform KbdPlatform) string {
	if key == "Plus" {
		return "+"
	}
	switch platform {
	case KbdPlatformMac:
		switch key {
		case "Ctrl", "Control":
			return "\u2303"
		case "Alt", "Option":
			return "\u2325"
		case "Shift":
			return "\u21e7"
		case "Meta", "Cmd", "Command":
			return "\u2318"
		}
	case KbdPlatformWindows:
		switch key {
		case "Meta", "Cmd", "Command":
			return "Win"
		case "Control":
			return "Ctrl"
		case "Option":
			return "Alt"
		}
	}
	return key
}

var (
	cKbdGroup = ds.Lazy{Build: func() css.Sheet {
		return SizedSheet(css.Decls(ownSize+"display: inline-flex; align-items: center; flex-wrap: wrap; gap: var(--fw-space-2xs); font-family: var(--fw-font-code); font-size: var(--fw-text-sm); color: var(--fw-fg)"),
			css.AttrSel(`[data-size="sm"]`, css.Decls("font-size: var(--fw-text-xs)")), css.AttrSel(`[data-size="lg"]`, css.Decls("font-size: var(--fw-text-base)")))
	}}
	cChord = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-flex; flex-wrap: wrap; align-items: center; max-width: 100%; gap: var(--fw-space-2xs)"))
	}}
	cKbd = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: inline-block; min-width: var(--fw-size-keycap); max-width: 100%; overflow-wrap: anywhere; padding: 0 var(--fw-space-xs); font: inherit; line-height: var(--fw-leading-normal); text-align: center; color: var(--fw-fg); background: var(--fw-surface-alt); border: var(--fw-line-default); border-bottom-width: var(--fw-border-width-strong); border-radius: var(--fw-radius-sm)"))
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
