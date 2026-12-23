// Package all is the catalogue of the glyph package: every symbol, grouped by
// category, with the lookups that pickers and docs use. Import it where the
// catalogue is needed. It refers to every symbol, so a program that imports it
// carries all of them; a program that does not carries only the symbols it
// names.
package all

import (
	"slices"

	"github.com/monstercameron/GoWebFrameWerks/css"

	"github.com/monstercameron/GoWebFrameWidgets/widgets/glyph"
)

// Categories lists every category in catalogue order.
var Categories = glyph.Categories

// symbols lists every symbol in catalogue order: by category, then as the
// category file declares them.
var symbols = []*glyph.Symbol{
	glyph.Menu, glyph.Close, glyph.Chevron, glyph.ArrowRight, glyph.External, glyph.Home, glyph.Search,
	glyph.Plus, glyph.Copy, glyph.Download, glyph.Upload, glyph.Share, glyph.Edit, glyph.Trash, glyph.Refresh,
	glyph.Check, glyph.CheckCircle, glyph.Info, glyph.Warning, glyph.Error, glyph.Spinner, glyph.Live,
	glyph.Sun, glyph.Moon, glyph.Contrast, glyph.Eye,
	glyph.Mail, glyph.Chat, glyph.Send, glyph.Link, glyph.Bell,
	glyph.Play, glyph.Volume, glyph.Note, glyph.Image,
	glyph.Code, glyph.Terminal, glyph.Branch, glyph.Commit, glyph.Package, glyph.Bug, glyph.Sparkle,
	glyph.File, glyph.Folder, glyph.Chart, glyph.Calendar, glyph.Clock,
	glyph.Wallet, glyph.Pie, glyph.Target, glyph.Card, glyph.Flag, glyph.Coins, glyph.Sprout, glyph.Heart, glyph.Tag, glyph.People,
}

// byName indexes symbols by their name, for Lookup and Describe.
var byName = func() map[string]*glyph.Symbol {
	m := make(map[string]*glyph.Symbol, len(symbols))
	for _, s := range symbols {
		m[s.Describe().Name] = s
	}
	return m
}()

// All lists every symbol in catalogue order.
func All() []*glyph.Symbol { return slices.Clone(symbols) }

// In lists the symbols of one category in catalogue order.
func In(c glyph.Category) []*glyph.Symbol {
	var out []*glyph.Symbol
	for _, s := range symbols {
		if s.Describe().Category == c {
			out = append(out, s)
		}
	}
	return out
}

// Names lists every symbol name, sorted.
func Names() []string {
	out := make([]string, 0, len(symbols))
	for _, s := range symbols {
		out = append(out, s.Describe().Name)
	}
	slices.Sort(out)
	return out
}

// Lookup returns the symbol with the given name, such as "trash"; ok is false
// for an unknown name.
func Lookup(name string) (*glyph.Symbol, bool) {
	s, ok := byName[name]
	return s, ok
}

// Describe returns the description of the named symbol; ok is false for an
// unknown name.
func Describe(name string) (glyph.Description, bool) {
	s, ok := byName[name]
	if !ok {
		return glyph.Description{}, false
	}
	return s.Describe(), true
}

// Globals is the CSS for every symbol in the catalogue.
func Globals() []css.GlobalRule { return glyph.Globals(symbols...) }
