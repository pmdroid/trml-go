package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/png"
	"io"
	"log"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/pmdroid/trml-go/internal/device"
	"github.com/pmdroid/trml-go/internal/render"
	"github.com/pmdroid/trml-go/internal/screenshot"
)

type screenshotClient interface {
	ScreenshotURL(url string, headers map[string]string) ([]byte, error)
}

type Server struct {
	mu             sync.Mutex
	devices        map[string]*device.Device
	publicURL      string
	defaultRefresh int
	screenshot     screenshotClient
}

func New(publicURL string, defaultRefresh int) *Server {
	return &Server{
		devices:        map[string]*device.Device{},
		publicURL:      strings.TrimRight(publicURL, "/"),
		defaultRefresh: defaultRefresh,
		screenshot:     screenshot.Global,
	}
}

func (s *Server) Device(mac string) *device.Device {
	mac = device.NormMAC(mac)
	d, ok := s.devices[mac]
	if !ok {
		d = &device.Device{
			MAC:               mac,
			APIKey:            device.RandomHex(16),
			FriendlyID:        device.FriendlyFromMAC(mac),
			FirstSeen:         time.Now(),
			RefreshRate:       s.defaultRefresh,
			ConfiguredRefresh: s.defaultRefresh,
			Message:           "Hello from trml-go",
		}
		s.devices[mac] = d
	}
	return d
}

func (s *Server) DeviceStatus(mac string) (device.DeviceStatus, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.devices[device.NormMAC(mac)]
	if !ok {
		return device.DeviceStatus{}, false
	}
	return device.StatusFromDevice(d), true
}

func (s *Server) BaseURL(r *http.Request) string {
	if s.publicURL != "" {
		return s.publicURL
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func (s *Server) Lock()   { s.mu.Lock() }
func (s *Server) Unlock() { s.mu.Unlock() }

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func FirstNonEmpty(ss ...string) string {
	for _, s := range ss {
		if s != "" {
			return s
		}
	}
	return ""
}

func LogMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		h.ServeHTTP(sw, r)
		log.Printf("%s %s %s -> %d (%s) id=%s",
			r.RemoteAddr, r.Method, r.URL.Path, sw.status, time.Since(start), r.Header.Get("ID"))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func LocalBaseURL(publicURL, addr string) string {
	if publicURL != "" {
		return strings.TrimRight(publicURL, "/")
	}
	host := addr
	if strings.HasPrefix(host, ":") {
		host = "127.0.0.1" + host
	} else if strings.HasPrefix(host, "0.0.0.0:") {
		host = strings.Replace(host, "0.0.0.0", "127.0.0.1", 1)
	}
	return "http://" + host
}

func (s *Server) handleAPIDevices(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	out := make([]device.DeviceStatus, 0, len(s.devices))
	for _, d := range s.devices {
		out = append(out, device.StatusFromDevice(d))
	}
	s.mu.Unlock()
	sort.Slice(out, func(i, j int) bool { return out[i].MAC < out[j].MAC })
	WriteJSON(w, http.StatusOK, map[string]any{"devices": out})
}

func (s *Server) handleAPIDevice(w http.ResponseWriter, r *http.Request) {
	mac := r.PathValue("mac")
	st, ok := s.DeviceStatus(mac)
	if !ok {
		http.Error(w, "device not found", http.StatusNotFound)
		return
	}
	WriteJSON(w, http.StatusOK, st)
}

func (s *Server) handleAPIImageSet(w http.ResponseWriter, r *http.Request) {
	mac := device.NormMAC(r.PathValue("mac"))
	if mac == "" {
		http.Error(w, "missing mac", http.StatusBadRequest)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 5<<20))
	if err != nil {
		http.Error(w, "read body: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	if len(body) == 0 {
		http.Error(w, "empty body", http.StatusBadRequest)
		return
	}
	bmpBytes, pngBytes, err := render.NormalizeToBMP(body)
	if err != nil {
		http.Error(w, "image: "+err.Error(), http.StatusUnsupportedMediaType)
		return
	}
	s.mu.Lock()
	d := s.Device(mac)
	d.CustomImageBMP = bmpBytes
	d.CustomImagePNG = pngBytes
	d.CustomImageAt = time.Now()
	st := device.StatusFromDevice(d)
	s.mu.Unlock()
	WriteJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"bytes":       len(bmpBytes),
		"preview_url": "/api/devices/" + mac + "/preview.png?t=" + fmt.Sprint(st.CustomImageAt.Unix()),
		"device":      st,
	})
}

