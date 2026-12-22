//go:build !js || !wasm

package pages

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// TestGeneratedExamplesCompile builds copied code as downstream Go, so a
// valid-looking snippet cannot pass with the wrong option or callback type.
func TestGeneratedExamplesCompile(t *testing.T) {
	var src strings.Builder
	count := 0
	src.WriteString(exampleImports)
	for _, family := range []struct {
		name string
		labs []*lab
	}{{"control", controlLabs()}, {"widget", widgetLabs()}, {"chart", chartLabs()}} {
		for _, l := range family.labs {
			write := func(state string) {
				count++
				name := family.name + "_" + strings.ReplaceAll(l.id, "-", "_")
				code := l.code(rx.Untracked(), l)
				fmt.Fprintf(&src, "\n//line %s_%s.go:1\nfunc %s_%s(ctx context.Context%s) {\n%s\n}\n",
					name, state, name, state, exampleArgs[name], code)
			}
			write("defaults")
			for _, p := range l.params {
				if p.kind == pFlag {
					p.on.Set(true)
				}
			}
			write("enabled")
			for _, p := range l.params {
				if p.kind == pText && p.str.Peek() == "" {
					p.str.Set("example")
				}
			}
			write("optional")
			for _, p := range l.params {
				if p.kind != pChoice {
					continue
				}
				original := p.str.Peek()
				for i, opt := range p.opts {
					p.str.Set(opt.Value)
					write(fmt.Sprintf("%s_%d", strings.ReplaceAll(p.key, "-", "_"), i))
				}
				p.str.Set(original)
			}
		}
	}
	t.Logf("checking %d generated examples", count)
	file := filepath.Join(t.TempDir(), "examples.go")
	if err := os.WriteFile(file, []byte(src.String()), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "build", "-gcflags=-e", file)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("compiling generated examples: %v\n%s", err, output)
	}
}

// These are the application-owned records, signals and callbacks referenced
// in the samples. All component types and builders come from the real module.
const exampleImports = `package consumer
import (
"context"
"errors"
"math"
"strings"
"strconv"
"time"
"github.com/monstercameron/GoWebFrameWerks/a11y"
"github.com/monstercameron/GoWebFrameWerks/h"
"github.com/monstercameron/GoWebFrameWerks/i18n"
"github.com/monstercameron/GoWebFrameWerks/rx"
"github.com/monstercameron/GoWebFrameWerks/validate"
"github.com/monstercameron/GoWebFrameWerks/web/device"
"github.com/monstercameron/GoWebFrameWidgets/charts"
"github.com/monstercameron/GoWebFrameWidgets/ds"
"github.com/monstercameron/GoWebFrameWidgets/kit"
"github.com/monstercameron/GoWebFrameWidgets/widgets"
"github.com/monstercameron/GoWebFrameWidgets/widgets/glyph"
)
type Reading struct{ ID, Gauge, State string; Value float64 }
type Split struct{ ID int }
type body = func(context.Context) h.Node
type flag = rx.Getter[bool]
type text = *rx.Signal[string]
type selectedKeys = *rx.Signal[[]string]
type toggle = *rx.Signal[bool]
type number = *rx.Signal[float64]
`

const (
	asyncSearchArgs = ", requestID *rx.Signal[int], search func(string, func([]kit.Option)), latestOptions *rx.Signal[[]kit.Option], loading toggle, loadError toggle"
	menuArgs        = ", zero, record, toggleHold, setMetric, setImperial, remove func(), hold toggle, unit text"
	tableArgs       = ", rows *rx.Signal[[]Reading], bills *rx.KeyedList[string, Reading], loading flag, sort *rx.Signal[widgets.TableSortState], widths *rx.Signal[map[string]widgets.ColumnWidth], millimetres func(Reading) string, byValue func(Reading,Reading) int"
)

