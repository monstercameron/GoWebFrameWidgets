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
	for _, area := range []map[string]map[string]string{kitPageMessages, widgetsPageMessages, chartsPageMessages, browsePageMessages, layoutMessages} {
		maps.Copy(all, area[locale])
	}
	return all
}

var messagesEN = map[string]string{
	"lab.record.limit":     "Limit",
	"lab.record.confirmed": "Confirmed",
	"lab.record.date":      "Last checked",
	"lab.record.title":     "Typed record form",
	"lab.record.hint":      "Incomplete numbers stay in the field until they can be parsed.",
	"lab.record.reset":     "Reset",
	"lab.record.saved":     "Saved limit",
	"w.title":              "Widgets", "w.lead": "Whole pieces of an interface: dialogs, menus, forms, tables. Pick one, adjust it, and copy the Go code.",
	"w.lab": "Widget lab", "w.pick": "Widget", "w.copied": "Code copied", "w.copyfail": "Could not copy. Select the code and copy it by hand.",

	"ctl.title": "Controls",

	"lab.title": "Control lab", "lab.note": "Change the parameters and the preview follows. The code below follows your changes too.",
	"lab.pick": "Control", "lab.preview": "Preview", "lab.config": "Parameters", "lab.code": "Go code", "lab.copy": "Copy code", "lab.copied": "Copied",
	"lab.api": "API", "lab.col.field": "Field", "lab.col.type": "Type", "lab.col.default": "Default", "lab.col.doc": "What it does", "lab.col.live": "Adjustable", "lab.yes": "yes",
	"lab.group.general": "General", "lab.group.content": "Content", "lab.group.appearance": "Appearance", "lab.group.motion": "Motion",
	"lab.group.states": "States", "lab.group.behaviour": "Behaviour", "lab.group.events": "Events", "lab.group.common": "Common to every control",
	"lab.log": "Event log", "lab.clear": "Clear",
	"lab.group.rawevents": "Raw browser events", "lab.dropzone": "Drag the button onto this zone",
	"lab.value": "Value:", "lab.group.range": "Range", "lab.group.rules": "Rules", "lab.group.thresholds": "Thresholds",
	"ctl.kicker":        "GoWebFrame Widgets · Controls",
	"ctl.copy":          "Copy",
	"ctl.stat.controls": "controls",
	"ctl.stat.widgets":  "widgets",
	"ctl.stat.tokens":   "design tokens",
	"ctl.stat.modes":    "colour modes",
	"theme.title":       "Theme",
	"theme.accent":      "Accent",
	"theme.signal":      "Signal", "theme.signal.red": "Red", "theme.signal.amber": "Amber", "theme.signal.magenta": "Magenta",
	"theme.corners":             "Corners",
	"theme.density":             "Density",
	"theme.type":                "Type",
	"theme.reset":               "Reset",
	"theme.accent.cobalt":       "Cobalt",
	"theme.accent.teal":         "Teal",
	"theme.accent.violet":       "Violet",
	"theme.accent.graphite":     "Graphite",
	"theme.corners.square":      "Square",
	"theme.corners.soft":        "Soft",
	"theme.corners.round":       "Round",
	"theme.density.compact":     "Compact",
	"theme.density.standard":    "Standard",
	"theme.density.comfortable": "Comfortable",
	"theme.density.touch":       "Touch",
	"theme.type.barlow":         "Barlow",
	"theme.type.system":         "System",
	"ctl.lead":                  "Every control in the kit, live. Each section has a preview, every parameter as an input named after its Go field, the Go code and the API. The theme settings apply to all of them.",
	"ctl.side":                  "Theme and index",
	"ctl.index":                 "Controls",
	"ctl.params":                "Parameters",
	"theme.note":                "One ds.Config retunes every control. The controls on this page follow your choices.",
}

