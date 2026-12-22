package pages

// The Design tokens page's strings. A section's note is its key + ".note".

var tokensEN = map[string]string{
	"tok.title": "Design tokens",
	"tok.lead":  "Every colour, font, space, radius, shadow and motion value the widgets are built from. Click a token to copy its CSS variable; click a light, dark or contrast value to copy the raw colour.",

	"tok.value.light": "light {value}", "tok.value.dark": "dark {value}", "tok.value.contrast": "contrast {value}",
	"tok.copy.what": "Copy {text}", "tok.copied": "Copied {text}", "tok.copy.blocked": "Copy blocked by the browser: {text}",
	"tok.copy.var": "copy var", "tok.copy.value": "value", "tok.play": "Play", "tok.replay": "Replay",
	"tok.sample": "Sphinx of black quartz, judge my vow 0123456789", "tok.sample.short": "Sphinx of black quartz", "tok.sample.weight": "Gauge and dial",

	"tok.surfaces": "Surfaces", "tok.surfaces.note": "Backgrounds, panels and rules.",
	"tok.ink": "Ink", "tok.ink.note": "Text colours, strongest to quietest.",
	"tok.accents": "Accents", "tok.accents.note": "Signal and accent roles, blued steel and status hues. In light mode yellow is a fill, not text: put --fw-yellow-ink on it.",
	"tok.tints": "Tints", "tok.tints.note": "Translucent fills for badges and hover states.",
	"tok.topbar": "Top bar", "tok.topbar.note": "The fixed instrument strip across the top; it keeps its own ink in every mode.",

	"tok.type": "Type scale", "tok.type.note": "Font sizes from caption to display. Pair with the weights and line heights below.",
	"tok.weight": "Weight and leading", "tok.weight.note": "Four weights and two line heights.",
	"tok.sizing": "Control sizing", "tok.sizing.note": "Padding, icon button, checkbox and switch dimensions at small, medium and large.",
	"tok.state": "Borders, focus and state", "tok.state.note": "Rule widths, the focus ring, the disabled opacity and hover filters.",
	"tok.lines": "Border styles", "tok.lines.note": "Complete borders, ready to drop into a border declaration: width, style and colour in one token.",
	"tok.pad": "Padding", "tok.pad.note": "Control padding for small, medium and large, and inset padding for panels.",
	"tok.durations": "Durations", "tok.durations.note": "How long a change takes, from instant to the spinner loop. Play moves a dot using each duration.",
	"tok.easing": "Easing", "tok.easing.note": "The curves. Out settles softly, spring overshoots slightly, in-out is symmetric. Play moves a dot along each curve.",
	"tok.transitions": "Transitions", "tok.transitions.note": "Ready-made transition lists: the control uses transition-control, inputs use transition-focus, the switch uses transition-slide.",
	"tok.animations": "Animations", "tok.animations.note": "Entrance and loop animations as one-token shorthands. Replay runs them again. Reduced motion turns the entrances off.",
	"tok.motion": "Motion distances and scales", "tok.motion.note": "How far things move and how much they grow or shrink, plus the stagger delays.", "tok.glyph": "Glyph strokes, sizes and speeds", "tok.glyph.note": "Stroke weights and the inline size of the glyphs, and the speed factors of their animations.",
	"tok.layers": "Layers", "tok.layers.note": "Stacking order for the sticky bar, overlays and toasts.",
	"tok.layout": "Layout and component sizes", "tok.layout.note": "Page and column widths, component sizes, breakpoints and ratios.",
	"tok.fonts": "Typography", "tok.fonts.note": "Font stacks. The display face sets headings; the body face sets everything else.",
	"tok.spacing": "Spacing", "tok.spacing.note": "One scale for padding, margin and gap. Copy a ready-made declaration.",
	"tok.radius": "Radius", "tok.radius.note": "Corners stay tight; the whole set sits between 3 and 4 pixels, plus a full pill.",
	"tok.shadow": "Shadow", "tok.shadow.note": "Four elevations plus an accent glow. Small rests, medium raises, inset presses and float lifts overlays. The contrast mode swaps them for hard outlines.",

	"tok.shadow.sm": "resting buttons and controls", "tok.shadow.md": "raised or hovered", "tok.shadow.inset": "pressed",
	"tok.shadow.float": "floating layers: dialogs, menus, toasts", "tok.shadow.glow": "soft accent halo",
	"tok.shadow.current": "current page indicator",
}

