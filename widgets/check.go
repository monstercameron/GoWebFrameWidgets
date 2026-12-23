package widgets

// Development checks for options that compile but cannot work as written. Each
// widget passes its problems to warn under ds.Dev, so production builds carry
// none of this. A problem says what is wrong and what to set.

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/a11y"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// unknownValue reports a value that is none of the allowed ones.
func unknownValue[T ~string](field string, v T, allowed ...T) []string {
	if slices.Contains(allowed, v) {
		return nil
	}
	list := ""
	for _, a := range allowed {
		if a != "" {
			list += " " + strconv.Quote(string(a))
		}
	}
	return []string{field + " " + strconv.Quote(string(v)) + " is not one of" + list}
}

// duplicated reports an ID that is missing or used twice.
func duplicated(what string, ids []string) []string {
	seen := map[string]bool{}
	for _, id := range ids {
		if id == "" || seen[id] {
			return []string{"every " + what + " needs its own ID"}
		}
		seen[id] = true
	}
	return nil
}

func named(label, aria kit.Text) []string {
	if label.Zero() && aria.Zero() {
		return []string{"has no accessible name; set Label or AriaLabel"}
	}
	return nil
}

func (o SurfaceOpts) problems() []string {
	p := unknownValue("Width", o.Width, WidthSm, WidthMd, WidthLg, WidthFull)
	p = append(p, unknownValue("ActionLayout", o.ActionLayout, ActionLayoutEnd, ActionLayoutSplit, ActionLayoutStacked)...)
	if o.Title.Zero() {
		p = append(p, "Title is empty, so the window has no name")
	}
	if o.TriggerLabel.Zero() && o.Open == nil {
		p = append(p, "nothing can open it; set TriggerLabel or Open")
	}
	if o.InitialFocus != nil && o.InitialFocusActionID != "" {
		p = append(p, "InitialFocus and InitialFocusActionID are both set; InitialFocus wins")
	}
	if o.KeepOnEscape && !o.Dismissible && len(o.Actions) == 0 && !o.CloseOnOutside {
		p = append(p, "there is no way to close it; set Dismissible or an Actions button")
	}
	return p
}

func entryProblems(entries []MenuEntry) []string {
	var p []string
	commands := 0
	for _, e := range entries {
		if e.command() {
			commands++
		}
		if !e.Separator && e.Label.Zero() {
			p = append(p, "a MenuEntry has no Label")
		}
	}
	if commands == 0 {
		p = append(p, "Items has no commands")
	}
	return p
}

func (o TabsOpts) problems() []string {
	p := unknownValue("Variant", o.Variant, TabLine, TabPill, TabBoxed)
	p = append(p, unknownValue("Overflow", o.Overflow, TabOverflowScroll, TabOverflowWrap)...)
	p = append(p, unknownValue("PanelInset", o.PanelInset, TabPanelInsetNone, TabPanelInsetSm, TabPanelInsetMd, TabPanelInsetLg)...)
	if o.Slide && (o.Variant != TabLine || o.Vertical || o.Overflow != TabOverflowScroll) {
		p = append(p, "Slide only applies to a horizontal TabLine strip with TabOverflowScroll")
	}
	if len(o.Tabs) == 0 {
		return append(p, "Tabs is empty")
	}
	ids := make([]string, len(o.Tabs))
	for i, t := range o.Tabs {
		ids[i] = t.ID
		if t.Label.Zero() {
			p = append(p, "Tabs["+strconv.Itoa(i)+"] has no Label")
		}
		if t.Body == nil {
			p = append(p, "Tabs["+strconv.Itoa(i)+"] has no Body")
		}
	}
	if o.Value != nil && o.Value.Peek() != "" && !slices.Contains(ids, o.Value.Peek()) {
		p = append(p, "Value "+strconv.Quote(o.Value.Peek())+" matches no tab")
	}
	return append(p, duplicated("Tab", ids)...)
}

