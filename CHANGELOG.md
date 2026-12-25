# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/). While the version is `0.y.z`, a
breaking change is a minor bump and is listed under **Breaking**.

## [Unreleased]

### Added

- `kit.TextFieldOpts.HideLabel`, `kit.SelectOpts.HideLabel`, and `kit.TextFieldOpts.Plain` support visually hidden accessible labels (`ds.SrOnly`) and borderless/transparent embedded text fields. ([#343](https://github.com/monstercameron/GoWebFrameWidgets/issues/343))
- `kit.ButtonOpts.Expanded` and `kit.ButtonOpts.Controls` bind `aria-expanded` and `aria-controls` on disclosure toggle buttons. ([#339](https://github.com/monstercameron/GoWebFrameWidgets/issues/339))
- `kit.ChipOpts.NoMark` suppresses automatic status prefix marks on non-neutral chips, and `kit.ChipInfo` adds a neutral-accent tag tone without a status mark. ([#338](https://github.com/monstercameron/GoWebFrameWidgets/issues/338))
- `widgets.Column[T].Leading` and `widgets.Column[T].HeaderCell` add decorative header icon and custom header cell slots. ([#337](https://github.com/monstercameron/GoWebFrameWidgets/issues/337))
- `widgets.TableOpts` adds reactive `RowsFn`, `PageSizeFn`, controlled `Page`, and `Column.TabularStart`; `widgets.DataTableOpts` adds `RowsFn`, `PageSizeSignal`, `Page`, and `NoAllOption` to omit `"Every row"`. ([#335](https://github.com/monstercameron/GoWebFrameWidgets/issues/335))
- `widgets.PopoverOpts` and `widgets.TooltipOpts` add `Leading` and `Trailing` icon slots forwarded to the default trigger button. ([#341](https://github.com/monstercameron/GoWebFrameWidgets/issues/341))
- `kit.LinkOpts.Leading` and `kit.LinkOpts.Trailing` render caller-drawn decorative icons (hidden from assistive tech, outside the underlined label span) and compose with `External: true, NoMark: true`. ([#330](https://github.com/monstercameron/GoWebFrameWidgets/issues/330))
- `kit.ButtonOpts.External` adds parity with `kit.LinkOpts.External` for link-mode buttons (`target="_blank"`, `rel="noopener noreferrer"`, and the localized spoken new-tab hint). ([#329](https://github.com/monstercameron/GoWebFrameWidgets/issues/329))
- `CalendarOpts.Selected`, `CalendarOpts.OnPress`, and `CalendarPress` support multi-day selection (`aria-selected` and `aria-multiselectable="true"`), report Ctrl/Meta and Shift modifiers on pointer/keyboard activation, and prevent text selection on Shift+mousedown. ([#326](https://github.com/monstercameron/GoWebFrameWidgets/issues/326))
- `MatrixTableOpts.FullHeight`, `MatrixTableOpts.Compact` (with `--fw-size-col-cell-compact`), and `MatrixTableOpts.ScrollToCurrent` let tables display all rows without vertical clipping, fit more periods side by side, and center the current period horizontally on mount without scrolling ancestor containers. ([#327](https://github.com/monstercameron/GoWebFrameWidgets/issues/327))

### Changed

- `MatrixTable` uses a triangle glyph instead of `×` for `ToneDanger` cells and colors the `Detail` line with the cell's tone instead of grey. ([#327](https://github.com/monstercameron/GoWebFrameWidgets/issues/327))

### Fixed

- `kit.Select` now uses `fieldLabelHidden`, omitting the `<label>` element when `Label` is empty to match `kit.TextField`. ([#343](https://github.com/monstercameron/GoWebFrameWidgets/issues/343))
- `kit.Segmented` non-wrapping strips use fade enter feedback and drop the trailing `:last-child` divider via `ds.Globals` so clicking an option never triggers a horizontal overflow scrollbar. ([#333](https://github.com/monstercameron/GoWebFrameWidgets/issues/333))
- `kit.Button` applies `btnSlot.Sheet()` to `Leading` and `Icon` wrappers so buttons with leading glyphs match text-only sibling heights. ([#334](https://github.com/monstercameron/GoWebFrameWidgets/issues/334))
- `ds.Globals` hides native WebKit search cancel/decoration buttons when `kit.TextField` combines `KindSearch` with `Clearable`. ([#336](https://github.com/monstercameron/GoWebFrameWidgets/issues/336))
- `kit.Button` `iconBtn` scales font size with `--c-text` and sets `line-height: 1` so `SizeSm` `IconOnly` buttons stay centered across custom typography scales. ([#340](https://github.com/monstercameron/GoWebFrameWidgets/issues/340))
- `Toaster` captures an immutable set of active IDs under `t.mu` before calling `t.clock.keep`, eliminating the data race with concurrent `Toaster.Show`. ([#324](https://github.com/monstercameron/GoWebFrameWidgets/issues/324))
- `kit.Segmented` buttons use `display: inline-flex; align-items: center; justify-content: center` so options with `Leading` icons stay vertically centered. ([#325](https://github.com/monstercameron/GoWebFrameWidgets/issues/325))
- `widgets.Card` (and `FeatureGrid`), `widgets.HoverCard`, and `widgets.Breadcrumbs` route internal paths through `router.Link` (and `rc.Navigate` on disabled-aware `HoverCard`), fixing hash-mode subpath deployments such as GitHub Pages. ([#328](https://github.com/monstercameron/GoWebFrameWidgets/issues/328))
- `kit.Button` emits `rel="noopener noreferrer"` only when opening in a new browsing context (`_blank`) instead of any non-empty `Target`, and exposes the localized new-tab hint for `Target: "_blank"` (using `aria-describedby` when `AriaLabel` is set). ([#329](https://github.com/monstercameron/GoWebFrameWidgets/issues/329))
- `kit.Link` (`boundHref`) dispatches `rc.Navigate` asynchronously on `js/wasm` (matching `router.Link`), avoiding `FW-APP-BLOCKING-HANDLER` when navigating to `router.Loaded` RPC routes in `fw dev`. ([#331](https://github.com/monstercameron/GoWebFrameWidgets/issues/331))

## [0.22.0] - 2026-12-23

See the [migration guide](docs/migrations/v0.22.0.md). Minimum framework
version: GoWebFrameWerks v1.24.0. No exported name was removed.

### Added

- `Toaster.Has(id string) bool` reports whether a toast with that ID is currently up. ([#297](https://github.com/monstercameron/GoWebFrameWidgets/issues/297))
- `TabsOpts.Slide` glides a single underline mark between tabs on a horizontal `TabLine` strip using `translate` and `scale`, resting under reduced motion and reading `--w-tab-mark` (default `--fw-blue`). ([#305](https://github.com/monstercameron/GoWebFrameWidgets/issues/305))
- `NavGroup.Collapsible` and `NavGroup.Open` make `NavRail` group headings collapsible buttons with `aria-expanded`; a collapsible group opens automatically while it holds the current page. ([#303](https://github.com/monstercameron/GoWebFrameWidgets/issues/303))
- `glyph.New`, `glyph.Path`, `glyph.Circle`, `glyph.Rect`, `glyph.Group`, `glyph.WithPart`, `glyph.WithAccent`, and `glyph.WithFill` let apps define custom symbols with the same animations and triggers as built-in glyphs. Added the `glyph.CatFinance` set: `Wallet`, `Pie`, `Target`, `Card`, `Flag`, `Coins`, `Sprout`, `Heart`, `Tag`, and `People`. ([#304](https://github.com/monstercameron/GoWebFrameWidgets/issues/304))
- `FormOpts.HeadingLevel` and `FieldsOpts.HeadingLevel` set the heading rank of `FieldHeading` rows (including folded headings; 0 defaults to 4). ([#311](https://github.com/monstercameron/GoWebFrameWidgets/issues/311))
- `SubmitLeading`, `ResetLeading`, `CancelLeading` on `FormOpts`; `EditLeading`, `SaveLeading`, `CancelLeading` on `EditablePanelOpts`; and `SendLeading`, `CancelLeading` on `ConversationOpts` render leading icons inside built-in buttons. ([#310](https://github.com/monstercameron/GoWebFrameWidgets/issues/310))
- `Tab.Leading`, `MenuEntry.Leading`, and `Command.Leading` render caller-drawn icons (hidden from assistive tech) in the leading column of tabs, menus (including entries with `Children`), and command palette results. ([#313](https://github.com/monstercameron/GoWebFrameWidgets/issues/313))
- `CommandOpts.Rank`, `CommandOpts.GroupHeadings`, and `CommandOpts.CommandsFn` add scored result ordering (with stable ties), non-focusable headings above each consecutive run sharing a `Group` (skipped by keyboard navigation), and reactive command lists. ([#314](https://github.com/monstercameron/GoWebFrameWidgets/issues/314))
- `PeriodPickerOpts.PrevLabel` and `NextLabel` override the step button labels; when unset, labels now follow `Granularity` in `en`, `es`, and `ar`. ([#315](https://github.com/monstercameron/GoWebFrameWidgets/issues/315))
- `FilterFacet.OptionsFn`, `FilterFacet.Render` (with `FilterFacetControl`), and `FilterFacet.ChipLabel` support async/live facet options (keeping pre-existing choices) and custom facet controls such as ranges. ([#317](https://github.com/monstercameron/GoWebFrameWidgets/issues/317))

### Changed

- `Toast` lets its words wrap beside the action while keeping `--fw-size-words` of room instead of pushing the action onto a separate row as soon as the sentence wraps. ([#322](https://github.com/monstercameron/GoWebFrameWidgets/issues/322))
- `Panel` `PaddingNone` now clears body padding only, keeping standard side padding on the header and footer so titles and actions no longer touch the border. ([#300](https://github.com/monstercameron/GoWebFrameWidgets/issues/300))
- `FileDrop` defaults to a singular prompt (`wg.drop.prompt-one`) when `Multiple` is false and keeps the plural prompt when `Multiple` is true. ([#301](https://github.com/monstercameron/GoWebFrameWidgets/issues/301))
- `PeriodInline` reserves a stable slot width for the period label so stepping between months keeps the step buttons under the pointer, and wraps long labels instead of truncating them with an ellipsis. ([#315](https://github.com/monstercameron/GoWebFrameWidgets/issues/315))
- `ExpressionEditor` renders a highlighted expression excerpt (using `<mark>` and design tokens) inside diagnostic buttons that carry a valid non-empty UTF-8 range, exposing the offending characters alongside the message. ([#318](https://github.com/monstercameron/GoWebFrameWidgets/issues/318))

### Fixed

- A leaving `Toaster` card releases its DOM `id` immediately when dismissed, replaced, evicted, or cleared, so re-showing a toast with the same `Toast.ID` during the exit animation never duplicates an `id` in the document. ([#297](https://github.com/monstercameron/GoWebFrameWidgets/issues/297))
- On narrow containers with large text (such as 320/360 px at 200%), a `Toast` puts its words on a full first row and groups the tone mark, action, and close button on the row below instead of leaving a tall nearly-empty first row. ([#319](https://github.com/monstercameron/GoWebFrameWidgets/issues/319))
- `Tabs` with `TabOverflowScroll` scrolls only the tab strip to keep the active tab visible on mount and when the active tab changes, without disturbing page scroll. ([#298](https://github.com/monstercameron/GoWebFrameWidgets/issues/298))
- `AppShell` stretches its side column (`align-self: stretch`) so a sticky `NavRail` stays pinned while scrolling a long page. ([#302](https://github.com/monstercameron/GoWebFrameWidgets/issues/302))
- `NavRail` scrolls only the rail container to bring its current entry into view on mount without moving the page. ([#303](https://github.com/monstercameron/GoWebFrameWidgets/issues/303))
- `FileDrop` draws its focus ring inside the drop zone so scrolling containers such as `Drawer` do not clip it. ([#301](https://github.com/monstercameron/GoWebFrameWidgets/issues/301))
- `kit.RadioGroup` cards wrap their text column below the radio circle when narrow (`flex-wrap: wrap` and `--fw-size-words`) and tighten padding below `ds.BelowMD` without `container-type: inline-size`, so words and amounts do not break mid-word at 200% text on a phone and stacked groups keep their natural width in flex and `fit-content` parents. ([#299](https://github.com/monstercameron/GoWebFrameWidgets/issues/299))
- An anchored `Badge` sets `pointer-events: none` on its floating wrapper (with `pointer-events: auto` only on the remove button), so clicking a floating count over an icon button triggers the button underneath. ([#309](https://github.com/monstercameron/GoWebFrameWidgets/issues/309))
- `BottomBar` passes `"/"` (with `exact: true`) instead of `""` to `router.Active`, so a Home item (`Href: "/"`) is only current on `"/"` under GoWebFrameWerks v1.22.0+. ([#321](https://github.com/monstercameron/GoWebFrameWidgets/issues/321))
- `Dialog` and `Drawer` give their scrolling body `tabindex="0"`, `role="region"`, and the dialog/drawer title when it overflows vertically and holds no focusable descendant, removing them otherwise. ([#320](https://github.com/monstercameron/GoWebFrameWidgets/issues/320))
- `Menu` opens a nested submenu below (or above) its parent entry clamped inside the viewport when neither horizontal side fits on narrow phones. ([#308](https://github.com/monstercameron/GoWebFrameWidgets/issues/308))
- `Menu` and other popups placed by `widgets/overlay.go` pass `BottomBar`'s `--w-bottom-bar-space` as `a11y.PositionOptions.Inset.Bottom` (and apply it in nested submenu vertical fitting), so popups flip above the trigger when needed and keep their last entries clear of the bottom bar on phones. ([#306](https://github.com/monstercameron/GoWebFrameWidgets/issues/306))
- `MenuEntry` entries with `Children` now apply `Attrs` to their menuitem row. ([#313](https://github.com/monstercameron/GoWebFrameWidgets/issues/313))
- `kit.Segmented`, `NavRail`, and `Tabs` (`TabLine`, `TabSlide`, `TabPill`, `TabBoxed`) define `@media (forced-colors: active)` rules so selected and current items remain distinguishable in contrast themes. ([#307](https://github.com/monstercameron/GoWebFrameWidgets/issues/307))

## [0.21.0] - 2026-12-22

See the [migration guide](docs/migrations/v0.21.0.md). No exported name was removed.

### Added

- `CalendarOpts.Fluid` makes a calendar as wide as its place, up to a limit. With room its cells are higher, the number is in the corner and `DayContent` is on a line below it, for an amount in every day. The size goes by the calendar and not by the window. ([#264](https://github.com/monstercameron/GoWebFrameWidgets/issues/264))
- `MatrixTableOpts.PrintPeriods` prints the periods in pieces below each other, each with the row labels. ([#268](https://github.com/monstercameron/GoWebFrameWidgets/issues/268))
- `BoardOpts.Limit` shows the first cards of each lane, with a button that shows the others. `BoardOpts.HideMenu` leaves the **Move to** menu out of the cards; the handle still moves them by pointer and keyboard. ([#273](https://github.com/monstercameron/GoWebFrameWidgets/issues/273))
- `SegmentedOpts.Joined` and `ToggleGroupOpts.Joined`, with `Wrap`, keep the choices one strip with hairlines on every row. ([#282](https://github.com/monstercameron/GoWebFrameWidgets/issues/282))
- `NavItem.Within` and `BottomBarItem.Within` mark an entry on pages that belong to it but have a path of their own. It looks current and has `aria-current="true"` while no entry names the page itself. ([#291](https://github.com/monstercameron/GoWebFrameWidgets/issues/291))
- `ds.TouchArea()` enlarges the press area of a small button on touch screens to `--fw-touch-target` without changing its size. ([#270](https://github.com/monstercameron/GoWebFrameWidgets/issues/270))
- A development build warns when an `Icon` field that is drawn as text holds the name of a drawn icon, such as `string(widgets.IconCheck)`. The comments of these fields say that they take a glyph. ([#292](https://github.com/monstercameron/GoWebFrameWidgets/issues/292))

### Changed

- A `MatrixTable` prints every period and every row, without its buttons, its scrolling box and its sticky headings. It printed one period, and the rows that fit the box. ([#268](https://github.com/monstercameron/GoWebFrameWidgets/issues/268))
- A closed `Panel` or `Accordion` section has a chevron that points along the text, and an open one down, as in a `kit.Disclosure`. Closed was down, and open was up. ([#281](https://github.com/monstercameron/GoWebFrameWidgets/issues/281))
- The legend of a chart is quiet: a swatch and a name without a frame. The name of a hidden series is struck through and its swatch is faded. ([#280](https://github.com/monstercameron/GoWebFrameWidgets/issues/280))
- The time of all toasts stands still while the pointer or the keyboard focus is on one of them. Afterwards each has its full time again. ([#288](https://github.com/monstercameron/GoWebFrameWidgets/issues/288))
- The action of a toast is beside the words when both fit, and else below them. ([#284](https://github.com/monstercameron/GoWebFrameWidgets/issues/284))
- The buttons of an `Alert` are on a line of their own from its edge, so they have its whole width. ([#274](https://github.com/monstercameron/GoWebFrameWidgets/issues/274))
- The code of `Form` and `Fields` is compiled once, not again for each record type. In a program with 21 small forms, each type after the first adds 127 KB to the WebAssembly file, which was 265 KB. The comment of `Table`, which is still compiled for each type of row, says so. ([#293](https://github.com/monstercameron/GoWebFrameWidgets/issues/293))

### Fixed

- The body of a `Dialog` that is taller than the window scrolls. It ran out of the dialog, and its buttons could not be reached. ([#260](https://github.com/monstercameron/GoWebFrameWidgets/issues/260))
- `Dialog` and `Drawer` no longer cut off the focus ring of a control at the edge of their body. ([#272](https://github.com/monstercameron/GoWebFrameWidgets/issues/272))
- Choosing an entry of a nested menu closes every menu and gives the focus back, in `Menu`, `ContextMenu` and `Menubar`. ([#261](https://github.com/monstercameron/GoWebFrameWidgets/issues/261))
- The text field of an `Editable` `kit.ColorField` has a name for screen readers and follows the value when the picker or the application changes it, but not while somebody types in it. ([#262](https://github.com/monstercameron/GoWebFrameWidgets/issues/262))
- On touch screens these are at least 44 px high and wide: small icon buttons, the summary of a quiet `kit.Disclosure`, the remove button of a `Chip`, the options of a `Combobox`, the brand of a `NavBar` and the clear button of a `SearchField`. ([#263](https://github.com/monstercameron/GoWebFrameWidgets/issues/263), [#265](https://github.com/monstercameron/GoWebFrameWidgets/issues/265), [#270](https://github.com/monstercameron/GoWebFrameWidgets/issues/270), [#286](https://github.com/monstercameron/GoWebFrameWidgets/issues/286))
- The description of a chart says its values with `FormatValue` or `FormatY`, as its axis does. ([#266](https://github.com/monstercameron/GoWebFrameWidgets/issues/266))
- The room for the axis labels of a chart grows with the letters, so labels are not cut off at 200% text. Labels with wide letters, such as "100%", are no longer cut off at the left edge. ([#276](https://github.com/monstercameron/GoWebFrameWidgets/issues/276), [#277](https://github.com/monstercameron/GoWebFrameWidgets/issues/277))
- With large letters, no word is broken into pieces and nothing leaves the window: in the title of a `Panel` beside its actions, in a toast, in an `Alert`, in the title of an `Accordion` section with a badge, in the inline pairs of `Descriptions`, and in the days and the month of a `Calendar` and a `DateRangePicker`. The sides of an `Accordion` section and of the buttons in an `Alert` stop growing with the letters in a narrow place. ([#267](https://github.com/monstercameron/GoWebFrameWidgets/issues/267), [#269](https://github.com/monstercameron/GoWebFrameWidgets/issues/269), [#274](https://github.com/monstercameron/GoWebFrameWidgets/issues/274), [#278](https://github.com/monstercameron/GoWebFrameWidgets/issues/278), [#285](https://github.com/monstercameron/GoWebFrameWidgets/issues/285), [#287](https://github.com/monstercameron/GoWebFrameWidgets/issues/287))
- The rows of a `SortableList` with `MoveButtons` all have the same shape, whatever the length of their text. ([#271](https://github.com/monstercameron/GoWebFrameWidgets/issues/271))
- The content of a `Board` card fills the card, so it can use container queries. ([#273](https://github.com/monstercameron/GoWebFrameWidgets/issues/273))
- The page scrolls a control that takes the focus, and the target of a link, clear of a sticky `NavBar`, by the height the bar has. ([#275](https://github.com/monstercameron/GoWebFrameWidgets/issues/275))
- The label of a mark at the end of a `kit.Slider` stays inside the track. ([#279](https://github.com/monstercameron/GoWebFrameWidgets/issues/279))
- The buttons of a centred `EmptyState` are centred too when they wrap. ([#283](https://github.com/monstercameron/GoWebFrameWidgets/issues/283))
- A `kit.TextField` or other field without a `Label` no longer leaves an empty line above itself. ([#289](https://github.com/monstercameron/GoWebFrameWidgets/issues/289))
- A `Form` can be submitted again after `OnSubmit` refused a field, without a change of its value. ([#290](https://github.com/monstercameron/GoWebFrameWidgets/issues/290))
- A `SortableList` with `ItemsFn` no longer races when a new order arrives from a resource while the focus moves through its rows or one is grabbed. ([#294](https://github.com/monstercameron/GoWebFrameWidgets/issues/294))

## [0.20.1] - 2026-12-22

See the [migration guide](docs/migrations/v0.20.1.md). No exported API changed.

### Fixed

- A `kit.Meter` with neither `Low` nor `High` no longer writes "Middle range" under the bar, or "Good range" or "Use caution" when only `Optimum` is set. It has one range, so there is nothing to name, and no empty line is left. `MidLabel` still shows there when it is set. ([#256](https://github.com/monstercameron/GoWebFrameWidgets/issues/256))
- A `kit.Meter` with only one of `Low` and `High` agrees with the colour of its bar when `Optimum` is on the other side: with `Low` 20 and `Optimum` 100, a full bar says "Good range", not "Use caution". ([#256](https://github.com/monstercameron/GoWebFrameWidgets/issues/256))
- `kit.Combobox`, `kit.MultiSelect` and a searchable `kit.Select` no longer race on a server when their options arrive from a resource while the control is drawn. Options that arrive in that moment are not lost: the field ends with their label and rows. ([#258](https://github.com/monstercameron/GoWebFrameWidgets/issues/258))
- `widgets.SortableList` and `widgets.Tree` no longer stop a server with "concurrent map" errors when their items or selection change while they are drawn, and an open `Dialog` no longer races with a change of its `Open` signal. ([#258](https://github.com/monstercameron/GoWebFrameWidgets/issues/258))
- A paged, windowed or nested `widgets.Table` no longer panics on a server when its rows become fewer while it is drawn. ([#258](https://github.com/monstercameron/GoWebFrameWidgets/issues/258))
- A server no longer keeps the memory of a request whose `Dialog`, `Drawer`, `CommandPalette` or `Lightbox` is opened from another goroutine just as the request ends. ([#258](https://github.com/monstercameron/GoWebFrameWidgets/issues/258))

## [0.20.0] - 2026-12-22

See the [migration guide](docs/migrations/v0.20.0.md). No exported name was removed.

### Added

- Charts move to new data. Bars, points, slices, areas and labels go to their new place over `--fw-duration-long`, and a line moves point by point while it has as many points as before. A change on the way starts from where the marks are, so a slider can set a chart in every frame. Reduced motion, `MotionNone`, a resize and a line with another number of points jump. `docs/components.md` lists what moves in each chart. ([#251](https://github.com/monstercameron/GoWebFrameWidgets/issues/251))
- `Line`, `Area`, `Sparkline` and `RangeBand` draw their lines in the direction of the axis when they first appear, from the right in right-to-left locales. The new token `--fw-anim-draw` sets the animation, and `MotionNone` or another preset turns it off. ([#251](https://github.com/monstercameron/GoWebFrameWidgets/issues/251))
- `Series.Marks` single out points of a `Line`, `Area` or `Scatter`: each `charts.Mark` has the `Index` of its point, a `Label`, a `Tone` with a colour and a shape, and an optional `Draw` for SVG of your own. The label stays inside the plot and off other labels and marks, and is also in the tooltip, the announcement, the description and the data table; `HideLabel` keeps it out of the drawing only. ([#252](https://github.com/monstercameron/GoWebFrameWidgets/issues/252))
- `Annotation.Shade` makes `At` a threshold: with `ShadeBelow` or `ShadeAbove` that side is shaded to the end of the axis, whatever the axis covers. `Annotation.Tone` colours lines, bands and thresholds as good, warning or danger. Both work in every chart with `Annotations`. ([#252](https://github.com/monstercameron/GoWebFrameWidgets/issues/252))
- `LineStyle.Fill` fills the area under one line of a `Line` chart, so a filled line and plain ones to compare with share a chart. The axis includes zero while a filled line is shown, unless `YDomain` is set. ([#252](https://github.com/monstercameron/GoWebFrameWidgets/issues/252))
- `AreaOpts.FillFade` and `LineStyle.FillFade` let a fill fade out towards zero. ([#252](https://github.com/monstercameron/GoWebFrameWidgets/issues/252))
- `BottomBarItem.Command` and `NavItem.Command` mark an entry that starts something, such as **Add** at `/transactions?open=new`. In a `BottomBar` and a `NavRail` it stays a link with its address and is never `aria-current`. In a `NavRail` it also leaves `Value` as it is. A development build warns about `Command` on a `BottomBar` button, which is never current anyway. ([#254](https://github.com/monstercameron/GoWebFrameWidgets/issues/254))

### Changed

- A chart keeps its SVG elements while its data changes instead of drawing everything again, so the focus in its data table and on the entries of a `ShareBar` stays. A change of the data takes about a third of the time it did, and mounting a line with 60 points about 60%. ([#251](https://github.com/monstercameron/GoWebFrameWidgets/issues/251))
- The automatic description of a chart names its `Annotations` with their values, so a screen reader learns of a target or a normal range. ([#252](https://github.com/monstercameron/GoWebFrameWidgets/issues/252))
- The labels of `Annotations` have an outline in the page colour, and in `Line`, `Area` and `Scatter` they are drawn over the data instead of under it. ([#252](https://github.com/monstercameron/GoWebFrameWidgets/issues/252))
- The columns of a `BottomBar` follow their labels: each is as wide as its word plus an equal share of the space that is left, and at least `--fw-touch-target` wide where five of them fit. They were all equally wide, which cut "Transactions" at 360 px beside half-empty columns. When the labels do not all fit, the longest are shortened first. The columns do not move when the current entry changes. ([#254](https://github.com/monstercameron/GoWebFrameWidgets/issues/254))
- A `BottomBar` marks one link at most as the current page: the one whose path is nearest to the page. Between links to the same path it is the one whose query fits the address, or else the first. ([#254](https://github.com/monstercameron/GoWebFrameWidgets/issues/254))

### Fixed

- The bars of `Combo` are drawn. They were groups without a shape, so only the lines showed. ([#251](https://github.com/monstercameron/GoWebFrameWidgets/issues/251))
- Charts no longer fade in under reduced motion. The rule that should have stopped the entrance lost to the one that starts it. ([#251](https://github.com/monstercameron/GoWebFrameWidgets/issues/251))
- The end labels, annotation labels and tooltips of `Line`, `Area` and `Scatter` allow for fonts wider than the stock one, such as DejaVu Sans, and for East Asian text, so labels do not cover each other or leave the chart. A tooltip with several marks is cut after the value. ([#252](https://github.com/monstercameron/GoWebFrameWidgets/issues/252))
- An `Annotation` outside a fixed `YDomain` or the x range is no longer drawn over the axis or outside the plot, and the label of one at the top or the end edge stays inside the chart. ([#252](https://github.com/monstercameron/GoWebFrameWidgets/issues/252))
- `BottomBar`: a link to a section and one to a page below it, or two links to one path with different queries, were both `aria-current="page"`. A link to `/` with a query or fragment was current on every page. ([#254](https://github.com/monstercameron/GoWebFrameWidgets/issues/254))
- `BottomBar`: what hangs under the line of a label is no longer cut off, such as the hamza in "إضافة". ([#254](https://github.com/monstercameron/GoWebFrameWidgets/issues/254))
- `BottomBar`: a drawn icon of 32 px, such as an `Icon` of size `sm` in `Leading`, no longer pushes its label down past the edge of the bar. ([#254](https://github.com/monstercameron/GoWebFrameWidgets/issues/254))
- `BottomBar`: the entries keep clear of the safe areas at the sides of the screen, and stay on the screen when the text is set to 200%. ([#254](https://github.com/monstercameron/GoWebFrameWidgets/issues/254))

## [0.19.0] - 2026-12-22

See the [migration guide](docs/migrations/v0.19.0.md). No exported name was removed.

### Added

- `FormOpts.Actions` adds buttons before Cancel, Reset and Submit. They never submit the form, and are off while it is busy. Give each a `Variant`, because the zero value looks like Submit. ([#238](https://github.com/monstercameron/GoWebFrameWidgets/issues/238))
- `FormOpts.StickyActions` keeps the buttons of a `Form` at the lower edge while the fields scroll: above the safe area and a `BottomBar` on a page, and at the lower edge of a drawer or pane that scrolls. A field that takes the focus is not hidden behind them. On a landscape phone they stay at the end of the form. ([#238](https://github.com/monstercameron/GoWebFrameWidgets/issues/238))
- `FormOpts.BeforeActions` draws content between the last field and the buttons, such as a live summary. ([#238](https://github.com/monstercameron/GoWebFrameWidgets/issues/238))
- `FormOpts.HideSubmit` leaves the submit button out, for a form that an `Action` with `Form` set submits from the footer of a dialog or drawer. ([#238](https://github.com/monstercameron/GoWebFrameWidgets/issues/238))
- `widgets.Fields` draws the fields of a typed record as `Form` does, without a `<form>` and its buttons: for the lines of a `Repeater` inside a `Form`, or a calculator whose result follows the record. `Hidden`, `Disabled`, `Validate`, `Render`, folds and columns work as in a `Form`, `Checked` shows what is wrong once it is true, and a field found wrong opens its fold. Every `Fields` has IDs of its own. ([#239](https://github.com/monstercameron/GoWebFrameWidgets/issues/239))
- `GridItem.FullBelow` gives an item a whole row until the grid has all its `Columns`, and its usual `Span` from then on, so a narrow column beside a wide one no longer leaves half of its row empty at tablet width. It does nothing with `Columns: 0`, which has no full number of columns, and a development build says so. ([#241](https://github.com/monstercameron/GoWebFrameWidgets/issues/241))
- kit.LinkOpts.Standalone: for a link on its own line or in a row of controls. Under a coarse pointer it is at least `--fw-touch-target` tall and wide, and its label still wraps with the new-tab arrow after the last word. With a mouse it looks the same. ([#244](https://github.com/monstercameron/GoWebFrameWidgets/issues/244))
- `kit.MultiSelectOpts.NoBatch` leaves out the **Select visible** and **Clear all** buttons, for a short list. ([#248](https://github.com/monstercameron/GoWebFrameWidgets/issues/248))

### Changed

- `RadioGroup` has the role `radiogroup` instead of `group`, so tests and styles that look it up by the role `group` need a change. `aria-invalid` is on the group only and no longer on each radio, whose role does not support it. ([#242](https://github.com/monstercameron/GoWebFrameWidgets/issues/242))
- `Fieldset` with `Invalid` sets `data-invalid` instead of `aria-invalid`, which the role `group` does not support, and so does the box of a `TagInput`, whose text field keeps `aria-invalid`. ([#242](https://github.com/monstercameron/GoWebFrameWidgets/issues/242))
- The links of widgets.Footer and the link of widgets.Banner are standalone: with a finger each footer link is at least 44 px tall and wide, and the banner's link sits level with its text. ([#244](https://github.com/monstercameron/GoWebFrameWidgets/issues/244))
- `Slider`, `RangeSlider` and the opacity slider of a `ColorField` are filled with `--fw-cyan`, the colour of the primary button, instead of the signal colour or the browser's own blue. A vertical `Slider` or `RangeSlider` follows the theme too. ([#246](https://github.com/monstercameron/GoWebFrameWidgets/issues/246))
- The popup of `MultiSelect` is as wide as its box and starts at the box's edge. It used to take the width of the input behind the chips, about 110 px in a drawer with one chip. ([#248](https://github.com/monstercameron/GoWebFrameWidgets/issues/248))
- A language switch keeps the input of `Combobox`, `MultiSelect` and a searchable `Select` in the document, with its focus and what is typed in it. ([#250](https://github.com/monstercameron/GoWebFrameWidgets/issues/250))

### Fixed

- `SpecSection` with `HeadingWidthEqual` or `HeadingWidthCompact` becomes one column below the split breakpoint, as with the default heading width. It kept two columns on a phone and could make the page scroll sideways. ([#235](https://github.com/monstercameron/GoWebFrameWidgets/issues/235))
- A `StatusPipeline` of two stages is one column on a phone, as one of three is. ([#235](https://github.com/monstercameron/GoWebFrameWidgets/issues/235))
- A `NavRail` with `StickyOffsetZero` or `StickyOffsetWrapped` is as tall as its links where it no longer sticks, on narrow and on short screens, as with the default offset. It scrolled in a box of its own. ([#235](https://github.com/monstercameron/GoWebFrameWidgets/issues/235))
- `Form` with `OnSubmit`: the page no longer freezes when the form is removed while its task starts, finishes or is reset, such as an edit form that a save replaces with the record. The effects of the form's busy state and errors ran while the form held a lock that its own cleanup needs. ([#236](https://github.com/monstercameron/GoWebFrameWidgets/issues/236))
- Form: after a failed save the keyboard focus is no longer lost. The first refused field takes it once the save has let go of the fields, and scrolls into view with its label and message, clear of a sticky bar. Without field errors the focus returns to where it was, or to the submit button, and the message above the fields scrolls into view. If the person has moved the focus on while the save ran, it stays there. ([#237](https://github.com/monstercameron/GoWebFrameWidgets/issues/237))
- Form: a refused radio group takes the focus on its chosen or first option; before, it took none. ([#237](https://github.com/monstercameron/GoWebFrameWidgets/issues/237))
- The `Dialog`, `Drawer`, `CommandPalette` or `Lightbox` that opens last is on top, whatever was mounted first. A dialog in the body of a drawer that is mounted open, or one placed before the drawer on the page, opened under the drawer and its backdrop. ([#240](https://github.com/monstercameron/GoWebFrameWidgets/issues/240))
- A `Dialog`, `Drawer` or `CommandPalette` in the body of another surface works when both are open from the start. The outer one made it inert. ([#240](https://github.com/monstercameron/GoWebFrameWidgets/issues/240))
- The buttons of a toast can be pressed while a dialog or drawer is open. The toast was drawn above it but did not react. ([#240](https://github.com/monstercameron/GoWebFrameWidgets/issues/240))
- A required `RadioGroup` passes axe's `aria-allowed-attr`, and a screen reader is told that the choice is required. ([#242](https://github.com/monstercameron/GoWebFrameWidgets/issues/242))
- A required `CheckboxGroup` or `Fieldset` with an `AriaLabel` is described as required; the label replaced the legend, which was the only place that said so. ([#242](https://github.com/monstercameron/GoWebFrameWidgets/issues/242))
- A kit.Link outside running text can now offer the touch target. Its minimum height had no effect, because the link is inline. ([#244](https://github.com/monstercameron/GoWebFrameWidgets/issues/244))
- `Slider` no longer keeps up to 80 pixels of room for marks above and below its track. Without marks the track follows the label directly; with marks there is room for their text only, on the side where they stand, wrapped labels included. On a finger-operated screen the horizontal track is a full touch target. ([#245](https://github.com/monstercameron/GoWebFrameWidgets/issues/245))
- The marks of a horizontal `RangeSlider` stand above its bar instead of on top of it and the first thumb, the marks of a vertical `Slider` line up with their values, and the marks of a horizontal scale are centred on their values in right-to-left languages, where the last one could fall off a narrow screen. ([#245](https://github.com/monstercameron/GoWebFrameWidgets/issues/245))
- `RadioGroup` and `CheckboxGroup` with `RadioInline` also report in development a computed option `Description` that is empty at first and gets its text later. It was left out without a warning. ([#247](https://github.com/monstercameron/GoWebFrameWidgets/issues/247))
- `MultiSelect` puts **Select visible** and **Clear all** below the box when its container is too narrow for both, whatever the width of the window. The box keeps the full width of the container, and a chip breaks inside a word only when that word is wider than the box. ([#248](https://github.com/monstercameron/GoWebFrameWidgets/issues/248))
- The popup of `MultiSelect` moves with the box when a new chip makes it taller, instead of covering it. ([#248](https://github.com/monstercameron/GoWebFrameWidgets/issues/248))
- The lines of a `Switch` label that wraps start at one edge, as those of `Checkbox` do. They were centred. ([#249](https://github.com/monstercameron/GoWebFrameWidgets/issues/249))
- `Combobox`, `MultiSelect` and a searchable `Select` with `OptionsFn` keep the focus while someone types and the options change. The input stays in the document with its caret, selection and input method composition, and only the rows of the open list are drawn again. Every new list of options used to replace the whole control, so a person who typed "Groceries" got "G". ([#250](https://github.com/monstercameron/GoWebFrameWidgets/issues/250))
- `Combobox` with `AllowCustom` does not store the old label of the chosen option as custom text when that option gets a new label while the field has the focus. ([#250](https://github.com/monstercameron/GoWebFrameWidgets/issues/250))
- Text typed into a server-rendered `Combobox`, `MultiSelect` or searchable `Select` before the client starts is not wiped by new options. ([#250](https://github.com/monstercameron/GoWebFrameWidgets/issues/250))
- `Select` no longer warns in development that `OptionsFn` does not work with `Searchable`. It does. ([#250](https://github.com/monstercameron/GoWebFrameWidgets/issues/250))

## [0.18.0] - 2026-12-22

See the [migration guide](docs/migrations/v0.18.0.md) before you upgrade.

### Breaking

- `widgets.LightboxImage` holds functions now, so two of them can no longer be compared with `==`. ([#217](https://github.com/monstercameron/GoWebFrameWidgets/issues/217))

### Added

- `ConversationOpts.Layout`: with `ConversationPage` the page scrolls instead of a box. The conversation fills the window, a one-line composer that grows with its text sticks to the bottom edge above the safe area, a `BottomBar` and the on-screen keyboard, and following new messages and "Go to latest message" move the page. In a scrolling pane it fills and follows that pane. In an `AppShell`, set `MainPadding` to `PaddingNone` so that nothing is left under the composer. ([#222](https://github.com/monstercameron/GoWebFrameWidgets/issues/222))
- `ConversationOpts.OnSubmit` takes the message and reports whether it was accepted; when it returns false the draft stays. `OnSend` works as before. ([#223](https://github.com/monstercameron/GoWebFrameWidgets/issues/223))
- `ConversationOpts.EnterSends` decides what Enter does in the draft, and Ctrl or Command with Enter always sends. ([#223](https://github.com/monstercameron/GoWebFrameWidgets/issues/223))
- `ConversationMessage` has an `Author`, a `Note` line, and `Actions` and a `Menu` drawn as quiet buttons under the message. `ConversationOpts.OnAction` reports the message and the action. A message that is updated while it streams keeps its buttons and their focus. ([#224](https://github.com/monstercameron/GoWebFrameWidgets/issues/224))
- DataTable: `SubRows` nests rows below rows to any depth, behind a button on each parent, and `ExpandedIDs` and `OnToggle` control and report the open ones. Sorting stays within a parent, a search or filter keeps the rows above a match, pages count top-level rows, and nested rows are indented records on phones. Links, menus and buttons in the rows stay in the tab order. ([#229](https://github.com/monstercameron/GoWebFrameWidgets/issues/229))
- TreeItem: `Href` makes a node a link that can be opened in a new tab, `Detail` adds a quiet second line, and `Trailing` draws read-only content such as an amount at the end of the row. ([#229](https://github.com/monstercameron/GoWebFrameWidgets/issues/229))
- `NodeEditorOpts.Lines`: `EditorLinesDrawn` draws the connections with arrowheads behind the nodes, in the room between them. The lines follow moves, resizes, scrolling, zoom and right-to-left pages, those of the selected node stand out, and they are hidden from screen readers, which have the connection list. ([#221](https://github.com/monstercameron/GoWebFrameWidgets/issues/221))
- `NodeEditorOpts.Compact` shows the nodes in one column in the order of the connections, with ports and moves on the selected node only. ([#221](https://github.com/monstercameron/GoWebFrameWidgets/issues/221))
- `EditorNode.Detail` is a quiet second line under a node's label. ([#221](https://github.com/monstercameron/GoWebFrameWidgets/issues/221))
- `NodeEditorRef.Redo`, and the reactive `CanUndo` and `CanRedo` for a toolbar of your own. ([#221](https://github.com/monstercameron/GoWebFrameWidgets/issues/221))
- `ExpressionEditorOpts.Token` gives the text a chosen variable inserts, such as its bare name; nil keeps `${id}`. ([#220](https://github.com/monstercameron/GoWebFrameWidgets/issues/220))
- `ExpressionEditorOpts.MaxSuggestions` caps the variables shown, keeping the best matches, and a note says how many more there are, in English, Spanish and Arabic. ([#220](https://github.com/monstercameron/GoWebFrameWidgets/issues/220))
- `ExpressionEditorOpts.SuggestEmpty` set to false opens the variables only while a word is typed or with Ctrl+Space; nil shows them from the start, as before. ([#220](https://github.com/monstercameron/GoWebFrameWidgets/issues/220))
- `ExpressionEditorOpts.IdentifiersFn` takes the variables as a getter, so they can change while the editor is open. ([#220](https://github.com/monstercameron/GoWebFrameWidgets/issues/220))
- widgets.CalendarOpts.DayMetaFn is DayMeta for data that changes or arrives after the month is drawn: the count and the accessible name of a day follow what it tracks, in place, so the focus stays on the day or the month button. ([#214](https://github.com/monstercameron/GoWebFrameWidgets/issues/214))
- WeekStart on CalendarOpts, DateRangePickerOpts and PeriodPickerOpts starts the week on any day, such as time.Saturday. Nil keeps today's behaviour, which follows Monday where there is one. ([#215](https://github.com/monstercameron/GoWebFrameWidgets/issues/215))
- ChangeReview: a list of proposed changes, each with its values before and after in words, a checkbox per change, and one button that counts and makes all that are left. A change with a `Problem` is shown and cannot be chosen. ([#225](https://github.com/monstercameron/GoWebFrameWidgets/issues/225))
- Accordion: `Section.ID` is the element ID of the section's button, so `#<ID>` links to it, and `Section.Attrs` adds items to that button, such as an `h.Ref`. ([#216](https://github.com/monstercameron/GoWebFrameWidgets/issues/216))
- `AccordionOpts.Ref` takes an `AccordionRef`, which accordions of a page can share. `Reveal(id)` opens a section, scrolls its heading clear of a sticky bar and focuses it, also when it is called before the page is rendered; in development it reports an ID that no section has. ([#216](https://github.com/monstercameron/GoWebFrameWidgets/issues/216))
- `AccordionOpts.ExpandedIDs` and `OnChangeIDs` control and report the open sections by `Section.ID`. A section that a filter takes out is open again when it comes back. ([#216](https://github.com/monstercameron/GoWebFrameWidgets/issues/216))
- `Step.Done` says from outside whether a step of a `Stepper` is completed: the step is marked and read as completed on the server render and after a reload, and in a linear stepper it opens the steps after it. When it turns false again those steps close and the open step stays open. ([#218](https://github.com/monstercameron/GoWebFrameWidgets/issues/218))
- `StepperOpts.Compact` shows "Step 2 of 5: Accounts" and the number completed on a button in place of the list of steps, on narrow containers (`StepperCompactNarrow`) or always (`StepperCompactAlways`). The button opens the same list, with the current step and the completed ones named to a screen reader. In en, es and ar. ([#218](https://github.com/monstercameron/GoWebFrameWidgets/issues/218))
- `charts.SankeyOpts.FormatValue` formats the values in the tooltip, the announcement and the data table, as `BarOpts.FormatValue` does. Unset, they are numbers for the locale, as before. ([#230](https://github.com/monstercameron/GoWebFrameWidgets/issues/230))
- `charts.SankeyNode.Slot` pins a node and the links that leave it to palette colour 1 to 8, as `Values.Slot` does. Zero picks one no other node holds, and a value outside the range is reported in development. ([#230](https://github.com/monstercameron/GoWebFrameWidgets/issues/230))
- `MatrixTableOpts.Numeric` draws tabular figures aligned to the end, and `Align` sets where the period headings and cells sit. ([#231](https://github.com/monstercameron/GoWebFrameWidgets/issues/231))
- `MatrixRow.Total` marks a row that adds up the rows above it: sorting leaves it in place, and it is drawn like a table footer. ([#219](https://github.com/monstercameron/GoWebFrameWidgets/issues/219))
- `MatrixTableOpts.Summary` adds one more column after the periods, for a sum. It sorts and takes the keyboard as a period does, and is the last step on phones. ([#219](https://github.com/monstercameron/GoWebFrameWidgets/issues/219))
- `MatrixTableOpts.SortByValue` sorts by `MatrixCell.Sort`, an `int64` such as an amount in cents, instead of the texts, and `Unsorted` draws plain headings and keeps the rows in their order. ([#219](https://github.com/monstercameron/GoWebFrameWidgets/issues/219))
- `NavRailOpts.GroupsFn` takes the groups as a getter, for destinations that depend on data. Groups and items are kept by ID (`NavGroup.ID` is new), so the focus and the rail's scroll position survive adding, renaming, reordering and removing other items, and a changed label, address, icon or badge shows at once. When the focused item goes away, the focus goes to the next one, or the one before. A group without items is not drawn. ([#226](https://github.com/monstercameron/GoWebFrameWidgets/issues/226))
- `kit.ImageOpts.Preview` shows a picture from the person's own device (`h.PreviewURL`) in the usual frame, crop box and fit, and keeps its place while there is no URL yet. The application's handler needs `app.WithImagePreviews()`. ([#217](https://github.com/monstercameron/GoWebFrameWidgets/issues/217))
- `LightboxImage.Load` and `GalleryImage.Load` fetch a picture from the device when the viewer shows or preloads it, instead of `Src`. The viewer cancels the call and revokes the URL when the picture is no longer needed, and an error shows the usual failure text. `ThumbPreview` on both is the small copy, and a lightbox `Trigger` for such a picture is a button. ([#217](https://github.com/monstercameron/GoWebFrameWidgets/issues/217))

### Changed

- Every message of a `Conversation` shows who wrote it and its article has that name: `Author`, or "You", "Assistant" or "System" by `Role`. Remove an author line that you draw in `Render`. ([#224](https://github.com/monstercameron/GoWebFrameWidgets/issues/224))
- `Conversation` shows Stop only while `Busy`, or without `Busy` while a message has the status `ConversationStreaming`, and after Send instead of before it. When it leaves with the focus, the focus goes to the text field, or on a touch screen to the messages. ([#223](https://github.com/monstercameron/GoWebFrameWidgets/issues/223))
- Enter in a `Conversation` makes a new line on a touch screen, whose keyboard has no Shift+Enter. Set `EnterSends` to `rx.Const(true)` to send with it as before. ([#223](https://github.com/monstercameron/GoWebFrameWidgets/issues/223))
- `ExpressionEditor` offers its variables as one listbox in place of a row of buttons, so tests and styles that look for buttons need a change. The field keeps the focus: while a word is typed the arrow keys highlight a match and Enter inserts it, with nothing highlighted Enter is a new line, and Ctrl+Space highlights the first match instead of focusing it. The list is one tab stop, and a variable's description is visible text rather than a tooltip. ([#220](https://github.com/monstercameron/GoWebFrameWidgets/issues/220))
- The message `wg.calendar.events` moved from widgets.Catalog to widgets.Plurals. An application that translates it itself gives its plural forms in `i18n.Catalog.Plurals`; one that has not merged widgets.Plurals reads the built-in English, Spanish and Arabic forms. ([#215](https://github.com/monstercameron/GoWebFrameWidgets/issues/215))
- `RadioGroup` and `CheckboxGroup` with `RadioStack`, the default, draw an option's `Description` below its label and read it with the option; only `RadioCards` did. Options that already carry a description, also in a `Form`'s radio field, now show it: remove it to keep the old look. `RadioInline` has no room for descriptions, and a development build says so. ([#227](https://github.com/monstercameron/GoWebFrameWidgets/issues/227))
- The minimum framework and CLI version is GoWebFrameWerks v1.16.0, for `h.PreviewURL`. ([#217](https://github.com/monstercameron/GoWebFrameWidgets/issues/217))
- `NodeEditor` has a Redo button beside Undo. ([#221](https://github.com/monstercameron/GoWebFrameWidgets/issues/221))
- `NodeEditor` names a connection by its two nodes instead of its ID ("Remove connection from Monthly total to Preview"), and by the ports too when two connections join the same nodes; the visible text of the button is "Remove connection". The connection list shows the labels of the ports instead of their IDs. ([#221](https://github.com/monstercameron/GoWebFrameWidgets/issues/221))

### Fixed

- The "Go to latest message" button of a `Conversation` is hidden while the latest message is in view, and hands its focus on when it goes. ([#222](https://github.com/monstercameron/GoWebFrameWidgets/issues/222))
- `Conversation` no longer sends a draft of only white space, and its scrolling messages take the keyboard focus, so they scroll with the arrow keys in every browser. ([#223](https://github.com/monstercameron/GoWebFrameWidgets/issues/223))
- Table and DataTable with `OnRowClick`: Enter on a link, button or menu inside a row activates that control. The row took the key and the control did nothing. As with the mouse, following a link or pressing a button this way can also run `OnRowClick`; stop the event in the cell where it must not. ([#229](https://github.com/monstercameron/GoWebFrameWidgets/issues/229))
- The nodes of a `NodeEditor` no longer overlap in a narrow window or beyond the fourth column: a column is at least `--fw-size-editor-node` wide and the graph scrolls inside its box. The lists of nodes and connections no longer keep the browser's indent. ([#221](https://github.com/monstercameron/GoWebFrameWidgets/issues/221))
- `NodeEditor` can connect from a node that has an input and an output with the same ID. ([#221](https://github.com/monstercameron/GoWebFrameWidgets/issues/221))
- `MatrixTable` warns in development when `Periods` has more than twelve entries, which it cuts, when an ID is missing or used twice, and when it has no name. ([#219](https://github.com/monstercameron/GoWebFrameWidgets/issues/219))
- `ImageGallery` is a `role="group"` instead of a `region` landmark, so several on a page no longer fill the landmark list or fail axe's `landmark-unique`. A test or script that finds a gallery by `role="region"` must look for `group`. ([#233](https://github.com/monstercameron/GoWebFrameWidgets/issues/233))
- `ExpressionEditor` replaces the whole word at the caret with the chosen variable, also a word without a `$`: `inc` became `inc${income}`. ([#220](https://github.com/monstercameron/GoWebFrameWidgets/issues/220))
- Calendar names a day with one event "1 event" instead of "1 events", and uses the plural forms of Spanish and Arabic. ([#215](https://github.com/monstercameron/GoWebFrameWidgets/issues/215))
- A computed label (`kit.Fn`) in CalendarDayMeta keeps the accessible name of its day up to date instead of being read once. ([#214](https://github.com/monstercameron/GoWebFrameWidgets/issues/214))
- Accordion with `KeepOne` and `Multiple`: a write to `Expanded` that replaces the open section closes the old one. It stayed open. ([#216](https://github.com/monstercameron/GoWebFrameWidgets/issues/216))
- Accordion: a section button that a link or the arrow keys reach is no longer hidden behind a sticky bar. ([#216](https://github.com/monstercameron/GoWebFrameWidgets/issues/216))
- Menu, ContextMenu, Menubar, SplitButton and SelectionBar: an entry with a submenu is no longer indented in a menu where no entry has an icon or a check. Each nested panel is judged by its own entries. ([#228](https://github.com/monstercameron/GoWebFrameWidgets/issues/228))
- The open step of a linear `Stepper` is no longer marked `aria-disabled` when `Value` opened it before the steps ahead of it were completed, and Back works from there; it did nothing. ([#218](https://github.com/monstercameron/GoWebFrameWidgets/issues/218))
- `charts.Sankey` no longer cuts off the labels of the first and last nodes in right-to-left locales. ([#230](https://github.com/monstercameron/GoWebFrameWidgets/issues/230))
- `MatrixTable` cells stand under their column heading whatever the row labels say: the heading and every row share one set of columns. The widest label sets the name column, and one wider than `--fw-size-col-name` wraps. ([#231](https://github.com/monstercameron/GoWebFrameWidgets/issues/231))
- `MatrixTable` row labels scroll under the heading instead of over it, the period headings scroll under the corner, cells no longer show through the heading of the current period, and `MatrixCell.Detail` meets AA contrast on that period's tint. ([#231](https://github.com/monstercameron/GoWebFrameWidgets/issues/231))
- `RadioGroup` and `CheckboxGroup`: an option with a description is named after its label only, so a screen reader reads the description once, and tests find the option by its label. A live option without a description no longer points at an empty one. ([#234](https://github.com/monstercameron/GoWebFrameWidgets/issues/234))
- The mark of an option in `RadioGroup` and `CheckboxGroup` keeps its size beside a text that wraps; it was squeezed to a narrow oval. ([#234](https://github.com/monstercameron/GoWebFrameWidgets/issues/234))
- `ImageGallery` crops its thumbnails with the default `Fit` instead of stretching them. ([#232](https://github.com/monstercameron/GoWebFrameWidgets/issues/232))

## [0.17.0] - 2026-12-22

See the [migration guide](docs/migrations/v0.17.0.md). Most apps need no change.

### Added

- widgets.PeriodPickerOpts.Layout: PeriodInline draws previous, the period and next on one line; the period opens the presets and custom range in a popover, or is plain text when there is nothing to choose. PeriodStacked, the default, is unchanged. ([#198](https://github.com/monstercameron/GoWebFrameWidgets/issues/198))
- widgets.PeriodPickerOpts.FormatPeriod formats the whole period in words, such as "March 2026", in both layouts, in place of the date range. ([#198](https://github.com/monstercameron/GoWebFrameWidgets/issues/198))
- widgets.MatrixCell: a MatrixTable value with Text, a muted Detail line, a Tone that also draws a glyph, and a Label read in place of Text when the two differ. MatrixRow.Cells carries them and takes precedence over Values. ([#199](https://github.com/monstercameron/GoWebFrameWidgets/issues/199))
- widgets.MatrixPeriod.Current marks the period in progress: its header gets aria-current="date" and its column is tinted. ([#199](https://github.com/monstercameron/GoWebFrameWidgets/issues/199))
- widgets.DashboardFlow lays Panel tiles out by order and width (DashboardQuarter, DashboardHalf, DashboardFull) instead of by row and column, so reading order, tab order and phones follow the order given. Tiles are keyed by ID: moving, hiding or adding one keeps the other tiles' content, state and focus, and a tile that holds the focus keeps it when it moves. Fill gives the last tile of each row the room that is left. ([#200](https://github.com/monstercameron/GoWebFrameWidgets/issues/200))
- SortableListOpts.MoveButtons adds a "Move up" and a "Move down" button beside each handle, so an item can be moved with single presses (WCAG 2.5.7). A button at an end of the list is aria-disabled, and a move that reaches the end hands the focus to the row's other button. UpLabel and DownLabel replace the default names, which name the item in English, Spanish and Arabic. ([#201](https://github.com/monstercameron/GoWebFrameWidgets/issues/201))
- SortableListOpts.ItemsFn takes the order as a getter and keys the rows by Key, so the focused handle or button and the live region survive a new order, also one that arrives after OnMove. A grab under way follows its item when the order changes. ([#201](https://github.com/monstercameron/GoWebFrameWidgets/issues/201))
- A drag in a SortableList near the top or bottom edge scrolls the nearest scrolling container, or the window, so an item can be dragged to the far end of a list longer than its container. ([#201](https://github.com/monstercameron/GoWebFrameWidgets/issues/201))
- RecordRow: `Href` makes the title a link (a path in the app goes through the router) and `OnOpen` a button that looks like it; the row stays inert and the target covers the row's text, at least the touch target on a coarse pointer ([#202](https://github.com/monstercameron/GoWebFrameWidgets/issues/202))
- RecordRow: `MetadataTone` and `MetadataToneFn` colour the metadata line and put the tone's icon before it; muted while unset ([#203](https://github.com/monstercameron/GoWebFrameWidgets/issues/203))
- Form: `Field.Fold` on a `FieldHeading` folds the fields up to the next heading under a button with `aria-expanded`; folded fields keep their values and are still validated, and a rejected one (control, validation, `OnSubmit` or an error-summary link) opens its fold before it takes focus. `Field.FoldOpen` controls and reports the state. ([#204](https://github.com/monstercameron/GoWebFrameWidgets/issues/204))
- `FilterBar` has a `FilterBarFolded` preset: the search field stays beside a button named with the number of facets on ("Filters, 2 on", in en, es and ar), and the facets open in a drawer. The search applies on its own and leaves the drawer's draft alone; `Live` applies each facet change at once. ([#205](https://github.com/monstercameron/GoWebFrameWidgets/issues/205))
- `FilterFacet.Single` allows one value, and `FilterFacet.Control` edits a facet with a select or a combobox (chips with type-ahead when it takes several values). Every control has a way back to no value. ([#205](https://github.com/monstercameron/GoWebFrameWidgets/issues/205))
- `FilterBarOpts.ActiveView`, `OnSaveView` and `OnForgetView` mark the saved view in use, save the current state under a trimmed, non-empty name, and forget a view with a button named after it. ([#205](https://github.com/monstercameron/GoWebFrameWidgets/issues/205))
- SelectionBar: a bar for the chosen rows of any list, with a live count, Select all, buttons and menus, Escape to close, and `Fixed` to sit at the bottom edge on phones above the safe area and any BottomBar ([#206](https://github.com/monstercameron/GoWebFrameWidgets/issues/206))
- RecordRow: `SelectKey`, `Selected` and `Selecting` show a checkbox in the leading slot while a SelectionBar is open ([#206](https://github.com/monstercameron/GoWebFrameWidgets/issues/206))
- `BoardOpts.Lane` shows one lane at a time below the medium breakpoint, chosen by a switch that names each lane and its card count; all lanes stay in the move menu, and after a move the board stays on the lane and the focus goes to the next card. ([#207](https://github.com/monstercameron/GoWebFrameWidgets/issues/207))
- `LegendInline` for `Line` and `Area` names each line at its end with its series name and the `FormatY` value of its last point that is not missing. The plot keeps room for the labels (mirrored in right-to-left locales), labels that would overlap are moved apart and kept inside the plot, and the chart falls back to `LegendTop` where they do not fit or with more than four series. Other charts treat it as `LegendAuto`, with a development warning. ([#208](https://github.com/monstercameron/GoWebFrameWidgets/issues/208))
- `FormatXFull` on `Line`, `Area`, `Scatter`, `Combo` and `RangeBand` formats x in the tooltip, the announcement and the data table, while `FormatX` keeps the axis. With only `FormatX` set it serves both, as before. ([#209](https://github.com/monstercameron/GoWebFrameWidgets/issues/209))
- `BottomBarItem.Leading` draws an icon of your own, such as an SVG, in place of `Icon`, as `NavItem.Leading` does in a `NavRail`. ([#210](https://github.com/monstercameron/GoWebFrameWidgets/issues/210))

### Changed

- With `XScale: XTime`, the tooltip, announcement and data table of `Line`, `Area`, `Scatter`, `Combo`, `RangeBand` and `Candlestick` leave the time out when every point is at midnight UTC, so a month or day series reads "Jul 1, 2026" rather than "Jul 1, 2026, 12:00 AM". ([#209](https://github.com/monstercameron/GoWebFrameWidgets/issues/209))

### Fixed

- `AppShell` with `NarrowSideDrawer` no longer has `Side` in the page twice while the drawer is open: the hidden column leaves the page when the drawer opens and returns on a wide screen. ([#211](https://github.com/monstercameron/GoWebFrameWidgets/issues/211))
- `NavBar` is `--fw-size-bar` high with its bottom border included. It was one border taller, so a page with a `NavRail` beside it always scrolled by a pixel. ([#212](https://github.com/monstercameron/GoWebFrameWidgets/issues/212))

## [0.16.0] - 2026-12-21

See the [migration guide](docs/migrations/v0.16.0.md) before you upgrade.

### Breaking

- Overriding `--fw-red` through Config.Tokens no longer changes the danger colour. Danger, errors and the current mark read `--fw-signal` now, so set Config.Signal or override `--fw-signal`; `--fw-red` only sets the palette colour that charts use. ([#144](https://github.com/monstercameron/GoWebFrameWidgets/issues/144))
- widgets.NavBar: Common.AriaLabel now names the bar's navigation landmark, not the brand link; use NavBarOpts.BrandLabel for the brand link's name. ([#148](https://github.com/monstercameron/GoWebFrameWidgets/issues/148))
- ds.Config.Tokens panics for a `--fw-bp-*` breakpoint. Set it in Config.Breakpoints, which also moves the media queries. ([#154](https://github.com/monstercameron/GoWebFrameWidgets/issues/154))
- widgets.ImageGallery's viewer no longer crops pictures and no longer uses the gallery's Fit; Fit now only sets the grid thumbnails. ([#173](https://github.com/monstercameron/GoWebFrameWidgets/issues/173))

### Added

- NavBarOpts.ScrollSpy marks the section being read with aria-current="location", drawn as the current page is, for the links whose #fragment names a section of the page. ([#139](https://github.com/monstercameron/GoWebFrameWidgets/issues/139))
- widgets.ModeToggle.Root wraps a page so the mode switch recolours it: it sets data-theme from the mode in effect and paints the background, text, colour scheme and body font. ([#140](https://github.com/monstercameron/GoWebFrameWidgets/issues/140))
- ds.Config.Extra declares application tokens, emitted in every colour mode and read with Config.ValueIn. ([#142](https://github.com/monstercameron/GoWebFrameWidgets/issues/142))
- `--fw-yellow` (a fill in light mode) and `--fw-yellow-ink`, with ink at 4.5:1 on yellow in all three modes. ([#142](https://github.com/monstercameron/GoWebFrameWidgets/issues/142))
- Tokens `--fw-weight-brand` (default 600) and `--fw-text-brand-narrow` (default 1.3125rem, used below the split) style the NavBar brand; set them through ds.Config.Tokens, for example a weight of 400 for a single-weight display face. ([#143](https://github.com/monstercameron/GoWebFrameWidgets/issues/143))
- `--fw-signal` is a themed role token, red by default, for danger, errors, required marks, the slider fill and the current-page mark. ([#144](https://github.com/monstercameron/GoWebFrameWidgets/issues/144))
- widgets.NavBarOpts.CurrentMark chooses how the current NavBar link is marked: NavMarkBar (the default inset bar), NavMarkUnderline (under the label) or NavMarkNone (bold and full colour, no drawn mark). ([#145](https://github.com/monstercameron/GoWebFrameWidgets/issues/145))
- widgets.NavLink.External draws the same new-tab arrow and spoken "(opens in a new tab)" hint as kit.Link; NavLink.NoMark drops the arrow and keeps the hint. ([#146](https://github.com/monstercameron/GoWebFrameWidgets/issues/146))
- kit.NewTabMark and kit.NewTabHint, the shared arrow and hint of kit.Link and widgets.NavBar. ([#146](https://github.com/monstercameron/GoWebFrameWidgets/issues/146))
- kit.Motion.Trigger: MotionInView plays a preset once, when the element first enters the viewport. Content below the fold is held back only by the running client, and never where reduced motion is on or IntersectionObserver is missing. ([#147](https://github.com/monstercameron/GoWebFrameWidgets/issues/147))
- kit.Motion.Stagger plays a preset on a component's direct children one after another, 80 ms apart and capped at eight steps. It works on Stack, Grid and Container, and on a component that marks its wrapper with data-motion-items. ([#147](https://github.com/monstercameron/GoWebFrameWidgets/issues/147))
- kit.Motion.Lift raises a linked card or image on hover and keyboard focus, with reduced motion respected. It works without a Preset. ([#147](https://github.com/monstercameron/GoWebFrameWidgets/issues/147))
- kit.MotionSettle scales an image in from `--fw-scale-settle`. ([#147](https://github.com/monstercameron/GoWebFrameWidgets/issues/147))
- widgets.NavBarOpts.BrandLabel: an explicit accessible name for the brand link. ([#148](https://github.com/monstercameron/GoWebFrameWidgets/issues/148))
- widgets.SkipLink, a skip-to-content link that works without JavaScript and moves focus to its target once the client runs. ([#149](https://github.com/monstercameron/GoWebFrameWidgets/issues/149))
- kit.DisclosureOpts.Quiet shows the summary as text under a hairline, with no box, background or body inline padding. ([#150](https://github.com/monstercameron/GoWebFrameWidgets/issues/150))
- widgets.NavLink.Attrs adds attributes to a NavBar link, such as lang and hreflang. ([#151](https://github.com/monstercameron/GoWebFrameWidgets/issues/151))
- widgets.NavLink.Show (NavShowNarrow, NavShowWide) shows a NavBar link only below or only at and above the split width where the bar folds. ([#151](https://github.com/monstercameron/GoWebFrameWidgets/issues/151))
- widgets.LanguageSwitch: the locales of an app, each named in its own language, with lang, hreflang, aria-current and a list, menu or select variant. ([#152](https://github.com/monstercameron/GoWebFrameWidgets/issues/152))
- widgets.MenuEntry.Attrs: extra attributes of a menu row, such as lang and dir. ([#152](https://github.com/monstercameron/GoWebFrameWidgets/issues/152))
- kit.Image shows a picture lazily, with its box reserved from Width and Height. Priority gives the picture above the fold high fetch priority, and loads a lone picture eagerly. ([#153](https://github.com/monstercameron/GoWebFrameWidgets/issues/153))
- kit.Image takes a DarkSrc that shows in dark and contrast modes by the nearest data-theme, with only the shown picture downloaded; NarrowSrc gives phones their own crop, Widths builds a srcset, and DimInDark darkens a picture in dark mode. ([#153](https://github.com/monstercameron/GoWebFrameWidgets/issues/153))
- kit.Image crops to a named Aspect (square, 4-3, 3-2, 16-9, 16-10) from the `--fw-ratio-*` tokens, with Fit and Position; the development build warns on a missing Alt or size and on more than one Priority picture. ([#153](https://github.com/monstercameron/GoWebFrameWidgets/issues/153))
- ds.Config.Breakpoints sets the widths at which the layout changes (SM, MD, LG, XL, XXL, Short, Split); the media queries of the components follow it. It is process-wide: Config.Globals sets it, once, at start-up. ([#154](https://github.com/monstercameron/GoWebFrameWidgets/issues/154))
- widgets.StackOpts.FillNarrow stacks a row into full-width children below the medium breakpoint, centred buttons included. ([#155](https://github.com/monstercameron/GoWebFrameWidgets/issues/155))
- widgets/glyph: glyph package with Symbol, Opts, Globals and the Navigation set (menu, close, chevron, arrow-right, external, home, search). ([#157](https://github.com/monstercameron/GoWebFrameWidgets/issues/157))
- widgets/glyph/all: opt-in catalogue (All, In, Describe, Names, Lookup, Categories, Globals). ([#157](https://github.com/monstercameron/GoWebFrameWidgets/issues/157))
- widgets.NavLink.Trailing: optional glyph drawn after the label, hidden from assistive technology. ([#157](https://github.com/monstercameron/GoWebFrameWidgets/issues/157))
- ds: `--fw-glyph-*` and `--fw-duration-glyph-*` tokens, with a Glyph lab and tokens page section. ([#157](https://github.com/monstercameron/GoWebFrameWidgets/issues/157))
- widgets/glyph: the Actions, Status, Display, Communication, Media, Code and Files sets, 47 glyphs in all, each with an animation of its own. ([#158](https://github.com/monstercameron/GoWebFrameWidgets/issues/158), [#159](https://github.com/monstercameron/GoWebFrameWidgets/issues/159), [#160](https://github.com/monstercameron/GoWebFrameWidgets/issues/160), [#161](https://github.com/monstercameron/GoWebFrameWidgets/issues/161), [#162](https://github.com/monstercameron/GoWebFrameWidgets/issues/162), [#163](https://github.com/monstercameron/GoWebFrameWidgets/issues/163), [#164](https://github.com/monstercameron/GoWebFrameWidgets/issues/164))
- `widgets.ModeToggleOpts.Cookie`: mirrors the explicit colour mode into a cookie (Path=/, one year, SameSite=Lax, Secure on https), so the server can render it on the first response. Following the system removes it. ([#165](https://github.com/monstercameron/GoWebFrameWidgets/issues/165))
- `widgets.WithMode(ctx, mode)` seeds a server render's colour mode, and `widgets.ModeFromRequest(r, cookie, modes...)` reads it from the cookie or the Sec-CH-Prefers-Color-Scheme hint. Server-only file (`!js`). ([#165](https://github.com/monstercameron/GoWebFrameWidgets/issues/165))
- `ds.Globals` paints the document element (`:root`) with the background, text colour and colour scheme of the page's mode, keyed on the `data-theme` that `ModeToggle.Root` renders. ([#165](https://github.com/monstercameron/GoWebFrameWidgets/issues/165))
- ds.SetWarnSink routes development warnings to your own function until the returned restore runs; ds.Warnings lists the messages collected so far. ([#167](https://github.com/monstercameron/GoWebFrameWidgets/issues/167))
- ds/dstest.FailOnWarnings(t) reports every design-system warning as a test error, for tests that render widgets. ([#167](https://github.com/monstercameron/GoWebFrameWidgets/issues/167))
- kit.Description renders text for screen readers only and returns the aria-describedby attribute that points an element at it. ([#169](https://github.com/monstercameron/GoWebFrameWidgets/issues/169))
- widgets.ModeToggleOpts.OnLoad reports the stored colour mode once in the browser after hydration. ([#170](https://github.com/monstercameron/GoWebFrameWidgets/issues/170))
- kit.NewTextSelection and TextFieldOpts.Selection give a single-line or Multiline TextField a handle for its caret and selected text: Range, Text, Insert, Wrap, SetRange and Focus, so a toolbar can insert or wrap text at the caret. Edits respect MaxLength, ReadOnly and Disabled, fire OnInput as typing does, and join the browser's undo stack. ([#172](https://github.com/monstercameron/GoWebFrameWidgets/issues/172))
- TextFieldOpts.TabIndents on a Multiline field makes Tab insert a tab or indent every selected line, Shift+Tab outdent, and Escape then Tab leave the field, so the keyboard is never trapped; the field tells screen readers how to leave it. ([#172](https://github.com/monstercameron/GoWebFrameWidgets/issues/172))
- widgets.NewLightbox: a full-screen picture viewer that any number of triggers on a page can open, with swipe, keys, preloading, a thumbnail placeholder and focus return. ([#173](https://github.com/monstercameron/GoWebFrameWidgets/issues/173))
- widgets.Lightbox.Trigger: a link to the full-size picture that opens the viewer, and still opens the picture before the client loads. ([#173](https://github.com/monstercameron/GoWebFrameWidgets/issues/173))
- widgets.LightboxImage, with Thumb, SrcSet, Alt, Caption, Width and Height. ([#173](https://github.com/monstercameron/GoWebFrameWidgets/issues/173))
- widgets.GalleryImage.Thumb: a smaller source for the gallery grid; the viewer loads Src. ([#173](https://github.com/monstercameron/GoWebFrameWidgets/issues/173))
- CodeBlock takes pre-tokenised `Lines` (of `CodeToken`) and a `Tokenize` hook, and colours token classes with `--fw-code-*` tokens in light, dark and contrast modes. ([#175](https://github.com/monstercameron/GoWebFrameWidgets/issues/175))
- CodeBlock accepts chroma and Pygments short class names such as "k" and "nf", mapped to its classes. ([#175](https://github.com/monstercameron/GoWebFrameWidgets/issues/175))
- CodeBlock `Marked` highlights one-based lines with a start-edge bar and an announced "Marked line"; `Title` names the block in its header. ([#175](https://github.com/monstercameron/GoWebFrameWidgets/issues/175))
- widgets.Video plays a file with the browser's own player: captions as WebVTT tracks, a poster, a download link as fallback, and 16:9, 9:16, 1:1 or 4:3 frames. A 9:16 frame is limited in height so it fits the viewport. ([#176](https://github.com/monstercameron/GoWebFrameWidgets/issues/176))
- widgets.Embed plays a YouTube or Vimeo video behind a facade. The page makes no request to the provider until the reader presses play; then the provider's player replaces the link and takes focus. Modifier clicks still open the watch page. ([#176](https://github.com/monstercameron/GoWebFrameWidgets/issues/176))
- Tokens `--fw-ratio-9-16`, `--fw-size-video-fit` and `--fw-size-play`. ([#176](https://github.com/monstercameron/GoWebFrameWidgets/issues/176))
- kit.ButtonOpts.HrefFn and kit.LinkOpts.HrefFn: a destination that follows state on the same element; an empty string renders a disabled link. ([#178](https://github.com/monstercameron/GoWebFrameWidgets/issues/178))
- widgets.BottomBar: a phone navigation bar of up to five destinations, fixed to the bottom edge below the medium width, with AppShellOpts.BottomBar to place it and the page clearing it through `--w-bottom-bar-space`. ([#179](https://github.com/monstercameron/GoWebFrameWidgets/issues/179))
- kit: MeterOpts.Target draws a decorative tick on the bar at a value, and MeterOpts.TargetText describes it under the bar. ([#180](https://github.com/monstercameron/GoWebFrameWidgets/issues/180))
- charts: ShareBar, a thin strip that shows how a whole divides into parts, with a legend list of each part's name, value and whole percentage, and optional buttons that report the picked part's ID. ([#181](https://github.com/monstercameron/GoWebFrameWidgets/issues/181))
- widgets.ShowMore shows the first Limit items of a collection with a button that opens the rest in place. ([#182](https://github.com/monstercameron/GoWebFrameWidgets/issues/182))
- ListOpts and IndexListOpts take Limit, MoreLabel, LessLabel, Open and OnToggle, so a list can show its first rows with a Show more button. ([#182](https://github.com/monstercameron/GoWebFrameWidgets/issues/182))
- widgets.NewSectionNav: an on-this-page index beside the content, or a row on a phone. Its links work before the client loads, and the link of the section being read is marked with `aria-current="location"`, in the window or in a pane. ([#183](https://github.com/monstercameron/GoWebFrameWidgets/issues/183))
- widgets.NewBackToTop, a button that appears after a long list has been scrolled, in the window or in a pane, and moves focus back to the top: Top marks the start of the content, Node or Button renders the control. ([#184](https://github.com/monstercameron/GoWebFrameWidgets/issues/184))
- kit: RelativeTime shows how long ago or how far ahead a moment is, in the current locale, and keeps it current with one timer. ([#185](https://github.com/monstercameron/GoWebFrameWidgets/issues/185))
- `widgets.NewSpotlight` points at a control that is already on the page: `Target` marks the control, `Point` scrolls to it, rings it and shows a note, `Clear` and `Current` reset and read it, and `Note` renders the status region once in the shell. Nothing is covered or blocked, and focus stays where it is. ([#186](https://github.com/monstercameron/GoWebFrameWidgets/issues/186))
- CurrencyField accepts `Evaluate`, which turns a typed sum such as 12+8.50 into an amount. A preview shows the answer under the field, and Enter or blur replaces the text with it. ([#187](https://github.com/monstercameron/GoWebFrameWidgets/issues/187))
- CurrencyField `InputMode` sets the keyboard hint; it defaults to `text` when `Evaluate` is set. ([#187](https://github.com/monstercameron/GoWebFrameWidgets/issues/187))
- NodeEditor takes ReadOnly (rx.Getter[bool]): the graph shows at full contrast and can be panned, zoomed and selected, but cannot be moved, connected, removed or undone, and its editing controls are not rendered. ([#188](https://github.com/monstercameron/GoWebFrameWidgets/issues/188))
- FlowSteps draws a linear flow as an ordered list with a line between steps and optional link text on each line; each step names its kind (start, action, condition or end) in the text and has its own outline. ([#188](https://github.com/monstercameron/GoWebFrameWidgets/issues/188))
- Calendar takes WeekContent, a summary for each week in an eighth column (headed by WeekLabel), which moves under its week as a full-width line on phones. ([#189](https://github.com/monstercameron/GoWebFrameWidgets/issues/189))
- ds.Bind applies a Config to an element and follows it as it changes, so an app can let people pick the accent, corners, density and fonts while it runs. A configuration that is not valid is not applied. ([#190](https://github.com/monstercameron/GoWebFrameWidgets/issues/190))
- ds.Config.Validate returns an error for bad colours, names and values instead of panicking, and ds.Config.Equal lets a signal hold a Config. ([#190](https://github.com/monstercameron/GoWebFrameWidgets/issues/190))
- `NavItem.Leading` draws an icon of your own, such as an SVG, for a `NavRail` destination, and a collapsed rail narrows to it. ([#191](https://github.com/monstercameron/GoWebFrameWidgets/issues/191))
- `AppShellOpts.HideSideTrigger` leaves out the side drawer button under the header, for an app that opens the drawer through `SideOpen`. ([#193](https://github.com/monstercameron/GoWebFrameWidgets/issues/193))
- `SurfaceOpts.BeforeClose` can keep a dialog or drawer open when the person tries to close it, and is told why: `CloseByEscape`, `CloseByOutside`, `CloseByButton` or `CloseByAction`. ([#195](https://github.com/monstercameron/GoWebFrameWidgets/issues/195))
- `SurfaceOpts.InitialFocus` starts a dialog or drawer in a control of its `Body`. ([#195](https://github.com/monstercameron/GoWebFrameWidgets/issues/195))
- `DrawerOpts.NarrowEdge` puts a drawer on another edge below the medium breakpoint, and an open one moves there with its contents. ([#195](https://github.com/monstercameron/GoWebFrameWidgets/issues/195))
- `RecordList` puts `RecordRow`s in a list with a rule between two rows and none after the last. ([#196](https://github.com/monstercameron/GoWebFrameWidgets/issues/196))

### Changed

- The showcase shell fills the dynamic viewport height (100dvh) rather than 100vh, through the Root that ModeToggle now provides. ([#140](https://github.com/monstercameron/GoWebFrameWidgets/issues/140))
- ds.Config.Tokens panics for a non-stock name and its message now points to Config.Extra. ([#142](https://github.com/monstercameron/GoWebFrameWidgets/issues/142))
- Config.Accent sets the role tokens `--fw-blue`, `--fw-cyan-hi`, `--fw-focus` and `--fw-accent-tint` and no longer rewrites the palette colour `--fw-cobalt`. ([#144](https://github.com/monstercameron/GoWebFrameWidgets/issues/144))
- Config.Signal sets the role token `--fw-signal` and no longer rewrites the palette colour `--fw-red`, so chart series keep their red. ([#144](https://github.com/monstercameron/GoWebFrameWidgets/issues/144))
- widgets.NavBar: `--fw-shadow-current` remains the token that restyles the current-link bar; it is now documented as the supported override. ([#145](https://github.com/monstercameron/GoWebFrameWidgets/issues/145))
- kit.Motion warns in development when Trigger or Stagger is set without a Preset. ([#147](https://github.com/monstercameron/GoWebFrameWidgets/issues/147))
- widgets.AppShell skip link is now an anchor to its main landmark, so it works before the client loads. ([#149](https://github.com/monstercameron/GoWebFrameWidgets/issues/149))
- NavBar links no longer draw over the brand: when they do not fit beside it they wrap onto a row of their own, and below the split they keep their scrolling row. ([#154](https://github.com/monstercameron/GoWebFrameWidgets/issues/154))
- An image given Width and Height now takes the aspect ratio its CSS sets, not its height attribute, so the image gallery keeps its ratio in narrow columns. ([#156](https://github.com/monstercameron/GoWebFrameWidgets/issues/156))
- `ModeToggle` accessible names use the lower-case mode name in running text (`wg.mode.<mode>.inline`); the visible labels stay capitalised. ([#165](https://github.com/monstercameron/GoWebFrameWidgets/issues/165))
- `public/base.css` no longer carries the `html:has(...)` colour-scheme rule; `ds.Globals` replaces it, and the shell no longer sets `data-shell`. ([#165](https://github.com/monstercameron/GoWebFrameWidgets/issues/165))
- widgets.ModeToggle OnChange is documented as firing for the visitor's choices only. ([#170](https://github.com/monstercameron/GoWebFrameWidgets/issues/170))
- widgets.ImageGallery opens its pictures in the Lightbox: full-viewport, dark, whole pictures at their own shape, swipe and preloading. ([#173](https://github.com/monstercameron/GoWebFrameWidgets/issues/173))
- CodeBlock empty lines keep their height, its code stays left to right in right-to-left pages, and highlighted lines use a code background instead of the accent tint. ([#175](https://github.com/monstercameron/GoWebFrameWidgets/issues/175))
- CodeBlock no longer draws a glyph in the marked line's text, so selecting and copying a block gives only its code. ([#175](https://github.com/monstercameron/GoWebFrameWidgets/issues/175))
- Charts give series palette slots in order: a keyed series takes the next free colour and keeps it as series come, go and reorder, instead of a hash of its key. Existing keyed charts change colour. Series.Slot and Values.Slot (1 to 8) pin a colour, and a bar's hatch pattern now follows its series rather than its category. ([#177](https://github.com/monstercameron/GoWebFrameWidgets/issues/177))
- kit.ButtonOpts and kit.LinkOpts warn when both Href and HrefFn are set; HrefFn wins. ([#178](https://github.com/monstercameron/GoWebFrameWidgets/issues/178))
- `NavRail` and `BottomBar` mark the current item with `--fw-bar-accent`, as `NavBar` does. Its default is unchanged. ([#194](https://github.com/monstercameron/GoWebFrameWidgets/issues/194))

### Fixed

- A NavBar link to a #fragment on the current page is no longer marked current just because its path matches; every section link on a one-page site was drawn as the current page. ([#139](https://github.com/monstercameron/GoWebFrameWidgets/issues/139))
- A Heatmap at phone width shows every column label that fits, not only the first, and its colour key stays inside the chart: the end values stack above the ramp when they do not fit beside it. ([#141](https://github.com/monstercameron/GoWebFrameWidgets/issues/141))
- widgets.NavBar: a brand with text is named by its visible text, not the translated "Home", so spoken and visible labels match (WCAG 2.5.3). ([#148](https://github.com/monstercameron/GoWebFrameWidgets/issues/148))
- widgets.NavBar: NavLink.ID is rendered on the link, and the duplicate-ID warning no longer asks for IDs on links that have none. ([#151](https://github.com/monstercameron/GoWebFrameWidgets/issues/151))
- The showcase server serves /image-gallery/, so the sample pictures no longer fail to load in the production build. ([#153](https://github.com/monstercameron/GoWebFrameWidgets/issues/153))
- ds.Globals and Config.Globals reset the document: no body margin, images kept within their column, and in-page links clear a sticky bar. The rules sit in the reset layer, so an application rule overrides them. ([#156](https://github.com/monstercameron/GoWebFrameWidgets/issues/156))
- A server-rendered `ModeToggle` no longer reads or writes the process-wide storage when a mode is seeded with `WithMode`. ([#165](https://github.com/monstercameron/GoWebFrameWidgets/issues/165))
- widgets.NavBar: Escape closes the narrow disclosure menu when focus is on its menu button as well as in the menu, and focus returns to the button; Escape with the menu closed is passed on. ([#166](https://github.com/monstercameron/GoWebFrameWidgets/issues/166))
- A full URL on kit.Link without External now says how to fix it: set External for a new tab, or Target: kit.LinkSelf to keep it in this tab. ([#168](https://github.com/monstercameron/GoWebFrameWidgets/issues/168))
- A text field prefix, suffix or reveal button no longer wraps mid-word; the input gives up the room instead. ([#171](https://github.com/monstercameron/GoWebFrameWidgets/issues/171))
- A button Badge whose text is empty is hidden instead of drawn as an empty pill, and returns when the text comes back. ([#174](https://github.com/monstercameron/GoWebFrameWidgets/issues/174))
- CodeBlock no longer draws an empty line after every line of code. ([#175](https://github.com/monstercameron/GoWebFrameWidgets/issues/175))
- The previous, next and submenu arrows of Calendar, DateRangePicker, Carousel, Menu, Pagination and the picture viewer point the right way in right-to-left languages.
- The pan buttons and Fit graph of `NodeEditor` crashed the page. A pan button moves the canvas by one step, and Fit graph goes back to the start of the graph. ([#188](https://github.com/monstercameron/GoWebFrameWidgets/issues/188))
- A popover, menu or other popup no longer opens off the edge of the page under reduced motion. In Arabic it happened nearly every time after the first.
- `CloseOnOutside` closes a dialog or drawer, and a press beside the `CommandPalette` closes it. The page was made inert with the backdrop in it, so the press reached nothing. ([#195](https://github.com/monstercameron/GoWebFrameWidgets/issues/195))
- A dialog that opens over another dialog or drawer takes focus, keys and presses. It stayed inert when it was on the page before the first one opened. ([#195](https://github.com/monstercameron/GoWebFrameWidgets/issues/195))
- `Drawer` renders a `<div role="dialog">`, not an `<aside>`, which does not allow that role. ([#192](https://github.com/monstercameron/GoWebFrameWidgets/issues/192))

## [0.15.3] - 2026-12-20

### Fixed

- Rating now shares keyboard navigation, clearing, live symbols and accessible state between integer and fractional values. Decimal steps match external values such as 0.3. A fractional signal works on its own.
- The Rating lab shows the callback for the selected mode. The README installs the kit package so a fresh module also gets the framework checksums.

## [0.15.2] - 2026-12-20

### Fixed

- Money, Rating, RangeSlider and PinInput now expose the requested `Common.ID` and honor an explicit accessible name. Existing input and star IDs stay the same. Rating and RangeSlider also apply `Common.Attrs` to the group.

## [0.15.1] - 2026-12-20

### Changed

- The [README](README.md) now starts with the live labs and a working balance example. Find detailed recipes in the [component guide](docs/components.md) and build instructions in [Contributing](CONTRIBUTING.md).
- This release packages the merged v0.15.0 components and interaction animations. The component APIs are unchanged.

## [0.15.0] - 2026-12-20

### Breaking

- Use keyed `kit.MoneyOpts` literals. Positional literals need updating for the optional live amount getter.
- Pass a framework `css.Rule` to `kit.SizedSheet`. Use `css.Decls` for a declaration list. The kit and widgets now use the same rule API for sizing, hover and narrow layouts.
- The minimum framework and CLI version is v1.11.0. Menus use native radio roles and trigger IDs. Text selection now uses the portable framework API.
- `widgets.Form[T]` requires a `validate.TypedForm[T]` model. Bind controls with `FormField[T]`. The public `FormState` map and its constructor have been removed. `OnSubmit` now receives a cancellable context and the whole record, including hidden and disabled values.
- Removed `ds.SX`, `ds.Decl`, `ds.Attr` and `ds.Hover`. Pass `css.Decls` to `css.Style`, `css.AttrSel` or `css.Hover`. Put base sheets before overriding declarations. See the [migration guide](docs/migrations/v0.15.0.md).
- Use keyed option literals. Additional render callbacks on `widgets.ListItem` and `widgets.Description` require comparing IDs or application data instead of entire values.

### Fixed

- Disabled disclosures ignore pointer and keyboard activation.
- Disabled carousels stop advancing. Slides share a single row during fades, and stat lamps flash only after a change.
- Vertical cards size their body to its content instead of reserving a column width as height.
- Disclosure now transitions the native body on open and close. Accordion, Tree and Panel follow intrinsic content height. Searchable popup exits are inert, and menu positioning stays separate from movement.
- Money and Link now visibly scale and slide when a motion preset is selected. Moving entrances reveal their content earlier, and replaying an empty Toaster preview shows a sample notification.
- Spinner and Skeleton keep a localized loading message when their label becomes blank. StatusPipeline falls back to the supplied accessible name or a translated group name.
- Menubar skips disabled triggers, restores a single enabled tab stop and follows the reading direction for horizontal navigation. Toolbar and Menubar now set their container ID only once.
- ImportWizard edits keyed rows and updates summary counts in blocks. Load a batch with `state.SetRows(rows)` and observe a single row with `state.Row(t, id)`. The lab includes a 10,000-row sample.
- ReviewQueue now displays the same record it stages after keyboard or touch navigation. Saving preserves unstaged choices. Use `FormatValue` for custom value labels. Confirmation resets if the decisions change.
- Field error text uses the high-contrast rose token so it remains legible on alternate panel backgrounds in light and dark themes.
- ImportWizard validates edited cells through `ValidateCell`, separates excluded duplicates from invalid rows and locks canceled or committed drafts. Finish sends one independent snapshot. `StepperOpts.AdvanceDisabled` blocks Continue or Finish while keeping Back available.
- FilterBar returns focus to search after removing a filter or resetting. Clearing the query emits one change. Active counts and removal labels follow the current language. Compact mode preserves pending edits and emits exactly one apply or cancel event.
- FileDrop clears stale application selections on rejected replacements, keeps keyboard focus and isolates local clears from other pickers.
- UploadQueue accepts drops, validates once, enforces retained file limits and protects retries from late transfer callbacks. Pass the started `UploadItem` to `SetProgress` and `Finish` and use `Items(t)` for a reactive snapshot.
- FileField announces rejected files and restores keyboard focus. Clearing a picker leaves other pickers sharing its reset signal alone. The lab includes a CSV validator.
- DateField now checks fractional seconds, equivalent time bounds and ISO week steps around the epoch. Validation runs once per commit.
- Calendar jumps directly to a controlled month, updates the month after keyboard navigation and translates mounted agenda items. Read-only dates cannot be cleared.
- DateRangePicker exposes only accepted dates as selected and translates pending errors. PeriodPicker steps rolling windows from their reference day, restores the editor on cancellation and announces the committed interval once.
- MultiSelect keeps its filter when tabbing to Select visible. Disabled controls and pending or failed searches cannot add a batch. Selections keep their labels across filtered results.
- Combobox and MultiSelect keep dismissed results closed after a refresh. Hidden suggestions cannot become active or commit during loading or failure. Both labs now respond to loading and error changes.
- Link preserves hash routes in new tabs, retains safe relationships and exposes the localized new-tab hint once. Downloads keep their file URL.
- Kbd exposes one reactive name for a shortcut. Use `kit.Chord` to parse literal plus keys in a sequence and apply platform modifier styles to every step.
- Correcting an incomplete numeric draft now clears its parse error without marking an untouched field as touched.
- The labs use valid menu placements, translated group headings and the same option defaults as their generated examples. Table resize callbacks require controlled widths.
- Board now supports controlled regrouping with focus retention, pointer capture, a destination menu and immutable moves for undo.
- ExpressionEditor restores Unicode selections on undo and redo, completes identifiers by keyboard and cancels superseded preview requests.
- NodeEditor refreshes ports and inspector content after restore and announces keyboard connection outcomes in the current locale.
- StatusPipeline names each live region and the retry demo updates only the transport stage.
- RangeSlider keeps decimal steps, locked intervals and conflicting gap constraints inside the available scale.
- Searchable selects retain the focused draft during a dynamic refresh and drop disabled or missing active options. Required selects expose native validity.
- FileDrop now reports the original file positions and reasons for rejected batches. The lab includes a CSV validator.
- Table and DataTable footers receive live typed rows for the requested totals scope. The demos calculate totals and include the footer in the announced row count.
- Combo keeps its horizontal scale stable when a series containing the first or last timestamp is hidden.
- The 10,000-bill examples use localized bill headings and amounts in place of the gauge and millimetre labels.
- Column resize controls apply the declared minimum and maximum widths to keyboard steps, pointer drags and the range announced to assistive technology.
- Table and DataTable update both spacer heights on every window change. Keyboard navigation keeps the target row visible beneath sticky headings, and paged windows announce logical row indexes across pages.
- Keyed table edits reuse the row order and recheck a block of facet values. Editing a price no longer rebuilds the entire status filter.
- Conversation follows streamed turns within the transcript. Scrolling back pauses updates to the scroll position. The latest action resumes following.
- MatrixTable keeps row, column and value labels together and offers a translated single-period view on phones.
- Masked inputs preserve the caret during edits and composition, skip separators on deletion and submit the canonical value.
- Board moves use the final position. Node editor snapshots restore connections. Import mapping rejects duplicate targets.
- Long lab previews stay reachable on short screens. Nested menus remain within the viewport and selecting a leaf closes the menu once.
- Reveal, clear and custom text actions have separate hit areas in both reading directions. Search ignores Enter and Escape during composition. Rejected button activations suppress native submission and link navigation.
- Changing a rule field rebuilds incompatible operand controls. Expression completions follow the caret when editing the middle of a draft.
- Side navigation references its actual dialog. Split panes, submenu keys, icons and table resizing follow the reading direction. Sparse width maps support resizing every column.
- Sankey now uses the shared reactive chart renderer, keyboard navigation and accessible table. `OnActivate` distinguishes explicit actions from focus changes.
- Currency fields scale fractional digits correctly, reject misplaced grouping and accept Arabic decimal and grouping marks. The preview follows the exact minor-unit value.
- The reporting period follows live language changes. Discarding a memo restores the last saved text in the editor lab.
- Named checkboxes and switches participate in native form submission and reset. Switch labels can appear on either side of the track.
- Typed forms submit the bound record directly, clear stale number errors after correction, and preserve field-specific server messages.
- Lab snippets now compile as consumer Go across more than 2,800 configurations, with typed menu callbacks, correct field values and self-contained chart data.

### Added

- State-driven motion for selections, validation, panels, transfers, sorting, charts and other interactive content through `kit.Common.Motion`. Use `kit.MoneyOpts.ValueFn` for exact reactive amounts. Use keyed option literals when upgrading.
- All control, widget and chart labs expose six motion presets, speed selection and replay. Use `kit.Common.Motion` to configure the same behavior in Go, including popup transitions and keyed lists.
- Exact minor-unit `CurrencyField` and `Money`, plus `DurationField`, `MaskedInput`, `SignaturePad` and `TimeZoneSelect`.
- Forms with custom renderers and cancellable submission.
- Keyed and windowed tables, column sizing, controlled filtering, `MatrixTable`, `DataGrid`, `FilterBar` and `RecordRow`.
- `Board`, `SortableList`, `DashboardGrid`, `NodeEditor`, `Conversation`, `ImageGallery`, `Icon` and `StatusPipeline`.
- `PeriodPicker`, `TreeSelect`, `TransferList`, `SplitButton`, `TokenField`, `RuleBuilder`, `ExpressionEditor`, `EditablePanel`, `Repeater`, `UploadQueue`, `ImportWizard` and `ReviewQueue`.
- `Sankey`, `Treemap`, `RangeBand`, `BoxPlot`, `Candlestick`, `Combo` and `Waterfall` charts with data examples and API references.
- Coverage and Wasm size reports with previous-release comparisons.
- `kit.Disclosure` now supports controlled state, eager/lazy-once/dispose-on-close body mounting and logical indicator placement. `kit.Fieldset` adds typed grid columns, spacing and span wrappers.
- A Layouts page with six live examples, including a landing page, adjustable spacing and width, and copyable Go in English, Spanish and Arabic.
- `widgets.Grid` and `GridItem` with container-based column counts, spans, full rows and a widget lab.
- Dialogs can target an action for initial focus and arrange footer actions; top and bottom drawers have compact, tall and full viewport-bounded height presets.
- A [component roadmap](docs/component-roadmap.md) and links to the tracking issues below each catalogue index.
- `widgets.EmptyState` adds start alignment and responsive side-by-side layout; Badge supports anchored counts and accessible removal names; Avatar supports explicit fallbacks, image errors and background tones.
- `widgets.AvatarGroup` composes stable member avatars, overflow counts and an optional accessible member popover.

### Changed

- Controls and widgets now give more feedback on hover, press, selection, expansion and focus. State transitions follow the motion preference and use the theme's timings.

## [0.14.0] - 2026-12-20

### Added
- `kit.FileField` and `widgets.FileDrop` accept a multipart field `Name` and an `OnFiles` callback with the ordered selection. Existing `OnChange` callbacks still receive the count.
- `widgets.VirtualList` provides windowed rendering, keyboard navigation, type-ahead, controlled selection and activation. The lab includes a 10,000-item example.
- `kit.NumberFieldOpts.RawValue` and `OnInput` preserve edits and report clearing and stepping. `kit.SelectOpts.Clearable` adds a reset button. The Select lab now demonstrates reactive options.
- `widgets.AppShellOpts.Embedded` lets a shell fit inside an existing page without adding another main landmark.
- Chromium checks exercise the release build in all three themes and languages, with keyboard interactions, mobile accessibility scans and four viewport widths.

### Changed
- GoWebFrameWerks and the fw CLI now require v1.7.0. Semantic HTML builders and checked CSS declarations replace the corresponding workarounds.
- Showcase builds report artifact sizes without enforcing size or startup targets.
- Filtered links defer unmatched previews until first use. Later searches preserve preview state. The lab index derives constructor names without generating sample code for every entry.
- Tables cache filtering, sorting and pagination. Selection changes no longer rescan the dataset. Bulk actions preserve off-page selections and removed keys are pruned.
- Form submission includes only declared, visible, enabled fields. Reset restores initial values and field defaults. Optional numbers distinguish incomplete edits from clearing.
- English fallback catalogues load once on first use.

### Fixed
- Clipboard writes start inside the click handler. Lab buttons report success only after the browser accepts the write.
- Context menus track disabled state, size and accessible names. Pointer selection uses the corrected framework dismissal handling.
- Tables refresh text, custom cells, accessible labels and callbacks when a row changes under an existing key. Facets recover when values disappear.
- Searchable selects and comboboxes follow external resets. Dynamic options refresh labels, disabled state and attributes even when values are reused.
- Disabled links, actions, trees, charts and hover cards respect interaction locks. Targeted local buttons retain their destination when enabled.
- Toast replacement refreshes content and actions, including shared manager updates. Dismissal, eviction, timeout and cleanup release retained callbacks.
- Trees, tabs and steppers preserve navigation state across language changes. Tree search uses current labels.
- Chart legends support more than 64 series and recover from data changes. Charts retain source indexes, sparklines expose real caption targets, and numeric axes and bins guard against stalled iteration.
- Carousel controls, stat descriptions, validation messages, page headings and scrollable code samples have accessible targets and semantics. The showcase includes the current-page shadow description in every locale, a site icon and corrected examples.

### Breaking
- `ds.Decl` and `ds.SX` now reject unknown CSS properties and malformed declarations. Use `css.RawDecl` for properties outside the framework table.

## [0.13.0] - 2026-12-20

The GoWebFrameWerks restaurant demo is built on this library, and the options
it needed are now here. The Controls, Widgets and Charts pages can be searched
and filtered, and dialogs build their contents only when they open.

### Added
- Search and category filter on the Controls, Widgets and Charts pages: a search field at the top of the sidebar matches a component's Go name, title, category and every option field (so `OnChange` or `Href` finds each component that has it), words combine, case and accents are ignored. Categories are now on controls (actions, text and values, choice, selection, range, display) and charts (trend, comparison, part of whole, distribution, single value) as on widgets.
- The query and category are kept in the URL (`?q=table&kind=data`), so a filtered view can be linked and back and forward work. `/` focuses the search, Escape clears it, a polite live region announces the count (for example "12 of 56 widgets shown") once typing pauses, and an empty state offers Clear search. Filtering hides sections and index entries without rebuilding them, so previews keep their state.
- `pages.Plurals`: the page plural messages; merge them with `kit.Plurals` as `ui` does.
- `widgets.StatItem.Note` (a caption under the figure) and `Attrs` (extra attributes of the cell, such as a test id). `StatGrid` now has two columns on phones whatever `Columns` is, and long figures wrap, so a figure such as $1.3M no longer clips at 375 px. The StatGrid lab has Strip, Kind and lamp, and Note switches.
- `widgets.MenuEntry.Radio`: one choice of an exclusive group, such as the language or the theme, is a `menuitemradio` with `aria-checked` and a dot as its mark, where a checkable entry is a `menuitemcheckbox` with a tick. Set it on every entry of the group; the Menu and ContextMenu labs have an Exclusive choice switch (FRAMEWORK_ERRORS FW-024).
- `kit.ButtonOpts.Leading` and `widgets.Action.Leading`: an icon drawn by the caller, such as an SVG, in place of `Icon`. `ButtonOpts.Href` and `widgets.Action.Href` navigate inside the app through the router.
- `kit.SelectOpts.OptionsFn`: the option list, read again when it changes while the select is on screen. `Option.Attrs` and `Tab.Attrs` add attributes to one option or tab, such as a test id.
- `widgets.CardOpts.HeaderActions`: buttons at the far end of the card's title row, such as Add.
- `widgets.ToasterOpts.Manager` shares an application's toast manager, and `ItemAttrs` adds attributes to every toast; `--fw-inset-toast` sets the toast inset.
- `ds.DensityTouch`: the density for tablets and point-of-sale screens used with a finger.
- `widgets.Action.Form` (submit a form by its id) and `Attrs`, `widgets.MenuEntry.Leading`, and `EmptyOpts.Leading` for an icon drawn by the caller.

### Changed
- A dialog or drawer builds its body when it opens, not when the page renders.
- The Widgets page count line is now the plural "N of M widgets shown" (`wb.shown`); `wb.count` is gone.

### Fixed
- The Arabic chart hint no longer embeds English key names.

## [0.12.0] - 2026-12-19

The GoWebFrameWerks showcase site is now built from this library, and looks
exactly as it did. Everything it needed is a new option here, so any
application can have the same instrument-panel look.

### Added
- `kit.ButtonOpts.Flat` and `kit.Outline`: the flat instrument-panel button, with no shadow and a hover that recolours the fill, and an outline-only variant.
- `kit.LinkOpts.Inherit` (a link takes the size of the text around it) and `NoMark` (an external link without the drawn arrow).
- `widgets.ModeToggleOpts.Bar`: the quiet outlined top-bar button with a drawn half-disc.
- `widgets.CopyFieldOpts.Note`: the line shown after a copy.
- `widgets.StatGridOpts.Strip` and `StatItem.Kind`, `Lamp` and `Lit`: a one-row instrument strip with change lamps.
- `widgets.TableOpts.Ruled` and `NoHead`, `Column.RowHeader`, `Look` and `NoWrap`, and the `Look` values `LookFigure`, `LookSoft`, `LookIndex`, `LookCode`, `LookNumber`, `LookStrong` and `LookKey`: the ruled inspection-report table that stacks into records on a phone.
- `kit.CatalogEN`, `kit.PluralsEN`, `widgets.CatalogEN` and `charts.CatalogEN`: only the English strings, so an English-only program links no other locale's table. The built-in English fallback uses them too.
- `widgets.IndexList`: a ruled list of numbered rows, each one link, with tags in the code face.
- `widgets.GapLinks` and `widgets.FooterLink.NoMark` and `Attrs`.
- Tokens for the above, and the `--fw-text-flow` token: set it to change the type size of layout widgets (`Stack`, `SpecSection`, `Hero`) without changing their controls.

### Changed
- A `Stack` no longer inherits the gap of the `Stack` it sits in.
- `Container` keeps its content width inside the gutters, so a page column is `--fw-size-page-site` wide including them.
- `AppShell` main sets the body type size; `PageHeader` has a 2rem gap below it; `NavBar` actions sit 0.5rem from the links.

## [0.11.0] - 2026-12-19

The library grows from 15 controls and 31 widgets to 27 controls, 55 widgets
and 11 charts, under one set of API rules. Style sheets are built on first use,
so an application pays only for the components it renders: adding the tokens,
a button and a tab bar to an existing app costs about 151 KB, down from 257 KB.

The demo app renders every component at once, so its client grows to 12.77 MiB
raw and 3.03 MiB gzipped (from 9.18 and 2.28). The cost is the three new
workbench pages and the lazy wrappers, not what an application pays.

### Breaking
- Slots are named for their place and button lists `Actions`:
  `CardOpts.Footer`, `PanelOpts.Footer`, `PopoverOpts.Footer` and
  `SurfaceOpts.Footer` are now `Actions`; `PanelOpts.Header` is
  `HeaderActions`; `NavBarOpts.Actions` and `PageHeaderOpts.Actions` are
  `Trailing`; `DrawerOpts.Side` is `Edge` (`widgets.EdgeEnd`, `EdgeStart`,
  `EdgeBottom`, `EdgeTop`).
- `kit.DisclosureOpts.Body` and `kit.FieldsetOpts.Body` are
  `func(context.Context) h.Node`, like every other slot.
- A link has one field: `Route` is gone from `NavLink`, `NavItem` and
  `FooterLink`, and `NavBarOpts.BrandRoute` from `NavBar`. Use `Href`; paths
  inside the app navigate without a reload.
- `charts.Const` is gone (use `rx.Const`), and `charts.Labels` is `kit.Lits`.
- One name for one idea: `TableOpts.Caption` and `DataTableOpts.Caption` are
  `Title`; `GaugeOpts.Caption` is `Engraving`; `Column.Text` is `Value`;
  `StepperOpts.Current` is `Value`; `FileDropOpts.OnFiles` is `OnChange`;
  `CopyFieldOpts.Prompt` and `NoPrompt` are `Sigil` and `NoSigil`;
  `Toast.Message` is `Text`; `Level` is `HeadingLevel` on Card, FeatureGrid,
  Hero, PageHeader and SpecSection.
- `TreeOpts.OnSelect` reports the selected ids in tree order
  (`func(ids []string)`).
- `ui.TopBar` takes a `*widgets.ModeToggle`; `pages.WidgetsPage` owns its
  category filter, and `pages.Filter` and `pages.NewFilter` are gone.
- `pages.ControlsPage` takes the colour mode getter instead of the router
  context, and `pages.ControlLab` is gone: the Controls page shows every control
  at once.
- `ui.TopBar` takes the shell's colour mode as a fifth argument.
- The top bar's `--fw-bar-*` tokens now point at the page palette instead of a
  dark bar.
- The module path is now `github.com/monstercameron/GoWebFrameWidgets` (was
  `gowebframewidgets`). Update import paths.
- The widgets gallery is replaced by the widget library: `widgets.Gallery`,
  `widgets.Filter`, `widgets.NewFilter` and `widgets.Types` are gone.
- `ui.TopBar`'s fifth argument (the colour mode) was added in this release and
  then replaced by the `*widgets.ModeToggle` above.

### Added
- Controls: `SearchField`, `Rating`, `RangeSlider`, `Combobox`, `MultiSelect`,
  `PinInput`, `ToggleGroup`, `CheckboxGroup`, `Chip`, `Link`, `Fieldset` and
  `Kbd`; `kit.NewList`; `TextField.Rows` and `AutoGrow`; `kit.Lits`.
- Widgets: `Container`, `Stack`, `Divider`, `SpecSection`, `PageHeader`,
  `Hero`, `NavBar`, `NewModeToggle`, `Footer`, `AppShell`, `CopyField`,
  `CodeBlock`, `StatGrid`, `FeatureGrid`, `Card`, `Callout`, `Banner`, `List`,
  `Carousel`, `FileDrop`, `DateRangePicker`, `HoverCard`, `NavRail` and the
  generic `DataTable[T]` (sorting, filtering, paging, selection and facets);
  `Table` gains `Stack` and `Column.Facet`.
- A `charts` package: `Line`, `Area`, `Bar`, `Pie`, `Sparkline`, `Scatter`,
  `Gauge`, `Heatmap`, `Histogram`, `Radar` and `Funnel`, each a labelled figure
  with a keyboard path through its points, a data table for screen readers, a
  legend that hides series and patterns in contrast mode; `charts.Catalog` and
  the `--fw-chart-*` tokens.
- A Charts page, and a workbench Widgets page with a category sidebar.
- `ds.Lazy`: component style sheets are built on first use, and a test keeps
  every kit, widgets and charts sheet lazy.
- API rules in AGENTS.md, and a test that checks slot, action and link fields.
- A test that fails when two token tables define the same token.
- `ds.Config` makes the design system configurable per application: accent and
  signal colours (`ds.Accents`, `ds.Signals` presets or any `ds.Pair`), corner
  radius (`ds.CornersSoft`, `ds.CornersRound`), control density
  (`ds.DensityCompact`, `ds.DensityComfortable`), type stacks (`ds.Fonts`,
  `ds.SystemFonts`) and any token by name. `Config.Globals`, `Config.ValueIn`,
  `Config.Overrides`, `ds.Configurable` and `ds.Derived` go with it.
- A workbench Controls page: every control on one page with its live preview,
  parameters, Go code and API table; a sidebar with a live theme playground that
  generates the `ds.Config` code, and an index of the controls.
- A colour mode button in the top bar (light, dark, contrast). The page follows
  the system setting until the visitor picks one, and remembers the choice.
- Self-hosted Barlow and Barlow Condensed fonts, and `public/base.css`, served
  by the app's server (`assets.Public`) and copied into the Pages build.
- Tokens: `--fw-text-lead`, `--fw-tracking-display`, `--fw-space-column`,
  `--fw-line-rule`, `--fw-shadow-current`, `--fw-color-scheme`,
  `--fw-size-viewport` and the grid tracks `--fw-cols-one`, `--fw-cols-bench`,
  `--fw-cols-stats`, `--fw-cols-stats-narrow`.
- A widget library in `widgets`: `Dialog`, `Drawer`, `Popover`, `Tooltip`,
  `CommandPalette`, `Menu`, `ContextMenu`, `Menubar`, `Toolbar`, `Tabs`,
  `Breadcrumbs`, `Pagination`, `Stepper`, `Tree`, `Form`, `Calendar`,
  `TagInput`, `NewToaster`, `Alert`, `Spinner`, `Skeleton`, `EmptyState`,
  `Badge`, `Avatar`, `Table`, `Stat`, `Descriptions`, `Timeline`, `Panel`,
  `SplitPane` and `Accordion`.
- A widget lab on the widgets page, with live parameters, event demos, code to
  copy and an API table for each widget.
- `kit.Fallback`, and `Common.ElementID`, `Common.Themed`, `Common.SizeAttr`,
  `Common.Problems`, `Common.IsDisabled` and `kit.SizedSheet`, for packages that
  build on the kit. `ds.Calm`.
- Tokens for dialog, drawer, popover, palette, table, skeleton, split pane and
  calendar sizes.
- The news ledger is now a drawer, and copying code raises a toast.
- The module can be imported into other GoWebFrameWerks apps with `go get`; see
  "Use it in your app" in the README.
- The kit's own strings fall back to English when an app has not merged
  `kit.Catalog`.
- Development warnings for mistakes that compile but cannot work, written to the
  browser console (and to standard error during server rendering): a control
  with no accessible name, a nil signal, bad or duplicate options, options that
  have no effect together, malformed values, a missing translation and a
  repeated id. `ds.Warn` and `ds.Dev` are public. Production builds contain
  none of it.
- Spanish and Arabic for the Design tokens page, the widgets page and the news
  ledger.
- A page title for each route, following the language.
- `widgets.Catalog`, `pages.Header`.
- `Segmented` has a `Wrap` option that flows the choices onto more rows.
- Event callbacks: `OnInput` and `OnChange` on `TextField`, `ColorField` and
  `Slider`, `OnChange` on `NumberField` and `DateField`, and `OnToggle` on
  `Disclosure`.
- `FRAMEWORK_ERRORS.md`, a log of the framework gaps the project works around,
  with a test that requires an entry for any direct browser access.
- Every control in the lab has event demos: switches for its callbacks and for
  browser events, shown in the event log and in the code to copy.
- Larger touch targets on coarse pointers (`ds.Touch`, `ds.TouchChip`), and the
  `ds.Short` and `ds.TallPhone` breakpoints.
- The `--fw-z-raised` token.

- A static build for GitHub Pages (`cmd/pages`, `fw.pages.json`,
  `scripts/pages.sh`) and a CI workflow that checks every push and publishes
  `main`.
- `ui.NewApp` takes router options.
- Composition rules for controls in AGENTS.md, with tests.
- `ds.Value`, `ds.Duration`, `ds.Pixels` and `ds.Number` read a token from Go.
- Tokens for component sizes, squash and shake motion, delays, opacities,
  breakpoints and ratios, and a "Layout and component sizes" section on the
  Design tokens page.
- A test that fails on any hard-coded design value.

### Changed
- The look follows the GoWebFrameWerks site: a page-coloured top bar with a
  red current-page underline, Barlow type, ruled sections and stat strips.
- Framework and `fw` pinned to GoWebFrameWerks v1.6.29 (from v1.6.2). Top bar links use
  `router.Link`, which is hash-aware, so the `linkPrefix` workaround is gone.
- `--fw-text-display` is larger (`clamp(2.25rem, 5vw, 3.5rem)`), as on the
  framework site.
- The Pages script no longer rewrites asset URLs (the export writes relative
  ones since framework v1.6.12).
- Controls sit together cleanly: fields, buttons and segmented groups share one
  height per size, small controls keep their own width and height in any row,
  column or grid, and labels break instead of overflowing narrow containers.
- A control with no `ID` gets a generated unique one, not one made from its
  label. Set `ID` to find a control from outside.
- The searchable select's popup is positioned by `a11y.PositionOverlay`, so it
  is not clipped by its container and opens upwards near the bottom of the
  window.
- `--fw-anim-pop`, `-rise` and `-fade` fill `backwards`, not `both`.
- No value is written outside the token tables. A few moved onto the existing
  scales: some animation timings shift by up to 20ms, the toast's accent edge is
  3px, and a `ColorField` with no value starts at the ink colour, not black.
- The clipboard, the development warnings, the slider binding and several
  attributes now go through the framework's own APIs (`web/device`, `fwlog`,
  `rx.After` and the typed `h` builders).
- The scaffold's unused demo server call and the `shared` package are gone, so
  the client no longer links `fmt`, `reflect` or `encoding/json`: the
  production build is 6.7 MiB (1.76 MiB gzipped), about 0.46 MiB smaller.
- The layout now works from 320 px to ultrawide: the control preview stays
  pinned on portrait phones, the API table stacks on phones, the control picker
  and filter choices wrap, and the top bar is shorter on phones.

### Fixed
- Keyed rows whose keys need URL escaping no longer crash the server render
  (framework v1.6.28), and numbers rendered on the server match the browser's
  (framework v1.6.29), so charts hydrate without a flash.
- The colour mode survives a reload on every page, and follows
  `prefers-contrast: more` until the visitor picks one.
- Long names in the workbench index wrap instead of being cut off.
- The two Play buttons on the Design tokens page no longer share an id.
- The lab's code no longer comments out a closing brace when a control is
  disabled, and its option lists are valid Go.
- The searchable select shows its current value, and its options change language
  with the page. Text-field suggestions do too.
- The widgets page has a top-level heading.
- A control given no signal no longer crashes the page; it uses one of its own
  and warns.
- A `Slider` with no `Min` and `Max` runs from 0 to 100.
- `RadioGroup` and `Segmented` use `AriaLabel`, which they ignored.
- The Controls page no longer scrolls sideways.
- Contrast colour values on the Design tokens page are no longer cut off.
- The news panel and the filter panel stay on screen on small phones.
- The lab introduction no longer names a left and a right side.

## [0.10.0] - 2026-12-19

First public version.

### Added
- **Design system (`ds`):** token tables for colour, type, space, radius,
  border, shadow, layers and motion in light, dark and high-contrast modes; the
  generated global CSS; breakpoints; shared style primitives.
- **Controls kit (`kit`):** `Button`, `Segmented`, `Checkbox`, `Switch`,
  `RadioGroup`, `Select`, `TextField`, `DateField`, `NumberField`, `Slider`,
  `ColorField`, `FileField`, `Progress`, `Meter` and `Disclosure`, each with
  sizes, reactive disabled state, accessibility text, translated strings and a
  per-control colour mode.
- **Widgets gallery (`widgets`):** dialog, drawer, menu, tooltip, accordion,
  stepper, chips, tree, progress and toast, animated with the framework's
  `anim` package and filterable from the top bar.
- **Pages:** the Design tokens page and the Controls page (the control lab, with
  live parameters, an event log, generated Go code and an API reference).
- English, Spanish and Arabic (right-to-left) translations for the kit, the
  control lab and the top bar.
