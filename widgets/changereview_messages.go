package widgets

import "github.com/monstercameron/GoWebFrameWidgets/kit"

func init() {
	kit.Fallback("wg.changereview.", func(string) map[string]string { return ChangeReviewCatalog("en") })
}

// ChangeReviewCatalog returns ChangeReview's strings for one supported locale.
// The apply button's plural forms are in Plurals.
func ChangeReviewCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"wg.changereview.label": "Cambios propuestos", "wg.changereview.before": "Antes:", "wg.changereview.after": "Después:",
			"wg.changereview.empty": "vacío", "wg.changereview.none": "No hay cambios que revisar",
			"wg.changereview.chosen": "Elegidos: {count} de {total}", "wg.changereview.reject": "Rechazar todo",
		}
	case "ar":
		return map[string]string{
			"wg.changereview.label": "التغييرات المقترحة", "wg.changereview.before": "قبل:", "wg.changereview.after": "بعد:",
			"wg.changereview.empty": "فارغ", "wg.changereview.none": "لا توجد تغييرات للمراجعة",
			"wg.changereview.chosen": "المختار: {count} من {total}", "wg.changereview.reject": "رفض الكل",
		}
	default:
		return map[string]string{
			"wg.changereview.label": "Proposed changes", "wg.changereview.before": "Before:", "wg.changereview.after": "After:",
			"wg.changereview.empty": "empty", "wg.changereview.none": "No changes to review",
			"wg.changereview.chosen": "{count} of {total} chosen", "wg.changereview.reject": "Reject all",
		}
	}
}
