package ds

import (
	"github.com/monstercameron/GoWebFrameWerks/css"
)

// Globals returns the global CSS of the stock design: the reset, the light
// tokens on :root, one override block per colour mode, and the keyframes. Pass
// it to app.WithGlobalCSS. Config.Globals is the same for a tuned design.
func Globals() []css.GlobalRule { return Config{}.Globals() }

// disclosureRules target the native content box, the only part of details
// that can stay visible during close without overriding the summary's click,
// keyboard and group behavior. A fractional track follows the real body size.
func disclosureRules() []css.GlobalRule {
	const media = "(prefers-reduced-motion: no-preference)"
	const timing = " var(--c-reveal-time) var(--fw-ease)"
	return []css.GlobalRule{
		// A pseudo-element cannot be styled through css.AttrSel, so the quiet marker is global.
		css.Global(css.LayerBase, `details[data-quiet="true"] > summary::marker`, css.Decls("color: var(--fw-blue)")),
		css.GlobalMedia(css.LayerBase, media, "details[data-disclosure]::details-content",
			css.Decls("display: grid; grid-template-rows: 0fr; opacity: 0; transform: var(--c-reveal-from); transform-origin: top center"),
			css.Transition("grid-template-rows"+timing+", opacity"+timing+", transform"+timing+", content-visibility var(--c-reveal-time) allow-discrete")),
		css.GlobalMedia(css.LayerBase, media, "details[data-disclosure][open]::details-content",
			css.Decls("grid-template-rows: 1fr; opacity: 1; transform: none")),
	}
}

// controlRules handle pseudo-elements and child :last-child selectors that
// css.AttrSel cannot express on a single sheet.
func controlRules() []css.GlobalRule {
	return []css.GlobalRule{
		css.Global(css.LayerBase, `[data-seg-group="true"] > button:last-child`, css.Decls("border-inline-end: none")),
		css.Global(css.LayerBase, `input[type="search"][data-trail="clear"]::-webkit-search-cancel-button`, css.Decls("-webkit-appearance: none; appearance: none; display: none")),
		css.Global(css.LayerBase, `input[type="search"][data-trail="clear"]::-webkit-search-decoration`, css.Decls("-webkit-appearance: none; appearance: none; display: none")),
	}
}

// stackRules let a narrow Stack row fill the width. A kit control sets its own
// width on its one class (ownSize), and css.AttrSel cannot express a child
// combinator, so the rule is global. Two attribute tests make it outrank that
// width whatever the order of the sheets.
func stackRules() []css.GlobalRule {
	return []css.GlobalRule{
		css.GlobalMedia(css.LayerBase, BelowMD, `[data-row="true"][data-fill-narrow="true"] > *`, css.Decls("inline-size: 100%")),
	}
}

// bottomBarRules publish the height of a BottomBar on the document root while
// one is on the page. The rule sits in the phone width only, where the bar shows.
// Fixed things and the end of the page read the property and fall back to 0
// when it is unset.
func bottomBarRules() []css.GlobalRule {
	return []css.GlobalRule{
		css.GlobalMedia(css.LayerBase, BelowMD, ":root:has([data-bottom-bar])", css.Decls("--w-bottom-bar-space: calc(var(--fw-size-bottom-bar) + env(safe-area-inset-bottom))")),
	}
}

// selectionBarRules serve a fixed widgets.SelectionBar in the phone width. It sits
// on the space of a BottomBar, which already holds the safe area, so over one it
// takes none of its own: the rule publishes that as --w-selection-safe. While the
// bar is open the page ends above it, by the height the bar publishes as
// --w-selection-bar-space.
func selectionBarRules() []css.GlobalRule {
	return []css.GlobalRule{
		css.GlobalMedia(css.LayerBase, BelowMD, ":root:has([data-bottom-bar])", css.Decls("--w-selection-safe: var(--fw-inset-bar)")),
		css.GlobalMedia(css.LayerBase, BelowMD, `:root:has([data-selection-bar][data-fixed="true"][data-open="true"]) body`, css.Decls("padding-block-end: var(--w-selection-bar-space, var(--fw-inset-bar))")),
	}
}

