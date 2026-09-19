package server

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/pmdroid/trml-go/internal/device"
)

const MinScreenshotEvery = 15 * time.Second

var ErrNoDevice = errors.New("no device registered")

func CheckScreenshotEvery(d time.Duration) error {
	if d < MinScreenshotEvery {
		return fmt.Errorf("-screenshot-every %s under 15s", d)
	}
	return nil
}

func (s *Server) ResolveScreenshotMAC(preferred string) string {
	preferred = device.NormMAC(preferred)
	if preferred != "" {
		return preferred
	}
	return s.lowestMAC()
}

func (s *Server) lowestMAC() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var mac string
	for m := range s.devices {
		if mac == "" || m < mac {
			mac = m
		}
	}
	return mac
}

func (s *Server) ScreenshotTick(url, preferredMAC string) error {
	if url == "" {
		return nil
	}
	mac := s.ResolveScreenshotMAC(preferredMAC)
	if mac == "" {
		return ErrNoDevice
	}
	return s.PushScreenshot(mac, url)
}

func (s *Server) RunScreenshotTicker(url, preferredMAC string, every time.Duration) {
	log.Printf("screenshot ticker every %s url=%s mac=%s", every, url, preferredMAC)
	tick := func() {
		mac := s.ResolveScreenshotMAC(preferredMAC)
		if err := s.ScreenshotTick(url, preferredMAC); err != nil {
			if errors.Is(err, ErrNoDevice) {
				log.Printf("screenshot ticker: no device registered, skipping")
				return
			}
			log.Printf("screenshot ticker %s -> %s: %v", url, mac, err)
			return
		}
		log.Printf("screenshot ticker: pushed %s -> %s", url, mac)
	}
	tick()
	t := time.NewTicker(every)
	defer t.Stop()
	for range t.C {
		tick()
	}
}
