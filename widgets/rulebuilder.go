package widgets

import (
	"context"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/css"
	"github.com/monstercameron/GoWebFrameWerks/h"
	"github.com/monstercameron/GoWebFrameWerks/rx"

	"github.com/monstercameron/GoWebFrameWidgets/ds"
	"github.com/monstercameron/GoWebFrameWidgets/internal/feedback"
	"github.com/monstercameron/GoWebFrameWidgets/kit"
)

// RuleFieldKind determines which operators and operand editor a field uses.
type RuleFieldKind uint8

const (
	// RuleText compares a textual value.
	RuleText RuleFieldKind = iota
	// RuleAmount compares a finite numeric value.
	RuleAmount
	// RuleDate compares a YYYY-MM-DD date.
	RuleDate
	// RuleBoolean compares a true or false value.
	RuleBoolean
)

// RuleOperator is a field-compatible condition operation.
type RuleOperator string

const (
	// RuleEqual requires equal typed operands.
	RuleEqual RuleOperator = "eq"
	// RuleNotEqual requires different typed operands.
	RuleNotEqual RuleOperator = "ne"
	// RuleContains matches a substring in text fields.
	RuleContains RuleOperator = "contains"
	// RuleGreater requires a larger amount.
	RuleGreater RuleOperator = "gt"
	// RuleLess requires a smaller amount.
	RuleLess RuleOperator = "lt"
	// RuleOnOrAfter requires a date on or after the operand.
	RuleOnOrAfter RuleOperator = "on-or-after"
	// RuleOnOrBefore requires a date on or before the operand.
	RuleOnOrBefore RuleOperator = "on-or-before"
)

// RuleField describes a field available to the condition editor.
type RuleField struct {
	ID    string
	Label kit.Text
	Kind  RuleFieldKind
}

// RuleCondition is a typed comparison in the draft's all/any condition group.
// Value is text only while editing; validation parses it according to the field.
type RuleCondition struct {
	Field    string
	Operator RuleOperator
	Value    string
}

// RuleJoin selects whether every or at least one condition must match.
type RuleJoin uint8

const (
	// RuleAll requires every condition to match.
	RuleAll RuleJoin = iota
	// RuleAny requires at least one condition to match.
	RuleAny
)

// RuleActionSpec describes one selectable action type.
type RuleActionSpec struct {
	ID    string
	Label kit.Text
}

// RuleAction is an ordered action in an inert rule draft.
type RuleAction struct {
	Type  string
	Value string
}

// RuleDraft is editable automation data; it does not execute a workflow.
type RuleDraft struct {
	Trigger    string
	Join       RuleJoin
	Conditions []RuleCondition
	Effects    []RuleAction
}

// RuleIssue identifies a draft field with an invalid or incomplete value.
type RuleIssue struct {
	Path    string
	Message kit.Text
}

// RuleBuilderOpts configures the inert rule editor and its explicit actions.
type RuleBuilderOpts struct {
	kit.Common
	Label       kit.Text
	Fields      []RuleField
	Triggers    []kit.Option
	ActionTypes []RuleActionSpec
	Value       *rx.Signal[RuleDraft]
	TestLabel   kit.Text
	ApplyLabel  kit.Text
	CancelLabel kit.Text
	Validate    func(RuleDraft) []RuleIssue
	OnTest      func(RuleDraft)
	OnApply     func(RuleDraft)
	OnCancel    func()
}

var ruleBuilderStyle = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-direction: column; gap: var(--fw-space-sm); width: 100%; max-width: 100%; min-width: 0"))
}}
var ruleBuilderRow = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("display: flex; flex-wrap: wrap; align-items: end; gap: var(--fw-space-xs); min-width: 0; padding: var(--fw-space-sm); border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm)"))
}}
var ruleBuilderPreview = ds.Lazy{Build: func() css.Sheet {
	return css.Style(css.Decls("min-width: 0; overflow-wrap: anywhere; padding: var(--fw-space-sm); background: var(--fw-surface-alt); border: var(--fw-line-subtle); border-radius: var(--fw-radius-sm)"))
}}

