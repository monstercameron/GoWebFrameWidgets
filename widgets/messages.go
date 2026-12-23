package widgets

import (
	"maps"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func init() { kit.Fallback("wg.", func(string) map[string]string { return CatalogEN() }) }

// CatalogEN returns only the English strings of the widgets. An English-only
// program that merges it instead of Catalog links no other locale's table.
func CatalogEN() map[string]string {
	out := baseEN()
	maps.Copy(out, siteEN())
	maps.Copy(out, calendarMessages("en"))
	maps.Copy(out, showMoreMessages("en"))
	maps.Copy(out, avatarGroupMessages("en"))
	maps.Copy(out, languageMessages("en"))
	mergeComponentMessages(out, "en")
	return out
}

// Catalog returns the widgets' own strings for one locale: "en" (the default),
// "es" or "ar". Merge it into your i18n bundle with kit.Catalog; without it the
// widgets read in English.
func Catalog(locale string) map[string]string {
	out := base(locale)
	maps.Copy(out, site(locale))
	maps.Copy(out, calendarMessages(locale))
	maps.Copy(out, showMoreMessages(locale))
	maps.Copy(out, avatarGroupMessages(locale))
	maps.Copy(out, languageMessages(locale))
	mergeComponentMessages(out, locale)
	return out
}

func mergeComponentMessages(out map[string]string, locale string) {
	maps.Copy(out, MatrixGridCatalog(locale))
	maps.Copy(out, UploadQueueCatalog(locale))
	maps.Copy(out, ExpressionEditorCatalog(locale))
	maps.Copy(out, TokenFieldCatalog(locale))
	maps.Copy(out, EditablePanelCatalog(locale))
	maps.Copy(out, NodeEditorCatalog(locale))
	maps.Copy(out, FlowStepsCatalog(locale))
	maps.Copy(out, ImportWizardCatalog(locale))
	maps.Copy(out, RepeaterCatalog(locale))
	maps.Copy(out, ImageGalleryCatalog(locale))
	maps.Copy(out, LightboxCatalog(locale))
	maps.Copy(out, FilterBarCatalog(locale))
	maps.Copy(out, RecordRowCatalog(locale))
	maps.Copy(out, SelectionBarCatalog(locale))
	maps.Copy(out, RuleBuilderCatalog(locale))
	maps.Copy(out, DashboardGridCatalog(locale))
	maps.Copy(out, BoardCatalog(locale))
	maps.Copy(out, ReviewQueueCatalog(locale))
	maps.Copy(out, ChangeReviewCatalog(locale))
	maps.Copy(out, ConversationCatalog(locale))
	maps.Copy(out, VideoCatalog(locale))
	maps.Copy(out, EmbedCatalog(locale))
}

// base is the strings of the first widgets.
func base(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"wg.close":         "Cerrar",
			"wg.backtotop":     "Volver arriba",
			"wg.dismiss":       "Descartar",
			"wg.pipeline":      "Estado de las etapas",
			"wg.loading":       "Cargando",
			"wg.breadcrumb":    "Ruta de navegación",
			"wg.more":          "Mostrar páginas ocultas",
			"wg.pagination":    "Paginación",
			"wg.prev":          "Página anterior",
			"wg.next":          "Página siguiente",
			"wg.first":         "Primera página",
			"wg.last":          "Última página",
			"wg.page":          "Página {n}",
			"wg.pageof":        "Página {page} de {pages}",
			"wg.pagejump":      "Ir a la página",
			"wg.go":            "Ir",
			"wg.back":          "Atrás",
			"wg.continue":      "Continuar",
			"wg.finish":        "Finalizar",
			"wg.skip-step":     "Omitir paso",
			"wg.completed":     "completado",
			"wg.stepof":        "Paso {n} de {total}: {title}",
			"wg.stepsdone":     "Completados: {n} de {total}",
			"wg.optional":      "Opcional",
			"wg.notifications": "Notificaciones",
			"wg.search":        "Buscar",
			"wg.table.resize":  "Cambiar el ancho de la columna {column}",
			"wg.noresults":     "Sin coincidencias",
			"wg.commands":      "Comandos",
			"wg.nodata":        "No hay nada que mostrar",
			"wg.selectall":     "Seleccionar todas las filas",
			"wg.select":        "Seleccionar",
			"wg.selectrow":     "Seleccionar {row}",
			"wg.remove":        "Quitar {item}",
			"wg.submit":        "Enviar",
			"wg.resize":        "Redimensionar paneles",
			"wg.prevmonth":     "Mes anterior",
			"wg.nextmonth":     "Mes siguiente",
			"wg.choosedate":    "Elegir una fecha",
			"wg.err.required":  "Este campo es obligatorio.",
			"wg.err.email":     "Escribe un correo, como nombre@ejemplo.com.",
			"wg.err.url":       "Escribe una dirección web que empiece por http o https.",
			"wg.err.number":    "Escribe un número.",
			"wg.err.minlength": "Usa al menos {n} caracteres.",
			"wg.err.maxlength": "Usa como máximo {n} caracteres.",
			"wg.err.min":       "Escribe {n} o más.",
			"wg.err.max":       "Escribe {n} o menos.",
			"wg.err.summary":   "Campos por corregir: {n}",
			"wg.month.1":       "Enero",
			"wg.month.2":       "Febrero",
			"wg.month.3":       "Marzo",
			"wg.month.4":       "Abril",
			"wg.month.5":       "Mayo",
			"wg.month.6":       "Junio",
			"wg.month.7":       "Julio",
			"wg.month.8":       "Agosto",
			"wg.month.9":       "Septiembre",
			"wg.month.10":      "Octubre",
			"wg.month.11":      "Noviembre",
			"wg.month.12":      "Diciembre",
			"wg.day.0":         "Do",
			"wg.day.1":         "Lu",
			"wg.day.2":         "Ma",
			"wg.day.3":         "Mi",
			"wg.day.4":         "Ju",
			"wg.day.5":         "Vi",
			"wg.day.6":         "Sá",
		}
	case "ar":
		return map[string]string{
			"wg.close":         "إغلاق",
			"wg.backtotop":     "العودة إلى الأعلى",
			"wg.dismiss":       "تجاهل",
			"wg.pipeline":      "حالة المراحل",
			"wg.loading":       "جارٍ التحميل",
			"wg.breadcrumb":    "مسار التنقل",
			"wg.more":          "إظهار الصفحات المخفية",
			"wg.pagination":    "ترقيم الصفحات",
			"wg.prev":          "الصفحة السابقة",
			"wg.next":          "الصفحة التالية",
			"wg.first":         "الصفحة الأولى",
			"wg.last":          "الصفحة الأخيرة",
			"wg.page":          "الصفحة {n}",
			"wg.pageof":        "الصفحة {page} من {pages}",
			"wg.pagejump":      "انتقل إلى الصفحة",
			"wg.go":            "انتقل",
			"wg.back":          "رجوع",
			"wg.continue":      "متابعة",
			"wg.finish":        "إنهاء",
			"wg.skip-step":     "تخطي الخطوة",
			"wg.completed":     "مكتملة",
			"wg.stepof":        "الخطوة {n} من {total}: {title}",
			"wg.stepsdone":     "المكتمل: {n} من {total}",
			"wg.optional":      "اختياري",
			"wg.notifications": "الإشعارات",
			"wg.search":        "بحث",
			"wg.table.resize":  "تغيير عرض العمود {column}",
			"wg.noresults":     "لا توجد نتائج مطابقة",
			"wg.commands":      "الأوامر",
			"wg.nodata":        "لا يوجد ما يُعرض",
			"wg.selectall":     "تحديد كل الصفوف",
			"wg.select":        "تحديد",
			"wg.selectrow":     "تحديد {row}",
			"wg.remove":        "إزالة {item}",
			"wg.submit":        "إرسال",
			"wg.resize":        "تغيير حجم اللوحتين",
			"wg.prevmonth":     "الشهر السابق",
			"wg.nextmonth":     "الشهر التالي",
			"wg.choosedate":    "اختر تاريخًا",
			"wg.err.required":  "هذا الحقل مطلوب.",
			"wg.err.email":     "أدخل بريدًا إلكترونيًا مثل name@example.com.",
			"wg.err.url":       "أدخل عنوان ويب يبدأ بـ http أو https.",
			"wg.err.number":    "أدخل رقمًا.",
			"wg.err.minlength": "استخدم {n} أحرف على الأقل.",
			"wg.err.maxlength": "استخدم {n} أحرف على الأكثر.",
			"wg.err.min":       "أدخل {n} أو أكثر.",
			"wg.err.max":       "أدخل {n} أو أقل.",
			"wg.err.summary":   "حقول تحتاج إلى تصحيح: {n}",
			"wg.month.1":       "يناير",
			"wg.month.2":       "فبراير",
			"wg.month.3":       "مارس",
			"wg.month.4":       "أبريل",
			"wg.month.5":       "مايو",
			"wg.month.6":       "يونيو",
			"wg.month.7":       "يوليو",
			"wg.month.8":       "أغسطس",
			"wg.month.9":       "سبتمبر",
			"wg.month.10":      "أكتوبر",
			"wg.month.11":      "نوفمبر",
			"wg.month.12":      "ديسمبر",
			"wg.day.0":         "أحد",
			"wg.day.1":         "اثنين",
			"wg.day.2":         "ثلاثاء",
			"wg.day.3":         "أربعاء",
			"wg.day.4":         "خميس",
			"wg.day.5":         "جمعة",
			"wg.day.6":         "سبت",
		}
	}
	return baseEN()
}

