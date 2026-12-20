package widgets

import "github.com/monstercameron/GoWebFrameWidgets/kit"

func init() { kit.Fallback("wg.dashboard.", DashboardGridCatalog) }

// DashboardGridCatalog returns the DashboardGrid strings for English, Spanish
// or Arabic. Merge its result with Catalog(locale) before kit.Catalog.
func DashboardGridCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"wg.dashboard.label": "Panel", "wg.dashboard.note": "Nota del panel", "wg.dashboard.edit": "Editar panel", "wg.dashboard.editTile": "Editar {tile}", "wg.dashboard.controls": "Controles de posición del panel",
			"wg.dashboard.move.up": "Mover arriba", "wg.dashboard.move.down": "Mover abajo", "wg.dashboard.move.left": "Mover a la izquierda", "wg.dashboard.move.right": "Mover a la derecha",
			"wg.dashboard.resize.taller": "Hacer más alto", "wg.dashboard.resize.shorter": "Hacer más bajo", "wg.dashboard.resize.wider": "Hacer más ancho", "wg.dashboard.resize.narrower": "Hacer más estrecho",
			"wg.dashboard.save": "Guardar diseño", "wg.dashboard.cancel": "Cancelar cambios", "wg.dashboard.pending": "Hay cambios de diseño pendientes. Guarda o cancela para terminar.",
			"wg.dashboard.saved": "Diseño del panel guardado: {positions}.", "wg.dashboard.position": "{name}, fila {row}, columna {column}",
		}
	case "ar":
		return map[string]string{
			"wg.dashboard.label": "لوحة المعلومات", "wg.dashboard.note": "ملاحظة اللوحة", "wg.dashboard.edit": "تعديل اللوحة", "wg.dashboard.editTile": "تعديل {tile}", "wg.dashboard.controls": "عناصر التحكم في موضع اللوحة",
			"wg.dashboard.move.up": "نقل لأعلى", "wg.dashboard.move.down": "نقل لأسفل", "wg.dashboard.move.left": "نقل لليسار", "wg.dashboard.move.right": "نقل لليمين",
			"wg.dashboard.resize.taller": "زيادة الارتفاع", "wg.dashboard.resize.shorter": "تقليل الارتفاع", "wg.dashboard.resize.wider": "زيادة العرض", "wg.dashboard.resize.narrower": "تقليل العرض",
			"wg.dashboard.save": "حفظ التخطيط", "wg.dashboard.cancel": "إلغاء التغييرات", "wg.dashboard.pending": "هناك تغييرات معلّقة في التخطيط. احفظها أو ألغها للإنهاء.",
			"wg.dashboard.saved": "تم حفظ تخطيط لوحة المعلومات: {positions}.", "wg.dashboard.position": "{name}، الصف {row}، العمود {column}",
		}
	default:
		return map[string]string{
			"wg.dashboard.label": "Dashboard", "wg.dashboard.note": "Panel note", "wg.dashboard.edit": "Edit tile", "wg.dashboard.editTile": "Edit {tile}", "wg.dashboard.controls": "Tile placement controls",
			"wg.dashboard.move.up": "Move up", "wg.dashboard.move.down": "Move down", "wg.dashboard.move.left": "Move left", "wg.dashboard.move.right": "Move right",
			"wg.dashboard.resize.taller": "Make taller", "wg.dashboard.resize.shorter": "Make shorter", "wg.dashboard.resize.wider": "Make wider", "wg.dashboard.resize.narrower": "Make narrower",
			"wg.dashboard.save": "Save layout", "wg.dashboard.cancel": "Cancel changes", "wg.dashboard.pending": "Layout changes are pending. Save or cancel to finish.",
			"wg.dashboard.saved": "Dashboard layout saved: {positions}.", "wg.dashboard.position": "{name}, row {row}, column {column}",
		}
	}
}
