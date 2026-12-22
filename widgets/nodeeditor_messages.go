package widgets

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func init() { kit.Fallback("wg.nodeeditor.", NodeEditorCatalog) }

func nodeEditorText(key string) kit.Text { return kit.Msg("wg.nodeeditor." + key) }

func editorAction(ctx context.Context, key string, n EditorNode) kit.Text {
	action, name := nodeEditorText(key).Getter(ctx), editorNodeLabel(n).Getter(ctx)
	return kit.Fn(func(t *rx.Track) string { return strings.ReplaceAll(action(t), "{node}", name(t)) })
}

// NodeEditorCatalog returns NodeEditor strings for one supported locale.
// Merge this map into the application's locale bundle alongside widgets.Catalog.
func NodeEditorCatalog(locale string) map[string]string {
	var values map[string]string
	switch locale {
	case "es":
		values = map[string]string{
			"label": "Editor de nodos", "readOnly": "Solo lectura. Puedes desplazar, acercar y seleccionar, pero no cambiar el grafo.", "canvas": "Grafo", "zoomOut": "Alejar", "zoomIn": "Acercar", "fit": "Ajustar grafo", "panLeft": "Desplazar a la izquierda", "panRight": "Desplazar a la derecha", "panUp": "Desplazar hacia arriba", "panDown": "Desplazar hacia abajo", "undo": "Deshacer cambio del grafo", "nodes": "Nodos", "inspector": "Inspector de conexiones", "connections": "Conexiones", "redo": "Rehacer cambio del grafo", "edge": "{from} · {output} → {to} · {input}", "removeEdge": "Quitar conexión de {from} a {to}", "removePort": "Quitar conexión de {from} ({output}) a {to} ({input})", "remove": "Quitar conexión", "help": "Selecciona un puerto para conectarlo o quita una conexión arriba.", "chooseInput": "Elige un puerto de entrada compatible.", "chooseOutput": "Elige una salida compatible.", "connectRejected": "No se pudo crear la conexión. Elige una entrada compatible y disponible.", "connected": "Conexión creada.", "select": "Selecciona un nodo o puerto.", "inputs": "Entradas", "outputs": "Salidas", "moveLeft": "Mover {node} a la izquierda", "moveRight": "Mover {node} a la derecha", "moveUp": "Mover {node} hacia arriba", "moveDown": "Mover {node} hacia abajo",
		}
	case "ar":
		values = map[string]string{
			"label": "محرر العقد", "readOnly": "للقراءة فقط. يمكنك تحريك العرض وتكبيره واختيار العقد، لكن لا يمكنك تغيير الرسم البياني.", "canvas": "الرسم البياني", "zoomOut": "تصغير", "zoomIn": "تكبير", "fit": "ملاءمة الرسم البياني", "panLeft": "تحريك العرض يسارًا", "panRight": "تحريك العرض يمينًا", "panUp": "تحريك العرض للأعلى", "panDown": "تحريك العرض للأسفل", "undo": "تراجع عن تغيير الرسم البياني", "nodes": "العقد", "inspector": "فاحص الاتصالات", "connections": "الاتصالات", "redo": "إعادة تغيير الرسم البياني", "edge": "\u2068{from}\u2069 · \u2068{output}\u2069 \u2190 \u2068{to}\u2069 · \u2068{input}\u2069", "removeEdge": "إزالة الاتصال من {from} إلى {to}", "removePort": "إزالة الاتصال من {from} ({output}) إلى {to} ({input})", "remove": "إزالة الاتصال", "help": "اختر منفذًا للاتصال به أو أزل اتصالًا من القائمة أعلاه.", "chooseInput": "اختر منفذ إدخال متوافقًا.", "chooseOutput": "اختر منفذ إخراج متوافقًا.", "connectRejected": "تعذر إنشاء الاتصال. اختر منفذ إدخال متوافقًا ومتاحًا.", "connected": "تم إنشاء الاتصال.", "select": "اختر عقدة أو منفذًا.", "inputs": "المدخلات", "outputs": "المخرجات", "moveLeft": "نقل {node} إلى اليسار", "moveRight": "نقل {node} إلى اليمين", "moveUp": "نقل {node} إلى الأعلى", "moveDown": "نقل {node} إلى الأسفل",
		}
	default:
		values = map[string]string{
			"label": "Node editor", "readOnly": "Read-only. You can pan, zoom and select, but not change the graph.", "canvas": "Graph", "zoomOut": "Zoom out", "zoomIn": "Zoom in", "fit": "Fit graph", "panLeft": "Pan left", "panRight": "Pan right", "panUp": "Pan up", "panDown": "Pan down", "undo": "Undo graph change", "nodes": "Nodes", "inspector": "Connection inspector", "connections": "Connections", "redo": "Redo graph change", "edge": "{from} · {output} → {to} · {input}", "removeEdge": "Remove connection from {from} to {to}", "removePort": "Remove connection from {from} ({output}) to {to} ({input})", "remove": "Remove connection", "help": "Select a port to connect it, or remove a connection above.", "chooseInput": "Choose a compatible input port.", "chooseOutput": "Choose an output port.", "connectRejected": "Connection rejected. Choose a compatible, available input.", "connected": "Connection created.", "select": "Select a node or port.", "inputs": "Inputs", "outputs": "Outputs", "moveLeft": "Move {node} left", "moveRight": "Move {node} right", "moveUp": "Move {node} up", "moveDown": "Move {node} down",
		}
	}
	out := make(map[string]string, len(values))
	for key, value := range values {
		out["wg.nodeeditor."+key] = value
	}
	return out
}
