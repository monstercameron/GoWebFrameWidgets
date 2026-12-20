# Component roadmap

The v0.14.0 audit covers 27 controls, 57 widgets and 11 charts in catalogue order. Each issue links the reviewed implementation and its lab, separates existing features from proposals and includes acceptance checks. The links at the end of each section collect new component requests. Grid joined the library after this snapshot.

Every proposal should work with the built-in theme. Provide typed configuration for content, layout, spacing and behavior. Keep generated Go in sync with the preview. Verify keyboard use, accessible names, reduced motion, RTL and all three colour modes.

[Controls](#controls) · [Widgets](#widgets) · [Charts](#charts) · [Architecture](#architecture) · [CashFlux coverage](cashflux-coverage.md)

## Controls

| Component | Proposed work |
| --- | --- |
| `Button` | [#2 expose content slots, flat styling and form actions in the lab](https://github.com/monstercameron/GoWebFrameWidgets/issues/2) |
| `Segmented` | [#3 support vertical and equal-width groups with keyboard navigation](https://github.com/monstercameron/GoWebFrameWidgets/issues/3) |
| `Checkbox` | [#4 integrate mixed checkboxes with native forms and reset](https://github.com/monstercameron/GoWebFrameWidgets/issues/4) |
| `Switch` | [#5 add pending, read-only and form-aware switch states](https://github.com/monstercameron/GoWebFrameWidgets/issues/5) |
| `RadioGroup` | [#6 add group errors, reactive choices and configurable card columns](https://github.com/monstercameron/GoWebFrameWidgets/issues/6) |
| `Select` | [#7 keep search, grouping and clearing available with reactive options](https://github.com/monstercameron/GoWebFrameWidgets/issues/7) |
| `TextField` | [#8 add affixes and predictable action slots for text entry](https://github.com/monstercameron/GoWebFrameWidgets/issues/8) |
| `DateField` | [#9 expose native constraints and support calendar validation](https://github.com/monstercameron/GoWebFrameWidgets/issues/9) |
| `NumberField` | [#10 support locale-aware decimals and fixed-precision stepping](https://github.com/monstercameron/GoWebFrameWidgets/issues/10) |
| `Slider` | [#11 add orientation, labeled stops and value display options](https://github.com/monstercameron/GoWebFrameWidgets/issues/11) |
| `ColorField` | [#12 support named palettes, validated color text and opacity](https://github.com/monstercameron/GoWebFrameWidgets/issues/12) |
| `FileField` | [#13 validate selections and report per-file rejections before reading](https://github.com/monstercameron/GoWebFrameWidgets/issues/13) |
| `Progress` | [#14 add reactive progress modes, buffering and formatted status](https://github.com/monstercameron/GoWebFrameWidgets/issues/14) |
| `Meter` | [#15 expose arbitrary scales, formatted readings and threshold labels](https://github.com/monstercameron/GoWebFrameWidgets/issues/15) |
| `Disclosure` | [#16 add controlled expansion, lazy mounting and indicator options](https://github.com/monstercameron/GoWebFrameWidgets/issues/16) |
| `SearchField` | [#17 make search triggers, composition and minimum length configurable](https://github.com/monstercameron/GoWebFrameWidgets/issues/17) |
| `Rating` | [#18 support fractional values, custom symbols and accessible rating scales](https://github.com/monstercameron/GoWebFrameWidgets/issues/18) |
| `RangeSlider` | [#19 add maximum separation, linked handles and labeled marks](https://github.com/monstercameron/GoWebFrameWidgets/issues/19) |
| `Combobox` | [#20 support asynchronous suggestions and rich option rows](https://github.com/monstercameron/GoWebFrameWidgets/issues/20) |
| `MultiSelect` | [#21 support live options, bulk selection and compact chip overflow](https://github.com/monstercameron/GoWebFrameWidgets/issues/21) |
| `PinInput` | [#22 add grouped code entry, normalization and form submission](https://github.com/monstercameron/GoWebFrameWidgets/issues/22) |
| `ToggleGroup` | [#23 add selection limits, orientation and keyboard focus management](https://github.com/monstercameron/GoWebFrameWidgets/issues/23) |
| `CheckboxGroup` | [#24 support explicit form names and bounded selection](https://github.com/monstercameron/GoWebFrameWidgets/issues/24) |
| `Chip` | [#25 add semantic tones, content slots and removal labels](https://github.com/monstercameron/GoWebFrameWidgets/issues/25) |
| `Link` | [#26 expose inline variants and typed download and destination policies](https://github.com/monstercameron/GoWebFrameWidgets/issues/26) |
| `Fieldset` | [#27 support responsive form columns and span-aware field placement](https://github.com/monstercameron/GoWebFrameWidgets/issues/27) |
| `Kbd` | [#28 support chord sequences, platform labels and shared accessibility options](https://github.com/monstercameron/GoWebFrameWidgets/issues/28) |

### [Missing controls · #29](https://github.com/monstercameron/GoWebFrameWidgets/issues/29)

| Priority | Candidate | Use case |
| --- | --- | --- |
| P1 | `MaskedInput` | Phone, account and reference numbers |
| P1 | `DurationField` | Elapsed time beyond 24 hours |
| P1 | `CurrencyField` | Exact monetary entry |
| P2 | `TokenField` | Inline mentions and variables within text |
| P2 | `SignaturePad` | Pointer and touch sign-off |
| P2 | `TimeZoneSelect` | Searchable region and UTC offset selection |

## Widgets

| Component | Proposed work |
| --- | --- |
| `Dialog` | [#30 Let callers choose initial focus and arrange confirmation actions](https://github.com/monstercameron/GoWebFrameWidgets/issues/30) |
| `Drawer` | [#31 Give top and bottom sheets their own height presets](https://github.com/monstercameron/GoWebFrameWidgets/issues/31) |
| `Popover` | [#32 Support custom triggers and bounded panel sizing](https://github.com/monstercameron/GoWebFrameWidgets/issues/32) |
| `Tooltip` | [#33 Keep hover help readable across pointer and focus changes](https://github.com/monstercameron/GoWebFrameWidgets/issues/33) |
| `CommandPalette` | [#34 Make command search configurable and reproduce the preview in copied code](https://github.com/monstercameron/GoWebFrameWidgets/issues/34) |
| `Menu` | [#35 Add nested commands with keyboard-accessible submenus](https://github.com/monstercameron/GoWebFrameWidgets/issues/35) |
| `ContextMenu` | [#36 Make the target surface and popup placement configurable](https://github.com/monstercameron/GoWebFrameWidgets/issues/36) |
| `Menubar` | [#37 Control availability and placement for each top-level menu](https://github.com/monstercameron/GoWebFrameWidgets/issues/37) |
| `Toolbar` | [#38 Support mutually exclusive tools and configurable group spacing](https://github.com/monstercameron/GoWebFrameWidgets/issues/38) |
| `Tabs` | [#39 Offer wrapped tab strips and configurable panel insets](https://github.com/monstercameron/GoWebFrameWidgets/issues/39) |
| `Breadcrumbs` | [#40 Offer a menu for collapsed ancestors and honor disabled navigation](https://github.com/monstercameron/GoWebFrameWidgets/issues/40) |
| `Pagination` | [#41 Keep controlled page state in range and allow direct page jumps](https://github.com/monstercameron/GoWebFrameWidgets/issues/41) |
| `Stepper` | [#42 Make skipping an optional step an explicit action](https://github.com/monstercameron/GoWebFrameWidgets/issues/42) |
| `Tree` | [#43 Allow external selection and expansion after the tree mounts](https://github.com/monstercameron/GoWebFrameWidgets/issues/43) |
| `Form` | [#44 Let custom controls participate in validation and responsive field layouts](https://github.com/monstercameron/GoWebFrameWidgets/issues/44) |
| `Calendar` | [#45 Clear selected dates consistently and format popup labels](https://github.com/monstercameron/GoWebFrameWidgets/issues/45) |
| `TagInput` | [#46 Render duplicate occurrences faithfully and enforce native read-only behavior](https://github.com/monstercameron/GoWebFrameWidgets/issues/46) |
| `Toaster` | [#47 Expose stack spacing and per-toast dismissal controls](https://github.com/monstercameron/GoWebFrameWidgets/issues/47) |
| `Alert` | [#48 Choose announcement urgency independently of tone and position actions](https://github.com/monstercameron/GoWebFrameWidgets/issues/48) |
| `Spinner` | [#49 Add label placement and a motion-free loading indicator](https://github.com/monstercameron/GoWebFrameWidgets/issues/49) |
| `Skeleton` | [#50 Match placeholder dimensions to the content being loaded](https://github.com/monstercameron/GoWebFrameWidgets/issues/50) |
| `EmptyState` | [#51 Support start-aligned and side-by-side empty states](https://github.com/monstercameron/GoWebFrameWidgets/issues/51) |
| `Badge` | [#52 Attach counts to controls and give removable counts clear accessible names](https://github.com/monstercameron/GoWebFrameWidgets/issues/52) |
| `Avatar` | [#53 Handle broken image sources and configure fallback content](https://github.com/monstercameron/GoWebFrameWidgets/issues/53) |
| `Table` | [#54 Control column widths and sticky table height without custom styles](https://github.com/monstercameron/GoWebFrameWidgets/issues/54) |
| `Stat` | [#55 Format metric changes independently of the main value](https://github.com/monstercameron/GoWebFrameWidgets/issues/55) |
| `Descriptions` | [#56 Allow rich values and spanning rows in a description list](https://github.com/monstercameron/GoWebFrameWidgets/issues/56) |
| `Timeline` | [#57 Support semantic timestamps and configurable event markers](https://github.com/monstercameron/GoWebFrameWidgets/issues/57) |
| `Panel` | [#58 Make the scroll limit and body spacing configurable](https://github.com/monstercameron/GoWebFrameWidgets/issues/58) |
| `SplitPane` | [#59 Support flexible pane heights and independent insets](https://github.com/monstercameron/GoWebFrameWidgets/issues/59) |
| `Accordion` | [#60 Allow external expansion changes and configurable section spacing](https://github.com/monstercameron/GoWebFrameWidgets/issues/60) |
| `DataTable` | [#61 Expose search and facet state for saved views](https://github.com/monstercameron/GoWebFrameWidgets/issues/61) |
| `List` | [#62 Keep a valid tab stop and support richer row content](https://github.com/monstercameron/GoWebFrameWidgets/issues/62) |
| `VirtualList` | [#63 Add programmatic scrolling and fixed row layouts](https://github.com/monstercameron/GoWebFrameWidgets/issues/63) |
| `Card` | [#64 Separate card padding and media placement from the frame](https://github.com/monstercameron/GoWebFrameWidgets/issues/64) |
| `FeatureGrid` | [#65 Configure column counts by breakpoint and spacing between cards](https://github.com/monstercameron/GoWebFrameWidgets/issues/65) |
| `Callout` | [#66 Offer compact and icon-free notes with a typed action row](https://github.com/monstercameron/GoWebFrameWidgets/issues/66) |
| `Banner` | [#67 Coordinate sticky announcements with navigation and wrapping actions](https://github.com/monstercameron/GoWebFrameWidgets/issues/67) |
| `StatGrid` | [#68 Allow narrow single-column metrics and compact figures](https://github.com/monstercameron/GoWebFrameWidgets/issues/68) |
| `IndexList` | [#69 Reflow unnumbered entries and allow tags below the title](https://github.com/monstercameron/GoWebFrameWidgets/issues/69) |
| `Carousel` | [#70 Apply disabled state to every navigation path and expose playback control](https://github.com/monstercameron/GoWebFrameWidgets/issues/70) |
| `HoverCard` | [#71 Add controlled visibility and an explicit touch trigger](https://github.com/monstercameron/GoWebFrameWidgets/issues/71) |
| `FileDrop` | [#72 Validate file batches and surface actionable rejection details](https://github.com/monstercameron/GoWebFrameWidgets/issues/72) |
| `DateRangePicker` | [#73 Enforce whole-range rules and match the weekend example](https://github.com/monstercameron/GoWebFrameWidgets/issues/73) |
| `ModeToggle` | [#74 Expose a system preference choice and honor disabled bar controls](https://github.com/monstercameron/GoWebFrameWidgets/issues/74) |
| `CopyField` | [#75 Support live copy values and predictable prompt visibility](https://github.com/monstercameron/GoWebFrameWidgets/issues/75) |
| `CodeBlock` | [#76 Add line annotations and configurable code viewport limits](https://github.com/monstercameron/GoWebFrameWidgets/issues/76) |
| `NavBar` | [#77 Provide compact navigation and keyboard-accessible commands](https://github.com/monstercameron/GoWebFrameWidgets/issues/77) |
| `NavRail` | [#78 Make rail positioning configurable and support iconless collapsed items](https://github.com/monstercameron/GoWebFrameWidgets/issues/78) |
| `Footer` | [#79 Offer plain link columns and custom cell content](https://github.com/monstercameron/GoWebFrameWidgets/issues/79) |
| `AppShell` | [#80 Add a responsive drawer for side navigation and configurable main insets](https://github.com/monstercameron/GoWebFrameWidgets/issues/80) |
| `Hero` | [#81 Collapse unused grid tracks and allow alternate visual placement](https://github.com/monstercameron/GoWebFrameWidgets/issues/81) |
| `PageHeader` | [#82 Place actions beside the heading and support compact headers](https://github.com/monstercameron/GoWebFrameWidgets/issues/82) |
| `SpecSection` | [#83 Configure heading width, rule spacing and section actions](https://github.com/monstercameron/GoWebFrameWidgets/issues/83) |
| `Container` | [#84 Separate content width from gutter and column alignment](https://github.com/monstercameron/GoWebFrameWidgets/issues/84) |
| `Stack` | [#85 Support responsive directions, explicit single columns and independent gaps](https://github.com/monstercameron/GoWebFrameWidgets/issues/85) |
| `Divider` | [#86 Expose separator orientation and configurable rule and label placement](https://github.com/monstercameron/GoWebFrameWidgets/issues/86) |

### [Missing widgets · #87](https://github.com/monstercameron/GoWebFrameWidgets/issues/87)

| Priority | Candidate | Use case |
| --- | --- | --- |
| P1 | `FilterBar` | Share search and facet state across lists, tables and charts |
| P1 | `UploadQueue` | Manage uploads after picking or dropping files |
| P1 | `TreeSelect` | Select hierarchical choices in a compact form |
| P2 | `DataGrid` | Edit spreadsheet-like records |
| P2 | `SortableList` | Reorder tasks and categories |
| P2 | `SplitButton` | Pair a primary action with alternatives |
| P2 | `ImageGallery` | Browse responsive media with an accessible lightbox |
| P2 | `TransferList` | Move items between two named sets |

## Charts

| Component | Proposed work |
| --- | --- |
| `Line` | [#88 Show gaps in sampled data and style individual series](https://github.com/monstercameron/GoWebFrameWidgets/issues/88) |
| `Area` | [#89 Align stacks by X and support percentage areas](https://github.com/monstercameron/GoWebFrameWidgets/issues/89) |
| `Bar` | [#90 Label stacked segments and totals with adjustable spacing](https://github.com/monstercameron/GoWebFrameWidgets/issues/90) |
| `Pie` | [#91 Configure donut thickness and make slice percentages unambiguous](https://github.com/monstercameron/GoWebFrameWidgets/issues/91) |
| `Sparkline` | [#92 Share a scale across sparklines and choose which readings to mark](https://github.com/monstercameron/GoWebFrameWidgets/issues/92) |
| `Scatter` | [#93 Encode a third measure with sized markers and expose point details](https://github.com/monstercameron/GoWebFrameWidgets/issues/93) |
| `Gauge` | [#94 Support calibrated dial labels and formatted readings](https://github.com/monstercameron/GoWebFrameWidgets/issues/94) |
| `Heatmap` | [#95 Distinguish missing cells from zero and support diverging scales](https://github.com/monstercameron/GoWebFrameWidgets/issues/95) |
| `Histogram` | [#96 Set exact bin edges and mark thresholds on the sample axis](https://github.com/monstercameron/GoWebFrameWidgets/issues/96) |
| `Radar` | [#97 Configure each spoke's range, units and label layout](https://github.com/monstercameron/GoWebFrameWidgets/issues/97) |
| `Funnel` | [#98 Show step conversion and drop-off with responsive stage labels](https://github.com/monstercameron/GoWebFrameWidgets/issues/98) |

### [Missing charts · #99](https://github.com/monstercameron/GoWebFrameWidgets/issues/99)

| Priority | Candidate | Use case |
| --- | --- | --- |
| P1 | `Combo` | Compare observations with a target or trend |
| P1 | `BoxPlot` | Compare distributions and outliers |
| P1 | `Waterfall` | Explain changes between two totals |
| P2 | `RangeBand` | Show uncertainty and min/max envelopes |
| P2 | `Treemap` | Explore hierarchical parts of a whole |
| P2 | `Candlestick` | Show open, high, low and close over time |
| P2 | `Sankey` | Trace weighted flows between stages |

## Architecture

See [Which layer should I use?](choosing-a-layer.md) for guidance on the current APIs.

- [#100 Form: add a typed adapter for `validate.TypedForm[T]`](https://github.com/monstercameron/GoWebFrameWidgets/issues/100)
- [#101 Form: support asynchronous saves outside the DOM submit handler](https://github.com/monstercameron/GoWebFrameWidgets/issues/101)
- [#102 DataTable: support a reactive keyed collection without whole-slice replacement](https://github.com/monstercameron/GoWebFrameWidgets/issues/102)
- [#103 DataTable: offer accessible windowed rows for large histories](https://github.com/monstercameron/GoWebFrameWidgets/issues/103)
- [#104 Menu: give custom trigger IDs a safe public contract](https://github.com/monstercameron/GoWebFrameWidgets/issues/104)
- [#105 CI: test published Widgets against each framework release](https://github.com/monstercameron/GoWebFrameWidgets/issues/105)
- [#106 Release engineering: define API compatibility and migration checks before 1.0](https://github.com/monstercameron/GoWebFrameWidgets/issues/106)
- [#107 Tests: report package coverage and exercise browser contracts beyond the demos](https://github.com/monstercameron/GoWebFrameWidgets/issues/107)
- [#108 Performance: track the Wasm cost of one component and the full library](https://github.com/monstercameron/GoWebFrameWidgets/issues/108)