// baseEN is the English strings of the first widgets. A program that has no
// other locale links only this table.
func baseEN() map[string]string {
	return map[string]string{
		"wg.close":         "Close",
		"wg.backtotop":     "Back to top",
		"wg.dismiss":       "Dismiss",
		"wg.pipeline":      "Stage status",
		"wg.loading":       "Loading",
		"wg.breadcrumb":    "Breadcrumb",
		"wg.more":          "Show hidden pages",
		"wg.pagination":    "Pagination",
		"wg.prev":          "Previous page",
		"wg.next":          "Next page",
		"wg.first":         "First page",
		"wg.last":          "Last page",
		"wg.page":          "Page {n}",
		"wg.pageof":        "Page {page} of {pages}",
		"wg.pagejump":      "Go to page",
		"wg.go":            "Go",
		"wg.back":          "Back",
		"wg.continue":      "Continue",
		"wg.finish":        "Finish",
		"wg.skip-step":     "Skip step",
		"wg.completed":     "completed",
		"wg.stepof":        "Step {n} of {total}: {title}",
		"wg.stepsdone":     "{n} of {total} completed",
		"wg.optional":      "Optional",
		"wg.notifications": "Notifications",
		"wg.search":        "Search",
		"wg.table.resize":  "Resize {column} column",
		"wg.noresults":     "No matches",
		"wg.commands":      "Commands",
		"wg.nodata":        "Nothing to show",
		"wg.selectall":     "Select all rows",
		"wg.select":        "Select",
		"wg.selectrow":     "Select {row}",
		"wg.remove":        "Remove {item}",
		"wg.submit":        "Submit",
		"wg.resize":        "Resize panes",
		"wg.prevmonth":     "Previous month",
		"wg.nextmonth":     "Next month",
		"wg.choosedate":    "Choose a date",
		"wg.err.required":  "This field is required.",
		"wg.err.email":     "Enter an email address, such as name@example.com.",
		"wg.err.url":       "Enter a web address starting with http or https.",
		"wg.err.number":    "Enter a number.",
		"wg.err.minlength": "Use at least {n} characters.",
		"wg.err.maxlength": "Use at most {n} characters.",
		"wg.err.min":       "Enter {n} or more.",
		"wg.err.max":       "Enter {n} or less.",
		"wg.err.summary":   "Fields to fix: {n}",
		"wg.month.1":       "January",
		"wg.month.2":       "February",
		"wg.month.3":       "March",
		"wg.month.4":       "April",
		"wg.month.5":       "May",
		"wg.month.6":       "June",
		"wg.month.7":       "July",
		"wg.month.8":       "August",
		"wg.month.9":       "September",
		"wg.month.10":      "October",
		"wg.month.11":      "November",
		"wg.month.12":      "December",
		"wg.day.0":         "Su",
		"wg.day.1":         "Mo",
		"wg.day.2":         "Tu",
		"wg.day.3":         "We",
		"wg.day.4":         "Th",
		"wg.day.5":         "Fr",
		"wg.day.6":         "Sa",
	}
}