var messagesES = map[string]string{
	"lab.record.limit":     "Límite",
	"lab.record.confirmed": "Confirmado",
	"lab.record.date":      "Última revisión",
	"lab.record.title":     "Formulario de registro tipado",
	"lab.record.hint":      "Los números incompletos permanecen en el campo hasta que sean válidos.",
	"lab.record.reset":     "Restablecer",
	"lab.record.saved":     "Límite guardado",
	"w.title":              "Widgets", "w.lead": "Piezas completas de una interfaz: diálogos, menús, formularios, tablas. Elige una, ajústala y copia el código Go.",
	"w.lab": "Laboratorio de widgets", "w.pick": "Widget", "w.copied": "Código copiado", "w.copyfail": "No se pudo copiar. Selecciona el código y cópialo a mano.",

	"ctl.title": "Controles",

	"lab.title": "Laboratorio de controles", "lab.note": "Cambia los parámetros y la vista previa los sigue. El código de abajo también sigue tus cambios.",
	"lab.pick": "Control", "lab.preview": "Vista previa", "lab.config": "Parámetros", "lab.code": "Código Go", "lab.copy": "Copiar código", "lab.copied": "Copiado",
	"lab.api": "API", "lab.col.field": "Campo", "lab.col.type": "Tipo", "lab.col.default": "Valor por defecto", "lab.col.doc": "Qué hace", "lab.col.live": "Ajustable", "lab.yes": "sí",
	"lab.group.general": "General", "lab.group.content": "Contenido", "lab.group.appearance": "Apariencia", "lab.group.motion": "Movimiento",
	"lab.group.states": "Estados", "lab.group.behaviour": "Comportamiento", "lab.group.events": "Eventos", "lab.group.common": "Común a todos los controles",
	"lab.log": "Registro de eventos", "lab.clear": "Borrar",
	"lab.group.rawevents": "Eventos sin procesar del navegador", "lab.dropzone": "Arrastra el botón a esta zona",
	"lab.value": "Valor:", "lab.group.range": "Intervalo", "lab.group.rules": "Reglas", "lab.group.thresholds": "Umbrales",
	"ctl.kicker":        "GoWebFrame Widgets · Controles",
	"ctl.copy":          "Copiar",
	"ctl.stat.controls": "controles",
	"ctl.stat.widgets":  "widgets",
	"ctl.stat.tokens":   "tokens de diseño",
	"ctl.stat.modes":    "modos de color",
	"theme.title":       "Tema",
	"theme.accent":      "Acento",
	"theme.signal":      "Señal", "theme.signal.red": "Rojo", "theme.signal.amber": "Ámbar", "theme.signal.magenta": "Magenta",
	"theme.corners":             "Esquinas",
	"theme.density":             "Densidad",
	"theme.type":                "Tipografía",
	"theme.reset":               "Restablecer",
	"theme.accent.cobalt":       "Cobalto",
	"theme.accent.teal":         "Verde azulado",
	"theme.accent.violet":       "Violeta",
	"theme.accent.graphite":     "Grafito",
	"theme.corners.square":      "Rectas",
	"theme.corners.soft":        "Suaves",
	"theme.corners.round":       "Redondas",
	"theme.density.compact":     "Compacta",
	"theme.density.standard":    "Estándar",
	"theme.density.comfortable": "Holgada",
	"theme.density.touch":       "Táctil",
	"theme.type.barlow":         "Barlow",
	"theme.type.system":         "Del sistema",
	"ctl.lead":                  "Todos los controles del kit, en vivo. Cada sección tiene una vista previa, cada parámetro como un campo con el nombre de su campo Go, el código Go y la API. Los ajustes del tema se aplican a todos.",
	"ctl.side":                  "Tema e índice",
	"ctl.index":                 "Controles",
	"ctl.params":                "Parámetros",
	"theme.note":                "Un solo ds.Config reajusta todos los controles. Los controles de esta página siguen tus elecciones.",
}

