package kit

import (
	"maps"

	"github.com/monstercameron/GoWebFrameWerks/i18n"
)

// Catalog returns the strings the kit itself needs, keyed under "kit.". Merge
// it, and Plurals, into the application's i18n bundle.
func Catalog(locale string) map[string]string {
	switch locale {
	case "es":
		return catalogES()
	case "ar":
		return catalogAR()
	}
	return CatalogEN()
}

// CatalogEN returns only the English kit strings. An English-only program that
// merges it instead of Catalog links no other locale's table.
func CatalogEN() map[string]string {
	base := map[string]string{
		"kit.required": "required", "kit.clear": "Clear", "kit.increase": "Increase", "kit.decrease": "Decrease",
		"kit.show": "Show", "kit.hide": "Hide", "kit.choosefile": "Choose file", "kit.nofile": "No file chosen",
		"kit.presets": "Preset colours", "kit.count": "{count} / {max}",
	}
	more := map[string]string{
		"kit.search": "Search", "kit.searching": "Searching", "kit.rating.value": "{value} of {max}", "kit.rating.clear": "Clear rating",
		"kit.low": "Minimum", "kit.high": "Maximum", "kit.range.value": "{low} to {high}", "kit.cell": "{index} of {count}",
		"kit.nomatches": "No matches", "kit.options": "Show options", "kit.remove": "Remove {label}", "kit.selectall": "Select all",
		"kit.newtab": "opens in a new tab", "kit.maxreached": "Maximum of {max} reached", "kit.removed": "{label} removed", "kit.added": "{label} added",
	}
	maps.Copy(base, more)
	return base
}

func catalogES() map[string]string {
	base := map[string]string{
		"kit.required": "obligatorio", "kit.clear": "Borrar", "kit.increase": "Aumentar", "kit.decrease": "Disminuir",
		"kit.show": "Mostrar", "kit.hide": "Ocultar", "kit.choosefile": "Elegir archivo", "kit.nofile": "Ningún archivo elegido",
		"kit.presets": "Colores predefinidos", "kit.count": "{count} / {max}",
	}
	more := map[string]string{
		"kit.search": "Buscar", "kit.searching": "Buscando", "kit.rating.value": "{value} de {max}", "kit.rating.clear": "Borrar valoración",
		"kit.low": "Mínimo", "kit.high": "Máximo", "kit.range.value": "{low} a {high}", "kit.cell": "{index} de {count}",
		"kit.nomatches": "Sin coincidencias", "kit.options": "Mostrar opciones", "kit.remove": "Quitar {label}", "kit.selectall": "Seleccionar todo",
		"kit.newtab": "se abre en una pestaña nueva", "kit.maxreached": "Se alcanzó el máximo de {max}", "kit.removed": "{label} quitado", "kit.added": "{label} añadido",
	}
	maps.Copy(base, more)
	return base
}

func catalogAR() map[string]string {
	base := map[string]string{
		"kit.required": "مطلوب", "kit.clear": "مسح", "kit.increase": "زيادة", "kit.decrease": "إنقاص",
		"kit.show": "إظهار", "kit.hide": "إخفاء", "kit.choosefile": "اختيار ملف", "kit.nofile": "لم يتم اختيار ملف",
		"kit.presets": "ألوان جاهزة", "kit.count": "{count} من {max}",
	}
	more := map[string]string{
		"kit.search": "بحث", "kit.searching": "جارٍ البحث", "kit.rating.value": "{value} من {max}", "kit.rating.clear": "مسح التقييم",
		"kit.low": "الحد الأدنى", "kit.high": "الحد الأقصى", "kit.range.value": "{low} إلى {high}", "kit.cell": "{index} من {count}",
		"kit.nomatches": "لا توجد نتائج", "kit.options": "إظهار الخيارات", "kit.remove": "إزالة {label}", "kit.selectall": "تحديد الكل",
		"kit.newtab": "يفتح في علامة تبويب جديدة", "kit.maxreached": "تم بلوغ الحد الأقصى {max}", "kit.removed": "تمت إزالة {label}", "kit.added": "تمت إضافة {label}",
	}
	maps.Copy(base, more)
	return base
}

// PluralsEN returns only the English kit plural messages, for programs that
// have no other locale.
func PluralsEN() map[string]i18n.PluralForms {
	return map[string]i18n.PluralForms{"kit.files": {One: "{count} file chosen", Other: "{count} files chosen"}}
}

// Plurals returns the kit's plural messages for a locale.
func Plurals(locale string) map[string]i18n.PluralForms {
	switch locale {
	case "es":
		return map[string]i18n.PluralForms{"kit.files": {One: "{count} archivo elegido", Other: "{count} archivos elegidos"}}
	case "ar":
		return map[string]i18n.PluralForms{"kit.files": {
			Zero: "لم يتم اختيار ملفات", One: "تم اختيار ملف واحد", Two: "تم اختيار ملفين",
			Few: "تم اختيار {count} ملفات", Many: "تم اختيار {count} ملفًا", Other: "تم اختيار {count} ملف"}}
	}
	return PluralsEN()
}
