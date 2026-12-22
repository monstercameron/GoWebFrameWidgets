package pages

// nodeEditorRef documents every public NodeEditor option. Wire
// nodeEditorLab into widgetLabs and this row set into widgetRef at integration.
var nodeEditorRef = []refRow{
	{"Label", "kit.Text", "Node editor", "Accessible name of the graph region.", "label"},
	{"Nodes", "[]widgets.EditorNode", "none", "Stable ID, Label, an optional quiet second line in Detail, integer X/Y position, typed Inputs and Outputs, and optional Details inspector content.", ""},
	{"Edges", "[]widgets.EditorEdge", "none", "Stable ID and FromNode/FromPort/ToNode/ToPort endpoints. Restored edges remain inspectable and removable.", ""},
	{"Selected", "*rx.Signal[string]", "nil (kept inside)", "Controlled selected node ID.", ""},
	{"Lines", "widgets.EditorLines", "EditorLinesNone", "EditorLinesDrawn draws the connections with arrowheads behind the nodes. They follow moves, resizes, scrolling, zoom and the text direction, the lines of the selected node stand out, and screen readers use the inspector instead.", "lines"},
	{"Compact", "rx.Getter[bool]", "nil (never)", "Shows the nodes in one column in the order of the connections, with ports and moves on the selected node only. For a narrow editor, such as observers.MatchMedia(ctx, ds.BelowMD).", "compact"},
	{"CanConnect", "func(EditorNode, NodePort, EditorNode, NodePort) bool", "nil", "Optional host constraint. Returning false rejects an otherwise compatible edge.", ""},
	{"OnChange", "func([]EditorNode, []EditorEdge)", "nil", "Receives copied node and edge snapshots after an edit, an undo or a redo.", "onChange"},
	{"OnConnect", "func(EditorEdge)", "nil", "A compatible edge was added.", "onConnect"},
	{"OnDisconnect", "func(EditorEdge)", "nil", "An edge was removed by its inspector action.", "onDisconnect"},
	{"MinZoom", "int", "50", "Lower zoom percentage bound.", ""},
	{"MaxZoom", "int", "200", "Upper zoom percentage bound.", ""},
	{"ReadOnly", "rx.Getter[bool]", "nil", "Shows the graph without changing it: pan, zoom and select still work, and the editing controls are not rendered. Move, connect, remove, undo and redo are refused by every route, Restore still loads a graph, and a connection in progress is dropped when this turns on.", "readOnly"},
	{"Ref", "*widgets.NodeEditorRef", "nil", "Optional handle for move, pan, zoom, fit, connect, select, remove, undo and redo, for EditorSnapshot/Restore, and for the reactive CanUndo and CanRedo of a toolbar of your own.", ""},
}
