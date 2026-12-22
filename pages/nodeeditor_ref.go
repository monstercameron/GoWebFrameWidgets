package pages

// nodeEditorRef documents every public NodeEditor option. Wire
// nodeEditorLab into widgetLabs and this row set into widgetRef at integration.
var nodeEditorRef = []refRow{
	{"Label", "kit.Text", "Node editor", "Accessible name of the graph region.", "label"},
	{"Nodes", "[]widgets.EditorNode", "none", "Stable ID, Label, integer X/Y position, typed Inputs and Outputs, and optional Details inspector content.", ""},
	{"Edges", "[]widgets.EditorEdge", "none", "Stable ID and FromNode/FromPort/ToNode/ToPort endpoints. Restored edges remain inspectable and removable.", ""},
	{"Selected", "*rx.Signal[string]", "nil (kept inside)", "Controlled selected node ID.", ""},
	{"CanConnect", "func(EditorNode, NodePort, EditorNode, NodePort) bool", "nil", "Optional host constraint. Returning false rejects an otherwise compatible edge.", ""},
	{"OnChange", "func([]EditorNode, []EditorEdge)", "nil", "Receives copied node and edge snapshots after an edit or undo.", "onChange"},
	{"OnConnect", "func(EditorEdge)", "nil", "A compatible edge was added.", "onConnect"},
	{"OnDisconnect", "func(EditorEdge)", "nil", "An edge was removed by its inspector action.", "onDisconnect"},
	{"MinZoom", "int", "50", "Lower zoom percentage bound.", ""},
	{"MaxZoom", "int", "200", "Upper zoom percentage bound.", ""},
	{"ReadOnly", "rx.Getter[bool]", "nil", "Shows the graph without changing it: pan, zoom and select still work, and the editing controls are not rendered. Move, connect, remove and undo are refused by every route, Restore still loads a graph, and a connection in progress is dropped when this turns on.", "readOnly"},
	{"Ref", "*widgets.NodeEditorRef", "nil", "Optional handle for move, pan, zoom, fit, connect, select, remove, undo, and EditorSnapshot/Restore operations.", ""},
}
