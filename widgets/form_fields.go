package widgets

import (
	"context"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// fieldSet is what Form and Fields keep about the fields of one mount.
type fieldSet struct {
	controls map[string]*formControl
	folds    map[int]*rx.Signal[bool] // by the index of the heading
	foldOf   map[string]int           // the heading that folds a field
}

// fieldSet connects state to the bindings and finds the folds. drafted runs
// each time a binding gives a control its text.
func (o formOpts) fieldSet(ctx context.Context, state *formState, drafted func()) *fieldSet {
	set := &fieldSet{controls: make(map[string]*formControl, len(o.Fields)), folds: make(map[int]*rx.Signal[bool]), foldOf: make(map[string]int)}
	fold := -1 // a fold holds the fields after its heading, up to the next heading
	for i, f := range o.Fields {
		state.prepare(f.Field)
		if f.named() && f.Binding.Value != nil {
			draft := state.Value(f.Name)
			rx.WatchSync(ctx, func(t *rx.Track) {
				draft.Set(f.Binding.Value.Get(t))
				drafted()
			})
		}
		if f.Kind != FieldHeading {
			set.controls[f.Name] = &formControl{label: f.Label}
			if fold >= 0 && f.named() {
				set.foldOf[f.Name] = fold
			}
			continue
		}
		fold = -1
		if f.Fold {
			fold = i
			set.folds[i] = signal(f.FoldOpen, false)
		}
	}
	return set
}

// open opens the fold that holds the field called name, if there is one.
func (s *fieldSet) open(name string) {
	if i, ok := s.foldOf[name]; ok {
		s.folds[i].Set(true)
	}
}

// grid draws the fields in their columns, with the folded ones in groups.
func (o formOpts) grid(ctx context.Context, id string, state *formState, set *fieldSet) h.Node {
	grid := []h.Item{formGrid.Sheet(), h.Attr("data-columns", strconv.Itoa(min(max(o.Columns, 1), 3))), h.Attr("data-row-gap", string(o.RowGap)), h.Attr("data-column-gap", string(o.ColumnGap))}
	// group collects the cells of the fold being drawn; endFold puts them in the grid.
	var group []h.Item
	endFold := func() {
		if group != nil {
			grid = append(grid, h.Div(group...))
			group = nil
		}
	}
	for i, f := range o.Fields {
		span := "1"
		switch {
		case f.Kind == FieldHeading || f.Span < 0:
			span = "all"
		case f.Span > 1 && o.Columns > 1:
			span = "2"
			if f.Span >= o.Columns {
				span = "all"
			}
		}
		cell := func(ctx context.Context) h.Node {
			if f.Kind == FieldHeading {
				level := headLevel(o.HeadingLevel, 4)
				if open := set.folds[i]; open != nil {
					return heading(level, formHeading.Sheet(), h.Button(formFoldButton.Sheet(), h.Type("button"), h.Aria("controls", id+"-fold-"+strconv.Itoa(i)),
						h.BindAttr("aria-expanded", func(t *rx.Track) string { return strconv.FormatBool(open.Get(t)) }),
						h.Click(func() { open.Set(!open.Peek()) }), f.Label.Node(ctx), chevron(open.Get)))
				}
				return heading(level, formHeading.Sheet(), f.Label.Node(ctx))
			}
			if f.Render != nil {
				value := state.Value(f.Name)
				return f.Render(ctx, FieldBinding{ID: id + "-" + f.Name, HelpID: id + "-" + f.Name + "-desc", ErrorID: id + "-" + f.Name + "-err", Label: f.Label, Help: f.Help, Value: value, Disabled: o.disabledDuringSubmit(f.Field, state), Error: func(t *rx.Track) kit.Text { return state.Error(t, f.Name) }, Ref: &set.controls[f.Name].ref, Set: func(v string) { o.change(set.controls[f.Name], f, v, state) }})
			}
			return o.field(ctx, f, state, id+"-"+f.Name, set.controls[f.Name])
		}
		cellItems := []h.Item{formCell.Sheet(), h.Attr("data-span", span)}
		if c := set.controls[f.Name]; c != nil && f.Kind != FieldHeading {
			cellItems = append(cellItems, h.Ref(&c.cell))
		}
		cellItems = slices.Clip(cellItems)
		var node h.Node
		if f.Hidden == nil {
			node = h.Div(append(cellItems, cell(ctx))...)
		} else {
			node = h.If(func(t *rx.Track) bool { return !state.hidden(t, f.Field) }, func(ctx context.Context) h.Node {
				return h.Div(append(cellItems, cell(ctx))...)
			})
		}
		if f.Kind == FieldHeading {
			endFold()
		}
		if group != nil {
			group = append(group, node)
		} else {
			grid = append(grid, node)
		}
		if open := set.folds[i]; open != nil {
			group = []h.Item{formFold.Sheet(), h.ID(id + "-fold-" + strconv.Itoa(i)), h.BindBoolAttr("hidden", func(t *rx.Track) bool {
				// Without its heading there is no button to open the fold.
				return !open.Get(t) && !state.hidden(t, f.Field)
			})}
		}
	}
	endFold()
	return h.Div(grid...)
}
