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
	if o.KeepOnEscape && !o.Dismissible && len(o.Footer) == 0 && !o.CloseOnOutside {
		p = append(p, "there is no way to close it; set Dismissible or a Footer action")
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
		if c.Text == nil && c.Cell == nil {
			p = append(p, "Columns["+strconv.Itoa(i)+"] has neither Text nor Cell")
		}
		if c.Sortable && c.Text == nil && c.Less == nil {
			p = append(p, "Columns["+strconv.Itoa(i)+"] is Sortable but has no Text or Less to sort by")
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
	if o.Caption.Zero() && o.AriaLabel.Zero() {
		p = append(p, "has no accessible name; set Caption or AriaLabel")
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
