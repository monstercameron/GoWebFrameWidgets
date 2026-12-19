package kit

import "github.com/monstercameron/GoWebFrameWerks/i18n"

// Catalog returns the strings the kit itself needs, keyed under "kit.". Merge
// it, and Plurals, into the application's i18n bundle.
func Catalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"kit.required": "obligatorio", "kit.clear": "Borrar", "kit.increase": "Aumentar", "kit.decrease": "Disminuir",
			"kit.show": "Mostrar", "kit.hide": "Ocultar", "kit.choosefile": "Elegir archivo", "kit.nofile": "Ningún archivo elegido",
			"kit.presets": "Colores predefinidos",
		}
	case "ar":
		return map[string]string{
			"kit.required": "مطلوب", "kit.clear": "مسح", "kit.increase": "زيادة", "kit.decrease": "إنقاص",
			"kit.show": "إظهار", "kit.hide": "إخفاء", "kit.choosefile": "اختيار ملف", "kit.nofile": "لم يتم اختيار ملف",
			"kit.presets": "ألوان جاهزة",
		}
	}
	return map[string]string{
		"kit.required": "required", "kit.clear": "Clear", "kit.increase": "Increase", "kit.decrease": "Decrease",
		"kit.show": "Show", "kit.hide": "Hide", "kit.choosefile": "Choose file", "kit.nofile": "No file chosen",
		"kit.presets": "Preset colours",
	}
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
	return map[string]i18n.PluralForms{"kit.files": {One: "{count} file chosen", Other: "{count} files chosen"}}
}
