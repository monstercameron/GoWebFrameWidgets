package pages

import (
	"context"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/h"

	"gowebframewidgets/ds"
	"gowebframewidgets/kit"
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
	body := []h.Item{}
	for _, r := range rows {
		key := r.Key
		if key == "" {
			key = lowerFirst(r.Name)
		}
		live := h.Node(h.Td(apiCell))
		if l.byKey[key] != nil {
			live = h.Td(apiCell, apiLive, h.Span(h.Aria("hidden", "true"), h.T("\u25cf")), h.Span(ds.SrOnly, kit.Msg("lab.yes").Node(ctx)))
		}
		body = append(body, h.Tr(
			h.Th(apiCell, apiCode, h.Attr("scope", "row"), h.T(r.Name)),
			h.Td(apiCell, apiCode, h.T(r.Type)),
			h.Td(apiCell, apiCode, h.T(r.Default)),
			h.Td(apiCell, h.T(r.Doc)),
			live))
	}
	head := h.Tr(
		h.Th(apiHead, h.Attr("scope", "col"), kit.Msg("lab.col.field").Node(ctx)),
		h.Th(apiHead, h.Attr("scope", "col"), kit.Msg("lab.col.type").Node(ctx)),
		h.Th(apiHead, h.Attr("scope", "col"), kit.Msg("lab.col.default").Node(ctx)),
		h.Th(apiHead, h.Attr("scope", "col"), kit.Msg("lab.col.doc").Node(ctx)),
		h.Th(apiHead, h.Attr("scope", "col"), kit.Msg("lab.col.live").Node(ctx)))
	return h.Div(ds.ColTight,
		h.P(labHeading, kit.Msg("lab.api").Node(ctx)),
		h.Div(apiWrap, h.Table(apiTable, h.Thead(head), h.Tbody(body...))))
}
