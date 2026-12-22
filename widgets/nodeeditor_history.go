package widgets

import (
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/rx"
)

// nodeEditorMaxHistory bounds the undo history, so a long editing session does
// not keep every graph it went through.
const nodeEditorMaxHistory = 100

// Undo restores the graph from before the last edit. Redo brings the edit back.
func (r *NodeEditorRef) Undo() bool {
	if r == nil || r.editor == nil {
		return false
	}
	return r.editor.step(r.editor.undo, r.editor.redo)
}

// Redo brings back the edit that Undo took back last. A new edit clears what
// can be redone.
func (r *NodeEditorRef) Redo() bool {
	if r == nil || r.editor == nil {
		return false
	}
	return r.editor.step(r.editor.redo, r.editor.undo)
}

// CanUndo reports whether Undo would change the graph: there is an edit to take
// back and the editor is not read-only. It is reactive, for a toolbar of your
// own, which may be rendered before the editor.
func (r *NodeEditorRef) CanUndo(t *rx.Track) bool {
	e := r.tracked(t)
	return e != nil && len(e.undo.Get(t)) > 0 && e.editable(t)
}

// CanRedo reports whether Redo would change the graph. It is reactive, as
// CanUndo is.
func (r *NodeEditorRef) CanRedo(t *rx.Track) bool {
	e := r.tracked(t)
	return e != nil && len(e.redo.Get(t)) > 0 && e.editable(t)
}

// tracked returns the editor behind the handle and has t run again when another
// editor takes the handle.
func (r *NodeEditorRef) tracked(t *rx.Track) *nodeEditor {
	if r == nil {
		return nil
	}
	if r.bound == nil {
		r.bound = rx.New(uint64(0))
	}
	r.bound.Get(t)
	return r.editor
}

// bind points the handle at e.
func (r *NodeEditorRef) bind(e *nodeEditor) {
	r.editor = e
	if r.bound != nil {
		r.bound.Update(func(n uint64) uint64 { return n + 1 })
	}
}

// step takes the last graph off from, puts the present one on to, and shows it.
func (e *nodeEditor) step(from, to *rx.Signal[[]nodeEditorSnapshot]) bool {
	stack := from.Peek()
	if e.locked() || len(stack) == 0 {
		return false
	}
	last := stack[len(stack)-1]
	to.Set(e.remember(to.Peek()))
	from.Set(slices.Clone(stack[:len(stack)-1]))
	e.commit(last.nodes, last.edges)
	return true
}

// pushUndo records the present graph before an edit changes it. The edits that
// were taken back belong to another past, so they are dropped.
func (e *nodeEditor) pushUndo() {
	e.undo.Set(e.remember(e.undo.Peek()))
	if len(e.redo.Peek()) > 0 {
		e.redo.Set(nil)
	}
}

// remember returns stack with a copy of the present graph on top, without its
// oldest graph when it is full.
func (e *nodeEditor) remember(stack []nodeEditorSnapshot) []nodeEditorSnapshot {
	stack = stack[max(0, len(stack)-nodeEditorMaxHistory+1):]
	return append(slices.Clone(stack), nodeEditorSnapshot{cloneEditorNodes(e.nodes.Peek()), cloneEditorEdges(e.edges.Peek())})
}
