package widgets

import (
	"context"
	"maps"
	"slices"
	"strconv"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/i18n"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// ReviewVersion is one candidate value set for a review item. Field values are
// deliberately plain strings; matching and domain-specific interpretation stay
// in the application.
type ReviewVersion struct {
	ID     string            // stable source ID used by per-field decisions
	Label  kit.Text          // localized source name
	Fields map[string]string // field name to display value
}

// ReviewCandidate is one keyed item in a ReviewQueue.
type ReviewCandidate struct {
	ID       string          // stable queue key
	Label    kit.Text        // short candidate name
	Summary  kit.Text        // optional non-sensitive context
	Versions []ReviewVersion // competing field values
}

// ReviewAction is the staged decision for a candidate.
type ReviewAction string

const (
	// ReviewKeep accepts the first version as a whole.
	ReviewKeep ReviewAction = "keep"
	// ReviewMerge stages the per-field version choices.
	ReviewMerge ReviewAction = "merge"
	// ReviewReject stages rejection of the candidate.
	ReviewReject ReviewAction = "reject"
)

// ReviewDecision records a staged action and the selected version for each
// field. A merge can therefore be retried or undone without losing its choices.
type ReviewDecision struct {
	Action ReviewAction      // staged keep, merge or reject action
	Fields map[string]string // field name to chosen version ID
}

// ReviewRecord is a candidate and its staged decision passed to the host.
type ReviewRecord struct {
	Candidate ReviewCandidate // source data attached to this staged decision
	Decision  ReviewDecision  // action and selected field values
}

// ReviewQueueOpts parameterises ReviewQueue.
type ReviewQueueOpts struct {
	kit.Common
	Label           kit.Text                              // accessible name of the review region
	Items           []ReviewCandidate                     // queue entries with stable IDs
	ActiveID        *rx.Signal[string]                    // active candidate; nil keeps it inside
	Decisions       *rx.Signal[map[string]ReviewDecision] // staged actions and field choices; nil keeps them inside; only saved records are cleared
	Selected        *rx.Signal[[]string]                  // multi-selection; nil keeps it inside
	FormatValue     func(field, value string) kit.Text    // optional display formatter, including opted-in announcements
	KeepLabel       kit.Text                              // optional keep action name
	MergeLabel      kit.Text                              // optional merge action name
	RejectLabel     kit.Text                              // optional reject action name
	SaveLabel       kit.Text                              // optional save action name
	ConfirmLabel    kit.Text                              // optional second-press confirmation name
	UndoLabel       kit.Text                              // optional host undo action name
	SaveError       kit.Text                              // generic retry message after a failed save
	RequireConfirm  bool                                  // require a second save press
	AnnounceChanges bool                                  // opt in to detail in source-button names and a staged-count live announcement
	OnKeep          func(ReviewRecord)                    // a keep decision was staged
	OnMerge         func(ReviewRecord)                    // a merge decision was staged
	OnReject        func(ReviewRecord)                    // a rejection was staged
	OnSave          func([]ReviewRecord) bool             // false retains staging; true accepts and clears it
	OnUndo          func()                                // host-owned undo operation
}

var (
	reviewQueueStyle = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: minmax(var(--fw-size-review-list), 0.8fr) minmax(0, 2fr); gap: var(--fw-space-md); min-width: 0"),
			css.Media(ds.BelowMD, css.Decls("grid-template-columns: minmax(0, 1fr)")))
	}}
	reviewQueueList = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-2xs); min-width: 0; margin: 0; padding: 0; list-style: none"))
	}}
	reviewQueueRow = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; width: 100%; min-width: 0; text-align: start; white-space: normal; overflow-wrap: anywhere; justify-content: flex-start"),
			css.AttrSel(`[aria-current="true"]`, css.Decls("background: var(--fw-accent-tint)")), css.AttrSel(`[aria-selected="true"]`, css.Decls("border-color: var(--fw-focus)")), ds.FocusRing, ds.Touch())
	}}
	reviewQueueCard = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); min-width: 0; padding: var(--fw-space-md); border: var(--fw-line-subtle); border-radius: var(--fw-radius-md)"))
	}}
	reviewQueueFields = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, var(--fw-size-review-value)), 1fr)); gap: var(--fw-space-xs); min-width: 0; align-items: stretch"))
	}}
	reviewQueueField = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("min-width: 0; white-space: normal; max-width: 100%; overflow-wrap: anywhere; padding: var(--fw-space-xs); border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm)"),
			css.AttrSel(`[aria-pressed="true"]`, css.Decls("background: var(--fw-accent-tint); border-color: var(--fw-focus)")), ds.FocusRing, ds.Touch())
	}}
	reviewQueueActions = ds.Lazy{Build: func() css.Sheet {
		return css.Style(css.Decls("display: flex; flex-wrap: wrap; gap: var(--fw-space-xs); min-width: 0"))
	}}
)

