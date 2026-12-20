package pages

var avatarGroupRef = []refRow{
	{"Label", "kit.Text", "required", "Accessible name for the people and picker.", "label"},
	{"Members", "[]widgets.AvatarMember", "none", "Synthetic or application-owned people with ID, Name, Src and optional status.", "members"},
	{"MaxVisible", "int", "4", "Maximum number of visible portraits; zero uses four.", "maxVisible"},
	{"Overlap", "bool", "false", "Overlap portraits using a stock spacing token.", "overlap"},
	{"Gap", "widgets.Gap", "GapMD", "Space between portraits when overlap is off.", "gap"},
	{"Summary", "kit.Text", "none", "Static summary rendered inside the picker trigger.", "summary"},
	{"Unassigned", "func(context.Context) h.Node", "nil", "Optional unassigned-member slot.", "unassigned"},
	{"MemberPopover", "bool", "false", "Wrap the compact group in a keyboard-operable member-list popover.", "memberPopover"},
	{"OnOpenChange", "func(bool)", "nil", "The member picker opened or closed.", "onOpenChange"},
}
