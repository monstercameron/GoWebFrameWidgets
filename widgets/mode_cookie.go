package widgets

import (
	"context"
	"slices"
	"strings"

	"github.com/monstercameron/GoWebFrameWerks/web/interop"
	"github.com/monstercameron/GoWebFrameWerks/web/storage"
)

// modeCookieMaxAge is one year in seconds.
const modeCookieMaxAge = 365 * 24 * 60 * 60

// mirrorCookie keeps the cookie named name in step with the explicit choice: mode
// is written, and an empty mode (following the system) removes the cookie. A
// mode the switch does not offer counts as no choice, so the cookie only ever
// carries a mode the page can render. The write is a copy of the stored choice,
// which Mode reads, so a refused write only leaves the cookie out of date.
func mirrorCookie(ctx context.Context, name, mode string, modes []string) {
	if !validCookieName(name) {
		return
	}
	if !slices.Contains(modes, mode) {
		mode = ""
	}
	cur, err := storage.Cookie(ctx, name)
	if mode == "" {
		if err == nil {
			_ = storage.SetCookie(ctx, name, "", cookieOptions(0))
		}
		return
	}
	if err == nil && cur == mode {
		return
	}
	_ = storage.SetCookie(ctx, name, mode, cookieOptions(modeCookieMaxAge))
}

// cookieOptions are the attributes of the mode cookie. A zero maxAge deletes it.
func cookieOptions(maxAge int) storage.CookieOptions {
	return storage.CookieOptions{Path: "/", MaxAge: maxAge, HasMaxAge: true, Secure: onHTTPS(), SameSite: storage.SameSiteLax}
}

// onHTTPS reports whether the page is served over https, where a cookie must be
// Secure. The framework has no public accessor for the location, so this reads
// it through the public interop helpers; off the browser it reports false.
func onHTTPS() bool {
	loc, ok := interop.JSGlobal("location")
	if !ok {
		return false
	}
	proto, err := interop.SafeGet(loc, "protocol")
	return err == nil && proto == "https:"
}

// validCookieName reports whether name is a cookie-name token (RFC 6265): ASCII
// letters, digits and the symbols !#$%&'*+-.^_`|~.
func validCookieName(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case '0' <= c && c <= '9', 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z':
		case strings.IndexByte("!#$%&'*+-.^_`|~", c) >= 0:
		default:
			return false
		}
	}
	return true
}
