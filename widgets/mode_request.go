//go:build !js

package widgets

import (
	"net/http"
	"slices"
	"strings"
)

// ModeFromRequest reads the colour mode a request brings, for WithMode. It takes
// the cookie named cookie when that cookie names one of modes (a ModeToggle with
// the same Cookie option writes it). Otherwise it takes the
// Sec-CH-Prefers-Color-Scheme client hint, mapped the way Mode maps the system,
// so that a light preference seeds the same mode the browser will show. It
// returns "" when neither applies. An empty cookie name skips the cookie, and
// modes defaults to all three.
//
// net/http is not part of the browser build, so this file is server-only.
func ModeFromRequest(r *http.Request, cookie string, modes ...string) string {
	list := modeList(modes)
	if cookie != "" {
		if c, err := r.Cookie(cookie); err == nil && slices.Contains(list, c.Value) {
			return c.Value
		}
	}
	switch strings.Trim(r.Header.Get("Sec-CH-Prefers-Color-Scheme"), `"`) {
	case "dark":
		return fallbackMode(list, true, false)
	case "light":
		return fallbackMode(list, false, false)
	}
	return ""
}
