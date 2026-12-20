# GoWebFrame Widgets

[![CI](https://github.com/monstercameron/GoWebFrameWidgets/actions/workflows/ci.yml/badge.svg)](https://github.com/monstercameron/GoWebFrameWidgets/actions/workflows/ci.yml)

**[Live demo](https://monstercameron.github.io/GoWebFrameWidgets/)** (a WebAssembly
download of about 2 MB compressed, so give the first load a moment)

![The widget lab: a table preview beside its parameters](docs/widgets.png)

A showcase and starting point for a strong widget framework built on
[GoWebFrameWerks](https://github.com/monstercameron/GoWebFrameWerks). Everything
is Go compiled to WebAssembly, styled only from design tokens, animated only
with the framework's native `anim` package, and the site itself is built from
its own controls.

Three pages show it working:

- **Design tokens** (`/`): every colour, type, space, radius, shadow and motion
  token in light, dark and high-contrast modes. Click a token to copy it.
- **Controls** (`/controls`): the control lab. Pick a control, change any of its
  parameters live, try its events and watch them in the log, and copy the Go code
  that builds it.
- **Widgets** (`/widgets`): the widget lab. The same, for 31 widgets: overlays,
  menus and navigation, forms and other input, feedback, data and layout,
  filterable by kind from the top bar.

The site is translated into English, Spanish and Arabic (right to left).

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
- Catalogues exist for `en`, `es` and `ar`, in `kit` and `widgets`. Your bundle's other messages are
  merged, not replaced. Without the catalogue the kit's own strings show in
  English.
- Build with `-tags production` to leave the development warnings out.
- Needs GoWebFrameWerks v1.6.29 or newer; `go get` raises yours if it is older.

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
| Overlays | `Dialog`, `Drawer`, `Popover`, `Tooltip`, `CommandPalette` |
| Menus and navigation | `Menu`, `ContextMenu`, `Menubar`, `Toolbar`, `Tabs`, `Breadcrumbs`, `Pagination`, `Stepper`, `Tree` |
| Input | `Form`, `Calendar`, `TagInput` |
| Feedback | `NewToaster`, `Alert`, `Spinner`, `Skeleton`, `EmptyState`, `Badge`, `Avatar` |
| Data | `Table`, `Stat`, `Descriptions`, `Timeline` |
| Layout | `Panel`, `SplitPane`, `Accordion` |

## Getting started

Requirements: Go 1.25 or newer, and a Chromium, Firefox or Safari browser.

```sh
go install github.com/monstercameron/GoWebFrameWerks/cmd/fw@v1.6.29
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
fw vet
fw doclint
```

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
| [`version`](version) | The semantic version, `0.10.0`. |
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
performance budgets and release process, are in [AGENTS.md](AGENTS.md).
Places where the framework falls short are logged in
[FRAMEWORK_ERRORS.md](FRAMEWORK_ERRORS.md).

## Contributing

Read [AGENTS.md](AGENTS.md) first: it applies to people and coding agents
alike. Work on a branch, keep one logical change per commit, add a line to
[CHANGELOG.md](CHANGELOG.md) for anything a user would notice, and say in the
pull request what you checked in the browser.