// RuleBuilder edits a draft. Test and Apply receive validated snapshots only
// after their corresponding button is activated; rendering and previewing are inert.
func RuleBuilder(ctx context.Context, o RuleBuilderOpts) h.Node {
	value := o.Value
	if value == nil {
		value = rx.NewEqual(RuleDraft{}, ruleDraftEqual)
	}
	initial := cloneRuleDraft(value.Peek())
	draft := rx.NewEqual(initial, ruleDraftEqual)
	if len(initial.Conditions) == 0 && len(o.Fields) > 0 {
		initial.Conditions = []RuleCondition{{Field: o.Fields[0].ID, Operator: firstRuleOperator(o.Fields[0].Kind)}}
		draft.Set(initial)
	}
	set := func(next RuleDraft) {
		next = cloneRuleDraft(next)
		draft.Set(next)
		value.Set(next)
	}
	validate := func(d RuleDraft) []RuleIssue {
		issues := ValidateRuleDraft(d, o.Fields, o.Triggers, o.ActionTypes)
		if o.Validate != nil {
			issues = append(issues, o.Validate(cloneRuleDraft(d))...)
		}
		return issues
	}
	testLabel, applyLabel, cancelLabel := o.TestLabel, o.ApplyLabel, o.CancelLabel
	if testLabel.Zero() {
		testLabel = kit.Msg("wg.rule.test")
	}
	if applyLabel.Zero() {
		applyLabel = kit.Msg("wg.rule.apply")
	}
	if cancelLabel.Zero() {
		cancelLabel = kit.Msg("wg.rule.cancel")
	}
	fieldOptions := make([]kit.Option, 0, len(o.Fields))
	for _, f := range o.Fields {
		fieldOptions = append(fieldOptions, kit.Option{Value: f.ID, Label: f.Label})
	}
	join := rx.New(strconv.Itoa(int(draft.Peek().Join)))
	joinSelect := kit.Select(ctx, kit.SelectOpts{Common: smaller(o.Common), Label: kit.Msg("wg.rule.join"), Value: join,
		Options: []kit.Option{{Value: "0", Label: kit.Msg("wg.rule.all")}, {Value: "1", Label: kit.Msg("wg.rule.any")}},
		OnChange: func(s string) {
			n, _ := strconv.Atoi(s)
			d := cloneRuleDraft(draft.Peek())
			d.Join = RuleJoin(n)
			set(d)
		}})
	trigger := rx.New(draft.Peek().Trigger)
	triggerSelect := kit.Select(ctx, kit.SelectOpts{Common: smaller(o.Common), Label: kit.Msg("wg.rule.trigger"), Value: trigger, Options: o.Triggers,
		OnChange: func(s string) { d := cloneRuleDraft(draft.Peek()); d.Trigger = s; set(d) }})
	conditionNode := func(ctx context.Context, row rx.Read[ruleConditionRow], _ rx.Read[int]) h.Node {
		item := row.Peek()
		i, cond := item.index, item.condition
		field := ruleField(o.Fields, cond.Field)
		ops := ruleOperatorOptions(field.Kind)
		fval := rx.New(cond.Field)
		opval := rx.New(string(cond.Operator))
		vval := rx.New(cond.Value)
		rx.WatchSync(ctx, func(t *rx.Track) {
			next := row.Get(t).condition
			opval.Set(string(next.Operator))
			vval.Set(next.Value)
		})
		fieldSelect := kit.Select(ctx, kit.SelectOpts{Common: smaller(o.Common), Label: kit.Msg("wg.rule.field"), Value: fval, Options: fieldOptions,
			OnChange: func(s string) {
				nextField := ruleField(o.Fields, s)
				d := cloneRuleDraft(draft.Peek())
				d.Conditions[i] = RuleCondition{Field: s, Operator: firstRuleOperator(nextField.Kind)}
				set(d)
			}})
		operatorSelect := kit.Select(ctx, kit.SelectOpts{Common: smaller(o.Common), Label: kit.Msg("wg.rule.operator"), Value: opval, Options: ops,
			OnChange: func(s string) { d := cloneRuleDraft(draft.Peek()); d.Conditions[i].Operator = RuleOperator(s); set(d) }})
		var operand h.Node
		changed := func(s string) { d := cloneRuleDraft(draft.Peek()); d.Conditions[i].Value = s; set(d) }
		switch field.Kind {
		case RuleAmount:
			operand = kit.NumberField(ctx, kit.NumberFieldOpts{Common: smaller(o.Common), Label: kit.Msg("wg.rule.value"), RawValue: vval, OnInput: changed})
		case RuleDate:
			operand = kit.DateField(ctx, kit.DateFieldOpts{Common: smaller(o.Common), Label: kit.Msg("wg.rule.value"), Value: vval, Kind: kit.DateDay, OnChange: changed})
		case RuleBoolean:
			operand = kit.Select(ctx, kit.SelectOpts{Common: smaller(o.Common), Label: kit.Msg("wg.rule.value"), Value: vval,
				Options: []kit.Option{{Value: "true", Label: kit.Msg("wg.rule.true")}, {Value: "false", Label: kit.Msg("wg.rule.false")}}, OnChange: changed})
		default:
			operand = kit.TextField(ctx, kit.TextFieldOpts{Common: smaller(o.Common), Label: kit.Msg("wg.rule.value"), Value: vval, OnChange: changed})
		}
		remove := kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: kit.Msg("wg.rule.removecondition"), OnClick: func() {
			d := cloneRuleDraft(draft.Peek())
			if i >= 0 && i < len(d.Conditions) {
				d.Conditions = append(d.Conditions[:i], d.Conditions[i+1:]...)
				set(d)
			}
		}})
		return h.Div(ruleBuilderRow.Sheet(), fieldSelect, operatorSelect, operand, remove)
	}
	// A new field can change the operand widget and valid operators.
	// Keep keystrokes on the same field in the existing control.
	conditionNodes := h.ForSlice(func(t *rx.Track) []ruleConditionRow { return ruleConditionRows(draft.Get(t).Conditions) }, func(item ruleConditionRow) string { return strconv.Itoa(item.index) + ":" + item.condition.Field }, func(a, b ruleConditionRow) bool { return a == b }, conditionNode)
	addCondition := kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Secondary, Label: kit.Msg("wg.rule.addcondition"), OnClick: func() {
		d := cloneRuleDraft(draft.Peek())
		f := RuleField{}
		if len(o.Fields) > 0 {
			f = o.Fields[0]
		}
		d.Conditions = append(d.Conditions, RuleCondition{Field: f.ID, Operator: firstRuleOperator(f.Kind)})
		set(d)
	}})
	addAction := kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Secondary, Label: kit.Msg("wg.rule.addaction"), OnClick: func() {
		if len(o.ActionTypes) == 0 {
			return
		}
		d := cloneRuleDraft(draft.Peek())
		d.Effects = append(d.Effects, RuleAction{Type: o.ActionTypes[0].ID})
		set(d)
	}})
	actionNode := func(rowCtx context.Context, current rx.Read[ruleActionRow], _ rx.Read[int]) h.Node {
		row := current.Peek()
		i, action := row.index, row.action
		selected := rx.New(action.Type)
		text := rx.New(action.Value)
		rx.WatchSync(rowCtx, func(t *rx.Track) {
			next := current.Get(t).action
			selected.Set(next.Type)
			text.Set(next.Value)
		})
		selectNode := kit.Select(rowCtx, kit.SelectOpts{Common: smaller(o.Common), Label: kit.Msg("wg.rule.action"), Value: selected, Options: ruleActionOptions(o.ActionTypes), OnChange: func(s string) { n := cloneRuleDraft(draft.Peek()); n.Effects[i].Type = s; set(n) }})
		valueNode := kit.TextField(rowCtx, kit.TextFieldOpts{Common: smaller(o.Common), Label: kit.Msg("wg.rule.actionvalue"), Value: text, OnChange: func(s string) { n := cloneRuleDraft(draft.Peek()); n.Effects[i].Value = s; set(n) }})
		up := kit.Button(rowCtx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: kit.Msg("wg.rule.moveup"), OnClick: func() { moveRuleAction(draft, set, i, -1) }})
		down := kit.Button(rowCtx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: kit.Msg("wg.rule.movedown"), OnClick: func() { moveRuleAction(draft, set, i, 1) }})
		remove := kit.Button(rowCtx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: kit.Msg("wg.rule.removeaction"), OnClick: func() {
			n := cloneRuleDraft(draft.Peek())
			if i < len(n.Effects) {
				n.Effects = append(n.Effects[:i], n.Effects[i+1:]...)
				set(n)
			}
		}})
		return h.Div(ruleBuilderRow.Sheet(), selectNode, valueNode, up, down, remove)
	}
	actionNodes := h.ForSlice(func(t *rx.Track) []ruleActionRow { return ruleActionRows(draft.Get(t).Effects) }, func(row ruleActionRow) int { return row.index }, func(a, b ruleActionRow) bool { return a == b }, actionNode)
	preview := h.P(ruleBuilderPreview.Sheet(), h.Role("status"), h.Text(func(t *rx.Track) string { return ruleSummary(ctx, draft.Get(t), o.Fields, o.ActionTypes) }))
	issues := rx.NewEqual([]RuleIssue{}, ruleIssuesEqual)
	validateButton := kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Secondary, Label: testLabel, OnClick: func() {
		d := cloneRuleDraft(draft.Peek())
		issues.Set(validate(d))
		if len(issues.Peek()) == 0 && o.OnTest != nil {
			o.OnTest(d)
		}
	}})
	applyButton := kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Primary, Label: applyLabel, OnClick: func() {
		d := cloneRuleDraft(draft.Peek())
		issues.Set(validate(d))
		if len(issues.Peek()) == 0 && o.OnApply != nil {
			o.OnApply(d)
		}
	}})
	cancelButton := kit.Button(ctx, kit.ButtonOpts{Common: smaller(o.Common), Variant: kit.Ghost, Label: cancelLabel, OnClick: func() {
		issues.Set(nil)
		set(restoreRuleDraft(initial))
		trigger.Set(initial.Trigger)
		join.Set(strconv.Itoa(int(initial.Join)))
		if o.OnCancel != nil {
			o.OnCancel()
		}
	}})
	root := append(o.MotionItems(), ruleBuilderStyle.Sheet(), feedback.Enter(o.Common, func(t *rx.Track) bool { return len(issues.Get(t)) > 0 }, "fade"), o.SizeAttr(), h.ID(o.ElementID(ctx, "rule")), h.Role("group"))
	root = append(root, o.Attrs...)
	if !o.Label.Zero() {
		root = append(root, o.Label.Attr(ctx, "aria-label"))
		root = append(root, h.P(o.Label.Node(ctx)))
	} else if !o.AriaLabel.Zero() {
		root = append(root, o.AriaLabel.Attr(ctx, "aria-label"))
	}
	if !o.Description.Zero() {
		root = append(root, h.P(o.Description.Node(ctx)))
	}
	root = append(root, triggerSelect, joinSelect, conditionNodes, addCondition, actionNodes, addAction, preview,
		h.Div(h.Aria("live", "polite"), h.Text(func(t *rx.Track) string {
			list := issues.Get(t)
			if len(list) == 0 {
				return ""
			}
			return list[0].Message.Resolve(ctx)
		})), h.Div(ds.RowWrap, validateButton, applyButton, cancelButton))
	return o.Themed(h.Div(root...), true)
}

