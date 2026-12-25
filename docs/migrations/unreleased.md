# Unreleased changes (since v0.22.0)

No exported name was removed, and keyed struct literals need no edit. A
positional literal of a type listed below must be changed to keyed fields.

## New fields on existing structs

- api:kit.ButtonOpts
- api:kit.LinkOpts
- api:widgets.CalendarOpts
- api:widgets.MatrixTableOpts

Details:
- `kit.ButtonOpts` gained `External bool`.
- `kit.LinkOpts` gained `Leading func(context.Context) h.Node` and `Trailing func(context.Context) h.Node`.
- `widgets.CalendarOpts` gained `Selected func(t *rx.Track, day a11y.CalendarDate) bool` and `OnPress func(CalendarPress)`.
- `widgets.MatrixTableOpts` gained `FullHeight bool`, `Compact bool`, and `ScrollToCurrent bool`.

## Behaviour changes

- `kit.Button` emits `rel="noopener noreferrer"` only for `_blank` targets (not `_self`, `_parent`, or `_top`) and adds the localized spoken new-tab hint for `Target: "_blank"` or `External: true`.
- `kit.Segmented` buttons use `display: inline-flex; align-items: center; justify-content: center` so options with `Leading` icons sit vertically centered.
- `widgets.MatrixTable` draws a triangle glyph instead of `×` for `ToneDanger` cells and colors the `Detail` line with the cell's tone instead of grey.
- `widgets.Card` (and `FeatureGrid`), `widgets.HoverCard`, and `widgets.Breadcrumbs` route internal paths through `router.Link` (and `rc.Navigate` when `HoverCardOpts.Disabled` is set).
