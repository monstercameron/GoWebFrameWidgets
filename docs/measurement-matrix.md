# Measurement and interaction coverage

The dedicated **Measurements** workflow archives Go statement coverage and
representative production Wasm sizes. These are observations for comparison,
not acceptance criteria. The workflow has no size, coverage, startup or
performance budgets. It does not measure startup time.

Run `bash scripts/measure.sh [output-directory] [previous-release-checkout]`
to produce the same report locally. The optional previous-release source is
used for deltas; the workflow picks the newest available release tag and copies
the measurement fixtures into that source tree. Coverage and Wasm build errors
are recorded as report data. They do not set a limit or change the required CI
workflow.

## Wasm fixtures

| Fixture | Represents | Notes |
| --- | --- | --- |
| `shell` | Framework router and app shell | Empty route body; common framework cost. |
| `button` | One `kit.Button` | Increment above the shell. |
| `datatable` | One `widgets.DataTable` | Composite table cost. |
| `families` | Representative kit, widget and chart components | Imports only components used by the fixture. |
| `showcase` | Full production client | Includes the labs, docs, locales and playground. |

Each fixture uses the same Go toolchain, pinned framework, `production` tag,
`-trimpath`, stripped linker symbols and gzip level 9. The output records the
Go and framework versions. The fixture builds are intended for relative
comparison; they are not claims about every application's exact bundle.

## Component interaction matrix

This matrix separates native Go coverage from behavior that needs a browser.
Add a focused regression test and its browser case when a component gains a
contract in one of these areas. A demo alone does not count as regression
coverage.

| Contract | Native test evidence | Browser evidence |
| --- | --- | --- |
| Controlled values and dynamic options | Component package tests for getter changes, invalid values and disabled state | Controlled input edits and option refresh in Chromium |
| Dynamic rows and keyed identity | Table, DataTable and list tests for insertion, deletion, reorder and duplicate keys | Focus and selection remain on the same row after mutation |
| Overlay ID ownership | Dialog, Drawer, Menu, Popover and Tooltip tests for unique IDs and ownership | Open, close, remount and nested overlay checks |
| Error focus and announcement | Form and field tests for invalid values and error association | Submit invalid form; verify focus and live-region announcement |
| Callback ordering | Input, form and action tests for input/change/submit ordering and rejected actions | Observe real browser events and ensure busy state suppresses stale actions |
| Disposal and remounting | Owner and component lifecycle tests for cleanup and fresh state | Remove and remount controls, then verify no stale listeners or IDs |
| Hydration and SSR parity | Render/hydration round-trip tests where available | Compare hydrated interactions with client-rendered controls |
| Keyboard, RTL and reduced motion | State and generated-markup assertions | Chromium keyboard paths in Arabic RTL and reduced-motion context |

The workflow does not infer browser coverage from statement coverage. Browser
interaction results remain in the browser suite's own run output.
