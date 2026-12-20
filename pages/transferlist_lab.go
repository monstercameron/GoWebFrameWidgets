package pages

import (
	"context"
	"strconv"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/kit"
	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// TransferListLab is a standalone lab for moving named sets. Merge it into
// widgetLabs when the shared lab registry is ready for this component.
func TransferListLab() *lab {
	params := []*param{toggle("locked", "Lock one item", true), callback("onChange", "OnChange"), callback("onMove", "OnMove")}
	return widgetLab("data", "transferlist", "TransferList", params, func(ctx context.Context, l *lab) h.Node {
		o := widgets.TransferListOpts{Common: demo(l), Items: []widgets.TransferItem{{ID: "lathe", Label: kit.Msg("lab.transferlist.lathe")}, {ID: "mill", Label: kit.Msg("lab.transferlist.mill"), Disabled: l.b("locked")}, {ID: "drill", Label: kit.Msg("lab.transferlist.drill")}, {ID: "gauge", Label: kit.Msg("lab.transferlist.gauge")}}, Value: rx.NewEqual([]string{"gauge"}, func(a, b []string) bool { return strings.Join(a, "\x00") == strings.Join(b, "\x00") }), LeftLabel: kit.Msg("lab.transferlist.available"), RightLabel: kit.Msg("lab.transferlist.selected"), MoveRight: kit.Msg("lab.transferlist.moveRight"), MoveLeft: kit.Msg("lab.transferlist.moveLeft"), MovedLabel: kit.Msg("lab.transferlist.moved")}
		if l.b("onChange") {
			o.OnChange = func(ids []string) { l.logf("OnChange(" + quote(strings.Join(ids, ", ")) + ")") }
		}
		if l.b("onMove") {
			o.OnMove = func(count int, right bool) {
				l.logf("OnMove(" + strconv.Itoa(count) + ", " + strconv.FormatBool(right) + ")")
			}
		}
		return widgets.TransferList(ctx, o)
	}, func(t *rx.Track, l *lab) string {
		g := sourceFor(t, l)
		locked := ""
		if l.bT(t, "locked") {
			locked = ",Disabled:true"
		}
		g.add("Items", `[]widgets.TransferItem{{ID:"lathe",Label:kit.Msg("lab.transferlist.lathe")},{ID:"mill",Label:kit.Msg("lab.transferlist.mill")`+locked+`},{ID:"drill",Label:kit.Msg("lab.transferlist.drill")},{ID:"gauge",Label:kit.Msg("lab.transferlist.gauge")}}`)
		g.add("Value", `value // *rx.Signal[[]string]`)
		g.add("LeftLabel", `kit.Msg("lab.transferlist.available")`)
		g.add("RightLabel", `kit.Msg("lab.transferlist.selected")`)
		g.add("MoveRight", `kit.Msg("lab.transferlist.moveRight")`)
		g.add("MoveLeft", `kit.Msg("lab.transferlist.moveLeft")`)
		g.add("MovedLabel", `kit.Msg("lab.transferlist.moved")`)
		g.on("OnChange", `func(ids []string) { /* persist destination IDs */ }`)
		g.on("OnMove", `func(count int, toRight bool) { /* announce the moved count */ }`)
		return g.call("TransferList", "TransferListOpts")
	})
}

// TransferListReference documents every public TransferList option.
func TransferListReference() []refRow {
	return []refRow{r("Items", "[]widgets.TransferItem", "none", "Stable IDs, translated labels and locked state.", ""), r("Value", "*rx.Signal[[]string]", "internal empty value", "Controlled destination IDs, emitted in source order.", ""), r("LeftLabel", "kit.Text", "required", "Accessible heading and search name for available items.", ""), r("RightLabel", "kit.Text", "required", "Accessible heading and search name for selected items.", ""), r("MoveRight", "kit.Text", "required", "Button label for moving selected items into the destination set.", ""), r("MoveLeft", "kit.Text", "required", "Button label for moving selected items back to the source set.", ""), r("MovedLabel", "kit.Text", "required", "Localized suffix in the polite moved-count announcement.", ""), r("OnChange", "func([]string)", "nil", "Destination IDs changed, in source order.", "onChange"), r("OnMove", "func(int, bool)", "nil", "Called with the number moved and whether the destination was the right pane.", "onMove")}
}

// TransferListCatalog returns this lab's translated labels for catalogue merging.
func TransferListCatalog(locale string) map[string]string {
	switch locale {
	case "es":
		return map[string]string{"lab.transferlist.locked": "Bloquear un elemento", "lab.transferlist.onChange": "OnChange", "lab.transferlist.onMove": "OnMove", "lab.transferlist.lathe": "Torno", "lab.transferlist.mill": "Fresadora", "lab.transferlist.drill": "Taladro de columna", "lab.transferlist.gauge": "Bloques patrón", "lab.transferlist.available": "Equipo disponible", "lab.transferlist.selected": "Equipo seleccionado", "lab.transferlist.moveRight": "Mover selección a la derecha", "lab.transferlist.moveLeft": "Mover selección a la izquierda", "lab.transferlist.moved": "elementos movidos"}
	case "ar":
		return map[string]string{"lab.transferlist.locked": "قفل عنصر", "lab.transferlist.onChange": "OnChange", "lab.transferlist.onMove": "OnMove", "lab.transferlist.lathe": "مخرطة", "lab.transferlist.mill": "آلة تفريز", "lab.transferlist.drill": "مثقاب عمودي", "lab.transferlist.gauge": "كتل قياس", "lab.transferlist.available": "المعدات المتاحة", "lab.transferlist.selected": "المعدات المحددة", "lab.transferlist.moveRight": "نقل المحدد إلى اليمين", "lab.transferlist.moveLeft": "نقل المحدد إلى اليسار", "lab.transferlist.moved": "عناصر تم نقلها"}
	default:
		return map[string]string{"lab.transferlist.locked": "Lock one item", "lab.transferlist.onChange": "OnChange", "lab.transferlist.onMove": "OnMove", "lab.transferlist.lathe": "Lathe", "lab.transferlist.mill": "Mill", "lab.transferlist.drill": "Drill press", "lab.transferlist.gauge": "Gauge blocks", "lab.transferlist.available": "Available equipment", "lab.transferlist.selected": "Selected equipment", "lab.transferlist.moveRight": "Move selected right", "lab.transferlist.moveLeft": "Move selected left", "lab.transferlist.moved": "items moved"}
	}
}
