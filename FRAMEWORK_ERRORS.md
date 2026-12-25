# Framework error log

Every place where GoWebFrameWerks could not do what was needed, so the project
works around it. Use the framework's API first. Add an entry here before writing
a workaround, and delete the entry along with the workaround.

A test (`framework_errors_test.go`) fails when a file uses `syscall/js`,
`Event.Raw`, `ElRef.JS`, `h.RawHTML` or `css.RawDecl` and no entry names it. It
cannot see workarounds written in plain Go, so those rely on review.

Entries FW-001 to FW-013 were found on GoWebFrameWerks v1.6.8, FW-014 to FW-017
on v1.6.26, FW-018 to FW-023 on v1.6.28 and FW-024 on v1.6.29.
FW-033 and FW-034 describe gaps in v1.10.0.
Recheck them on every upgrade. Two problems found while building the charts and
the new controls were fixed in the framework instead of worked around: keyed
rows whose keys need URL escaping crashed the server render (v1.6.28), and the
server formatted numbers differently from the browser (v1.6.29).
Numbers are never reused: FW-011 (fixed in v1.6.26) and FW-016 (fixed in
v1.6.27) are gone with their workarounds. FW-021 was retired after verifying
that nested `css.AttrSel` rules already match both attributes on one element.

Rechecked on v1.7.0. Retired FW-003 (equivalent numeric edits), FW-007
(clipboard writes in the user gesture), FW-010 (context menu clicks) and
FW-018 (semantic HTML builders). NumberField still keeps editable text so
forms can distinguish blank and incomplete input from zero.

FW-008 was retired after verifying that v1.11.0 accepts both `field-sizing`
and `-webkit-touch-callout` in `css.Decls`.

