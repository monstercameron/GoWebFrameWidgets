package widgets

// ExpressionEditorCatalog returns standalone expression editor strings for
// English, Spanish or Arabic. Merge this map into the application's widget bundle.
func ExpressionEditorCatalog(locale string) map[string]string {
	translations := map[string]map[string]string{
		"en": {"wg.expression.variables": "Available variables", "wg.expression.checks": "Formula checks", "wg.expression.cost": "Cost is not available in this scenario."},
		"es": {"wg.expression.variables": "Variables disponibles", "wg.expression.checks": "Comprobaciones de la fórmula", "wg.expression.cost": "El coste no está disponible en este escenario."},
		"ar": {"wg.expression.variables": "المتغيرات المتاحة", "wg.expression.checks": "فحوصات الصيغة", "wg.expression.cost": "التكلفة غير متاحة في هذا السيناريو."},
	}
	if messages, ok := translations[locale]; ok {
		return messages
	}
	return translations["en"]
}

// TokenFieldCatalog returns standalone token field strings for English, Spanish
// or Arabic. Merge this map into the application's widget bundle.
func TokenFieldCatalog(locale string) map[string]string {
	translations := map[string]map[string]string{
		"en": {"wg.token.insert": "Insert variable", "wg.token.remove": "Remove variable"},
		"es": {"wg.token.insert": "Insertar variable", "wg.token.remove": "Eliminar variable"},
		"ar": {"wg.token.insert": "إدراج متغير", "wg.token.remove": "إزالة المتغير"},
	}
	if messages, ok := translations[locale]; ok {
		return messages
	}
	return translations["en"]
}