// site is the strings of the layout, site and data widgets.
func site(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"wg.announcement":    "Anuncio",
			"wg.banner.reopen":   "Volver a abrir el anuncio",
			"wg.carousel":        "carrusel",
			"wg.code":            "Código",
			"wg.code.marked":     "Línea marcada",
			"wg.copy":            "Copiar",
			"wg.copied":          "Copiado",
			"wg.copied.note":     "Copiado al portapapeles.",
			"wg.copyfail":        "El navegador bloqueó la copia. Selecciona el texto y cópialo tú.",
			"wg.drop.prompt":     "Suelta archivos aquí o pulsa para elegirlos",
			"wg.drop.prompt-one": "Suelta un archivo aquí o pulsa para elegirlo",
			"wg.drop.none":       "Ningún archivo elegido",
			"wg.drop.many":       "{n} archivos elegidos",
			"wg.drop.release":    "Suelta para añadir los archivos",
			"wg.drop.position":   "Archivo {n}",
			"wg.dt.all":          "Todos",
			"wg.dt.everyrow":     "Todas",
			"wg.dt.perpage":      "Filas por página",
			"wg.dt.shown":        "Mostrando {shown} de {total} filas.",
			"wg.dt.chosen":       "{n} elegidas.",
			"wg.dt.sub":          "Filas de {row} ({n})",
			"wg.dt.in":           "en {row}",
			"wg.home":            "Inicio",
			"wg.mode.label":      "Modo de color",
			"wg.mode.light":      "Claro",
			"wg.mode.dark":       "Oscuro",
			"wg.mode.contrast":   "Contraste",
			"wg.mode.system":     "Sistema",
			"wg.mode.switch":     "Cambiar al tema {mode}",

			"wg.mode.light.inline":    "claro",
			"wg.mode.dark.inline":     "oscuro",
			"wg.mode.contrast.inline": "de contraste",
			"wg.mode.system.inline":   "del sistema",

			"wg.nav.collapse":  "Contraer la navegación",
			"wg.nav.expand":    "Expandir la navegación",
			"wg.nav.primary":   "Principal",
			"wg.nav.menu":      "Menú",
			"wg.nav.side":      "Navegación lateral",
			"wg.nav.bottom":    "Navegación inferior",
			"wg.newtab":        "(se abre en una pestaña nueva)",
			"wg.nextslide":     "Diapositiva siguiente",
			"wg.prevslide":     "Diapositiva anterior",
			"wg.pause":         "Pausar",
			"wg.play":          "Reproducir",
			"wg.range.between": "Del {start} al {end}",
			"wg.range.clear":   "Borrar",
			"wg.range.end":     "fin del rango",
			"wg.range.from":    "Desde el {start}; elige el último día",
			"wg.range.in":      "dentro del rango",
			"wg.range.none":    "Elige el primer día",
			"wg.range.start":   "inicio del rango",
			"wg.skip":          "Saltar al contenido",
			"wg.slide":         "diapositiva",
			"wg.slideof":       "{n} de {total}",
			"wg.slides":        "Elegir una diapositiva",
			"wg.titleblock":    "Bloque de título",
		}
	case "ar":
		return map[string]string{
			"wg.announcement":    "إعلان",
			"wg.banner.reopen":   "إعادة فتح الإعلان",
			"wg.carousel":        "عرض شرائح",
			"wg.code":            "الشيفرة",
			"wg.code.marked":     "سطر مميّز",
			"wg.copy":            "نسخ",
			"wg.copied":          "تم النسخ",
			"wg.copied.note":     "تم النسخ إلى الحافظة.",
			"wg.copyfail":        "منع المتصفح النسخ. حدد النص وانسخه بنفسك.",
			"wg.drop.prompt":     "أفلت الملفات هنا أو اضغط لاختيارها",
			"wg.drop.prompt-one": "أفلت ملفًا هنا أو اضغط لاختياره",
			"wg.drop.none":       "لم يتم اختيار أي ملف",
			"wg.drop.many":       "تم اختيار {n} ملفات",
			"wg.drop.release":    "أفلت لإضافة الملفات",
			"wg.drop.position":   "الملف {n}",
			"wg.dt.all":          "الكل",
			"wg.dt.everyrow":     "كل الصفوف",
			"wg.dt.perpage":      "عدد الصفوف في الصفحة",
			"wg.dt.shown":        "عرض {shown} من {total} صفًا.",
			"wg.dt.chosen":       "تم اختيار {n}.",
			"wg.dt.sub":          "الصفوف ضمن {row} ({n})",
			"wg.dt.in":           "ضمن {row}",
			"wg.home":            "الرئيسية",
			"wg.mode.label":      "وضع الألوان",
			"wg.mode.light":      "فاتح",
			"wg.mode.dark":       "داكن",
			"wg.mode.contrast":   "تباين عالٍ",
			"wg.mode.system":     "إعداد النظام",
			"wg.mode.switch":     "التبديل إلى السمة: {mode}",

			"wg.mode.light.inline":    "فاتح",
			"wg.mode.dark.inline":     "داكن",
			"wg.mode.contrast.inline": "تباين عالٍ",
			"wg.mode.system.inline":   "إعداد النظام",

			"wg.nav.collapse":  "طي التنقل",
			"wg.nav.expand":    "توسيع التنقل",
			"wg.nav.primary":   "الرئيسي",
			"wg.nav.menu":      "القائمة",
			"wg.nav.side":      "التنقل الجانبي",
			"wg.nav.bottom":    "التنقل السفلي",
			"wg.newtab":        "(يفتح في علامة تبويب جديدة)",
			"wg.nextslide":     "الشريحة التالية",
			"wg.prevslide":     "الشريحة السابقة",
			"wg.pause":         "إيقاف مؤقت",
			"wg.play":          "تشغيل",
			"wg.range.between": "من {start} إلى {end}",
			"wg.range.clear":   "مسح",
			"wg.range.end":     "نهاية النطاق",
			"wg.range.from":    "من {start}؛ اختر اليوم الأخير",
			"wg.range.in":      "داخل النطاق",
			"wg.range.none":    "اختر اليوم الأول",
			"wg.range.start":   "بداية النطاق",
			"wg.skip":          "انتقل إلى المحتوى",
			"wg.slide":         "شريحة",
			"wg.slideof":       "{n} من {total}",
			"wg.slides":        "اختيار شريحة",
			"wg.titleblock":    "كتلة العنوان",
		}
	}
	return siteEN()
}

