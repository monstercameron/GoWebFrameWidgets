package widgets

// RuleBuilderCatalog returns RuleBuilder strings for English, Spanish or Arabic.
// Merge this map into Catalog when integrating the widget's catalogue rows.
func RuleBuilderCatalog(locale string) map[string]string {
	if locale == "es" {
		return map[string]string{
			"wg.rule.trigger": "Desencadenador", "wg.rule.join": "Combinar condiciones", "wg.rule.all": "Todas", "wg.rule.any": "Cualquiera",
			"wg.rule.field": "Campo", "wg.rule.operator": "Operador", "wg.rule.value": "Valor", "wg.rule.action": "Acción", "wg.rule.actionvalue": "Detalle de la acción",
			"wg.rule.addcondition": "Añadir condición", "wg.rule.removecondition": "Quitar condición", "wg.rule.addaction": "Añadir acción", "wg.rule.removeaction": "Quitar acción",
			"wg.rule.moveup": "Mover acción arriba", "wg.rule.movedown": "Mover acción abajo", "wg.rule.test": "Probar regla", "wg.rule.apply": "Aplicar regla", "wg.rule.cancel": "Cancelar y restaurar",
			"wg.rule.true": "Verdadero", "wg.rule.false": "Falso", "wg.rule.invalidtrigger": "Elige un desencadenador válido.", "wg.rule.invalidfield": "Elige un campo válido.",
			"wg.rule.invalidoperator": "El operador no corresponde al campo.", "wg.rule.invalidvalue": "Escribe un valor válido para este campo.", "wg.rule.invalidaction": "Elige una acción válida.",
			"wg.rule.op.eq": "es igual a", "wg.rule.op.ne": "no es igual a", "wg.rule.op.contains": "contiene", "wg.rule.op.gt": "es mayor que", "wg.rule.op.lt": "es menor que", "wg.rule.op.on-or-after": "es igual o posterior a", "wg.rule.op.on-or-before": "es igual o anterior a",
		}
	}
	if locale == "ar" {
		return map[string]string{
			"wg.rule.trigger": "المُشغّل", "wg.rule.join": "مطابقة الشروط", "wg.rule.all": "الكل", "wg.rule.any": "أي شرط", "wg.rule.field": "الحقل", "wg.rule.operator": "المعامل", "wg.rule.value": "القيمة", "wg.rule.action": "الإجراء", "wg.rule.actionvalue": "تفاصيل الإجراء",
			"wg.rule.addcondition": "إضافة شرط", "wg.rule.removecondition": "إزالة الشرط", "wg.rule.addaction": "إضافة إجراء", "wg.rule.removeaction": "إزالة الإجراء", "wg.rule.moveup": "نقل الإجراء لأعلى", "wg.rule.movedown": "نقل الإجراء لأسفل",
			"wg.rule.test": "اختبار القاعدة", "wg.rule.apply": "تطبيق القاعدة", "wg.rule.cancel": "إلغاء واستعادة", "wg.rule.true": "صحيح", "wg.rule.false": "خطأ", "wg.rule.invalidtrigger": "اختر مُشغّلًا صالحًا.", "wg.rule.invalidfield": "اختر حقلًا صالحًا.",
			"wg.rule.invalidoperator": "المعامل لا يناسب الحقل.", "wg.rule.invalidvalue": "أدخل قيمة صالحة لهذا الحقل.", "wg.rule.invalidaction": "اختر إجراءً صالحًا.", "wg.rule.op.eq": "يساوي", "wg.rule.op.ne": "لا يساوي", "wg.rule.op.contains": "يحتوي على", "wg.rule.op.gt": "أكبر من", "wg.rule.op.lt": "أصغر من", "wg.rule.op.on-or-after": "في هذا التاريخ أو بعده", "wg.rule.op.on-or-before": "في هذا التاريخ أو قبله",
		}
	}
	return map[string]string{
		"wg.rule.trigger": "Trigger", "wg.rule.join": "Match conditions", "wg.rule.all": "All", "wg.rule.any": "Any", "wg.rule.field": "Field", "wg.rule.operator": "Operator", "wg.rule.value": "Value", "wg.rule.action": "Action", "wg.rule.actionvalue": "Action detail",
		"wg.rule.addcondition": "Add condition", "wg.rule.removecondition": "Remove condition", "wg.rule.addaction": "Add action", "wg.rule.removeaction": "Remove action", "wg.rule.moveup": "Move action up", "wg.rule.movedown": "Move action down",
		"wg.rule.test": "Test rule", "wg.rule.apply": "Apply rule", "wg.rule.cancel": "Cancel and restore", "wg.rule.true": "True", "wg.rule.false": "False", "wg.rule.invalidtrigger": "Choose a valid trigger.", "wg.rule.invalidfield": "Choose a valid field.",
		"wg.rule.invalidoperator": "This operator does not match the field.", "wg.rule.invalidvalue": "Enter a valid value for this field.", "wg.rule.invalidaction": "Choose a valid action.", "wg.rule.op.eq": "equals", "wg.rule.op.ne": "does not equal", "wg.rule.op.contains": "contains", "wg.rule.op.gt": "is greater than", "wg.rule.op.lt": "is less than", "wg.rule.op.on-or-after": "is on or after", "wg.rule.op.on-or-before": "is on or before",
	}
}
