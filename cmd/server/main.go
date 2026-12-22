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

// frameSrc adds the embed's player origins to the Content-Security-Policy the
// framework sends, which is default-src 'self' and so blocks frames.
type frameSrc struct{ http.Handler }

func (f frameSrc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.Handler.ServeHTTP(frameSrcWriter{w}, r)
}

type frameSrcWriter struct{ http.ResponseWriter }

func (w frameSrcWriter) WriteHeader(code int) {
	if csp := w.Header().Get("Content-Security-Policy"); csp != "" {
		w.Header().Set("Content-Security-Policy", csp+"; frame-src https://www.youtube-nocookie.com https://player.vimeo.com")
	}
	w.ResponseWriter.WriteHeader(code)
}

// Unwrap lets the framework flush streamed pages through the wrapper.
func (w frameSrcWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func main() {
	a := ui.NewApp()

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	// The framework serves its own assets but no other static files, so the
	// base stylesheet, the fonts and the sample pictures and video are
	// served here (FRAMEWORK_ERRORS.md, FW-014).
	public := http.FileServerFS(assets.Public())
	mux := http.NewServeMux()
	mux.Handle("GET /base.css", public)
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, assets.Public(), "favicon.svg")
	})
	mux.Handle("GET /fonts/", public)
	mux.Handle("GET /image-gallery/", public)
	mux.Handle("GET /video/", public)
	// The embed lab plays YouTube and Vimeo, and the framework's default policy
	// blocks their frames without the frame-src directive that frameSrc adds.
	// The image, gallery and lightbox labs show a picture the visitor picks from
	// their own device, which needs blob: in img-src.
	mux.Handle("/", ui.ModeSeed(frameSrc{a.Handler(app.WithAssets(assets.Dist()), app.WithImagePreviews(), app.WithHealthChecks("/healthz", "/readyz"))}))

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
