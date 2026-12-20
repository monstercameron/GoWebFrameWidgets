package pages

import (
	"go/parser"
	"go/token"
	"reflect"
	"slices"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func TestAvatarGroupLabCodeAndReferenceRows(t *testing.T) {
	l := avatarGroupLab()
	for _, p := range l.params {
		if p.kind == pFlag {
			p.on.Set(true)
		}
	}
	code := l.code(rx.Untracked(), l)
	if _, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc _() {\n"+code+"\n}", 0); err != nil {
		t.Fatalf("generated code does not parse: %v\n%s", err, code)
	}
	for _, field := range []string{"MaxVisible", "Overlap", "Summary", "MemberPopover", "OnOpenChange"} {
		if !containsOption(avatarGroupRef, field) {
			t.Errorf("reference rows omit %s", field)
		}
	}
	if !slices.ContainsFunc(avatarGroupRef, func(row refRow) bool { return row.Name == "Members" && row.Key == "members" }) {
		t.Error("Members reference row does not point to its lab parameter")
	}
	if got := len(syntheticAvatarMembers(8)); got != 8 {
		t.Errorf("synthetic members = %d, want 8", got)
	}
	if got := fields(reflect.TypeOf(widgets.AvatarGroupOpts{})); !slices.Equal(got, []string{"Label", "Members", "MaxVisible", "Overlap", "Gap", "Summary", "Unassigned", "MemberPopover", "OnOpenChange"}) {
		t.Errorf("AvatarGroup option fields = %v", got)
	}
}

func containsOption(rows []refRow, name string) bool {
	return slices.ContainsFunc(rows, func(row refRow) bool { return row.Name == name })
}
