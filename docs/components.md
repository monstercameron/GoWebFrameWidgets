# Component guide

[Install and configure the library](../README.md#use-it-in-your-app) · [Open the showcase](https://monstercameron.github.io/GoWebFrameWidgets/) · [Choose a layer](choosing-a-layer.md)

| Topic | Guides |
| --- | --- |
| Basics | [Catalogue](#catalogue) · [API rules](#api-rules) · [Themes and languages](#themes-and-languages) · [Motion](#motion) |
| Input | [Typed forms](#typed-forms) · [Control options](#more-control-options) · [Files](#file-selection) · [Upload queues](#upload-queues) |
| Data | [Large lists](#large-lists-and-controlled-fields) · [Totals](#table-totals) · [Record comparison](#comparing-records) · [Imports](#reviewing-an-import) · [Charts](#charts) · [Code blocks](#code-blocks) |
| Composition | [Building a page](#building-a-page) · [Pictures in an article](#pictures-in-an-article) · [Boards and editors](#boards-and-editors) · [Dashboard tiles](#dashboard-tiles-in-reading-order) |

## Catalogue

| Kind | Widgets |
| --- | --- |
| Overlays | `Dialog`, `Drawer`, `Popover`, `Tooltip`, `HoverCard`, `CommandPalette`, `Lightbox` |
| Navigation | `NavBar`, `NavRail`, `BottomBar`, `Tabs`, `Menu`, `ContextMenu`, `Menubar`, `Toolbar`, `Breadcrumbs`, `Pagination`, `Stepper`, `Tree`, `LanguageSwitch`, `NewBackToTop`, `NewSectionNav` |
| Input | `Form`, `Fields`, `Calendar`, `DateRangePicker`, `PeriodPicker`, `TagInput`, `TokenField`, `FileDrop`, `CopyField`, `NewModeToggle`, `TreeSelect`, `SplitButton`, `ExpressionEditor`, `RuleBuilder`, `ImportWizard`, `Repeater`, `EditablePanel` |
| Feedback | `NewToaster`, `NewSpotlight`, `Alert`, `Banner`, `Callout`, `Spinner`, `Skeleton`, `EmptyState`, `Badge`, `Avatar`, `AvatarGroup`, `Icon`, `StatusPipeline` |
| Data | `DataTable`, `Table`, `List`, `ShowMore`, `VirtualList`, `Stat`, `StatGrid`, `IndexList`, `Descriptions`, `Timeline`, `CodeBlock`, `Conversation`, `FilterBar`, `ImageGallery`, `MatrixTable`, `DataGrid`, `NodeEditor`, `FlowSteps`, `RecordRow`, `RecordList`, `SelectionBar`, `ReviewQueue`, `ChangeReview`, `TransferList`, `UploadQueue`, `Video`, `Embed` |
| Layout | `AppShell`, `Container`, `Stack`, `Grid`, `Hero`, `PageHeader`, `SpecSection`, `Card`, `FeatureGrid`, `Carousel`, `Panel`, `SplitPane`, `Accordion`, `Divider`, `Footer`, `DashboardGrid`, `DashboardFlow`, `Board`, `SortableList` |

The controls in `kit` are `Button`, `Link`, `TextField` (single line or growing
text area), `SearchField`, `NumberField`, `DateField`, `ColorField`,
`FileField`, `Select`, `Combobox`, `MultiSelect`, `Checkbox`,
`CheckboxGroup`, `RadioGroup`, `Switch`, `Segmented`, `ToggleGroup`, `Chip`,
`Slider`, `RangeSlider`, `Rating`, `PinInput`, `Fieldset`, `Disclosure`,
`Progress`, `Meter`, `Kbd`, `Image`, `MaskedInput`, `DurationField`,
`CurrencyField`, `Money`, `SignaturePad`, `TimeZoneSelect` and `RelativeTime`.

## API rules

Most components share these conventions.

- `Name(ctx, NameOpts) h.Node`, or `NewName(ctx, NameOpts) *Name` for a widget
  you call methods on (`NewToaster`, `NewModeToggle`). A zero `NameOpts`
  renders something sensible.
- Every user-facing string is a `kit.Text`: `kit.Lit("Save")`,
  `kit.Msg("app.save")` or `kit.Fn(getter)`.
- Two-way state is a `*rx.Signal` named for what it holds (`Value`, `Values`,
  `Open`, `Selected`); a read-only input is an `rx.Getter`.
- A slot of content is `func(ctx) h.Node` named for its place (`Header`, `Body`,
  `Footer`, `Side`, `Media`, `Trailing`); buttons are `[]widgets.Action` named
  `Actions`.
- A link has one `Href`. Paths inside the app navigate without a reload.
- `OnChange` reports the new value and `OnSelect` the selected ids.

## Accessible descriptions

When a screen reader should hear more than the visible label, use
`kit.Description`. It returns the hidden text and the `aria-describedby`
attribute for the element. Place the text beside the element, not inside it,
since text inside a button or link becomes part of its name.

```go
note, by := kit.Description(ctx, "repo-desc", kit.Lit("4,149 commits"))
return h.Div(
	kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Attrs: []h.Item{by}}, Label: kit.Lit("CashFlux")}),
	note,
)
```

## Themes and languages

- `ds.Globals()` includes a CSS reset and puts the tokens on `:root`. Set
  `data-theme="dark"` or `"contrast"` on any element to re-colour what is in it.
- A `widgets.ModeToggle` changes the colours only through its `Root`: wrap the
  page in `mode.Root(items...)`, which sets `data-theme` from `Mode()` and paints
  the background, text, colour scheme and body font. A switch outside `Root`
  changes its own label and nothing else. The document element takes the same
  canvas (background, text colour and `color-scheme`) from the `data-theme` inside
  it, so overscroll and the first frame match the page.
- **No-flash setup.** A page that is rendered on the server can only be right
  from the first paint if the server and the browser pick the same mode. Three
  settings make that so:
  - **One default, first in the list.** `Modes: []string{"dark", "light"}` makes
    dark the mode with no choice. With no choice the page takes contrast or dark
    when the system asks for them and the list offers them, and the first mode
    otherwise. So with dark first the system never moves the page off dark: a
    light system keeps dark until the visitor chooses light. Leave `contrast` out
    unless it must be offered: a visitor whose system asks for more contrast and
    who has made no choice would see the default first and the contrast mode after
    hydration.
  - **Follow only explicit choices, mirrored into a cookie.** `Cookie:
    "gwfw-mode"` copies the choice into a cookie on every change, and following
    the system removes it. At load the stored choice wins, so a cookie that
    disagrees with local storage is corrected.
  - **Seed each request.** The framework renders every request from the request's
    context, so the middleware puts the mode into it. `app.WithSetup` runs for each
    request too, but it receives only the context, and `app.WithProvide` is one
    value for the whole app, so neither can carry a request's mode.

  ```go
  // page wraps the body in the switch's Root. The switch keeps its choice in a cookie.
  func page(ctx context.Context, body ...h.Item) h.Node {
  	mode := widgets.NewModeToggle(ctx, widgets.ModeToggleOpts{Modes: []string{"dark", "light"}, Cookie: "gwfw-mode"})
  	return mode.Root(body...)
  }

  // modeSeed wraps the handler that renders the app. net/http is server-only.
  func modeSeed(next http.Handler) http.Handler {
  	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
  		h := w.Header()
  		h.Set("Accept-CH", "Sec-CH-Prefers-Color-Scheme")
  		h.Set("Critical-CH", "Sec-CH-Prefers-Color-Scheme")
  		h.Add("Vary", "Cookie")
  		h.Add("Vary", "Sec-CH-Prefers-Color-Scheme")
  		if mode := widgets.ModeFromRequest(r, "gwfw-mode", "dark", "light"); mode != "" {
  			r = r.WithContext(widgets.WithMode(r.Context(), mode))
  		}
  		next.ServeHTTP(w, r)
  	})
  }

  // Serve the app with it: mux.Handle("/", modeSeed(a.Handler(app.WithAssets(assets))))
  ```

  `ModeFromRequest` takes the same modes as the switch, in the same order. Its
  cookie read is validated against them, so a forged or stale cookie falls back
  to the hint and then to the default. The hint is the
  `Sec-CH-Prefers-Color-Scheme` client hint, which Chromium sends once asked for
  with `Accept-CH`; `Critical-CH` makes Chromium repeat a first request that lacked the hint. Other
  browsers send no hint, so they see the default first.
- **Vary.** Every response that depends on the cookie or the hint says so with
  `Vary: Cookie, Sec-CH-Prefers-Color-Scheme`, so a shared cache keeps one page
  per mode. Do not cache a page rendered for one mode and serve it to another.
- **Hydration.** When the cookie and the stored choice agree, the server's first
  render and the browser's first render are the same: both read the same mode,
  hydration finds the `data-theme`, `data-mode` and label already right and writes
  nothing, so there is no second paint. When they disagree the browser corrects
  the attribute after it starts, which is the flash the cookie prevents. A visitor
  with no choice and no cookie matches when the server's seed and the system rule
  agree, which the default-first list with `contrast` left out guarantees.
- Use `ds.Config` to choose accent and signal colours,
  corners, density, fonts and any token by name.
  `app.WithGlobalCSS(ds.Config{Accent: ds.Accents[1].Colour, Corners: ds.CornersSoft}.Globals()...)`.
  The theme playground on the Controls page writes this line for you.
- An application's own colours go in `Config.Extra`, so they follow the colour
  modes like the stock tokens. Names start with `--` and not `--fw-`. Use them
  in your own styles with `var(...)`:

  ```go
  app.WithGlobalCSS(ds.Config{
      Extra: []ds.Token{{Name: "--app-yellow", Light: "#F5C400", Dark: "#F2C94C"}},
  }.Globals()...)

  css.Style(css.Decls("background: var(--app-yellow)"))
  ```

  An empty `Dark` takes `Light`, and an empty `Contrast` takes `Dark`, since the
  contrast mode is dark. A bad or repeated name panics at start-up.
- To let people change the theme while the app runs, put `ds.Bind` on the
  element that wraps the page. It follows the configuration and the colour mode:

  ```go
  cfg := rx.NewEqual(ds.Config{}, ds.Config.Equal)

  h.Div(append(ds.Bind(cfg.Get, mode), page, h.Div(h.ID("modal-root")))...)

  // Check what a person typed before you use it.
  next := ds.Config{Accent: ds.Pair{Light: typed}}
  if err := next.Validate(); err != nil {
      problem.Set(err.Error())
  } else {
      cfg.Set(next)
  }
  ```

  Keep `#modal-root` inside that element, or give it a `ds.Bind` of its own, or
  dialogs and menus keep the old theme. In an app that renders only in the
  browser, mount the page after the wrapper, so that overlays find
  `#modal-root` in the document:
  `h.OnMount(func(context.Context, *h.ElRef) { ready.Set(true) }), h.If(ready.Get, page)`.
  A token named in `Tokens` or `Extra` has to
  be in the first configuration. Breakpoints cannot change while the app runs.
- The palette has a yellow beside red and cobalt: `--fw-yellow`. In light mode
  it is a fill, not text, because it is too faint on the light page. Put
  `--fw-yellow-ink` on it, which is at least 4.5:1 against it in all three
  modes, so a yellow badge reads as `background: var(--fw-yellow)` with
  `color: var(--fw-yellow-ink)`.
- `widgets.LanguageSwitch` offers the locales of an app, each named in its own
  language (Español, English, العربية), with `lang`, `hreflang` and the same
  page's address in that locale. Its variants are a list of links, a menu and a
  select. Without `Href` the choice switches the page's language in place; with
  it the choice navigates. `Compact` shows the short code (ES) and keeps the full
  name as the spoken name, so the visible text is part of it.
- Catalogues exist for `en`, `es` and `ar`, in `kit`, `widgets` and `charts`.
  Your bundle's other messages are merged, not replaced. Without the catalogue
  the components' own strings show in English.
- Build with `-tags production` to leave the development warnings out. In a
  development build, a misuse is logged once per message, to the console or
  standard error. `ds.SetWarnSink` sends them elsewhere, `ds.Warnings` lists
  them, and a test that renders widgets calls `dstest.FailOnWarnings(t)` from
  `github.com/monstercameron/GoWebFrameWidgets/ds/dstest` to fail on any.

## Motion

Every control, widget and chart accepts `kit.Common.Motion`. The same options
configure interactions and the optional entrance. Choose
`MotionFade`, `MotionScale`, `MotionSettle`, `MotionRise`, `MotionDrop`,
`MotionLeft` or `MotionRight`. `MotionSettle` scales in from `--fw-scale-settle`,
which suits images. Directions describe physical movement. Try **Motion.Preset**
and **Motion.Speed** in a lab, then use **Replay animation** to see the
effect again without rebuilding the preview.

```go
func saveFeedback(ctx context.Context) h.Node {
    saved := rx.New(0)
    return h.Div(
        widgets.Badge(ctx, widgets.BadgeOpts{
            Common: kit.Common{Motion: kit.Motion{
                Preset: kit.MotionRise, Speed: kit.MotionFast, Replay: saved.Get,
            }},
            Label: kit.Lit("Saved"),
        }),
        kit.Button(ctx, kit.ButtonOpts{
            Label: kit.Lit("Simulate save"),
            OnClick: func() { saved.Update(func(n int) int { return n + 1 }) },
        }),
    )
}
```

For a live amount, set `ValueFn` and update the signal. The displayed text
changes immediately. Feedback plays only when the formatted amount changes.

```go
balance := rx.New(kit.Amount{Minor: 1250, Currency: "USD", Scale: 2})
amount := kit.Money(ctx, kit.MoneyOpts{
    Common: kit.Common{Motion: kit.Motion{Preset: kit.MotionRise}},
    ValueFn: balance.Get,
})
```

| Interaction | What moves |
| --- | --- |
| Disclosure, Accordion, Panel, Tree | The body expands to its content height and collapses on close. Disclosure keeps native details and summary behavior. Browsers without `::details-content` use native toggling. |
| Buttons, toolbar actions, split menus | An accepted action moves its label or icon when a preset is selected. Explicit `ClickFX` takes precedence. Toolbar toggles respond to selection and split menus inherit the preset. |
| Checks, switches, segmented controls, ratings | The changed mark, knob or selected option responds. Large or dynamic groups use CSS state feedback to keep observer counts down. |
| Editing and validation | Error messages, reveal buttons, completed codes and committed slider readouts respond. Dragging and typing stay immediate. |
| Popups, menus, tabs, steps, galleries | The opened surface or newly selected content transitions. Nested menus fade on exit to preserve placement. |
| Sorting, paging, transfers, uploads | Feedback targets sort indicators, the selected page, transfer status or the changed upload. |
| Charts | The active overlay responds to pointer and keyboard entry. Legend switches affect their swatches. Marks move to new data, and lines draw themselves in; see [Charts](#charts). Gauge uses spring motion for live values. |

An explicit preset also plays on mount. Change `Replay` to repeat the entrance
without replacing the element, losing input or resetting focus.

### Scroll-in, stagger and lift

`Trigger: kit.MotionInView` plays the preset once, when the element first
enters the viewport. An element already on screen when it mounts stays visible
and does not play. Content below the fold is held transparent only by the
running client, and only when motion is allowed and the browser has
IntersectionObserver. Server output, no-JavaScript pages, reduced motion and
print always show it. Focus shows held content at once, and so does reduced
motion switched on while it waits. A find-in-page match or an anchor jump scrolls
the content into view, and it plays when it intersects. Replay still plays on a
mounted element. `MotionOnMount`, the zero value, is unchanged.

`Stagger: true` plays the preset on the component's direct children, one after
another, 80 ms apart (`--fw-delay-stagger`). Only the first eight steps are
staggered, so a long list does not wait seconds. It applies to both triggers.
Use it on `widgets.Stack`, `Grid` or `Container`, or on any component whose items
sit directly in its root. A component of your own that wraps its items marks
the wrapper with `data-motion-items`, and the stagger plays on its children.

`Lift: true` raises the element by `--fw-motion-lift` on hover, for pointers
that hover, and on keyboard focus, when reduced motion is not requested. Use it
on linked cards and images. It works without a Preset.

`Trigger` and `Stagger` do nothing without a Preset, and the development checks
report that. Replay repeats a staggered entrance too.

Section reveal: the heading rises, then the body. A `Stack` staggers its items,
and each item is one block, so the heading comes first:

```go
reveal := kit.Common{Motion: kit.Motion{Preset: kit.MotionRise, Trigger: kit.MotionInView, Stagger: true}}
widgets.Stack(ctx, widgets.StackOpts{
    Common: reveal,
    Items: []func(context.Context) h.Node{
        func(ctx context.Context) h.Node { return h.H2(h.T("Pricing")) },
        func(ctx context.Context) h.Node { return h.P(h.T("Simple plans for teams.")) },
    },
})
```

The preset is shared by the whole stack, so the body rises rather than fades.
For a fade-only body, give the body its own element with `MotionFade` and
`MotionInView`; it fades in as it enters the view. No replay signal
is needed for ordinary interactions. Static layout and content components have
no state changes of their own. Their children handle interactions.

The zero value uses component defaults. `MotionNormal` uses the base duration
for explicit effects. `MotionFast` and `MotionSlow` use the corresponding
tokens. `MotionNone` skips configured interaction effects, entrances, presence
transitions and list reordering. CSS hover, focus and other state cues remain
independent. Reduced motion suppresses new effects and cancels active feedback.
An already running Werks presence transition may finish after the preference
changes ([Werks #119](https://github.com/monstercameron/GoWebFrameWerks/issues/119)).

## Images

`kit.Image` is lazy by default and reserves its box from `Width` and `Height`,
so a page does not shift as pictures arrive. `Priority` loads the one picture
above the fold eagerly with high fetch priority; use it once per page, and the
development build warns when a page has more.

```go
kit.Image(ctx, kit.ImageOpts{
	Src:     "/shots/dashboard.png",
	DarkSrc: "/shots/dashboard-dark.png",
	Widths:  []int{720, 1200},
	Sizes:   "(min-width: 48rem) 50vw, 100vw",
	Alt:     kit.Lit("Dashboard with this week's totals"),
	Width:   1200,
	Height:  750,
	Aspect:  kit.ImageAspect16x10,
	Fit:     kit.ImageFitCover,
})
```

`DarkSrc` shows in dark and contrast modes. It follows the nearest
`data-theme`, so a `Mode` on the picture works. Both pictures are lazy, and the
hidden one is never downloaded. `NarrowSrc` swaps in a crop below the md
breakpoint, and `DimInDark` darkens a picture in dark mode through
`--fw-filter-dim`. `Decorative` replaces an empty `Alt` for a picture that
carries no meaning. The frame around the pictures takes `Motion` and `Attrs`.

### Pictures from the person's own device

A chosen, dropped or stored file has no address, so it has no `Src`. Show it
with an `h.PreviewURL` instead. Browsers block such a picture under the default
Content-Security-Policy, so pass `app.WithImagePreviews()` to the application's
`Handler`, or add `img-src 'self' blob:` to a policy of your own.

`kit.ImageOpts.Preview` takes the URL as a getter. While it is zero, on the
server and until you have the file, the picture keeps its place. You own the
URL: it is revoked when the scope it was made in ends. An effect gives each
file its own scope:

```go
picture := rx.New(h.PreviewURL{})
rx.Effect(ctx, func(ctx context.Context, t *rx.Track) {
	var url h.PreviewURL
	if f := file.Get(t); f != nil {
		url = f.PreviewURL(ctx) // revoked when file changes or the page is left
	}
	picture.Set(url)
})
kit.Image(ctx, kit.ImageOpts{Preview: picture.Get, Alt: kit.Lit("Receipt"), Width: 1200, Height: 1600})
```

`LightboxImage.Load` and `GalleryImage.Load` fetch the full size when the viewer
shows the picture or preloads it as a neighbour, never on the server:

```go
widgets.GalleryImage{
	ThumbPreview: thumb.Get, // for the grid; its place is kept while it is zero
	Load: func(ctx context.Context) (h.PreviewURL, error) {
		receipt, err := store.Open(ctx, id) // an h.PreviewSource; may take a while
		if err != nil {
			return h.PreviewURL{}, err // the viewer says the picture could not be loaded
		}
		return h.NewPreviewURL(ctx, receipt), nil // the viewer revokes it
	},
	Alt: kit.Lit("Receipt from the station cafe"),
}
```

Make the URL in the context `Load` is given. The viewer cancels that context and
revokes the URL when the picture is neither shown nor a neighbour, or when the
viewer has closed, and calls `Load` again when it needs the picture again. A
picture that failed is tried again when the viewer comes back to it. A lightbox
`Trigger` for such a picture is a button, because there is no file to link to.

## Typed forms

Merge `widgets.Catalog` alongside `kit.Catalog` for widget text, and
`widgets.Plurals` alongside `kit.Plurals` for its counts. Overlays
render into an element with `id="modal-root"`, or at the end of the body.

For an invoice editor, import `validate` and `rx` from GoWebFrameWerks. The save callback receives the record, and the numeric adapter keeps partial edits out of it.

```go
type Invoice struct{ Quantity float64 }

func invoiceEditor(ctx context.Context, saveInvoice func(context.Context, Invoice) error) h.Node {
	model := validate.NewTypedForm(ctx, Invoice{Quantity: 1})
	quantity := validate.RegisterField(model, "quantity", rx.NewLens(
		func(v Invoice) float64 { return v.Quantity },
		func(v *Invoice, n float64) { v.Quantity = n },
	))
	return widgets.Form(ctx, widgets.FormOpts[Invoice]{
		Model: model,
		Fields: []widgets.FormField[Invoice]{{
			Field: widgets.Field{Name: "quantity", Kind: widgets.FieldNumber,
				Label: kit.Lit("Quantity"), Required: true},
			Binding: widgets.BindTypedField(validate.FloatFieldAdapter(quantity)),
		}},
		OnSubmit: func(ctx context.Context, invoice Invoice) error {
			return saveInvoice(ctx, invoice) // application-provided persistence
		},
	})
}
```

Use `widgets.Form[T]` for records and filter drafts. Supply a
`validate.TypedForm[T]` model and bind each editable field with
`widgets.BindTypedField`. `OnSubmit(ctx, record)` runs outside the DOM event
handler. Reset or navigation cancels the save context. Hidden and disabled
controls skip validation, but their values remain in the record. Choose a
dedicated record type that contains only data the server should receive.

Set `Fold` on a `FieldHeading` to fold the fields up to the next heading. The
heading stays a heading and holds a button with `aria-expanded` and
`aria-controls`. Unlike `Hidden`, folded fields stay registered and are still
validated. They only leave the tab order and the accessibility tree. A field
rejected by its control, by validation, by the error `OnSubmit` returns or by a
link in the error summary opens its fold before it takes focus. A `Hidden`
field in a fold stays hidden. `FoldOpen` controls and reports the state; nil
starts closed.

While `OnSubmit` runs the fields are disabled, so the browser drops the focus.
When the save fails, the first field named by `FieldErrors` takes the focus and
scrolls into view with its message. Without field errors the focus returns to
where it was, or to the submit button, and the message above the fields scrolls
into view. If the person has moved the focus elsewhere in the meantime, it stays
there and nothing scrolls. A custom `Render` has to attach `FieldBinding.Ref` to
a focusable element for this.

The buttons are Cancel, Reset and Submit at the end of the form. Cancel and
Reset show once they have a label. `Actions` adds more before them, such as
"Not now" or "Delete". They never submit the form, also not with Enter, and they
are off while the form is busy; Cancel stays on. Give each a `Variant`, because
the zero value looks like Submit. `BeforeActions` draws content between the last
field and the buttons, such as a live count.

`StickyActions` keeps the buttons at the lower edge while the fields scroll:
above the safe area and a `BottomBar` on a page, and at the lower edge of a
drawer or pane that scrolls. A field that takes the focus stays clear of them. On
a landscape phone the buttons stay at the end of the form. An element around the
form with `overflow: hidden` stops them from sticking.

```go
widgets.Form(ctx, widgets.FormOpts[Rule]{
    Model: model, Fields: fields, OnSubmit: save,
    CancelLabel: kit.Lit("Cancel"),
    Actions: []widgets.Action{{ID: "later", Label: kit.Lit("Not now"), Variant: kit.Ghost, OnClick: later}},
    StickyActions: true,
    BeforeActions: func(ctx context.Context) h.Node { return h.P(h.Text(countText)) },
})
```

In a dialog or drawer the buttons can also sit in the footer: give an `Action` of
the surface the form's ID in `Form`, and set `HideSubmit` on the form so that
there are not two. The form does not show there that it is saving, so give that
`Action` a `Busy` of its own.

### Fields without a form

`widgets.Fields[T]` draws the same fields without a `<form>` and its buttons.
Use it for a calculator whose result follows the record, and for the lines of
a `Repeater` inside a `Form`, where a second `<form>` is not allowed. Read the
record with `model.Value(t)`; a number that is not finished yet leaves the last
one in place.

```go
type Part struct {
	ID     int
	Payee  string
	Amount float64
}

// partLine draws one part of a split payment. Give it to RepeaterOpts.Render.
func partLine(parts *rx.KeyedList[int, Part], tried rx.Getter[bool]) func(context.Context, widgets.RepeaterRow[int, Part]) h.Node {
	return func(ctx context.Context, row widgets.RepeaterRow[int, Part]) h.Node {
		model := validate.NewTypedForm(ctx, row.Value.Peek())
		payee := validate.RegisterField(model, "payee", rx.NewLens(
			func(p Part) string { return p.Payee }, func(p *Part, s string) { p.Payee = s }))
		amount := validate.RegisterField(model, "amount", rx.NewLens(
			func(p Part) float64 { return p.Amount }, func(p *Part, n float64) { p.Amount = n }))
		rx.WatchSync(ctx, func(t *rx.Track) {
			next := model.Value(t)
			parts.UpdateKey(row.Key, func(p *Part) { *p = next })
		})
		text := func(s string) string { return s }
		return widgets.Fields(ctx, widgets.FieldsOpts[Part]{
			Common: kit.Common{Disabled: row.ReadOnly}, Model: model, Columns: 2, Checked: tried,
			Fields: []widgets.FormField[Part]{
				{Field: widgets.Field{Name: "payee", Label: kit.Lit("Payee"), Required: true},
					Binding: widgets.BindTypedField(payee.StringAdapter(func(s string) (string, error) { return s, nil }, text))},
				{Field: widgets.Field{Name: "amount", Kind: widgets.FieldNumber, Label: kit.Lit("Amount"), Required: true},
					Binding: widgets.BindTypedField(validate.FloatFieldAdapter(amount))},
			},
		})
	}
}
```

- **Errors.** Nothing is marked until `Checked` reports true. From then on the
  messages follow each edit. In a form, set the signal behind it when the person
  tries to save; for a calculator, pass `rx.Const(true)`. `Fields` marks and
  does not report, so whoever saves the record decides whether it may be saved.
- **Folds.** A field found wrong opens the fold it is in. The focus stays where
  it is.
- **Enter** does nothing by itself. Inside a `Form` it submits that form, as in
  any other field of it.
- **IDs.** Every `Fields` has an ID of its own, so leave `ID` out in a
  `Repeater`, or make it from the row's key. A control's ID is that ID, a dash
  and the field's `Name`.

## Search, dates and keyboard shortcuts

For remote suggestions in `Combobox` and `MultiSelect`, publish current results
through `OptionsFn` and discard responses to older queries. Set `Filter: true`
when the server already filters. Loading or failed results cannot be selected.
`AllowCustom` still accepts typed text on Enter or blur. Escape restores the
committed choice. In `MultiSelect`, the query stays visible when you tab to
**Select visible**. That action adds enabled matches in order up to `Max` and
calls `OnChange` once if the selection changes. **Select visible** and
**Clear all** stand beside the box and move below it when the container, not
the window, is too narrow for both. Set `NoBatch: true` to leave them out when
the list is short.

New options redraw only the list. The input of a `Combobox`, a `MultiSelect` or
a searchable `Select` stays in the document, with its focus, caret, selection
and input method composition, and the highlight stays on the same option while
that option is still in the list.

`DateField` treats a local date and time as wall-clock text. For time and
local datetime inputs, `Step` is in seconds and defaults to one minute.
Use `"0.5"` for half seconds or `"any"` to allow arbitrary steps. A rejected
edit stays in the input while `Value` retains the last accepted value.

`Calendar.Month` changes the visible month independently of the selection.
`DateRangePicker` counts both endpoints and keeps the first pick pending if
the second would cross an excluded day. For reports, `PeriodPicker` steps
the preset reference day and emits a complete period. Cancelling a custom
edit restores the committed dates without reloading the report. With
`Layout: widgets.PeriodInline` it fits one line in a page head: previous,
the period and next. The period opens the presets and custom range in a
popover, or is plain text when there is nothing to choose. `FormatPeriod`
replaces the date range with the period in words, such as "March 2026", in
both layouts.

For a multi-step shortcut, use `Steps: []kit.KbdStep{kit.Chord("Ctrl++", zoomLabel), kit.Chord("P", printLabel)}`.
Each label can follow the locale. `AriaLabel` or `Label` on the whole shortcut
overrides the individual step names. Use `LinkBlank` for a new tab and
`Download` for a file. In hash mode, internal destinations keep their route
prefix and downloads keep their file URL.

## Building a page

Start with `Container` and `Stack`. Add a dismissible `Banner`, a `Hero` with
an action and a visual, then a `FeatureGrid` of cards. The landing example
on `/layouts` shows the composition at multiple widths using stock tokens.

For a wide main column beside a narrow one, use a `Grid` of three columns.
`FullBelow` gives the narrow item a whole row until the grid has all three, so
at tablet width it does not leave half of its row empty:

```go
widgets.Grid(ctx, widgets.GridOpts{Columns: 3, Items: []widgets.GridItem{
	{Span: 2, Body: article},
	{FullBelow: true, Body: related},
}})
```

A grid counts its columns by the width it is given, not by the window: two from
`--fw-bp-sm` and three or four from `--fw-bp-md`. `Full` takes a whole row at every
width. With `Columns: 0` as many cards as fit share a row, so there is no full
number of columns, and `FullBelow` does nothing.

Use `MenuOpts.TriggerID` for a menu button and `Common.ID` for its wrapper.
Keep those IDs unique. Use `ContextMenuOpts.TriggerID` for a context target
and `BarMenu.TriggerID` for each menubar command. The widget owns the
trigger ID, `aria-controls`, `aria-expanded` and panel `aria-labelledby`
relationship. Leave those attributes out of `Common.Attrs`.

`AppShell` with `NarrowSideDrawer` puts a button under the header that opens
the side drawer. To open it from the header or a `BottomBar` instead, share
`SideOpen` with your own button and set `HideSideTrigger`. Focus returns to the
button that opened the drawer.

`Side` is drawn again when the drawer opens, after the column has left the page,
so an ID inside it is never there twice. Keep state that must outlive that, such
as a search text, in a signal outside `Side`.

## Forms in a dialog or drawer

`BeforeClose` is asked before Escape, the backdrop, the close button or an
action closes the surface. Return false to keep it open with everything the
person typed, ask, and set `Open` to false when they choose to leave. Setting
`Open` never asks. A button marked `Keep` does not close, so it does not ask.

`InitialFocus` names the control in `Body` that gets the focus on opening.
Give the same `h.ElRef` to the field.

`NarrowEdge` moves a drawer to another edge below the medium breakpoint. The
drawer stays mounted when the screen turns, so its contents and the focus
stay too. `Height` applies while it is a top or bottom sheet and `Width` while
it is at a side.

```go
name := &h.ElRef{}
widgets.Drawer(ctx, widgets.DrawerOpts{
    SurfaceOpts: widgets.SurfaceOpts{
        Open: open, Title: kit.Lit("Edit gauge"), Dismissible: true, CloseOnOutside: true,
        InitialFocus: name,
        BeforeClose: func(reason widgets.CloseReason) bool {
            if !dirty.Peek() {
                return true
            }
            confirm.Set(true) // opens a Dialog that sets open to false
            return false
        },
        Body: func(ctx context.Context) h.Node {
            return kit.TextField(ctx, kit.TextFieldOpts{
                Common: kit.Common{Attrs: []h.Item{h.Ref(name)}}, Label: kit.Lit("Name"), Value: value,
            })
        },
    },
    NarrowEdge: widgets.EdgeBottom, Height: widgets.SheetHeightTall,
})
```

The surface that opens last is on top, whatever was mounted first. A `Dialog` can be
in the `Body` of the drawer that opens it, or beside it on the page, with `Open`
false until it is needed. The same goes for `CommandPalette` and `Lightbox`. Up to ten
surfaces can be open at once, and toasts are above them all.

## Phone navigation

A `BottomBar` holds up to five destinations at the bottom of a phone, where a
thumb reaches. Give each a visible `Label` and an `Icon` (or `Leading`), and an `Href` (a
router link, marked `aria-current="page"` on its page and the pages below it) or an `OnClick`
(a button; `Open` sets `aria-expanded`). Put it in `AppShellOpts.BottomBar`.

The columns follow the labels: each is as wide as its word plus an equal share of
the space that is left, and at least a touch target wide. Whether all the labels fit
depends on the words and the font; when they do not, the longest are shortened with
an ellipsis first. The columns stay where
they are when another entry becomes the current one.

At most one link is current: the one whose path is nearest to the page. Between
links to the same path it is the one whose query fits the address, or else the
first. Set `Command` on a link that starts something, so that it is never current
and still has an address to copy or open in a new tab:

```go
items = append(items, widgets.BottomBarItem{
	ID: "add", Label: kit.Lit("Add"), Icon: "+", Href: "/transactions?open=new", Command: true,
})
```

A page that belongs to a destination but has a path of its own, such as
`/duplicates` for "Transactions", marks nothing. Give the destination `Within`:

```go
widgets.NavItem{ID: "transactions", Label: kit.Lit("Transactions"), Href: "/transactions",
	Within: func(path string) bool { return path == "/duplicates" }}
```

While no item names the page, the first item whose `Within` returns true looks
current and has `aria-current="true"`, which says "part of this" and not "this
page". A `BottomBarItem` takes it too, also for a button such as **More**.

`NavItem.Command` does the same as `BottomBarItem.Command` in a `NavRail`, where a command also leaves
`Value` as it is. In a `NavBar`, set `NavLink.Current` to `rx.Const(false)`.

The bar is hidden from the medium width up. While it shows, it publishes its
height as `--w-bottom-bar-space` on the document root, from a global rule in
`ds.Globals()`. `AppShell` leaves that much room at the end of the page, and a
`Toaster` rises above it. A fixed control of your own can read the same
property with a fallback of `0px`, as `var(--w-bottom-bar-space, 0px)`. `Embedded` puts
the bar in the page instead of on the edge of the screen, for a preview.

## Pictures in an article

`widgets.NewLightbox` is a full-screen viewer that any number of elements on the
page can open. Build it once, render `Node` once in the page body, and give each
picture a `Trigger`. A trigger is a link to the full-size file, so the picture
still opens before the client has loaded. A ctrl, cmd, shift or middle click
opens it in a new tab as the browser does.

```go
viewer := widgets.NewLightbox(ctx, widgets.LightboxOpts{
	Images: []widgets.LightboxImage{
		{Src: "/photos/ridge.jpg", Thumb: "/photos/ridge-640.jpg", Alt: kit.Lit("Ridge line at dawn"), Caption: kit.Lit("The ridge from the north trail"), Width: 2400, Height: 1600},
		{Src: "/photos/tower.jpg", Thumb: "/photos/tower-640.jpg", Alt: kit.Lit("Lookout tower"), Width: 1200, Height: 2000},
		{Src: "/photos/valley.jpg", Alt: kit.Lit("Valley in fog"), Caption: kit.Lit("Valley in fog, late October"), Width: 3000, Height: 1800},
	},
	Loop: true,
})

// In the page body, once:
viewer.Node(ctx)

// The banner photo opens picture 0:
viewer.Trigger(0, h.Image("/photos/ridge-640.jpg", "Ridge line at dawn", h.ImageSize(640, 427)))

// A sentence in the text can open picture 2:
h.P(h.T("The valley was still full of fog. "), viewer.Trigger(2, h.T("See the valley")))

// A gallery at the end opens pictures 1 and 2 in the same viewer:
h.Div(viewer.Trigger(1, h.T("Lookout tower")), viewer.Trigger(2, h.T("Valley")))
```

Each picture needs an `Alt`. The viewer shows `Thumb` while the full size
loads, fetches the full size only when it opens, and then loads the
neighbouring pictures. A picture fits the window whole at its own shape and
is never drawn larger than its natural `Width` and `Height`. A swipe, the arrow keys,
or the Previous and Next buttons move between pictures. Home and End jump to
the ends, Escape closes the viewer, and focus returns to the element that
opened it. A single picture has no Previous, Next or counter.

The viewer is dark whatever the page's mode is. Set `Mode` to choose another.

Set `Index` and `Open` to hold the state in your own signals, or call
`viewer.Open(i)` and `viewer.Close()` from code. `NoSwipe` turns the swipe off,
`Preload` changes how many neighbours load, and `OnChange` and `OnToggle`
report the picture and the open state. `widgets.ImageGallery` uses the same
viewer for its grid, with `GalleryImage.Thumb` as the grid's own source.

A picture without an address takes a `Load` instead of `Src`: see
[Pictures from the person's own device](#pictures-from-the-persons-own-device).

## Boards and editors

For a controlled `Board[T]`, pass `LanesFn: lanes.Get` and a stable `Key` that
is unique across all lanes. A new snapshot remounts the cards, so keep
editable card state in your model. Pass the same `Active` signal when
regrouping to restore focus by card ID. Use `AllowMove` to guard destinations
for drag, keyboard and menu moves. Save the old snapshot for undo.

```go
// initial is []widgets.BoardLane[Task]. Each Task has a string ID.
lanes := rx.NewEqual(initial, nil)
key := func(t Task) string { return t.ID }
var previous []widgets.BoardLane[Task]
onMove := func(move widgets.BoardMove) {
    before := lanes.Peek()
    if next, ok := widgets.ApplyBoardMove(before, key, move); ok {
        previous = before
        lanes.Set(next)
    }
}
undo := func() {
    if previous != nil {
        lanes.Set(previous)
        previous = nil
    }
}
```

On a move handle, press Space, use the arrows to pick a destination and
press Enter to move or Escape to cancel. The **Move to** menu appends a card
to another lane. `ToIndex` is the final zero-based position after removal.

Pass `Lane` (a `*rx.Signal[string]` holding a lane ID) to show one lane at a
time below the medium breakpoint. A switch above the board names each lane and
its card count, such as "High, 3 cards", and wraps its chips at 320px. The
other lanes are hidden with CSS, so they are out of the accessibility tree and
no arrow key can drop a card on them, but they stay in every card's **Move to**
menu. After a move from the shown lane the board stays on it, the live region
says where the card went, and the focus goes to the next card (the previous one
when it was last, the switch when the lane is empty). A `Lane` value that names
no lane shows the first lane. With `Lane` nil the lanes stack as before, and
above the breakpoint every lane shows.

`HideMenu` leaves the **Move to** menu out of every card, for cards with controls
of their own on a phone. The handle still moves a card with a pointer, a finger and
the keyboard. `Limit: 5` draws the first five cards of a lane and a button that
shows the rest. The heading still counts all of them, and the card moved last shows
even when its new place is past the limit.

`SortableList` takes the same keys on its handle. Set `MoveButtons` to add a
**Move up** and a **Move down** button beside each handle, so that a person who
cannot drag can still reorder (WCAG 2.5.7); `UpLabel` and `DownLabel` replace
their names, which otherwise name the item in English, Spanish and Arabic. A
button at an end of the list is `aria-disabled`, and a move that reaches the end
hands the focus to the row's other button. With `Items` the list is drawn
again for each new order. Pass `ItemsFn: order.Get` and a unique `Key` to keep
the rows instead: the focused handle or button and the live region survive a new
order, also one that is saved in the background and comes back after `OnMove`.
A grab that is under way follows its item when the order changes, and ends when
the item is gone. A drag near the top or bottom edge of the nearest scrolling
container, or of the window, scrolls it by up to a quarter of
`--fw-size-sortable-edge` in each frame. The controls are at least
`--fw-touch-target` tall and wide, and wrap below the handle on a 320px screen.

`ExpressionEditor` offers its variables in one listbox under the field. While
a word is typed, the arrow keys highlight a match and Enter inserts it at the
caret in place of the word; the field keeps the focus. With nothing highlighted
Enter is a new line, and Escape gives the arrow keys back to the text.
Ctrl+Space highlights the first match, and Tab moves to the list itself. A
variable is inserted as `${id}`; for a language with plain names set
`Token: func(v widgets.ExpressionIdentifier) string { return v.ID }`. For a
long list set `MaxSuggestions`, which keeps the best matches and says how many
more there are, and `SuggestEmpty` to a false value, which opens the list only
while a word is typed. `IdentifiersFn` follows variables that change. Merge
`widgets.Plurals` into the bundle for the translated counts.

Supply diagnostic ranges as UTF-8 byte offsets. The editor
converts them to browser selection offsets and restores selections on undo
and redo. Set `Debounce` to delay `Preview(ctx, draft)`. Honor `ctx.Done()`
during expensive work. Editing or unmounting cancels the request and late
results are discarded. The application owns evaluation.

`NodeEditor` supports keyboard connections and an inspector for selecting
nodes and removing edges. Save the graph with `NodeEditorRef.Snapshot()`
and reopen it with `Restore`. `Lines: EditorLinesDrawn` draws the connections
behind the nodes, for people who look; screen readers keep the inspector, which
names each connection by its two nodes. `EditorNode.Detail` is a quiet second
line under the label. `Compact`, an `rx.Getter[bool]`, shows one column in the
order of the connections, with ports and moves on the selected node only: pass
`observers.MatchMedia(ctx, ds.BelowMD)` for phones. A toolbar of your own binds
its buttons to `NodeEditorRef.CanUndo` and `CanRedo`. For independent processing stages, give each
`StatusPipeline` stage its own state and local retry action. If the
group label becomes blank, the pipeline uses `Common.AriaLabel` and then
the localized "Stage status". `Spinner` and `Skeleton` use the localized
"Loading" whenever their label is blank, including during reactive updates.

Show a graph that must not change with `NodeEditor` and `ReadOnly`, an
`rx.Getter[bool]`. It keeps full contrast and still pans, zooms and selects
nodes, but moving, connecting, removing, undo and redo are refused, and the
editing controls are not rendered. `Restore` still loads a graph. Use it when a flow branches. For a
flow that does not branch, `FlowSteps` draws an ordered list top to bottom
with a line between steps. Each step names its kind (start, action,
condition or end) in the text and has its own outline. `Link` is text on the
line into a step, such as "yes" after a condition. Every step needs a
`Label`; a step without one warns in development.

## Dashboard tiles in reading order

`DashboardGrid` places a tile by row and column. When people arrange their own
dashboard, or the page is read on a phone, use `DashboardFlow` instead: a tile
has an order and a width and nothing else, so the order in the document, the tab
order, the phone layout and the wide layout are one and the same.

```go
widgets.DashboardFlow(ctx, widgets.DashboardFlowOpts{
	Tiles: layout.Get, // rx.Getter[[]widgets.DashboardFlowTile], in reading order
	Fill:  true,
	Tile: func(ctx context.Context, id string) widgets.PanelOpts {
		return widgets.PanelOpts{Title: titles[id], Body: bodies[id]}
	},
})
```

A `Span` is `DashboardFull` (the zero value), `DashboardHalf` or
`DashboardQuarter`, in a grid of four columns. Below the large breakpoint a
quarter is as wide as a half, and below the medium breakpoint every tile takes
the whole row.

Tiles are keyed by `ID`. `Tile` runs once for each ID: reordering, hiding or
adding a tile, or changing its `Span`, sets the placement of the tile and draws
nothing again, so the other tiles keep their elements, what was typed in them
and their keyboard focus. Moving the tile that holds the focus gives the focus
back to the element that had it. Each tile is a `Panel`, so its `Title` is a real
heading inside a section labelled by it; set `PanelOpts.HeadingLevel` to fit the
page, and give every tile a title, because one without it has neither heading
nor name and warns in development. A tile with an empty or repeated ID is left
out.

`Fill` makes the last tile of each row take the room that is left in it, the
last row included, so a lone quarter at the end becomes a full row. Rows are
worked out for each width: where quarters become halves the rows pack
differently, and `Fill` follows. Without `Fill`, a row that cannot take the
next tile ends early and leaves a gap.

## Large lists and controlled fields

`VirtualList` renders a window of fixed-height, single-line options. Supply a
unique ID without whitespace for each item. Pass `Rows` and `Overscan` to
change the defaults of six visible rows and three extra rows on each side.

```go
items := rx.NewKeyedListEqual(rows, func(r widgets.ListItem) string { return r.ID }, nil)
selection := rx.New("")
list := widgets.VirtualList(ctx, widgets.VirtualListOpts{
    Label: kit.Lit("Instruments"), Items: items, Selected: selection,
    OnActivate: func(id string) { openInstrument(id) },
})
```

Arrow keys, Home, End, Page Up, Page Down and type-ahead move focus. Space
selects. Enter selects and activates. For sortable columns use `DataTable`.
Filtering and paging retain selected IDs. Removing a row removes its selection.

For a large table, keep a keyed source and mount a fixed-height window.
With `bills` of type `[]Bill` and a string `ID` on each bill, the setup is

```go
key := func(b Bill) string { return b.ID }
rows := rx.NewKeyedListEqual(bills, key, nil)
table := widgets.DataTable(ctx, widgets.DataTableOpts[Bill]{
    Title: kit.Lit("Bill history"),
    Source: widgets.KeyedTableRows(rows, key, func(id string) string { return id }),
    WindowRows: 20, Overscan: 4,
    Columns: []widgets.Column[Bill]{
        {ID: "id", Title: kit.Lit("Bill"), Value: key, Sortable: true},
    },
})
```

Set `WindowRows` to limit the viewport and `Overscan` to mount extra rows on
each side. The window uses a sticky header and fixed-height, single-line
rows even on phones. `RowHeight` defaults to the touch target token. With
`PageSize` set, scrolling and Home/End stay within the current page while
assistive technology gets row numbers across the full filtered result.
Use pagination alone for wrapping content or `DataGrid` for cell editing.

Keyed tables reuse row identities when scrolling. A price edit can refresh
the price cell without rebuilding an unrelated status filter. Changing the
query, sort or facet can still scan the full source. See the
[10,000-bill benchmarks](measurement-matrix.md#keyed-table-updates).

## Records that contain records

`SubRows` gives a `DataTable` rows below its rows, to any depth. Each parent
gets a button that shows them, and `ExpandedIDs` holds the keys of the open
ones. `Key` must be unique over every level.

```go
expanded := rx.NewEqual([]string{"food"}, slices.Equal[[]string])
table := widgets.DataTable(ctx, widgets.DataTableOpts[Category]{
    Title: kit.Lit("Spending"), Rows: categories,
    Key:     func(c Category) string { return c.ID },
    SubRows: func(c Category) []Category { return c.Subcategories },
    ExpandedIDs: expanded,
    Columns: []widgets.Column[Category]{
        {ID: "name", Title: kit.Lit("Category"), Value: categoryName, Cell: nameLinkAndNote},
        {ID: "amount", Title: kit.Lit("Amount"), Value: amount, Numeric: true, Sortable: true},
        {ID: "actions", Title: kit.Lit("Actions"), Cell: categoryMenu},
    },
})
```

- The button and the indent are in the column marked `RowHeader`, or else the
  first. Its `Value` names the button, also when `Cell` draws the name.
- Sorting orders the rows of each parent among themselves.
- A search or filter keeps the rows above a match and shows them open while it
  lasts, without a change to `ExpandedIDs`. A parent that matches the search
  keeps the rows below it.
- `PageSize` counts top-level rows. The line above the table counts the rows of
  every level, and footers add up the top-level rows alone, since a parent's
  amount usually includes the rows below it.
- Each row is chosen by itself. "Select all" takes the rows that are drawn, and
  a row stays chosen when its parent closes.
- On phones a nested row is stacked like any other and indented as a whole.

It is a plain table with `aria-expanded` buttons, not a `treegrid`: links, menus
and buttons in the cells stay in the tab order and keep their own keys.

For names without controls in a row, use `Tree`. Its nodes take a `Detail` line,
read-only `Trailing` content such as an amount, and an `Href`, which makes the
row a link. A link is followed and not selected.

## Totals beside each week

`Calendar` takes `WeekContent` to draw a summary for each week, such as the
money in and out that week. The grid gets an eighth column, headed by
`WeekLabel`, and on phones each summary moves to a full-width line under its
week. `WeekContent` gets the first date shown in its row, which follows
`WeekStart` or `Monday`. The summary is not a day: it takes no focus, and the arrow, Home and
End keys step over it. Without `WeekContent` the calendar is unchanged.
`WeekContent` is built twice for each week, once for the column and once for
the phone line, so its output must not use element IDs.

```go
widgets.Calendar(ctx, widgets.CalendarOpts{
    Label: kit.Lit("Cash"), DayContent: dayNet,
    WeekLabel: kit.Lit("Week"),
    WeekContent: func(ctx context.Context, first a11y.CalendarDate) h.Node { return weekNet(ctx, first) },
})
```

## A calendar as wide as the page

A `Calendar` is as wide as its days need. With `Fluid` it takes the width of its
place, up to a limit, for a month with an amount in every day. `DayContent` is on a
line below the number, and when the calendar has room its cells are higher and the
number moves to the corner. The size goes by the calendar and not by the window, so
it also fits in a pane. Letters of a larger size never overlap: a month that no
longer fits scrolls sideways in its own box.

```go
widgets.Calendar(ctx, widgets.CalendarOpts{Label: kit.Lit("Money by day"), Fluid: true, DayContent: dayNet})
```

## Printing a matrix

On paper a `MatrixTable` shows every period and every row, without its buttons and
its scrolling box. When that many periods make the columns too narrow for the
amounts, set `PrintPeriods`: twelve months with `PrintPeriods: 6` print as two
tables below each other, each with the row labels, and the summary at the end of the
last one.

## The first day of the week

`Calendar`, `DateRangePicker` and `PeriodPicker` start the week on Sunday.
`Monday`, on the first two, starts it on Monday, and `WeekStart` on any day, for
people whose week starts on Saturday or who choose the day themselves. It is a
pointer because `time.Sunday` is zero.

```go
first := time.Saturday
widgets.Calendar(ctx, widgets.CalendarOpts{Label: kit.Lit("Visit"), Popup: true, WeekStart: &first})
```

`kit.DateField` opens the browser's own calendar, whose first day follows the
browser's language and cannot be set. Use `Calendar` with `Popup`, as above, where
the application decides.

## Day marks that follow the data

`Calendar` reads `DayMeta` once, when it draws a month. When the numbers come
from a query or change while the calendar is on screen, use `DayMetaFn`. It
reads through a track, so the count and the accessible name of each day follow
the data without drawing the calendar again, and the focus stays on the day or
the month button. Give the calendar a `Month` signal and load the numbers for
the month it holds.

```go
counts := rx.NewEqual(map[string]int{}, maps.Equal[map[string]int])
widgets.Calendar(ctx, widgets.CalendarOpts{
    Label: kit.Lit("To-dos"), Month: month,
    DayMetaFn: func(t *rx.Track, day a11y.CalendarDate) widgets.CalendarDayMeta {
        return widgets.CalendarDayMeta{Count: counts.Get(t)[day.ISO()]}
    },
})
```

`DayMetaFn` runs more than once for each day shown, so look the day up rather
than compute it.

## Showing part of a list

`List`, `IndexList` and `ShowMore` take a `Limit`. The first `Limit` rows show,
and a button names the hidden count and opens the rest in place. The button
has `aria-expanded` and `aria-controls`, and it is left out when nothing is
hidden. `Limit` of 0 shows every row. `Open` holds the state when the
application needs it, and `OnToggle` reports each change.

```go
widgets.List(ctx, widgets.ListOpts{Label: kit.Lit("Gauges"), Items: gauges, Limit: 5})

widgets.ShowMore(ctx, widgets.ShowMoreOpts[Bill]{
    Items: rx.Const(bills), Key: func(b Bill) string { return b.ID },
    Render: func(ctx context.Context, b Bill) h.Node { return billRow(ctx, b) },
    Limit: 5,
})
```

Opening keeps focus on the button. When the rows close under focus, focus
moves to the button. Arrow keys, Home and End skip the hidden rows of a `List`.
When an item with the same `Key` changes, `ShowMore` draws that row again and
leaves the others alone.

## Links in text and on their own

`kit.Link` is inline, so in a sentence it wraps with the words around it. That
also makes it only as tall as its text. Set `Standalone` on a link outside
running text, such as one under a paragraph, in a row of buttons or as the value
in `Descriptions`: under a coarse pointer it is then at least `--fw-touch-target`
tall and wide, and with a mouse it looks the same as before.

```go
widgets.Description{Term: kit.Lit("Statement"), Content: func(ctx context.Context) h.Node {
    return kit.Link(ctx, kit.LinkOpts{Label: kit.Lit("March 2026"), Href: "/statements/march", Standalone: true})
}}
```

`Inherit` takes the type size of the text around the link and says nothing about
the target, so a link can have both. The links of `Footer` and `Banner`
are standalone already, and the title of a `RecordRow` has its own target.

## Records in a list

`RecordList` puts `RecordRow`s in a list with a rule between two rows. There is
none above the first or under the last, so the list can fill a `Panel` without
padding. When a record with the same `Key` changes, only its row is drawn
again; keep a row's `Open` signal in the application so that an open editor
stays open.

```go
widgets.RecordList(ctx, widgets.RecordListOpts[Account]{
    Label: kit.Lit("Accounts"), Items: accounts.Get,
    Key:   func(a Account) string { return a.ID },
    Row: func(_ context.Context, a Account) widgets.RecordRowOpts {
        return widgets.RecordRowOpts{Title: kit.Lit(a.Name), Value: kit.Lit(a.Balance)}
    },
})
```

A row stays inert. To let the person open the record, set `Href` (the title
becomes a link; a path in the app goes through the router) or `OnOpen` (a button
that looks like the link, for a record that opens in place). The target covers
the height of the row's text, at least `--fw-touch-target` under a coarse pointer,
and stops short of the row's actions and trailing controls. `MetadataTone` (or
`MetadataToneFn`, for a keyed list) colours the metadata line and puts the tone's
icon before it; the icon is drawn only, so the words must say what needs a look.

## Linking to a section of an accordion

Give each `Section` of an `Accordion` an ID. It is the element ID of the section's
button, so it must be unique on the page, and a link to `#import` scrolls to the
heading. A fragment link does not open the section. To open it too, pass an
`AccordionRef` and call `Reveal`, for example with a query parameter:

```go
func Help(ctx context.Context, rc *router.Context) h.Node {
    ref := &widgets.AccordionRef{}
    ref.Reveal(rc.PeekQuery("open")) // /help?open=import
    return h.Main(
        widgets.Accordion(ctx, widgets.AccordionOpts{Sections: basics, Ref: ref}),
        widgets.Accordion(ctx, widgets.AccordionOpts{Sections: files, Ref: ref}))
}
```

`Reveal` opens the section, scrolls its heading to the top, clear of a bar as high as
`NavBar`, and moves the focus to it. Before the page is rendered it waits for the
accordion that has the ID, so the server's HTML has the section open already. The
scroll is smooth, but not on a page that just appeared, with `MotionNone` or under
reduced motion. An empty ID does nothing, and an ID that no section has is reported in
development. Like any change by code, it does not call `OnChange`.

`Expanded` and `OnChange` name the open sections by index. When the list of sections
can change, use `ExpandedIDs` and `OnChangeIDs`, which name them by `Section.ID`. An ID
in `ExpandedIDs` that no section has stays there, so a section that a filter takes out
is open again when it comes back:

```go
open := kit.NewList("import")
widgets.AccordionOpts{Sections: found, Multiple: true, ExpandedIDs: open}
```

Under a sticky `NavBar` the page already leaves room for the bar, also when it wraps
onto more lines: a heading that is jumped to and a control that gets the focus stop
below it. A page with a sticky bar of its own sets `scroll-padding-top` on its
scroller.

## A folded filter bar

`FilterBarFolded` keeps the search field next to one button and folds the
facets into a drawer. The button is named with the count of facets that are
on, as in "Filters, 2 on", in `en`, `es` and `ar`. The search applies on its
own, as it does in the inline bar, and never applies or drops what is waiting
in the drawer. The facets keep a draft until Apply; set `Live` to apply each
change at once and drop the Apply and Cancel buttons.

A facet takes several values unless `Single` is set. `Control` chooses how it
is edited: buttons (the default), `FacetSelect` or `FacetCombobox`. A facet
that takes several values shows chips with type-ahead, and a `Single` one shows
a select with a button to go back to no value. The query-string encoding does
not depend on the control.

```go
widgets.FilterBar(ctx, widgets.FilterBarOpts{
    State: state, Preset: widgets.FilterBarFolded,
    Facets: []widgets.FilterFacet{
        {ID: "priority", Label: kit.Lit("Priority"), Single: true, Control: widgets.FacetSelect,
            Options: []widgets.FilterOption{{ID: "high", Label: kit.Lit("High")}, {ID: "low", Label: kit.Lit("Low")}}},
    },
    SavedViews: views, ActiveView: current.Get,
    OnSaveView:   func(name string) { save(name, state.Peek()) },
    OnForgetView: func(id string) { forget(id) },
})
```

`OnSaveView` offers a "View name" field and a "Save this view" button; the name
is trimmed and an empty one is refused with a message. `OnForgetView` adds a
button beside each saved view, named after it. `ActiveView` marks the view in
use.
## Choosing rows

`SelectionBar` is the bar for the chosen rows of any list: a count that is a
polite live region, "Select all" when `All` is set, the `Commands` (a button, or a
menu when `Children` is set) and a close button. The actions are disabled while
nothing is chosen. `Selected` is the signal a `DataTable` takes, and `Open` says
that selecting is on, also with nothing chosen yet. Give each `RecordRow` a
`SelectKey` with the same `Selected` and `Selecting: open`, and a checkbox named
by the title leads the row while `Open` is true. A key that leaves `All` leaves
the selection.

Escape closes the bar and returns the focus to where selecting began, unless an
open menu, popup or dialog used the key first. A phone has no Escape, so the bar
has a close button too.

```go
selected, open := rx.NewEqual([]string(nil), slices.Equal[[]string]), rx.New(false)
widgets.SelectionBar(ctx, widgets.SelectionBarOpts{
    Selected: selected, Open: open, All: ids.Get, Fixed: true,
    Commands: []widgets.SelectionAction{
        {Action: widgets.Action{ID: "done", Label: kit.Lit("Mark done")}},
        {Action: widgets.Action{Label: kit.Lit("Move")}, Children: []widgets.MenuEntry{{ID: "move-a", Label: kit.Lit("To savings")}}},
    },
    OnAction: func(id string, keys []string) { /* act on the keys */ },
})
```

With `Fixed`, below the medium breakpoint the bar sits at the bottom edge above the
safe area. Over a `BottomBar` it sits above that bar's `--w-bottom-bar-space`,
and while it is open the page ends above it: the bar publishes its height as
`--w-selection-bar-space` on the document root (FRAMEWORK_ERRORS.md, FW-056), and
`ds.Globals()` pads the body by that much. From the medium width up it stays
where you put it.

## Markdown toolbar

A `TextField` with `Multiline` and `Selection` lets toolbar buttons edit the
text at the caret. Create the handle with `kit.NewTextSelection` and pass it to
the field. `Insert` replaces the selection, `Wrap` places text around it and
keeps the inner text selected, and `Range`, `Text` and `SetRange` read and set
the selection. Offsets are rune offsets into the value.

```go
body := rx.New("")
sel := kit.NewTextSelection()
editor := kit.TextField(ctx, kit.TextFieldOpts{
    Common:     kit.Common{ID: "post-body"},
    Label:      kit.Msg("post.body"),
    Value:      body,
    Multiline:  true,
    TabIndents: true, // Tab indents; Escape, then Tab, leaves the field
    Selection:  sel,
    MaxLength:  4000,
})
bold := kit.Button(ctx, kit.ButtonOpts{Label: kit.Msg("post.bold"), Variant: kit.Ghost,
    OnClick: func() { sel.Wrap("**", "**") }})
link := kit.Button(ctx, kit.ButtonOpts{Label: kit.Msg("post.link"), Variant: kit.Ghost,
    OnClick: func() { sel.Wrap("[", "](https://example.com)") }})
```

A toolbar press reads the field's last selection from the page, so the
caret stays where the user left it. `Insert` and `Wrap` focus the field and
fire `OnInput`, as typing does, and they respect `MaxLength`, `ReadOnly` and
`Disabled`. `Wrap` does nothing when the result would not fit `MaxLength`.
On a page, edits go through the browser's editing command, so Ctrl+Z undoes
them. `TabIndents` adds a description for screen readers that says how to
leave the field. A handle serves one field: the last field that takes it owns
it.

## Table totals

Set `TotalsScope` to `widgets.TotalsAll` (the default), `widgets.TotalsMatched`
(after search and facets) or `widgets.TotalsPage` (after paging). Scrolling a
window leaves the total unchanged. A footer can iterate `footer.Rows(t)`
for custom calculations. For additive values, `SumColumn` caches partial
sums so a keyed edit touches only a block of rows.

```go
type Charge struct{ Cents int64 }

func totalCents(ctx context.Context, footer widgets.TableFooter[Charge]) h.Node {
    total := widgets.SumColumn(ctx, footer, func(c Charge) int64 { return c.Cents })
    return h.Text(func(t *rx.Track) string { return strconv.FormatInt(total(t), 10) })
}

// Set FooterCell: totalCents on the amount column.
```

## More control options

- Set `SelectOpts.Clearable` to offer a reset button in native and searchable
  selects. With `Searchable` and `OptionsFn`, a refresh keeps the open search
  and restores the active choice if it is still enabled and matches.
- `Slider`, `RangeSlider` and the opacity of a `ColorField` are filled with
  `--fw-cyan`, the colour of the primary button. Override that token in
  `ds.Config.Tokens` and both follow.
- Use `RangeSliderOpts.Locked` for a fixed-width interval. During input,
  `MinGap` rounds up and `MaxGap` rounds down to whole steps. If the bounds
  conflict, the minimum wins up to the available width.
- Use `FileDropOpts.ValidateFile` for per-file rules. A rejected batch clears
  the native field. `OnReject` receives zero-based positions and localized
  reasons. The visible error list numbers files starting at one.
- Use `NumberFieldOpts.RawValue` with an `*rx.Signal[string]` for optional
  numbers or to retain trailing zeros. It takes precedence over `Value`.
  `OnInput` receives edits, including clearing. `OnChange` reports valid commits.
- Set `AppShellOpts.Embedded` inside an existing page to avoid a second main landmark.
- `CurrencyFieldOpts.Evaluate` reads a sum such as `12+8.50`. It runs only on
  text that is not a plain amount. While it answers, the field is not invalid
  and a preview under it shows the answer; Enter or blur replaces the text
  with it. The package has no expression evaluator, so the application supplies
  one: `Evaluate` returns the minor units and `ok` false for text it cannot
  read. An unfinished sum is an error only after Enter or blur. `InputMode` defaults to `text` when `Evaluate` is set, because the
  decimal keypad has no `+` or `-`.

## Meter ranges

`MeterOpts.Low` and `MeterOpts.High` divide the bar into ranges, and a line
under the bar names the range of the current value. `Optimum` says which range
is the good one. A meter with neither `Low` nor `High` has one range, so it has
no such line, also when `Optimum` is set. `MidLabel` always shows there while
the value is in no low or high range, so on a meter without ranges it is a line
of your own.

| Set | Line under the bar |
| --- | --- |
| None, or only `Optimum` | None |
| Only `MidLabel` | `MidLabel`, at every value |
| `Low`, `High` or both | The low, middle or high range |
| The same with `Optimum` | Whether the range is good, needs caution or is outside the preferred one |

With only one of `Low` and `High`, everything on the other side of it is the
middle range. An `Optimum` on that side makes it the good one.

## Meter targets

`MeterOpts.Target` draws a tick on the track where a value should be by now,
such as the share of a month that has passed beside the share of a budget
spent. The tick is clamped to `Min` and `Max` and follows the reading
direction. It is decorative, so `MeterOpts.TargetText` says what it marks: the
text sits under the bar and is linked with `aria-describedby`, after any
`Description`. Set `TargetText` whenever you set `Target`; the misuse check
warns when you do not.

```go
kit.Meter(ctx, kit.MeterOpts{
    Label:      kit.Lit("Groceries"),
    Value:      spent.Get,
    Max:        400,
    Target:     monthElapsed,            // rx.Getter[float64]
    TargetText: kit.Lit("Day 12 of 30"),
})
```

## Relative times

`RelativeTime` shows how long ago, or how far ahead, a moment is, such as
"4 minutes ago". Its `At` getter gives the moment, and nothing renders while
the moment is nil or zero. Under a minute it shows `NowLabel`, which defaults to
"just now". The unit is picked for you (minutes, hours, days, weeks, months or
years), and the text comes from the framework's `intl.FormatRelativeTime` in the
current locale. `Wrap` frames the text, for example `Updated 4 minutes ago`.

The element is a `time` with `datetime` and `title` holding the exact moment.
The server renders the element without its text: the text starts when the
element mounts, and one timer keeps it current until the element leaves. The
timer ticks every ten seconds, so the text can lag by up to that. The text is
not a live region, because it changes as time passes rather than announcing
news.

```go
kit.RelativeTime(ctx, kit.RelativeTimeOpts{
    At:   updated.Get, // rx.Getter[time.Time]
    Wrap: func(age string) string { return "Updated " + age },
})
```

## Pointing at a control

`widgets.NewSpotlight` points at a control that is already on the page, which
the popovers, tooltips and dialogs cannot do. Put `spot.Target("export")` in the
control's `Common.Attrs`, render `spot.Note(ctx, kit.Lit("Close"))` once in the
shell, and call `spot.Point("export", kit.Lit("Export is here"))`. Point scrolls
the control into view (at once under reduced motion), rings it with an outline
from the focus tokens, and shows the note. The note is a `role="status"` region
that is on the page before any text is put in it, so each Point is announced,
and a Point at the same control announces again. Nothing is covered or blocked,
and focus stays where it was. The note sits at the bottom of the viewport, clear
of the control that Point has centred, and above a `BottomBar`. Render it in a
router layout, which is where a change of route is seen.

Clear, Close, a press on the pointed control and a change of route take the ring
and the note down. Escape does nothing. A Point at an ID that no control carries
rings nothing, still shows the note, and warns in development. When several
controls carry one ID, Point uses the first of them in the document.

The ring is an outline of `--fw-focus-width`, drawn `--fw-focus-offset` outside
the control, so a box with `overflow: hidden` around the control can cut it off.
`Current` reports the ID last pointed at, or `""` once it is cleared.

## Video and embeds

`widgets.Video` plays a file with the browser's own player, with its controls,
metadata preloaded and playback inline on phones. Give it a `Title`, which is
its accessible name, and a `Src` or `Sources`. `Tracks` carries WebVTT captions,
and `Aspect` picks the frame: `Aspect16x9` (the zero value), `Aspect9x16`,
`Aspect1x1` or `Aspect4x3`. A 9:16 frame is limited in height to 70% of the
viewport. Development builds warn about a missing source, title or captions
track, and about a URL that is not http, https or relative.

`widgets.Embed` plays a YouTube or Vimeo video behind a facade. Until the reader
presses play, the page holds only a link to the provider's watch page, so it
makes no request to the provider and sets no cookies. Pressing the link, without
Ctrl, Cmd, Shift, Alt or a middle click, replaces it with the provider's player
and moves focus into the player. The modifier clicks still open the watch page.
The link is named for what it plays: "Play Me at the zoo, from YouTube". Without
`Poster` the frame is a plain panel, so the page makes no request for an image
either; a poster is best served from your own site. An ID that is not valid for
its provider is refused, and the widget shows a disabled state with no link and
no player. Under reduced motion the player still starts on press, because the
press is the reader's consent; the facade has no transition to drop.

The embed needs one Content-Security-Policy directive:
`frame-src https://www.youtube-nocookie.com https://player.vimeo.com`. The
framework's default policy is `default-src 'self'`, which also governs frames,
and the framework has no option to add a directive. Wrap the handler so that it
appends the directive to the header the framework sends:

```go
// frameSrc adds the players' origins to the policy the framework sends.
type frameSrc struct{ http.ResponseWriter }

func (w frameSrc) WriteHeader(code int) {
    if csp := w.Header().Get("Content-Security-Policy"); csp != "" {
        w.Header().Set("Content-Security-Policy", csp+"; frame-src https://www.youtube-nocookie.com https://player.vimeo.com")
    }
    w.ResponseWriter.WriteHeader(code)
}

// Unwrap lets the framework flush streamed pages through the wrapper.
func (w frameSrc) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func serve(a *app.App, assets fs.FS) {
    handler := a.Handler(app.WithAssets(assets))
    http.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        handler.ServeHTTP(frameSrc{w}, r)
    }))
}
```

The framework has no iframe builder, so the embed builds its iframe from
checked parts. See [`FRAMEWORK_ERRORS.md`](../FRAMEWORK_ERRORS.md) for both gaps.

## File selection

`kit.FileFieldOpts` and `widgets.FileDropOpts` both support `Name` for
multipart forms. Use `OnChange` for the count and `OnFiles` for the actual
selection. Import `github.com/monstercameron/GoWebFrameWerks/web/device`.

```go
selected := rx.NewEqual([]device.File(nil), nil)
field := widgets.FileDrop(ctx, widgets.FileDropOpts{
    Name: "readings", Title: kit.Lit("Attach readings"),
    Multiple: true, Accept: ".csv,text/csv",
    OnFiles: func(files []device.File) {
        // An empty selection clears any previous files.
        selected.Set(files)
    },
})
```

For `kit.FileField`, set `MaxFiles`, `MaxFileBytes`, `MaxTotalBytes` or a
`ValidateFile` callback to check metadata. One failure rejects the entire
batch. The picker announces the file number, name and reason, clears its
native selection, and calls `OnChange(0)` and `OnFiles(nil)` before
`OnReject`. Rejection positions are zero-based. Increment `Reset` to clear
all pickers sharing that signal. A local rejection or Clear action
affects only the current picker.

The browser supplies the name, type, size and last modified time without
reading file contents. Check size before reading and call `file.Bytes(ctx)`
outside the event handler, for example in `app.Go`. Validate uploads again
on the server. `Accept` is a picker hint.

`FileDrop` reports `OnChange(0)` and `OnFiles(nil)` before `OnReject` when
a rejected replacement clears a previous selection. An initial rejection
only calls `OnReject`.

## Upload queues

Use `widgets.UploadQueue` when each accepted batch should join earlier
files. The picker and drop target share validation. A rejected batch
leaves the queue intact. Count and byte limits include completed and
canceled files until you remove them.

Keep one `*widgets.UploadQueueState` per queue. Start fills available slots
up to `MaxConcurrent`. Your `OnStart` callback owns the transfer. Pass the
`UploadItem` it receives to `state.SetProgress(item, percent)` and
`state.Finish(item, failure)`, using `kit.Text{}` for success. Start
transfer work outside the UI event handler and stop it from `OnCancel`.
Retry keeps the row ID and the next Start increments `Attempt`. Late
progress and completion callbacks from the previous attempt return false.
Read `state.Items(t)` reactively or use `state.Snapshot()` for a copy.

## Comparing records

Use `widgets.ReviewQueue` for duplicates and conflicts. Supply stable,
nonempty candidate IDs and distinct version IDs within each candidate.
`ActiveID` controls the comparison and keyboard tab stop. Select multiple
rows to apply an action to the selection in queue order. Skip and Previous
preserve unfinished field choices.

Keep takes the first version. Merge uses the chosen version per field and
defaults unchosen fields to the first version containing them. Reject
stages a rejection. `OnSave` receives a separate snapshot of staged records.
Return false to allow a retry or true to clear just the saved decisions.
Use `RequireConfirm` for a second save press. Changing the decisions
invalidates a pending confirmation.

`FormatValue` changes displayed values. `AnnounceChanges` opts in to reading
formatted values in the source buttons and announcing the staged count.
Formatting leaves raw data available to the application. Remove sensitive
data before passing records to the client if users must never see it.

## Approving proposed changes

Use `widgets.ChangeReview` when an assistant, an import or a rule proposes several
changes and nothing competes per field. Each change shows its `Title`, an optional
`Detail` and its `Fields`, with the value before and the value after. The arrow
between them is drawn only: a screen reader hears "Before" and "After" when it
reaches the checkbox, which the title names. Every change starts chosen, so
leaving one out takes one press.

```go
excluded := rx.NewEqual([]string(nil), slices.Equal[[]string])
widgets.ChangeReview(ctx, widgets.ChangeReviewOpts{
    Common:   kit.Common{Disabled: saving.Get},
    Changes:  proposed.Get,
    Excluded: excluded,
    OnApply:  func(ids []string) { /* make them, then take them out of proposed */ },
    OnReject: func() { proposed.Set(nil) },
})
```

`Excluded` holds the IDs left out. It may name changes that are no longer in the
list: they do not count, and they stay excluded if they come back. Set `Problem`
on a change that cannot be made any more, and say why in it; the change is shown
without a checkbox and is never passed to `OnApply`. The apply button reads
"Make 11 changes" in the plural forms of `widgets.Plurals`, or the words `Apply`
returns, and is disabled when nothing is left. A pressed button that becomes
disabled hands its focus to the group.

## Reviewing an import

Use `widgets.ImportWizard` with a separate `ImportWizardState` for each
batch. Parse the file in your application, assign each row a unique,
nonempty ID and key its values and errors by destination ID. Pass the batch
to `state.SetRows(rows)`. Use `OnMapping` to replace staged rows when the
source mapping changes. Use `state.Row(t, id)` to observe one record and
`state.Rows(t)` when you need a copy of the entire draft.
The review shows 20 rows per page by default. Counts cover the full batch.

Supply `ValidateCell` to recheck edits. Return a translated `kit.Text`
for an invalid value or `kit.Text{}` to clear the error. Without a validator
the wizard trusts each edit. Use `state.Correct` for values the application
has already validated. Mark duplicates with `Duplicate` and set `Included`
to choose their initial state.

Cancel locks the draft until Resume review. Finish calls `OnCommit` once
with an independent copy of the included, error-free rows in source order.
It stays disabled for invalid mappings, ambiguous row IDs, no eligible rows
or a missing callback. Recheck the batch on the server before saving it.

## Charts

Choose a chart by the question the data should answer.

| Use | Constructors |
| --- | --- |
| Trends and uncertainty | `Line`, `Area`, `Sparkline`, `RangeBand`, `Combo`, `Candlestick` |
| Comparisons and changes | `Bar`, `Radar`, `Funnel`, `Waterfall` |
| Distributions and relationships | `Scatter`, `Heatmap`, `Histogram`, `BoxPlot` |
| Shares and flows | `Pie`, `ShareBar`, `Treemap`, `Sankey` |
| A single value | `Gauge` |

Supply a title and reactive data. The chart lab shows sample datasets,
configuration options and the corresponding Go for each chart.

```go
charts.Line(ctx, charts.LineOpts{
	Title:  kit.Lit("Requests"),
	Series: rx.Const([]charts.Series{{Name: kit.Lit("API"), Points: points}}),
})
```

`Line` and `Area` can name each line at its end instead of in a legend: set
`Legend: charts.LegendInline` and each label shows the series' name and the
`FormatY` value of its last point that is not missing. The plot keeps room for
the labels (on the left in right-to-left locales), labels that would overlap are
moved apart, and the legend above the plot returns where the labels do not fit
or when there are more than four series. Series cannot be hidden while the
labels show. Other charts treat `LegendInline` as `LegendAuto`.

Every chart keeps its marks in the page while its data changes, so you can drive
one from a slider: a new value for each frame mounts nothing, and the keyboard
position, the tooltip and the focus stay. What stands for data moves to its new
place over `--fw-duration-long`, and a change on the way starts from where it is:

| Charts | What moves |
| --- | --- |
| `Line`, `Area`, `Sparkline`, `RangeBand`, `Radar`, the lines of `Combo` | Each point of the line, with its area, markers and `Marks`. With another number of points, or gaps in other places, the chart jumps. |
| `Bar`, `Histogram`, `Waterfall`, `Funnel`, `BoxPlot`, `Candlestick`, `Treemap`, the bars of `Combo` | Place and size of each shape, with its label. |
| `Scatter` | Each point. |
| `Pie`, `Sankey` | The angles of the slices; the nodes and links. |
| `Heatmap` | The strength of each cell's colour. A cell that changes to another colour does so at once. |
| `ShareBar` | The width of each part. |
| `Gauge` | The needle, with a spring. |

Axes, grid lines, tick labels and `Annotations` stay mounted and change at once. A
resize jumps, and so do an empty chart that gets data, reduced motion and
`MotionNone`. `Motion.Speed` changes how long the way takes. Marks are matched by
the `Key` of a series, category or candle, by `Keys` in `Bar` or an `ID`, and else by
position: set them when the order can change.

With `XScale: charts.XTime`, the tooltip, the announcement and the data table
leave the time out when every point is at midnight UTC. `FormatXFull` sets how
a time is written in those three places, while `FormatX` keeps the axis; with
only `FormatX` set, it serves both.

`Series.Marks` single out points of a `Line`, `Area` or `Scatter`. `Index` is the
position in `Points` as you pass them, whatever their order. A mark is a small
shape at the point; `Tone` gives it a colour and a shape of its own, and `Draw`
replaces it with your own SVG, with the point as the origin and `currentColor` as
the mark's colour. `Draw` runs again when the data changes, and the drawing goes with
its point. `Label` is printed where it covers no other label or mark, and
is always part of the point's tooltip, announcement and table cell and of the
chart's description. Set `HideLabel` when the drawing needs no words.

An `Annotation` with `Shade: charts.ShadeBelow` or `charts.ShadeAbove` is a
threshold: a line at `At` with that side shaded to the end of the axis, whatever
the axis covers. On `AxisX`, below is before and above is after. `Tone` colours
lines, bands and thresholds.

To show one filled line beside plain ones, use `Line` and set `LineStyle.Fill` for
that series. The axis then includes zero, as in `Area`, unless you set `YDomain`.
`LineStyle.FillFade` and `AreaOpts.FillFade` let the fill fade out towards zero.

```go
charts.Line(ctx, charts.LineOpts{
	Title:  kit.Lit("Balance of the coming weeks"),
	Curve:  charts.CurveStep,
	XScale: charts.XTime,
	Series: rx.Const([]charts.Series{
		{Name: kit.Lit("Balance"), Points: balance, Marks: []charts.Mark{
			{Index: lowest, Label: kit.Lit("Lowest $310"), Tone: charts.ToneWarning},
			{Index: rentDay, Label: kit.Lit("Rent"), HideLabel: true, Draw: drop},
		}},
		{Name: kit.Lit("Without the trip"), Points: otherwise},
	}),
	Styles: []charts.LineStyle{
		{Fill: charts.LineFillStandard, FillFade: true},
		{Weight: charts.StrokeThin},
	},
	Annotations: []charts.Annotation{
		{At: 500, Shade: charts.ShadeBelow, Tone: charts.ToneWarning, Label: kit.Lit("Amount to keep")},
	},
})
```

Here `drop` is a function that returns the drawing:

```go
func drop(context.Context) h.Node {
	return h.Path(h.Attr("d", "M0 2C-3 7-5 9-5 12a5 5 0 0 0 10 0C5 9 3 7 0 2Z"))
}
```

In a `Sankey`, `FormatValue` writes the amounts in the tooltip, the
announcement and the data table, and `SankeyNode.Slot` (1 to 8) pins a node and
the links that leave it to a palette colour. Give the node the slot its category
has in the chart beside it, so the two agree.

## Code blocks

`CodeBlock` does not highlight code itself. It colours what it is given:
`Lines` takes source that is already split into classed tokens, and `Tokenize`
is a hook that makes those lines from `Code`. Token classes are the names in
`widgets.CodeClass` (`CodeKeyword`, `CodeString`, ...), and the chroma and
Pygments short names (`"k"`, `"kt"`, `"nf"`, `"s"`, `"c1"`) are accepted too.
A class the block does not know renders as plain text.

```go
widgets.CodeBlock(ctx, widgets.CodeBlockOpts{
	Title:  kit.Lit("main.go"),
	Lines:  [][]widgets.CodeToken{{{Class: "k", Text: "func"}, {Text: " main() {"}}, {{Text: "}"}}},
	Marked: []int{1},
})
```

Plugging in chroma on the server keeps the highlighter out of the WebAssembly
bundle (`regexp` alone would add to it). Write the hook in a file built only
for the server, map chroma's token types to the short names, and pass the
result to the block as `Lines`, or as `Tokenize` where the server also renders
the block:

Put the code below in a file that builds only for the server (`//go:build !js`),
with the imports `strings`, `github.com/alecthomas/chroma/v2`,
`github.com/alecthomas/chroma/v2/lexers` and `github.com/monstercameron/GoWebFrameWidgets/widgets`.

```go
// chromaClass maps the token types the block colours to their short names.
var chromaClass = map[chroma.TokenType]widgets.CodeClass{
	chroma.Keyword: "k", chroma.KeywordType: "kt", chroma.NameFunction: "nf",
	chroma.LiteralString: "s", chroma.LiteralNumber: "m", chroma.Comment: "c1",
	chroma.NameTag: "nt", chroma.NameAttribute: "na", chroma.GenericInserted: "gi",
	chroma.GenericDeleted: "gd", chroma.GenericHeading: "gh",
}

// chromaTokens lexes src as lang and splits the tokens into lines.
func chromaTokens(lang, src string) [][]widgets.CodeToken {
	lexer := lexers.Get(lang)
	if lexer == nil {
		return nil
	}
	iter, err := lexer.Tokenise(nil, src)
	if err != nil {
		return nil
	}
	var lines [][]widgets.CodeToken
	var line []widgets.CodeToken
	for _, tok := range iter.Tokens() {
		for i, part := range strings.Split(tok.Value, "\n") {
			if i > 0 {
				lines, line = append(lines, line), nil
			}
			if part != "" {
				line = append(line, widgets.CodeToken{Class: chromaClass[tok.Type], Text: part})
			}
		}
	}
	return append(lines, line)
}
```

Pass `Tokenize: chromaTokens` to render the block from `Code` on the server. The
block copies the source (`Code`, or the text of `Lines`), not the tokens. When
the client also renders the block, it needs the same function, so for code
that must not reach the browser compute the lines on the server and send only
the tokens to the page.

`Marked` takes one-based line numbers. A marked line has a bar on its start
edge and is announced as marked, so it does not rely on colour. Lines whose
text is all `inserted` or all `deleted` take the change backgrounds, as a diff
lexer writes them.

## A rail that follows data

Pass `NavRailOpts.GroupsFn` instead of `Groups` when the destinations change
while the app is open, such as pages that people make themselves:

```go
widgets.NavRail(ctx, widgets.NavRailOpts{
	GroupsFn: func(t *rx.Track) []widgets.NavGroup {
		own := widgets.NavGroup{ID: "own", Label: kit.Lit("Your pages")}
		for _, p := range pages.Get(t) {
			own.Items = append(own.Items, widgets.NavItem{ID: p.ID, Label: kit.Lit(p.Name), Icon: "◇", Href: "/pages/" + p.ID})
		}
		return []widgets.NavGroup{{ID: "main", Items: mainItems}, own}
	},
})
```

Items are kept by `ID`, which must be unique in the rail, and groups by
`NavGroup.ID`. A change to some items leaves the focus and the rail's scroll
position alone, also when the focused item itself moves, goes to another group
or changes its `Href`. When the focused item is removed or disabled, the focus
goes to the item after it, or else before it. A group without items is not
drawn, so a list that has yet to load shows no empty heading. Return a new
slice for each change; do not edit the last one in place.

## Drawn icons in a rail or bottom bar

`NavItem.Leading` and `BottomBarItem.Leading` draw a destination's own icon,
such as an SVG, in place of the `Icon` glyph. It is hidden from assistive
technology, so the item keeps its label as its name, and a collapsed `NavRail`
narrows to it.

## Back to top

A long list in a pane or on the page needs a way back to its start.
`NewBackToTop` gives two parts: `Top` is an invisible mark at the start of the
scrolling content, and `Node` (or `Button` with a label of your own) is the
button. The button shows only while the mark is more than
`--fw-size-backtotop-reveal` above the view, and it stays out of the page until
the client has measured the scroll, so the server's HTML neither shows nor
focuses it. Pressing it scrolls to the mark and moves focus there, so the next
Tab reaches the content that follows. Under reduced motion the scroll is
instant.

```go
top := widgets.NewBackToTop(ctx, widgets.BackToTopOpts{Scroller: "ledger"})

// First in the scrolling content, which is the pane with the ID "ledger":
top.Top()

// Anywhere in the page; it floats at the end edge:
top.Node(ctx)
```

Leave `Scroller` empty when the window scrolls. A pane that scrolls must have
`position: relative`, as any absolutely positioned content in a scroller must.
The button sits above the safe area and above a bottom bar: the bar sets
`--w-bottom-bar-space` on the page root, and the button reads it, with zero as
the fallback.

## On this page

`NewSectionNav` is an index of the sections of a long page, beside the content
on a wide screen and a row that scrolls sideways on a phone. Its links are
fragment links, so they work before the client loads. Once the client runs, the
link of the section being read gets `aria-current="location"`: the last
section whose start is above a line a third of the way down the scroller, or the last section once all
of it is in view, so a short final section is read at the end of the page.
`Mark` sets the section's ID and watches it.

```go
sections := []widgets.SectionLink{
	{ID: "summary", Label: kit.Lit("Summary")},
	{ID: "findings", Label: kit.Lit("Findings")},
}
nav := widgets.NewSectionNav(ctx, sections, widgets.SectionNavOpts{Scroller: "report"})

// Beside the content:
nav.Node(ctx, kit.Lit("On this page"))

// On each section, in page order:
h.Section(nav.Mark("summary"), h.H2(kit.Lit("Summary")))
```

Following a link scrolls the section into view, moves focus to it and sets the
fragment, as the browser does. Modifier clicks stay native. `Current(t)` returns
the section being read, for other parts of the page. Use fragment links only on
a page whose router does not use the fragment; a hash-routed app cannot have
both. `Scroller` works as it does for `BackToTop`.
