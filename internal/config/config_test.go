package config

import (
	"testing"
	"time"
)

func TestFromEnvScreenshot(t *testing.T) {
	t.Setenv("TRML_ADDR", ":2400")
	t.Setenv("TRML_PUBLIC_URL", "http://trml.local:2300")
	t.Setenv("TRML_REFRESH_RATE", "120")
	t.Setenv("TRML_SCREENSHOT_URL", "http://127.0.0.1:7777/display/home")
	t.Setenv("TRML_SCREENSHOT_EVERY", "45s")
	t.Setenv("TRML_SCREENSHOT_MAC", "aa:bb:cc:dd:ee:ff")
	c := FromEnv()
	if c.Addr != ":2400" {
		t.Fatalf("addr %q", c.Addr)
	}
	if c.PublicURL != "http://trml.local:2300" {
		t.Fatalf("public %q", c.PublicURL)
	}
	if c.RefreshRate != 120 {
		t.Fatalf("refresh %d", c.RefreshRate)
	}
	if c.ScreenshotURL != "http://127.0.0.1:7777/display/home" {
		t.Fatalf("url %q", c.ScreenshotURL)
	}
	if c.ScreenshotEvery != 45*time.Second {
		t.Fatalf("every %s", c.ScreenshotEvery)
	}
	if c.ScreenshotMAC != "aa:bb:cc:dd:ee:ff" {
		t.Fatalf("mac %q", c.ScreenshotMAC)
	}
}

func TestFromEnvDefaults(t *testing.T) {
	t.Setenv("TRML_ADDR", "")
	t.Setenv("TRML_SCREENSHOT_URL", "")
	t.Setenv("TRML_SCREENSHOT_EVERY", "")
	c := FromEnv()
	if c.Addr != ":2300" {
		t.Fatalf("addr %q", c.Addr)
	}
	if c.ScreenshotURL != "" {
		t.Fatalf("url %q", c.ScreenshotURL)
	}
	if c.ScreenshotEvery != 60*time.Second {
		t.Fatalf("every %s", c.ScreenshotEvery)
	}
}
