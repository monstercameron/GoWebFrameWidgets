# Upgrading from v0.14.0

## Framework version

Use GoWebFrameWerks and the fw CLI at v1.11.0 or newer. A corrected
numeric draft no longer marks the field as touched before blur. Use
`FormOpts.Live` for validation on every edit.

## Motion

Use keyed literals for `kit.Common`. Its new `Motion` field is optional.
Omitting it preserves the component defaults. For example, use
`kit.Common{Motion: kit.Motion{Preset: kit.MotionFade, Speed: kit.MotionFast}}`
for a quick entrance. Use `kit.MotionNone` to skip the preset and built-in
presence and list transitions. The replay key is optional. Component state
changes now animate the relevant part automatically.

Use keyed `kit.MoneyOpts` literals. The optional `ValueFn rx.Getter[kit.Amount]`
overrides `Value` for live amounts. Static `Value` callers using keyed literals
need no edits. A positional struct literal must be converted to keyed fields.

## Staged imports

Applications using the development version of `ImportWizardState` should
replace the whole-slice `Rows` signal with `state.SetRows(rows)`. It copies
the input and returns false for a locked draft or invalid IDs. Invalid IDs
clear an editable batch so previously staged rows cannot be submitted in
its place. Read a row with `state.Row(t, id)`, take a draft snapshot with
`state.Rows(t)` or obtain only eligible rows with `state.Accepted()`.

## Custom styles

The component options and tokens cover the stock designs. Applications that
build their own sheets should import `github.com/monstercameron/GoWebFrameWerks/css`.
The four string helpers have been removed.

| Previous expression | Framework expression |
| --- | --- |
| `ds.SX(d)` | `css.Style(css.Decls(d))` |
| `ds.SX(d, base, extra)` | `css.Style(base, css.Decls(d), extra)` |
| `css.Media(query, ds.Decl(d)...)` | `css.Media(query, css.Decls(d))` |
| `ds.Attr(selector, d)` | `css.AttrSel(selector, css.Decls(d))` |
| `ds.Hover(d)` | `css.Hover(css.Decls(d))` |

`kit.SizedSheet` now accepts a framework rule as its first argument. Change
`kit.SizedSheet("display: flex", extra)` to
`kit.SizedSheet(css.Decls("display: flex"), extra)`. A single property such
as `css.DisplayFlex()` also works.

Keep base sheets first. For an empty declaration list, omit the argument.
For example, `css.Style(css.Hover(css.Decls("color: var(--fw-accent)")))`
creates a hover rule without base declarations. The named presets in `ds`
remain sheets. Their initializers now use the same framework functions.

## Options and values

Use keyed literals such as `kit.ButtonOpts{Label: kit.Lit("Save")}`. Added
fields affect positional literals. When comparing `widgets.ListItem` or
`widgets.Description` values, compare record IDs or application data.
Render functions cannot be used as map keys or compared for equality.

### Form submission

1. Define a record for the payload. Create a `validate.NewTypedForm(ctx, initial)`
   and set `Model` in `widgets.FormOpts[T]`. Put defaults on the record.
