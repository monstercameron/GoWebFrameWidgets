# Framework error log

Every place where GoWebFrameWerks could not do what was needed, so the project
works around it. Use the framework's API first. Add an entry here before writing
a workaround, and delete the entry along with the workaround.

A test (`framework_errors_test.go`) fails when a file uses `syscall/js`,
`Event.Raw`, `ElRef.JS`, `h.RawHTML` or `css.RawDecl` and no entry names it. It
cannot see workarounds written in plain Go, so those rely on review.

Entries FW-001 to FW-013 were found on GoWebFrameWerks v1.6.8, FW-014 to FW-017
on v1.6.26, FW-018 to FW-023 on v1.6.28 and FW-024 onward on v1.6.29.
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

## FW-008: two properties are missing from the declaration parser

- [Framework issue #71](https://github.com/monstercameron/GoWebFrameWerks/issues/71)
- **Where** — `ds/globals.go`
- **Problem** — GoWebFrameWerks v1.7.0 rejects `field-sizing` for growing
  text areas and `-webkit-touch-callout` for context menus.
- **Workaround** — Only these properties use `css.RawDecl`. All other
  declarations use `css.Decls`. The exceptions are local to `kit/styles.go`
  and `widgets/menu.go`.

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

## FW-012: global CSS cannot style `body`

- **Where:** `public/base.css`, imported by `ui/app.go`
- **Problem:** `css` has no global rule for an element selector. `Reset` styles
  every element and `Theme` writes custom properties only, so the browser's
  default `body` margin stays and shows as a frame around the app.
- **Workaround:** `public/base.css` clears the margin. The global CSS imports
  it into the reset layer with `css.ImportLayered("./base.css", css.LayerReset)`,
  first in the list, because the browser ignores an `@import` after other rules.
- **Fixed by:** a global rule that takes an element selector, or `Reset`
  clearing the `body` margin.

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

- **Where:** `ui/app.go`, `widgets/mode.go`, `public/base.css`
- **Problem:** `head` and `app` have no API for attributes on the document
  element, and `app.WithDocument` affects the server render only. The colour
  mode cannot go on `<html>`, where the browser reads `color-scheme` for the
  page background, the scrollbars and overscroll.
- **Workaround:** the shell `div` carries `data-shell` and `data-theme`, and
  sets `color-scheme` from the `--fw-color-scheme` token. `base.css` sets
  `color-scheme` on `<html>` with `:has()` for the dark modes.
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

## FW-020: no styling for a range thumb, and no pointer capture

- **Where:** `kit/rangeslider.go`
- **Missing:** `css` has no pseudo-element selectors such as
  `::-webkit-slider-thumb` and `::-moz-range-thumb`, and `h.ElRef` cannot
  capture the pointer.
- **Workaround:** RangeSlider is two native range inputs laid over one track,
  with a drawn fill between the thumbs. The thumbs keep the browser's look.
- **Fixed by:** typed thumb and track selectors, and `ElRef.CapturePointer`.

## FW-022: a media rule takes only a query string

- **Where:** `widgets/` responsive rules
- **Problem:** `css.Media` takes a raw query, and the design system's
  breakpoint helper (`ds.beside`) stays unexported because a query built from a
  token has to be concatenated: `"(width < " + ds.Value(token) + ")"`.
- **Workaround:** build the query string from the token value.
- **Fixed by:** typed width conditions, such as `css.MaxWidth(value)`.

## FW-023: a document key listener cannot tell whether a field has the focus

- **Where:** `pages/browse.go`, the `/` key that focuses the search
- **Problem:** `h.Shortcut` always calls `PreventDefault`, so a `/` typed into a
  text field would be lost, and `h.Event` carries neither the target element nor
  a way to read `document.activeElement` outside `js/wasm`.
- **Workaround:** `h.DelegateDocument` with a `body:not(:has(input:focus, ...))`
  selector, so the handler only runs while no field has the focus.
- **Fixed by:** `Event.Target()` (tag name and editable flag), or an
  `h.Shortcut` option that skips events from editable targets.

## FW-024: a menu item has no radio role

- [Framework issue #70](https://github.com/monstercameron/GoWebFrameWerks/issues/70)
- **Where:** `widgets/menu.go`, `MenuEntry.Radio`
- **Problem:** `a11y.MenuItem` renders a checkable item with
  `role="menuitemcheckbox"` only, so an exclusive choice, which WAI-ARIA gives
  `menuitemradio`, cannot be told apart from independent toggles.
- **Workaround:** the row gets `h.Role("menuitemradio")` after the item's own
  attributes when `Radio` is set, which replaces the role; `aria-checked` is the
  framework's.
- **Fixed by:** a `Radio` (or `Role`) field on `a11y.MenuItem`.

## FW-025 — Window changes copy every keyed row

[`virtual.List` issue #68](https://github.com/monstercameron/GoWebFrameWerks/issues/68)
tracks a full `RowsSnapshot` before slicing. In `widgets/virtuallist.go`,
`virtual.ComputeRange` determines the viewport and `h.ForSlice` reads the
visible keys plus overscan. Keep the window benchmark when switching back.
Allocation per scroll should stay independent of collection length.

## FW-026 — External tests cannot construct pointer events

[`testkit` issue #69](https://github.com/monstercameron/GoWebFrameWerks/issues/69)
tracks the internal type in `TestEl.DispatchEvent`. Chart tests use generic
type inference to dispatch a zero-value event. Nonzero pointer coordinates
need a public event snapshot or a pointer helper.

Two other v1.6.29 findings affect framework maintenance. Avoid same-signal
reads from an equality function ([#66](https://github.com/monstercameron/GoWebFrameWerks/issues/66)).
The framework's own Wasm vet run includes a native-only navigation test
([#67](https://github.com/monstercameron/GoWebFrameWerks/issues/67)).

## FW-027 — The size report includes development imports

[`fw size` issue #72](https://github.com/monstercameron/GoWebFrameWerks/issues/72)
tracks the untagged dependency check in v1.7.0. To inspect the release
client, run `GOOS=js GOARCH=wasm go list -tags production -deps ./cmd/client`.
The release graph excludes `fmt`, `reflect` and `encoding/json/v2`.

## FW-028 — Native tests cannot select files

[`testkit` issue #73](https://github.com/monstercameron/GoWebFrameWerks/issues/73)
tracks the missing driver for `device.BindFiles`. The Chromium suite exercises
both controls with in-memory selections, including clearing and disabled input.

## FW-029 — DatePicker cannot set its visible month

[Framework issue #78](https://github.com/monstercameron/GoWebFrameWerks/issues/78)

`a11y.DatePicker` exposes `Select`, `PrevMonth` and `NextMonth`, but no public
set-view-month operation. Calendar keeps the selected ISO value as the
authoritative ARIA selection and steps the controller when its controlled
`Month` changes. Add a public `SetViewMonth` operation that preserves focus and
does not emit user selection events, so callers need not step one month at a
time.

## FW-030 — Text selection and caret positioning

`widgets/expression_selection_wasm.go` uses `ElRef.JS()` to read the selection and
restore the caret after inserting a variable. Browser offsets count UTF-16
code units, so the editor translates them to Go byte offsets before editing.
[Framework issue #79](https://github.com/monstercameron/GoWebFrameWerks/issues/79)
tracks a typed replacement and testkit support.

## FW-031 — Corrected numeric input keeps an earlier parse error

[Framework issue #82](https://github.com/monstercameron/GoWebFrameWerks/issues/82)

An untouched `validate.FloatFieldAdapter` accepts a valid correction after
an incomplete number but retains the previous error on v1.7.0 and v1.9.0.
`widgets.BindTypedField` marks the field touched before the next edit when
an error is present, so the adapter refreshes validation. The browser suite
covers entering a minus sign, correcting it, saving the typed record and
resetting all three controls.

## FW-032 — Native form ownership on reset

`kit/toggle_wasm.go` compares a reset event's target with the native input's
`form` property using `Event.Raw()` and `ElRef.JS()`. This covers both a
surrounding form and an explicit form ID. The framework does not expose a
typed form owner or a way to match it to a document reset event.