var exampleArgs = map[string]string{
	"control_button":          ", saving, pressed flag",
	"control_checkbox":        ", checked toggle, mixed, invalid flag",
	"control_checkgroup":      ", topics selectedKeys, invalid flag, available *rx.Signal[[]kit.Option]",
	"control_chip":            ", selected toggle",
	"control_color":           ", value text, opacity number",
	"control_combobox":        ", city text, invalid flag" + asyncSearchArgs,
	"control_currency":        ", minorUnits *rx.Signal[int64], draft text, invalid flag",
	"control_date":            ", value, draft text, readOnly, invalid flag",
	"control_duration":        ", value *rx.Signal[time.Duration], invalid flag",
	"control_fieldset":        ", invalid flag, emailOpts kit.TextFieldOpts",
	"control_maskedinput":     ", value text",
	"control_meter":           ", value, target rx.Getter[float64]",
	"control_multiselect":     ", cities selectedKeys, invalid flag" + asyncSearchArgs,
	"control_number":          ", value number, raw text, readOnly, invalid flag",
	"control_pin":             ", code text, invalid flag",
	"control_progress":        ", value rx.Getter[float64], unknown flag",
	"control_relativetime":    ", at rx.Getter[time.Time]",
	"control_radio":           ", invalid flag, available *rx.Signal[[]kit.Option]",
	"control_range":           ", low, high number",
	"control_rating":          ", stars *rx.Signal[int], score number, readOnly, invalid flag",
	"control_search":          ", query text, loading flag",
	"control_select":          ", value text, invalid flag, loading, available toggle",
	"control_signaturepad":    ", name text, strokes *rx.Signal[[]kit.SignatureStroke]",
	"control_slider":          ", force number",
	"control_switch":          ", on toggle, pending, readOnly, invalid flag",
	"control_textfield":       ", value text, readOnly, invalid flag, selection *kit.TextSelection",
	"control_timezoneselect":  ", zoneID text, invalid flag",
	"control_toggle":          ", style selectedKeys",
	"widget_recordrow":        ", selected selectedKeys, selecting toggle",
	"widget_selectionbar":     ", selected selectedKeys, selecting toggle, keys rx.Getter[[]string]",
	"widget_accordion":        ", often, limits, storage body",
	"widget_appshell":         ", page, bar, rail, foot body",
	"widget_badge":            ", count rx.Getter[int]",
	"widget_changereview":     ", excluded selectedKeys",
	"widget_callout":          ", link body",
	"widget_card":             ", picture, details body",
	"widget_container":        ", page body",
	"widget_contextmenu":      menuArgs,
	"widget_datatable":        tableArgs + ", query, gaugeFilter, stateFilter text, parts map[string][]Reading, expanded selectedKeys",
	"widget_editablepanel":    ", summary, editor body, dirty, compact toggle, saveDraft func() error, restoreDraft func()",
	"widget_expressioneditor": ", draft text, diagnostics rx.Getter[[]widgets.ExpressionDiagnostic]",
	"widget_hero":             ", buttons, picture body",
	"widget_hovercard":        ", details body",
	"widget_importwizard":     ", saveRows func([]widgets.ImportRow), cancelDraft func(), trackMapping func(string,string)",
	"widget_list":             ", chosen selectedKeys",
	"widget_menu":             menuArgs,
	"widget_menubar":          menuArgs + ", create, export, toggleFull func(), full toggle",
	"widget_navbar":           ", modeToggle *widgets.ModeToggle",
	"widget_navrail":          ", current text, title, help body, groups rx.Getter[[]widgets.NavGroup]",
	"widget_pageheader":       ", buttons body",
	"widget_pagination":       ", page *rx.Signal[int], pagesTotal rx.Getter[int]",
	"widget_panel":            ", busy flag",
	"widget_repeater":         ", splits *rx.KeyedList[int, Split], nextID func() int, renderSplit func(context.Context, widgets.RepeaterRow[int, Split]) h.Node, validateSplit func(Split) kit.Text, unallocated number, saveSplits func()",
	"widget_sortablelist":     ", order rx.Getter[[]string], saveOrder func(int,int)",
	"widget_specsection":      ", content body",
	"widget_splitbutton":      ", copyLink, saveTemplate func()",
	"widget_stack":            ", item1, item2, item3, item4, item5, item6, item7, item8, item9 body",
	"widget_stat":             ", delta rx.Getter[float64]",
	"widget_stepper":          ", zero, measure, sign body, taken func() bool, zeroSaved rx.Getter[bool]",
	"widget_table":            tableArgs + ", busy flag, stateBadge func(context.Context, Reading) h.Node",
	"widget_tabs":             ", readings, limits, calibration, history, notes body",
	"widget_taginput":         ", tags selectedKeys, readOnly flag",
	"widget_tokenfield":       ", value *rx.Signal[widgets.TokenFieldValue], encodeToken func(widgets.TokenFieldToken) string, decodeToken func(string) (widgets.TokenFieldToken,bool)",
	"widget_toolbar":          ", zero func(), hold toggle",
	"widget_transferlist":     ", value selectedKeys",
	"widget_tree":             ", expandedIDs, selectedIDs selectedKeys",
	"widget_treeselect":       ", expandedIDs, selectedIDs selectedKeys",
	"widget_uploadqueue":      ", showSelected func([]device.File), cancelTransfer func(string), showRejections func([]kit.FileRejection)",
}
