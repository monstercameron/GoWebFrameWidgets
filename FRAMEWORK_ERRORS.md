# Framework error log

Every place where GoWebFrameWerks could not do what was needed, so the project
works around it. Use the framework's API first. Add an entry here before writing
a workaround, and delete the entry along with the workaround.

A test (`framework_errors_test.go`) fails when a file uses `syscall/js`,
`Event.Raw`, `ElRef.JS`, `h.RawHTML` or `css.RawDecl` and no entry names it. It
cannot see workarounds written in plain Go, so those rely on review.

All entries were found on GoWebFrameWerks v1.6.8. Recheck them on every upgrade.
v1.6.9 and v1.6.10 report no exported API changes, so every entry still stands.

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

## FW-003: numeric binding rewrites the field while it is typed in

- **Where:** `kit/numberfield.go`
- **Problem:** `h.BindFloatValue` writes the formatted number back whenever the
  number changes and the text differs. Type `1.05` and delete the `5`: the text
  `1.0` is replaced by `1`, and typing `7` then gives `17` instead of `1.07`.
  Seen in Edge.
- **Workaround:** `h.BindValue` on a string signal, synchronised with the number
  by two `rx.WatchSync` watchers.
- **Fixed by:** the binding leaving text alone while it parses to the same
  number.

## FW-004: accessible widgets copy their labels once

- **Where:** `kit/select.go`, `widgets/common.go` (`perLocale`: tabs, tree,
  stepper and menus), `widgets/toast.go`, `widgets/command.go`
- **Missing:** `a11y.Combobox`, `TreeView`, `Stepper`, `ProgressBar` and
  `ToastManager` take labels as plain strings, so they cannot follow a change of
  language.
- **Workaround:** the searchable select, tabs, tree, stepper and menus are
  rebuilt for each locale, so a tree forgets what was opened. The command
  palette is built each time it opens. Raised toasts keep the language they were
  made in.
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

## FW-007: the clipboard cannot be written from the click itself

- **Where:** `ds/clipboard.go`
- **Problem:** `device.ClipboardWriteText` refuses to run inside an event
  handler. Some browsers, Safari in particular, only allow the write while the
  handler for a user's action is running.
- **Workaround:** none. The write is started with `app.Go`, as the framework
  requires. Copy has not been tried in Safari and may fail there.
- **Fixed by:** a write that starts in the handler and reports later.

## FW-008: typed CSS does not cover the properties used

- **Where:** `ds/globals.go`
- **Missing:** no typed helper for about half of the CSS properties this project
  sets, among them `animation`, the logical insets, custom properties and
  `outline-offset`.
- **Workaround:** `ds.SX` and `ds.Decl` take declaration strings and compile
  every one through `css.RawDecl`, including those that do have a typed helper.
- **Fixed by:** typed helpers for the rest. Moving the covered declarations to
  typed calls is possible today and has not been done.

## FW-009: a popup cannot leave a transformed ancestor or stacking context

- **Where:** `kit/select.go`
- **Missing:** `a11y.PositionOverlay` places the popup with `position: fixed`
  from viewport rectangles, which is wrong under an ancestor with a transform,
  and there is no API for the browser's top layer.
- **Workaround:** the kit's entrance animations fill `backwards`, so none leaves
  a transform behind. A searchable select under a lasting transform, or under a
  sticky bar that overlaps it, is still misplaced or covered.
- **Fixed by:** a popover or top-layer item, or positioning that accounts for
  the containing block.

## FW-010: a context menu closes before its item is clicked

- **Where:** `widgets/menu.go` (`ContextMenu`)
- **Problem:** `a11y.ContextMenu.List` dismisses on a document `mousedown` and
  relies on the list stopping propagation, which does not stop document
  listeners. A mouse press on an item closes the menu first, so the item never
  runs. Keyboard selection works. Seen in Edge.
- **Workaround:** the popup takes `ContextMenu.Menu().Menu()`, whose dismissal
  records presses that started inside.
- **Fixed by:** `List` sharing the menu's inside-press check.

## FW-011: the `fw dev` page has no viewport meta tag

- **Where:** development only. Nothing in the project works around it.
- **Problem:** the server from `app.Handler` sends
  `width=device-width, initial-scale=1`, but the `fw dev` shell does not. A
  phone, or a browser emulating one, lays the dev page out 980 px wide.
- **Workaround:** check narrow screens against `go run ./cmd/server`, never
  against `fw dev`.
- **Fixed by:** the dev shell using the same head as `DefaultDocument`.

## FW-012: global CSS cannot style `body`

- **Where:** `ds/globals.go` (not worked around)
- **Problem:** `css` has no global rule for an element selector. `Reset` styles
  every element and `Theme` writes custom properties only, so the browser's
  default `body` margin stays and shows as a frame around the app.
- **Workaround:** none yet.
- **Fixed by:** a global rule that takes an element selector, or `Reset`
  clearing the `body` margin.

## FW-013: a static export only works at the root of a domain

- **Where:** `scripts/pages.sh`
- **Problem:** `fw export` writes asset URLs that start with `/_fw/assets/` and
  a `404.html` that redirects to `/`, so a GitHub Pages project site, served
  under `/<repo>/`, loads nothing. `router.Link` is also unaware of hash mode:
  its `href` is the plain path.
- **Workaround:** the script rewrites the asset URLs as relative ones and
  writes its own `404.html`; `ui` puts `#` in front of the top bar's links.
- **Fixed by:** a base-path option for `fw export`, and hash-aware links.
