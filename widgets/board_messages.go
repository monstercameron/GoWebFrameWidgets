package widgets

import "github.com/monstercameron/GoWebFrameWidgets/kit"

func init() { kit.Fallback("wg.board.", BoardCatalog) }

// BoardCatalog returns the board and sortable-list messages for a locale.
// Merge it with Catalog when building an application bundle to localise them.
func BoardCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"wg.board.undo":     "Deshacer movimiento",
			"wg.board.high":     "Alta",
			"wg.board.normal":   "Normal",
			"wg.board.low":      "Baja",
			"wg.board.moveTo":   "Mover a",
			"wg.board.moveItem": "Mover elemento: {item}", "wg.board.moveUp": "Subir: {item}", "wg.board.moveDown": "Bajar: {item}", "wg.board.moveCard": "Mover tarjeta: {item}",
			"wg.board.empty": "Suelta una tarjeta aquí", "wg.board.listLabel": "Tareas ordenadas por prioridad", "wg.board.label": "Tareas del proyecto",
			"wg.board.todo": "Por hacer", "wg.board.doing": "En curso", "wg.board.done": "Hecho",
			"wg.board.task1": "Revisar el borrador", "wg.board.task2": "Comprobar las cifras", "wg.board.task3": "Enviar la actualización",
			"wg.board.task4": "Esbozar el informe", "wg.board.task5": "Recopilar ejemplos",
			"wg.board.announceList": "{item}, posición {position} de {total}",
			"wg.board.announceCard": "{item}, {lane}, posición {position} de {total}",
			"wg.board.laneSwitch":   "Mostrar carril",
		}
	case "ar":
		return map[string]string{
			"wg.board.undo":     "التراجع عن النقل",
			"wg.board.high":     "\u0639\u0627\u0644\u064a\u0629",
			"wg.board.normal":   "\u0639\u0627\u062f\u064a\u0629",
			"wg.board.low":      "\u0645\u0646\u062e\u0641\u0636\u0629",
			"wg.board.moveTo":   "نقل إلى",
			"wg.board.moveItem": "نقل العنصر: {item}", "wg.board.moveUp": "نقل إلى أعلى: {item}", "wg.board.moveDown": "نقل إلى أسفل: {item}", "wg.board.moveCard": "نقل البطاقة: {item}",
			"wg.board.empty": "أفلت بطاقة هنا", "wg.board.listLabel": "المهام مرتبة حسب الأولوية", "wg.board.label": "مهام المشروع",
			"wg.board.todo": "المهام المقبلة", "wg.board.doing": "قيد التنفيذ", "wg.board.done": "مكتمل",
			"wg.board.task1": "مراجعة المسودة", "wg.board.task2": "التحقق من الأرقام", "wg.board.task3": "إرسال التحديث",
			"wg.board.task4": "إعداد مخطط التقرير", "wg.board.task5": "جمع الأمثلة",
			"wg.board.announceList": "{item}، الموضع {position} من {total}",
			"wg.board.announceCard": "{item}، {lane}، الموضع {position} من {total}",
			"wg.board.laneSwitch":   "عرض المسار",
		}
	default:
		return map[string]string{
			"wg.board.undo":     "Undo move",
			"wg.board.high":     "High",
			"wg.board.normal":   "Normal",
			"wg.board.low":      "Low",
			"wg.board.moveTo":   "Move to",
			"wg.board.moveItem": "Move item: {item}", "wg.board.moveUp": "Move up: {item}", "wg.board.moveDown": "Move down: {item}", "wg.board.moveCard": "Move card: {item}",
			"wg.board.empty": "Drop a card here", "wg.board.listLabel": "Tasks, ordered by priority", "wg.board.label": "Project tasks",
			"wg.board.todo": "To do", "wg.board.doing": "In progress", "wg.board.done": "Done",
			"wg.board.task1": "Review the draft", "wg.board.task2": "Check the figures", "wg.board.task3": "Send the update",
			"wg.board.task4": "Outline the report", "wg.board.task5": "Gather examples",
			"wg.board.announceList": "{item}, position {position} of {total}",
			"wg.board.announceCard": "{item}, {lane}, position {position} of {total}",
			"wg.board.laneSwitch":   "Show lane",
		}
	}
}
