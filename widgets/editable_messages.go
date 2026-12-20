package widgets

import "github.com/monstercameron/GoWebFrameWidgets/kit"

func init() { kit.Fallback("wg.editable.", EditablePanelCatalog) }

// EditablePanelCatalog returns this widget's copy for English, Spanish or Arabic.
func EditablePanelCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"wg.editable.edit": "Editar", "wg.editable.save": "Guardar cambios", "wg.editable.cancel": "Cancelar edición", "wg.editable.confirm": "Hay cambios sin guardar. ¿Quieres descartarlos?", "wg.editable.keep": "Seguir editando", "wg.editable.discard": "Descartar cambios"}
	case "ar":
		return map[string]string{"wg.editable.edit": "تحرير", "wg.editable.save": "حفظ التغييرات", "wg.editable.cancel": "إلغاء التحرير", "wg.editable.confirm": "هناك تغييرات غير محفوظة. هل تريد تجاهلها؟", "wg.editable.keep": "متابعة التحرير", "wg.editable.discard": "تجاهل التغييرات"}
	default:
		return map[string]string{"wg.editable.edit": "Edit", "wg.editable.save": "Save changes", "wg.editable.cancel": "Cancel editing", "wg.editable.confirm": "There are unsaved changes. Discard them?", "wg.editable.keep": "Keep editing", "wg.editable.discard": "Discard changes"}
	}
}
