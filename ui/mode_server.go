//go:build !js

package ui

import (
	"net/http"

	"github.com/monstercameron/GoWebFrameWidgets/widgets"
)

// ModeSeed renders each page in the colour mode its request carries: the
// ModeCookie, then the client hint (widgets.ModeFromRequest). It puts the mode
// into the request's context, which the framework renders from, so the page's
// first response already has the visitor's mode. It asks for the hint on the
// first response (Accept-CH, Critical-CH) and says the response depends on the
// cookie and the hint (Vary), so a cache never serves one mode to another.
func ModeSeed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Accept-CH", "Sec-CH-Prefers-Color-Scheme")
		h.Set("Critical-CH", "Sec-CH-Prefers-Color-Scheme")
		h.Add("Vary", "Cookie")
		h.Add("Vary", "Sec-CH-Prefers-Color-Scheme")
		if mode := widgets.ModeFromRequest(r, ModeCookie); mode != "" {
			r = r.WithContext(widgets.WithMode(r.Context(), mode))
		}
		next.ServeHTTP(w, r)
	})
}
