package widgets

import (
	"slices"
	"testing"
)

func TestSortableMoveIndex(t *testing.T) {
	for _, tt := range []struct{ n, from, delta, want int }{
		{3, 0, -1, 0}, {3, 0, 1, 1}, {3, 2, 1, 2}, {0, 0, 1, -1}, {-1, 0, 1, -1},
	} {
		if got := sortableMoveIndex(tt.n, tt.from, tt.delta); got != tt.want {
			t.Errorf("sortableMoveIndex(%d, %d, %d): got %d, want %d", tt.n, tt.from, tt.delta, got, tt.want)
		}
	}
}

func TestSortableMovedPreservesItemsAndCancellation(t *testing.T) {
	items := []string{"a", "b", "c"}
	if got, want := sortableMoved(items, 0, 2), []string{"b", "c", "a"}; !slices.Equal(got, want) {
		t.Errorf("move: got %v, want %v", got, want)
	}
	if got := sortableMoved(items, 1, 1); !slices.Equal(got, items) {
		t.Errorf("cancel/no-op: got %v, want %v", got, items)
	}
	if got := sortableMoved(items, -1, 2); !slices.Equal(got, items) {
		t.Errorf("invalid move: got %v, want %v", got, items)
	}
}
