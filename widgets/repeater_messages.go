package widgets

import "github.com/monstercameron/GoWebFrameWidgets/kit"

func init() { kit.Fallback("wg.repeat.", RepeaterCatalog) }

// RepeaterCatalog returns this widget's copy for English, Spanish or Arabic.
func RepeaterCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"wg.repeat.add": "Añadir fila", "wg.repeat.remove": "Quitar fila", "wg.repeat.up": "Subir fila", "wg.repeat.down": "Bajar fila", "wg.repeat.row": "Fila {n}"}
	case "ar":
		return map[string]string{"wg.repeat.add": "إضافة صف", "wg.repeat.remove": "إزالة الصف", "wg.repeat.up": "نقل الصف لأعلى", "wg.repeat.down": "نقل الصف لأسفل", "wg.repeat.row": "الصف {n}"}
	default:
		return map[string]string{"wg.repeat.add": "Add row", "wg.repeat.remove": "Remove row", "wg.repeat.up": "Move row up", "wg.repeat.down": "Move row down", "wg.repeat.row": "Row {n}"}
	}
}