func (o AccordionOpts) problems() []string {
	p := unknownValue("Marker", o.Marker, MarkerPlus, MarkerChevron, MarkerNone)
	p = append(p, unknownValue("MarkerSide", o.MarkerSide, MarkerSideEnd, MarkerSideStart)...)
	if o.ContentPadding != nil {
		p = append(p, unknownValue("ContentPadding", *o.ContentPadding, PaddingMd, PaddingNone, PaddingSm, PaddingLg)...)
	}
	if len(o.Sections) == 0 {
		p = append(p, "Sections is empty")
	}
	var ids []string
	for i, s := range o.Sections {
		at := "Sections[" + strconv.Itoa(i) + "]"
		if s.Title.Zero() {
			p = append(p, at+" has no Title")
		}
		if s.ID == "" {
			continue
		}
		if strings.ContainsAny(s.ID, " \t\r\n") {
			p = append(p, at+".ID "+strconv.Quote(s.ID)+" is an element ID, so it cannot contain spaces")
		}
		if slices.Contains(ids, s.ID) {
			p = append(p, at+".ID "+strconv.Quote(s.ID)+" is used by an earlier section, so links and Reveal reach only that one")
		}
		ids = append(ids, s.ID)
	}
	if (o.ExpandedIDs != nil || o.OnChangeIDs != nil) && len(ids) < len(o.Sections) {
		p = append(p, "ExpandedIDs and OnChangeIDs need an ID in every Section")
	}
	if o.Ref != nil && len(ids) == 0 && len(o.Sections) > 0 {
		p = append(p, "Ref finds nothing to reveal: set Section.ID")
	}
	if o.Expanded != nil && o.ExpandedIDs != nil {
		p = append(p, "Expanded and ExpandedIDs are both set, so Expanded is ignored")
	}
	if !o.Multiple && len(o.Open) > 1 {
		p = append(p, "Open lists several sections but only one opens without Multiple")
	}
	return p
}

func (o BreadcrumbsOpts) problems() []string {
	p := unknownValue("Collapse", o.Collapse, CrumbCollapseInline, CrumbCollapseMenu)
	p = append(p, unknownValue("Gap", o.Gap, CrumbGapDefault, CrumbGapSm, CrumbGapMd, CrumbGapLg)...)
	if len(o.Items) == 0 {
		return append(p, "Items is empty")
	}
	for i, c := range o.Items {
		if i < len(o.Items)-1 && c.Href == "" && c.OnClick == nil {
			return append(p, "a Crumb before the last has neither Href nor OnClick, so it goes nowhere")
		}
	}
	return p
}

// problems lists the options of a NavBar that compile but cannot work.
func (o NavBarOpts) problems() []string {
	var p []string
	if o.Brand.Zero() && o.BrandLabel.Zero() {
		p = append(p, "has no Brand")
	}
	if brand, ok := o.Brand.Literal(); ok {
		if label, ok := o.BrandLabel.Literal(); ok && !strings.Contains(label, brand) {
			p = append(p, "BrandLabel "+strconv.Quote(label)+" does not contain the visible Brand "+strconv.Quote(brand)+"; the spoken name must include what is seen")
		}
	}
	var ids []string
	for i, l := range o.Links {
		if l.ID != "" {
			ids = append(ids, l.ID)
		}
		if l.Label.Zero() {
			p = append(p, "Links["+strconv.Itoa(i)+"] has no Label")
		}
		if l.Href == "" && l.OnClick == nil {
			p = append(p, "Links["+strconv.Itoa(i)+"] has no Href or OnClick")
		}
		p = append(p, unknownValue("Links["+strconv.Itoa(i)+"].Show", l.Show, NavShowAlways, NavShowNarrow, NavShowWide)...)
	}
	p = append(p, unknownValue("NarrowMode", o.NarrowMode, NarrowScroll, NarrowWrap, NarrowDisclosure)...)
	p = append(p, unknownValue("Fit", o.Fit, FitSite, FitReading, FitWide, FitFull)...)
	p = append(p, unknownValue("CurrentMark", o.CurrentMark, NavMarkBar, NavMarkUnderline, NavMarkNone)...)
	if o.ScrollSpy && !hasSectionLink(o.Links) {
		p = append(p, "ScrollSpy has no link to a #fragment on this page, so no section can be current; set Href to a fragment such as /#work")
	}
	if o.LinkGap != nil {
		p = append(p, unknownValue("LinkGap", *o.LinkGap, GapMD, GapNone, GapXS, GapSM, GapLG, GapXL, GapLinks)...)
	}
	return append(p, duplicated("NavLink", ids)...)
}

func (o PaginationOpts) problems() []string {
	var p []string
	if o.Page == nil {
		p = append(p, "Page is nil, so the widget is not connected to your state; pass rx.New(1)")
	}
	if o.Pages < 1 && o.PagesFn == nil {
		p = append(p, "set Pages or PagesFn")
	}
	return p
}