2. Replace `[]widgets.Field` with `[]widgets.FormField[T]`. Place each control
   definition in `Field` and its registered adapter in `Binding`. The
   [invoice example](../../README.md#widgets) shows a numeric field.
3. Replace the string-map callback with `OnSubmit func(context.Context, T) error`.
   This callback runs asynchronously. Use the supplied context for I/O. Return
   an error implementing `FieldErrors() map[string]string` for field messages.
   Use `Field.Validate` for synchronous input checks.
4. Review what you send. Submission snapshots the **whole record**, including
   hidden and disabled fields. Reference fields must be treated as immutable
   or copied by the application.
5. Remove `State` and `NewFormState`. Use `Model.Peek()` for the typed record
   and the registered field adapters for in-progress text.

The [layer guide](../choosing-a-layer.md) also explains slice and keyed
table sources. Existing slice-based tables can leave `WindowRows` at zero.

## Manifest entries

The comparison includes changes to struct declarations and sheet initializers.
The following entries identify the affected surface for the compatibility job.

### Control sizing

- api:kit.SizedSheet

### Removed helpers

- api:ds.Attr
- api:ds.Decl
- api:ds.Hover
- api:ds.SX

### Sheet initializers

- api:ds.ColStack
- api:ds.ColTight
- api:ds.Heading
- api:ds.Muted
- api:ds.Panel
- api:ds.PlateTitle
- api:ds.Prose
- api:ds.RowBetween
- api:ds.RowWrap
- api:ds.RuleTop
- api:ds.Soft
- api:ds.SrOnly
- api:ds.Status
- api:ds.Strong
- api:ds.TNum

### Equality and map keys

- comparable:kit.KbdOpts
- comparable:kit.MeterOpts
- comparable:kit.ProgressOpts
- comparable:widgets.AvatarOpts
- comparable:widgets.Description
- comparable:widgets.ListItem
- comparable:widgets.StatOpts

### Control options

- api:kit.ButtonOpts
- api:kit.CheckboxGroupOpts
- api:kit.CheckboxOpts
- api:kit.ChipOpts
- api:kit.ColorFieldOpts
- api:kit.Common
- api:kit.MoneyOpts
- api:kit.ComboboxOpts
- api:kit.DateFieldOpts
- api:kit.DisclosureOpts
- api:kit.FieldsetOpts
- api:kit.FileFieldOpts
- api:kit.KbdOpts
- api:kit.LinkOpts
- api:kit.MeterOpts
- api:kit.MultiSelectOpts
- api:kit.NumberFieldOpts
- api:kit.Option
- api:kit.PinInputOpts
- api:kit.ProgressOpts
- api:kit.RadioGroupOpts
- api:kit.RangeSliderOpts
- api:kit.RatingOpts
- api:kit.SearchFieldOpts
- api:kit.SegmentedOpts
- api:kit.SelectOpts
- api:kit.SliderOpts
- api:kit.SwitchOpts
- api:kit.TextFieldOpts
- api:kit.ToggleGroupOpts

### Charts and data

- api:charts.Active
- api:charts.AreaOpts
- api:charts.BarOpts
- api:charts.FunnelOpts
- api:charts.GaugeOpts
- api:charts.HeatmapOpts
- api:charts.HistogramOpts
- api:charts.LineOpts
- api:charts.PieOpts
- api:charts.RadarOpts
- api:charts.ScatterOpts
- api:charts.Series
- api:charts.SparklineOpts
- api:charts.Values

### Widget records and options

- api:widgets.AccordionOpts
- api:widgets.AlertOpts
- api:widgets.AppShellOpts
- api:widgets.AvatarOpts
- api:widgets.BadgeOpts
- api:widgets.BannerOpts
- api:widgets.BarMenu
- api:widgets.BreadcrumbsOpts
- api:widgets.CalendarOpts
- api:widgets.CalloutOpts
- api:widgets.CardOpts
- api:widgets.CarouselOpts
- api:widgets.CodeBlockOpts
- api:widgets.Column
- api:widgets.CommandOpts
- api:widgets.ContainerOpts
- api:widgets.ContextMenuOpts
- api:widgets.CopyFieldOpts
- api:widgets.DataTableOpts
- api:widgets.DateRangePickerOpts
- api:widgets.Description
- api:widgets.DescriptionsOpts
- api:widgets.DividerOpts
- api:widgets.DrawerOpts
- api:widgets.EmptyOpts
- api:widgets.FeatureGridOpts
- api:widgets.Field
- api:widgets.FileDropOpts
- api:widgets.FooterCell
- api:widgets.FooterOpts
- api:widgets.Form
- field:widgets.FormOpts.Fields
- field:widgets.FormOpts.OnSubmit
- api:widgets.FormOpts
- api:widgets.FormState
- api:widgets.NewFormState
- api:widgets.HeroOpts
- api:widgets.HoverCardOpts
- api:widgets.IndexListOpts
- api:widgets.ListItem
- api:widgets.ListOpts
- api:widgets.MenuEntry
- api:widgets.MenuOpts
- api:widgets.ModeToggleOpts
- api:widgets.Moment
- api:widgets.NavBarOpts
- api:widgets.NavRailOpts
- api:widgets.PageHeaderOpts
- api:widgets.PaginationOpts
- api:widgets.PanelOpts
- api:widgets.PopoverOpts
- api:widgets.SkeletonOpts
- api:widgets.SpecSectionOpts
- api:widgets.SpinnerOpts
- api:widgets.SplitOpts
- api:widgets.StackOpts
- api:widgets.StatGridOpts
- api:widgets.StatOpts
- api:widgets.StepperOpts
- api:widgets.SurfaceOpts
- api:widgets.TableOpts
- api:widgets.TabsOpts
- api:widgets.TagInputOpts
- api:widgets.TimelineOpts
- api:widgets.Toast
- api:widgets.ToasterOpts
- api:widgets.ToolItem
- api:widgets.ToolbarOpts
- api:widgets.TooltipOpts
- api:widgets.TreeOpts
- api:widgets.VirtualListOpts
- api:widgets.*FormState.Error
- api:widgets.*FormState.Get
- api:widgets.*FormState.Reset
- api:widgets.*FormState.Set
- api:widgets.*FormState.SetError
- api:widgets.*FormState.Value
- api:widgets.*FormState.Values
- comparable:widgets.FormState
- field:widgets.FormOpts.State
