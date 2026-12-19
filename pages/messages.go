package pages

import "maps"

// Catalog returns the page strings for a locale. Merge it into the
// application's i18n bundle.
func Catalog(locale string) map[string]string {
	page, tokens := messagesEN, tokensEN
	switch locale {
	case "es":
		page, tokens = messagesES, tokensES
	case "ar":
		page, tokens = messagesAR, tokensAR
	}
	all := maps.Clone(page)
	maps.Copy(all, tokens)
	return all
}

var messagesEN = map[string]string{
	"w.title": "Widgets", "w.lead": "Whole pieces of an interface: dialogs, menus, forms, tables. Pick one, adjust it, and copy the Go code.",
	"w.lab": "Widget lab", "w.pick": "Widget", "w.copied": "Code copied", "w.copyfail": "Could not copy. Select the code and copy it by hand.",

	"ctl.title": "Controls",
	"ctl.lead":  "Pick a control, adjust every parameter at runtime, and copy the Go code that builds it.",

	"lab.title": "Control lab", "lab.note": "Change the parameters and the preview follows. The code below follows your changes too.",
	"lab.pick": "Control", "lab.preview": "Preview", "lab.config": "Parameters", "lab.code": "Go code", "lab.copy": "Copy code", "lab.copied": "Copied",
	"lab.api": "API", "lab.col.field": "Field", "lab.col.type": "Type", "lab.col.default": "Default", "lab.col.doc": "What it does", "lab.col.live": "Adjustable", "lab.yes": "yes",
	"lab.group.general": "General", "lab.group.content": "Content", "lab.group.appearance": "Appearance", "lab.group.motion": "Motion",
	"lab.group.states": "States", "lab.group.behaviour": "Behaviour", "lab.group.events": "Events", "lab.group.common": "Common to every control",
	"lab.log": "Event log", "lab.clear": "Clear",
	"lab.group.rawevents": "Raw browser events", "lab.dropzone": "Drag the button onto this zone",
	"lab.value": "Value:", "lab.group.range": "Range", "lab.group.rules": "Rules", "lab.group.thresholds": "Thresholds",
}

var messagesES = map[string]string{
	"w.title": "Widgets", "w.lead": "Piezas completas de una interfaz: diálogos, menús, formularios, tablas. Elige una, ajústala y copia el código Go.",
	"w.lab": "Laboratorio de widgets", "w.pick": "Widget", "w.copied": "Código copiado", "w.copyfail": "No se pudo copiar. Selecciona el código y cópialo a mano.",

	"ctl.title": "Controles",
	"ctl.lead":  "Elige un control, ajusta cada parámetro en tiempo de ejecución y copia el código Go que lo construye.",

	"lab.title": "Laboratorio de controles", "lab.note": "Cambia los parámetros y la vista previa los sigue. El código de abajo también sigue tus cambios.",
	"lab.pick": "Control", "lab.preview": "Vista previa", "lab.config": "Parámetros", "lab.code": "Código Go", "lab.copy": "Copiar código", "lab.copied": "Copiado",
	"lab.api": "API", "lab.col.field": "Campo", "lab.col.type": "Tipo", "lab.col.default": "Valor por defecto", "lab.col.doc": "Qué hace", "lab.col.live": "Ajustable", "lab.yes": "sí",
	"lab.group.general": "General", "lab.group.content": "Contenido", "lab.group.appearance": "Apariencia", "lab.group.motion": "Movimiento",
	"lab.group.states": "Estados", "lab.group.behaviour": "Comportamiento", "lab.group.events": "Eventos", "lab.group.common": "Común a todos los controles",
	"lab.log": "Registro de eventos", "lab.clear": "Borrar",
	"lab.group.rawevents": "Eventos sin procesar del navegador", "lab.dropzone": "Arrastra el botón a esta zona",
	"lab.value": "Valor:", "lab.group.range": "Intervalo", "lab.group.rules": "Reglas", "lab.group.thresholds": "Umbrales",
}

var messagesAR = map[string]string{
	"w.title": "الأدوات", "w.lead": "أجزاء كاملة من الواجهة: مربعات حوار وقوائم ونماذج وجداول. اختر واحدة واضبطها وانسخ شيفرة Go.",
	"w.lab": "مختبر الأدوات", "w.pick": "الأداة", "w.copied": "تم نسخ الشيفرة", "w.copyfail": "تعذر النسخ. حدد الشيفرة وانسخها يدويًا.",

	"ctl.title": "عناصر التحكم",
	"ctl.lead":  "اختر عنصر تحكم، واضبط كل معامل أثناء التشغيل، وانسخ شيفرة Go التي تبنيه.",

	"lab.title": "مختبر عناصر التحكم", "lab.note": "غيّر المعاملات وستتبعها المعاينة. وتتبع الشيفرة أدناه تغييراتك أيضًا.",
	"lab.pick": "عنصر التحكم", "lab.preview": "المعاينة", "lab.config": "المعاملات", "lab.code": "شيفرة Go", "lab.copy": "نسخ الشيفرة", "lab.copied": "تم النسخ",
	"lab.api": "واجهة البرمجة", "lab.col.field": "الحقل", "lab.col.type": "النوع", "lab.col.default": "الافتراضي", "lab.col.doc": "وظيفته", "lab.col.live": "قابل للضبط", "lab.yes": "نعم",
	"lab.group.general": "عام", "lab.group.content": "المحتوى", "lab.group.appearance": "المظهر", "lab.group.motion": "الحركة",
	"lab.group.states": "الحالات", "lab.group.behaviour": "السلوك", "lab.group.events": "الأحداث", "lab.group.common": "مشترك بين كل عناصر التحكم",
	"lab.log": "سجل الأحداث", "lab.clear": "مسح",
	"lab.group.rawevents": "أحداث المتصفح الخام", "lab.dropzone": "اسحب الزر إلى هذه المنطقة",
	"lab.value": "القيمة:", "lab.group.range": "النطاق", "lab.group.rules": "القواعد", "lab.group.thresholds": "العتبات",
}
