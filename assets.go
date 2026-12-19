package assets

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var distEmbed embed.FS

// publicEmbed holds the static files the framework does not ship on its own:
// the base stylesheet and the self-hosted fonts (FRAMEWORK_ERRORS.md, FW-014).
//
//go:embed public
var publicEmbed embed.FS

// Dist returns the embedded client asset filesystem rooted at dist.
func Dist() fs.FS {
	sub, err := fs.Sub(distEmbed, "dist")
	if err != nil {
		return distEmbed
	}
	return sub
}

// Public returns the embedded public directory (base.css and fonts/), which
// the server serves at the site root.
func Public() fs.FS {
	sub, err := fs.Sub(publicEmbed, "public")
	if err != nil {
		return publicEmbed
	}
	return sub
}