func (o StepperOpts) problems() []string {
	p := unknownValue("Compact", o.Compact, StepperCompactNever, StepperCompactNarrow, StepperCompactAlways)
	if len(o.Steps) == 0 {
		return append(p, "Steps is empty")
	}
	for i, s := range o.Steps {
		if s.Title.Zero() {
			return append(p, "Steps["+strconv.Itoa(i)+"] has no Title")
		}
	}
	return p
}

func (o ToolbarOpts) problems() []string {
	p := named(o.Label, o.AriaLabel)
	p = append(p, unknownValue("GroupGap", o.GroupGap, GapMD, GapNone, GapXS, GapSM, GapLG, GapXL)...)
	buttons := 0
	for i, it := range o.Items {
		if it.Separator {
			continue
		}
		buttons++
		if it.Label.Zero() {
			p = append(p, "a button has no Label, which names it even when only the icon shows")
		}
		if o.IconOnly && it.Icon == "" {
			p = append(p, "IconOnly needs an Icon on every button")
		}
		if it.Choice != nil && it.Pressed != nil {
			p = append(p, "Items["+strconv.Itoa(i)+"] has both Choice and Pressed; remove Pressed to keep this item exclusive")
		}
		if it.Choice != nil && it.ID == "" {
			p = append(p, "an item with Choice needs an ID")
		}
	}
	if buttons == 0 {
		p = append(p, "Items has no buttons")
	}
	return p
}

func (o TreeOpts) problems() []string {
	p := named(o.Label, o.AriaLabel)
	if len(o.Nodes) == 0 {
		return append(p, "Nodes is empty")
	}
	var ids []string
	var walk func([]TreeItem)
	walk = func(nodes []TreeItem) {
		for _, n := range nodes {
			ids = append(ids, n.ID)
			walk(n.Children)
		}
	}
	walk(o.Nodes)
	return append(p, duplicated("TreeItem", ids)...)
}

func (o MatrixTableOpts) problems() []string {
	p := append(named(o.Label, o.AriaLabel), unknownValue("Align", o.Align, AlignStart, AlignCenter, AlignEnd)...)
	if n := len(o.Periods); n > matrixPeriodLimit {
		p = append(p, "Periods has "+strconv.Itoa(n)+" entries and only the first "+strconv.Itoa(matrixPeriodLimit)+" are drawn; put a sum in Summary")
	}
	var ids []string
	for _, c := range o.columns() {
		ids = append(ids, c.ID)
	}
	p = append(p, duplicated("period, and Summary,", ids)...)
	if o.PrintPeriods < 0 {
		p = append(p, "PrintPeriods is negative; leave it out to print every period side by side")
	}
	if o.Unsorted && o.SortBy != nil {
		p = append(p, "SortBy has no effect with Unsorted; leave one of them out")
	}
	if o.Unsorted && o.SortByValue {
		p = append(p, "SortByValue has no effect with Unsorted; leave one of them out")
	}
	if o.SortByValue && !o.Unsorted && o.Rows != nil && slices.ContainsFunc(o.Rows.Peek(), func(r MatrixRow) bool {
		return !r.Group && !r.Total && len(r.Cells) == 0 && len(r.Values) > 0
	}) {
		p = append(p, "SortByValue compares MatrixCell.Sort, and a row has only Values; give it Cells")
	}
	return p
}

