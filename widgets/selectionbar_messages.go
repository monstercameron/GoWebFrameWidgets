package widgets

import "github.com/monstercameron/GoWebFrameWidgets/kit"

func init() {
	kit.Fallback("wg.selectionbar.", func(string) map[string]string { return SelectionBarCatalog("en") })
}

// SelectionBarCatalog returns SelectionBar's strings, and the name of a
// RecordRow's selection checkbox, for one supported locale.
func SelectionBarCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"wg.selectionbar.label": "Acciones de la selección", "wg.selectionbar.all": "Seleccionar todo", "wg.selectionbar.clear": "Quitar la selección",
			"wg.selectionbar.close": "Cerrar la selección", "wg.selectionbar.row": "Seleccionar registro",
			"wg.selectionbar.count.none": "Nada seleccionado", "wg.selectionbar.count.one": "{n} seleccionado", "wg.selectionbar.count.other": "{n} seleccionados",
		}
	case "ar":
		return map[string]string{
			"wg.selectionbar.label": "إجراءات التحديد", "wg.selectionbar.all": "تحديد الكل", "wg.selectionbar.clear": "إلغاء التحديد",
			"wg.selectionbar.close": "إغلاق التحديد", "wg.selectionbar.row": "تحديد السجل",
			"wg.selectionbar.count.none": "لا شيء محدد", "wg.selectionbar.count.one": "تم تحديد {n}", "wg.selectionbar.count.other": "تم تحديد {n}",
		}
	default:
		return map[string]string{
			"wg.selectionbar.label": "Selection actions", "wg.selectionbar.all": "Select all", "wg.selectionbar.clear": "Clear selection",
			"wg.selectionbar.close": "Close selection", "wg.selectionbar.row": "Select record",
			"wg.selectionbar.count.none": "Nothing selected", "wg.selectionbar.count.one": "{n} selected", "wg.selectionbar.count.other": "{n} selected",
		}
	}
}