var messagesAR = map[string]string{
	"lab.record.limit":     "الحد",
	"lab.record.confirmed": "مؤكد",
	"lab.record.date":      "آخر فحص",
	"lab.record.title":     "نموذج سجل محدد النوع",
	"lab.record.hint":      "تبقى الأرقام غير المكتملة في الحقل حتى تصبح صالحة.",
	"lab.record.reset":     "إعادة تعيين",
	"lab.record.saved":     "الحد المحفوظ",
	"w.title":              "الأدوات", "w.lead": "أجزاء كاملة من الواجهة: مربعات حوار وقوائم ونماذج وجداول. اختر واحدة واضبطها وانسخ شيفرة Go.",
	"w.lab": "مختبر الأدوات", "w.pick": "الأداة", "w.copied": "تم نسخ الشيفرة", "w.copyfail": "تعذر النسخ. حدد الشيفرة وانسخها يدويًا.",

	"ctl.title": "عناصر التحكم",

	"lab.title": "مختبر عناصر التحكم", "lab.note": "غيّر المعاملات وستتبعها المعاينة. وتتبع الشيفرة أدناه تغييراتك أيضًا.",
	"lab.pick": "عنصر التحكم", "lab.preview": "المعاينة", "lab.config": "المعاملات", "lab.code": "شيفرة Go", "lab.copy": "نسخ الشيفرة", "lab.copied": "تم النسخ",
	"lab.api": "واجهة البرمجة", "lab.col.field": "الحقل", "lab.col.type": "النوع", "lab.col.default": "الافتراضي", "lab.col.doc": "وظيفته", "lab.col.live": "قابل للضبط", "lab.yes": "نعم",
	"lab.group.general": "عام", "lab.group.content": "المحتوى", "lab.group.appearance": "المظهر", "lab.group.motion": "الحركة",
	"lab.group.states": "الحالات", "lab.group.behaviour": "السلوك", "lab.group.events": "الأحداث", "lab.group.common": "مشترك بين كل عناصر التحكم",
	"lab.log": "سجل الأحداث", "lab.clear": "مسح",
	"lab.group.rawevents": "أحداث المتصفح الخام", "lab.dropzone": "اسحب الزر إلى هذه المنطقة",
	"lab.value": "القيمة:", "lab.group.range": "النطاق", "lab.group.rules": "القواعد", "lab.group.thresholds": "العتبات",
	"ctl.kicker":        "GoWebFrame Widgets · عناصر التحكم",
	"ctl.copy":          "نسخ",
	"ctl.stat.controls": "عنصر تحكم",
	"ctl.stat.widgets":  "أداة",
	"ctl.stat.tokens":   "رمز تصميم",
	"ctl.stat.modes":    "أوضاع ألوان",
	"theme.title":       "السمة",
	"theme.accent":      "لون التمييز",
	"theme.signal":      "لون الإشارة", "theme.signal.red": "أحمر", "theme.signal.amber": "كهرماني", "theme.signal.magenta": "أرجواني",
	"theme.corners":             "الزوايا",
	"theme.density":             "الكثافة",
	"theme.type":                "الخط",
	"theme.reset":               "إعادة الضبط",
	"theme.accent.cobalt":       "كوبالتي",
	"theme.accent.teal":         "أزرق مخضر",
	"theme.accent.violet":       "بنفسجي",
	"theme.accent.graphite":     "جرافيتي",
	"theme.corners.square":      "حادة",
	"theme.corners.soft":        "لينة",
	"theme.corners.round":       "مستديرة",
	"theme.density.compact":     "مضغوطة",
	"theme.density.standard":    "قياسية",
	"theme.density.comfortable": "مريحة",
	"theme.density.touch":       "لمسية",
	"theme.type.barlow":         "Barlow",
	"theme.type.system":         "خط النظام",
	"ctl.lead":                  "كل عناصر التحكم في الحزمة، حية. لكل قسم معاينة، وكل معامل كحقل يحمل اسم حقله في Go، وشيفرة Go، وواجهة البرمجة. إعدادات السمة تنطبق عليها كلها.",
	"ctl.side":                  "السمة والفهرس",
	"ctl.index":                 "عناصر التحكم",
	"ctl.params":                "المعاملات",
	"theme.note":                "ds.Config واحد يعيد ضبط كل عناصر التحكم. عناصر التحكم في هذه الصفحة تتبع اختياراتك.",
}