func (o TableOpts[T]) problems() []string {
	p := unknownValue("Selection", o.Selection, SelectNone, SelectSingle, SelectMultiple)
	p = append(p, unknownValue("StickyHeight", o.StickyHeight, StickyHeightDefault, StickyHeightCompact, StickyHeightTall)...)
	p = append(p, unknownValue("TotalsScope", o.TotalsScope, "", TotalsAll, TotalsMatched, TotalsPage)...)
	if len(o.Columns) == 0 {
		return append(p, "Columns is empty")
	}
	ids := make([]string, len(o.Columns))
	for i, c := range o.Columns {
		ids[i] = c.ID
		if c.Title.Zero() {
			p = append(p, "Columns["+strconv.Itoa(i)+"] has no Title")
		}
		if c.Value == nil && c.Cell == nil {
			p = append(p, "Columns["+strconv.Itoa(i)+"] has neither Value nor Cell")
		}
		if c.Sortable && c.Value == nil && c.Less == nil {
			p = append(p, "Columns["+strconv.Itoa(i)+"] is Sortable but has no Value or Less to sort by")
		}
		for _, field := range []struct {
			name  string
			width ColumnWidth
		}{{"Width", c.Width}, {"MinWidth", c.MinWidth}, {"MaxWidth", c.MaxWidth}} {
			p = append(p, unknownValue("Columns["+strconv.Itoa(i)+"]."+field.name, field.width, ColumnWidthAuto, ColumnWidthCompact, ColumnWidthStandard, ColumnWidthWide)...)
		}
		if c.MinWidth != "" && c.MaxWidth != "" && columnWidthRank(c.MinWidth) > columnWidthRank(c.MaxWidth) {
			p = append(p, "Columns["+strconv.Itoa(i)+"].MinWidth is wider than MaxWidth")
		}
	}
	p = append(p, duplicated("Column", ids)...)
	if o.Rows == nil && o.Source == nil {
		p = append(p, "Rows is nil, so the table stays empty")
	}
	if o.Key == nil && o.Source == nil {
		p = append(p, "Key is nil, so rows that read alike are taken for one; set Key")
	}
	if o.SortBy != "" && !slices.Contains(ids, o.SortBy) {
		p = append(p, "SortBy names no column")
	}
	if o.OnWidthsChange != nil && o.Widths == nil {
		p = append(p, "OnWidthsChange needs Widths so the table can resize columns")
	}
	if o.Widths != nil {
		for id, width := range o.Widths.Peek() {
			if width != ColumnWidthAuto && width != ColumnWidthCompact && width != ColumnWidthStandard && width != ColumnWidthWide {
				p = append(p, "Widths["+strconv.Quote(id)+"] is not a supported ColumnWidth")
			}
		}
	}
	if o.Title.Zero() && o.AriaLabel.Zero() {
		p = append(p, "has no accessible name; set Title or AriaLabel")
	}
	return p
}

// weekStartProblems reports a first weekday that is not a day, or two that differ.
func weekStartProblems(start *time.Weekday, monday bool) []string {
	switch {
	case start == nil:
		return nil
	case *start < time.Sunday || *start > time.Saturday:
		return []string{"WeekStart is " + strconv.Itoa(int(*start)) + ", which is not a day from time.Sunday to time.Saturday"}
	case monday && *start != time.Monday:
		return []string{"Monday and WeekStart name different days; WeekStart is used, so remove Monday"}
	}
	return nil
}

func (o CalendarOpts) problems() []string {
	p := append(named(o.Label, o.AriaLabel), weekStartProblems(o.WeekStart, o.Monday)...)
	check := func(field, v string) {
		if _, ok := a11y.ParseISO(v); v != "" && !ok {
			p = append(p, field+" "+strconv.Quote(v)+" is not a date like 2026-12-19")
		}
	}
	if o.Value != nil {
		check("Value", o.Value.Peek())
	}
	if o.Month != nil {
		check("Month", o.Month.Peek())
	}
	check("Min", o.Min)
	check("Max", o.Max)
	if o.Min != "" && o.Max != "" && o.Min > o.Max {
		p = append(p, "Min is after Max")
	}
	eventIDs := make([]string, 0, len(o.Events))
	for i, event := range o.Events {
		check("Events["+strconv.Itoa(i)+"].Date", event.Date)
		eventIDs = append(eventIDs, event.ID)
	}
	p = append(p, duplicated("CalendarEvent", eventIDs)...)
	if o.WeekContent == nil && !o.WeekLabel.Zero() {
		p = append(p, "WeekLabel is set but WeekContent is nil, so there is no week column")
	}
	if o.Fluid && o.Popup {
		p = append(p, "Fluid has no effect with Popup, whose panel has a width of its own; leave one of them out")
	}
	if o.DayMeta != nil && o.DayMetaFn != nil {
		p = append(p, "DayMeta and DayMetaFn are both set; DayMetaFn is used, so remove DayMeta")
	}
	if o.View != nil && o.View.Peek() > CalendarAgenda {
		p = append(p, "View is not CalendarGrid or CalendarAgenda")
	}
	return p
}

