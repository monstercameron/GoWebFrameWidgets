package pages

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}

// apiTable lists every option of the selected control: its own fields first,
// then the shared kit.Common ones. A dot marks the options you can adjust in
// the form above.
func (l *lab) apiTable(ctx context.Context) h.Node {
	rows := append(append([]refRow{}, controlRef[l.id]...), commonRef...)
	body := []h.Item{apiBody.Sheet(), h.Role("rowgroup")}
	// label names a cell on phones, where the header row is not visible.
	label := func(key string) h.Node {
		return h.Span(apiLabel.Sheet(), h.Aria("hidden", "true"), kit.Msg(key).Node(ctx))
	}
	for _, r := range rows {
		key := r.Key
		if key == "" {
			key = lowerFirst(r.Name)
		}
		live := h.Node(h.Td(apiCell.Sheet(), h.Role("cell")))
		if l.byKey[key] != nil {
			live = h.Td(apiCell.Sheet(), apiLive.Sheet(), h.Role("cell"), label("lab.col.live"), h.Span(h.Aria("hidden", "true"), h.T("\u25cf")), h.Span(ds.SrOnly, kit.Msg("lab.yes").Node(ctx)))
		}
		// The explicit roles keep the table semantics when phones restyle it.
		body = append(body, h.Tr(apiRow.Sheet(), h.Role("row"),
			h.Th(apiCell.Sheet(), apiName.Sheet(), h.Role("rowheader"), h.Attr("scope", "row"), h.T(r.Name)),
			h.Td(apiCell.Sheet(), apiCode.Sheet(), h.Role("cell"), label("lab.col.type"), h.T(r.Type)),
			h.Td(apiCell.Sheet(), apiCode.Sheet(), h.Role("cell"), label("lab.col.default"), h.T(r.Default)),
			h.Td(apiCell.Sheet(), h.Role("cell"), h.T(r.Doc)),
			live))
	}
	head := h.Tr(h.Role("row"),
		h.Th(apiHead.Sheet(), h.Role("columnheader"), h.Attr("scope", "col"), kit.Msg("lab.col.field").Node(ctx)),
		h.Th(apiHead.Sheet(), h.Role("columnheader"), h.Attr("scope", "col"), kit.Msg("lab.col.type").Node(ctx)),
		h.Th(apiHead.Sheet(), h.Role("columnheader"), h.Attr("scope", "col"), kit.Msg("lab.col.default").Node(ctx)),
		h.Th(apiHead.Sheet(), h.Role("columnheader"), h.Attr("scope", "col"), kit.Msg("lab.col.doc").Node(ctx)),
		h.Th(apiHead.Sheet(), h.Role("columnheader"), h.Attr("scope", "col"), kit.Msg("lab.col.live").Node(ctx)))
	return h.Div(ds.ColTight,
		h.P(labHeading.Sheet(), kit.Msg("lab.api").Node(ctx)),
		h.Div(apiWrap.Sheet(), h.Table(apiTable.Sheet(), h.Role("table"), h.Thead(apiHeadGroup.Sheet(), h.Role("rowgroup"), head), h.Tbody(body...))))
}
