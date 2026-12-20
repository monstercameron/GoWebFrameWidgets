package widgets

// MatrixGridCatalog returns the MatrixTable and DataGrid lab strings for one locale.
// Merge its entries into Catalog and CatalogEN alongside the other widget catalogues.
func MatrixGridCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"wg.matrix.group": "Operaciones", "wg.matrix.rent": "Alquiler del taller", "wg.matrix.parts": "Repuestos", "wg.matrix.sales": "Ventas", "wg.matrix.january": "Enero", "wg.matrix.february": "Febrero", "wg.matrix.march": "Marzo", "wg.datagrid.part": "Pieza", "wg.datagrid.quantity": "Cantidad", "wg.datagrid.gauge": "Bloque patrón", "wg.datagrid.dial": "Indicador de cuadrante", "wg.datagrid.probe": "Cable de sonda", "wg.datagrid.whole": "Escribe un número entero."}
	case "ar":
		return map[string]string{"wg.matrix.group": "العمليات", "wg.matrix.rent": "إيجار الورشة", "wg.matrix.parts": "قطع الغيار", "wg.matrix.sales": "المبيعات", "wg.matrix.january": "يناير", "wg.matrix.february": "فبراير", "wg.matrix.march": "مارس", "wg.datagrid.part": "القطعة", "wg.datagrid.quantity": "الكمية", "wg.datagrid.gauge": "كتلة قياس", "wg.datagrid.dial": "مؤشر قرصي", "wg.datagrid.probe": "كابل المجس", "wg.datagrid.whole": "أدخل عددًا صحيحًا."}
	default:
		return map[string]string{"wg.matrix.group": "Operations", "wg.matrix.rent": "Workshop rent", "wg.matrix.parts": "Replacement parts", "wg.matrix.sales": "Sales", "wg.matrix.january": "January", "wg.matrix.february": "February", "wg.matrix.march": "March", "wg.datagrid.part": "Part", "wg.datagrid.quantity": "Quantity", "wg.datagrid.gauge": "Gauge block", "wg.datagrid.dial": "Dial indicator", "wg.datagrid.probe": "Probe cable", "wg.datagrid.whole": "Enter a whole number."}
	}
}
