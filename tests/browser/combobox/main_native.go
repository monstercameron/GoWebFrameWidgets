//go:build !js || !wasm

package main

import (
	"context"
	"net/http"
	"os"
)

// main prints the server render of the page, for the suite to serve.
func main() {
	r, err := http.NewRequest(http.MethodGet, "/", nil)
	if err == nil {
		page, renderErr := newApp().RenderToString(context.Background(), r)
		if err = renderErr; err == nil {
			_, err = os.Stdout.WriteString(page.HTML)
		}
	}
	if err != nil {
		println(err.Error())
		os.Exit(1)
	}
}