var tokensES = map[string]string{
	"tok.title": "Tokens de diseño",
	"tok.lead":  "Todos los valores de color, tipografía, espacio, radio, sombra y movimiento con los que se construyen los widgets. Pulsa un token para copiar su variable CSS; pulsa un valor claro, oscuro o de contraste para copiar el color.",

	"tok.value.light": "claro {value}", "tok.value.dark": "oscuro {value}", "tok.value.contrast": "contraste {value}",
	"tok.copy.what": "Copiar {text}", "tok.copied": "Copiado: {text}", "tok.copy.blocked": "El navegador ha bloqueado la copia: {text}",
	"tok.copy.var": "copiar var", "tok.copy.value": "valor", "tok.play": "Reproducir", "tok.replay": "Repetir",
	"tok.sample": "El veloz murciélago hindú comía feliz cardillo y kiwi 0123456789", "tok.sample.short": "El veloz murciélago hindú", "tok.sample.weight": "Calibre y dial",

	"tok.surfaces": "Superficies", "tok.surfaces.note": "Fondos, paneles y filetes.",
	"tok.ink": "Tinta", "tok.ink.note": "Colores de texto, del más intenso al más tenue.",
	"tok.accents": "Acentos", "tok.accents.note": "Roles de señal y de acento, acero pavonado y colores de estado. En modo claro el amarillo es un relleno, no texto: pon --fw-yellow-ink sobre él.",
	"tok.tints": "Veladuras", "tok.tints.note": "Rellenos translúcidos para insignias y estados al pasar el puntero.",
	"tok.topbar": "Barra superior", "tok.topbar.note": "La franja fija de la parte superior; conserva su propia tinta en todos los modos.",

	"tok.type": "Escala tipográfica", "tok.type.note": "Tamaños de letra, desde el pie hasta el titular. Combínalos con los pesos e interlineados de abajo.",
	"tok.weight": "Peso e interlineado", "tok.weight.note": "Cuatro pesos y dos interlineados.",
	"tok.sizing": "Tamaños de control", "tok.sizing.note": "Relleno y medidas de botón de icono, casilla e interruptor en pequeño, mediano y grande.",
	"tok.state": "Bordes, foco y estado", "tok.state.note": "Grosores de filete, el anillo de foco, la opacidad de desactivado y los filtros al pasar el puntero.",
	"tok.lines": "Estilos de borde", "tok.lines.note": "Bordes completos para usar en una declaración border: grosor, estilo y color en un solo token.",
	"tok.pad": "Relleno", "tok.pad.note": "Relleno de controles en pequeño, mediano y grande, y relleno interior de paneles.",
	"tok.durations": "Duraciones", "tok.durations.note": "Cuánto tarda un cambio, desde instantáneo hasta el ciclo del indicador de carga. Reproducir mueve un punto con cada duración.",
	"tok.easing": "Aceleración", "tok.easing.note": "Las curvas. «out» frena con suavidad, «spring» se pasa un poco, «in-out» es simétrica. Reproducir mueve un punto por cada curva.",
	"tok.transitions": "Transiciones", "tok.transitions.note": "Listas de transición ya preparadas: el control usa transition-control, los campos transition-focus y el interruptor transition-slide.",
	"tok.animations": "Animaciones", "tok.animations.note": "Animaciones de entrada y en bucle en un solo token. Repetir las vuelve a ejecutar. El movimiento reducido desactiva las entradas.",
	"tok.motion": "Distancias y escalas de movimiento", "tok.motion.note": "Cuánto se mueven las cosas y cuánto crecen o encogen, además de los retardos escalonados.", "tok.glyph": "Trazos, tamaños y velocidades de los glifos", "tok.glyph.note": "Grosores de trazo y tamaño en línea de los glifos, y los factores de velocidad de sus animaciones.",
	"tok.layers": "Capas", "tok.layers.note": "Orden de apilamiento de la barra fija, las capas flotantes y los avisos.",
	"tok.layout": "Disposición y tamaños de componentes", "tok.layout.note": "Anchos de página y columna, tamaños de componentes, puntos de corte y proporciones.",
	"tok.fonts": "Tipografía", "tok.fonts.note": "Familias tipográficas. La de titulares compone los encabezados; la de texto, todo lo demás.",
	"tok.spacing": "Espaciado", "tok.spacing.note": "Una sola escala para padding, margin y gap. Copia una declaración lista para usar.",
	"tok.radius": "Radio", "tok.radius.note": "Las esquinas son discretas; todo el conjunto está entre 3 y 4 píxeles, más la píldora completa.",
	"tok.shadow": "Sombra", "tok.shadow.note": "Cuatro elevaciones y un halo de acento. La pequeña es el reposo, la mediana eleva, la interior presiona y la flotante levanta las capas. El modo de contraste las cambia por contornos marcados.",

	"tok.shadow.sm": "botones y controles en reposo", "tok.shadow.md": "elevado o con el puntero encima", "tok.shadow.inset": "pulsado",
	"tok.shadow.float": "capas flotantes: diálogos, menús, avisos", "tok.shadow.glow": "halo de acento suave",
	"tok.shadow.current": "indicador de página actual",
}

