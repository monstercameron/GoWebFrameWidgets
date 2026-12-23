[![GoWebFrame Widgets — Go components for the web](docs/cover.svg)](https://monstercameron.github.io/GoWebFrameWidgets/)

# GoWebFrame Widgets

[![CI](https://github.com/monstercameron/GoWebFrameWidgets/actions/workflows/ci.yml/badge.svg)](https://github.com/monstercameron/GoWebFrameWidgets/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/monstercameron/GoWebFrameWidgets/kit.svg)](https://pkg.go.dev/github.com/monstercameron/GoWebFrameWidgets/kit)
[![Release](https://img.shields.io/github/v/release/monstercameron/GoWebFrameWidgets?label=release&color=087b69)](https://github.com/monstercameron/GoWebFrameWidgets/releases/latest)

Build forms, dashboards and interactive charts in Go with [GoWebFrameWerks](https://github.com/monstercameron/GoWebFrameWerks).
The same components render on the server and run in WebAssembly. Set colours, spacing,
density and motion through Go options without writing CSS.

**[Explore the live showcase](https://monstercameron.github.io/GoWebFrameWidgets/) · [Install](#use-it-in-your-app) · [Component guide](docs/components.md) · [Upgrade from v0.19](docs/migrations/v0.20.0.md)**

| Open a lab | Try it |
| --- | --- |
| [33 controls](https://monstercameron.github.io/GoWebFrameWidgets/#/controls) | Edit an exact currency amount, search a multiselect or capture a signature. |
| [100 widgets](https://monstercameron.github.io/GoWebFrameWidgets/#/widgets) | Sort a table, open a command palette or review an import. |
| [18 charts](https://monstercameron.github.io/GoWebFrameWidgets/#/charts) | Switch datasets, inspect a point with the keyboard or read the underlying values. |
| [6 layouts](https://monstercameron.github.io/GoWebFrameWidgets/#/layouts) | Resize a dashboard, a landing page or a form and copy its Go code. |

## Use it in your app

Requires **Go 1.25+** and **GoWebFrameWerks v1.16.0+**. Run this in your Go module.

```sh
go get github.com/monstercameron/GoWebFrameWidgets/kit@v0.21.0
```

### A balance that updates on click

Add this view to a Werks app and register the [theme and messages](#app-setup) once.
Each click adds 500 cents. `Money` reads the updated amount and animates the new value in place.

```go
package example

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func Balance(ctx context.Context) h.Node {
	balance := rx.New(kit.Amount{Minor: 1250, Currency: "USD", Scale: 2})
	return h.Div(
		h.P(h.T("Balance "), kit.Money(ctx, kit.MoneyOpts{
			Common:  kit.Common{Motion: kit.Motion{Preset: kit.MotionRise}},
			ValueFn: balance.Get,
		})),
		kit.Button(ctx, kit.ButtonOpts{
			Label: kit.Lit("Add $5"),
			OnClick: func() {
				amount := balance.Peek()
				amount.Minor += 500
				balance.Set(amount)
			},
		}),
	)
}
```

### App setup

<details>
<summary><strong>Show the complete application setup for Balance</strong></summary>

Put this in a second file in the same package. Use `NewApp` in your Werks entry points.

```go
package example

import (
	"context"

	"github.com/monstercameron/GoWebFrameWerks/app"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/router"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// Page is the screen: the balance and a mode switch. Root paints the page in
// the mode the visitor chose, so the switch changes the colours.
func Page(ctx context.Context) h.Node {
	mode := widgets.NewModeToggle(ctx, widgets.ModeToggleOpts{})
	return mode.Root(h.Main(Balance(ctx)), h.Div(mode.Node(ctx)))
}

func NewApp() *app.App {
	bundle := i18n.NewBundle("en")
	bundle.AddCatalog("en", i18n.Catalog{
		Messages: kit.Catalog("en"),
		Plurals:  kit.Plurals("en"),
	})
	mux := router.New()
	mux.HandleIndex(func(ctx context.Context, _ *router.Context) h.Node {
		return Page(ctx)
	})
	return app.New(mux,
		app.WithGlobalCSS(ds.Globals()...),
		app.WithI18n(i18n.Config{
			DefaultLocale: "en", Supported: []string{"en"}, Bundle: bundle,
		}),
	)
}
```

`ds.Globals()` installs the reset and theme tokens. `Root` sets `data-theme` and
paints the page, so keep the whole page inside it; a `ModeToggle` outside it changes
nothing. When adding widgets or charts, merge their catalogues too. See
[themes and languages](docs/components.md#themes-and-languages).

</details>

## Widgets

**[Open the DataTable lab](https://monstercameron.github.io/GoWebFrameWidgets/#/widgets?q=DataTable)**.
Select two rows, switch **Source** to **keyed**, then set **WindowRows** to **5**.
The lab updates the preview and generates the corresponding Go.

[![DataTable lab with two selected readings beside the source and window settings](docs/widgets.png)](https://monstercameron.github.io/GoWebFrameWidgets/#/widgets?q=DataTable)

### Choose a starting point

| I want to… | Start with | Example |
| --- | --- | --- |
| Save a typed record | `widgets.Form[T]` + `validate.TypedForm[T]` | [Invoice editor](docs/components.md#typed-forms) |
| Edit a record with nothing to submit | `widgets.Fields[T]` | [Fields without a form](docs/components.md#fields-without-a-form) |
| Browse thousands of rows | `DataTable` + `KeyedTableRows` | [Windowing and selection](docs/components.md#large-lists-and-controlled-fields) |
| Review a CSV before saving | `FileDrop` + `ImportWizard` | [Validation and review](docs/components.md#reviewing-an-import) |
| Move cards between columns | `Board[T]` | [Controlled moves and undo](docs/components.md#boards-and-editors) |
| Plot a trend or compare groups | `charts.Line`, `Bar` or `Combo` | [Chart selection](docs/components.md#charts) |
| Compose a landing page | `Hero`, `FeatureGrid` and `Stack` | [Page composition](docs/components.md#building-a-page) |

[Choosing between headless Werks models and styled components](docs/choosing-a-layer.md) · [Full component catalogue](docs/components.md#catalogue)

## Motion

Open [Disclosure](https://monstercameron.github.io/GoWebFrameWidgets/#/controls?q=Disclosure)
or change the amount in [Money](https://monstercameron.github.io/GoWebFrameWidgets/#/controls?q=Money).
Try **Rise**, **Scale** and **None** on the same interaction.

`kit.Common.Motion` controls the preset and speed. Changes to selection, validation
and open state trigger feedback automatically. Use `Replay` for an explicit entrance.
The library respects reduced motion. [See presets, defaults and browser limits](docs/components.md#motion).

## Getting started

Run the showcase with the CLI matching the framework version in [go.mod](go.mod).

```sh
git clone https://github.com/monstercameron/GoWebFrameWidgets.git
cd GoWebFrameWidgets
go install github.com/monstercameron/GoWebFrameWerks/cmd/fw@v1.16.0
fw dev
```

Open [localhost:3000](http://127.0.0.1:3000). Switch between English, Spanish and
right-to-left Arabic, then try light, dark and high-contrast themes.

## Documentation

- **API reference** · [kit](https://pkg.go.dev/github.com/monstercameron/GoWebFrameWidgets/kit) · [widgets](https://pkg.go.dev/github.com/monstercameron/GoWebFrameWidgets/widgets) · [charts](https://pkg.go.dev/github.com/monstercameron/GoWebFrameWidgets/charts) · [ds](https://pkg.go.dev/github.com/monstercameron/GoWebFrameWidgets/ds)
- **Releases** · [Changelog](CHANGELOG.md) · [Migration guide](docs/migrations/v0.20.0.md) · [Framework compatibility](docs/compatibility.md)
- **Engineering** · [Tests and deployment](CONTRIBUTING.md) · [Performance and Wasm sizes](docs/measurement-matrix.md) · [Framework limitations](FRAMEWORK_ERRORS.md)
- **Planning** · [Component roadmap](docs/component-roadmap.md) · [CashFlux coverage](docs/cashflux-coverage.md)
