package widgets

// Development checks for options that compile but cannot work as written. Each
// widget passes its problems to warn under ds.Dev, so production builds carry
// none of this. A problem says what is wrong and what to set.

import (
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/a11y"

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
	if o.Title.Zero() {
		p = append(p, "Title is empty, so the window has no name")
	}
	if o.TriggerLabel.Zero() && o.Open == nil {
		p = append(p, "nothing can open it; set TriggerLabel or Open")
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
	if len(o.Sections) == 0 {
		p = append(p, "Sections is empty")
	}
	for i, s := range o.Sections {
		if s.Title.Zero() {
			p = append(p, "Sections["+strconv.Itoa(i)+"] has no Title")
		}
	}
	if !o.Multiple && len(o.Open) > 1 {
		p = append(p, "Open lists several sections but only one opens without Multiple")
	}
	return p
}

func (o BreadcrumbsOpts) problems() []string {
	if len(o.Items) == 0 {
		return []string{"Items is empty"}
	}
	for i, c := range o.Items {
		if i < len(o.Items)-1 && c.Href == "" && c.OnClick == nil {
			return []string{"a Crumb before the last has neither Href nor OnClick, so it goes nowhere"}
		}
	}
	return nil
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
	if len(o.Steps) == 0 {
		return []string{"Steps is empty"}
	}
	for i, s := range o.Steps {
		if s.Title.Zero() {
			return []string{"Steps[" + strconv.Itoa(i) + "] has no Title"}
		}
	}
	return nil
}

func (o ToolbarOpts) problems() []string {
	p := named(o.Label, o.AriaLabel)
	buttons := 0
	for _, it := range o.Items {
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

func (o TableOpts[T]) problems() []string {
	p := unknownValue("Selection", o.Selection, SelectNone, SelectSingle, SelectMultiple)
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
	}
	p = append(p, duplicated("Column", ids)...)
	if o.Rows == nil {
		p = append(p, "Rows is nil, so the table stays empty")
	}
	if o.Key == nil {
		p = append(p, "Key is nil, so rows that read alike are taken for one; set Key")
	}
	if o.SortBy != "" && !slices.Contains(ids, o.SortBy) {
		p = append(p, "SortBy names no column")
	}
	if o.Title.Zero() && o.AriaLabel.Zero() {
		p = append(p, "has no accessible name; set Title or AriaLabel")
	}
	return p
}

func (o CalendarOpts) problems() []string {
	p := named(o.Label, o.AriaLabel)
	check := func(field, v string) {
		if _, ok := a11y.ParseISO(v); v != "" && !ok {
			p = append(p, field+" "+strconv.Quote(v)+" is not a date like 2026-12-19")
		}
	}
	if o.Value != nil {
		check("Value", o.Value.Peek())
	}
	check("Min", o.Min)
	check("Max", o.Max)
	if o.Min != "" && o.Max != "" && o.Min > o.Max {
		p = append(p, "Min is after Max")
	}
	return p
}

func (o FormOpts) problems() []string {
	var p, names []string
	if len(o.Fields) == 0 {
		return []string{"Fields is empty"}
	}
	for i, f := range o.Fields {
		at := "Fields[" + strconv.Itoa(i) + "]"
		p = append(p, unknownValue(at+".Kind", f.Kind, fieldKinds...)...)
		if f.Label.Zero() {
			p = append(p, at+" has no Label")
		}
		if f.Kind == FieldHeading {
			continue
		}
		names = append(names, f.Name)
		if len(f.Options) == 0 && (f.Kind == FieldSelect || f.Kind == FieldCombobox || f.Kind == FieldRadio) {
			p = append(p, at+" needs Options")
		}
	}
	p = append(p, duplicated("Field (by Name)", names)...)
	if o.OnSubmit == nil {
		p = append(p, "OnSubmit is nil, so the values go nowhere")
	}
	return p
}

func (o ListOpts) problems() []string {
	p := unknownValue("Selection", o.Selection, SelectNone, SelectSingle, SelectMultiple)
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
	var p, ids []string
	if len(o.Groups) == 0 {
		return []string{"Groups is empty"}
	}
	for gi, g := range o.Groups {
		for i, it := range g.Items {
			at := "Groups[" + strconv.Itoa(gi) + "].Items[" + strconv.Itoa(i) + "]"
			ids = append(ids, it.ID)
			if it.Label.Zero() {
				p = append(p, at+" has no Label")
			}
			if o.Collapsible && it.Icon == "" {
				p = append(p, at+" has no Icon, so nothing shows when the rail is narrow")
			}
		}
	}
	if o.Collapsed != nil && !o.Collapsible {
		p = append(p, "Collapsed needs Collapsible")
	}
	return append(p, duplicated("NavItem", ids)...)
}

func (o DateRangePickerOpts) problems() []string {
	p := named(o.Label, o.AriaLabel)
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
	p := TableOpts[T]{Columns: o.Columns, Rows: o.Rows, Key: o.Key, Selection: o.Selection, SortBy: o.SortBy, Title: o.Title, Common: o.Common}.problems()
	for i, c := range o.Columns {
		if c.Facet && c.Value == nil {
			p = append(p, "Columns["+strconv.Itoa(i)+"] is a Facet but has no Value to filter by")
		}
	}
	if len(o.Actions) > 0 && o.Selection == SelectNone {
		p = append(p, "Actions act on the chosen rows; set Selection")
	}
	if len(o.PageSizes) > 0 && o.PageSize == 0 {
		p = append(p, "PageSizes needs a PageSize to start from")
	}
	for _, n := range o.PageSizes {
		if n < 1 {
			p = append(p, "PageSizes holds a size below 1")
		}
	}
	return p
}