// ReviewQueue compares keyed candidate versions and stages host-owned decisions.
// Save callbacks receive a snapshot; returning false keeps it available for retry,
// while true clears the staged decisions after the host accepts them.
func ReviewQueue(ctx context.Context, o ReviewQueueOpts) h.Node {
	problems := o.problems()
	if ds.Dev {
		warn("ReviewQueue", o.Common, problems)
	}
	if len(problems) > 0 {
		return o.Themed(h.P(append(o.MotionItems(), h.ID(o.ElementID(ctx, "review-queue")), h.Role("alert"), reviewQueueError.Sheet(), kit.Msg("wg.review.invalid").Node(ctx))...), true)
	}
	id := o.ElementID(ctx, "review-queue")
	active := signal(o.ActiveID, firstReviewID(o.Items))
	decisions := o.Decisions
	if decisions == nil {
		decisions = rx.NewEqual(map[string]ReviewDecision{}, reviewDecisionsEqual)
	}
	selected := sliceSignal(o.Selected)
	confirming := rx.New(false)
	saveFailed := rx.New(false)
	refs := make([]*h.ElRef, len(o.Items))
	byID := make(map[string]int, len(o.Items))
	for i, item := range o.Items {
		refs[i] = &h.ElRef{}
		byID[item.ID] = i
	}
	// Keep a tab stop even if the host restores an ID outside this batch.
	rx.WatchSync(ctx, func(t *rx.Track) {
		if _, ok := byID[active.Get(t)]; !ok {
			active.Set(firstReviewID(o.Items))
		}
	})
	members := rx.NewMemoEqual(ctx, nil, func(t *rx.Track) map[string]bool {
		ids := selected.Get(t)
		set := make(map[string]bool, len(ids))
		for _, id := range ids {
			set[id] = true
		}
		return set
	})
	// Count keys without constructing a deep copy of every candidate on
	// each field edit. Only the save callback needs the full snapshot.
	staged := rx.NewMemo(ctx, func(t *rx.Track) int {
		n := 0
		for key, d := range decisions.Get(t) {
			if _, ok := byID[key]; ok && d.Action != "" {
				n++
			}
		}
		return n
	})
	rx.WatchSync(ctx, func(t *rx.Track) {
		decisions.Get(t)
		confirming.Set(false)
		saveFailed.Set(false)
	})
	currentIndex := func() int {
		if i, ok := byID[active.Peek()]; ok {
			return i
		}
		return -1
	}
	focus := func(i int) {
		if i < 0 || i >= len(o.Items) {
			return
		}
		active.Set(o.Items[i].ID)
		refs[i].Focus()
	}
	move := func(step int) {
		i := currentIndex()
		if i < 0 {
			i = 0
		} else {
			i = (i + step + len(o.Items)) % max(1, len(o.Items))
		}
		focus(i)
	}
	keys := h.OnKeyDown(func(e h.Event) {
		if o.IsDisabled(rx.Untracked()) || e.CtrlKey() || e.MetaKey() || e.AltKey() || e.IsComposing() || len(o.Items) == 0 {
			return
		}
		i := currentIndex()
		switch e.Key() {
		case "ArrowDown":
			if i < len(o.Items)-1 {
				focus(max(0, i+1))
			}
		case "ArrowUp":
			if i > 0 {
				focus(i - 1)
			}
		case "Home":
			focus(0)
		case "End":
			focus(len(o.Items) - 1)
		default:
			return
		}
		e.PreventDefault()
	})
	setField := func(itemID, fieldID, versionID string) {
		if o.IsDisabled(rx.Untracked()) || active.Peek() != itemID {
			return
		}
		decision := decisions.Peek()[itemID]
		if decision.Fields[fieldID] == versionID && decision.Action != ReviewReject {
			return
		}
		// A new choice cannot silently change an explicit Keep or Reject.
		if decision.Action != ReviewMerge {
			decision.Action = ""
		}
		decision.Fields = cloneReviewFields(decision.Fields)
		decision.Fields[fieldID] = versionID
		next := copyReviewDecisions(decisions.Peek())
		next[itemID] = decision
		decisions.Set(next)
	}
	stage := func(action ReviewAction) {
		if o.IsDisabled(rx.Untracked()) || len(o.Items) == 0 {
			return
		}
		next := copyReviewDecisions(decisions.Peek())
		chosen := members.Peek()
		current := active.Peek()
		var changed []ReviewRecord
		for i := range o.Items {
			item := &o.Items[i]
			if item.ID != current && !(chosen[current] && chosen[item.ID]) {
				continue
			}
			decision := next[item.ID]
			if (action == ReviewKeep || action == ReviewMerge) && len(item.Versions) > 0 {
				if action == ReviewKeep {
					decision.Fields = map[string]string{}
				} else {
					decision.Fields = cloneReviewFields(decision.Fields)
				}
				for _, version := range item.Versions {
					for field := range version.Fields {
						if _, chosen := decision.Fields[field]; !chosen {
							decision.Fields[field] = version.ID
						}
					}
					if action == ReviewKeep {
						break
					}
				}
			}
			decision.Action = action
			next[item.ID] = decision
			changed = append(changed, ReviewRecord{Candidate: cloneReviewCandidate(*item), Decision: cloneReviewDecision(decision)})
		}
		decisions.Set(next)
		for _, record := range changed {
			switch action {
			case ReviewKeep:
				if o.OnKeep != nil {
					o.OnKeep(record)
				}
			case ReviewMerge:
				if o.OnMerge != nil {
					o.OnMerge(record)
				}
			case ReviewReject:
				if o.OnReject != nil {
					o.OnReject(record)
				}
			}
		}
		if len(changed) == 0 {
			return
		}
		confirming.Set(false)
		saveFailed.Set(false)
		focus(nextReviewIndex(o.Items, decisions.Peek(), currentIndex()))
	}
	save := func() {
		if o.IsDisabled(rx.Untracked()) || o.OnSave == nil || staged.Peek() == 0 {
			return
		}
		if o.RequireConfirm && !confirming.Peek() {
			confirming.Set(true)
			return
		}
		confirming.Set(false)
		// Preserve unfinished comparisons and keys outside this batch. The
		// host may freely mutate the snapshot, including candidate IDs.
		left := copyReviewDecisions(decisions.Peek())
		for key, d := range left {
			if _, ok := byID[key]; ok && d.Action != "" {
				delete(left, key)
			}
		}
		snapshot := reviewRecords(o.Items, decisions.Peek())
		if !o.OnSave(snapshot) {
			saveFailed.Set(true)
			return
		}
		decisions.Set(left)
		focus(nextReviewIndex(o.Items, left, currentIndex()-1))
	}

	root := append(o.MotionItems(), reviewQueueStyle.Sheet(), h.ID(id), o.SizeAttr(), h.Role("region"))
	label := o.Label
	if !o.AriaLabel.Zero() {
		label = o.AriaLabel
	}
	if !label.Zero() {
		root = append(root, label.Attr(ctx, "aria-label"))
	}
	root = append(root, o.Attrs...)
	rows := []h.Item{reviewQueueList.Sheet(), keys, h.Role("listbox"), h.Aria("multiselectable", "true"), kit.Msg("wg.review.items").Attr(ctx, "aria-label")}
	for i, item := range o.Items {
		i, item := i, item
		rowLabel := item.Label
		if rowLabel.Zero() {
			rowLabel = kit.Lit(item.ID)
		}
		row := []h.Item{reviewQueueRow.Sheet(), h.ID(id + "-row-" + strconv.Itoa(i)), h.Ref(refs[i]), h.Role("option"), h.BindAttr("aria-current", func(t *rx.Track) string {
			if active.Get(t) == item.ID {
				return "true"
			}
			return ""
		}),
			h.BindAttr("aria-selected", func(t *rx.Track) string {
				if members.Get(t)[item.ID] {
					return "true"
				}
				return "false"
			}),
			h.BindAttr("tabindex", func(t *rx.Track) string {
				if active.Get(t) == item.ID {
					return "0"
				}
				return "-1"
			}),
			h.OnFocus(func(h.Event) {
				if !o.IsDisabled(rx.Untracked()) {
					active.Set(item.ID)
				}
			}),
			h.On("click", func(h.Event) {
				if o.IsDisabled(rx.Untracked()) {
					return
				}
				confirming.Set(false)
				active.Set(item.ID)
				toggleReviewSelection(selected, item.ID)
			}),
			h.If(func(t *rx.Track) bool { return decisions.Get(t)[item.ID].Action != "" }, func(context.Context) h.Node {
				return h.Span(reviewQueueField.Sheet(), h.Role("img"), kit.Msg("wg.review.staged").Attr(ctx, "aria-label"), h.T("✓"))
			})}
		rows = append(rows, h.Li(h.Role("presentation"), kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled, Attrs: row}, Variant: kit.Ghost, Label: rowLabel})))
	}
	if len(o.Items) == 0 {
		rows = append(rows, h.Li(h.Role("presentation"), kit.Msg("wg.nodata").Node(ctx)))
	}

	detail := h.Div(reviewQueueCard.Sheet(), feedback.Change(o.Common, active.Get, "fade"), h.Key(active.Get, func(ctx context.Context, key string) h.Node {
		i, ok := byID[key]
		if !ok {
			return h.Fragment()
		}
		item := &o.Items[i]
		label := item.Label
		if label.Zero() {
			label = kit.Lit(item.ID)
		}
		parts := []h.Item{h.H3(label.Node(ctx))}
		if !item.Summary.Zero() {
			parts = append(parts, h.P(item.Summary.Node(ctx)))
		}
		parts = append(parts, h.P(h.Text(func(t *rx.Track) string {
			return reviewQueueCount(ctx, t, "wg.review.changes", reviewChangeCount(item, decisions.Get(t)[item.ID]))
		})))
		fields := reviewFieldIDs(item.Versions)
		for _, field := range fields {
			field := field
			parts = append(parts, h.Div(reviewQueueFields.Sheet(),
				h.Strong(reviewQueueField.Sheet(), h.T(field)),
				reviewValues(ctx, item, field, decisions, setField, o)))
		}
		decisionLabel := func(key string, provided kit.Text) kit.Text {
			if !provided.Zero() {
				return provided
			}
			return kit.Msg(key)
		}
		actions := []h.Item{reviewQueueActions.Sheet(),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id + "-keep", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled}, Variant: kit.Secondary, Label: decisionLabel("wg.review.keep", o.KeepLabel), OnClick: func() { stage(ReviewKeep) }}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id + "-merge", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled}, Variant: kit.Secondary, Label: decisionLabel("wg.review.merge", o.MergeLabel), OnClick: func() { stage(ReviewMerge) }}),
			kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id + "-reject", Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled}, Variant: kit.Danger, Label: decisionLabel("wg.review.reject", o.RejectLabel), OnClick: func() { stage(ReviewReject) }}),
		}
		navigate := func(name string, step int) h.Node {
			common := inner(o.Common)
			common.ID = id + "-" + name
			return kit.Button(ctx, kit.ButtonOpts{Common: common, Variant: kit.Ghost, Label: kit.Msg("wg.review." + name), OnClick: func() { move(step) }})
		}
		parts = append(parts, h.Div(reviewQueueActions.Sheet(), navigate("previous", -1), navigate("skip", 1), navigate("next", 1)))
		parts = append(parts, h.Div(actions...))
		return h.Div(parts...)
	}))
	footer := []h.Item{reviewQueueActions.Sheet()}
	if o.OnSave != nil {
		saveLabel := o.SaveLabel
		if saveLabel.Zero() {
			saveLabel = kit.Msg("wg.review.save")
		}
		confirmLabel := o.ConfirmLabel
		if confirmLabel.Zero() {
			confirmLabel = kit.Msg("wg.review.confirm")
		}
		saveText, confirmText := saveLabel.Getter(ctx), confirmLabel.Getter(ctx)
		footer = append(footer, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{ID: id + "-save", Size: o.Size, SizeFn: o.SizeFn, Disabled: func(t *rx.Track) bool {
			return o.IsDisabled(t) || staged.Get(t) == 0
		}}, Variant: kit.Primary, Label: kit.Fn(func(t *rx.Track) string {
			if confirming.Get(t) {
				return confirmText(t)
			}
			return saveText(t)
		}), OnClick: save}))
	}
	if o.OnUndo != nil {
		undoLabel := o.UndoLabel
		if undoLabel.Zero() {
			undoLabel = kit.Msg("wg.review.undo")
		}
		footer = append(footer, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: o.Size, SizeFn: o.SizeFn, Disabled: o.Disabled}, Variant: kit.Ghost, Label: undoLabel, OnClick: o.OnUndo}))
	}
	if !o.SaveError.Zero() {
		footer = append(footer, h.If(saveFailed.Get, func(ctx context.Context) h.Node {
			return h.P(reviewQueueError.Sheet(), h.Role("alert"), o.SaveError.Node(ctx))
		}))
	}
	footer = append(footer, h.If(func(t *rx.Track) bool { return o.AnnounceChanges && staged.Get(t) > 0 }, func(context.Context) h.Node {
		return h.Span(h.Aria("live", "polite"), h.Aria("atomic", "true"), h.Text(func(t *rx.Track) string {
			return reviewQueueCount(ctx, t, "wg.review.staged-count", staged.Get(t))
		}))
	}))
	root = append(root, h.Ul(rows...), detail, h.Div(footer...))
	return o.Themed(h.Div(root...), true)
}

