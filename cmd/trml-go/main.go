package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"github.com/pmdroid/trml-go/internal/server"
	"github.com/pmdroid/trml-go/web"
)

func main() {
	addr := flag.String("addr", ":2300", "listen address")
	publicURL := flag.String("public-url", "", "public base URL (e.g. http://192.168.1.10:2300). If empty, uses the request's Host header.")
	defaultRefresh := flag.Int("refresh-rate", 300, "default refresh interval in seconds for newly-seen devices (15-3600)")
	screenshotURL := flag.String("screenshot-url", "", "URL to capture periodically as the TRMNL image; empty disables the ticker")
	screenshotEvery := flag.Duration("screenshot-every", 60*time.Second, "screenshot ticker interval (minimum 15s)")
	screenshotMAC := flag.String("screenshot-mac", "", "device MAC for the screenshot ticker; empty uses the first registered device")
	flag.Parse()

	if *defaultRefresh < 15 || *defaultRefresh > 3600 {
		log.Fatalf("-refresh-rate %d out of range [15, 3600]", *defaultRefresh)
	}
	if err := server.CheckScreenshotEvery(*screenshotEvery); err != nil {
		log.Fatal(err)
	}

	s := server.New(*publicURL, *defaultRefresh)

	mux := http.NewServeMux()
	s.RegisterRoutes(mux)
	spa := http.FileServer(http.FS(web.Assets()))
	mux.Handle("/", server.SpaFallback(spa, web.Assets()))

	log.Printf("trml-go listening on %s", *addr)
	if *screenshotURL != "" {
		go s.RunScreenshotTicker(*screenshotURL, *screenshotMAC, *screenshotEvery)
	}
	if err := http.ListenAndServe(*addr, server.LogMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}
