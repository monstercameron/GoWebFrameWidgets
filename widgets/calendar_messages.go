package widgets

// calendarMessages returns the calendar family strings in the requested locale.
func calendarMessages(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"wg.calendar.clear":                "Borrar fecha",
			"wg.calendar.events":               "{count} eventos",
			"wg.calendar.grid":                 "Calendario",
			"wg.calendar.week":                 "Semana",
			"wg.calendar.agenda":               "Agenda",
			"wg.calendar.today":                "hoy",
			"wg.calendar.scheduled":            "elementos programados",
			"wg.calendar.sample.calibration":   "Revisión de calibración",
			"wg.calendar.sample.inspection":    "Inspección del indicador",
			"wg.calendar.sample.handoff":       "Cambio de turno",
			"wg.period.previous":               "Período anterior",
			"wg.period.next":                   "Período siguiente",
			"wg.period.custom":                 "Período personalizado",
			"wg.period.month":                  "Este mes",
			"wg.period.trailing":               "Últimos 365 días",
			"wg.period.year":                   "Año natural",
			"wg.period.cancel":                 "Cancelar cambios",
			"wg.period.range":                  "Desde {start} hasta {end}",
			"wg.range.invalid.crosses-off-day": "El rango incluye un día no disponible.",
			"wg.range.invalid.too-short":       "El rango es más corto que el mínimo permitido.",
			"wg.range.invalid.too-long":        "El rango es más largo que el máximo permitido.",
		}
	case "ar":
		return map[string]string{
			"wg.calendar.clear":                "مسح التاريخ",
			"wg.calendar.events":               "{count} أحداث",
			"wg.calendar.grid":                 "التقويم",
			"wg.calendar.week":                 "الأسبوع",
			"wg.calendar.agenda":               "جدول الأعمال",
			"wg.calendar.today":                "اليوم",
			"wg.calendar.scheduled":            "عناصر مجدولة",
			"wg.calendar.sample.calibration":   "فحص المعايرة",
			"wg.calendar.sample.inspection":    "فحص المؤشر",
			"wg.calendar.sample.handoff":       "تسليم المناوبة",
			"wg.period.previous":               "الفترة السابقة",
			"wg.period.next":                   "الفترة التالية",
			"wg.period.custom":                 "فترة مخصصة",
			"wg.period.month":                  "هذا الشهر",
			"wg.period.trailing":               "آخر 365 يومًا",
			"wg.period.year":                   "السنة التقويمية",
			"wg.period.cancel":                 "إلغاء التغييرات",
			"wg.period.range":                  "من {start} إلى {end}",
			"wg.range.invalid.crosses-off-day": "يتضمن النطاق يومًا غير متاح.",
			"wg.range.invalid.too-short":       "النطاق أقصر من الحد الأدنى المسموح.",
			"wg.range.invalid.too-long":        "النطاق أطول من الحد الأقصى المسموح.",
		}
	default:
		return map[string]string{
			"wg.calendar.clear":                "Clear date",
			"wg.calendar.events":               "{count} events",
			"wg.calendar.grid":                 "Calendar",
			"wg.calendar.week":                 "Week",
			"wg.calendar.agenda":               "Agenda",
			"wg.calendar.today":                "today",
			"wg.calendar.scheduled":            "scheduled items",
			"wg.calendar.sample.calibration":   "Calibration check",
			"wg.calendar.sample.inspection":    "Gauge inspection",
			"wg.calendar.sample.handoff":       "Shift handoff",
			"wg.period.previous":               "Previous period",
			"wg.period.next":                   "Next period",
			"wg.period.custom":                 "Custom period",
			"wg.period.month":                  "This month",
			"wg.period.trailing":               "Last 365 days",
			"wg.period.year":                   "Calendar year",
			"wg.period.cancel":                 "Cancel changes",
			"wg.period.range":                  "From {start} to {end}",
			"wg.range.invalid.crosses-off-day": "The range includes an unavailable day.",
			"wg.range.invalid.too-short":       "The range is shorter than the minimum allowed.",
			"wg.range.invalid.too-long":        "The range is longer than the maximum allowed.",
		}
	}
}
