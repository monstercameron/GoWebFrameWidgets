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

A separate `icon` fixture builds `widgets.CheckIcon` alone. The native test
checks that its SVG path is present in the Wasm and the unused close and
directional arrow paths are absent.

## Keyed table updates

Run these native Go benchmarks from the module root.

```sh
go test -run '^$' -bench 'Benchmark(KeyedBillEditWithFacet|TableKeyedWindowUpdate)$' -benchmem -count=3 ./widgets
```

Both fixtures mount a window over 10,000 bills and edit one visible price.
The first reports how often the status column is read when a facet is
available. The second counts the price cells read without a facet. Compare
the reads, bytes and allocations per edit on the same machine. Mounting is
outside the measured loop. Chromium checks scrolling and focus separately.

## Component interaction matrix

This matrix separates native Go coverage from behavior that needs a browser.
Add a focused regression test and its browser case when a component gains a
contract in one of these areas. A demo alone does not count as regression
coverage.

The native column names Go tests. The browser column describes assertions in
[the Chromium suite](../tests/browser/smoke.mjs). Keep both columns current
when changing a contract.

| Component and contract | Native regression | Chromium check |
| --- | --- | --- |
| RadioGroup and Select refresh | `TestDynamicOptionsRefreshSameKey`, `TestDynamicSearchableSelectRefreshAndMissingPolicy` | Remove the selected plan, check validity and form data, then restore the option without changing a new selection. |
| CurrencyField draft and precision | `TestCurrencyParseExact`, `TestCurrencyFieldLocalizedDraft` | Reject excess precision, preserve a value above 2^53 and enter Arabic digits on a touch screen. |
| Repeater and table identity | `TestRepeaterKeepsKeyedRowsAndBlocksSubmission`, `TestTableWindowEndKeyMountsAndFocusesLastRow`, `TestTableWindowPageOffsetAndKeyboard`, `TestDataTableKeyedEditWithFacet` | Move an edited allocation twice. Jump between interior rows and bill 10,000. Check the painted rows, scroll height, mounted row count and keyboard focus beneath the sticky heading. |
| Menu and Popover ownership | `TestMenuTriggerIDKeepsARIAReferencesUnique`, `TestPopoverCustomTriggerForwardsStateAndEscape` | Resolve controls and labels to unique elements. Check focus after Escape. |
| `Form[T]` validation | `TestTypedFormBindingPreservesModelDuringIncompleteEdit` | Submit an incomplete number, verify error focus, correct the record and reset. |
| Button and checkbox events | `TestButtonDisabledNamedSubmitDoesNotActivate`, `TestButtonNamedFormActionAndSlots` | Disable a named action, submit by keyboard and inspect native form entries. Reset the enclosing form. |
| EditablePanel remount | `TestEditablePanelPreservesFailedDraftAndReturnsFocus` | Discard an edit, check trigger focus, reopen the editor and save a second draft. |
| Charts and activation | `TestBarStableKeysSelectionAndActivation`, `TestSankeyLiveFlowActivation` | Count tap and Enter activations separately from arrow inspection. Activate a flow in the table, then change its dataset. |
| Lab source and hydration | `TestGeneratedExamplesCompile`, `TestLabConstructorsMatchGeneratedCalls` | Wait for Wasm readiness, check duplicate IDs, interact with previews and inspect generated source. |

Run `go test -count=1 ./...` for the native suite. Browser coverage uses the
release showcase and includes Arabic RTL, reduced motion and contrast mode.
The lifecycle fixture runs in Chromium with both `fwdev` and `production`.
It checks a delayed IndexedDB write and read, duplicate submission, navigation
during a pending save and transcript scrolling. Native tests cover cancellation
on reset and errors returned after the model has changed.
