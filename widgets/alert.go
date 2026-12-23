package widgets

import (
	"context"
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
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

// Announcement controls whether and how an alert is announced to assistive technology.
type Announcement string

// The alert announcement modes.
const (
	AnnouncementAuto      Announcement = ""
	AnnouncementPolite    Announcement = "polite"
	AnnouncementAssertive Announcement = "assertive"
	AnnouncementSilent    Announcement = "silent"
)

// AlertActionPlacement selects where alert actions sit relative to the message.
type AlertActionPlacement string

// The alert action placements.
const (
	AlertActionsBelow    AlertActionPlacement = ""
	AlertActionsTrailing AlertActionPlacement = "trailing"
)

// AlertOpts parameterises Alert.
type AlertOpts struct {
	kit.Common
	Tone            Tone
	Variant         AlertVariant
	Title           kit.Text
	Text            kit.Text
	Icon            string // replaces the tone's glyph with another, drawn as text, such as "✓"; not an IconName
	NoIcon          bool
	Banner          bool // full width, no corners, for the top of a page
	Live            bool // announce it when it appears
	Announce        Announcement
	ActionPlacement AlertActionPlacement
	Actions         []Action
	Dismissible     bool
	Open            *rx.Signal[bool] // nil starts open
	OnDismiss       func()
	OnAction        func(id string)
}

// alertStyle is a row that wraps: with large letters on a phone the text goes
// below the icon and the paddings give way, so that no word has to break.
var alertStyle = ds.Lazy{Build: func() css.Sheet {
	return kit.SizedSheet(css.Decls("display: flex; flex-wrap: wrap; align-items: flex-start; gap: var(--fw-space-xs) var(--fw-space-sm); min-width: 0; overflow-wrap: break-word; padding: var(--fw-space-sm) min(var(--fw-space-md), var(--fw-pad-narrow)); font-size: var(--c-text); color: var(--fw-fg); border: var(--fw-line-clear); border-radius: var(--fw-radius-md)"),
		append(toneRules(),
			css.AttrSel(`[data-variant="soft"]`, css.Decls("background: var(--w-tint)")),
			css.AttrSel(`[data-variant="outline"]`, css.Decls("border-color: var(--w-tone)")),
			css.AttrSel(`[data-variant="accent"]`, css.Decls("background: var(--fw-surface); border-inline-start: var(--fw-border-width-accent) solid var(--w-tone)")),
			css.AttrSel(`[data-banner="true"]`, css.Decls("border-radius: 0")))...)
}}

var alertWords = ds.Lazy{Build: func() css.Sheet {
	return css.Style(words.Sheet(), css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs)"))
}}

// alertActions stand on a line of their own from the edge of the message, or at
// its end while there is room for them.
var alertActions = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex: 1 0 100%; flex-wrap: wrap; gap: var(--fw-space-xs); max-width: 100%"),
		css.AttrSel(`[data-placement="trailing"]`, css.Decls("flex: 0 1 auto; justify-content: flex-end")))
}}

// alertButton has sides that stop growing with the letters, so that a word fits
// between them in a narrow alert.
var alertButton = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.AttrSel(`[data-in="alert"]`, css.Decls("padding-inline: min(var(--c-px), var(--fw-pad-side-max))")))
}}

// Alert is a message that stays in the page: the state of something, with what
// to do about it.
func Alert(ctx context.Context, o AlertOpts) h.Node {
	if ds.Dev {
		p := unknownValue("Variant", o.Variant, AlertSoft, AlertOutline, AlertAccent)
		p = append(p, unknownValue("Announce", o.Announce, AnnouncementAuto, AnnouncementPolite, AnnouncementAssertive, AnnouncementSilent)...)
		p = append(p, unknownValue("ActionPlacement", o.ActionPlacement, AlertActionsBelow, AlertActionsTrailing)...)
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
	body := anim.If(open.Get, noticeMotion(o.Common), func(ctx context.Context) h.Node {
		items := box(ctx, o.Common, id, alertStyle.Sheet())
		items = append(items, o.Tone.attr(), h.Attr("data-variant", variant))
		if o.Banner {
			items = append(items, h.Attr("data-banner", "true"))
		}
		if o.Announce == AnnouncementPolite {
			items = append(items, h.Role("status"))
		} else if o.Announce == AnnouncementAssertive {
			items = append(items, h.Role("alert"))
		} else if o.Announce == AnnouncementSilent {
			items = append(items, h.Aria("live", "off"))
		} else if o.Live {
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
		main := []h.Item{alertWords.Sheet(), text(ctx, o.Title, "strong", ds.Strong), text(ctx, o.Text, "span", bodyStyle.Sheet()), hint(ctx, o.Common, id)}
		items = append(items, h.Div(main...))
		trailing := o.ActionPlacement == AlertActionsTrailing
		buttons := func() {
			list := slices.Clone(o.Actions)
			for i, a := range list {
				list[i].Attrs = append(slices.Clone(a.Attrs), alertButton.Sheet(), h.Attr("data-in", "alert"))
			}
			items = append(items, h.Div(append([]h.Item{alertActions.Sheet(), h.Attr("data-placement", string(o.ActionPlacement))}, actions(ctx, list, o.Common, nil, o.OnAction)...)...))
		}
		if len(o.Actions) > 0 && trailing {
			items = append(items, h.Attr("data-actions", "trailing"))
			buttons()
		}
		if o.Dismissible {
			items = append(items, h.Span(atEnd.Sheet(), kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Label: kit.Msg("wg.dismiss"), Variant: kit.Ghost, IconOnly: true, Icon: "\u00d7", OnClick: func() {
				open.Set(false)
				if o.OnDismiss != nil {
					o.OnDismiss()
				}
			}})))
		}
		if len(o.Actions) > 0 && !trailing {
			buttons()
		}
		return h.Div(items...)
	})
	return o.Themed(h.Div(body), true)
}

// The root already plays an explicit preset via MotionItems. Let Presence
// manage only its exit in that case, so two effects never compete on entry.
func noticeMotion(c kit.Common) anim.Transition {
	tr := c.Transition(ds.FadeTrans)
	if c.Motion.Preset != kit.MotionDefault {
		tr.Enter = nil
	}
	return tr
}
