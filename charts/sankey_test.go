package charts

import "testing"

func TestValidateSankey(t *testing.T) {
	nodes := []SankeyNode{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	tests := []struct {
		name  string
		links []SankeyLink
		want  int
	}{
		{"valid", []SankeyLink{{"a", "b", 2}, {"b", "c", 1}}, 0},
		{"unknown endpoint", []SankeyLink{{"a", "missing", 2}}, 1},
		{"self cycle", []SankeyLink{{"a", "a", 2}}, 1},
		{"cycle", []SankeyLink{{"a", "b", 2}, {"b", "a", 1}}, 1},
		{"invalid weight", []SankeyLink{{"a", "b", 0}}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := len(ValidateSankey(nodes, tt.links)); got != tt.want {
				t.Errorf("got %d issues, want %d", got, tt.want)
			}
		})
	}
}

func TestSankeyTotals(t *testing.T) {
	nodes := []SankeyNode{{ID: "income"}, {ID: "needs"}, {ID: "savings"}}
	links := []SankeyLink{{"income", "needs", 68}, {"income", "savings", 32}}
	in, out := SankeyTotals(nodes, links)
	if got := out["income"]; got != 100 {
		t.Errorf("outbound got %v, want 100", got)
	}
	if got := in["needs"] + in["savings"]; got != 100 {
		t.Errorf("inbound got %v, want 100", got)
	}
}
