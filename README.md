# GoWebFrame Widgets

[![CI](https://github.com/monstercameron/GoWebFrameWidgets/actions/workflows/ci.yml/badge.svg)](https://github.com/monstercameron/GoWebFrameWidgets/actions/workflows/ci.yml)

**[Live demo](https://monstercameron.github.io/GoWebFrameWidgets/)** (a WebAssembly
download that includes every lab, code generator and catalogue)

![The widget lab: a table preview beside its parameters](docs/widgets.png)

A configurable component library for
[GoWebFrameWerks](https://github.com/monstercameron/GoWebFrameWerks): 27
controls, 58 widgets and 11 charts, all in Go compiled to WebAssembly.
One `ds.Config` tunes the design tokens. State changes use CSS transitions
and the framework's native `anim` package handles moving content.

Five pages offer live previews, configuration examples and copyable Go.
The [component roadmap](docs/component-roadmap.md) tracks individual API gaps
and proposed additions for each family. The [CashFlux coverage map](docs/cashflux-coverage.md)
connects each screen to reusable components and outstanding requirements.

- **Design tokens** (`/`): every colour, type, space, radius, shadow and motion
  token in light, dark and high-contrast modes. Click a token to copy it.
- **Controls** (`/controls`): the 27 form and settings controls of `kit`, beside
  a theme playground that writes the `ds.Config` code for what you pick.
- **Widgets** (`/widgets`): the 58 widgets, filterable by kind: overlays,
  navigation, input, feedback, data and layout, including the pieces a whole
  documentation site is made of.
- **Charts** (`/charts`): the 11 SVG charts of `charts`, with data presets.
- **Layouts** (`/layouts`) demonstrates dashboards, card grids, forms,
  sidebars and wrapping filters. Change spacing and preview width, then copy
  the composition. `widgets.Grid` fits cards automatically at zero columns.
  Set `Columns` to 1–4 to enable `GridItem.Span`. Use `Full` for a complete
  row. Fixed grids use one track below 30rem and at most two below 48rem,
  measured inside the parent. `widgets.Stack` handles wrapping rows.

The interface supports English, Spanish and Arabic (right to left), keyboard
navigation, reduced motion and light, dark and high-contrast themes.

[Which layer should I use?](docs/choosing-a-layer.md) covers headless models,
styled components, typed forms, keyed data and large lists.

## Use it in your app

The controls are an ordinary Go module. In any GoWebFrameWerks project:

```sh
go get github.com/monstercameron/GoWebFrameWidgets@latest
```

Wire in two things: the tokens as global CSS, and the kit's strings.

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
- Needs GoWebFrameWerks v1.7.0 or newer; `go get` raises yours if it is older.

### Widgets

Widgets come from the `widgets` package and are configured the same way. Their
strings are read with `widgets.Catalog`; merge it beside `kit.Catalog`. Overlays
render into an element with `id="modal-root"`, or at the end of the body.

```go
toaster := widgets.NewToaster(ctx, widgets.ToasterOpts{})
return h.Main(
	widgets.Form(ctx, widgets.FormOpts{
		Fields: []widgets.Field{
			{Name: "email", Kind: widgets.FieldEmail, Label: kit.Lit("Email"), Required: true},
		},
		OnSubmit: func(values map[string]string) map[string]kit.Text {
			toaster.Show(widgets.Toast{Title: kit.Lit("Saved"), Tone: widgets.ToneSuccess})
			return nil // or errors by field name
		},
	}),
	toaster.Node(ctx),
)
```

| Kind | Widgets |
| --- | --- |
| Overlays | `Dialog`, `Drawer`, `Popover`, `Tooltip`, `HoverCard`, `CommandPalette` |
| Navigation | `NavBar`, `NavRail`, `Tabs`, `Menu`, `ContextMenu`, `Menubar`, `Toolbar`, `Breadcrumbs`, `Pagination`, `Stepper`, `Tree` |
| Input | `Form`, `Calendar`, `DateRangePicker`, `TagInput`, `FileDrop`, `CopyField`, `ModeToggle` |
| Feedback | `NewToaster`, `Alert`, `Banner`, `Callout`, `Spinner`, `Skeleton`, `EmptyState`, `Badge`, `Avatar` |
| Data | `DataTable`, `Table`, `List`, `VirtualList`, `Stat`, `StatGrid`, `IndexList`, `Descriptions`, `Timeline`, `CodeBlock` |
| Layout | `AppShell`, `Container`, `Stack`, `Grid`, `Hero`, `PageHeader`, `SpecSection`, `Card`, `FeatureGrid`, `Carousel`, `Panel`, `SplitPane`, `Accordion`, `Divider`, `Footer` |

The controls in `kit` are `Button`, `Link`, `TextField` (single line or growing
text area), `SearchField`, `NumberField`, `DateField`, `ColorField`,
`FileField`, `Select`, `Combobox`, `MultiSelect`, `Checkbox`,
`CheckboxGroup`, `RadioGroup`, `Switch`, `Segmented`, `ToggleGroup`, `Chip`,
`Slider`, `RangeSlider`, `Rating`, `PinInput`, `Fieldset`, `Disclosure`,
`Progress`, `Meter` and `Kbd`.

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

- Set `SelectOpts.Clearable` to offer a reset button in native and searchable selects.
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

The browser supplies the name, type, size and last modified time without
reading file contents. Check size before reading and call `file.Bytes(ctx)`
outside the event handler, for example in `app.Go`. Validate uploads again
on the server. `Accept` is a picker hint.

### Charts

`charts` draws accessible SVG charts from the same tokens: `Line`, `Area`, `Bar`
(vertical or horizontal, grouped or stacked), `Pie` (and donut), `Sparkline`,
`Scatter`, `Gauge` (a dial or an arc with bands), `Heatmap`, `Histogram`,
`Radar` and `Funnel`. Each is a labelled figure with a keyboard path through its
points, a data table for screen readers, a legend that hides series, and
patterns as well as colours in high-contrast mode. Data comes in as getters, so a
chart redraws when its signal changes.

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
go install github.com/monstercameron/GoWebFrameWerks/cmd/fw@v1.7.0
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
Chromium binary. The suite tests real Wasm interactions, keyboard focus,
console errors and layout at 375, 768, 1280 and 1920 px in all three themes
and languages. A separate mobile axe scan checks WCAG 2.1 A/AA rules.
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
| [`kit`](kit) | The controls kit: `Button`, `Segmented`, `Checkbox`, `Switch`, `RadioGroup`, `Select`, `TextField`, `DateField` (date, time, date-time, month, week), `NumberField`, `Slider`, `ColorField`, `FileField`, `Progress`, `Meter` and `Disclosure`: the browser's own controls, one file per control. Every control takes a size, a reactive `Disabled`, accessibility text, translated `Text` and an optional per-control colour `Mode`. |
| [`widgets`](widgets) | The widget library: overlays, menus, navigation, feedback, data, layout and forms, built from `kit` and the framework's `a11y` models, animated through `anim`. |
| [`pages`](pages) | The Design tokens page, the control lab and the widget lab, plus their message catalogue. |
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