// siteEN is the English strings of the layout, site and data widgets.
func siteEN() map[string]string {
	return map[string]string{
		"wg.announcement":    "Announcement",
		"wg.banner.reopen":   "Reopen announcement",
		"wg.carousel":        "carousel",
		"wg.code":            "Code",
		"wg.code.marked":     "Marked line",
		"wg.copy":            "Copy",
		"wg.copied":          "Copied",
		"wg.copied.note":     "Copied to the clipboard.",
		"wg.copyfail":        "The browser blocked the copy. Select the text and copy it yourself.",
		"wg.drop.prompt":     "Drop files here, or press to choose them",
		"wg.drop.prompt-one": "Drop a file here, or press to choose it",
		"wg.drop.none":       "No file chosen",
		"wg.drop.many":       "{n} files chosen",
		"wg.drop.release":    "Release to add the files",
		"wg.drop.position":   "File {n}",
		"wg.dt.all":          "All",
		"wg.dt.everyrow":     "Every row",
		"wg.dt.perpage":      "Rows per page",
		"wg.dt.shown":        "Showing {shown} of {total} rows.",
		"wg.dt.chosen":       "{n} chosen.",
		"wg.dt.sub":          "Rows in {row} ({n})",
		"wg.dt.in":           "in {row}",
		"wg.home":            "Home",
		"wg.mode.label":      "Colour mode",
		"wg.mode.light":      "Light",
		"wg.mode.dark":       "Dark",
		"wg.mode.contrast":   "Contrast",
		"wg.mode.system":     "System",
		"wg.mode.switch":     "Switch to the {mode} theme",

		"wg.mode.light.inline":    "light",
		"wg.mode.dark.inline":     "dark",
		"wg.mode.contrast.inline": "contrast",
		"wg.mode.system.inline":   "system",

		"wg.nav.collapse":  "Collapse the navigation",
		"wg.nav.expand":    "Expand the navigation",
		"wg.nav.primary":   "Primary",
		"wg.nav.menu":      "Menu",
		"wg.nav.side":      "Side navigation",
		"wg.nav.bottom":    "Bottom navigation",
		"wg.newtab":        "(opens in a new tab)",
		"wg.nextslide":     "Next slide",
		"wg.prevslide":     "Previous slide",
		"wg.pause":         "Pause",
		"wg.play":          "Play",
		"wg.range.between": "From {start} to {end}",
		"wg.range.clear":   "Clear",
		"wg.range.end":     "end of the range",
		"wg.range.from":    "From {start}; choose the last day",
		"wg.range.in":      "in the range",
		"wg.range.none":    "Choose the first day",
		"wg.range.start":   "start of the range",
		"wg.skip":          "Skip to content",
		"wg.slide":         "slide",
		"wg.slideof":       "{n} of {total}",
		"wg.slides":        "Choose a slide",
		"wg.titleblock":    "Title block",
	}
}