// ValidateRuleDraft checks field/operator/value compatibility and action IDs.
func ValidateRuleDraft(d RuleDraft, fields []RuleField, triggers []kit.Option, actions []RuleActionSpec) []RuleIssue {
	issues := make([]RuleIssue, 0)
	if len(triggers) > 0 && !hasRuleOption(triggers, d.Trigger) {
		issues = append(issues, RuleIssue{Path: "trigger", Message: kit.Msg("wg.rule.invalidtrigger")})
	}
	for i, c := range d.Conditions {
		path := "conditions[" + strconv.Itoa(i) + "]"
		f := ruleField(fields, c.Field)
		if f.ID == "" {
			issues = append(issues, RuleIssue{Path: path + ".field", Message: kit.Msg("wg.rule.invalidfield")})
			continue
		}
		if !ruleOperatorAllowed(f.Kind, c.Operator) {
			issues = append(issues, RuleIssue{Path: path + ".operator", Message: kit.Msg("wg.rule.invalidoperator")})
			continue
		}
		if !ruleValueValid(f.Kind, c.Value) {
			issues = append(issues, RuleIssue{Path: path + ".value", Message: kit.Msg("wg.rule.invalidvalue")})
		}
	}
	for i, a := range d.Effects {
		if !hasRuleAction(actions, a.Type) {
			issues = append(issues, RuleIssue{Path: "actions[" + strconv.Itoa(i) + "].type", Message: kit.Msg("wg.rule.invalidaction")})
		}
	}
	return issues
}

