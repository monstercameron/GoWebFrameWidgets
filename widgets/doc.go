// Package widgets is the library of composite widgets built on the controls
// kit and the framework's headless a11y controllers: dialogs, drawers, menus,
// tabs, toasts, panels, tables, forms and the rest.
//
// Every widget follows the kit's contract. It takes an options struct that
// embeds [kit.Common] (id, size, disabled, colour mode, description,
// accessible name, extra attributes), its zero values are safe, its strings are
// [kit.Text], its colours and measures are design tokens, and it reports what
// the user does through callbacks. [Dialog] and [Drawer] share action layout
// and initial-focus options; block-edge drawers also offer viewport-bounded
// sheet heights.
//
// Use [List] for a small collection, [VirtualList] for a large single-line
// collection and [DataTable] for sortable columns with filters and bulk actions.
//
// [Conversation] scrolls its messages in a box; with [ConversationPage] the page
// scrolls and the composer sticks to the bottom edge, above the on-screen keyboard.
//
// [Form] edits a typed record. [Fields] draws the same fields without a form and
// its buttons, for the lines of a [Repeater] or a calculator.
//
// Merge [Catalog] into the application's i18n bundle to translate the built-in
// strings; without it they read as English.
package widgets