var tokensAR = map[string]string{
	"tok.title": "رموز التصميم",
	"tok.lead":  "كل قيم الألوان والخطوط والمسافات ونصف قطر الزوايا والظلال والحركة التي تُبنى منها الأدوات. انقر رمزًا لنسخ متغير CSS الخاص به، أو انقر قيمة فاتحة أو داكنة أو عالية التباين لنسخ اللون نفسه.",

	"tok.value.light": "فاتح {value}", "tok.value.dark": "داكن {value}", "tok.value.contrast": "تباين {value}",
	"tok.copy.what": "نسخ {text}", "tok.copied": "نُسخ {text}", "tok.copy.blocked": "منع المتصفح النسخ: {text}",
	"tok.copy.var": "نسخ var", "tok.copy.value": "القيمة", "tok.play": "تشغيل", "tok.replay": "إعادة",
	"tok.sample": "صِف خَلقَ خَودٍ كَمِثلِ الشَمسِ إِذ بَزَغَت 0123456789", "tok.sample.short": "صِف خَلقَ خَودٍ", "tok.sample.weight": "المقياس والقرص",

	"tok.surfaces": "الأسطح", "tok.surfaces.note": "الخلفيات واللوحات والخطوط الفاصلة.",
	"tok.ink": "الحبر", "tok.ink.note": "ألوان النص، من الأقوى إلى الأخفت.",
	"tok.accents": "ألوان التمييز", "tok.accents.note": "أدوار الإشارة والتمييز، والفولاذ المزرق وألوان الحالة. الأصفر في الوضع الفاتح تعبئة لا نص: ضع عليه --fw-yellow-ink.",
	"tok.tints": "الأصباغ الشفافة", "tok.tints.note": "تعبئة شبه شفافة للشارات وحالات مرور المؤشر.",
	"tok.topbar": "الشريط العلوي", "tok.topbar.note": "الشريط الثابت في أعلى الصفحة؛ يحتفظ بحبره الخاص في كل الأنماط.",

	"tok.type": "مقياس الخطوط", "tok.type.note": "أحجام الخط من التعليقات إلى العناوين الكبيرة. تُستخدم مع الأوزان وارتفاعات السطر أدناه.",
	"tok.weight": "الوزن وارتفاع السطر", "tok.weight.note": "أربعة أوزان وارتفاعان للسطر.",
	"tok.sizing": "أحجام عناصر التحكم", "tok.sizing.note": "الحشو وأبعاد زر الأيقونة ومربع الاختيار ومفتاح التبديل بالأحجام الصغير والمتوسط والكبير.",
	"tok.state": "الحدود والتركيز والحالة", "tok.state.note": "سُمك الخطوط وحلقة التركيز وشفافية التعطيل ومرشحات مرور المؤشر.",
	"tok.lines": "أنماط الحدود", "tok.lines.note": "حدود كاملة جاهزة لتعريف border: السُمك والنمط واللون في رمز واحد.",
	"tok.pad": "الحشو", "tok.pad.note": "حشو عناصر التحكم بالأحجام الصغير والمتوسط والكبير، والحشو الداخلي للوحات.",
	"tok.durations": "المدد", "tok.durations.note": "المدة التي يستغرقها التغيير، من الفوري إلى دورة مؤشر التحميل. زر التشغيل يحرك نقطة بكل مدة.",
	"tok.easing": "منحنيات التسارع", "tok.easing.note": "المنحنيات: out يستقر برفق، وspring يتجاوز قليلًا، وin-out متماثل. زر التشغيل يحرك نقطة على كل منحنى.",
	"tok.transitions": "الانتقالات", "tok.transitions.note": "قوائم انتقال جاهزة: يستخدم عنصر التحكم transition-control، والحقول transition-focus، ومفتاح التبديل transition-slide.",
	"tok.animations": "الرسوم المتحركة", "tok.animations.note": "رسوم الدخول والتكرار في رمز واحد. زر الإعادة يشغلها من جديد. ويوقف تقليل الحركة رسوم الدخول.",
	"tok.motion": "مسافات الحركة ونسبها", "tok.motion.note": "مقدار تحرك العناصر وتكبيرها أو تصغيرها، إضافة إلى التأخيرات المتدرجة.", "tok.glyph": "خطوط الرموز وأحجامها وسرعاتها", "tok.glyph.note": "أوزان خطوط الرموز وحجمها داخل النص، ومعاملات سرعة حركاتها.",
	"tok.layers": "الطبقات", "tok.layers.note": "ترتيب تكديس الشريط الثابت والطبقات العائمة والإشعارات.",
	"tok.layout": "التخطيط وأحجام المكونات", "tok.layout.note": "عرض الصفحة والأعمدة، وأحجام المكونات، ونقاط التوقف، والنسب.",
	"tok.fonts": "الخطوط", "tok.fonts.note": "مجموعات الخطوط. خط العرض للعناوين، وخط المتن لكل ما عداها.",
	"tok.spacing": "المسافات", "tok.spacing.note": "مقياس واحد لكل من padding وmargin وgap. انسخ تعريفًا جاهزًا.",
	"tok.radius": "نصف قطر الزوايا", "tok.radius.note": "الزوايا محكمة؛ المجموعة كلها بين 3 و4 بكسلات، إضافة إلى الشكل البيضوي الكامل.",
	"tok.shadow": "الظل", "tok.shadow.note": "أربعة ارتفاعات وهالة تمييز. الصغير للسكون، والمتوسط للرفع، والداخلي للضغط، والعائم للطبقات. ويستبدلها نمط التباين بحدود واضحة.",

	"tok.shadow.sm": "الأزرار وعناصر التحكم الساكنة", "tok.shadow.md": "مرفوع أو تحت المؤشر", "tok.shadow.inset": "مضغوط",
	"tok.shadow.float": "الطبقات العائمة: مربعات الحوار والقوائم والإشعارات", "tok.shadow.glow": "هالة تمييز ناعمة",
	"tok.shadow.current": "مؤشر الصفحة الحالية",
}
