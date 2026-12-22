package charts

// slotter hands out the palette slots of one chart. It lives on the frame, so
// the marks, hatches and legend of a chart read one assignment, and it
// remembers the slot of every key it has given out. A key keeps its slot while
// its series come, go and reorder; a departed key's slot is taken only when a
// series needs it.
type slotter struct {
	owner [8]string // the key a slot is remembered for
	kept  [8]bool   // whether owner is set
}

// assign gives each series of one build its palette slot, 0 to 7. keys holds
// each series' stable key ("" when it has none) and pins its Slot pin (1 to 8,
// 0 for automatic). The order is:
//
//  1. A pinned series takes its pin. Pins may share a slot.
//  2. A keyed series that held a slot before keeps it, wherever it now sits.
//  3. An unkeyed series takes the slot of its position, or the lowest free one
//     when another series holds that slot. It may take a slot a departed key
//     remembers.
//  4. A new keyed series takes the lowest slot nothing holds, preferring a slot
//     no departed key remembers.
//
// So with static keyed data the keys get slots 0, 1, 2 in order, and an
// unkeyed chart is positional as it always was. A key repeated in one build
// counts as unkeyed after its first use. When all eight slots are held by
// visible series, slots are shared by position, as before.
//
// Assignment is deterministic, so the server and the client agree. Calling it
// again with the same keys gives the same slots.
func (s *slotter) assign(keys []string, pins []int) []int {
	out := make([]int, len(keys))
	done := make([]bool, len(keys))
	var held [8]bool
	claim := func(i, slot int, key string) {
		out[i], done[i] = slot, true
		if !held[slot] {
			s.owner[slot], s.kept[slot] = key, key != ""
		}
		held[slot] = true
	}
	keyed := make([]bool, len(keys))
	seen := make(map[string]bool, len(keys))
	for i, k := range keys {
		if k != "" && !seen[k] {
			keyed[i], seen[k] = true, true
		}
	}
	for i := range keys {
		if i < len(pins) && pins[i] >= 1 && pins[i] <= 8 {
			claim(i, pins[i]-1, "")
		}
	}
	for i, k := range keys {
		if done[i] || !keyed[i] {
			continue
		}
		for slot := range 8 {
			if s.kept[slot] && s.owner[slot] == k && !held[slot] {
				claim(i, slot, k)
				break
			}
		}
	}
	for i := range keys {
		if done[i] || keyed[i] {
			continue
		}
		slot := i % 8
		if held[slot] {
			if f := s.free(&held); f >= 0 {
				slot = f
			}
		}
		claim(i, slot, "")
	}
	for i, k := range keys {
		if done[i] {
			continue
		}
		slot := s.free(&held)
		if slot < 0 {
			slot = i % 8
		}
		claim(i, slot, k)
	}
	return out
}

// free returns the lowest slot no series holds, preferring one no departed key
// remembers. It returns -1 when every slot is held.
func (s *slotter) free(held *[8]bool) int {
	best := -1
	for slot := range 8 {
		if held[slot] {
			continue
		}
		if !s.kept[slot] {
			return slot
		}
		if best < 0 {
			best = slot
		}
	}
	return best
}

// valueKeys lists the keys and Slot pins of the series of a Bar or Radar.
func valueKeys(data []Values) ([]string, []int) {
	keys, pins := make([]string, len(data)), make([]int, len(data))
	for i, s := range data {
		keys[i], pins[i] = s.Key, s.Slot
	}
	return keys, pins
}

// pointKeys lists the keys and Slot pins of the series of a Line, Area or
// Scatter. A line or marker style's palette pins a series too, when Slot is
// automatic.
func pointKeys(data []Series, pins []int) ([]string, []int) {
	keys, out := make([]string, len(data)), make([]int, len(data))
	for i, s := range data {
		keys[i], out[i] = s.Key, s.Slot
		if out[i] == 0 && i < len(pins) {
			out[i] = pins[i]
		}
	}
	return keys, out
}
