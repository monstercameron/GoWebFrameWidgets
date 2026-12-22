package widgets

import "github.com/monstercameron/GoWebFrameWidgets/kit"

func init() { kit.Fallback("wg.flow.", FlowStepsCatalog) }

// FlowStepsCatalog returns FlowSteps strings for one supported locale.
// Merge this map into the application's locale bundle alongside widgets.Catalog.
func FlowStepsCatalog(locale string) map[string]string {
	var values map[string]string
	switch locale {
	case "es":
		values = map[string]string{
			"label": "Flujo", "kind.action": "Acción", "kind.start": "Inicio", "kind.condition": "Condición", "kind.end": "Fin",
		}
	case "ar":
		values = map[string]string{
			"label": "تدفق", "kind.action": "إجراء", "kind.start": "بداية", "kind.condition": "شرط", "kind.end": "نهاية",
		}
	default:
		values = map[string]string{
			"label": "Flow", "kind.action": "Action", "kind.start": "Start", "kind.condition": "Condition", "kind.end": "End",
		}
	}
	out := make(map[string]string, len(values))
	for key, value := range values {
		out["wg.flow."+key] = value
	}
	return out
}
