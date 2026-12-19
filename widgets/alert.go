package widgets

import (
	"context"
	"github.com/monstercameron/GoWebFrameWerks/css"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// AlertVariant is how strongly an alert is drawn.
type AlertVariant string

// The alert variants.
const (
	AlertSoft    AlertVariant = ""        // tinted
	AlertOutline AlertVariant = "outline" // bordered
	AlertAccent  AlertVariant = "accent"  // a heavy edge in the tone's colour
)

// AlertOpts parameterises Alert.
type AlertOpts struct {
	kit.Common
	Tone        Tone
	Variant     AlertVariant
	Title       kit.Text
	Text        kit.Text
	Icon        string // replaces the tone's glyph
	NoIcon      bool
	Banner      bool // full width, no corners, for the top of a page
	Live        bool // announce it when it appears
	Actions     []Action
	Dismissible bool
	Open        *rx.Signal[bool] // nil starts open
	OnDismiss   func()
	OnAction    func(id string)
}

var alertStyle = ds.Lazy{Build: func() css.Sheet {
	return sized("display: flex; align-items: flex-start; gap: var(--fw-space-sm); min-width: 0; overflow-wrap: break-word; padding: var(--fw-space-sm) var(--fw-space-md); font-size: var(--c-text); color: var(--fw-fg); border: var(--fw-line-clear); border-radius: var(--fw-radius-md)",
		append(toneRules(),
			ds.Attr(`[data-variant="soft"]`, "background: var(--w-tint)"),
			ds.Attr(`[data-variant="outline"]`, "border-color: var(--w-tone)"),
			ds.Attr(`[data-variant="accent"]`, "background: var(--fw-surface); border-inline-start: var(--fw-border-width-accent) solid var(--w-tone)"),
			ds.Attr(`[data-banner="true"]`, "border-radius: 0"))...)
}}

// Alert is a message that stays in the page: the state of something, with what
// to do about it.
func Alert(ctx context.Context, o AlertOpts) h.Node {
	if ds.Dev {
		p := unknownValue("Variant", o.Variant, AlertSoft, AlertOutline, AlertAccent)
		if o.Title.Zero() && o.Text.Zero() {
			p = append(p, "has neither Title nor Text")
		}
		warn("Alert", o.Common, p)
	}
	id := o.ElementID(ctx, "alert")
	open := signal(o.Open, true)
	variant := string(o.Variant)
	if variant == "" {
		variant = "soft"
	}
	body := anim.If(open.Get, anim.Fade(anim.WithDuration(ds.Duration("--fw-duration-base"))), func(ctx context.Context) h.Node {
		items := box(ctx, o.Common, id, alertStyle.Sheet())
		items = append(items, o.Tone.attr(), h.Attr("data-variant", variant))
		if o.Banner {
			items = append(items, h.Attr("data-banner", "true"))
		}
		if o.Live {
			role := "status"
			if o.Tone == ToneDanger {
				role = "alert"
			}
			items = append(items, h.Role(role))
		}
		if !o.NoIcon {
			icon := o.Icon
			if icon == "" {
				icon = o.Tone.glyph()
			}
			items = append(items, glyph(icon, toneMark.Sheet()))
		}
		main := []h.Item{colTight.Sheet(), grow.Sheet(), text(ctx, o.Title, "strong", ds.Strong), text(ctx, o.Text, "span", bodyStyle.Sheet()), hint(ctx, o.Common, id)}
		if len(o.Actions) > 0 {
			main = append(main, h.Div(append([]h.Item{rowWrap.Sheet()}, actions(ctx, o.Actions, o.Common, nil, o.OnAction)...)...))
		}
		items = append(items, h.Div(main...))
		if o.Dismissible {
			items = append(items, kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Label: kit.Msg("wg.dismiss"), Variant: kit.Ghost, IconOnly: true, Icon: "\u00d7", OnClick: func() {
				open.Set(false)
				if o.OnDismiss != nil {
					o.OnDismiss()
				}
			}}))
		}
		return h.Div(items...)
	})
	return o.Themed(h.Div(body), true)
}