func (o PeriodPickerOpts) problems() []string {
	p := append(named(o.Label, o.AriaLabel), weekStartProblems(o.WeekStart, false)...)
	check := func(field, value string) {
		if value != "" {
			if _, ok := a11y.ParseISO(value); !ok {
				p = append(p, field+" "+strconv.Quote(value)+" is not a date like 2026-12-19")
			}
		}
	}
	check("Min", o.Min)
	check("Max", o.Max)
	if o.Min != "" && o.Max != "" && o.Min > o.Max {
		p = append(p, "Min is after Max")
	}
	if !o.ReferenceDay.IsZero() && !o.ReferenceDay.Valid() {
		p = append(p, "ReferenceDay is not a valid date")
	}
	p = append(p, unknownValue("Layout", o.Layout, PeriodStacked, PeriodInline)...)
	if o.Granularity > PeriodYear {
		p = append(p, "Granularity is not a PeriodGranularity value")
	}
	ids := make([]string, 0, len(o.Presets))
	for _, preset := range o.Presets {
		ids = append(ids, preset.ID)
		if preset.ID == "" {
			p = append(p, "a preset has no stable ID")
		}
		if preset.Resolve == nil {
			p = append(p, "preset "+strconv.Quote(preset.ID)+" has no date resolver")
		}
		if preset.Label.Zero() {
			p = append(p, "preset "+strconv.Quote(preset.ID)+" has no label")
		}
		if preset.StepGranularity != nil && *preset.StepGranularity > PeriodYear {
			p = append(p, "preset "+strconv.Quote(preset.ID)+" has an invalid StepGranularity")
		}
	}
	return append(p, duplicated("PeriodPreset", ids)...)
}

func (o formOpts) problems() []string {
	if len(o.Fields) == 0 {
		return []string{"Fields is empty"}
	}
	p := fieldProblems(o.Fields)
	if o.HeadingLevel != 0 && (o.HeadingLevel < 1 || o.HeadingLevel > 6) {
		p = append(p, "HeadingLevel must be between 1 and 6")
	}
	for i, act := range o.Actions {
		at := "Actions[" + strconv.Itoa(i) + "]"
		if act.Label.Zero() {
			p = append(p, at+" has no Label")
		}
		if act.Form != "" {
			p = append(p, at+" sets Form, which is ignored: the submit button submits the form")
		}
	}
	if o.StickyActions && o.buttonless() {
		p = append(p, "StickyActions has no buttons to keep in view")
	}
	if o.submit == nil {
		p = append(p, "OnSubmit is nil, so the values go nowhere")
	}
	return p
}

// fieldsProblems checks the options of a Fields.
func (o formOpts) fieldsProblems() []string {
	var p []string
	if o.watch == nil {
		p = append(p, "Model is nil, so nothing is drawn; pass the form that the fields are registered on")
	}
	if o.HeadingLevel != 0 && (o.HeadingLevel < 1 || o.HeadingLevel > 6) {
		p = append(p, "HeadingLevel must be between 1 and 6")
	}
	if len(o.Fields) == 0 {
		return append(p, "Fields is empty")
	}
	return append(p, fieldProblems(o.Fields)...)
}

// fieldProblems checks the questions of a Form or a Fields.
func fieldProblems(fields []formField) []string {
	var p, names []string
	for i, f := range fields {
		at := "Fields[" + strconv.Itoa(i) + "]"
		p = append(p, unknownValue(at+".Kind", f.Kind, fieldKinds...)...)
		if f.Label.Zero() {
			p = append(p, at+" has no Label")
		}
		if f.Kind == FieldHeading {
			continue
		}
		if f.Fold || f.FoldOpen != nil {
			p = append(p, at+" sets Fold or FoldOpen, which only a FieldHeading uses")
		}
		names = append(names, f.Name)
		if len(f.Options) == 0 && (f.Kind == FieldSelect || f.Kind == FieldCombobox || f.Kind == FieldRadio) {
			p = append(p, at+" needs Options")
		}
	}
	return append(p, duplicated("Field (by Name)", names)...)
}

