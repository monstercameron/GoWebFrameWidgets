package ui

import (
	"context"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// newsItems are the releases in the ledger, newest first. Each has a "news."
// date, title and body message in newsCatalog.
var newsItems = []string{"0.21.0", "0.20.1", "0.20.0", "0.19.0", "0.18.0", "0.17.0", "0.16.0", "0.15.3", "0.15.2", "0.15.1", "0.15.0", "0.14.0", "0.13.0", "0.12.0", "0.11.0", "0.10.0", "0.9.0", "0.8.0"}

// newsDrawer is the News button and the release ledger it opens.
func newsDrawer(ctx context.Context) h.Node {
	releases := make([]widgets.Moment, len(newsItems))
	for i, v := range newsItems {
		releases[i] = widgets.Moment{
			Time:  kit.Fn(func(t *rx.Track) string { return "v" + v + " · " + kit.Msg("news."+v+".date").Getter(ctx)(t) }),
			Title: kit.Msg("news." + v + ".title"),
			Text:  kit.Msg("news." + v + ".body"),
		}
	}
	return widgets.Drawer(ctx, widgets.DrawerOpts{SurfaceOpts: widgets.SurfaceOpts{
		Common:         kit.Common{ID: "news", Size: kit.SizeSm, Attrs: []h.Item{h.Span(newsBadge.Sheet(), h.T(strconv.Itoa(len(newsItems))))}},
		TriggerLabel:   kit.Msg("bar.news"),
		TriggerVariant: kit.Secondary,
		Title:          kit.Msg("bar.news"),
		Dismissible:    true,
		CloseOnOutside: true,
		Body: func(ctx context.Context) h.Node {
			return widgets.Timeline(ctx, widgets.TimelineOpts{Common: kit.Common{ID: "news-timeline"}, Label: kit.Msg("bar.releases"), Items: releases})
		},
	}})
}

// newsCatalog holds the release ledger's strings.
func newsCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{
			"news.0.21.0.date": "22 dic 2026", "news.0.21.0.title": "Sitio para letras grandes y dedos",
			"news.0.21.0.body": "Con letras al doble de tamaño ninguna palabra se parte y nada sale de la ventana. Los botones pequeños se pulsan bien con el dedo, los avisos esperan mientras se usan y las tablas de periodos se imprimen enteras. El calendario puede ocupar todo el ancho.",
			"news.0.20.1.date": "22 dic 2026", "news.0.20.1.title": "Correcciones para servidores y medidores",
			"news.0.20.1.body": "Los campos con búsqueda, las listas y los diálogos se dibujan sin conflictos en el servidor mientras llegan datos. Un medidor sin rangos ya no muestra el nombre de un rango.",
			"news.0.20.0.date": "22 dic 2026", "news.0.20.0.title": "Gráficos que se mueven con sus datos",
			"news.0.20.0.body": "Las líneas y las barras pasan a su nueva forma cuando cambian los datos. Se pueden señalar puntos, sombrear un lado de un umbral y rellenar una sola línea. La barra inferior ajusta sus columnas a los textos.",
			"news.0.19.0.date": "22 dic 2026", "news.0.19.0.title": "Formularios que se adaptan y campos que conservan el foco",
			"news.0.19.0.body": "Un formulario admite más botones, una fila de botones fija y sus campos sin formulario. Los campos con búsqueda conservan el foco mientras se escribe, y el diálogo que se abre último queda encima.",
			"news.0.18.0.date": "22 dic 2026", "news.0.18.0.title": "Conversaciones, registros anidados y fotos del dispositivo",
			"news.0.18.0.body": "Una conversación puede ocupar toda la página, las tablas muestran filas dentro de filas y las imágenes pueden venir del propio dispositivo. ChangeReview aprueba cambios propuestos y NodeEditor dibuja las conexiones.",
			"news.0.17.0.date": "22 dic 2026", "news.0.17.0.title": "Listas, paneles y filtros en el teléfono",
			"news.0.17.0.body": "Hay una barra para las filas elegidas, paneles que siguen el orden de lectura, tableros de una columna por vez y filtros plegados. Las listas se ordenan sin arrastrar.",
			"news.0.16.0.date": "21 dic 2026", "news.0.16.0.title": "Glifos, imágenes, vídeo e idioma",
			"news.0.16.0.body": "Hay 47 glifos animados, imágenes para cada tema, vídeo, un visor a pantalla completa y un selector de idioma. Las animaciones pueden esperar a que el contenido aparezca.",
			"news.0.15.3.date": "20 dic 2026", "news.0.15.3.title": "Valoraciones con decimales",
			"news.0.15.3.body": "Las flechas respetan la dirección de lectura. Los símbolos se actualizan al cambiar o borrar la valoración.",
			"news.0.15.2.date": "20 dic 2026", "news.0.15.2.title": "Identificadores y nombres accesibles",
			"news.0.15.2.body": "Money, Rating, RangeSlider y PinInput ahora respetan el identificador y el nombre accesible que elijas. Los identificadores de los campos y las estrellas no cambian.",
			"news.0.15.1.date": "20 dic 2026", "news.0.15.1.title": "Una guía para empezar",
			"news.0.15.1.body": "El nuevo README muestra cómo actualizar un saldo con Money y Button. La guía de componentes incluye ejemplos de formularios, tablas y gráficos.",
			"news.0.15.0.date": "20 dic 2026", "news.0.15.0.title": "Formularios tipados y animaciones al interactuar",
			"news.0.15.0.body": "Form entrega un registro tipado. Los controles y gráficos responden a los cambios de selección. Disclosure anima la apertura y el cierre. Money muestra importes en tiempo real con ValueFn. Esta versión requiere GoWebFrameWerks v1.11.0 o posterior.",
			"news.0.14.0.date": "20 dic 2026", "news.0.14.0.title": "Listas virtuales y acceso a los archivos seleccionados",
			"news.0.14.0.body": "VirtualList muestra solo las filas cercanas a la vista. FileField y FileDrop entregan los archivos seleccionados mediante OnFiles. Select permite borrar la selección y NumberField conserva el texto al editar. Esta versión requiere GoWebFrameWerks v1.7.0 y valida los nombres de las propiedades CSS.",
			"news.0.13.0.date": "20 dic 2026", "news.0.13.0.title": "Búsqueda en las páginas de componentes y opciones para aplicaciones reales",
			"news.0.13.0.body": "Las páginas de Controles, Widgets y Gráficos se pueden buscar y filtrar, y llegan las opciones que necesitaba la demo de un restaurante: Button Leading, Select OptionsFn, Card HeaderActions, Toaster Manager, elementos de menú de opción única, DensityTouch, y Note y Attrs en StatItem. Los diálogos construyen su contenido al abrirse, y las cuadrículas de estadísticas usan dos columnas en el teléfono y las cifras largas se ajustan.",
			"news.0.12.0.date": "19 dic 2026", "news.0.12.0.title": "El sitio de GoWebFrameWerks, hecho con esta biblioteca",
			"news.0.12.0.body": "Botones planos, tablas con reglas, una tira de indicadores, listas numeradas y catálogos solo en inglés para aplicaciones de un idioma.",
			"news.0.11.0.date": "19 dic 2026", "news.0.11.0.title": "Widgets, gráficos y una sola API",
			"news.0.11.0.body": "27 controles, 55 widgets y 11 gráficos con las mismas reglas de API. Cada componente se prueba en vivo en su banco de trabajo, y una aplicación solo paga los estilos de lo que muestra.",
			"news.0.10.0.date": "19 dic 2026", "news.0.10.0.title": "Kit de controles, tokens y configurador",
			"news.0.10.0.body": "Botones, casillas, botones de opción, interruptores, listas y campos de texto, cada uno con tamaño, estado activado, texto de accesibilidad y traducciones, además de un modo de color por control.",
			"news.0.9.0.date":  "19 dic 2026", "news.0.9.0.title": "Acordeón, progreso y avisos",
			"news.0.9.0.body": "El acordeón se anima con anim.Collapse. El progreso y los avisos anuncian los cambios con cortesía.",
			"news.0.8.0.date": "19 dic 2026", "news.0.8.0.title": "Primeros widgets",
			"news.0.8.0.body": "Diálogo, panel lateral, menú e información emergente, tomados de la demostración de GoWebFrameWerks.",
		}
	case "ar":
		return map[string]string{
			"news.0.21.0.date": "22 ديسمبر 2026", "news.0.21.0.title": "مساحة للأحرف الكبيرة وللأصابع",
			"news.0.21.0.body": "عند مضاعفة حجم الأحرف لا تنقسم أي كلمة ولا يخرج شيء من النافذة. ويسهل لمس الأزرار الصغيرة، وتنتظر الإشعارات أثناء استخدامها، وتُطبع جداول الفترات كاملة. ويمكن للتقويم أن يملأ العرض كله.",
			"news.0.20.1.date": "22 ديسمبر 2026", "news.0.20.1.title": "إصلاحات للخوادم والمقاييس",
			"news.0.20.1.body": "تُرسم حقول البحث والقوائم ومربعات الحوار على الخادم دون تعارض أثناء وصول البيانات. ولم يعد المقياس الذي لا نطاقات له يعرض اسم نطاق.",
			"news.0.20.0.date": "22 ديسمبر 2026", "news.0.20.0.title": "رسوم بيانية تتحرك مع بياناتها",
			"news.0.20.0.body": "تنتقل الخطوط والأعمدة إلى شكلها الجديد عند تغيّر البيانات. ويمكن تمييز نقاط بعينها وتظليل أحد جانبي حدّ معيّن وتعبئة خط واحد. وتتبع أعمدة الشريط السفلي عرض نصوصها.",
			"news.0.19.0.date": "22 ديسمبر 2026", "news.0.19.0.title": "نماذج أكثر مرونة وحقول تحتفظ بالتركيز",
			"news.0.19.0.body": "يقبل النموذج أزرارًا إضافية وصفّ أزرار ثابتًا، ويمكن عرض حقوله دون نموذج. تحتفظ حقول البحث بالتركيز أثناء الكتابة، ويظهر مربع الحوار الذي يُفتح أخيرًا فوق غيره.",
			"news.0.18.0.date": "22 ديسمبر 2026", "news.0.18.0.title": "المحادثات والسجلات المتداخلة وصور الجهاز",
			"news.0.18.0.body": "يمكن أن تملأ المحادثة الصفحة كلها، وتعرض الجداول صفوفًا داخل الصفوف، ويمكن عرض صور من الجهاز نفسه. يتيح ChangeReview الموافقة على التغييرات المقترحة، ويرسم NodeEditor الوصلات.",
			"news.0.17.0.date": "22 ديسمبر 2026", "news.0.17.0.title": "قوائم ولوحات ومرشّحات للهاتف",
			"news.0.17.0.body": "شريط للصفوف المحددة ولوحات تتبع ترتيب القراءة وعمود واحد في كل مرة ومرشّحات مطوية. ويمكن ترتيب القوائم دون سحب.",
			"news.0.16.0.date": "21 ديسمبر 2026", "news.0.16.0.title": "رموز وصور وفيديو ولغات",
			"news.0.16.0.body": "يتوفر 47 رمزًا متحركًا وصور لكل سمة وفيديو وعارض بملء الشاشة ومبدّل للغة. ويمكن للحركة أن تنتظر ظهور المحتوى.",
			"news.0.15.3.date": "20 ديسمبر 2026", "news.0.15.3.title": "التقييم بالكسور",
			"news.0.15.3.body": "تتبع مفاتيح الأسهم اتجاه القراءة وتتحدّث الرموز عند تغيير التقييم أو مسحه.",
			"news.0.15.2.date": "20 ديسمبر 2026", "news.0.15.2.title": "معرّفات العناصر وأسماؤها لقارئات الشاشة",
			"news.0.15.2.body": "تستخدم عناصر Money وRating وRangeSlider وPinInput الآن المعرّف والاسم اللذين تحددهما. تبقى معرّفات الحقول والنجوم كما هي.",
			"news.0.15.1.date": "20 ديسمبر 2026", "news.0.15.1.title": "دليل البدء",
			"news.0.15.1.body": "يوضح ملف README كيفية تحديث الرصيد باستخدام Money وButton. يتضمن دليل المكونات أمثلة على النماذج والجداول والرسوم البيانية.",
			"news.0.15.0.date": "20 ديسمبر 2026", "news.0.15.0.title": "نماذج ذات أنواع محددة وحركات تفاعلية",
			"news.0.15.0.body": "يمرر Form سجلًا محدد النوع. تستجيب عناصر التحكم والرسوم البيانية لتغيّر التحديد. يفتح Disclosure ويغلق بحركة سلسة، ويعرض Money المبالغ المتغيرة عبر ValueFn. يتطلب هذا الإصدار GoWebFrameWerks v1.11.0 أو أحدث.",
			"news.0.14.0.date": "20 ديسمبر 2026", "news.0.14.0.title": "قوائم افتراضية وإمكانية الوصول إلى الملفات المختارة",
			"news.0.14.0.body": "يعرض VirtualList الصفوف القريبة من الجزء المرئي فقط. يتيح FileField وFileDrop الوصول إلى الملفات المختارة عبر OnFiles. يمكن مسح الاختيار في Select ويحتفظ NumberField بالنص أثناء التحرير. يتطلب هذا الإصدار GoWebFrameWerks v1.7.0 ويتحقق من أسماء خصائص CSS.",
			"news.0.13.0.date": "20 ديسمبر 2026", "news.0.13.0.title": "بحث في صفحات المكونات وخيارات للتطبيقات الفعلية",
			"news.0.13.0.body": "يمكن البحث في صفحات عناصر التحكم والأدوات والمخططات وتصفيتها، ووصلت الخيارات التي احتاجها عرض مطعم تجريبي: Button Leading وSelect OptionsFn وCard HeaderActions وToaster Manager وعناصر القائمة ذات الاختيار الواحد وDensityTouch وNote وAttrs في StatItem. تُبنى محتويات الحوارات عند فتحها، وتستخدم شبكات الإحصاءات عمودين على الهاتف، وتلتف الأرقام الطويلة.",
			"news.0.12.0.date": "19 ديسمبر 2026", "news.0.12.0.title": "موقع GoWebFrameWerks مبني بهذه المكتبة",
			"news.0.12.0.body": "أزرار مسطحة وجداول مسطّرة وشريط مؤشرات وقوائم مرقّمة وفهارس بالإنجليزية فقط للتطبيقات أحادية اللغة.",
			"news.0.11.0.date": "19 ديسمبر 2026", "news.0.11.0.title": "أدوات ومخططات وواجهة برمجية موحدة",
			"news.0.11.0.body": "27 عنصر تحكم و55 أداة و11 مخططًا تتبع قواعد الواجهة البرمجية نفسها. يُجرَّب كل مكوّن مباشرة في منضدة عمله، ولا يدفع التطبيق إلا أنماط ما يعرضه.",
			"news.0.10.0.date": "19 ديسمبر 2026", "news.0.10.0.title": "مجموعة عناصر التحكم والرموز وأداة الضبط",
			"news.0.10.0.body": "أزرار ومربعات اختيار وأزرار انتقاء ومفاتيح تبديل وقوائم وحقول نصية، لكل منها حجم وحالة تفعيل ونص لإمكانية الوصول وترجمات، إضافة إلى نمط ألوان لكل عنصر.",
			"news.0.9.0.date":  "19 ديسمبر 2026", "news.0.9.0.title": "الأقسام القابلة للطي والتقدم والإشعارات",
			"news.0.9.0.body": "تتحرك الأقسام باستخدام anim.Collapse. ويُعلن التقدم والإشعارات التغييرات بلطف.",
			"news.0.8.0.date": "19 ديسمبر 2026", "news.0.8.0.title": "أولى الأدوات",
			"news.0.8.0.body": "مربع الحوار واللوحة الجانبية والقائمة والتلميح، مأخوذة من معرض GoWebFrameWerks.",
		}
	}
	return map[string]string{
		"news.0.21.0.date": "22 Dec 2026", "news.0.21.0.title": "Room for large letters and fingers",
		"news.0.21.0.body": "With letters twice the size no word breaks and nothing leaves the window. Small buttons are easy to press with a finger, toasts wait while they are in use, and tables of periods print whole. A calendar can fill the width of its place.",
		"news.0.20.1.date": "22 Dec 2026", "news.0.20.1.title": "Fixes for servers and meters",
		"news.0.20.1.body": "Search fields, lists and dialogs draw safely on a server while data arrives. A meter without ranges no longer names one.",
		"news.0.20.0.date": "22 Dec 2026", "news.0.20.0.title": "Charts that move with their data",
		"news.0.20.0.body": "Lines and bars move to their new shape when the data changes. Points can be marked, one side of a threshold shaded and a single line filled. The bottom bar fits its columns to their labels.",
		"news.0.19.0.date": "22 Dec 2026", "news.0.19.0.title": "Forms that adapt and fields that keep the focus",
		"news.0.19.0.body": "A form takes more buttons, a sticky row of buttons, and its fields without a form. Search fields keep the focus while you type, and the dialog that opens last is on top.",
		"news.0.18.0.date": "22 Dec 2026", "news.0.18.0.title": "Conversations, nested records and pictures from the device",
		"news.0.18.0.body": "A conversation can fill the page, tables show rows within rows, and pictures can come from the person's own device. ChangeReview approves proposed changes, and NodeEditor draws its connections.",
		"news.0.17.0.date": "22 Dec 2026", "news.0.17.0.title": "Lists, dashboards and filters on a phone",
		"news.0.17.0.body": "Adds a bar for selected rows, dashboards that follow the reading order, boards that show one lane at a time and folded filters. Lists can be reordered without dragging.",
		"news.0.16.0.date": "21 Dec 2026", "news.0.16.0.title": "Glyphs, pictures, video and languages",
		"news.0.16.0.body": "Adds 47 animated glyphs, pictures for each theme, video, a full-screen viewer and a language switch. Motion can wait until content scrolls into view.",
		"news.0.15.3.date": "20 Dec 2026", "news.0.15.3.title": "Fractional ratings",
		"news.0.15.3.body": "Arrow keys follow the reading direction. Symbols update when you change or clear a rating.",
		"news.0.15.2.date": "20 Dec 2026", "news.0.15.2.title": "Control IDs and accessible names",
		"news.0.15.2.body": "Money, Rating, RangeSlider and PinInput now use the ID and accessible name you supply. Individual inputs and stars keep their existing IDs.",
		"news.0.15.1.date": "20 Dec 2026", "news.0.15.1.title": "A new getting started guide",
		"news.0.15.1.body": "The README shows how to update a balance with Money and Button. The component guide includes examples for forms, tables and charts.",
		"news.0.15.0.date": "20 Dec 2026", "news.0.15.0.title": "Typed forms and interaction animations",
		"news.0.15.0.body": "Form submits a typed record. Controls and charts respond to selection changes. Disclosure animates opening and closing. Money displays live amounts through ValueFn. This release requires GoWebFrameWerks v1.11.0 or newer.",
		"news.0.14.0.date": "20 Dec 2026", "news.0.14.0.title": "Virtual lists and access to selected files",
		"news.0.14.0.body": "VirtualList renders only rows near the viewport. FileField and FileDrop pass selected files to OnFiles. Select can clear a selection and NumberField preserves text while you edit. This release requires GoWebFrameWerks v1.7.0 and validates CSS property names.",
		"news.0.13.0.date": "20 Dec 2026", "news.0.13.0.title": "Search on the component pages, and options for real apps",
		"news.0.13.0.body": "The Controls, Widgets and Charts pages can be searched and filtered, and the options a restaurant demo needed are here: Button Leading, Select OptionsFn, Card HeaderActions, Toaster Manager, exclusive Menu radio items, DensityTouch, and StatItem Note and Attrs. Dialogs build their contents when they open, and stat grids use two columns on phones with long figures wrapping.",
		"news.0.12.0.date": "19 Dec 2026", "news.0.12.0.title": "The GoWebFrameWerks site, built with this library",
		"news.0.12.0.body": "Flat buttons, ruled tables, an instrument strip, numbered index lists, and English-only catalogues for one-language apps.",
		"news.0.11.0.date": "19 Dec 2026", "news.0.11.0.title": "Widgets, charts and one API",
		"news.0.11.0.body": "27 controls, 55 widgets and 11 charts under the same API rules. Every component can be tried live on its workbench, and an application pays only for the styles of what it renders.",
		"news.0.10.0.date": "19 Dec 2026", "news.0.10.0.title": "Controls kit, tokens and a configurator",
		"news.0.10.0.body": "Buttons, checkboxes, radios, switches, selects and text fields, each with size, enable state, accessibility text and translations, plus a per-control colour mode.",
		"news.0.9.0.date":  "19 Dec 2026", "news.0.9.0.title": "Accordion, progress and toast",
		"news.0.9.0.body": "The accordion animates with anim.Collapse. Progress and toast announce changes politely.",
		"news.0.8.0.date": "19 Dec 2026", "news.0.8.0.title": "First widgets",
		"news.0.8.0.body": "Dialog, drawer, menu and tooltip, lifted from the GoWebFrameWerks showcase.",
	}
}
