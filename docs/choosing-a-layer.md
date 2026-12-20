# Which layer should I use?

Start with the data your application owns. Pick a view separately. A typed record can drive house-style inputs, and a keyed collection can feed a custom view.

| Job | Start with | What you own |
| --- | --- | --- |
| Supply your own markup and visual design | Framework `a11y` models with `h` | Attach the model's attributes, IDs and events. Check focus, labeling and styling in a browser. |
| Display a field, action or setting | `kit` | Supply a label, signal and callbacks. Use `kit.Common` for sizing, descriptions and disabled state. |
| Assemble a dialog, navigation, form or data view | `widgets` | Pass options and content builders. Use `Stack` for a row or column and `Grid` for responsive cells and full rows. |
| Plot data | `charts` | Supply typed values, units and an accessible title. |

Install the [design tokens and catalogues](../README.md#use-it-in-your-app) once. Use `ds.Config` for application-wide choices and component options for local changes. The examples on [Layouts](https://monstercameron.github.io/GoWebFrameWidgets/#/layouts) require no application CSS.

## Forms

- **A filter dialog or a form defined by metadata** fits `widgets.Form`. Each active named field contributes a string. Keep names stable, validate at the application boundary and return field errors under the same names. Hidden and disabled fields are omitted.
- **A bill, invoice or customer record** benefits from `validate.NewTypedForm` and typed lenses. Bind each string adapter with `widgets.BindTypedField` and render it with `widgets.TypedForm` for the standard layout. Parsing, dirty state and reset belong to the typed model. Only the record callback runs when you use `TypedForm`. A `TypedBinding[Invoice]` cannot be assigned to a `TypedFormField[Customer]`. The compiler rejects the mismatched record types. Incomplete numeric edits stay in the adapter until parsing succeeds.
- **Saving data** can use `FormOpts.OnSubmitAsync` for a validated snapshot and cancellable context. Use `OnSubmit` for immediate field errors. Avoid blocking DOM event handlers on IndexedDB or RPC. See the framework discussions on [typed submission](https://github.com/monstercameron/GoWebFrameWerks/issues/76) and [development checks](https://github.com/monstercameron/GoWebFrameWerks/issues/75).

## Collections

- **Sorting and paging records** works with `widgets.DataTable[T]`. Give `Rows` a slice signal and `Key` a unique record identifier. Use `Table` for the same tabular layout without the surrounding toolbar.
- **Incremental updates** fit `rx.KeyedList[K, T]`. Pass `widgets.KeyedTableRows(list, key, encode)` as `Source` to either table. Give each key a distinct, stable string representation. The keyed source takes precedence over `Rows`.
- **A 10,000-bill history** can use `WindowRows` with a fixed `RowHeight` and `Overscan`. Set `PageSize` to zero to scroll through all rows or combine windowing with paging. Windowing limits mounted rows. Filtering and sorting can still inspect the entire collection. For variable-height descriptions, choose pagination. For a single-column feed, use `VirtualList`.

## Compatibility

The v0.14.0 widget module pins GoWebFrameWerks v1.7.0. The framework's v1.8.1 site and restaurant modules pin Widgets v0.13.0. Check both selected versions with `go list -m github.com/monstercameron/GoWebFrameWerks github.com/monstercameron/GoWebFrameWidgets`. Use keyed option literals and read the [changelog](../CHANGELOG.md) before upgrading a pre-1.0 dependency.