func (o ListOpts) problems() []string {
	p := unknownValue("Selection", o.Selection, SelectNone, SelectSingle, SelectMultiple)
	p = append(p, capProblems(o.Limit, o.Open != nil)...)
	interactive := o.Selection != SelectNone || o.OnActivate != nil
	if interactive {
		p = append(p, named(o.Label, o.AriaLabel)...)
	}
	if len(o.Items) == 0 {
		return append(p, "Items is empty")
	}
	ids := make([]string, len(o.Items))
	for i, it := range o.Items {
		ids[i] = it.ID
		if it.Label.Zero() {
			p = append(p, "Items["+strconv.Itoa(i)+"] has no Label")
		}
	}
	if o.Selected != nil && o.Selection == SelectNone {
		p = append(p, "Selected is set but Selection is none")
	}
	if o.Selection == SelectSingle && o.Selected != nil && len(o.Selected.Peek()) > 1 {
		p = append(p, "Selected holds several items but Selection is single")
	}
	return append(p, duplicated("ListItem", ids)...)
}

func (o VirtualListOpts) problems() []string {
	p := named(o.Label, o.AriaLabel)
	if o.Items == nil {
		p = append(p, "Items is nil; supply a keyed list using ListItem.ID")
	} else if it, ok := o.Items.PeekAt(0); ok {
		if _, keyed := o.Items.Peek(it.ID); it.ID == "" || !keyed {
			p = append(p, "key Items by non-empty ListItem.ID")
		}
	}
	if o.Rows < 0 || o.Overscan < 0 {
		p = append(p, "Rows and Overscan must be non-negative")
	}
	return p
}

func (o NodeEditorOpts) problems() []string {
	p := unknownValue("Lines", o.Lines, EditorLinesNone, EditorLinesDrawn)
	nodes := normalizeEditorNodes(o.Nodes)
	for _, edge := range o.Edges {
		from, _ := editorNode(nodes, edge.FromNode)
		to, _ := editorNode(nodes, edge.ToNode)
		if _, ok := editorPort(from, edge.FromPort, PortOutput); !ok {
			p = append(p, "edge "+strconv.Quote(edge.ID)+" starts at output "+strconv.Quote(edge.FromPort)+" of node "+strconv.Quote(edge.FromNode)+", which is not in Nodes")
		}
		if _, ok := editorPort(to, edge.ToPort, PortInput); !ok {
			p = append(p, "edge "+strconv.Quote(edge.ID)+" ends at input "+strconv.Quote(edge.ToPort)+" of node "+strconv.Quote(edge.ToNode)+", which is not in Nodes")
		}
	}
	return p
}

func (o CarouselOpts) problems() []string {
	p := named(o.Label, o.AriaLabel)
	if len(o.Slides) == 0 {
		return append(p, "Slides is empty")
	}
	for i, s := range o.Slides {
		if s.Body == nil {
			p = append(p, "Slides["+strconv.Itoa(i)+"] has no Body")
		}
	}
	if o.Value != nil && (o.Value.Peek() < 0 || o.Value.Peek() >= len(o.Slides)) {
		p = append(p, "Value is outside the slides")
	}
	if o.Interval != 0 && !o.Autoplay {
		p = append(p, "Interval needs Autoplay")
	}
	if o.NoArrows && o.NoDots && !o.Autoplay {
		p = append(p, "NoArrows and NoDots leave no way to change slide")
	}
	return p
}

func (o NavRailOpts) problems() []string {
	var p []string
	switch {
	case o.GroupsFn != nil:
		// No groups yet is fine: the data may still be on its way.
		p = o.groupProblems("GroupsFn", o.GroupsFn(rx.Untracked()))
		if len(o.Groups) > 0 {
			p = append(p, "Groups is ignored while GroupsFn is set")
		}
	case len(o.Groups) == 0:
		return []string{"Groups is empty"}
	default:
		p = o.groupProblems("Groups", o.Groups)
	}
	if o.Collapsed != nil && !o.Collapsible {
		p = append(p, "Collapsed needs Collapsible")
	}
	p = append(p, unknownValue("Position", o.Position, RailSticky, RailStatic)...)
	p = append(p, unknownValue("StickyOffset", o.StickyOffset, StickyOffsetBar, StickyOffsetZero, StickyOffsetWrapped)...)
	return append(p, unknownValue("CollapsedLabelMode", o.CollapsedLabelMode, CollapsedLabelFallback, CollapsedLabelCompact)...)
}

