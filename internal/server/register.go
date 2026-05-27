package server

import (
	"net/http"
)

func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/setup", s.HandleSetup)
	mux.HandleFunc("/api/setup/", s.HandleSetup)
	mux.HandleFunc("/api/display", s.HandleDisplay)
	mux.HandleFunc("/api/log", s.HandleLog)
	mux.HandleFunc("/image/", s.HandleImage)

	mux.HandleFunc("GET /api/devices", s.handleAPIDevices)
	mux.HandleFunc("GET /api/devices/{mac}", s.handleAPIDevice)
	mux.HandleFunc("PUT /api/devices/{mac}/image", s.handleAPIImageSet)
	mux.HandleFunc("POST /api/devices/{mac}/image", s.handleAPIImageSet)
	mux.HandleFunc("DELETE /api/devices/{mac}/image", s.handleAPIImageClear)
	mux.HandleFunc("GET /api/devices/{mac}/preview.png", s.handleAPIPreview)
	mux.HandleFunc("POST /api/devices/{mac}/refresh-rate", s.handleAPIRefreshRate)
	mux.HandleFunc("POST /api/devices/{mac}/screenshot", s.handleAPIScreenshot)
}