func cloneRuleDraft(d RuleDraft) RuleDraft {
	d.Conditions = append([]RuleCondition(nil), d.Conditions...)
	d.Effects = append([]RuleAction(nil), d.Effects...)
	return d
}

func ruleDraftEqual(a, b RuleDraft) bool {
	if a.Trigger != b.Trigger || a.Join != b.Join || len(a.Conditions) != len(b.Conditions) || len(a.Effects) != len(b.Effects) {
		return false
	}
	for i := range a.Conditions {
		if a.Conditions[i] != b.Conditions[i] {
			return false
		}
	}
	for i := range a.Effects {
		if a.Effects[i] != b.Effects[i] {
			return false
		}
	}
	return true
}

func ruleIssuesEqual(a, b []RuleIssue) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Path != b[i].Path {
			return false
		}
	}
	return true
}

func restoreRuleDraft(initial RuleDraft) RuleDraft { return cloneRuleDraft(initial) }

type ruleConditionRow struct {
	index     int
	condition RuleCondition
}

type ruleActionRow struct {
	index  int
	action RuleAction
}

func ruleActionRows(actions []RuleAction) []ruleActionRow {
	rows := make([]ruleActionRow, len(actions))
	for i, action := range actions {
		rows[i] = ruleActionRow{i, action}
	}
	return rows
}

