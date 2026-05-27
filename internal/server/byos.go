package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/pmdroid/trml-go/internal/device"
	"github.com/pmdroid/trml-go/internal/render"
)

func (s *Server) HandleSetup(w http.ResponseWriter, r *http.Request) {
	id := r.Header.Get("ID")
	if id == "" {
		http.Error(w, "missing ID header", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	d := s.Device(id)
	d.LastSeen = time.Now()
	resp := map[string]any{
		"status":      200,
		"api_key":     d.APIKey,
		"friendly_id": d.FriendlyID,
		"image_url":   s.BaseURL(r) + "/image/" + d.MAC + ".bmp?kind=setup",
		"filename":    "setup-" + d.MAC + ".bmp",
		"message":     "Welcome to trml-go",
	}
	s.mu.Unlock()
	WriteJSON(w, http.StatusOK, resp)
}

func (s *Server) HandleDisplay(w http.ResponseWriter, r *http.Request) {
	id := r.Header.Get("ID")
	if id == "" {
		http.Error(w, "missing ID header", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	d := s.Device(id)
	d.LastSeen = time.Now()
	d.FirmwareVersion = FirstNonEmpty(r.Header.Get("FW-VERSION"), r.Header.Get("FW_VERSION"), d.FirmwareVersion)
	d.Model = FirstNonEmpty(r.Header.Get("MODEL"), d.Model)
	d.UserAgent = FirstNonEmpty(r.Header.Get("USER-AGENT"), r.Header.Get("USER_AGENT"), d.UserAgent)
	d.Host = FirstNonEmpty(r.Header.Get("HOST"), d.Host)
	d.WakeReason = FirstNonEmpty(r.Header.Get("UPDATE-SOURCE"), r.Header.Get("UPDATE_SOURCE"), d.WakeReason)
	if v, err := strconv.ParseFloat(r.Header.Get("BATTERY-VOLTAGE"), 64); err == nil {
		d.BatteryVoltage = v
	} else if v, err := strconv.ParseFloat(r.Header.Get("BATTERY_VOLTAGE"), 64); err == nil {
		d.BatteryVoltage = v
	}
	d.PercentCharged = device.BatteryPercent(d.BatteryVoltage)
	if v, err := strconv.Atoi(r.Header.Get("RSSI")); err == nil {
		d.RSSI = v
	}
	if v, err := strconv.Atoi(r.Header.Get("REFRESH-RATE")); err == nil {
		d.RefreshRate = v
	} else if v, err := strconv.Atoi(r.Header.Get("REFRESH_RATE")); err == nil {
		d.RefreshRate = v
	}
	if v, err := strconv.Atoi(r.Header.Get("WIDTH")); err == nil {
		d.Width = v
	}
	if v, err := strconv.Atoi(r.Header.Get("HEIGHT")); err == nil {
		d.Height = v
	}

	refresh := d.ConfiguredRefresh
	if refresh < device.MinRefreshRate {
		refresh = s.defaultRefresh
	}
	version := time.Now().Unix()
	if !d.CustomImageAt.IsZero() {
		version = d.CustomImageAt.Unix()
	}
	filename := fmt.Sprintf("%s-%d.bmp", d.MAC, version)
	resp := map[string]any{
		"status":                0,
		"filename":              filename,
		"image_url":             s.BaseURL(r) + "/image/" + d.MAC + ".bmp?t=" + strconv.FormatInt(version, 10),
		"image_url_timeout":     0,
		"refresh_rate":          refresh,
		"reset_firmware":        false,
		"special_function":      "none",
		"update_firmware":       false,
		"firmware_url":          "",
		"maximum_compatibility": true,
	}
	s.mu.Unlock()
	WriteJSON(w, http.StatusOK, resp)
}

func (s *Server) HandleLog(w http.ResponseWriter, r *http.Request) {
	id := r.Header.Get("ID")
	if id == "" {
		http.Error(w, "missing ID header", http.StatusBadRequest)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var payload struct {
		Logs []map[string]any `json:"logs"`
	}
	if len(body) > 0 {
		_ = json.Unmarshal(body, &payload)
	}

	s.mu.Lock()
	d := s.Device(id)
	d.LastSeen = time.Now()
	now := time.Now()
	for _, entry := range payload.Logs {
		d.Logs = append(d.Logs, device.LogEntry{Time: now, Payload: entry})
		if v, ok := entry["battery_voltage"].(float64); ok {
			d.BatteryVoltage = v
		}
		if v, ok := entry["wifi_signal"].(float64); ok {
			d.RSSI = int(v)
		}
		if v, ok := entry["firmware_version"].(string); ok && v != "" {
			d.FirmwareVersion = v
		}
		if v, ok := entry["refresh_rate"].(float64); ok {
			d.RefreshRate = int(v)
		}
		if v, ok := entry["wake_reason"].(string); ok && v != "" {
			d.WakeReason = v
		}
	}
	d.PercentCharged = device.BatteryPercent(d.BatteryVoltage)
	if len(d.Logs) > 200 {
		d.Logs = d.Logs[len(d.Logs)-200:]
	}
	s.mu.Unlock()

	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) HandleImage(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/image/")
	name = strings.TrimSuffix(name, ".bmp")
	mac := device.NormMAC(name)

	s.mu.Lock()
	d := s.Device(mac)
	if len(d.CustomImageBMP) > 0 && r.URL.Query().Get("kind") != "setup" {
		body := append([]byte(nil), d.CustomImageBMP...)
		s.mu.Unlock()
		w.Header().Set("Content-Type", "image/bmp")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		_, _ = w.Write(body)
		return
	}
	snap := *d
	snap.Logs = append([]device.LogEntry(nil), d.Logs...)
	s.mu.Unlock()

	var buf bytes.Buffer
	img := render.Screen(&snap, r.URL.Query().Get("kind"))
	if err := render.EncodeBMP1(&buf, img); err != nil {
		log.Printf("bmp encode: %v", err)
		http.Error(w, "bmp encode failed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/bmp")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	_, _ = w.Write(buf.Bytes())
}
