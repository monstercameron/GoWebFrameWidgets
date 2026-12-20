package widgets

// ImportWizardCatalog returns the ImportWizard strings for en, es or ar.
func ImportWizardCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"wg.import.mapping":            "Asignar columnas",
			"wg.import.review":             "Revisar filas",
			"wg.import.cancel":             "Cancelar importación",
			"wg.import.retry":              "Reanudar revisión",
			"wg.import.exclude":            "Excluir duplicado",
			"wg.import.accepted":           "Filas aceptadas",
			"wg.import.needs-review":       "Necesitan revisión",
			"wg.import.required":           "Asigna un destino obligatorio.",
			"wg.import.duplicate":          "Este destino está asignado más de una vez.",
			"wg.import.choose-destination": "Elige un destino",
			"wg.import.row":                "Fila",
			"wg.import.previous-batch":     "Filas anteriores",
			"wg.import.next-batch":         "Filas siguientes",
			"wg.import.excluded":           "Filas excluidas",
			"wg.import.duplicates":         "Duplicados",
			"wg.import.include":            "Incluir duplicado",
			"wg.import.ids":                "Cada fila necesita un identificador distinto y no vacío.",
		}
	case "ar":
		return map[string]string{
			"wg.import.mapping":            "تعيين الأعمدة",
			"wg.import.review":             "مراجعة الصفوف",
			"wg.import.cancel":             "إلغاء الاستيراد",
			"wg.import.retry":              "استئناف المراجعة",
			"wg.import.exclude":            "استبعاد التكرار",
			"wg.import.accepted":           "الصفوف المقبولة",
			"wg.import.needs-review":       "تحتاج إلى مراجعة",
			"wg.import.required":           "عيّن وجهة مطلوبة.",
			"wg.import.duplicate":          "تم تعيين هذه الوجهة أكثر من مرة.",
			"wg.import.choose-destination": "اختر وجهة",
			"wg.import.row":                "صف",
			"wg.import.previous-batch":     "الصفوف السابقة",
			"wg.import.next-batch":         "الصفوف التالية",
			"wg.import.excluded":           "الصفوف المستبعدة",
			"wg.import.duplicates":         "التكرار",
			"wg.import.include":            "تضمين الصف المكرر",
			"wg.import.ids":                "يحتاج كل صف إلى معرف فريد غير فارغ.",
		}
	default:
		return map[string]string{
			"wg.import.mapping":            "Map columns",
			"wg.import.review":             "Review rows",
			"wg.import.cancel":             "Cancel import",
			"wg.import.retry":              "Resume review",
			"wg.import.exclude":            "Exclude duplicate",
			"wg.import.accepted":           "Accepted rows",
			"wg.import.needs-review":       "Needs review",
			"wg.import.required":           "Map a required destination.",
			"wg.import.duplicate":          "This destination is mapped more than once.",
			"wg.import.choose-destination": "Choose a destination",
			"wg.import.row":                "Row",
			"wg.import.previous-batch":     "Previous rows",
			"wg.import.next-batch":         "Next rows",
			"wg.import.excluded":           "Excluded rows",
			"wg.import.duplicates":         "Duplicates",
			"wg.import.include":            "Include duplicate",
			"wg.import.ids":                "Each row needs a unique, nonempty ID.",
		}
	}
}