// groupProblems checks the groups that field holds.
func (o NavRailOpts) groupProblems(field string, groups []NavGroup) []string {
	var p, ids, groupIDs []string
	for gi, g := range groups {
		if g.ID != "" {
			groupIDs = append(groupIDs, g.ID)
		}
		if g.Open != nil && !g.Collapsible {
			p = append(p, field+"["+strconv.Itoa(gi)+"].Open needs Collapsible")
		}
		if g.Collapsible && g.Label.Zero() {
			p = append(p, field+"["+strconv.Itoa(gi)+"].Collapsible needs Label")
		}
		for i, it := range g.Items {
			at := field + "[" + strconv.Itoa(gi) + "].Items[" + strconv.Itoa(i) + "]"
			ids = append(ids, it.ID)
			if it.Label.Zero() {
				p = append(p, at+" has no Label")
			}
			if it.Command && it.Within != nil {
				p = append(p, at+" has Within, which a Command ignores")
			}
			if o.Collapsible && it.Icon == "" && it.Leading == nil && o.CollapsedLabelMode != CollapsedLabelFallback && o.CollapsedLabelMode != CollapsedLabelCompact {
				p = append(p, at+" needs a supported CollapsedLabelMode for its iconless fallback")
			}
		}
	}
	return append(append(p, duplicated("NavItem", ids)...), duplicated("NavGroup", groupIDs)...)
}

func (o DateRangePickerOpts) problems() []string {
	p := append(named(o.Label, o.AriaLabel), weekStartProblems(o.WeekStart, o.Monday)...)
	if o.RangeStyle > RangeOutlined {
		p = append(p, "RangeStyle is not RangeContinuous or RangeOutlined")
	}
	if o.MinDays < 0 {
		p = append(p, "MinDays cannot be negative")
	}
	if o.MaxDays < 0 {
		p = append(p, "MaxDays cannot be negative")
	}
	if o.MinDays > 0 && o.MaxDays > 0 && o.MinDays > o.MaxDays {
		p = append(p, "MinDays is greater than MaxDays")
	}
	check := func(field, v string) {
		if _, ok := a11y.ParseISO(v); v != "" && !ok {
			p = append(p, field+" "+strconv.Quote(v)+" is not a date like 2026-12-19")
		}
	}
	if o.Start != nil {
		check("Start", o.Start.Peek())
	}
	if o.End != nil {
		check("End", o.End.Peek())
		if o.End.Peek() != "" && (o.Start == nil || o.Start.Peek() == "") {
			p = append(p, "End is set but Start is not")
		}
		if o.Start != nil && o.End.Peek() != "" && o.End.Peek() < o.Start.Peek() {
			p = append(p, "End is before Start")
		}
	}
	check("Min", o.Min)
	check("Max", o.Max)
	if o.Min != "" && o.Max != "" && o.Min > o.Max {
		p = append(p, "Min is after Max")
	}
	return p
}

func (o DataTableOpts[T]) problems() []string {
	p := TableOpts[T]{Columns: o.Columns, Rows: o.Rows, Source: o.Source, Key: o.Key, Selection: o.Selection, SortBy: o.SortBy, Title: o.Title,
		StickyHeight: o.StickyHeight, TotalsScope: o.TotalsScope, Widths: o.Widths, OnWidthsChange: o.OnWidthsChange, Common: o.Common}.problems()
	for i, c := range o.Columns {
		if c.Facet && c.Value == nil {
			p = append(p, "Columns["+strconv.Itoa(i)+"] is a Facet but has no Value to filter by")
		}
	}
	if o.SubRows == nil && (o.ExpandedIDs != nil || o.OnToggle != nil) {
		p = append(p, "ExpandedIDs and OnToggle need SubRows, which is nil, so no row opens")
	}
	if o.SubRows != nil {
		p = append(p, o.nestedProblems()...)
	}
	if len(o.Actions) > 0 && o.Selection == SelectNone {
		p = append(p, "Actions act on the chosen rows; set Selection")
	}
	if len(o.PageSizes) > 0 && o.PageSize == 0 {
		p = append(p, "PageSizes needs a PageSize to start from")
	}
	p = append(p, unknownValue("ToolbarGap", valueOrGap(o.ToolbarGap), GapMD, GapNone, GapXS, GapSM, GapLG, GapXL)...)
	for _, n := range o.PageSizes {
		if n < 1 {
			p = append(p, "PageSizes holds a size below 1")
		}
	}
	return p
}

