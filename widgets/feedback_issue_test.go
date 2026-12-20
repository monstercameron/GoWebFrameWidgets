//go:build !js || !wasm

package widgets

import (
	"context"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"
	"github.com/monstercameron/GoWebFrameWerks/testkit"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func TestFeedbackAnnouncementAndSpinnerOptions(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			Alert(ctx, AlertOpts{Common: kit.Common{ID: "polite"}, Tone: ToneDanger, Announce: AnnouncementPolite, Title: kit.Lit("Danger")}),
			Alert(ctx, AlertOpts{Common: kit.Common{ID: "assertive"}, Tone: ToneWarning, Announce: AnnouncementAssertive, Title: kit.Lit("Warning")}),
			Spinner(ctx, SpinnerOpts{Common: kit.Common{ID: "spinner"}, Label: kit.Lit("A long loading label"), ShowLabel: true, LabelPosition: SpinnerLabelBelow, Still: true}),
		)
	})
	if got, _ := dom.QueryAll("#polite")[0].Attr("role"); got != "status" {
		t.Errorf("polite role = %q, want status", got)
	}
	if got, _ := dom.QueryAll("#assertive")[0].Attr("role"); got != "alert" {
		t.Errorf("assertive role = %q, want alert", got)
	}
	if got, _ := dom.QueryAll("#spinner")[0].Attr("data-label-position"); got != "below" {
		t.Errorf("spinner label position = %q, want below", got)
	}
	if got := strings.Count(dom.QueryAll("#spinner")[0].Text(), "A long loading label"); got != 1 {
		t.Errorf("spinner label count = %d, want 1", got)
	}
	if got, _ := dom.QueryAll("#spinner [data-still='true']")[0].Attr("data-still"); got != "true" {
		t.Errorf("spinner still = %q, want true", got)
	}
}

func TestReactiveStatusLabels(t *testing.T) {
	label := rx.New("Import")
	alternate := rx.New("Transfers")
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		name := kit.Fn(label.Get)
		return h.Div(
			Spinner(ctx, SpinnerOpts{Common: kit.Common{ID: "spinner"}, Label: name}),
			Skeleton(ctx, SkeletonOpts{Common: kit.Common{ID: "skeleton"}, Label: name}),
			StatusPipeline(ctx, StatusPipelineOpts{Common: kit.Common{ID: "pipeline", AriaLabel: kit.Fn(alternate.Get)}, Label: name}),
		)
	})
	check := func(loading, group string) {
		t.Helper()
		for _, id := range []string{"#spinner", "#skeleton"} {
			if got := dom.QueryAll(id)[0].Text(); got != loading {
				t.Errorf("%s text = %q, want %q", id, got, loading)
			}
		}
		if got, _ := dom.QueryAll("#pipeline")[0].Attr("aria-label"); got != group {
			t.Errorf("pipeline name = %q, want %q", got, group)
		}
	}
	check("Import", "Import")
	label.Set("  ")
	check("Loading", "Transfers")
	alternate.Set("")
	check("Loading", "Stage status")
	label.Set("Export")
	check("Export", "Export")
}

func TestSkeletonShapeSpecificDimensions(t *testing.T) {
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		return h.Div(
			Skeleton(ctx, SkeletonOpts{Common: kit.Common{ID: "text"}, Lines: 3, LastLine: SkeletonMeasureShort}),
			Skeleton(ctx, SkeletonOpts{Common: kit.Common{ID: "block"}, Shape: SkeletonBlock, BlockHeight: SkeletonBlockHeightTall}),
			Skeleton(ctx, SkeletonOpts{Common: kit.Common{ID: "circle"}, Shape: SkeletonCircle, Diameter: SkeletonDiameterLarge}),
		)
	})
	if got := len(dom.QueryAll("#text [data-last-measure='short']")); got != 1 {
		t.Errorf("short final lines = %d, want 1", got)
	}
	if got := len(dom.QueryAll("#block [data-shape='block']")); got != 1 {
		t.Errorf("block placeholders = %d, want 1", got)
	}
	if got, _ := dom.QueryAll("#block [data-shape='block']")[0].Attr("data-block-height"); got != "tall" {
		t.Errorf("block height = %q, want tall", got)
	}
	if got, _ := dom.QueryAll("#circle [data-shape='circle']")[0].Attr("data-diameter"); got != "large" {
		t.Errorf("circle diameter = %q, want large", got)
	}
}

func TestToasterDismissPolicyOverridesDefault(t *testing.T) {
	var toaster *Toaster
	dom := testkit.Mount(t, func(ctx context.Context) h.Node {
		toaster = NewToaster(ctx, ToasterOpts{Common: kit.Common{ID: "toaster"}, NoDismiss: true, Duration: -1, Width: ToastWidthPanel, Gap: GapXS, Inset: ToastInsetLG})
		return toaster.Node(ctx)
	})
	region := dom.QueryAll("#toaster")[0]
	for name, want := range map[string]string{"data-toast-width": "panel", "data-toast-gap": "xs", "data-toast-inset": "lg"} {
		if got, _ := region.Attr(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	toaster.Show(Toast{ID: "persistent", Title: kit.Lit("Persistent"), Tone: ToneDanger, DismissPolicy: ToastDismissShow})
	toaster.Show(Toast{ID: "quiet", Title: kit.Lit("Quiet"), DismissPolicy: ToastDismissHide})
	dom.Flush()
	if got := len(dom.QueryAll("#persistent button")); got != 1 {
		t.Errorf("dismissible buttons = %d, want 1", got)
	}
	if got := len(dom.QueryAll("#quiet button")); got != 0 {
		t.Errorf("hidden dismiss buttons = %d, want 0", got)
	}
	dismissed := 0
	toaster.o.OnDismiss = func(string) { dismissed++ }
	dom.QueryAll("#persistent button")[0].Click()
	dom.Flush()
	if got := toaster.Count(rx.Untracked()); got != 1 {
		t.Errorf("remaining toasts = %d, want 1", got)
	}
	if dismissed != 1 {
		t.Errorf("dismiss callbacks = %d, want 1", dismissed)
	}
}
