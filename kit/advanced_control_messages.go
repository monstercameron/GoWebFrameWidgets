package kit

// AdvancedControlCatalog combines the standalone advanced-control messages
// for applications that merge component catalogues into their i18n bundle.
func AdvancedControlCatalog(locale string) map[string]string {
	out := SignatureCatalog(locale)
	for key, value := range TimeZoneCatalog(locale) {
		out[key] = value
	}
	return out
}

// SignatureCatalog returns the SignaturePad messages for a supported locale.
func SignatureCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"kit.signature.label": "Firma", "kit.signature.name": "Nombre escrito", "kit.signature.hint": "Dibuja con el ratón, el lápiz o el tacto, o escribe tu nombre.", "kit.signature.undo": "Deshacer trazo", "kit.signature.clear": "Borrar firma", "kit.signature.export": "Copiar o exportar SVG"}
	case "ar":
		return map[string]string{"kit.signature.label": "التوقيع", "kit.signature.name": "الاسم المكتوب", "kit.signature.hint": "ارسم بالماوس أو القلم أو اللمس، أو اكتب اسمك.", "kit.signature.undo": "التراجع عن الخط", "kit.signature.clear": "مسح التوقيع", "kit.signature.export": "نسخ أو تصدير SVG"}
	default:
		return map[string]string{"kit.signature.label": "Signature", "kit.signature.name": "Typed name", "kit.signature.hint": "Draw with a mouse, pen or touch, or type your name.", "kit.signature.undo": "Undo stroke", "kit.signature.clear": "Clear signature", "kit.signature.export": "Copy or export SVG"}
	}
}

// TimeZoneCatalog returns the TimeZoneSelect messages for a supported locale.
func TimeZoneCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"kit.timezone.label": "Zona horaria"}
	case "ar":
		return map[string]string{"kit.timezone.label": "المنطقة الزمنية"}
	default:
		return map[string]string{"kit.timezone.label": "Time zone"}
	}
}

func init() {
	Fallback("kit.signature.", SignatureCatalog)
	Fallback("kit.timezone.", TimeZoneCatalog)
}
