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
- **A bill, invoice or customer record** benefits from `validate.NewTypedForm(ctx, initial)`. Register typed fields with `validate.RegisterField` and a lens. Keep parsing, dirty state, errors and reset with the record. Compose `kit` controls around these bindings. Numeric adapters can keep partial edits separate from committed values. The [typed widget adapter](https://github.com/monstercameron/GoWebFrameWidgets/issues/100) is proposed.
- **Saving data** requires care. In the reviewed versions both submission paths call their callbacks synchronously. Validate and capture the values first. Schedule I/O outside DOM dispatch in an owner-bound task, guard against duplicate saves, and apply completion or errors only while the form is current. Avoid awaiting IndexedDB or RPC inside the callback. Track [widget submission](https://github.com/monstercameron/GoWebFrameWidgets/issues/101), [typed submission](https://github.com/monstercameron/GoWebFrameWerks/issues/76) and [the development guard](https://github.com/monstercameron/GoWebFrameWerks/issues/75).

## Collections

- **Sorting and paging tabular records** works with `widgets.DataTable[T]`. Give it a slice signal and a stable unique string key derived from the record ID. The table keys rendered rows internally. A positive `PageSize` bounds visible rows. Zero shows the entire result. Local filtering and sorting can still inspect every record.
- **Frequent inserts, moves or per-row updates** fit `rx.KeyedList[K, T]`. Use `h.For` to build a custom view. Stable keys preserve row identity through reorder. Keying alone does not bound the number of mounted elements.
- **Browsing 10,000 bills** can use `widgets.VirtualList` with a `*rx.KeyedList[string, widgets.ListItem]` and a separate detail panel. It renders a window and overscan. If column headers and sortable amounts matter, use a paged DataTable. Direct [keyed input](https://github.com/monstercameron/GoWebFrameWidgets/issues/102) and [windowed table rows](https://github.com/monstercameron/GoWebFrameWidgets/issues/103) are tracked separately.

## Compatibility

The v0.14.0 widget module pins GoWebFrameWerks v1.7.0. The framework's v1.8.1 site and restaurant modules pin Widgets v0.13.0. Check both selected versions with `go list -m github.com/monstercameron/GoWebFrameWerks github.com/monstercameron/GoWebFrameWidgets`. Use keyed option literals and read the [changelog](../CHANGELOG.md) before upgrading a pre-1.0 dependency.
