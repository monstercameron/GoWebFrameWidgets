package pages

// The API table of the language switch.

var languageSwitchRef = []refRow{
	{"Locales", "[]string", "nil", "The locale tags to offer, in order: at least two, each once, and the current locale among them.", "locales"},
	{"Href", "func(locale string) string", "nil", "The same page in that locale, a path in this app or a full URL. Unset, the choice switches the page's language in place.", "href"},
	{"Variant", "widgets.LanguageVariant", "LanguageLinks", "LanguageLinks, a list of links (buttons without Href); LanguageMenu, the current language on a button that opens the locales; LanguageSelect, a native select.", "variant"},
	{"Names", "map[string]string", "nil", "The name of a locale tag, keyed by the tag, over the built-in names: a language's own name, such as Español for es. A tag the table does not know shows as itself.", ""},
	{"Label", "kit.Text", `"Language"`, "Names the group: the landmark of the list, or the field of a select.", "label"},
	{"Compact", "bool", "false", "Shows the short code (ES) on screen. The spoken name stays the full name with the code after it. A select ignores it.", "compact"},
	{"OnChange", "func(locale string)", "nil", "The visitor chose a locale, before any navigation.", "onChange"},
}
