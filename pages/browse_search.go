package pages

import (
	"slices"
	"strings"
	"unicode"
)

// This file is the pure part of the workbench search: it folds text, builds
// what each component can be found by and decides which components a query
// and a category leave on the page. It touches no page state, so a table test
// covers it.

// accentLess maps the accented Latin letters of the supported languages to
// the plain letter, so "busqueda" finds "búsqueda".
var accentLess = []struct {
	from string
	to   byte
}{
	{"àáâãäåā", 'a'}, {"ç", 'c'}, {"èéêëē", 'e'}, {"ìíîïī", 'i'}, {"ñ", 'n'},
	{"òóôõöō", 'o'}, {"ùúûüū", 'u'}, {"ýÿ", 'y'},
}

// fold lower-cases s and drops accents, so a search ignores both. Arabic
// vowel marks and the stretching mark are dropped and the alef forms become
// the bare alef.
func fold(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		r = unicode.ToLower(r)
		switch {
		case r < 0x80:
			b.WriteRune(r)
		case r >= 0x064B && r <= 0x065F, r == 0x0670, r == 0x0640:
			// Arabic marks carry no letter.
		case r == 0x0622, r == 0x0623, r == 0x0625, r == 0x0671:
			b.WriteRune(0x0627)
		default:
			plain := r
			for _, a := range accentLess {
				if strings.ContainsRune(a.from, r) {
					plain = rune(a.to)
					break
				}
			}
			b.WriteRune(plain)
		}
	}
	return b.String()
}

// queryWords splits a query into the folded words that must all match.
func queryWords(query string) []string { return strings.Fields(fold(query)) }

// searchDoc is everything a component can be found by: its names and the Go
// names of its options, folded and separated by NUL so that a word never
// matches across two of them.
type searchDoc string

func newSearchDoc(terms []string) searchDoc {
	seen := make(map[string]bool, len(terms))
	var b strings.Builder
	for _, t := range terms {
		t = fold(strings.TrimSpace(t))
		if t == "" || seen[t] {
			continue
		}
		seen[t] = true
		b.WriteString(t)
		b.WriteByte(0)
	}
	return searchDoc(b.String())
}

// optionNames splits the name column of an API row, which may list several
// options ("OnClick, OnDblClick") or a path ("Events.OnKeyDown").
func optionNames(name string) []string {
	parts := strings.FieldsFunc(name, func(r rune) bool { return r == ',' || r == '.' || r == ' ' })
	return append(parts, name)
}

// labTerms lists what a lab can be found by, apart from its category label,
// which depends on the language: its name, id, constructor, category, every
// option field of its API table and every parameter it offers.
func labTerms(l *lab, ctor string) []string {
	terms := []string{l.name, l.id, ctor, l.category}
	for _, row := range controlRef[l.id] {
		terms = append(terms, optionNames(row.Name)...)
	}
	for _, row := range commonRef {
		terms = append(terms, optionNames(row.Name)...)
	}
	for _, p := range l.params {
		terms = append(terms, p.key, p.label)
	}
	return terms
}

// browseItem is one component on a workbench page.
type browseItem struct {
	lab  *lab
	ctor string
	doc  searchDoc
}

// matches reports whether every word is found in the component's terms or in
// its category label (already folded, in the page's language).
func (it browseItem) matches(words []string, kindLabel string) bool {
	if len(words) == 0 {
		return true
	}
	hay := string(it.doc) + kindLabel
	for _, w := range words {
		if !strings.Contains(hay, w) {
			return false
		}
	}
	return true
}

// filterItems returns one byte for each item: '1' while the query and the
// category leave it on the page and '0' when they hide it. The category "all"
// leaves every category; kindLabel gives a category's name in the page's
// language.
func filterItems(items []browseItem, query, kind string, kindLabel func(kind string) string) string {
	words := queryWords(query)
	labels := map[string]string{}
	out := make([]byte, len(items))
	for i, it := range items {
		out[i] = '0'
		if kind != "all" && it.lab.category != kind {
			continue
		}
		label, ok := labels[it.lab.category]
		if !ok {
			label = fold(kindLabel(it.lab.category))
			labels[it.lab.category] = label
		}
		if it.matches(words, label) {
			out[i] = '1'
		}
	}
	return string(out)
}

// kindOrAll is raw when it names one of the page's categories, else "all".
func kindOrAll(kinds []string, raw string) string {
	if slices.Contains(kinds, raw) {
		return raw
	}
	return "all"
}

// queryEscape percent-encodes s for a URL query value.
func queryEscape(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_', c == '.', c == '~':
			b.WriteByte(c)
		default:
			b.WriteByte('%')
			b.WriteByte(hex[c>>4])
			b.WriteByte(hex[c&15])
		}
	}
	return b.String()
}

// browseRawQuery is the URL query that holds a search and a category: q and
// kind, each left out while empty or "all".
func browseRawQuery(q, kind string) string {
	var parts []string
	if q = strings.TrimSpace(q); q != "" {
		parts = append(parts, "q="+queryEscape(q))
	}
	if kind != "" && kind != "all" {
		parts = append(parts, "kind="+queryEscape(kind))
	}
	return strings.Join(parts, "&")
}
