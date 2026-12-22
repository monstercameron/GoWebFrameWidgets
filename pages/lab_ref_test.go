package pages

import (
	"reflect"
	"slices"
	"testing"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// controlOpts maps each control lab to the options it documents.
var controlOpts = map[string]any{
	"button": kit.ButtonOpts{}, "segmented": kit.SegmentedOpts{}, "checkbox": kit.CheckboxOpts{}, "switch": kit.SwitchOpts{},
	"radio": kit.RadioGroupOpts{}, "select": kit.SelectOpts{}, "textfield": kit.TextFieldOpts{}, "date": kit.DateFieldOpts{},
	"signaturepad": kit.SignaturePadOpts{}, "timezoneselect": kit.TimeZoneSelectOpts{}, "duration": kit.DurationFieldOpts{}, "currency": kit.CurrencyFieldOpts{}, "money": kit.MoneyOpts{}, "maskedinput": kit.MaskedInputOpts{},
	"number": kit.NumberFieldOpts{}, "slider": kit.SliderOpts{}, "color": kit.ColorFieldOpts{}, "file": kit.FileFieldOpts{},
	"progress": kit.ProgressOpts{}, "meter": kit.MeterOpts{}, "disclosure": kit.DisclosureOpts{},
	"search": kit.SearchFieldOpts{}, "rating": kit.RatingOpts{}, "range": kit.RangeSliderOpts{}, "combobox": kit.ComboboxOpts{},
	"multiselect": kit.MultiSelectOpts{}, "pin": kit.PinInputOpts{}, "toggle": kit.ToggleGroupOpts{}, "checkgroup": kit.CheckboxGroupOpts{},
	"chip": kit.ChipOpts{}, "link": kit.LinkOpts{}, "fieldset": kit.FieldsetOpts{}, "kbd": kit.KbdOpts{}, "image": kit.ImageOpts{}, "relativetime": kit.RelativeTimeOpts{},
}

// The button documents its raw browser events as grouped rows, so it is
// checked by the lab test instead.
func TestControlAPITablesListEveryOption(t *testing.T) {
	for _, l := range controlLabs() {
		if l.id == "button" {
			continue
		}
		opts, ok := controlOpts[l.id]
		if !ok {
			t.Errorf("%s: add its options type to controlOpts", l.id)
			continue
		}
		var listed []string
		for _, r := range controlRef[l.id] {
			listed = append(listed, r.Name)
			if r.Key != "" && l.byKey[r.Key] == nil {
				t.Errorf("%s: row %s names a parameter %q that the lab does not have", l.id, r.Name, r.Key)
			}
		}
		real := fields(reflect.TypeOf(opts))
		for _, f := range real {
			if !slices.Contains(listed, f) {
				t.Errorf("%s: the API table leaves out %s", l.id, f)
			}
		}
		for _, name := range listed {
			if !slices.Contains(real, name) {
				t.Errorf("%s: the API table lists %s, which the options do not have", l.id, name)
			}
		}
	}
}

// Every option a lab lets you change is named after the Go field it sets, so a
// reader or an agent can match the page to the code.
func TestLabParametersAreNamedAfterFields(t *testing.T) {
	common := fields(reflect.TypeOf(kit.Common{}))
	for _, l := range controlLabs() {
		if l.id == "button" {
			continue
		}
		real := append(fields(reflect.TypeOf(controlOpts[l.id])), common...)
		for _, p := range l.params {
			if p.group == "events" || p.group == "rawevents" || p.group == "common" {
				continue
			}
			label := p.label
			// A few parameters stand for part of a field: Options[0], Initial value.
			if i := indexByte(label, '['); i > 0 {
				label = label[:i]
			}
			if i := indexByte(label, ' '); i > 0 && label[i+1] == '(' {
				label = label[:i]
			}
			if !slices.Contains(real, label) && !demoParam[l.id+"."+p.key] {
				t.Errorf("%s: parameter %q is named after no field of the options", l.id, p.label)
			}
		}
	}
}

func indexByte(s string, b byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

// demoParam lists the parameters that shape the demo and not one field.
var demoParam = map[string]bool{
	"select.groups": true, "color.initial": true, "progress.animate": true,
}

func TestLabChoicesAndGroupTranslations(t *testing.T) {
	catalogs := []map[string]string{Catalog("en"), Catalog("es"), Catalog("ar")}
	for _, labs := range [][]*lab{controlLabs(), widgetLabs(), chartLabs()} {
		for _, l := range labs {
			for _, p := range l.params {
				if p.group != "" {
					for _, catalog := range catalogs {
						if catalog["lab.group."+p.group] == "" {
							t.Errorf("%s.%s: missing group %q", l.id, p.key, p.group)
						}
					}
				}
				if p.kind == pChoice && !slices.ContainsFunc(p.opts, func(o kit.Option) bool { return o.Value == p.str.Peek() }) {
					t.Errorf("%s.%s: default %q has no option", l.id, p.key, p.str.Peek())
				}
			}
		}
	}
}