// problems reports options that cannot work as written.
func (o LanguageSwitchOpts) problems(current string) []string {
	var p []string
	if len(o.Locales) < 2 {
		p = append(p, "Locales has "+strconv.Itoa(len(o.Locales))+" entries; a switch needs at least two to choose from")
	}
	seen, reported := map[string]bool{}, map[string]bool{}
	for _, l := range o.Locales {
		if seen[l] && !reported[l] {
			p = append(p, "Locales lists "+strconv.Quote(l)+" more than once")
			reported[l] = true
		}
		seen[l] = true
	}
	if !slices.Contains(o.Locales, current) {
		p = append(p, "the current locale "+strconv.Quote(current)+" is not in Locales, so its choice cannot be marked")
	}
	return p
}

func (o DashboardFlowOpts) problems() []string {
	var p []string
	if o.Tiles == nil {
		p = append(p, "Tiles is nil, so nothing renders")
	}
	if o.Tile == nil {
		p = append(p, "Tile is nil, so nothing renders; set it to describe each tile")
	}
	if o.Tiles == nil {
		return p
	}
	var ids []string
	for _, tile := range o.Tiles(rx.Untracked()) {
		ids = append(ids, tile.ID)
		p = append(p, unknownValue("Tiles[\""+tile.ID+"\"].Span", tile.Span, DashboardFull, DashboardHalf, DashboardQuarter)...)
	}
	return append(p, duplicated("tile", ids)...)
}

func (o ConversationOpts) problems() []string {
	p := unknownValue("Layout", o.Layout, ConversationPanel, ConversationPage)
	if o.OnSubmit != nil && o.OnSend != nil {
		p = append(p, "OnSubmit and OnSend are both set; only OnSubmit is called")
	}
	return p
}

func (o DataTableOpts[T]) nestedProblems() []string {
	var p []string
	if !slices.ContainsFunc(o.Columns, func(c Column[T]) bool { return c.Value != nil }) {
		p = append(p, "SubRows needs a column with a Value, which names the button of each parent")
	}
	if o.Key == nil {
		if o.Source != nil {
			p = append(p, "SubRows needs Key for the rows below each Source row")
		}
		return p
	}
	if o.Source != nil || o.Rows == nil {
		return p
	}
	seen, twice := map[string]bool{}, ""
	var walk func([]T)
	walk = func(rows []T) {
		for _, row := range rows {
			k := o.Key(row)
			if seen[k] {
				twice = k
				continue
			}
			seen[k] = true
			walk(o.SubRows(row))
		}
	}
	walk(o.Rows.Peek())
	if twice != "" {
		p = append(p, "Key gives "+strconv.Quote(twice)+" to more than one row, so only the first is shown; keys must differ over every level of SubRows")
	}
	return p
}

func (o ExpressionEditorOpts) problems() []string {
	p := named(o.Label, o.AriaLabel)
	if o.MaxSuggestions < 0 {
		p = append(p, "MaxSuggestions is negative; set 0 to show every match")
	}
	if o.IdentifiersFn != nil && len(o.Identifiers) > 0 {
		p = append(p, "Identifiers and IdentifiersFn are both set; IdentifiersFn wins")
	}
	if len(o.Identifiers) == 0 && o.IdentifiersFn == nil && (o.Token != nil || o.MaxSuggestions > 0 || o.SuggestEmpty != nil) {
		p = append(p, "Token, MaxSuggestions and SuggestEmpty do nothing without variables; set Identifiers or IdentifiersFn")
	}
	if o.IdentifiersFn == nil {
		for _, item := range o.Identifiers {
			if !o.validID(item.ID) {
				p = append(p, "the variable "+strconv.Quote(item.ID)+" is not offered: its ID does not fit ${id}; use letters, digits, underscores and dots, or set Token")
			}
		}
	}
	return p
}

func (o ChangeReviewOpts) problems() []string {
	var p []string
	if o.Changes == nil {
		p = append(p, "Changes is nil, so there is nothing to review")
	} else {
		changes := o.Changes(rx.Untracked())
		ids := make([]string, len(changes))
		for i, c := range changes {
			ids[i] = c.ID
			if c.Title.Zero() {
				p = append(p, "change "+strconv.Quote(c.ID)+" has no Title, so its ID stands in")
			}
			if len(c.Fields) == 0 && c.Detail.Zero() {
				p = append(p, "change "+strconv.Quote(c.ID)+" has no Fields and no Detail, so nothing says what it does")
			}
		}
		p = append(p, duplicated("change", ids)...)
	}
	if o.OnApply == nil {
		p = append(p, "OnApply is nil, so the apply button does nothing")
	}
	return p
}
