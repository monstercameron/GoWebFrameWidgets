package pages

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// TreeSelectLab is the standalone searchable hierarchy lab. Merge it into
// widgetLabs when the shared lab registry is ready for this component.
func TreeSelectLab() *lab {
	params := []*param{content("label", "Label", "Choose instruments"), toggle("multiple", "Multiple", true), toggle("disabledParent", "Disable one parent", false), callback("onCreate", "OnCreate"), callback("onChange", "OnChange")}
	return widgetLab("input", "treeselect", "TreeSelect", params, func(ctx context.Context, l *lab) h.Node {
		o := widgets.TreeSelectOpts{Common: demo(l), Label: l.text("label"), Placeholder: kit.Msg("lab.treeselect.placeholder"), Multiple: l.b("multiple"), SummaryLimit: 2, ClearLabel: kit.Msg("lab.treeselect.clear"), CreateLabel: kit.Msg("lab.treeselect.create"), DuplicateLabel: kit.Msg("lab.treeselect.duplicate"), Nodes: []widgets.TreeItem{
			{ID: "tools", Label: kit.Msg("lab.treeselect.tools"), Children: []widgets.TreeItem{{ID: "metric", Label: kit.Msg("lab.treeselect.metric"), Children: []widgets.TreeItem{{ID: "calipers", Label: kit.Msg("lab.treeselect.calipers")}}}, {ID: "imperial", Label: kit.Msg("lab.treeselect.imperial"), Disabled: l.b("disabledParent"), Children: []widgets.TreeItem{{ID: "micrometer", Label: kit.Msg("lab.treeselect.micrometer")}}}}},
			{ID: "materials", Label: kit.Msg("lab.treeselect.materials"), Children: []widgets.TreeItem{{ID: "steel", Label: kit.Msg("lab.treeselect.steel")}, {ID: "brass", Label: kit.Msg("lab.treeselect.brass")}}},
			{ID: "calibration", Label: kit.Msg("lab.treeselect.calibration")},
		}, LazyIDs: []string{"calibration"}, LoadChildren: func(id string) []widgets.TreeItem {
			if id != "calibration" {
				return nil
			}
			return []widgets.TreeItem{{ID: "reference", Label: kit.Msg("lab.treeselect.reference")}, {ID: "standard", Label: kit.Msg("lab.treeselect.standards")}}
		}}
		selected := rx.NewEqual([]string{"calipers"}, func(a, b []string) bool { return strings.Join(a, "\x00") == strings.Join(b, "\x00") })
		expanded := rx.NewEqual([]string{"tools", "metric"}, func(a, b []string) bool { return strings.Join(a, "\x00") == strings.Join(b, "\x00") })
		o.SelectedIDs, o.ExpandedIDs = selected, expanded
		if l.b("onCreate") {
			o.OnCreate = func(label string) string {
				l.logf("OnCreate(" + quote(label) + ")")
				return "created-" + strings.ToLower(strings.ReplaceAll(label, " ", "-"))
			}
		}
		if l.b("onChange") {
			o.OnChange = func(ids []string) { l.logf("OnChange(" + quote(strings.Join(ids, ", ")) + ")") }
		}
		return widgets.TreeSelect(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := sourceFor(t, l)
		g.str("label", "Label")
		parentDisabled := ""
		if l.bT(t, "disabledParent") {
			parentDisabled = ",Disabled:true"
		}
		g.add("Nodes", `[]widgets.TreeItem{{ID:"tools",Label:kit.Msg("lab.treeselect.tools"),Children:[]widgets.TreeItem{{ID:"metric",Label:kit.Msg("lab.treeselect.metric"),Children:[]widgets.TreeItem{{ID:"calipers",Label:kit.Msg("lab.treeselect.calipers")}}},{ID:"imperial",Label:kit.Msg("lab.treeselect.imperial")`+parentDisabled+`,Children:[]widgets.TreeItem{{ID:"micrometer",Label:kit.Msg("lab.treeselect.micrometer")}}}}},{ID:"materials",Label:kit.Msg("lab.treeselect.materials"),Children:[]widgets.TreeItem{{ID:"steel",Label:kit.Msg("lab.treeselect.steel")},{ID:"brass",Label:kit.Msg("lab.treeselect.brass")}}},{ID:"calibration",Label:kit.Msg("lab.treeselect.calibration")}}`)
		g.add("LazyIDs", `[]string{"calibration"}`)
		g.add("LoadChildren", `func(id string) []widgets.TreeItem { return []widgets.TreeItem{{ID:"reference",Label:kit.Lit("Reference gauge")},{ID:"standard",Label:kit.Lit("Standards")}} }`)
		g.add("SelectedIDs", `selectedIDs // *rx.Signal[[]string]`)
		g.add("ExpandedIDs", `expandedIDs // *rx.Signal[[]string]`)
		g.yes("multiple", "Multiple")
		g.add("SummaryLimit", `2`)
		g.add("Placeholder", `kit.Msg("lab.treeselect.placeholder")`)
		g.add("ClearLabel", `kit.Msg("lab.treeselect.clear")`)
		g.add("CreateLabel", `kit.Msg("lab.treeselect.create")`)
		g.add("DuplicateLabel", `kit.Msg("lab.treeselect.duplicate")`)
		g.on("OnCreate", `func(label string) string { return "new-" + label }`)
		g.on("OnChange", `func(ids []string) { /* persist selected IDs */ }`)
		return g.call("TreeSelect", "TreeSelectOpts")
	})
}

// TreeSelectReference documents every public TreeSelect option.
func TreeSelectReference() []refRow {
	return []refRow{r("Label", "kit.Text", "required", "Visible and accessible name for the picker.", "label"), r("Placeholder", "kit.Text", "none", "Text shown when no option is selected.", ""), r("Nodes", "[]widgets.TreeItem", "none", "Stable hierarchical options; disabled ancestors disable their descendants.", ""), r("LazyIDs", "[]string", "none", "Branch IDs whose children should load when expanded.", ""), r("LoadChildren", "func(string) []widgets.TreeItem", "nil", "Synchronously supplies a lazy branch's children when it opens.", ""), r("SelectedIDs", "*rx.Signal[[]string]", "internal empty value", "Controlled selection; search never removes selections.", ""), r("ExpandedIDs", "*rx.Signal[[]string]", "internal collapsed value", "Controlled branch expansion.", ""), r("Multiple", "bool", "false", "Allow multiple selected nodes; selecting a branch includes enabled descendants.", "multiple"), r("SummaryLimit", "int", "2", "Maximum selected paths shown in the compact trigger summary; extra IDs appear as a count.", ""), r("ClearLabel", "kit.Text", "none", "Optional accessible name and text for clearing selection.", ""), r("CreateLabel", "kit.Text", "none", "Accessible button text for OnCreate.", ""), r("DuplicateLabel", "kit.Text", "polite error for duplicate labels and IDs", "Visible alert shown when creation would duplicate an existing option.", ""), r("OnCreate", "func(string) string", "nil", "Called for a non-empty name that does not duplicate an existing label; return the new stable ID.", "onCreate"), r("OnChange", "func([]string)", "nil", "Selection changed, in user action order.", "onChange")}
}

// TreeSelectCatalog returns this lab's translated labels for catalogue merging.
func TreeSelectCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"lab.treeselect.label": "Elegir instrumentos", "lab.treeselect.multiple": "Selección múltiple", "lab.treeselect.disabledParent": "Desactivar un grupo", "lab.treeselect.onCreate": "OnCreate", "lab.treeselect.onChange": "OnChange", "lab.treeselect.placeholder": "Elegir una categoría", "lab.treeselect.clear": "Borrar selección", "lab.treeselect.create": "Crear categoría", "lab.treeselect.duplicate": "Esa categoría ya existe.", "lab.treeselect.tools": "Herramientas", "lab.treeselect.metric": "Métrico", "lab.treeselect.calipers": "Calibrador", "lab.treeselect.imperial": "Imperial", "lab.treeselect.micrometer": "Micrómetro", "lab.treeselect.materials": "Materiales", "lab.treeselect.steel": "Acero", "lab.treeselect.brass": "Latón", "lab.treeselect.calibration": "Calibración", "lab.treeselect.reference": "Calibrador de referencia", "lab.treeselect.standards": "Patrones"}
	case "ar":
		return map[string]string{"lab.treeselect.label": "اختيار الأدوات", "lab.treeselect.multiple": "اختيار متعدد", "lab.treeselect.disabledParent": "تعطيل مجموعة", "lab.treeselect.onCreate": "OnCreate", "lab.treeselect.onChange": "OnChange", "lab.treeselect.placeholder": "اختيار فئة", "lab.treeselect.clear": "مسح التحديد", "lab.treeselect.create": "إنشاء فئة", "lab.treeselect.duplicate": "هذه الفئة موجودة بالفعل.", "lab.treeselect.tools": "الأدوات", "lab.treeselect.metric": "متري", "lab.treeselect.calipers": "فرجار قياس", "lab.treeselect.imperial": "إمبراطوري", "lab.treeselect.micrometer": "ميكرومتر", "lab.treeselect.materials": "المواد", "lab.treeselect.steel": "فولاذ", "lab.treeselect.brass": "نحاس أصفر", "lab.treeselect.calibration": "المعايرة", "lab.treeselect.reference": "مقياس مرجعي", "lab.treeselect.standards": "المعايير"}
	default:
		return map[string]string{"lab.treeselect.label": "Choose instruments", "lab.treeselect.multiple": "Multiple selection", "lab.treeselect.disabledParent": "Disable one parent", "lab.treeselect.onCreate": "OnCreate", "lab.treeselect.onChange": "OnChange", "lab.treeselect.placeholder": "Choose a category", "lab.treeselect.clear": "Clear selection", "lab.treeselect.create": "Create category", "lab.treeselect.duplicate": "That category already exists.", "lab.treeselect.tools": "Tools", "lab.treeselect.metric": "Metric", "lab.treeselect.calipers": "Calipers", "lab.treeselect.imperial": "Imperial", "lab.treeselect.micrometer": "Micrometer", "lab.treeselect.materials": "Materials", "lab.treeselect.steel": "Steel", "lab.treeselect.brass": "Brass", "lab.treeselect.calibration": "Calibration", "lab.treeselect.reference": "Reference gauge", "lab.treeselect.standards": "Standards"}
	}
}
