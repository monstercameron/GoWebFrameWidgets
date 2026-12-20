# CashFlux component coverage

[CashFlux](https://monstercameron.github.io/CashFlux/) needs additional components before a full port. Its public [build manifest](https://monstercameron.github.io/CashFlux/build.json) identified commit [7eadd6e](https://github.com/monstercameron/CashFlux/blob/7eadd6e81a71557865d3af0719f044e19a812554/internal/screens/screens.go) during this review. The registry contains 47 paths and 45 view functions. Three paths open the same Assistant. The table also covers [custom pages](https://github.com/monstercameron/CashFlux/blob/7eadd6e81a71557865d3af0719f044e19a812554/internal/screens/custompage.go) and the shared application shell.

CashFlux uses GoWebComponents v8. Its existing components return different node types. A port would rebuild views in GoWebFrameWerks, connect them to CashFlux data and validate equivalent interactions. This map compares source capabilities. It does not certify a working port or test private accounts.

## Start with the ledger

1. **Preserve amounts.** Store and submit minor units, including negative values and currencies with different decimal scales. `NumberField` alone cannot guarantee lossless entry. Start with [#109](https://github.com/monstercameron/GoWebFrameWidgets/issues/109).
2. **Keep editing safe.** Combine keyed repeatable fields, scoped filters and explicit asynchronous saves. Check duplicate submissions, rejected edits, keyboard focus and undo. See [#113](https://github.com/monstercameron/GoWebFrameWidgets/issues/113), [#112](https://github.com/monstercameron/GoWebFrameWidgets/issues/112) and [#101](https://github.com/monstercameron/GoWebFrameWidgets/issues/101).
3. **Scale the history.** `DataTable` supports paging and `VirtualList` supports a windowed list. A windowed table with resizable columns needs [#111](https://github.com/monstercameron/GoWebFrameWidgets/issues/111), [#102](https://github.com/monstercameron/GoWebFrameWidgets/issues/102) and [#103](https://github.com/monstercameron/GoWebFrameWidgets/issues/103). Use synthetic records with stable IDs.
4. **Separate layout from editing.** The new `Grid` supports responsive columns, spans and full rows. Persisted placement, drag, resize and keyboard moves need [#110](https://github.com/monstercameron/GoWebFrameWidgets/issues/110).

## Route map

The third column lists building blocks, including Grid from this branch. The final column links requirements for the complete workflow. A dash means the reviewed view can be composed from the existing primitives. Every row still needs application bindings and integration tests.

| Route | Workflow | Available building blocks | Remaining work |
| --- | --- | --- | --- |
| `/` | Dashboard tiles and trends | Grid, Card, StatGrid, Sparkline | [#110](https://github.com/monstercameron/GoWebFrameWidgets/issues/110) [#109](https://github.com/monstercameron/GoWebFrameWidgets/issues/109) |
| `/transactions` | Ledger, bulk actions, split rows | DataTable, Toolbar, Dialog, MultiSelect | [#111](https://github.com/monstercameron/GoWebFrameWidgets/issues/111) [#112](https://github.com/monstercameron/GoWebFrameWidgets/issues/112) [#113](https://github.com/monstercameron/GoWebFrameWidgets/issues/113) [#109](https://github.com/monstercameron/GoWebFrameWidgets/issues/109) [#102](https://github.com/monstercameron/GoWebFrameWidgets/issues/102) [#103](https://github.com/monstercameron/GoWebFrameWidgets/issues/103) |
| `/accounts` | Balances, account groups and inline edits | Panel, Descriptions, Disclosure, Form | [#109](https://github.com/monstercameron/GoWebFrameWidgets/issues/109) [#114](https://github.com/monstercameron/GoWebFrameWidgets/issues/114) [#133](https://github.com/monstercameron/GoWebFrameWidgets/issues/133) [#101](https://github.com/monstercameron/GoWebFrameWidgets/issues/101) |
| `/budgets` | Category tree, annual grid and allocations | Tree, Table, Progress, NumberField | [#129](https://github.com/monstercameron/GoWebFrameWidgets/issues/129) [#113](https://github.com/monstercameron/GoWebFrameWidgets/issues/113) [#116](https://github.com/monstercameron/GoWebFrameWidgets/issues/116) [#109](https://github.com/monstercameron/GoWebFrameWidgets/issues/109) |
| `/goals` | Target cards and progress comparisons | Card, Progress, Line, Timeline | [#109](https://github.com/monstercameron/GoWebFrameWidgets/issues/109) [#133](https://github.com/monstercameron/GoWebFrameWidgets/issues/133) [#131](https://github.com/monstercameron/GoWebFrameWidgets/issues/131) |
| `/todo` | List, board and calendar | List, Checkbox, Tabs, Calendar | [#121](https://github.com/monstercameron/GoWebFrameWidgets/issues/121) [#117](https://github.com/monstercameron/GoWebFrameWidgets/issues/117) |
| `/notifications` | Grouped notices, history and read actions | Badge, Timeline, Alert, Toaster | [#114](https://github.com/monstercameron/GoWebFrameWidgets/issues/114) [#112](https://github.com/monstercameron/GoWebFrameWidgets/issues/112) |
| `/assistant`, `/insights`, `/smart` | Ask, insight cards and recommendations | Tabs, Callout, Card, FileDrop, TextField | [#123](https://github.com/monstercameron/GoWebFrameWidgets/issues/123) [#114](https://github.com/monstercameron/GoWebFrameWidgets/issues/114) [#110](https://github.com/monstercameron/GoWebFrameWidgets/issues/110) |
| `/reports` | Date windows, linked charts and annual flows | DateRangePicker, Line, Area, Pie, Bar | [#116](https://github.com/monstercameron/GoWebFrameWidgets/issues/116) [#120](https://github.com/monstercameron/GoWebFrameWidgets/issues/120) [#130](https://github.com/monstercameron/GoWebFrameWidgets/issues/130) [#129](https://github.com/monstercameron/GoWebFrameWidgets/issues/129) |
| `/plan` | Guided assessment and next steps | Stepper, RadioGroup, Callout, Link | [#127](https://github.com/monstercameron/GoWebFrameWidgets/issues/127) |
| `/debt` | Payoff order, payments and scenarios | Table, Slider, Line, NumberField | [#109](https://github.com/monstercameron/GoWebFrameWidgets/issues/109) [#111](https://github.com/monstercameron/GoWebFrameWidgets/issues/111) |
| `/investments` | Positions, benchmark, lots and imports | DataTable, Line, Stat, FileDrop | [#109](https://github.com/monstercameron/GoWebFrameWidgets/issues/109) [#111](https://github.com/monstercameron/GoWebFrameWidgets/issues/111) [#119](https://github.com/monstercameron/GoWebFrameWidgets/issues/119) [#120](https://github.com/monstercameron/GoWebFrameWidgets/issues/120) |
| `/allocate` | Amounts, ranked destinations and remaining funds | Slider, Progress, List, Stat | [#109](https://github.com/monstercameron/GoWebFrameWidgets/issues/109) [#113](https://github.com/monstercameron/GoWebFrameWidgets/issues/113) [#114](https://github.com/monstercameron/GoWebFrameWidgets/issues/114) |
| `/planning` | Projection assumptions and comparisons | NumberField, Slider, Tabs, Area | [#109](https://github.com/monstercameron/GoWebFrameWidgets/issues/109) [#132](https://github.com/monstercameron/GoWebFrameWidgets/issues/132) [#99](https://github.com/monstercameron/GoWebFrameWidgets/issues/99) |
| `/recurring` | Pay cycle, calendar and schedule | Calendar, Timeline, DateField | [#117](https://github.com/monstercameron/GoWebFrameWidgets/issues/117) [#132](https://github.com/monstercameron/GoWebFrameWidgets/issues/132) [#116](https://github.com/monstercameron/GoWebFrameWidgets/issues/116) |
| `/events` | Date ranges and related transactions | DateRangePicker, Dialog, Button | [#133](https://github.com/monstercameron/GoWebFrameWidgets/issues/133) [#112](https://github.com/monstercameron/GoWebFrameWidgets/issues/112) |
| `/networth` | Balance sheet, trend and change bridge | Table, Line, StatGrid | [#131](https://github.com/monstercameron/GoWebFrameWidgets/issues/131) [#109](https://github.com/monstercameron/GoWebFrameWidgets/issues/109) [#129](https://github.com/monstercameron/GoWebFrameWidgets/issues/129) |
| `/health` | Score and prioritized findings | Gauge, Alert, Stat | [#134](https://github.com/monstercameron/GoWebFrameWidgets/issues/134) [#114](https://github.com/monstercameron/GoWebFrameWidgets/issues/114) |
| `/studio` | Formula editor and visual preview | SplitPane, Card, CodeBlock, Tabs | [#125](https://github.com/monstercameron/GoWebFrameWidgets/issues/125) [#110](https://github.com/monstercameron/GoWebFrameWidgets/issues/110) |
| `/household` | Shared settings and member roles | Avatar, Select, Form, Dialog | [#122](https://github.com/monstercameron/GoWebFrameWidgets/issues/122) [#114](https://github.com/monstercameron/GoWebFrameWidgets/issues/114) |
| `/categories` | Nested categories and reassignment | Tree, Combobox, Dialog | [#115](https://github.com/monstercameron/GoWebFrameWidgets/issues/115) [#129](https://github.com/monstercameron/GoWebFrameWidgets/issues/129) |
| `/rules` | Classification criteria and preview | Select, ToggleGroup, Table | [#124](https://github.com/monstercameron/GoWebFrameWidgets/issues/124) [#113](https://github.com/monstercameron/GoWebFrameWidgets/issues/113) |
| `/artifacts` | Image and CSV assets, storage meter | FileField, FileDrop, Meter, List | [#119](https://github.com/monstercameron/GoWebFrameWidgets/issues/119) [#87](https://github.com/monstercameron/GoWebFrameWidgets/issues/87) |
| `/activity` | Change history, detail and undo | Timeline, Drawer, Alert | [#112](https://github.com/monstercameron/GoWebFrameWidgets/issues/112) [#118](https://github.com/monstercameron/GoWebFrameWidgets/issues/118) |
| `/settings` | Grouped preferences and destructive actions | Switch, Fieldset, Dialog, Accordion | [#114](https://github.com/monstercameron/GoWebFrameWidgets/issues/114) [#127](https://github.com/monstercameron/GoWebFrameWidgets/issues/127) |
| `/help` | Searchable help content | SearchField, Accordion, Link, Kbd | — |
| `/about` | Version, links and project details | PageHeader, Descriptions, Link, Footer | — |
| `/admin` | Restricted tables and service controls | DataTable, Form, Banner | [#111](https://github.com/monstercameron/GoWebFrameWidgets/issues/111) [#127](https://github.com/monstercameron/GoWebFrameWidgets/issues/127) [#101](https://github.com/monstercameron/GoWebFrameWidgets/issues/101) |
| `/customize`, `/p/:slug` | Custom pages and dashboard content | Grid, Stack, Panel, Card | [#110](https://github.com/monstercameron/GoWebFrameWidgets/issues/110) [#125](https://github.com/monstercameron/GoWebFrameWidgets/issues/125) |
| `/fields` | Field definitions and ordered choices | Form, Select, TagInput | [#113](https://github.com/monstercameron/GoWebFrameWidgets/issues/113) [#44](https://github.com/monstercameron/GoWebFrameWidgets/issues/44) [#100](https://github.com/monstercameron/GoWebFrameWidgets/issues/100) |
| `/workflows` | Trigger, conditions, actions and trial run | Stepper, Form, Menu | [#124](https://github.com/monstercameron/GoWebFrameWidgets/issues/124) [#113](https://github.com/monstercameron/GoWebFrameWidgets/issues/113) |
| `/appearance` | Theme selection and color swatches | ModeToggle, ColorField, Segmented | [#12](https://github.com/monstercameron/GoWebFrameWidgets/issues/12) |
| `/setup` | Step validation and onboarding | Stepper, Fieldset, RadioGroup, Button | [#100](https://github.com/monstercameron/GoWebFrameWidgets/issues/100) [#101](https://github.com/monstercameron/GoWebFrameWidgets/issues/101) |
| `/credit` | Score and history with unknown values | Gauge, Bar, Line | [#134](https://github.com/monstercameron/GoWebFrameWidgets/issues/134) [#88](https://github.com/monstercameron/GoWebFrameWidgets/issues/88) |
| `/loans` | Balances, payments and schedules | NumberField, Table, DateField | [#109](https://github.com/monstercameron/GoWebFrameWidgets/issues/109) [#116](https://github.com/monstercameron/GoWebFrameWidgets/issues/116) |
| `/bills`, `/subscriptions` | Upcoming charges and price changes | List, Calendar, Badge, Stat | [#117](https://github.com/monstercameron/GoWebFrameWidgets/issues/117) [#114](https://github.com/monstercameron/GoWebFrameWidgets/issues/114) [#109](https://github.com/monstercameron/GoWebFrameWidgets/issues/109) |
| `/members` | People, roles and multi-owner selection | Avatar, MultiSelect, Dialog | [#122](https://github.com/monstercameron/GoWebFrameWidgets/issues/122) [#115](https://github.com/monstercameron/GoWebFrameWidgets/issues/115) |
| `/split` | Per-person allocations and total validation | MultiSelect, NumberField, Fieldset | [#109](https://github.com/monstercameron/GoWebFrameWidgets/issues/109) [#122](https://github.com/monstercameron/GoWebFrameWidgets/issues/122) [#113](https://github.com/monstercameron/GoWebFrameWidgets/issues/113) |
| `/widget-builder` | Node graph, ports and live preview | SplitPane, Toolbar, Panel | [#126](https://github.com/monstercameron/GoWebFrameWidgets/issues/126) [#110](https://github.com/monstercameron/GoWebFrameWidgets/issues/110) |
| `/widget-manager` | Widget catalogue and configuration | Card, FeatureGrid, Drawer | [#110](https://github.com/monstercameron/GoWebFrameWidgets/issues/110) [#133](https://github.com/monstercameron/GoWebFrameWidgets/issues/133) |
| `/documents` | Source acquisition, mapping and review | FileDrop, Stepper, DataTable | [#119](https://github.com/monstercameron/GoWebFrameWidgets/issues/119) [#118](https://github.com/monstercameron/GoWebFrameWidgets/issues/118) [#87](https://github.com/monstercameron/GoWebFrameWidgets/issues/87) |
| `/duplicates` | Compare candidates and act on groups | Card, CheckboxGroup, Dialog | [#118](https://github.com/monstercameron/GoWebFrameWidgets/issues/118) |
| `/plans` | Plan comparison and calls to action | Grid, Card, Table, Button | — |
| `/sync` | Device and server status, conflicts | Badge, Alert, Dialog, Progress | [#127](https://github.com/monstercameron/GoWebFrameWidgets/issues/127) [#118](https://github.com/monstercameron/GoWebFrameWidgets/issues/118) |
| Shared shell | Rail, quick actions, search, lock and status | AppShell, NavRail, Drawer, CommandPalette, PinInput | [#128](https://github.com/monstercameron/GoWebFrameWidgets/issues/128) [#127](https://github.com/monstercameron/GoWebFrameWidgets/issues/127) [#80](https://github.com/monstercameron/GoWebFrameWidgets/issues/80) |

## New issues by priority

P1 covers core data entry, daily activity and dashboard/report foundations. P2 covers specialized tools and presentation. These priorities are suggested implementation order. Every issue includes the corresponding CashFlux code, a typed API proposal and a test scenario.

| Priority | Component | Requirement |
| --- | --- | --- |
| P1 | CurrencyField and Money | [#109](https://github.com/monstercameron/GoWebFrameWidgets/issues/109) preserve exact minor units from entry to ledger display |
| P1 | DashboardGrid | [#110](https://github.com/monstercameron/GoWebFrameWidgets/issues/110) support editable, keyboard-operable dashboard tiles |
| P1 | DataTable | [#111](https://github.com/monstercameron/GoWebFrameWidgets/issues/111) add controlled column resizing, totals and busy-state handling |
| P1 | FilterBar | [#112](https://github.com/monstercameron/GoWebFrameWidgets/issues/112) compose saved views, scoped chips and grouped facets |
| P1 | Repeater | [#113](https://github.com/monstercameron/GoWebFrameWidgets/issues/113) edit keyed form rows with per-row validation and a summary |
| P1 | RecordRow | [#114](https://github.com/monstercameron/GoWebFrameWidgets/issues/114) support settings, findings and independent row actions |
| P1 | TreeSelect | [#115](https://github.com/monstercameron/GoWebFrameWidgets/issues/115) offer searchable hierarchical pickers with create and multi-select |
| P1 | PeriodPicker | [#116](https://github.com/monstercameron/GoWebFrameWidgets/issues/116) add report presets and previous or next period navigation |
| P1 | Calendar | [#117](https://github.com/monstercameron/GoWebFrameWidgets/issues/117) add controlled month, day content and an agenda view |
| P1 | ReviewQueue | [#118](https://github.com/monstercameron/GoWebFrameWidgets/issues/118) compare records, stage decisions and support undo |
| P1 | ImportWizard | [#119](https://github.com/monstercameron/GoWebFrameWidgets/issues/119) map input columns and review staged rows before commit |
| P1 | Chart interactions | [#120](https://github.com/monstercameron/GoWebFrameWidgets/issues/120) link category colors and explicit drill-through across views |
| P2 | Board | [#121](https://github.com/monstercameron/GoWebFrameWidgets/issues/121) move keyed cards between grouped lanes |
| P2 | AvatarGroup | [#122](https://github.com/monstercameron/GoWebFrameWidgets/issues/122) show shared ownership and overflow accessibly |
| P2 | Conversation | [#123](https://github.com/monstercameron/GoWebFrameWidgets/issues/123) compose a streaming thread, attachments and turn actions |
| P2 | RuleBuilder | [#124](https://github.com/monstercameron/GoWebFrameWidgets/issues/124) edit typed conditions and actions with a readable preview |
| P2 | ExpressionEditor | [#125](https://github.com/monstercameron/GoWebFrameWidgets/issues/125) insert variables and show validation ranges and preview results |
| P2 | NodeEditor | [#126](https://github.com/monstercameron/GoWebFrameWidgets/issues/126) connect typed ports with an inspector and non-pointer controls |
| P2 | StatusPipeline | [#127](https://github.com/monstercameron/GoWebFrameWidgets/issues/127) show independent device, service and processing states |
| P2 | Icon | [#128](https://github.com/monstercameron/GoWebFrameWidgets/issues/128) share typed scalable symbols across actions and navigation |
| P2 | MatrixTable | [#129](https://github.com/monstercameron/GoWebFrameWidgets/issues/129) support hierarchical rows and fixed headers for period comparisons |
| P2 | Sankey | [#130](https://github.com/monstercameron/GoWebFrameWidgets/issues/130) render an accessible flow diagram with weighted links |
| P2 | Waterfall | [#131](https://github.com/monstercameron/GoWebFrameWidgets/issues/131) explain signed changes between opening and closing balances |
| P2 | Combo | [#132](https://github.com/monstercameron/GoWebFrameWidgets/issues/132) align signed event marks with a running time series |
| P2 | EditablePanel | [#133](https://github.com/monstercameron/GoWebFrameWidgets/issues/133) switch between summary and inline editing without losing a draft |
| P2 | Gauge | [#134](https://github.com/monstercameron/GoWebFrameWidgets/issues/134) support complete progress rings and unavailable scores |

## Keep the application boundary clear

- **Reuse the chart types.** [CashFlux chart specs](https://github.com/monstercameron/CashFlux/blob/7eadd6e81a71557865d3af0719f044e19a812554/internal/chartspec/chartspec.go) map to Line, Area, Bar and Pie with `Donut`. The annual flow, net-worth bridge and pay-cycle timeline use separate graphics. The library should render supplied values and preserve missing observations. CashFlux calculates balances and decides what a drill-through means.
- **Use typed options and stock tokens.** Configuration for density, slot placement, tone, spacing, columns, breakpoints, enabled state and motion belongs in the component API. Applications should not need CSS selectors or raw style maps. Test English, Spanish and Arabic RTL, reduced motion, contrast and keyboard access.
- **Keep sensitive logic in CashFlux.** The app owns authorization, encryption, sync, persistence, reconciliation, FX, financial calculations, import parsing, workflow execution, formula evaluation and assistant requests. The widget library accepts view models and emits user intent. Use synthetic fixtures and no credentials.
- **Validate before adoption.** Try an isolated screen with both frameworks in separate builds. Compare focus, keyboard actions, error recovery, submitted values, accessibility and real browser performance on the same fixture. Check [compatibility](choosing-a-layer.md#compatibility) before upgrading either module.
