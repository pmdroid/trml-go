package main

import (
	"log"
	"net/http"

	"github.com/pmdroid/trml-go/internal/config"
	"github.com/pmdroid/trml-go/internal/server"
	"github.com/pmdroid/trml-go/web"
)

func main() {
	cfg, err := config.Parse()
	if err != nil {
		log.Fatal(err)
	}

	s := server.New(cfg.PublicURL, cfg.RefreshRate)

	mux := http.NewServeMux()
	s.RegisterRoutes(mux)
	spa := http.FileServer(http.FS(web.Assets()))
	mux.Handle("/", server.SpaFallback(spa, web.Assets()))

	log.Printf("trml-go listening on %s", cfg.Addr)
	if cfg.ScreenshotURL != "" {
		go s.RunScreenshotTicker(cfg.ScreenshotURL, cfg.ScreenshotMAC, cfg.ScreenshotEvery)
	}
	if err := http.ListenAndServe(cfg.Addr, server.LogMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}
