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
	changes := 0
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return DateField(ctx, DateFieldOpts{Common: Common{ID: "date"}, Label: Lit("Appointment"), Value: value, RawValue: raw,
			Validate: func(s string) Text {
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
