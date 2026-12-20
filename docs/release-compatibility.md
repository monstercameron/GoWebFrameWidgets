# Release compatibility and migrations

Widgets is pre-1.0. The API and behavior can evolve between minor releases, but each change must be explicit and migration-ready. The release gate compares the current source with the last released tag and lists exported declarations, exported struct fields, constant values, generic declarations, struct comparability, and `ds` token names and values. Removed or changed entries fail unless the migration note names each changed item.

## Compatibility matrix

| Surface | Source compatibility | Behavior/default compatibility | Migration evidence |
| --- | --- | --- | --- |
| `kit` | Exported names, signatures, generic constraints, and exported option fields are source API. Adding an option is additive for keyed literals; it can break unkeyed literals. | A changed zero value, default, event order, validation rule, or accessibility behavior is a behavior change even when code compiles. | State the old and new behavior, affected callers, and replacement code. |
| `widgets` | Exported builders, models, callbacks, generic types, and option fields are source API. | Changes to interaction, selection, focus, navigation, or rendering defaults are behavior changes. | Include an example showing the updated builder or controlled state. |
| `charts` | Exported data types, generic APIs, callback shapes, and option fields are source API. | Changes to scale, sorting, palette assignment, missing-value handling, or interaction defaults are behavior changes. | Include before/after data and the required option or callback change. |
| `ds` | Exported tokens, configuration fields, preset names, and functions are source API. | Removing or renaming a `--fw-*` token, or changing its value/meaning, can affect copied CSS and application layout. | Name every token and show its replacement or updated use. |

An additive exported option is normally compatible for keyed literals, but adding a field changes struct comparability when the field is not comparable and can break unkeyed composite literals. Generic type arguments and constraints are part of the API. Changing a default or token value needs a migration note even if the API diff reports it as a changed declaration.

## Deprecations

Use the standard GoDoc form `// Deprecated: use NewName instead.` directly on an exported declaration. Name the replacement and state the release in which removal is planned. Keep the deprecated declaration working for the announced interval when practical. Because Widgets is pre-1.0, a removal can happen in a minor release, but the API gate still requires its exact manifest key and a migration entry with replacement code. Deprecating a token requires naming the replacement token and documenting any value or layout difference.

## Gate format

For a breaking change, create `docs/migrations/v<VERSION>.md` before the release. List one exact manifest key per line, for example:

```text
api:kit.ButtonOpts
field:kit.ButtonOpts.IconOnly
token:--fw-focus
```

The note must also contain the human migration explanation described above. The key permits the release gate; it does not replace the explanation. Additive entries are reported but do not require migration keys.

`tests/compat/consumer` is a deliberately small downstream compile fixture. It covers keyed option literals, struct comparability assumptions, generic chart/table types, and the public `ds` configuration surface. The release workflow compiles it against the proposed module and against the published versions currently used by the framework site's and restaurant's compatibility fixtures. The root `go.mod` remains pinned to a released framework module and is never edited by the gate.

## Downstream applications

The release workflow checks out the framework tag selected by the Widgets
module and runs the actual site and restaurant tests and Wasm builds twice.
The first pass uses each application's published Widgets dependency. The
second uses the proposed source. Both passes use the same released framework
and temporary module files. The framework checkout stays unchanged.

To reproduce the comparison from the Widgets root, check out the matching
framework tag in a sibling directory and run
`bash scripts/compat/check-apps.sh ../GoWebFrameWerks`.