var reviewQueueError = ds.Lazy{Build: func() css.Sheet { return css.Style(css.Decls("color: var(--fw-rose-hi); overflow-wrap: anywhere")) }}

func reviewQueueCount(ctx context.Context, t *rx.Track, key string, count int) string {
	return kit.Msg(key, i18n.Str("n", strconv.Itoa(count))).Getter(ctx)(t)
}

func firstReviewID(items []ReviewCandidate) string {
	if len(items) > 0 {
		return items[0].ID
	}
	return ""
}

func (o ReviewQueueOpts) problems() []string {
	var problems []string
	ids := make([]string, 0, len(o.Items))
	for _, item := range o.Items {
		ids = append(ids, item.ID)
		versionIDs := make([]string, 0, len(item.Versions))
		for _, version := range item.Versions {
			versionIDs = append(versionIDs, version.ID)
		}
		for _, problem := range duplicated("version in candidate "+item.ID, versionIDs) {
			problems = append(problems, problem)
		}
	}
	return append(problems, duplicated("review candidate", ids)...)
}

func reviewFieldIDs(versions []ReviewVersion) []string {
	seen := map[string]bool{}
	var out []string
	for _, version := range versions {
		for field := range version.Fields {
			if !seen[field] {
				seen[field] = true
				out = append(out, field)
			}
		}
	}
	slices.Sort(out)
	return out
}
func cloneReviewFields(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}
func cloneReviewDecision(in ReviewDecision) ReviewDecision {
	in.Fields = cloneReviewFields(in.Fields)
	return in
}
func cloneReviewCandidate(in ReviewCandidate) ReviewCandidate {
	in.Versions = slices.Clone(in.Versions)
	for i := range in.Versions {
		in.Versions[i].Fields = cloneReviewFields(in.Versions[i].Fields)
	}
	return in
}

