package widgets

import "github.com/monstercameron/GoWebFrameWerks/i18n"

// showMoreMessages returns the strings of the disclosure that hides and shows
// items.
func showMoreMessages(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"wg.showless": "Mostrar menos"}
	case "ar":
		return map[string]string{"wg.showless": "عرض أقل"}
	}
	return map[string]string{"wg.showless": "Show less"}
}

// Plurals returns the widgets' plural messages for a locale. Merge them with
// the catalogue into the app's i18n bundle, as ui does, so "Show {count} more"
// reads in the locale's plural forms.
func Plurals(locale string) map[string]i18n.PluralForms {
	switch locale {
	case "es":
		return map[string]i18n.PluralForms{"wg.showmore": {One: "Mostrar {count} más", Other: "Mostrar {count} más"},
			"wg.board.cards":        {One: "{lane}, {count} tarjeta", Other: "{lane}, {count} tarjetas"},
			"wg.calendar.events":    {One: "{count} evento", Other: "{count} eventos"},
			"wg.filterbar.on":       {One: "Filtros, {count} activo", Other: "Filtros, {count} activos"},
			"wg.expression.more":    {One: "{count} variable más sin mostrar. Escriba para acotar la lista.", Other: "{count} variables más sin mostrar. Escriba para acotar la lista."},
			"wg.expression.matches": {One: "{count} variable coincide", Other: "{count} variables coinciden"},
			"wg.changereview.apply": {One: "Hacer {count} cambio", Other: "Hacer {count} cambios"}}
	case "ar":
		return map[string]i18n.PluralForms{"wg.showmore": {
			One: "عرض عنصر إضافي واحد", Two: "عرض عنصرين إضافيين",
			Few: "عرض {count} عناصر إضافية", Many: "عرض {count} عنصرًا إضافيًا", Other: "عرض {count} عنصر إضافي"},
			"wg.board.cards": {Zero: "{lane}، لا بطاقات", One: "{lane}، بطاقة واحدة", Two: "{lane}، بطاقتان",
				Few: "{lane}، {count} بطاقات", Many: "{lane}، {count} بطاقة", Other: "{lane}، {count} بطاقة"},
			"wg.calendar.events": {Zero: "لا أحداث", One: "حدث واحد", Two: "حدثان",
				Few: "{count} أحداث", Many: "{count} حدثًا", Other: "{count} حدث"},
			"wg.filterbar.on": {
				One: "عوامل التصفية، واحد مفعّل", Two: "عوامل التصفية، اثنان مفعّلان",
				Few: "عوامل التصفية، {count} مفعّلة", Many: "عوامل التصفية، {count} مفعّلًا", Other: "عوامل التصفية، {count} مفعّل"},
			"wg.expression.more": {
				One: "متغير واحد آخر غير معروض. اكتب لتضييق القائمة.", Two: "متغيران آخران غير معروضين. اكتب لتضييق القائمة.",
				Few: "{count} متغيرات أخرى غير معروضة. اكتب لتضييق القائمة.", Many: "{count} متغيرًا آخر غير معروض. اكتب لتضييق القائمة.", Other: "{count} متغير آخر غير معروض. اكتب لتضييق القائمة."},
			"wg.expression.matches": {
				One: "متغير واحد مطابق", Two: "متغيران مطابقان",
				Few: "{count} متغيرات مطابقة", Many: "{count} متغيرًا مطابقًا", Other: "{count} متغير مطابق"},
			"wg.changereview.apply": {Zero: "لا تغييرات لإجرائها", One: "إجراء تغيير واحد", Two: "إجراء تغييرين",
				Few: "إجراء {count} تغييرات", Many: "إجراء {count} تغييرًا", Other: "إجراء {count} تغيير"}}
	}
	return map[string]i18n.PluralForms{"wg.showmore": {One: "Show {count} more", Other: "Show {count} more"},
		"wg.board.cards":        {One: "{lane}, {count} card", Other: "{lane}, {count} cards"},
		"wg.calendar.events":    {One: "{count} event", Other: "{count} events"},
		"wg.filterbar.on":       {One: "Filters, {count} on", Other: "Filters, {count} on"},
		"wg.expression.more":    {One: "{count} more variable not shown. Type to narrow the list.", Other: "{count} more variables not shown. Type to narrow the list."},
		"wg.expression.matches": {One: "{count} variable matches", Other: "{count} variables match"},
		"wg.changereview.apply": {One: "Make {count} change", Other: "Make {count} changes"}}
}
