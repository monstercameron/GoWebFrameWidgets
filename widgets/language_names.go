package widgets

import "strings"

// autonyms are the names languages give themselves, keyed by the lower-case
// language subtag. A switch shows these, so a visitor finds their own language
// without reading the current one.
var autonyms = map[string]string{
	"ar": "العربية", "bg": "Български", "bn": "বাংলা", "ca": "Català", "cs": "Čeština",
	"da": "Dansk", "de": "Deutsch", "el": "Ελληνικά", "en": "English", "es": "Español",
	"fa": "فارسی", "fi": "Suomi", "fr": "Français", "he": "עברית", "hi": "हिन्दी",
	"hu": "Magyar", "id": "Bahasa Indonesia", "it": "Italiano", "ja": "日本語", "ko": "한국어",
	"ms": "Bahasa Melayu", "nb": "Norsk bokmål", "nl": "Nederlands", "pl": "Polski", "pt": "Português",
	"ro": "Română", "ru": "Русский", "sk": "Slovenčina", "sv": "Svenska", "sw": "Kiswahili",
	"th": "ไทย", "tr": "Türkçe", "uk": "Українська", "ur": "اردو", "vi": "Tiếng Việt", "zh": "中文",
}

// autonym returns the name of a locale tag in its own language, and the tag
// that language is written in. A name in names wins. Otherwise the tag's
// language is looked up, then its base language (es-MX is Español), and a tag
// the table does not know is its own name.
func autonym(tag string, names map[string]string) (name, lang string) {
	if n, ok := names[tag]; ok {
		return n, tag
	}
	key := strings.ToLower(tag)
	if n, ok := autonyms[key]; ok {
		return n, tag
	}
	if base, _, ok := strings.Cut(key, "-"); ok {
		if n, ok := autonyms[base]; ok {
			return n, base
		}
	}
	return tag, tag
}

// shortCode is the code a compact switch shows: the base language in capitals,
// so es-MX shows ES.
func shortCode(tag string) string {
	base, _, _ := strings.Cut(tag, "-")
	return strings.ToUpper(base)
}
