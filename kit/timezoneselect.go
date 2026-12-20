package kit

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// TimeZone is an IANA zone supplied by the application. OffsetAt receives the
// selected reference instant as Unix seconds and returns that zone's offset in
// seconds, keeping timezone databases out of the shared client kit.
type TimeZone struct {
	ID string // IANA identifier used as the selected value
	// Name is the display name; pass a localized kit.Text when available.
	Name Text
	// OffsetAt returns the zone's UTC offset in seconds at a Unix reference instant.
	OffsetAt func(referenceUnix int64) int
}

// TimeZoneSelectOpts parameterises TimeZoneSelect.
type TimeZoneSelectOpts struct {
	Common
	Label Text // visible field label and accessible name
	// Value stores the selected IANA identifier.
	Value *rx.Signal[string]
	// Zones supplies the searchable choices and their display offsets.
	Zones []TimeZone
	// ReferenceInstant is passed to each zone's OffsetAt function as Unix seconds.
	ReferenceInstant int64
	Required         bool
	Invalid          rx.Getter[bool]
	Error            Text
	// OnInput reports each search-query edit.
	OnInput func(string)
	// OnChange reports the selected IANA identifier.
	OnChange func(string)
}

// TimeZoneSelect renders a searchable IANA-zone selector. The caller owns the
// zone database and supplies offsets for the chosen reference instant.
func TimeZoneSelect(ctx context.Context, o TimeZoneSelectOpts) h.Node {
	if o.Value == nil {
		o.Value = rx.New("")
	}
	if o.Label.Zero() {
		o.Label = Msg("kit.timezone.label")
	}
	options := make([]Option, 0, len(o.Zones))
	for _, zone := range o.Zones {
		zone := zone
		if zone.ID == "" {
			continue
		}
		options = append(options, Option{Value: zone.ID, Label: timeZoneOptionLabel(ctx, zone, o.ReferenceInstant)})
	}
	return Combobox(ctx, ComboboxOpts{Common: o.Common, Label: o.Label, Value: o.Value, Options: options, Required: o.Required, Invalid: o.Invalid, Error: o.Error, OnInput: o.OnInput, OnChange: o.OnChange})
}

func timeZoneOptionLabel(ctx context.Context, zone TimeZone, referenceUnix int64) Text {
	name := zone.Name
	if name.Zero() {
		name = Lit(zone.ID)
	}
	nameText := name.Getter(ctx)
	return Fn(func(t *rx.Track) string {
		offset := 0
		if zone.OffsetAt != nil {
			offset = zone.OffsetAt(referenceUnix)
		}
		return nameText(t) + " (" + formatUTCOffset(offset) + ")"
	})
}

func formatUTCOffset(seconds int) string {
	sign := "+"
	if seconds < 0 {
		sign = "−"
		seconds = -seconds
	}
	minutes := seconds / 60
	return "UTC" + sign + twoDigits(minutes/60) + ":" + twoDigits(minutes%60)
}

func twoDigits(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}
