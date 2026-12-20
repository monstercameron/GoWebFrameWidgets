package widgets

// ReviewQueueCatalog returns ReviewQueue's messages for English, Spanish or
// Arabic. Merge this map into the application's widget catalogue.
func ReviewQueueCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"wg.review.items":        "Elementos por revisar",
			"wg.review.staged":       "Decisión preparada",
			"wg.review.keep":         "Conservar esta versión",
			"wg.review.merge":        "Preparar combinación",
			"wg.review.reject":       "Rechazar elemento",
			"wg.review.previous":     "Elemento anterior",
			"wg.review.skip":         "Omitir elemento",
			"wg.review.next":         "Elemento siguiente",
			"wg.review.save":         "Guardar decisiones preparadas",
			"wg.review.confirm":      "Confirmar guardado",
			"wg.review.undo":         "Deshacer último guardado",
			"wg.review.staged-count": "Decisiones preparadas: {n}",
			"wg.review.changes":      "Campos con cambios: {n}",
		}
	case "ar":
		return map[string]string{
			"wg.review.items":        "العناصر قيد المراجعة",
			"wg.review.staged":       "تم تجهيز القرار",
			"wg.review.keep":         "الاحتفاظ بهذه النسخة",
			"wg.review.merge":        "تجهيز الدمج",
			"wg.review.reject":       "رفض العنصر",
			"wg.review.previous":     "العنصر السابق",
			"wg.review.skip":         "تخطي العنصر",
			"wg.review.next":         "العنصر التالي",
			"wg.review.save":         "حفظ القرارات المجهزة",
			"wg.review.confirm":      "تأكيد الحفظ",
			"wg.review.undo":         "التراجع عن آخر حفظ",
			"wg.review.staged-count": "القرارات المجهزة: {n}",
			"wg.review.changes":      "الحقول التي بها تغييرات: {n}",
		}
	default:
		return map[string]string{
			"wg.review.items":        "Items to review",
			"wg.review.staged":       "Decision staged",
			"wg.review.keep":         "Keep this version",
			"wg.review.merge":        "Stage merge",
			"wg.review.reject":       "Reject item",
			"wg.review.previous":     "Previous item",
			"wg.review.skip":         "Skip item",
			"wg.review.next":         "Next item",
			"wg.review.save":         "Save staged decisions",
			"wg.review.confirm":      "Confirm save",
			"wg.review.undo":         "Undo last save",
			"wg.review.staged-count": "Decisions staged: {n}",
			"wg.review.changes":      "Fields changed: {n}",
		}
	}
}
