# GoWebFrame Widgets

[![CI](https://github.com/monstercameron/GoWebFrameWidgets/actions/workflows/ci.yml/badge.svg)](https://github.com/monstercameron/GoWebFrameWidgets/actions/workflows/ci.yml)

**[Live demo](https://monstercameron.github.io/GoWebFrameWidgets/)** (a WebAssembly
download that includes every lab, code generator and catalogue)

![The widget lab: a table preview beside its parameters](docs/widgets.png)

Build GoWebFrameWerks applications with styled Go components. The development
branch has **33 controls, 83 widgets and 18 charts**. Each example pairs a live
preview with its options and copyable Go. Configure spacing, type and colours
with `ds.Config`. Built-in transitions follow the user's motion preference.

The [live demo](https://monstercameron.github.io/GoWebFrameWidgets/) follows
`main`. The [development pull request](https://github.com/monstercameron/GoWebFrameWidgets/pull/135)
includes additions beyond the published v0.14.0 module. See the
[component roadmap](docs/component-roadmap.md) for the original audit and the
[CashFlux coverage map](docs/cashflux-coverage.md) for application workflows.

- **Design tokens** (`/`): every colour, type, space, radius, shadow and motion
  token in light, dark and high-contrast modes. Click a token to copy it.
- **Controls** (`/controls`): the 33 form and settings controls of `kit`, beside
  a theme playground that writes the `ds.Config` code for what you pick.
- **Widgets** (`/widgets`): the 83 widgets, filterable by kind: overlays,
  navigation, input, feedback, data and layout, including the pieces a whole
  documentation site is made of.
- **Charts** (`/charts`): the 18 SVG charts of `charts`, with data presets.
- **Layouts** (`/layouts`) demonstrates dashboards, card grids, forms,
  sidebars, wrapping filters and a landing page. Change spacing and preview width, then copy
  the composition. `widgets.Grid` fits cards automatically at zero columns.
  Set `Columns` to 1–4 to enable `GridItem.Span`. Use `Full` for a complete
  row. Fixed grids use one track below 30rem and at most two below 48rem,
  measured inside the parent. `widgets.Stack` handles wrapping rows.

The interface supports English, Spanish and Arabic (right to left), keyboard
navigation, reduced motion and light, dark and high-contrast themes.

[Which layer should I use?](docs/choosing-a-layer.md) covers headless models,
styled components, typed forms, keyed data and large lists.

### Migrating existing applications

The development branch removes the `ds.SX`, `ds.Decl`, `ds.Attr` and
`ds.Hover` helpers. Component users can keep using the built-in tokens
and options. For custom sheets, use `css.Style(css.Decls("display: grid"))`.
For controls that follow the kit size tokens, pass a framework rule to
`kit.SizedSheet`, for example `kit.SizedSheet(css.DisplayFlex())`.

Forms now accept a `validate.TypedForm[T]` and submit a record. Remove
`FormState` and initialize the record with your defaults. See the
[invoice example](#widgets) and [migration guide](docs/migrations/unreleased.md) for variant rules,
base-sheet order and changes to option structs.

## Use it in your app

Install the latest tagged module in a GoWebFrameWerks project.

```sh
go get github.com/monstercameron/GoWebFrameWidgets@latest
```

For the unreleased examples, check out the development branch and run the
[local showcase](#getting-started). The module requires Go 1.25 or newer.

Register the global design tokens and the kit message catalogue when creating the app.

```go
import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func NewApp() *app.App {
	bundle := i18n.NewBundle("en")
	bundle.AddCatalog("en", i18n.Catalog{Messages: kit.Catalog("en"), Plurals: kit.Plurals("en")})

	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, rc *router.Context) h.Node {
		name := rx.New("")
		return h.Main(
			kit.TextField(ctx, kit.TextFieldOpts{Label: kit.Lit("Name"), Value: name, Clearable: true}),
			kit.Button(ctx, kit.ButtonOpts{Label: kit.Lit("Save"), OnClick: func() {}}),
		)
	})
	return app.New(mux,
		app.WithGlobalCSS(ds.Globals()...),
		app.WithI18n(i18n.Config{DefaultLocale: "en", Supported: []string{"en"}, Bundle: bundle}))
}
```

- `ds.Globals()` includes a CSS reset and puts the tokens on `:root`. Set
  `data-theme="dark"` or `"contrast"` on any element to re-colour what is in it.
- To make it yours, pass a `ds.Config` instead: accent and signal colours,
  corners, density, fonts and any token by name.
  `app.WithGlobalCSS(ds.Config{Accent: ds.Accents[1].Colour, Corners: ds.CornersSoft}.Globals()...)`.
  The theme playground on the Controls page writes this line for you.
- Catalogues exist for `en`, `es` and `ar`, in `kit`, `widgets` and `charts`.
  Your bundle's other messages are merged, not replaced. Without the catalogue
  the components' own strings show in English.
- Build with `-tags production` to leave the development warnings out.
- The development branch requires GoWebFrameWerks v1.11.0 or newer.

### Motion

Every control, widget and chart accepts `kit.Common.Motion`. The same options
configure interactions and the optional entrance. Choose
`MotionFade`, `MotionScale`, `MotionRise`, `MotionDrop`, `MotionLeft` or
`MotionRight`. Directions describe physical movement. Try **Motion.Preset**
and **Motion.Speed** in a lab, then use **Replay animation** to see the
effect again without rebuilding the preview.

```go
func saveFeedback(ctx context.Context) h.Node {
    saved := rx.New(0)
    return h.Div(
        widgets.Badge(ctx, widgets.BadgeOpts{
            Common: kit.Common{Motion: kit.Motion{
                Preset: kit.MotionRise, Speed: kit.MotionFast, Replay: saved.Get,
            }},
            Label: kit.Lit("Saved"),
        }),
        kit.Button(ctx, kit.ButtonOpts{
            Label: kit.Lit("Simulate save"),
            OnClick: func() { saved.Update(func(n int) int { return n + 1 }) },
        }),
    )
}
```

For a live amount, set `ValueFn` and update the signal. The displayed text
changes immediately. Feedback plays only when the formatted amount changes.

```go
balance := rx.New(kit.Amount{Minor: 1250, Currency: "USD", Scale: 2})
amount := kit.Money(ctx, kit.MoneyOpts{
    Common: kit.Common{Motion: kit.Motion{Preset: kit.MotionRise}},
    ValueFn: balance.Get,
})
```

| Interaction | What moves |
| --- | --- |
| Disclosure, Accordion, Panel, Tree | The body expands to its content height and collapses on close. Disclosure keeps native details and summary behavior. Browsers without `::details-content` use native toggling. |
| Buttons, toolbar actions, split menus | An accepted action moves its label or icon when a preset is selected. Explicit `ClickFX` takes precedence. Toolbar toggles respond to selection and split menus inherit the preset. |
| Checks, switches, segmented controls, ratings | The changed mark, knob or selected option responds. Large or dynamic groups use CSS state feedback to keep observer counts down. |
| Editing and validation | Error messages, reveal buttons, completed codes and committed slider readouts respond. Dragging and typing stay immediate. |
| Popups, menus, tabs, steps, galleries | The opened surface or newly selected content transitions. Nested menus fade on exit to preserve placement. |
| Sorting, paging, transfers, uploads | Feedback targets sort indicators, the selected page, transfer status or the changed upload. |
| Charts | The active overlay responds to pointer and keyboard entry. Legend switches affect their swatches. Gauge uses spring motion for live values. |

An explicit preset also plays on mount. Change `Replay` to repeat the entrance
without replacing the element, losing input or resetting focus. No replay signal
is needed for ordinary interactions. Static layout and content components have
no state changes of their own. Their children handle interactions.

The zero value uses component defaults. `MotionNormal` uses the base duration
for explicit effects. `MotionFast` and `MotionSlow` use the corresponding
tokens. `MotionNone` skips configured interaction effects, entrances, presence
transitions and list reordering. CSS hover, focus and other state cues remain
independent. Reduced motion suppresses new effects and cancels active feedback.
An already running Werks presence transition may finish after the preference
changes ([Werks #119](https://github.com/monstercameron/GoWebFrameWerks/issues/119)).

### Widgets

Widgets come from the `widgets` package and are configured the same way. Their
strings are read with `widgets.Catalog`; merge it beside `kit.Catalog`. Overlays
render into an element with `id="modal-root"`, or at the end of the body.

For an invoice editor, import `validate` and `rx` from GoWebFrameWerks. The save callback receives the record, and the numeric adapter keeps partial edits out of it.

```go
type Invoice struct{ Quantity float64 }

func invoiceEditor(ctx context.Context, saveInvoice func(context.Context, Invoice) error) h.Node {
	model := validate.NewTypedForm(ctx, Invoice{Quantity: 1})
	quantity := validate.RegisterField(model, "quantity", rx.NewLens(
		func(v Invoice) float64 { return v.Quantity },
		func(v *Invoice, n float64) { v.Quantity = n },
	))
	return widgets.Form(ctx, widgets.FormOpts[Invoice]{
		Model: model,
		Fields: []widgets.FormField[Invoice]{{
			Field: widgets.Field{Name: "quantity", Kind: widgets.FieldNumber,
				Label: kit.Lit("Quantity"), Required: true},
			Binding: widgets.BindTypedField(validate.FloatFieldAdapter(quantity)),
		}},
		OnSubmit: func(ctx context.Context, invoice Invoice) error {
			return saveInvoice(ctx, invoice) // application-provided persistence
		},
	})
}
```

| Kind | Widgets |
| --- | --- |
| Overlays | `Dialog`, `Drawer`, `Popover`, `Tooltip`, `HoverCard`, `CommandPalette` |
| Navigation | `NavBar`, `NavRail`, `Tabs`, `Menu`, `ContextMenu`, `Menubar`, `Toolbar`, `Breadcrumbs`, `Pagination`, `Stepper`, `Tree` |
| Input | `Form`, `Calendar`, `DateRangePicker`, `PeriodPicker`, `TagInput`, `TokenField`, `FileDrop`, `CopyField`, `NewModeToggle`, `TreeSelect`, `SplitButton`, `ExpressionEditor`, `RuleBuilder`, `ImportWizard`, `Repeater`, `EditablePanel` |
| Feedback | `NewToaster`, `Alert`, `Banner`, `Callout`, `Spinner`, `Skeleton`, `EmptyState`, `Badge`, `Avatar`, `AvatarGroup`, `Icon`, `StatusPipeline` |
| Data | `DataTable`, `Table`, `List`, `VirtualList`, `Stat`, `StatGrid`, `IndexList`, `Descriptions`, `Timeline`, `CodeBlock`, `Conversation`, `FilterBar`, `ImageGallery`, `MatrixTable`, `DataGrid`, `NodeEditor`, `RecordRow`, `ReviewQueue`, `TransferList`, `UploadQueue` |
| Layout | `AppShell`, `Container`, `Stack`, `Grid`, `Hero`, `PageHeader`, `SpecSection`, `Card`, `FeatureGrid`, `Carousel`, `Panel`, `SplitPane`, `Accordion`, `Divider`, `Footer`, `DashboardGrid`, `Board`, `SortableList` |

The controls in `kit` are `Button`, `Link`, `TextField` (single line or growing
text area), `SearchField`, `NumberField`, `DateField`, `ColorField`,
`FileField`, `Select`, `Combobox`, `MultiSelect`, `Checkbox`,
`CheckboxGroup`, `RadioGroup`, `Switch`, `Segmented`, `ToggleGroup`, `Chip`,
`Slider`, `RangeSlider`, `Rating`, `PinInput`, `Fieldset`, `Disclosure`,
`Progress`, `Meter`, `Kbd`, `MaskedInput`, `DurationField`, `CurrencyField`,
`Money`, `SignaturePad` and `TimeZoneSelect`.

For remote suggestions in `Combobox` and `MultiSelect`, publish current results
through `OptionsFn` and discard responses to older queries. Set `Filter: true`
when the server already filters. Loading or failed results cannot be selected.
`AllowCustom` still accepts typed text on Enter or blur. Escape restores the
committed choice. In `MultiSelect`, the query stays visible when you tab to
**Select visible**. That action adds enabled matches in order up to `Max` and
calls `OnChange` once if the selection changes.

`DateField` treats a local date and time as wall-clock text. For time and
local datetime inputs, `Step` is in seconds and defaults to one minute.
Use `"0.5"` for half seconds or `"any"` to allow arbitrary steps. A rejected
edit stays in the input while `Value` retains the last accepted value.

`Calendar.Month` changes the visible month independently of the selection.
`DateRangePicker` counts both endpoints and keeps the first pick pending if
the second would cross an excluded day. For reports, `PeriodPicker` steps
the preset reference day and emits a complete period. Cancelling a custom
edit restores the committed dates without reloading the report.

For a multi-step shortcut, use `Steps: []kit.KbdStep{kit.Chord("Ctrl++", zoomLabel), kit.Chord("P", printLabel)}`.
Each label can follow the locale. `AriaLabel` or `Label` on the whole shortcut
overrides the individual step names. Use `LinkBlank` for a new tab and
`Download` for a file. In hash mode, internal destinations keep their route
prefix and downloads keep their file URL.

### Building a page

Start with `Container` and `Stack`. Add a dismissible `Banner`, a `Hero` with
an action and a visual, then a `FeatureGrid` of cards. The landing example
on `/layouts` shows the composition at multiple widths using stock tokens.

Use `MenuOpts.TriggerID` for a menu button and `Common.ID` for its wrapper.
Keep those IDs unique. Use `ContextMenuOpts.TriggerID` for a context target
and `BarMenu.TriggerID` for each menubar command. The widget owns the
trigger ID, `aria-controls`, `aria-expanded` and panel `aria-labelledby`
relationship. Leave those attributes out of `Common.Attrs`.

Use `widgets.Form[T]` for records and filter drafts. Supply a
`validate.TypedForm[T]` model and bind each editable field with
`widgets.BindTypedField`. `OnSubmit(ctx, record)` runs outside the DOM event
handler. Reset or navigation cancels the save context. Hidden and disabled
controls skip validation, but their values remain in the record. Choose a
dedicated record type that contains only data the server should receive.

### Boards and editors

For a controlled `Board[T]`, pass `LanesFn: lanes.Get` and a stable `Key` that
is unique across all lanes. A new snapshot remounts the cards, so keep
editable card state in your model. Pass the same `Active` signal when
regrouping to restore focus by card ID. Use `AllowMove` to guard destinations
for drag, keyboard and menu moves. Save the old snapshot for undo.

```go
// initial is []widgets.BoardLane[Task]. Each Task has a string ID.
lanes := rx.NewEqual(initial, nil)
key := func(t Task) string { return t.ID }
var previous []widgets.BoardLane[Task]
onMove := func(move widgets.BoardMove) {
    before := lanes.Peek()
    if next, ok := widgets.ApplyBoardMove(before, key, move); ok {
        previous = before
        lanes.Set(next)
    }
}
undo := func() {
    if previous != nil {
        lanes.Set(previous)
        previous = nil
    }
}
```

On a move handle, press Space, use the arrows to pick a destination and
press Enter to move or Escape to cancel. The **Move to** menu appends a card
to another lane. `ToIndex` is the final zero-based position after removal.

In `ExpressionEditor`, Ctrl+Space focuses a matching identifier and Enter
completes it. Supply diagnostic ranges as UTF-8 byte offsets. The editor
converts them to browser selection offsets and restores selections on undo
and redo. Set `Debounce` to delay `Preview(ctx, draft)`. Honor `ctx.Done()`
during expensive work. Editing or unmounting cancels the request and late
results are discarded. The application owns evaluation.

`NodeEditor` supports keyboard connections and an inspector for selecting
nodes and removing edges. Save the graph with `NodeEditorRef.Snapshot()`
and reopen it with `Restore`. For independent processing stages, give each
`StatusPipeline` stage its own state and local retry action. If the
group label becomes blank, the pipeline uses `Common.AriaLabel` and then
the localized "Stage status". `Spinner` and `Skeleton` use the localized
"Loading" whenever their label is blank, including during reactive updates.

### Large lists and controlled fields

`VirtualList` renders a window of fixed-height, single-line options. Supply a
unique ID without whitespace for each item. Pass `Rows` and `Overscan` to
change the defaults of six visible rows and three extra rows on each side.

```go
items := rx.NewKeyedListEqual(rows, func(r widgets.ListItem) string { return r.ID }, nil)
selection := rx.New("")
list := widgets.VirtualList(ctx, widgets.VirtualListOpts{
    Label: kit.Lit("Instruments"), Items: items, Selected: selection,
    OnActivate: func(id string) { openInstrument(id) },
})
```

Arrow keys, Home, End, Page Up, Page Down and type-ahead move focus. Space
selects. Enter selects and activates. For sortable columns use `DataTable`.
Filtering and paging retain selected IDs. Removing a row removes its selection.

For a large table, keep a keyed source and mount a fixed-height window.
With `bills` of type `[]Bill` and a string `ID` on each bill, the setup is

```go
key := func(b Bill) string { return b.ID }
rows := rx.NewKeyedListEqual(bills, key, nil)
table := widgets.DataTable(ctx, widgets.DataTableOpts[Bill]{
    Title: kit.Lit("Bill history"),
    Source: widgets.KeyedTableRows(rows, key, func(id string) string { return id }),
    WindowRows: 20, Overscan: 4,
    Columns: []widgets.Column[Bill]{
        {ID: "id", Title: kit.Lit("Bill"), Value: key, Sortable: true},
    },
})
```

Set `WindowRows` to limit the viewport and `Overscan` to mount extra rows on
each side. The window uses a sticky header and fixed-height, single-line
rows even on phones. `RowHeight` defaults to the touch target token. With
`PageSize` set, scrolling and Home/End stay within the current page while
assistive technology gets row numbers across the full filtered result.
Use pagination alone for wrapping content or `DataGrid` for cell editing.

Keyed tables reuse row identities when scrolling. A price edit can refresh
the price cell without rebuilding an unrelated status filter. Changing the
query, sort or facet can still scan the full source. See the
[10,000-bill benchmarks](docs/measurement-matrix.md#keyed-table-updates).

### Table totals

Set `TotalsScope` to `widgets.TotalsAll` (the default), `widgets.TotalsMatched`
(after search and facets) or `widgets.TotalsPage` (after paging). Scrolling a
window leaves the total unchanged. A footer can iterate `footer.Rows(t)`
for custom calculations. For additive values, `SumColumn` caches partial
sums so a keyed edit touches only a block of rows.

```go
type Charge struct{ Cents int64 }

func totalCents(ctx context.Context, footer widgets.TableFooter[Charge]) h.Node {
    total := widgets.SumColumn(ctx, footer, func(c Charge) int64 { return c.Cents })
    return h.Text(func(t *rx.Track) string { return strconv.FormatInt(total(t), 10) })
}

// Set FooterCell: totalCents on the amount column.
```

### More control options

- Set `SelectOpts.Clearable` to offer a reset button in native and searchable
  selects. With `Searchable` and `OptionsFn`, a refresh keeps the open search
  and restores the active choice if it is still enabled and matches.
- Use `RangeSliderOpts.Locked` for a fixed-width interval. During input,
  `MinGap` rounds up and `MaxGap` rounds down to whole steps. If the bounds
  conflict, the minimum wins up to the available width.
- Use `FileDropOpts.ValidateFile` for per-file rules. A rejected batch clears
  the native field. `OnReject` receives zero-based positions and localized
  reasons. The visible error list numbers files starting at one.
- Use `NumberFieldOpts.RawValue` with an `*rx.Signal[string]` for optional
  numbers or to retain trailing zeros. It takes precedence over `Value`.
  `OnInput` receives edits, including clearing. `OnChange` reports valid commits.
- Set `AppShellOpts.Embedded` inside an existing page to avoid a second main landmark.

### File selection

`kit.FileFieldOpts` and `widgets.FileDropOpts` both support `Name` for
multipart forms. Use `OnChange` for the count and `OnFiles` for the actual
selection. Import `github.com/monstercameron/GoWebFrameWerks/web/device`.

```go
selected := rx.NewEqual([]device.File(nil), nil)
field := widgets.FileDrop(ctx, widgets.FileDropOpts{
    Name: "readings", Title: kit.Lit("Attach readings"),
    Multiple: true, Accept: ".csv,text/csv",
    OnFiles: func(files []device.File) {
        // An empty selection clears any previous files.
        selected.Set(files)
    },
})
```

For `kit.FileField`, set `MaxFiles`, `MaxFileBytes`, `MaxTotalBytes` or a
`ValidateFile` callback to check metadata. One failure rejects the entire
batch. The picker announces the file number, name and reason, clears its
native selection, and calls `OnChange(0)` and `OnFiles(nil)` before
`OnReject`. Rejection positions are zero-based. Increment `Reset` to clear
all pickers sharing that signal. A local rejection or Clear action
affects only the current picker.

The browser supplies the name, type, size and last modified time without
reading file contents. Check size before reading and call `file.Bytes(ctx)`
outside the event handler, for example in `app.Go`. Validate uploads again
on the server. `Accept` is a picker hint.

`FileDrop` reports `OnChange(0)` and `OnFiles(nil)` before `OnReject` when
a rejected replacement clears a previous selection. An initial rejection
only calls `OnReject`.

### Upload queues

Use `widgets.UploadQueue` when each accepted batch should join earlier
files. The picker and drop target share validation. A rejected batch
leaves the queue intact. Count and byte limits include completed and
canceled files until you remove them.

Keep one `*widgets.UploadQueueState` per queue. Start fills available slots
up to `MaxConcurrent`. Your `OnStart` callback owns the transfer. Pass the
`UploadItem` it receives to `state.SetProgress(item, percent)` and
`state.Finish(item, failure)`, using `kit.Text{}` for success. Start
transfer work outside the UI event handler and stop it from `OnCancel`.
Retry keeps the row ID and the next Start increments `Attempt`. Late
progress and completion callbacks from the previous attempt return false.
Read `state.Items(t)` reactively or use `state.Snapshot()` for a copy.

### Comparing records

Use `widgets.ReviewQueue` for duplicates and conflicts. Supply stable,
nonempty candidate IDs and distinct version IDs within each candidate.
`ActiveID` controls the comparison and keyboard tab stop. Select multiple
rows to apply an action to the selection in queue order. Skip and Previous
preserve unfinished field choices.

Keep takes the first version. Merge uses the chosen version per field and
defaults unchosen fields to the first version containing them. Reject
stages a rejection. `OnSave` receives a separate snapshot of staged records.
Return false to allow a retry or true to clear just the saved decisions.
Use `RequireConfirm` for a second save press. Changing the decisions
invalidates a pending confirmation.

`FormatValue` changes displayed values. `AnnounceChanges` opts in to reading
formatted values in the source buttons and announcing the staged count.
Formatting leaves raw data available to the application. Remove sensitive
data before passing records to the client if users must never see it.

### Reviewing an import

Use `widgets.ImportWizard` with a separate `ImportWizardState` for each
batch. Parse the file in your application, assign each row a unique,
nonempty ID and key its values and errors by destination ID. Pass the batch
to `state.SetRows(rows)`. Use `OnMapping` to replace staged rows when the
source mapping changes. Use `state.Row(t, id)` to observe one record and
`state.Rows(t)` when you need a copy of the entire draft.
The review shows 20 rows per page by default. Counts cover the full batch.

Supply `ValidateCell` to recheck edits. Return a translated `kit.Text`
for an invalid value or `kit.Text{}` to clear the error. Without a validator
the wizard trusts each edit. Use `state.Correct` for values the application
has already validated. Mark duplicates with `Duplicate` and set `Included`
to choose their initial state.

Cancel locks the draft until Resume review. Finish calls `OnCommit` once
with an independent copy of the included, error-free rows in source order.
It stays disabled for invalid mappings, ambiguous row IDs, no eligible rows
or a missing callback. Recheck the batch on the server before saving it.

### Charts

Choose a chart by the question the data should answer.

| Use | Constructors |
| --- | --- |
| Trends and uncertainty | `Line`, `Area`, `Sparkline`, `RangeBand`, `Combo`, `Candlestick` |
| Comparisons and changes | `Bar`, `Radar`, `Funnel`, `Waterfall` |
| Distributions and relationships | `Scatter`, `Heatmap`, `Histogram`, `BoxPlot` |
| Shares and flows | `Pie`, `Treemap`, `Sankey` |
| A single value | `Gauge` |

Supply a title and reactive data. The chart lab shows sample datasets,
configuration options and the corresponding Go for each chart.

```go
charts.Line(ctx, charts.LineOpts{
	Title:  kit.Lit("Requests"),
	Series: rx.Const([]charts.Series{{Name: kit.Lit("API"), Points: points}}),
})
```

### API rules

Every component follows the same shape, so one example teaches them all:

- `Name(ctx, NameOpts) h.Node`, or `NewName(ctx, NameOpts) *Name` for a widget
  you call methods on (`NewToaster`, `NewModeToggle`). A zero `NameOpts`
  renders something sensible.
- Every user-facing string is a `kit.Text`: `kit.Lit("Save")`,
  `kit.Msg("app.save")` or `kit.Fn(getter)`.
- Two-way state is a `*rx.Signal` named for what it holds (`Value`, `Values`,
  `Open`, `Selected`); a read-only input is an `rx.Getter`.
- A slot of content is `func(ctx) h.Node` named for its place (`Header`, `Body`,
  `Footer`, `Side`, `Media`, `Trailing`); buttons are `[]widgets.Action` named
  `Actions`.
- A link has one `Href`. Paths inside the app navigate without a reload.
- `OnChange` reports the new value and `OnSelect` the selected ids.

## Getting started

Requirements: Go 1.25 or newer, and a Chromium, Firefox or Safari browser.

```sh
go install github.com/monstercameron/GoWebFrameWerks/cmd/fw@v1.11.0
fw dev        # builds the client and serves http://127.0.0.1:3000
```

Install the `fw` version that matches the framework version in [`go.mod`](go.mod).
`fw dev` rebuilds and reloads on every change.

The `fw dev` page has no viewport tag, so to try it on a phone run the
production server instead: `fw build --profile release`, then
`go run ./cmd/server` (port 8080, or set `ADDR`).

## Deployment

[`.github/workflows/ci.yml`](.github/workflows/ci.yml) runs the checks on every
push and pull request, and publishes `main` to GitHub Pages.

Pages only serves files, so that build has no server rendering and keeps the
route in the URL fragment (`/#/widgets`). To make the same files locally:

```sh
bash scripts/pages.sh        # writes ./site
```

## Checks

See [compatibility](docs/compatibility.md) for framework version checks and
[measurements](docs/measurement-matrix.md) for test coverage and Wasm sizes.
The size report compares fixtures with an empty shell and the previous release.

```sh
gofmt -l .
go vet ./...
GOOS=js GOARCH=wasm go vet ./...
GOOS=js GOARCH=wasm go build ./...
go test ./...
go test -race ./...
go test -tags production ./...
fw vet
fw doclint
```

Run the browser suite on a production build with Node 24 or newer. Its npm
dependencies are isolated from the Go modules.

```sh
fw build --profile release
go build -tags production -o tests/browser/server ./cmd/server
cd tests/browser
npm ci
npx playwright install chromium --only-shell
npm test
```

Set `WIDGET_URL` to an existing local server to skip startup, or
`WIDGET_SERVER` to a compiled server path. `CHROMIUM_PATH` selects an installed
Chromium binary. The suite builds a separate fixture in `fwdev` and
`production` to check typed saves with real IndexedDB, cancellation on
navigation and transcript scrolling. It also tests showcase interactions,
keyboard focus, console errors and layout at 320, 375, 768, 1280 and 1920 px in all three themes
and languages. A separate mobile axe scan checks WCAG 2.1 A/AA rules.
The Chromium checks inspect computed shortcut names and link descriptions.
Manual assistive technology testing remains necessary.

The showcase downloads one binary for all routes. Filtered URLs defer
unmatched previews until they first become visible. CI reports raw and
compressed sizes for reference.

The full definition of done, including the browser checks, is in
[AGENTS.md](AGENTS.md#15-definition-of-done).

## Layout

| Package | What it is |
| --- | --- |
| [`ds`](ds) | The design system. Token tables (`tables.go`), the generated global CSS and the three colour modes (`globals.go`, `modes.go`), the style primitives every package shares, clipboard copy and development warnings. Nothing here knows about pages. |
| [`kit`](kit) | Controls, field bindings, accessible names and localized text. |
| [`charts`](charts) | SVG charts, reactive series, legends and accessible data views. |
| [`widgets`](widgets) | The widget library: overlays, menus, navigation, feedback, data, layout and forms, built from `kit` and the framework's `a11y` models, animated through `anim`. |
| [`pages`](pages) | Design tokens, component labs, layout examples and translations. |
| [`ui`](ui) | The application: routes, the top bar (built from `kit`), the news ledger and the merged i18n bundle. |
| [`version`](version) | The semantic version, `0.14.0`. |
| `cmd/`, `assets.go` | The client and server entry points, the static-hosting client (`cmd/pages`) and the embedded `dist`. |

Dependencies point one way: `ds` ← `kit` ← `widgets` ← `pages` ← `ui`.

## Rules

- **Tokens only.** Every colour, size, space, radius, duration, ratio and
  z-index comes from a `--fw-*` token in [`ds/tables.go`](ds/tables.go), in CSS
  through `var()` and in Go through `ds.Value`, `ds.Duration`, `ds.Pixels` and
  `ds.Number`. A test fails on any value written elsewhere. A missing value is a
  token gap: add it there and list it on the Design tokens page.
- **Native animation.** Enter, exit and layout motion uses `anim.If`, `anim.ForFLIP`,
  `anim.NewSpringSignal` and the presets; there is no hand-written JavaScript
  animation. The only CSS transitions are the small hover and switch states in
  `kit`, and they are driven by the duration and easing tokens.
- **Dogfood.** Pages and the top bar use `kit` controls and widgets: the news
  ledger is a `Drawer` holding a `Timeline`, and copying code raises a toast.
- **Accessible and translated.** Controls are labelled, describe themselves,
  announce errors politely and take `kit.Msg` keys. Add strings to the catalogue
  of the package that owns them (`kit.Catalog`, `pages.Catalog`,
  `widgets.Catalog`, `ui/bundle.go`).
- **Mistakes are reported.** In development, a control that cannot work as
  written (no accessible name, a nil signal, duplicate ids or option values, a
  missing translation, options that cancel each other) says so in the browser
  console, or on standard error while the server renders. Production builds
  leave the checks out.
- **Colour modes.** `light`, `dark` and the special `contrast` mode. Pick one
  per control with `kit.Common.Mode`; the Controls page has a configurator for
  it.

The complete rules, including the design language, accessibility target,
performance guidance and release process, are in [AGENTS.md](AGENTS.md).
Places where the framework falls short are logged in
[FRAMEWORK_ERRORS.md](FRAMEWORK_ERRORS.md).

## Contributing

Read [AGENTS.md](AGENTS.md) first: it applies to people and coding agents
alike. Work on a branch, keep one logical change per commit, add a line to
[CHANGELOG.md](CHANGELOG.md) for anything a user would notice, and say in the
pull request what you checked in the browser.
