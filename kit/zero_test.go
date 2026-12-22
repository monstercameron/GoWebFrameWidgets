package kit

import (
	"context"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// A control given nothing warns, and renders instead of crashing the page.
func TestZeroOptionsDoNotPanic(t *testing.T) {
	// Controls expect the reactive owner a page render provides.
	ctx, owner := rx.NewRootContext(context.Background())
	defer owner.Dispose()
	controls := map[string]func() h.Node{
		"DurationField":  func() h.Node { return DurationField(ctx, DurationFieldOpts{}) },
		"CurrencyField":  func() h.Node { return CurrencyField(ctx, CurrencyFieldOpts{}) },
		"Money":          func() h.Node { return Money(ctx, MoneyOpts{}) },
		"MaskedInput":    func() h.Node { return MaskedInput(ctx, MaskedInputOpts{}) },
		"SignaturePad":   func() h.Node { return SignaturePad(ctx, SignaturePadOpts{}) },
		"TimeZoneSelect": func() h.Node { return TimeZoneSelect(ctx, TimeZoneSelectOpts{}) },
		"Button":         func() h.Node { return Button(ctx, ButtonOpts{}) },
		"Checkbox":       func() h.Node { return Checkbox(ctx, CheckboxOpts{}) },
		"Switch":         func() h.Node { return Switch(ctx, SwitchOpts{}) },
		"RadioGroup":     func() h.Node { return RadioGroup(ctx, RadioGroupOpts{}) },
		"Segmented":      func() h.Node { return Segmented(ctx, SegmentedOpts{}) },
		"Select":         func() h.Node { return Select(ctx, SelectOpts{}) },
		"TextField":      func() h.Node { return TextField(ctx, TextFieldOpts{}) },
		"DateField":      func() h.Node { return DateField(ctx, DateFieldOpts{}) },
		"NumberField":    func() h.Node { return NumberField(ctx, NumberFieldOpts{}) },
		"Slider":         func() h.Node { return Slider(ctx, SliderOpts{}) },
		"ColorField":     func() h.Node { return ColorField(ctx, ColorFieldOpts{}) },
		"FileField":      func() h.Node { return FileField(ctx, FileFieldOpts{}) },
		"Progress":       func() h.Node { return Progress(ctx, ProgressOpts{}) },
		"Meter":          func() h.Node { return Meter(ctx, MeterOpts{}) },
		"Disclosure":     func() h.Node { return Disclosure(ctx, DisclosureOpts{}) },
		"Image":          func() h.Node { return Image(ctx, ImageOpts{}) },
		"SearchField":    func() h.Node { return SearchField(ctx, SearchFieldOpts{}) },
		"Rating":         func() h.Node { return Rating(ctx, RatingOpts{}) },
		"RangeSlider":    func() h.Node { return RangeSlider(ctx, RangeSliderOpts{}) },
		"Combobox":       func() h.Node { return Combobox(ctx, ComboboxOpts{}) },
		"MultiSelect":    func() h.Node { return MultiSelect(ctx, MultiSelectOpts{}) },
		"PinInput":       func() h.Node { return PinInput(ctx, PinInputOpts{}) },
		"ToggleGroup":    func() h.Node { return ToggleGroup(ctx, ToggleGroupOpts{}) },
		"CheckboxGroup":  func() h.Node { return CheckboxGroup(ctx, CheckboxGroupOpts{}) },
		"Chip":           func() h.Node { return Chip(ctx, ChipOpts{}) },
		"Link":           func() h.Node { return Link(ctx, LinkOpts{}) },
		"Fieldset":       func() h.Node { return Fieldset(ctx, FieldsetOpts{}) },
		"Kbd":            func() h.Node { return Kbd(ctx, KbdOpts{}) },
	}
	for name, render := range controls {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("got panic %v, want a rendered node", r)
				}
			}()
			if render() == nil {
				t.Error("got nil, want a node")
			}
		})
	}
}
