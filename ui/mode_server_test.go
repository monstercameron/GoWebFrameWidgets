//go:build !js || !wasm

package ui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/monstercameron/GoWebFrameWerks/app"
)

// get fetches path from the server, with the mode cookie when cookie is set. It
// reports failures with Errorf, so it may run on any goroutine.
func get(t *testing.T, base, path, cookie string) string {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, base+path, nil)
	if err != nil {
		t.Errorf("GET %s: %v", path, err)
		return ""
	}
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: ModeCookie, Value: cookie})
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Errorf("GET %s: %v", path, err)
		return ""
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Errorf("GET %s: reading the body: %v", path, err)
		return ""
	}
	if res.StatusCode != http.StatusOK {
		t.Errorf("GET %s: status %d", path, res.StatusCode)
	}
	if !strings.Contains(strings.Join(res.Header.Values("Vary"), ","), "Cookie") {
		t.Errorf("GET %s: Vary %q, want Cookie", path, res.Header.Values("Vary"))
	}
	return string(body)
}

// The server renders the page in the mode of the request's cookie, end to end
// through the framework's handler. A request without the cookie, rendered at the
// same time, still gets the default light page: nothing is shared between them.
func TestModeCookieRendersThePageOnTheServer(t *testing.T) {
	srv := httptest.NewServer(ModeSeed(NewApp().Handler(app.WithHealthChecks("/healthz", "/readyz"))))
	defer srv.Close()

	var dark, light string
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); dark = get(t, srv.URL, "/", "dark") }()
	go func() { defer wg.Done(); light = get(t, srv.URL, "/", "") }()
	wg.Wait()

	for _, tc := range []struct {
		name, html string
		theme      string
		next       string // the mode the switch offers next
	}{
		{"cookie dark", dark, "dark", "contrast"},
		{"no cookie", light, "light", "dark"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(tc.html, `data-theme="`+tc.theme+`"`) {
				t.Errorf("page lacks data-theme=%q", tc.theme)
			}
			if !strings.Contains(tc.html, `data-mode="`+tc.theme+`"`) {
				t.Errorf("switch lacks data-mode=%q", tc.theme)
			}
			if want := `aria-label="Switch to the ` + tc.next + ` theme"`; !strings.Contains(tc.html, want) {
				t.Errorf("switch lacks %s", want)
			}
		})
	}
}

// Without the cookie the server still seeds from the client hint, and the
// response names the hint and the cookie in Vary and asks for the hint.
func TestModeSeedAsksForTheClientHint(t *testing.T) {
	srv := httptest.NewServer(ModeSeed(NewApp().Handler()))
	defer srv.Close()
	res, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if got := res.Header.Get("Accept-CH"); got != "Sec-CH-Prefers-Color-Scheme" {
		t.Errorf("got Accept-CH %q, want the colour scheme hint", got)
	}
	if got := res.Header.Get("Critical-CH"); got != "Sec-CH-Prefers-Color-Scheme" {
		t.Errorf("got Critical-CH %q, want the colour scheme hint", got)
	}
	if got := res.Header.Values("Vary"); !strings.Contains(strings.Join(got, ","), "Sec-CH-Prefers-Color-Scheme") {
		t.Errorf("got Vary %q, want the hint listed", got)
	}
}
