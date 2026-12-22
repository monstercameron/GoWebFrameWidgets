# Which layer should I use?

Start with the data your application owns. Pick a view separately. A typed record can drive house-style inputs, and a keyed collection can feed a custom view.

| Job | Start with | What you own |
| --- | --- | --- |
| Supply your own markup and visual design | Framework `a11y` models with `h` | Attach the model's attributes, IDs and events. Check focus, labeling and styling in a browser. |
| Display a field, action or setting | `kit` | Supply a label, signal and callbacks. Use `kit.Common` for sizing, descriptions and disabled state. |
| Assemble a dialog, navigation, form or data view | `widgets` | Pass options and content builders. Use `Stack` for a row or column and `Grid` for responsive cells and full rows. |
| Plot data | `charts` | Supply typed values, units and an accessible title. |

Install the [design tokens and catalogues](../README.md#app-setup) once. Use `ds.Config` for application-wide choices and component options for local changes. The examples on [Layouts](https://monstercameron.github.io/GoWebFrameWidgets/#/layouts) require no application CSS.

## Forms

Use `validate.NewTypedForm` and typed lenses for the model. Render it with
`widgets.Form[T]` for built-in controls, layout, error summaries and focus
management. Bind each adapter with `widgets.BindTypedField`. The compiler
rejects an invoice binding on a customer form. Partial numeric drafts stay
in the adapter until parsing succeeds.

`OnSubmit` gets the entire record and a cancellable context for IndexedDB or
RPC. Hidden and disabled fields retain their values. For a dynamic filter,
define a record containing the filter criteria. For a fully custom UI,
connect the framework adapters directly to your controls.

`widgets.Fields[T]` draws the same fields without a `<form>` and its buttons,
for a record inside another form or a calculator with nothing to submit.

## Collections

- **Sorting and paging records** works with `widgets.DataTable[T]`. Give `Rows` a slice signal and `Key` a unique record identifier. Use `Table` for the same tabular layout without the surrounding toolbar.
- **Incremental updates** fit `rx.KeyedList[K, T]`. Pass `widgets.KeyedTableRows(list, key, encode)` as `Source` to either table. Give each key a distinct, stable string representation. The keyed source takes precedence over `Rows`.
- **A 10,000-bill history** can use `WindowRows` with a fixed `RowHeight` and `Overscan`. Set `PageSize` to zero to scroll through all rows or combine windowing with paging. Windowing limits mounted rows. Filtering and sorting can still inspect the entire collection. For variable-height descriptions, choose pagination. For a single-column feed, use `VirtualList`.

## Compatibility

The development branch requires GoWebFrameWerks v1.16.0. Check both selected versions with `go list -m github.com/monstercameron/GoWebFrameWerks github.com/monstercameron/GoWebFrameWidgets`. Use keyed option literals and read the [changelog](../CHANGELOG.md) before upgrading a pre-1.0 dependency.
