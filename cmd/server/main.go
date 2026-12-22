//go:build !js || !wasm

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/monstercameron/GoWebFrameWerks/app"
	assets "github.com/monstercameron/GoWebFrameWidgets"
	"github.com/monstercameron/GoWebFrameWidgets/ui"
)

func main() {
	a := ui.NewApp()

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	// The framework serves its own assets but no other static files, so the
	// base stylesheet, the fonts and the sample pictures are served here (FRAMEWORK_ERRORS.md, FW-014).
	public := http.FileServerFS(assets.Public())
	mux := http.NewServeMux()
	mux.Handle("GET /base.css", public)
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, assets.Public(), "favicon.svg")
	})
	mux.Handle("GET /fonts/", public)
	mux.Handle("GET /image-gallery/", public)
	mux.Handle("/", ui.ModeSeed(a.Handler(app.WithAssets(assets.Dist()), app.WithHealthChecks("/healthz", "/readyz"))))

	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
	}()

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