func (s *Server) handleAPIImageClear(w http.ResponseWriter, r *http.Request) {
	mac := device.NormMAC(r.PathValue("mac"))
	s.mu.Lock()
	d, ok := s.devices[mac]
	if !ok {
		s.mu.Unlock()
		http.Error(w, "device not found", http.StatusNotFound)
		return
	}
	d.CustomImageBMP = nil
	d.CustomImagePNG = nil
	d.CustomImageAt = time.Now()
	st := device.StatusFromDevice(d)
	s.mu.Unlock()
	WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "device": st})
}

func (s *Server) handleAPIPreview(w http.ResponseWriter, r *http.Request) {
	mac := device.NormMAC(r.PathValue("mac"))
	s.mu.Lock()
	d, ok := s.devices[mac]
	if !ok {
		s.mu.Unlock()
		http.Error(w, "device not found", http.StatusNotFound)
		return
	}
	var body []byte
	if len(d.CustomImagePNG) > 0 {
		body = append([]byte(nil), d.CustomImagePNG...)
		s.mu.Unlock()
	} else {
		snap := *d
		snap.Logs = append([]device.LogEntry(nil), d.Logs...)
		s.mu.Unlock()
		img := render.Screen(&snap, r.URL.Query().Get("kind"))
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			http.Error(w, "png encode: "+err.Error(), http.StatusInternalServerError)
			return
		}
		body = buf.Bytes()
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(body)
}

func (s *Server) handleAPIRefreshRate(w http.ResponseWriter, r *http.Request) {
	mac := device.NormMAC(r.PathValue("mac"))
	if mac == "" {
		http.Error(w, "missing mac", http.StatusBadRequest)
		return
	}
	var req struct {
		Seconds int `json:"seconds"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<14)).Decode(&req); err != nil {
		http.Error(w, "bad json: "+err.Error(), http.StatusBadRequest)
		return
	}
	if req.Seconds < device.MinRefreshRate || req.Seconds > device.MaxRefreshRate {
		http.Error(w, fmt.Sprintf("seconds must be in [%d, %d]", device.MinRefreshRate, device.MaxRefreshRate), http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	d := s.Device(mac)
	d.ConfiguredRefresh = req.Seconds
	st := device.StatusFromDevice(d)
	s.mu.Unlock()
	WriteJSON(w, http.StatusOK, map[string]any{"ok": true, "device": st})
}

func (s *Server) handleAPIScreenshot(w http.ResponseWriter, r *http.Request) {
	mac := device.NormMAC(r.PathValue("mac"))
	if mac == "" {
		http.Error(w, "missing mac", http.StatusBadRequest)
		return
	}
	var req struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<14)).Decode(&req); err != nil {
		http.Error(w, "bad json: "+err.Error(), http.StatusBadRequest)
		return
	}
	if req.URL == "" {
		http.Error(w, "url required", http.StatusBadRequest)
		return
	}
	forwardHeaders := map[string]string{}
	for k, vv := range r.Header {
		if len(vv) > 0 && headerForwarded(k) {
			forwardHeaders[k] = vv[0]
		}
	}
	if err := s.pushScreenshot(mac, req.URL, forwardHeaders); err != nil {
		log.Printf("screenshot %s: %v", req.URL, err)
		code := http.StatusBadGateway
		if strings.HasPrefix(err.Error(), "normalize:") {
			code = http.StatusInternalServerError
		}
		http.Error(w, err.Error(), code)
		return
	}
	s.mu.Lock()
	d := s.devices[mac]
	n := len(d.CustomImageBMP)
	st := device.StatusFromDevice(d)
	s.mu.Unlock()
	WriteJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"bytes":       n,
		"preview_url": "/api/devices/" + mac + "/preview.png?t=" + fmt.Sprint(st.CustomImageAt.Unix()),
		"device":      st,
	})
}

func (s *Server) PushScreenshot(mac, url string) error {
	return s.pushScreenshot(mac, url, nil)
}

func (s *Server) pushScreenshot(mac, url string, headers map[string]string) error {
	mac = device.NormMAC(mac)
	if mac == "" {
		return fmt.Errorf("missing mac")
	}
	if url == "" {
		return fmt.Errorf("url required")
	}
	client := s.screenshot
	if client == nil {
		client = screenshot.Global
	}
	pngBytes, err := client.ScreenshotURL(url, headers)
	if err != nil {
		return fmt.Errorf("screenshot: %w", err)
	}
	bmpBytes, previewPNG, err := render.NormalizeToBMP(pngBytes)
	if err != nil {
		return fmt.Errorf("normalize: %w", err)
	}
	s.mu.Lock()
	d := s.Device(mac)
	d.CustomImageBMP = bmpBytes
	d.CustomImagePNG = previewPNG
	d.CustomImageAt = time.Now()
	s.mu.Unlock()
	return nil
}

func headerForwarded(k string) bool {
	switch k {
	case "Authorization", "Cookie", "X-Ha-Access":
		return true
	default:
		return false
	}
}