FW-019 was retired after finding `device.BindFiles`. Both file controls use a
native file input. Its change binding exposes the actual selection, including
files dropped on that input. [#61](https://github.com/monstercameron/GoWebFrameWerks/issues/61)
still applies to arbitrary drop targets.

## FW-001: an event does not say whether a disclosure opened

- **Where:** `kit/toggle_wasm.go`
- **Missing:** `h.Event` has no accessor for a `toggle` event's new state, and
  `h.ElRef` cannot read the `open` property.
- **Workaround:** read `open` from the event target through `Event.Raw()`.
- **Fixed by:** something like `Event.Open()` or `Event.NewState()`.

## FW-002: no way to find repeated ids

- **Where:** `ds/warn_browser.go` (development builds only)
- **Missing:** no development diagnostic for repeated `id` attributes, and no
  way to list the ids in the document.
- **Workaround:** `querySelectorAll("[id]")` through `syscall/js`.
- **Fixed by:** a duplicate-id warning in the framework's development build.

## FW-004: accessible widgets copy their labels once

- **Affected code** includes `kit/combo.go`, `widgets/common.go`,
  `widgets/tree.go`, `widgets/toast.go` and `widgets/command.go`.
- **Missing:** `a11y.Combobox`, `TreeView`, `Stepper`, `ProgressBar` and
  `ToastManager` take labels as plain strings, so they cannot follow a change of
  language.
- **Workaround** — rebuild the option models for searchable controls and menus
  on a language change. The command palette is built each time it opens. Tabs,
  trees and steppers keep their models and bind the visible labels. Tree search
  resolves mounted labels on each keypress. Toast cards retain the original
  reactive text while the manager announces a snapshot when pushed.
- **Fixed by:** label getters on those options.

## FW-005: no throttle that drops the later event

- **Where:** `kit/button.go` (`Debounce`)
- **Missing:** `h.Debounce` waits for a pause and `h.Throttle` also delivers a
  trailing event. A button guarding against double submit must act on the first
  click and drop the rest.
- **Workaround:** compare click times in the handler.
- **Fixed by:** a leading-only throttle option.

## FW-006: no long-press event

- **Where:** `kit/button.go` (`LongPress`)
- **Missing:** the framework has no long-press event.
- **Workaround:** `rx.After` started on pointer down and cancelled on pointer up,
  leave or cancel.
- **Fixed by:** a long-press event helper.

## FW-009: a popup cannot leave a transformed ancestor or stacking context

- **Where:** `kit/select.go`
- **Missing:** `a11y.PositionOverlay` places the popup with `position: fixed`
  from viewport rectangles, which is wrong under an ancestor with a transform,
  and there is no API for the browser's top layer.
- **Workaround:** the kit's entrance animations fill `backwards`, so none leaves
  a transform behind. A searchable select under a lasting transform, or under a
  sticky bar that overlaps it, is still misplaced or covered.
  In `widgets/overlay.go`, menus bind the X and Y coordinates returned by
  `PositionOverlay` directly to fixed offsets. This avoids creating a new
  transformed containing block for nested submenus. See [framework #56](https://github.com/monstercameron/GoWebFrameWerks/issues/56).
- **Fixed by:** a popover or top-layer item, or positioning that accounts for
  the containing block.

## FW-013: a static export does not route at a sub-path

- **Where:** `scripts/pages.sh`
- **Problem:** `fw export` writes a `404.html` that redirects to `/`, so on a
  GitHub Pages project site, served under `/<repo>/`, a deep link lands on the
  owner's root page. Since v1.6.12 the asset URLs are relative, and since v1.6.13
  `router.Link` writes `#/path` in hash mode, so those two parts are fixed.
- **Workaround:** the script writes its own `404.html`, which keeps the
  sub-path and moves the route into the fragment.
- **Fixed by:** a base-path option for `fw export`.

## FW-014: the framework ships no static files but its own

- **Where:** `assets.go`, `cmd/server/main.go`, `scripts/pages.sh`
- **Problem:** `fw dev` serves the `public/` folder, but `fw build`,
  `fw export` and `app.Handler` ignore it. `app.WithAssets` serves only
  `/_fw/assets/*`. A stylesheet or a font that works in development is missing
  in the build and on Pages.
- **Workaround:** `assets.Public` embeds `public/`. The server serves
  `/base.css` and `/fonts/` from it, and the Pages script copies it into the
  export.
- **Fixed by:** the build, the export and the handler serving `publicDir`.

## FW-015: nothing can set an attribute on `<html>` or `<body>`

- **Where:** `ui/app.go`, `widgets/mode.go`, `ds/config.go`
- **Problem:** `head` and `app` have no API for attributes on the document
  element, and `app.WithDocument` affects the server render only. The colour
  mode cannot go on `<html>`, where the browser reads `color-scheme` for the
  page background, the scrollbars and overscroll.
- **Workaround:** the root `div` that `ModeToggle.Root` renders carries
  `data-theme` and sets `color-scheme` from the `--fw-color-scheme` token.
  `ds.Globals` sets the canvas on `:root` with `:has([data-theme=...])`, one rule
  per mode, so the document element takes the colours of the page inside it.
- **Fixed by:** a reactive document-attribute API, such as
  `head.BindHTMLAttr(name, getter)`.

## FW-017: `fw dev` cannot be reached from another device

- **Where:** development only.
- **Problem:** the dev server rejects any request whose `Host` is not loopback,
  and `FW_DEV_ADDR` changes only the address it listens on. That protects its
  MCP endpoint and dev token, but a phone on the same network cannot open the
  page.
- **Workaround:** for phones and other devices, build with `fw build` and run
  the app's own server on all interfaces:
  `ADDR=0.0.0.0:8090 go run ./cmd/server`. It has no MCP endpoint and no dev
  token. The firewall may ask to allow it.
- **Fixed by:** a LAN option for `fw dev` that serves the page without the MCP
  endpoint.

## FW-020 (resolved) Range styling and pointer capture

GoWebFrameWerks v1.10.0 exposes range thumb and track selectors and
`ElRef.SetPointerCapture`. Split panes, table columns, sortable handles and
the signature pad use capture so a drag can continue outside its origin.

## FW-022: a media rule takes only a query string

- **Where:** `widgets/` responsive rules
- **Problem:** `css.Media` takes a raw query, and the design system's
  breakpoint helper (`ds.beside`) stays unexported because a query built from a
  token has to be concatenated: `"(width < " + ds.Value(token) + ")"`.
- **Workaround:** build the query string from the token value.
- **Fixed by:** typed width conditions, such as `css.MaxWidth(value)`.

## FW-023 (resolved) Keyboard shortcuts in editable controls

The search shortcut uses `h.SkipEditable()` in GoWebFrameWerks v1.10.0.

## FW-024 (resolved) Menu radio roles

GoWebFrameWerks v1.10.0 supplies `a11y.MenuItem.Radio` and `MenuOptions.TriggerID`.
Menus and menu bars now use these options directly.

## FW-025 (resolved) Keyed row snapshots

In GoWebFrameWerks v1.11.0, `virtual.List` reads only the requested window
with `RowsRangeSnapshot` ([#68](https://github.com/monstercameron/GoWebFrameWerks/issues/68)).
The Widgets implementation uses `virtual.ComputeRange` and `h.ForSlice`
to render the visible keys plus overscan.

## FW-026 (resolved) External pointer tests

GoWebFrameWerks v1.10.0 exposes `testkit.EventData` and `DispatchEventData`
for nonzero pointer coordinates and keyboard modifiers.

In v1.11.0 an equality function can read its own signal
([#66](https://github.com/monstercameron/GoWebFrameWerks/issues/66)).
The native-only navigation test is excluded from Wasm builds
([#67](https://github.com/monstercameron/GoWebFrameWerks/issues/67)).

## FW-027 (resolved) Production size reporting

In v1.11.0, `fw size` reports the untagged and production dependency
graphs separately ([#72](https://github.com/monstercameron/GoWebFrameWerks/issues/72)).

## FW-028 (resolved) Native file selection

GoWebFrameWerks v1.11.0 provides `testkit.TestEl.SelectFiles`
([#73](https://github.com/monstercameron/GoWebFrameWerks/issues/73)).
Pass files created with `device.NewMemoryFile` to select them or call
`SelectFiles()` to clear the selection. Disabled inputs ignore the operation.

## FW-029 (resolved) Direct month navigation

GoWebFrameWerks v1.11.0 provides `a11y.DatePicker.SetViewMonth`
([#78](https://github.com/monstercameron/GoWebFrameWerks/issues/78)).
Calendar and DateRange use it to show a distant month in one operation
without changing the selected date.

## FW-030 (resolved) Text selection and caret positioning

GoWebFrameWerks v1.10.0 supplies `ElRef.Selection` and `SetSelection`.
The expression editor and masked input use these APIs with UTF-16 offsets.

## FW-031 (resolved) Corrected numeric input keeps an earlier parse error

[Framework issue #82](https://github.com/monstercameron/GoWebFrameWerks/issues/82)

GoWebFrameWerks v1.11.0 clears a parse error when the user corrects an
untouched numeric field. `widgets.BindTypedField` delegates edits directly
to the framework adapter. The regression test covers restoring the original
value and entering a different value before blur.

## FW-032 — Native form ownership on reset

`kit/toggle_wasm.go` compares a reset event's target with the native input's
`form` property using `Event.Raw()` and `ElRef.JS()`. This covers both a
surrounding form and an explicit form ID. The framework does not expose a
typed form owner or a way to match it to a document reset event.

## FW-033: Context menu trigger IDs

[Framework issue #99](https://github.com/monstercameron/GoWebFrameWerks/issues/99)

In v1.10.0, `a11y.MenuOptions` accepts a custom trigger ID but
`a11y.ContextMenuOptions` still generates its own. In `widgets/menu.go` the
context menu applies the caller's ID to the trigger and sets the popup's
`aria-labelledby` to the same ID. Remove both overrides when the framework
can carry that ID through the context menu options.

## FW-034: Follow a transcript without scrolling the page

[Framework issue #100](https://github.com/monstercameron/GoWebFrameWerks/issues/100)

`ElRef.ScrollIntoView` may move every scrolling ancestor. The transcript
uses `ElRef.JS()` in `widgets/conversation_scroll_wasm.go` to read the
container heights and set only its own `scrollTop`. This keeps a reader's
position while earlier turns are in view. Native rendering has no viewport.

## FW-035 — Stable bar container IDs

[Framework issue #113](https://github.com/monstercameron/GoWebFrameWerks/issues/113)

`Menubar.Bar()` and `Toolbar.Toolbar()` always emit a generated ID.
Adding the widget ID on that element produces conflicting attributes.
The widgets set the container role, ID, name and toolbar orientation
directly and keep the framework item bindings. Revisit this when the
headless options accept an explicit root ID.

## FW-036 — Disabled menubar triggers

[Framework issue #114](https://github.com/monstercameron/GoWebFrameWerks/issues/114)

The framework treats all non-nil menu pointers as available. With a
disabled middle trigger, ArrowRight can leave every enabled trigger at
`tabindex="-1"`. The widget skips locked menus when moving focus or
opening a sibling. It updates the framework active index when a trigger
becomes unavailable. Remove the navigation workaround when the framework
supports reactive disabled states for individual menus.

## FW-037 Independent entrance and exit timing

[Framework issue #115](https://github.com/monstercameron/GoWebFrameWerks/issues/115)

Werks combines the timings passed to `anim.IfInOut`. A panel cannot have
a quick ease-in exit and a longer ease-out entrance. Use a shared duration
for both phases until the framework supports independent timing.

## FW-038 Static keyed lists

[Framework issue #116](https://github.com/monstercameron/GoWebFrameWerks/issues/116)

`anim.ForFLIP` replaces zero duration with 250 ms. For `MotionNone`,
`motionRows` uses `h.For` to avoid measuring and animating the rows.

## FW-039 Replay on an existing element

[Framework issue #117](https://github.com/monstercameron/GoWebFrameWerks/issues/117)

Presence reacts to visibility. Replaying an effect with a new key would
rebuild the control. `kit.Common.MotionItems` binds an owner-scoped mount
hook to the existing element, runs Werks keyframes through `graphics.Animate`
and cancels on replay, reduced motion or unmount.

## FW-040 Popup placement during scale and slide

[Framework issue #118](https://github.com/monstercameron/GoWebFrameWerks/issues/118)

`PositionedOverlay.Style` places the popup with a transform that Presence
overwrites and retains after entry. Use the framework's reactive X and Y
coordinates with fixed insets. Measure again on
`PhaseEntered`. A retained transform on a scrolling menu can clip a nested
popup even when the computed transform is none. Menu movement uses a
backwards-filled entrance and a fade on exit.

## FW-041 Reduced motion during an active transition

[Framework issue #119](https://github.com/monstercameron/GoWebFrameWerks/issues/119)

Werks checks the preference before starting the next presence transition.
An existing transition may run to completion when reduced motion is turned
on. The shared replay hook and menu entrance cancel their own handles on
a live preference change. Applications that require no presence movement
can configure `kit.MotionNone` before mounting.

## FW-042 Reactive link destination

`router.Link` fixes its href when it is built, and its click handler navigates
to that captured value, so a destination that follows state cannot be bound to
it. `kit.Button` and `kit.Link` with `HrefFn` build the anchor themselves in
`boundHref` (`kit/link.go`): `h.BindAttr` sets the href, `router.Active` sets
`aria-current`, and a plain click on an app path calls `router.From(ctx).Navigate`.
Not verified in hash mode: the framework's hash-mode rewrite is not public, so
the href of an app path stays `/path` there, and the click relies on `Navigate`
taking app paths in both modes.

## FW-043 Focus an element by ID

`a11y.MoveFocusOnRoute` focuses a selector, but it also announces the document
title, which a skip link must not do. The public API has no call that focuses an
element by ID alone. `widgets.SkipLink` calls `document.getElementById(id).focus()`
through `syscall/js` in `widgets/skiplink_wasm.go`. Use the framework's focus call
once there is one without the announcement.

## FW-044 Scroll position of in-page sections

`web/observers` has an intersection observer, a resize observer and a media
query, but no scroll observer, and `ElRef` cannot be bound to a section that the
NavBar does not render. A NavBar with `ScrollSpy` needs each section's top edge
in viewport pixels, so `widgets/scrollspy_wasm.go` reads them with
`getElementById` and `getBoundingClientRect` through `syscall/js`, and listens
for `scroll` and `resize` with one passive window listener that runs once per
animation frame. The listener is removed when the NavBar's context ends, and it
is not attached while no fragment link is on the current path. Use a framework
scroll observer and a section lookup by ID once they exist.

## FW-045 Undoable insertion at the caret

`h.ElRef.Selection` and `SetSelection` are public and cover the caret.
`h.ElRef.ReplaceSelection` edits through `setRangeText`, which browsers do not
record on the undo stack, so Ctrl+Z cannot undo a toolbar insert. The public
API has no call that inserts text as a user edit would. `kit.TextSelection`
does it in `kit/textselection_wasm.go`: it selects the range with
`setSelectionRange` on `ElRef.JS()` and calls `document.execCommand("insertText")`.
`execCommand` is deprecated but works in Chromium, Firefox and Safari. When it
returns false the field's value is set directly instead, and the caret is
restored after the commit. Use a framework call that inserts text on the undo
stack once there is one.

## FW-046 Observer support check

`observers.ObserveIntersection` returns a getter that stays at its zero value
when the browser has no IntersectionObserver, so a caller cannot tell "not seen
yet" from "unsupported". `kit/motion_wasm.go` reads `window.IntersectionObserver`
through `syscall/js`, so that `Motion.Trigger` never holds content back where the
observer does not exist. Use a framework call that reports observer support once
there is one.

## FW-047 Eager image loading without priority hints

`h.Image` loads every image lazily unless `h.ImagePriority()` is set, and that
option also sets `fetchpriority="high"` and `decoding="sync"`. The lightbox
preloads pictures that are hidden in the page, and a hidden lazy image never
fetches, so it needs `loading="eager"` alone. `widgets/lightbox_view.go` uses
`ImagePriority` for every picture the viewer draws, which asks for more than it
needs on the neighbours. Use a `loading` option on `h.Image` once there is one.

## FW-048 No iframe builder, and no way to add a frame-src directive

`widgets.Embed` plays YouTube and Vimeo in an iframe, and the framework has no
way to write one. `h.Elem` refuses `iframe` (it panics in dev and drops the node
in production), and `sanitize.HTML` drops it. The embed's iframe is therefore
built as a string and passed through `sanitize.TrustedHTML` to `h.RawHTML` in
`widgets/embed.go` (`embedFrame`). The string is assembled from parts that are
checked or escaped: the ID matches the provider's character check, the start is
an integer and the title is HTML-escaped. `widgets/media_test.go` tests hostile
titles and IDs. Use an iframe builder once the framework has one.

The default Content-Security-Policy that `a.Handler` sends has
`default-src 'self'`, which also governs frames, so the provider's player is
blocked until the app allows it. The framework has no public option to add a
directive; `WithTrustedTypes` appends its own to the header internally. The
application has to wrap the handler and append
`frame-src https://www.youtube-nocookie.com https://player.vimeo.com` to the
`Content-Security-Policy` header in its `WriteHeader`. `docs/components.md`
shows the wrapper. Remove the workaround when the framework can set a directive.

## FW-049 A portal in the first client render misses its target

`h.Portal` looks its target up in the document when it mounts. In an app that
renders only in the browser, the first render is built outside the document, so
a target in that same render is not found and the overlay goes to the end of the
body. There it misses the tokens of an element with `ds.Bind`. A server-rendered
page is not affected. `docs/components.md` shows the workaround: put the target
in the wrapper and mount the page once the wrapper has mounted. Remove it when
portals look the target up after the render is in the document.

## FW-050 Document order of mounted elements

`widgets.Spotlight` keeps the `h.ElRef` of every control that carries its target,
and Point uses the first of them in the document. The framework gives an
`ElRef` no way to compare its position with another's, and no lookup of
elements by attribute, so `widgets/spotlight_wasm.go` calls
`compareDocumentPosition` through `ElRef.JS()` and `syscall/js`. Off the browser
`widgets/spotlight_native.go` returns the first reference. Use a framework
document-order comparison, or a lookup by attribute, once one exists.

## FW-051 Focus that does not scroll, and no scroll setter

`h.ElRef.Focus` moves focus, and the browser scrolls the element into view at
once. It has no option for `preventScroll`, so a smooth scroll to an element
would be cut short by the focus that follows it. `widgets/backtotop_wasm.go`
(`scrollToMark`) scrolls the mark with `scrollIntoView` and then focuses it with
`focus({preventScroll: true})`. `widgets/sectionnav_wasm.go` (`followSection`)
does the same for a section, after it sets the fragment with `location.hash`.
`widgets/conversation_scroll_wasm.go` (`passFocus`) moves the focus of a button that
leaves a `Conversation` without moving the page.
`AccordionRef.Reveal` uses `scrollToMark` too.
All call the element through `ElRef.JS()` and `syscall/js`. The scroller that
an index or button names by ID is found with `document.getElementById` in
`widgets/scroller_wasm.go` (`scrollerRoot`), because the framework has no lookup
of an element by ID. `widgets/lostfocus_wasm.go` (`focusInPlace`) focuses without
scrolling when a `NavRail` with `GroupsFn` gives the focus back to an item that
the browser took it from, so the rail stays where the reader left it.

`widgets/sectionnav_wasm.go` (`keepLinkInRow`) also needs to set the scroll
position of the index row, which `h.ElRef` cannot do, so it writes `scrollLeft`
through `syscall/js`. It moves the row by the distance the link is outside it,
which is the same in both text directions.

Use an `ElRef` focus option that takes `preventScroll`, and an `ElRef` scroll
setter, once the framework has them.

## FW-052 Two overlay position updates in a row misplace the popup

`PositionedOverlay.Update` measures the popup and takes away the offsets it last
set, to find the containing block. The offsets are bound to the page and written
a moment later, so a second `Update` before that measures the popup at its old
place and moves it by the difference. Under reduced motion a popup is mounted
and settled at once, which makes two updates, and in Arabic the popover opened
off the left edge. `widgets/overlay_wasm.go` writes the offsets to the element
through `ElRef.JS()` before each `Update`. Remove it when `Update` measures what
it has applied.

## FW-053 The focus trap makes the backdrop and the next dialog inert

`a11y.FocusTrap` marks every sibling of the dialog and of its ancestors inert when
it opens. The holder of a closed dialog in the same portal is one of them, and
when that dialog opens on top it stays inert, so "Leave without saving?" over a
drawer took neither keys nor presses. The trap leaves an element with
`data-fw-a11y-live` alone, so `reachable` in `widgets/dialog.go` puts that
attribute on the holder of a `Dialog`, `Drawer`, `Lightbox` or `CommandPalette`
while it is closed.

The backdrop is a sibling of the dialog too, so a press on it never arrived and
`CloseOnOutside` did nothing in a browser. `pressable` in the same file puts the
attribute on the backdrop. A `Toaster` is a sibling as well, and is drawn above the
dialog with buttons that did nothing, so its region has the attribute too. Remove them when the trap spares its own backdrop and
clears `inert` from its own ancestors.

## FW-054 Two dialogs that close together lose the focus

`a11y.FocusTrap` returns the focus as it is released. When an action closes a
dialog and the drawer under it, the drawer's trap focuses its opener while the
page is still inert for the dialog on top, so the focus goes nowhere. The
framework has no element that holds the focus to read, so
`widgets/lostfocus_wasm.go` keeps `document.activeElement` from the opening and
focuses it after the commit, only when the focus was lost. Off the browser
`takeBack` in `widgets/lostfocus_native.go` does nothing. Remove it when the trap waits for the
traps above it.

`Form` uses the same file after a failed save: the save disabled the control that
had the focus, and the form gives the focus back only if nobody has moved it. That
use stays until the framework can read and compare the focused element.

## FW-055 Scroll container and focus during a drag

A drag that is held near the edge of a scrolling container has to scroll it, and
the framework has no scroll setter, no way to find the nearest scrolling ancestor
of an element, and no read of `document.activeElement`. `widgets/sortable_wasm.go`
walks the ancestors with `getComputedStyle`, sets `scrollTop` and repeats on
`requestAnimationFrame` through `syscall/js`. It reads the focused element there
too, because a keyed row that moves in the DOM can lose the focus (the page's
focus falls back to the body), and `SortableList` puts it back on the same control
only when that has happened. Use `ElRef` scroll and focus queries, and the
framework's frame loop, once they exist.

## FW-056 A widget cannot publish a length to the page

A fixed `SelectionBar` covers the end of the page unless the page leaves room as
tall as the bar, and the bar's height depends on how its buttons wrap. The
framework has no call that sets a CSS custom property on the document root, so
`widgets/selectionbar_wasm.go` watches the bar with `observers.ObserveResize` and
writes `--w-selection-bar-space` through `ElRef.JS()` and `style.setProperty`. The
same file focuses the element that had the focus when selecting began, because
the framework has no call that reads `document.activeElement` (see FW-054). Off the
browser `widgets/selectionbar_native.go` does nothing. Remove them when the
framework can set a root property from a signal and hand back the focused element.

## FW-057 A stepper cannot be told which steps are completed

`a11y.Stepper` marks a step completed only through `CompleteCurrent`, for the
active step, and has no way to take it back. Its linear order check reads that
private list, so a step the application's data says is done neither shows as
completed nor opens the next one. `widgets/stepper_line.go` (`stepGate`) runs the
model without `Linear`, checks the order against `Step.Done` itself, and builds the
attributes of `Stepper.Step` again, because those carry the model's own check. Use
a completion getter on `a11y.StepDef` or `a11y.StepperOptions` once there is one.

## FW-058 An accordion's trigger takes no element ID

`a11y.Accordion.Trigger` sets a generated element ID made of the accordion's ID and
the section's index, and has no option for another one, as `a11y.MenuOptions.TriggerID`
is for a menu. A second `h.ID` beside it is reported as a mistake in development. A
section of `widgets.Accordion` has an ID of its own to link to, so `accordion.trigger`
in `widgets/accordion_state.go` wires the button itself: the same attributes, with
`Toggle`, `HandleKeyDown` and `FocusedIndex` of the model behind them. Go back to
`Trigger` once `a11y.AccordionOptions` takes the IDs.

## FW-059 One resize observer for many elements

`observers.ObserveResize` watches one element. The lines of a `NodeEditor` depend on
the size of every node, and one observer for each node would run the measurement
of the whole graph once for each of them in a single frame. `widgets/nodeeditor_wasm.go`
makes one `ResizeObserver` for all of them through `ElRef.JS()`, and disconnects it with
the owner. Off the browser `widgets/nodeeditor_native.go` does nothing. Remove them when
the framework can observe a list of elements with one callback.

## FW-060 A list inside an SVG makes HTML elements

`h.Path` in a row of `h.ForSlice` inside `h.Svg` becomes an HTML element named
"path", not an SVG one, so nothing is drawn. The rows of the list do not take the
namespace of the element around them. `widgets/nodeeditor_lines.go` makes the whole
`h.Svg` again with `h.Key` when a connection comes or goes, and binds the attributes
of its paths for every other change.

A chart gets and loses bars, points and ticks with every change of its data, so there
the same way out mounts the whole plot again. `charts/stage.go` compares the marks on
screen with the new ones instead, and `charts/stage_wasm.go` creates, moves and
removes the SVG elements that differ through `ElRef.JS()` and `syscall/js`. The
framework adds the styles of only what it renders itself, so `extraStyles` in
`charts/follow.go` renders a hidden element for a style that comes later. The drawings
of an application (`Mark.Draw`) are rows of a list whose first element is an `h.Svg`,
which does get the right namespace. Use lists when their rows are SVG elements inside
an SVG.
## FW-061 No preview URL from bytes

`h.NewPreviewURL` takes a source that already holds a browser Blob: a file from
an event or a file input. `device.NewMemoryFile` has none, so a picture an
application reads or decrypts in Go cannot become an `h.PreviewURL` without
`syscall/js`. The widgets only take the finished URL. The fixture
`tests/browser/images/main.go` stands in for such an application: it wraps Blobs
of its own in an `h.PreviewSource`. Remove that when a memory file can be
previewed.

## FW-062 No visual viewport and no scroll observer for the page

A `Conversation` in the page layout keeps its composer above the on-screen
keyboard and follows new messages with the page's own scroller. The framework has
no wrapper for `window.visualViewport`, which is the only thing that says what the
keyboard covers, no scroll event for an ancestor that the widget did not render
(`h.OnWindow` serves only the window), and no call that finds that ancestor or
scrolls it without the app's smooth scrolling (see FW-044 and FW-055).
`widgets/conversation_page_wasm.go` listens to the scroller and the visual viewport
through `syscall/js`, and writes the lengths that CSS needs on the widget's own
element through `ElRef.JS()` and `style.setProperty`. Off the browser
`widgets/conversation_page_native.go` does nothing, and the styles alone place the
composer. A `Form` with `StickyActions` finds its scroller the same way:
`widgets/form_actions_wasm.go` writes the height of the row of buttons on it, and
tells a drawer or a pane, which a `BottomBar` does not cover, from the page.
Replace it when the framework has a visual viewport getter and scroll getters for
an element's scroller.

A sticky `NavBar` measures itself in the same way: `widgets/navbar_sticky_wasm.go`
writes its height on the document root, for `scroll-padding-top`. The framework has
no way to bind a property on the root element, and none to read a computed style,
which tells a bar that a style of the application lets scroll away.

## FW-063 Portals and focus traps follow the order of mounting

`h.Portal` appends its contents to the target as they are mounted, and has no way to
bring them to the front later. A dialog mounted before a drawer was drawn under it,
and so was one in the body of a drawer that is mounted open, because contents mount
before what holds them. `widgets/surface_order.go` keeps the open surfaces of each
`rx.Runtime` in the order they opened and binds the place of each to its `z-index`.

`a11y.FocusTrap` starts as the dialog mounts, so of two nested dialogs that are both
open from the start the inner trap starts first and the outer one makes it inert.
`follow` in the same file opens the inner one when the outer is on screen. That is after
the server render, which has only the outer one. Remove both when the framework orders
open dialogs itself.

## FW-064 A combobox cannot change its options

`a11y.NewCombobox` copies its options, and `Input` binds the field to that one
model. Results that arrive while someone types need a new model, and a new
`Input` with it takes the focused element out of the document. `comboList` in
`kit/combo.go` makes a model for each list of options, moves the query, the open
state and the highlight over, and builds the attributes and handlers of `Input`
again so that they follow the current model. Use `Input` once
`a11y.ComboboxOptions` takes a getter for the options.

## FW-065 A link that is not a place

`router.Link` sets `aria-current="page"` by the path alone. No `LinkOptions` field
turns that off for a link that starts something, such as `/transactions?open=new`,
compares the query, or picks the nearest of several links with `MatchPrefix`.
`widgets/bottombar.go` and `widgets/navrail.go` bind `aria-current` a second time.
That binding also reads the router's path, so it runs after the router's own and has
the last word, as in a `NavBar`. Remove it when a link can say how it is matched.

## FW-066 No interruptible tween of a length, and none of a path

`anim` moves a number with a spring, or an element with CSS and the Web Animations API.
Nothing runs a value for a set duration with an easing and takes a new target on the
way, and nothing moves the points of a path or the angles of a slice. `charts/stage.go`
steps `graphics.FrameScheduler` with `anim.EaseOutCubic`, and `charts/morph.go`
interpolates path data and arcs. Use a tween of `anim` when it has one with a duration, a
new target in the middle and a function to interpolate with.

## FW-067 The time of a toast cannot be stopped

`a11y.ToastManager` starts a timer in `Push` and has no `Pause` or `Resume`, so a
toast goes away while someone is about to press its button (WCAG 2.2.1).
`widgets/toast_clock.go` pushes the toasts of `Toaster.Show` with a negative
`Duration`, keeps their time itself and calls `Dismiss`. It cannot help a toast that
the application pushes to a manager it shares, nor one whose time is the shared
manager's default. Remove it when the manager can stop its timers.

## FW-068 Container-only scrolling and tab mark measurement

`h.ElRef` can call `ScrollIntoView`, which also scrolls the page vertically and
disturbs restored scroll positions. It cannot read `scrollHeight`, `clientHeight`,
`scrollTop`, `scrollLeft`, `offsetLeft`, `offsetWidth`, or check
`prefers-reduced-motion` for `graphics.Animate`. `widgets/tabs_wasm.go` reads the
tab strip and active tab through `ElRef.JS()` to scroll only the strip
horizontally and glide the `TabsOpts.Slide` underline mark via `translate` and
`scale` (resting immediately under reduced motion). `widgets/navrail_wasm.go`
reads the rail container and current item through `ElRef.JS()` to scroll only the
rail vertically on mount without moving the page. `widgets/matrix_scroll_wasm.go`
reads the matrix table scroll container and current period header through
`ElRef.JS()` to center the current period horizontally on mount without moving
ancestor scrollers. Remove these once `ElRef` and `web/graphics` expose
container-scoped scrolling and reduced-motion animation helpers.

## FW-069 Overflow measurement for keyboard-scrollable dialog bodies

A dialog or drawer body that overflows vertically and contains no focusable
descendant needs `tabindex="0"` and a landmark name so keyboard users can scroll
it, and must drop `tabindex` otherwise (WCAG 2.1.1 / `scrollable-region-focusable`).
`h.ElRef` cannot observe vertical overflow (`scrollHeight > clientHeight`) or
query visible focusable descendants. `widgets/dialog_wasm.go` uses `ElRef.JS()`
with `ResizeObserver` and `MutationObserver` to toggle `tabindex="0"`,
`role="region"` and `aria-labelledby`/`aria-label` on `surfaceBody` dynamically.
Remove it once the framework exposes overflow and focusable-descendant helpers.