// navBarRules let the page scroll what takes the focus, or what a link leads to,
// clear of a sticky widgets.NavBar. The bar publishes its height as
// --w-navbar-height; until then the height it is designed for stands in. What
// keeps a distance of its own from a bar reads --w-bar-margin, which is nothing
// here, as the room must not count twice.
func navBarRules() []css.GlobalRule {
	const bar = ":root:has([data-navbar-sticky])"
	return []css.GlobalRule{
		css.Global(css.LayerBase, bar, css.Decls("--w-bar-margin: 0rem; scroll-padding-top: calc(var(--w-navbar-height, var(--fw-size-bar)) + var(--fw-space-sm))")),
		css.GlobalMedia(css.LayerBase, "(width < "+Value("--fw-bp-split")+")", bar, css.Decls("scroll-padding-top: calc(var(--w-navbar-height, var(--fw-size-bar-wrapped)) + var(--fw-space-sm))")),
	}
}

// directionRules give a style the reading direction as a factor, for a turn that
// has to be mirrored: 1 from left to right, -1 from right to left.
func directionRules() []css.GlobalRule {
	return []css.GlobalRule{
		css.Global(css.LayerBase, `[dir="rtl"]`, css.Decls("--w-dir: -1")),
		css.Global(css.LayerBase, `[dir="ltr"]`, css.Decls("--w-dir: 1")),
	}
}

// recordListRules draw the rule between two rows of a widgets.RecordList. It
// belongs to the later row, so the last one has none under it.
func recordListRules() []css.GlobalRule {
	return []css.GlobalRule{
		css.Global(css.LayerBase, "[data-record-list] > li + li", css.Decls("border-block-start: var(--fw-line-subtle)")),
	}
}

// conversationRules keep what takes the focus in the messages of a
// widgets.Conversation in the page layout clear of the composer that sticks to the
// bottom edge. The margin belongs to whatever a host renders in a message, so it
// is on every descendant.
func conversationRules() []css.GlobalRule {
	return []css.GlobalRule{
		css.Global(css.LayerBase, `[data-conversation="page"][role="log"] *`, css.Decls("scroll-margin-bottom: calc(var(--w-conversation-dock, 0rem) + max(var(--w-conversation-bar, var(--w-bottom-bar-space, var(--fw-inset-bar))), var(--w-conversation-keyboard, 0rem)) + var(--fw-space-sm))")),
	}
}

// formRules keep the field that takes the focus in a widgets.Form with
// StickyActions, and the caret in it, clear of the row of buttons that sticks to
// the bottom edge and of a BottomBar. The room belongs to what scrolls: the page,
// or a drawer or pane that the form marks. A landscape phone does not pin the row,
// so only the bar counts there. The row itself lies in that room, so its buttons
// are measured as if they were above it: else focusing one scrolls the page.
func formRules() []css.GlobalRule {
	const scrollers = `:root:has([data-form-sticky]), [data-form-scroller]:has([data-form-sticky])`
	const covered = "var(--w-form-bar, var(--w-bottom-bar-space, var(--fw-inset-bar))) + var(--fw-space-sm)"
	const room = "(var(--w-form-dock, 0rem) + " + covered + ")"
	const buttons = `[data-form-actions] :is(button, a)`
	return []css.GlobalRule{
		css.Global(css.LayerBase, scrollers, css.Decls("scroll-padding-bottom: calc"+room)),
		css.Global(css.LayerBase, buttons, css.Decls("scroll-margin-block: calc"+room+" calc(-1 * "+room+")")),
		css.GlobalMedia(css.LayerBase, Short, scrollers, css.Decls("scroll-padding-bottom: calc("+covered+")")),
		css.GlobalMedia(css.LayerBase, Short, buttons, css.Decls("scroll-margin-block: 0")),
	}
}