// Copy the map on write. Only the modified entry needs a new Fields map.
func copyReviewDecisions(in map[string]ReviewDecision) map[string]ReviewDecision {
	out := make(map[string]ReviewDecision, len(in))
	maps.Copy(out, in)
	return out
}

func reviewDecisionsEqual(a, b map[string]ReviewDecision) bool {
	if len(a) != len(b) {
		return false
	}
	for id, decision := range a {
		other, ok := b[id]
		if !ok || decision.Action != other.Action || !maps.Equal(decision.Fields, other.Fields) {
			return false
		}
	}
	return true
}
func reviewRecords(items []ReviewCandidate, decisions map[string]ReviewDecision) []ReviewRecord {
	var out []ReviewRecord
	for _, item := range items {
		if decision, ok := decisions[item.ID]; ok && decision.Action != "" {
			out = append(out, ReviewRecord{Candidate: cloneReviewCandidate(item), Decision: cloneReviewDecision(decision)})
		}
	}
	return out
}
func nextReviewIndex(items []ReviewCandidate, decisions map[string]ReviewDecision, from int) int {
	for step := 1; step <= len(items); step++ {
		i := (from + step + len(items)) % max(1, len(items))
		if decisions[items[i].ID].Action == "" {
			return i
		}
	}
	if len(items) == 0 {
		return -1
	}
	return min(from, len(items)-1)
}
func toggleReviewSelection(selected *rx.Signal[[]string], id string) {
	ids := slices.Clone(selected.Peek())
	if slices.Contains(ids, id) {
		ids = slices.DeleteFunc(ids, func(value string) bool { return value == id })
	} else {
		ids = append(ids, id)
	}
	selected.Set(ids)
}
func reviewChangeCount(item *ReviewCandidate, decision ReviewDecision) int {
	if len(item.Versions) == 0 {
		return 0
	}
	count := 0
	for field, versionID := range decision.Fields {
		for _, version := range item.Versions {
			if version.ID == versionID && version.Fields[field] != item.Versions[0].Fields[field] {
				count++
				break
			}
		}
	}
	return count
}

