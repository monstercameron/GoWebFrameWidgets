# Unreleased changes (since v0.22.0)

No exported name was removed, and keyed struct literals need no edit. A
positional literal of a type listed below must be changed to keyed fields.

## New fields on existing structs

- api:kit.ButtonOpts
- api:kit.ChipOpts
- api:kit.LinkOpts
- api:kit.SelectOpts
- api:kit.TextFieldOpts
- api:widgets.CalendarOpts
- api:widgets.Column
- api:widgets.DataTableOpts
- api:widgets.MatrixTableOpts
- api:widgets.PopoverOpts
- api:widgets.TableOpts
- api:widgets.TooltipOpts

Details:
- `kit.ButtonOpts` gained `External bool`, `Expanded rx.Getter[bool]`, and `Controls string`.
- `kit.ChipOpts` gained `NoMark bool` (and `kit.ChipInfo` tone was added).
- `kit.LinkOpts` gained `Leading func(context.Context) h.Node` and `Trailing func(context.Context) h.Node`.
- `kit.SelectOpts` gained `HideLabel bool`.
- `kit.TextFieldOpts` gained `HideLabel bool` and `Plain bool`.
- `widgets.CalendarOpts` gained `Selected func(t *rx.Track, day a11y.CalendarDate) bool` and `OnPress func(CalendarPress)`.
- `widgets.Column[T]` gained `Leading func(context.Context) h.Node`, `HeaderCell func(context.Context) h.Node`, and `TabularStart bool`.
- `widgets.DataTableOpts[T]` gained `RowsFn rx.Getter[[]T]`, `PageSizeSignal *rx.Signal[int]`, `Page *rx.Signal[int]`, and `NoAllOption bool`.
- `widgets.MatrixTableOpts` gained `FullHeight bool`, `Compact bool`, and `ScrollToCurrent bool`.
- `widgets.PopoverOpts` gained `Leading func(context.Context) h.Node` and `Trailing func(context.Context) h.Node`.
- `widgets.TableOpts[T]` gained `RowsFn rx.Getter[[]T]`, `PageSizeFn rx.Getter[int]`, and `Page *rx.Signal[int]`.
- `widgets.TooltipOpts` gained `Leading func(context.Context) h.Node` and `Trailing func(context.Context) h.Node`.

## Behaviour changes

- `kit.Button` emits `rel="noopener noreferrer"` only for `_blank` targets (not `_self`, `_parent`, or `_top`) and adds the localized spoken new-tab hint for `Target: "_blank"` or `External: true`.
- `kit.Button` applies `btnSlot.Sheet()` to `Leading` and `Icon` wrappers to match `Trailing` height, and `iconBtn` scales with `--c-text` and `line-height: 1`.
- `kit.Segmented` buttons use `display: inline-flex; align-items: center; justify-content: center` so options with `Leading` icons sit vertically centered, non-wrapping strips use fade enter feedback and drop the trailing `:last-child` divider to avoid horizontal overflow.
- `kit.Select` omits the `<label>` element when `Label` is empty (matching `kit.TextField`).
- `ds.Globals` hides native WebKit `::-webkit-search-cancel-button` / `::-webkit-search-decoration` when `kit.TextField` combines `KindSearch` with `Clearable`.
- `widgets.MatrixTable` draws a triangle glyph instead of `×` for `ToneDanger` cells and colors the `Detail` line with the cell's tone instead of grey.
- `widgets.Card` (and `FeatureGrid`), `widgets.HoverCard`, and `widgets.Breadcrumbs` route internal paths through `router.Link` (and `rc.Navigate` when `HoverCardOpts.Disabled` is set).
