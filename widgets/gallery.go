package widgets

import (
	"context"
	"strconv"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/anim"
	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"gowebframewidgets/ds"
	"gowebframewidgets/kit"
)

var accordionSections = [][2]string{
	{"Zeroing the dial", "Rest the plunger on the reference block, then turn the bezel until the needle sits at 0. Lock the bezel before measuring."},
	{"Reading the revolution counter", "The small hand counts whole turns of the main needle. Add hundreds from the counter to the main scale reading."},
	{"Storing the instrument", "Retract the plunger, fit the cap and store the indicator face up, away from magnetic bases."},
}

func Gallery(ctx context.Context, f *Filter) h.Node {
	toasts := a11y.NewToastManager(ctx, a11y.WithMaxToasts(3), a11y.WithDefaultDuration(4*time.Second))
	// Mirror the active toasts into a keyed list so anim.ForFLIP can animate them.
	toastList := rx.NewKeyedList([]a11y.ToastItem{}, func(it a11y.ToastItem) string { return it.ID })
	rx.WatchSync(ctx, func(t *rx.Track) { rx.Reconcile(ctx, toastList, toasts.Items(t)) })
	toastTrans := anim.Slide(anim.SlideUp, anim.WithDistance(14), anim.WithDuration(200*time.Millisecond))
	toastFLIP := anim.FLIPOpts{Duration: 220 * time.Millisecond, Easing: "cubic-bezier(0.2, 0, 0, 1)", Enter: &toastTrans, Exit: &toastTrans, PopLayout: true}
	notify := func(title, msg string) {
		toasts.Push(a11y.ToastItem{Title: title, Message: msg, Level: a11y.ToastSuccess})
	}

	dlg := a11y.NewDialog(ctx, a11y.DialogOptions{CloseOnBackdrop: true})
	// The drawer is the same dialog controller; anim.Slide brings the panel in from the edge.
	drawer := a11y.NewDialog(ctx, a11y.DialogOptions{CloseOnBackdrop: true})

	unit := rx.New("\u00b5m")
	unitItem := func(u string) a11y.MenuItem {
		return a11y.MenuItem{ID: "unit-" + u, Label: u, CheckedFn: func(t *rx.Track) bool { return unit.Get(t) == u }, OnSelect: func() { unit.Set(u) }}
	}
	menu := a11y.NewMenu(ctx, a11y.MenuOptions{Items: []a11y.MenuItem{unitItem("\u00b5m"), unitItem("mm"), unitItem("in")}})
	// anim.If keeps the menu mounted until its exit transition has played.
	menuPanelNode := anim.If(menu.OpenSignal().Get, anim.Scale(anim.WithDuration(140*time.Millisecond)), func(context.Context) h.Node {
		items := []h.Item{menuPanel, menu.Menu()}
		for i, it := range menu.Items() {
			items = append(items, h.Li(menu.Item(i), h.T(it.Label)))
		}
		return h.Ul(items...)
	})

	acc := a11y.NewAccordion(ctx, len(accordionSections), a11y.AccordionOptions{InitialOpen: []int{0}})
	accNodes := []h.Item{ds.RuleTop}
	for i, s := range accordionSections {
		i, body := i, s[1]
		open := rx.At(acc.IsExpanded, i)
		accNodes = append(accNodes, h.Div(
			h.Button(accTrigger, h.Type("button"), acc.Trigger(i), h.T(s[0]),
				h.Span(accMark, h.Aria("hidden", "true"), h.BindAttr("data-open", func(t *rx.Track) string { return strconv.FormatBool(open(t)) }), h.T("+"))),
			// The panel keeps its region semantics; anim.Collapse animates the content.
			h.Div(h.ID(acc.PanelID(i)), h.Role("region"), h.Aria("labelledby", acc.TriggerID(i)),
				anim.If(open, anim.Collapse(anim.WithDistance(160)), func(context.Context) h.Node {
					return h.P(ds.Status, css.Style(css.PaddingY(css.Rem(0.6))), h.T(body))
				})),
		))
	}

	steps := a11y.NewStepper(ctx, a11y.StepperOptions{Linear: true, Steps: []a11y.StepDef{{ID: "zero", Label: "Zero the dial"}, {ID: "read", Label: "Take readings"}, {ID: "sign", Label: "Sign off"}}})
	// anim.NewSpringSignal eases the meter toward the number of completed steps.
	stepGoal := func(t *rx.Track) float64 {
		done := 0
		for i := 0; i < 3; i++ {
			if steps.IsCompleted(t, i) {
				done++
			}
		}
		return float64(done) * 100 / 3
	}
	stepSpring := anim.NewSpringSignal(ctx, anim.SpringSnappy, stepGoal)
	stepNotes := []string{"Turn the bezel until the needle rests on 0, then lock it.", "Record ten readings across the travel of the plunger.", "Check the readings against tolerance and sign the record."}
	stepItems := []h.Item{stepListStyle, h.Aria("label", "Calibration steps")}
	stepPanels := []h.Item{}
	for i, s := range []string{"Zero the dial", "Take readings", "Sign off"} {
		stepItems = append(stepItems, h.Li(stepStyle, steps.Step(i), h.T(strconv.Itoa(i+1)+". "+s)))
		stepPanels = append(stepPanels, steps.Panel(i, el("p", ds.Status, stepNotes[i])))
	}

	// Chips live in a keyed list so anim.ForFLIP can animate adds, removes and reorders.
	chipList := rx.NewKeyedList([]string{"bench A", "metric"}, func(s string) string { return s })
	chips := a11y.NewChipList(ctx, a11y.ChipListOptions{Initial: []string{"bench A", "metric"}, Max: 6,
		OnChange: func(next []string) { rx.Reconcile(ctx, chipList, next) }})
	chipTrans := anim.Scale(anim.WithDuration(180 * time.Millisecond))
	chipFLIP := anim.FLIPOpts{Duration: 220 * time.Millisecond, Easing: "cubic-bezier(0.2, 0, 0, 1)", Enter: &chipTrans, Exit: &chipTrans, PopLayout: true}
	draft := rx.New("")

	treeNodes := []a11y.TreeNode{
		{ID: "lab", Label: "Metrology lab", Children: []a11y.TreeNode{
			{ID: "a", Label: "Bench A", Children: []a11y.TreeNode{{ID: "di12", Label: "Dial indicator DI-12"}, {ID: "mc3", Label: "Micrometer MC-3"}}},
			{ID: "b", Label: "Bench B", Children: []a11y.TreeNode{{ID: "gb", Label: "Gauge block set"}, {ID: "hg", Label: "Height gauge HG-1"}}},
		}},
	}
	tree := a11y.NewTreeView(ctx, a11y.TreeOptions{Label: "Instruments", InitialExpanded: []string{"lab", "a"}, Nodes: treeNodes, OnSelect: func(id string, sel bool) {
		if sel {
			notify("Selected", "Instrument "+id+" selected in the tree.")
		}
	}})
	var renderTree func(nodes []a11y.TreeNode) h.Node
	renderTree = func(nodes []a11y.TreeNode) h.Node {
		items := []h.Item{}
		for _, n := range nodes {
			n := n
			li := []h.Item{h.Div(treeItem, tree.Item(n.ID), h.T(n.Label))}
			if len(n.Children) > 0 {
				li = append(li, anim.If(func(t *rx.Track) bool { return tree.IsExpanded(t, n.ID) }, anim.Collapse(anim.WithDistance(120)), func(context.Context) h.Node {
					return h.Ul(treeGroup, h.Role("group"), renderTree(n.Children))
				}))
			}
			items = append(items, h.Li(append([]h.Item{listNone}, li...)...))
		}
		return h.Fragment(items...)
	}

	tip := a11y.NewTooltip(ctx, a11y.TooltipOptions{})
	place := a11y.ComputeOverlayPosition(a11y.Rect{X: 20, Y: 8, Width: 120, Height: 32}, a11y.Rect{Width: 220, Height: 40}, a11y.Rect{Width: 360, Height: 400},
		a11y.PositionOptions{Placement: a11y.Top, Offset: 8, Padding: 8, Flip: true, Shift: true})

	prog := a11y.NewProgressBar(ctx, a11y.ProgressOptions{Max: 100, Label: "Self-test progress"})
	// The bar fill follows the value through a native spring instead of a CSS transition.
	fillSpring := anim.NewSpringSignal(ctx, anim.SpringSnappy, prog.Percent)
	var stopTest func()
	runTest := func() {
		if stopTest != nil {
			stopTest()
		}
		prog.ValueSignal().Set(0)
		stopTest = rx.Every(ctx, 60*time.Millisecond, func() {
			if v := prog.ValueSignal().Peek() + 4; v < 100 {
				prog.ValueSignal().Set(v)
			} else {
				prog.ValueSignal().Set(100)
				stopTest()
				notify("Self-test passed", "All 20 points within \u00b16 \u00b5m.")
			}
		})
	}

	return h.Div(gridStyle,
		card(f, "overlay", "0.8.0", "Dialog and drawer", "a11y.Dialog traps focus, closes on Escape and returns focus to the button. The drawer is the same controller anchored to an edge.",
			h.Div(ds.RowWrap,
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Attrs: []h.Item{dlg.Trigger()}}, Label: kit.Lit("Recalibrate DI-12")}),
				kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Attrs: []h.Item{drawer.Trigger()}}, Label: kit.Lit("Open the instrument log"), Variant: kit.Secondary})),
			h.Portal("#modal-root", func(context.Context) h.Node {
				return h.Fragment(
					anim.If(dlg.IsOpen, ds.FadeTrans, func(context.Context) h.Node {
						return h.Div(scrimStyle, dlg.Backdrop(),
							// The scrim fades; the dialog itself scales in on top of it.
							anim.If(dlg.IsOpen, anim.Scale(anim.WithDuration(180*time.Millisecond)), func(context.Context) h.Node {
								return h.Div(dialogStyle, dlg.Dialog(),
									h.H2(ds.Heading, dlg.Title(), h.T("Recalibrate DI-12?")),
									h.P(ds.Prose, dlg.Desc(), h.T("The indicator goes out of service for about ten minutes while you zero it and take readings.")),
									h.Div(ds.RowWrap,
										btn(ctx, kit.Primary, "Start recalibration", func() { dlg.Close(); notify("Recalibration started", "DI-12 is out of service.") }),
										btn(ctx, kit.Secondary, "Keep it in service", dlg.Close)))
							}))
					}),
					// Drawer: a fading scrim plus an anim.Slide panel from the edge.
					anim.If(drawer.IsOpen, ds.FadeTrans, func(context.Context) h.Node {
						return h.Div(drawerScrimStyle, drawer.Backdrop())
					}),
					anim.If(drawer.IsOpen, ds.DrawerTrans, func(context.Context) h.Node {
						return h.Aside(drawerStyle, drawer.Dialog(),
							h.H2(ds.Heading, drawer.Title(), h.T("Instrument log")),
							h.Ul(logListStyle, el("li", ds.Soft, "09:12 DI-12 zeroed against the 25 mm block."), el("li", ds.Soft, "09:20 Ten readings recorded, largest +9.1 \u00b5m."), el("li", ds.Soft, "09:31 Signed off by the bench supervisor.")),
							btnSm(ctx, "Close the log", drawer.Close))
					}),
					// Toasts live in a keyed list: anim.ForFLIP slides each one in and out.
					h.Div(toastRegion, toasts.Region(), anim.ForFLIP(toastList, toastFLIP, func(_ context.Context, row rx.Read[a11y.ToastItem], _ rx.Read[int]) h.Node {
						it := row.Peek()
						return h.Div(toastStyle, toasts.Toast(it),
							h.Div(ds.ColTight, el("strong", ds.Strong, it.Title), el("span", ds.Soft, it.Message)),
							kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm}, Label: kit.Lit("Dismiss"), Variant: kit.Ghost, IconOnly: true, Icon: "\u00d7", OnClick: func() { toasts.Dismiss(it.ID) }}))
					})),
				)
			}),
		),
		card(f, "overlay", "0.8.0", "Menu and tooltip", "a11y.Menu supports arrow keys, Home, End and type-ahead. The tooltip is wired with aria-describedby and opens on hover and focus.",
			h.Div(ds.RowWrap,
				h.Div(menuWrap,
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm, Attrs: []h.Item{menu.Trigger()}}, Variant: kit.Secondary, Label: kit.Fn(func(t *rx.Track) string { return "Units: " + unit.Get(t) })}),
					menuPanelNode),
				h.Span(tipWrap,
					kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm, Attrs: []h.Item{tip.Trigger(),
						h.On("mouseenter", func(h.Event) { tip.Show() }), h.On("mouseleave", func(h.Event) { tip.Close() }),
						h.On("focus", func(h.Event) { tip.Show() }), h.On("blur", func(h.Event) { tip.Close() })}}, Variant: kit.Secondary, Label: kit.Lit("What is \u00b5m?")}),
					anim.If(tip.IsOpen, anim.Fade(anim.WithDuration(120*time.Millisecond)), func(context.Context) h.Node {
						return h.Span(tipStyle, tip.Tooltip(), h.T("A micrometre: one thousandth of a millimetre."))
					}))),
			el("p", ds.Muted, "a11y.ComputeOverlayPosition is the pure placement solver behind overlays. For a tooltip near the top of a 360 px viewport it returns "+
				place.Placement.String()+" at x "+strconv.Itoa(int(place.X))+", y "+strconv.Itoa(int(place.Y))+", flipped "+strconv.FormatBool(place.Flipped)+"."),
		),
		card(f, "navigation", "0.9.0", "Accordion", "Arrow keys move between headers. Opening and closing animates with anim.Collapse instead of snapping.", h.Div(accNodes...)),
		card(f, "navigation", "0.10.0", "Stepper", "A linear a11y.Stepper: steps unlock in order and mark themselves complete.",
			h.Ol(stepItems...),
			h.Div(progTrack, h.Aria("hidden", "true"), css.BindPercent("--p", stepSpring.Get), h.Div(stepFill)),
			h.Div(stepPanels...),
			h.Div(ds.RowWrap,
				btn(ctx, kit.Secondary, "Back", func() { steps.Prev() }),
				btn(ctx, kit.Primary, "Complete step", func() {
					steps.CompleteCurrent()
					if !steps.Next() {
						notify("Calibration signed off", "All three steps are complete.")
					}
				}))),
		card(f, "input", "0.10.0", "Tags and tree", "Type a tag and press Enter or comma; Backspace removes the last one. The tree supports arrow keys, Home and End.",
			h.Div(chipBoxStyle,
				anim.ForFLIP(chipList, chipFLIP, func(_ context.Context, row rx.Read[string], _ rx.Read[int]) h.Node {
					c := row.Peek()
					return h.Span(tagStyle, h.T(c), h.Button(tagXStyle, h.Type("button"), h.Aria("label", "Remove "+c), h.Click(func() { chips.RemoveValue(c) }), h.T("\u00d7")))
				}),
				h.Input(chipInput, h.Type("text"), h.Aria("label", "Add a tag"), h.Attr("placeholder", "Add a tag"), h.BindValue(draft), chips.Input(draft))),
			h.Ul(css.Style(css.Margin(css.Zero), css.Padding(css.Zero)), tree.Tree(), renderTree(treeNodes)),
		),
		card(f, "feedback", "0.9.0", "Progress and toast", "a11y.ProgressBar exposes aria-valuenow as it fills. Toasts announce politely and dismiss themselves.",
			h.Div(progTrack, prog.Bar(), css.BindPercent("--p", fillSpring.Get), h.Div(progFill)),
			h.Div(ds.RowWrap,
				btn(ctx, kit.Primary, "Run self-test", runTest),
				h.Span(ds.TNum, h.Text(func(t *rx.Track) string { return strconv.Itoa(int(prog.Percent(t))) + "%" })))),
	)
}