func reviewValues(ctx context.Context, item *ReviewCandidate, field string, decisions *rx.Signal[map[string]ReviewDecision], setField func(string, string, string), o ReviewQueueOpts) h.Node {
	cells := []h.Item{reviewQueueActions.Sheet()}
	for _, version := range item.Versions {
		version := version
		label := version.Label
		if label.Zero() {
			label = kit.Lit(version.ID)
		}
		resolvedLabel := label.Getter(ctx)
		value, available := version.Fields[field]
		if !available {
			continue
		}
		display := kit.Lit(value)
		if o.FormatValue != nil {
			display = o.FormatValue(field, value)
		}
		formatted := display.Getter(ctx)
		cells = append(cells, kit.Button(ctx, kit.ButtonOpts{Common: kit.Common{Size: kit.SizeSm, Disabled: o.Disabled, AriaLabel: kit.Fn(func(t *rx.Track) string {
			name := kit.Msg("wg.review.source", i18n.Str("source", resolvedLabel(t)), i18n.Str("field", field)).Getter(ctx)(t)
			if o.AnnounceChanges {
				name += ": " + formatted(t)
			}
			return name
		}), Attrs: []h.Item{reviewQueueField.Sheet()}}, Variant: kit.Ghost,
			Pressed: func(t *rx.Track) bool { return decisions.Get(t)[item.ID].Fields[field] == version.ID }, Label: kit.Fn(func(t *rx.Track) string { return resolvedLabel(t) + ": " + formatted(t) }),
			OnClick: func() { setField(item.ID, field, version.ID) }}))
	}
	return h.Div(cells...)
}
