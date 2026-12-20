package pages

import (
	"strings"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

func commandLabFixture(disableDelete bool, run func(string) func()) []widgets.Command {
	return []widgets.Command{
		{ID: "zero", Label: kit.Lit("Zero the dial"), Group: kit.Lit("Gauge"), Keywords: "reset tare", Shortcut: "Z", OnRun: run("zero")},
		{ID: "record", Label: kit.Lit("Record reading"), Group: kit.Lit("Gauge"), Shortcut: "R", OnRun: run("record")},
		{ID: "export", Label: kit.Lit("Export log"), Group: kit.Lit("File"), Keywords: "csv download", OnRun: run("export")},
		{ID: "purge", Label: kit.Lit("Delete log"), Group: kit.Lit("File"), Disabled: disableDelete, OnRun: run("purge")},
	}
}

func commandLabPrefix(_ widgets.Command, resolvedText, query string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(resolvedText)), query)
}
