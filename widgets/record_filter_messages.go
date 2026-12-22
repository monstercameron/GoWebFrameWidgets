package widgets

import "github.com/monstercameron/GoWebFrameWidgets/kit"

func init() {
	kit.Fallback("wg.filterbar.", func(string) map[string]string { return filterBarMessages("en") })
	kit.Fallback("wg.recordrow.", func(string) map[string]string { return recordRowMessages("en") })
}

// FilterBarCatalog returns this widget's strings for one supported locale.
func FilterBarCatalog(locale string) map[string]string { return filterBarMessages(locale) }

// RecordRowCatalog returns this widget's strings for one supported locale.
func RecordRowCatalog(locale string) map[string]string { return recordRowMessages(locale) }

func filterBarMessages(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"wg.filterbar.folded": "Filtros", "wg.filterbar.any": "Cualquiera", "wg.filterbar.viewname": "Nombre de la vista", "wg.filterbar.nameerror": "Escriba un nombre para la vista", "wg.filterbar.save": "Guardar esta vista", "wg.filterbar.forget": "Olvidar la vista: {label}", "wg.filterbar.label": "Filtros", "wg.filterbar.query": "Buscar registros", "wg.filterbar.saved": "Vistas guardadas",
			"wg.filterbar.open": "Abrir filtros", "wg.filterbar.close": "Cerrar filtros", "wg.filterbar.apply": "Aplicar filtros",
			"wg.filterbar.cancel": "Descartar cambios", "wg.filterbar.reset": "Borrar filtros", "wg.filterbar.remove": "Quitar filtro: {label}", "wg.filterbar.active.one": "{n} filtro activo", "wg.filterbar.active.other": "{n} filtros activos",
		}
	case "ar":
		return map[string]string{
			"wg.filterbar.folded": "عوامل التصفية", "wg.filterbar.any": "الكل", "wg.filterbar.viewname": "اسم العرض", "wg.filterbar.nameerror": "أدخل اسمًا للعرض", "wg.filterbar.save": "حفظ هذا العرض", "wg.filterbar.forget": "نسيان العرض: {label}", "wg.filterbar.label": "عوامل التصفية", "wg.filterbar.query": "البحث في السجلات", "wg.filterbar.saved": "العروض المحفوظة",
			"wg.filterbar.open": "فتح عوامل التصفية", "wg.filterbar.close": "إغلاق عوامل التصفية", "wg.filterbar.apply": "تطبيق عوامل التصفية",
			"wg.filterbar.cancel": "تجاهل التغييرات", "wg.filterbar.reset": "مسح عوامل التصفية", "wg.filterbar.remove": "إزالة عامل التصفية: {label}", "wg.filterbar.active.one": "عامل تصفية نشط واحد", "wg.filterbar.active.other": "عوامل التصفية النشطة: {n}",
		}
	default:
		return map[string]string{
			"wg.filterbar.folded": "Filters", "wg.filterbar.any": "Any", "wg.filterbar.viewname": "View name", "wg.filterbar.nameerror": "Enter a name for the view", "wg.filterbar.save": "Save this view", "wg.filterbar.forget": "Forget view: {label}", "wg.filterbar.label": "Filters", "wg.filterbar.query": "Search records", "wg.filterbar.saved": "Saved views",
			"wg.filterbar.open": "Open filters", "wg.filterbar.close": "Close filters", "wg.filterbar.apply": "Apply filters",
			"wg.filterbar.cancel": "Discard changes", "wg.filterbar.reset": "Clear filters", "wg.filterbar.remove": "Remove filter: {label}", "wg.filterbar.active.one": "{n} active filter", "wg.filterbar.active.other": "{n} active filters",
		}
	}
}

func recordRowMessages(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"wg.recordrow.actions": "Acciones del registro", "wg.recordrow.edit": "Editar registro"}
	case "ar":
		return map[string]string{"wg.recordrow.actions": "إجراءات السجل", "wg.recordrow.edit": "تعديل السجل"}
	default:
		return map[string]string{"wg.recordrow.actions": "Record actions", "wg.recordrow.edit": "Edit record"}
	}
}