func ruleConditionRows(conditions []RuleCondition) []ruleConditionRow {
	rows := make([]ruleConditionRow, len(conditions))
	for i, c := range conditions {
		rows[i] = ruleConditionRow{i, c}
	}
	return rows
}
func ruleField(fields []RuleField, id string) RuleField {
	for _, f := range fields {
		if f.ID == id {
			return f
		}
	}
	return RuleField{}
}
func ruleOperatorAllowed(k RuleFieldKind, op RuleOperator) bool {
	for _, o := range ruleOperatorOptions(k) {
		if o.Value == string(op) {
			return true
		}
	}
	return false
}
func firstRuleOperator(k RuleFieldKind) RuleOperator {
	switch k {
	case RuleAmount:
		return RuleGreater
	case RuleDate:
		return RuleOnOrAfter
	default:
		return RuleEqual
	}
}
func ruleOperatorOptions(k RuleFieldKind) []kit.Option {
	keys := []RuleOperator{RuleEqual, RuleNotEqual}
	if k == RuleText {
		keys = append(keys, RuleContains)
	}
	if k == RuleAmount {
		keys = append(keys, RuleGreater, RuleLess)
	}
	if k == RuleDate {
		keys = append(keys, RuleOnOrAfter, RuleOnOrBefore)
	}
	out := make([]kit.Option, 0, len(keys))
	for _, op := range keys {
		key := "wg.rule.op." + string(op)
		out = append(out, kit.Option{Value: string(op), Label: kit.Msg(key)})
	}
	return out
}
func ruleValueValid(k RuleFieldKind, v string) bool {
	switch k {
	case RuleAmount:
		n, e := strconv.ParseFloat(v, 64)
		return e == nil && !math.IsNaN(n) && !math.IsInf(n, 0)
	case RuleDate:
		_, e := time.Parse("2006-01-02", v)
		return e == nil
	case RuleBoolean:
		return v == "true" || v == "false"
	default:
		return strings.TrimSpace(v) != ""
	}
}
func ruleActionOptions(actions []RuleActionSpec) []kit.Option {
	out := make([]kit.Option, 0, len(actions))
	for _, a := range actions {
		out = append(out, kit.Option{Value: a.ID, Label: a.Label})
	}
	return out
}
func hasRuleAction(actions []RuleActionSpec, id string) bool {
	for _, a := range actions {
		if a.ID == id {
			return true
		}
	}
	return false
}
func hasRuleOption(options []kit.Option, id string) bool {
	for _, o := range options {
		if o.Value == id {
			return true
		}
	}
	return false
}
func moveRuleAction(draft *rx.Signal[RuleDraft], set func(RuleDraft), i, delta int) {
	d := cloneRuleDraft(draft.Peek())
	j := i + delta
	if i < 0 || i >= len(d.Effects) || j < 0 || j >= len(d.Effects) {
		return
	}
	d.Effects[i], d.Effects[j] = d.Effects[j], d.Effects[i]
	set(d)
}
func ruleSummary(ctx context.Context, d RuleDraft, fields []RuleField, actions []RuleActionSpec) string {
	parts := make([]string, 0, len(d.Conditions))
	for _, c := range d.Conditions {
		f := ruleField(fields, c.Field)
		parts = append(parts, f.Label.Resolve(ctx)+" "+kit.Msg("wg.rule.op."+string(c.Operator)).Resolve(ctx)+" "+c.Value)
	}
	join := " all "
	if d.Join == RuleAny {
		join = " any "
	}
	out := strings.Join(parts, join)
	if out == "" {
		out = "—"
	}
	if len(d.Effects) > 0 {
		out += " → "
		for i, a := range d.Effects {
			if i > 0 {
				out += ", "
			}
			for _, spec := range actions {
				if spec.ID == a.Type {
					out += spec.Label.Resolve(ctx)
					break
				}
			}
			if a.Value != "" {
				out += " (" + a.Value + ")"
			}
		}
	}
	return out
}
