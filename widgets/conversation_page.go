package widgets

import (
	"github.com/monstercameron/GoWebFrameWerks/css"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
)

// ConversationLayout decides what scrolls in a Conversation.
type ConversationLayout string

const (
	// ConversationPanel scrolls the messages in a box of their own.
	ConversationPanel ConversationLayout = ""
	// ConversationPage lets the page scroll, or the pane that the conversation is
	// in. The conversation fills what it is given, and the composer sticks to the
	// bottom edge: above the safe area, a BottomBar and the on-screen keyboard.
	// Padding that the page puts after the conversation stays under the composer at
	// the end of the page, so set AppShellOpts.MainPadding to PaddingNone.
	ConversationPage ConversationLayout = "page"
)

// conversationCovered is how much of the bottom edge something else covers: a
// BottomBar, or the on-screen keyboard, which hides the bar. The layout sets
// --w-conversation-bar to nothing in a pane, which a bar does not cover.
const conversationCovered = "max(var(--w-conversation-bar, var(--w-bottom-bar-space, var(--fw-inset-bar))), var(--w-conversation-keyboard, 0rem))"

var (
	// conversationDock holds the composer in the page layout. BottomBar already
	// counts the safe area in its height, so only what is left of it is added.
	conversationDock = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: sticky; inset-block-end: " + conversationCovered + "; z-index: var(--fw-z-sticky); min-width: 0; background: var(--fw-bg); border-block-start: var(--fw-line-subtle); padding-block: var(--fw-space-sm) calc(var(--fw-space-sm) + max(0rem, env(safe-area-inset-bottom) - " + conversationCovered + "))"))
	}}
	// conversationFloat keeps "Latest" over the messages, just above the dock, so
	// that the dock does not change its height as the button comes and goes.
	conversationFloat = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("position: absolute; inset-inline: 0; inset-block-end: calc(100% + var(--fw-space-sm)); display: flex; justify-content: center; pointer-events: none"))
	}}
	conversationFloating = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("pointer-events: auto")) }}
	// conversationLine puts the field and its buttons on one line. A button that
	// does not fit goes to the next one.
	conversationLine = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: flex-end; gap: var(--fw-space-xs); min-width: 0"))
	}}
	conversationLineField = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("flex: 1 1 50%; min-width: 0"))
	}}
	// conversationGrow makes the field one line high at rest and lets it grow to
	// the height it has in a panel. Two attributes outrank the kit's own height.
	conversationGrow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("max-height: var(--fw-size-textarea)"), css.AttrSel(`[data-size]`, css.AttrSel(`[data-grow="true"]`, css.Decls("min-height: var(--c-icon)"))))
	}}
)
