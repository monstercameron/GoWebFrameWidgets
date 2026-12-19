# GoWebFrame Widgets

A showcase and starting point for a strong widget framework built on
[GoWebFrameWerks](https://github.com/monstercameron/GoWebFrameWerks). Everything
is Go compiled to WebAssembly, styled only from design tokens, animated only
with the framework's native `anim` package, and the site itself is built from
its own controls.

Three pages show it working:

- **Design tokens** (`/`): every colour, type, space, radius, shadow and motion
  token in light, dark and high-contrast modes. Click a token to copy it.
- **Controls** (`/controls`): the control lab. Pick a control, change any of its
  parameters live, watch its event log, and copy the Go code that builds it.
- **Widgets** (`/widgets`): accessible dialog, drawer, menu, tooltip, accordion,
  stepper, chips, tree, progress and toast widgets, filterable from the top bar.

The site is translated into English, Spanish and Arabic (right to left).

## Getting started

Requirements: Go 1.25 or newer, and a Chromium, Firefox or Safari browser.

```sh
go install github.com/monstercameron/GoWebFrameWerks/cmd/fw@v1.6.8
fw dev        # builds the client and serves http://127.0.0.1:3000
```

Install the `fw` version that matches the framework version in [`go.mod`](go.mod).
`fw dev` rebuilds and reloads on every change.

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
| [`ds`](ds) | The design system. Token tables (`tables.go`), the generated global CSS and the three colour modes (`globals.go`, `modes.go`), the style primitives every package shares, and the clipboard shim. Nothing here knows about pages. |
| [`kit`](kit) | The controls kit: `Button`, `Segmented`, `Checkbox`, `Switch`, `RadioGroup`, `Select`, `TextField`, `DateField` (date, time, date-time, month, week), `NumberField`, `Slider`, `ColorField`, `FileField`, `Progress`, `Meter` and `Disclosure`: the browser's own controls, one file per control. Every control takes a size, a reactive `Disabled`, accessibility text, translated `Text` and an optional per-control colour `Mode`. |
| [`widgets`](widgets) | The gallery of headless `a11y` widgets (dialog, drawer, menu, tooltip, accordion, stepper, chips, tree, progress, toast) with their filters. Animated through `anim.If`, `anim.ForFLIP` and `anim.NewSpringSignal`. |
| [`pages`](pages) | The Design tokens page and the Controls page with its configurator, plus their message catalogue. |
| [`ui`](ui) | The application: routes, the top bar (built from `kit`), the news ledger and the merged i18n bundle. |
| [`version`](version) | The semantic version, `0.10.0`. |
| `cmd/`, `shared/`, `assets.go` | The `fw new` scaffold: client and server entry points, the RPC registry and the embedded `dist`. |

Dependencies point one way: `ds` ← `kit` ← `widgets`, `pages` ← `ui`.

## Rules

- **Tokens only.** Every colour, size, space, radius, duration and z-index comes
  from a `--fw-*` token in [`ds/tables.go`](ds/tables.go). A missing value is a
  token gap: add it there and it appears on the Design tokens page.
- **Native animation.** Enter, exit and layout motion uses `anim.If`, `anim.ForFLIP`,
  `anim.NewSpringSignal` and the presets; there is no hand-written JavaScript
  animation. The only CSS transitions are the small hover and switch states in
  `kit`, and they are driven by the duration and easing tokens.
- **Dogfood.** Pages and the top bar use `kit` controls rather than bespoke
  buttons and inputs.
- **Accessible and translated.** Controls are labelled, describe themselves,
  announce errors politely and take `kit.Msg` keys. Add strings to the catalogue
  of the package that owns them (`kit.Catalog`, `pages.Catalog`, `ui/bundle.go`).
- **Colour modes.** `light`, `dark` and the special `contrast` mode. Pick one
  per control with `kit.Common.Mode`; the Controls page has a configurator for
  it.

The complete rules, including the design language, accessibility target,
performance budgets and release process, are in [AGENTS.md](AGENTS.md).

## Contributing

Read [AGENTS.md](AGENTS.md) first: it applies to people and coding agents
alike. Work on a branch, keep one logical change per commit, add a line to
[CHANGELOG.md](CHANGELOG.md) for anything a user would notice, and say in the
pull request what you checked in the browser.
