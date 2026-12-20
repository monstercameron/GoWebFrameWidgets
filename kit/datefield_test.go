//go:build !js || !wasm

package kit

import (
	"context"
	"testing"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"
)

func TestDateFieldKeepsRejectedLocalDraft(t *testing.T) {
	value := rx.New("2026-12-18")
	raw := rx.New(value.Peek())
	changes, validations := 0, 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return DateField(ctx, DateFieldOpts{Common: Common{ID: "date"}, Label: Lit("Appointment"), Value: value, RawValue: raw,
			Validate: func(s string) Text {
				validations++
				if s == "2026-12-19" {
					return Lit("Unavailable date")
				}
				return Text{}
			},
			OnChange: func(string) { changes++ }})
	})
	field := dom.ByLabel("Appointment")
	field.Input("2026-12-19")
	field.Change("2026-12-19")
	if got := value.Peek(); got != "2026-12-18" {
		t.Errorf("got committed value %q, want 2026-12-18", got)
	}
	if got := raw.Peek(); got != "2026-12-19" {
		t.Errorf("got draft %q, want rejected draft 2026-12-19", got)
	}
	if got, ok := field.Attr("aria-invalid"); !ok || got != "true" {
		t.Error("got no aria-invalid, want rejected validation state")
	}
	if validations != 1 {
		t.Errorf("got %d validation calls, want 1", validations)
	}
	if changes != 0 {
		t.Errorf("got %d change callbacks, want 0", changes)
	}
}

func TestDateFieldLocalValueHasNoTimezoneConversion(t *testing.T) {
	previous := time.Local
	t.Cleanup(func() { time.Local = previous })
	for _, zone := range []string{"America/Los_Angeles", "Asia/Tokyo"} {
		loc, err := time.LoadLocation(zone)
		if err != nil {
			t.Fatal(err)
		}
		time.Local = loc
		if !dateFits(DateLocal, "2026-11-01T01:30") {
			t.Fatalf("local wall-clock value did not round-trip in %s", zone)
		}
	}
}

func TestDateFitsCalendarEdges(t *testing.T) {
	for _, tc := range []struct {
		kind  DateKind
		value string
		want  bool
	}{
		{DateDay, "2024-02-29", true}, {DateDay, "2025-02-29", false},
		{DateWeek, "2020-W53", true}, {DateWeek, "2021-W53", false},
		{DateLocal, "2026-11-01T01:30", true},
	} {
		if got := dateFits(tc.kind, tc.value); got != tc.want {
			t.Errorf("dateFits(%s, %q) = %v, want %v", tc.kind, tc.value, got, tc.want)
		}
	}
}

func TestDateFieldBoundsAndStep(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		kind                  DateKind
		value, min, max, step string
		want                  bool
	}{
		{"minimum included", DateDay, "2024-02-29", "2024-02-29", "2024-03-02", "1", true},
		{"outside maximum", DateDay, "2024-03-03", "", "2024-03-02", "", false},
		{"step matched", DateClock, "09:30", "09:00", "", "900", true},
		{"step mismatch", DateClock, "09:35", "09:00", "", "900", false},
		{"week boundary step", DateWeek, "2021-W01", "2020-W52", "", "2", true},
		{"week epoch next", DateWeek, "1970-W02", "", "", "2", false},
		{"week epoch previous", DateWeek, "1969-W52", "", "", "2", false},
		{"fraction rejected", DateClock, "09:00:01.250", "09:00:00", "", "0.5", false},
		{"fraction accepted", DateClock, "09:00:01.500", "09:00", "", "0.5", true},
		{"same minimum shorter", DateClock, "09:00", "09:00:00", "", "any", true},
		{"same maximum longer", DateClock, "09:00:00", "", "09:00", "any", true},
		{"default minute", DateLocal, "2026-03-08T01:30:30", "", "", "", false},
		{"fractional local base", DateLocal, "2026-11-01T01:30:00.500", "2026-11-01T01:30:00.250", "", "0.5", false},
		{"fractional local step", DateLocal, "2026-11-01T01:30:00.750", "2026-11-01T01:30:00.250", "", "0.5", true},
		{"week boundary mismatch", DateWeek, "2021-W02", "2020-W52", "", "2", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := dateInRange(tc.kind, tc.value, tc.min, tc.max) && dateStepFits(tc.kind, tc.value, tc.min, tc.step)
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
