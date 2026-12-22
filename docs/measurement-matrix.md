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
| `catalogue` | Every public component constructor in kit, widgets and charts | Generated per checkout, including icons and handle constructors. No labs. |
| `showcase` | Full production client | Includes the labs, docs, locales and playground. |

Each fixture uses the same Go toolchain, pinned framework, `production` tag,
`-trimpath`, stripped linker symbols and gzip level 9. The output records the
Go and framework versions. The fixture builds are intended for relative
comparison; they are not claims about every application's exact bundle.

The `catalogue` fixture measures linking with empty options and string type
arguments. It is never mounted in the browser. Its release delta includes new
components and changes to existing components. The smaller `families` fixture
keeps the same calls across releases. The optional package table uses reachable
framework symbols from the linker. Fully inlined code can lack a distinct symbol.
The report archives the generated Go and compressed linker output for inspection.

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

## MultiSelect batch selection

Run `go test -tags production -run '^$' -bench '^BenchmarkSelectVisible$' -benchmem -count=3 ./kit`.
Each iteration selects all enabled results in an already mounted control,
checks the selection count and clears the selection. The popup stays closed
and only two chips render. Compare time and allocated bytes at 50, 1,000 and
10,000 options. This measures the native batch operation, excluding initial
mount and the cost of painting an expanded list in a browser.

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
| Link navigation | `TestLinkNewTabPolicy`, `TestLinkHydratedDestinations` | Inspect computed names and descriptions, then verify hash navigation, modifier clicks, opener isolation and downloaded file bytes. |
| Shortcut names | `TestKbdSingleSpokenLabelAndStepFallback` | Inspect the accessibility tree for a single name, a literal plus and an explicit description. Check Windows and macOS key order in RTL. |
| Board moves | `TestApplyBoardMove`, `TestBoardControlledRegroupRetainsActiveCardAndFocus`, `TestBoardRefreshesSameKeyAndRespectsDisabled` | Cancel, drag and move the last card by keyboard and menu. Check the announcement, blocked destination, undo and focus after regrouping. |
| ExpressionEditor | `TestExpressionPreviewLifetime`, `TestExpressionDiagnosticRefresh`, `TestExpressionListboxKeys`, `tests/browser/expression.mjs` | Complete a partial identifier, paste several lines, select a diagnostic after an emoji and restore the caret with undo and redo. |
| NodeEditor | `TestNodeEditorRestoresLiveInspector`, `TestNodeEditorConnectMoveUndoAndRestore` | Reject incompatible ports, connect by keyboard, move and undo, inspect the output and tap to remove an edge. |
| StatusPipeline | `TestStatusPipelineKeepsStagesIndependentAndActionsLocal` | Retry a stage and observe one changed live region with no navigation. |
| Date and time | `TestDateFieldBoundsAndStep`, `TestDateFieldKeepsRejectedLocalDraft` | Round-trip leap day and a repeated local hour in Los Angeles and Tokyo. Compare half-second edits with native validity. |
| Calendar and ranges | `TestCalendarMonthTracksKeyboardAndReadOnly`, `TestDateRangeSelectionReflectsOnlyAcceptedDays`, `TestPeriodPickerRollsFromReferenceAndRestoresDraft` | Reject a weekend crossing, switch locale without replacing the event, clear and reverse the range. Step a trailing year and cancel a custom edit. |
| Combobox and MultiSelect | `TestComboboxHiddenOptionsCannotCommit`, `TestComboboxLateResultsRespectEscape`, `TestMultiSelectPendingAndDisabledBatch`, `TestMultiSelectAtomicResponse` | Tab to Select visible after filtering. Check hidden options, disabled actions and cancellation. Expand a 50-choice directory, replace its results and remove a retained selection by keyboard. [multiselect.mjs](../tests/browser/multiselect.mjs) checks where the actions, chips and popup are drawn in a 340 px drawer and at container widths from 200 to 640 px. |
| RadioGroup and Select refresh | `TestDynamicOptionsRefreshSameKey`, `TestDynamicSearchableSelectRefreshAndMissingPolicy` | Remove the selected plan, check validity and form data, then restore the option without changing a new selection. |
| RangeSlider gap and step constraints | `TestRangeSliderBoundaries` | Drag a decimal interval and count commits. Move both thumbs to their limits by keyboard in Arabic and check focus. |
| FileField selection | `TestFileFieldSelectionAndSharedReset` | Check required validity, multipart files, focus, rejection text and same-file reselection. |
| ReviewQueue | `TestReviewQueueStagesFieldDecisionRejectsAndRetriesSave`, `TestReviewQueuePreservesDraftAndRechecksConfirmation`, `BenchmarkReviewChoice` | Check the displayed record after Skip and Previous. Fail and retry a save, check focus and retain a second record's draft. Repeat with Arabic touch input. |
| ImportWizard | `TestImportReviewControlledRows`, `TestImportWizardDraftControlsAndOneShotCommit`, `BenchmarkImportEdit` | Map duplicate destinations, correct dates, exclude duplicates, navigate back and cancel. Resume once and verify only eligible rows commit. Check Arabic touch paging at 375 px. |
| FilterBar | `TestFilterBarQueryClearEmitsOnceAndProtectsState` | Remove multiple chips, change language, clear the query and reset a saved view. Check focus after each removal. |
| Upload queue | `TestUploadQueueConcurrentStartsAndResults`, `TestUploadPickerValidatesOnce` | Check limits, cancellation, retry focus and removal with the keyboard. |
| FileDrop rejection | `TestFileDropReplacementAndSharedReset`, `TestValidateFilesRejectsWholeBatchByMetadata` | Drop and pick the same invalid batch, then check position, reason and native validity. |
| CurrencyField draft and precision | `TestCurrencyParseExact`, `TestCurrencyFieldLocalizedDraft` | Reject excess precision, preserve a value above 2^53 and enter Arabic digits on a touch screen. |
| Repeater and table identity | `TestRepeaterKeepsKeyedRowsAndBlocksSubmission`, `TestTableWindowEndKeyMountsAndFocusesLastRow`, `TestTableWindowPageOffsetAndKeyboard`, `TestDataTableKeyedEditWithFacet` | Move an edited allocation twice. Jump between interior rows and bill 10,000. Check the painted rows, scroll height, mounted row count and keyboard focus beneath the sticky heading. |
| Table footer scope | `TestTableFooterScopes`, `TestKeyedTableFooterReadsOnlyChangedBlock` | Check the 10,000-bill total and logical index, then filter and check the all-rows total again. |
| Menubar navigation | `TestMenubarTracksAvailableTriggers`, `TestMenubarMenuDisableClosesOnceAndKeepsItsID` | Disable the open middle trigger, skip it with arrows in English and Arabic, open its sibling and restore focus with Escape. Disable and re-enable the whole bar. |
| Menu and Popover ownership | `TestMenuTriggerIDKeepsARIAReferencesUnique`, `TestPopoverCustomTriggerForwardsStateAndEscape` | Resolve controls and labels to unique elements. Check focus after Escape. |
| `Form[T]` validation | `TestTypedFormBindingPreservesModelDuringIncompleteEdit` | Submit an incomplete number, verify error focus, correct the record and reset. |
| `Fields[T]` in other widgets | `TestFieldsIDsAreUniqueInRepeaterLines`, `TestFieldsShowsErrorsWhileChecked`, `TestFieldsFoldOpensForANewError` | Edit a line of a Repeater in a Form with the keyboard, press Enter and count the submissions. Check a calculator in Arabic and at 375 px. |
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

## Import review

Run `go test -tags production ./widgets -run '^$' -bench '^BenchmarkImportEdit$' -benchmem -benchtime=300ms -count=3`.
The headless benchmark edits one visible field with 20 rows mounted in a
100-row or 10,000-row draft. It excludes parsing, loading the batch, first
render and the final commit snapshot. `TestImportRowsTrackOnlyTheEditedKey`
verifies off-page corrections, totals, removal and reinsertion. Chromium
checks the 10,000-row lab with two visible rows, a rejected leap day,
correction, duplicate exclusion and the size of the final commit.

## Upload progress

Run `go test -tags production ./widgets -run '^$' -bench '^BenchmarkMountedUploadProgress$' -benchmem -benchtime=200ms -count=3`.
This native headless benchmark mounts 10 or 500 rows and changes the first
active transfer's percentage. Setup and list creation are outside the timed
loop. The separate `BenchmarkUploadQueueProgress` measures state updates
without a mounted view. Neither benchmark measures network or browser time.