// recordRowLinkRules stretch the target of a RecordRow's title over the row's
// text, which is its containing block, so it covers the text's height and stops
// short of the row's other controls.
func recordRowLinkRules() []css.GlobalRule {
	return []css.GlobalRule{
		css.Global(css.LayerBase, "[data-row-link]::after", css.Decls("content: ''; position: absolute; inset: 0")),
	}
}

// spotlightRings draw the ring of a widgets.Spotlight. The outline sits outside
// the control, so it moves nothing. The rule names the target attribute as well
// as the ring, which makes it outrank a control's own outline.
func spotlightRings() []css.GlobalRule {
	return []css.GlobalRule{
		css.Global(css.LayerBaseState, `[data-spot-target][data-spot-ring="on"]`, css.Decls("outline: var(--fw-focus-width) solid var(--fw-focus); outline-offset: var(--fw-focus-offset)")),
	}
}

// lamp is the flash of a StatGrid lamp: lit and enlarged, then settling dark.
func lamp(name string) css.GlobalRule {
	return css.Keyframes(name,
		css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Opacity(1), css.Transform("scale(var(--fw-scale-lamp))")}},
		css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Opacity(Number("--fw-opacity-lamp")), css.Transform("scale(1)")}})
}

// keyframes returns the animations the --fw-anim-* tokens name.
func keyframes() []css.GlobalRule {
	return []css.GlobalRule{
		css.Keyframes("fw-spin",
			css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Transform("rotate(0deg)")}},
			css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Transform("rotate(360deg)")}}),
		css.Keyframes("fw-pop",
			css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Opacity(0), css.Transform("scale(var(--fw-scale-from))")}},
			css.KeyframeStop{Offset: "60%", Rules: []css.Rule{css.Opacity(1), css.Transform("scale(var(--fw-scale-pop))")}},
			css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Opacity(1), css.Transform("scale(1)")}}),
		css.Keyframes("fw-rise",
			css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Opacity(0), css.Transform("translateY(var(--fw-motion-rise))")}},
			css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Opacity(1), css.Transform("translateY(0)")}}),
		css.Keyframes("fw-fade",
			css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Opacity(0)}},
			css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Opacity(1)}}),
		// The element says where it starts, as a clip-path. It ends uncovered, with
		// room for what it draws outside its box.
		css.Keyframes("fw-draw",
			css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Decls("clip-path: var(--ch-from)")}},
			css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Decls("clip-path: inset(-100vmax)")}}),
		css.Keyframes("fw-pulse",
			css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Opacity(1)}},
			css.KeyframeStop{Offset: "50%", Rules: []css.Rule{css.Opacity(Number("--fw-opacity-pulse"))}},
			css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Opacity(1)}}),
		// Two identical keyframes: alternating the name replays the lamp on
		// every change without remounting the element.
		lamp("fw-lamp-a"), lamp("fw-lamp-b"),
		css.Keyframes("fw-dot",
			css.KeyframeStop{Offset: "0%", Rules: []css.Rule{css.Opacity(Number("--fw-opacity-dot")), css.Transform("scale(var(--fw-scale-dot))")}},
			css.KeyframeStop{Offset: "40%", Rules: []css.Rule{css.Opacity(1), css.Transform("scale(1)")}},
			css.KeyframeStop{Offset: "100%", Rules: []css.Rule{css.Opacity(Number("--fw-opacity-dot")), css.Transform("scale(var(--fw-scale-dot))")}}),
	}
}

// FocusRing is the visible keyboard focus indicator, built from focus tokens.
var FocusRing = css.FocusVisible(
	css.Outline("var(--fw-focus-width) solid var(--fw-focus)"),
	css.Decls("outline-offset: var(--fw-focus-offset)"))
