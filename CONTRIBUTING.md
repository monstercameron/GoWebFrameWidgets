# Contributing to GoWebFrame Widgets

Read [AGENTS.md](AGENTS.md) first. It covers conventions for all contributors. Work on a branch, keep one logical change per commit, add a line to
[CHANGELOG.md](CHANGELOG.md) for anything a user would notice, and say in the
pull request what you checked in the browser.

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

[`.github/workflows/ci.yml`](.github/workflows/ci.yml) runs the checks on pushes to
`main` and on pull requests, and publishes `main` to GitHub Pages.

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
| [`version`](version) | The current semantic version. |
| `cmd/`, `assets.go` | The client and server entry points, the static-hosting client (`cmd/pages`) and the embedded `dist`. |

The showcase in `ui` assembles pages from the library packages. The design system is independent of the showcase.

## Rules

- **Tokens only.** Every colour, size, space, radius, duration, ratio and
  z-index comes from a `--fw-*` token in [`ds/tables.go`](ds/tables.go), in CSS
  through `var()` and in Go through `ds.Value`, `ds.Duration`, `ds.Pixels` and
  `ds.Number`. A test fails on any value written elsewhere. A missing value is a
  token gap: add it there and list it on the Design tokens page.
- **Native animation.** Enter, exit and layout motion uses `anim.If`, `anim.ForFLIP`,
  `anim.NewSpringSignal` and the presets; there is no hand-written JavaScript
  animation. CSS transitions use the duration and easing tokens for state changes and native disclosure panels.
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
