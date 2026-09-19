package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/pmdroid/trml-go/internal/server"
)

type Config struct {
	Addr             string
	PublicURL        string
	RefreshRate      int
	ScreenshotURL    string
	ScreenshotEvery  time.Duration
	ScreenshotMAC    string
}

func Defaults() Config {
	return Config{
		Addr:            ":2300",
		RefreshRate:     300,
		ScreenshotEvery: 60 * time.Second,
	}
}

func FromEnv() Config {
	c := Defaults()
	if v := os.Getenv("TRML_ADDR"); v != "" {
		c.Addr = v
	}
	if v := os.Getenv("TRML_PUBLIC_URL"); v != "" {
		c.PublicURL = v
	}
	if v := os.Getenv("TRML_REFRESH_RATE"); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			c.RefreshRate = n
		}
	}
	if v := os.Getenv("TRML_SCREENSHOT_URL"); v != "" {
		c.ScreenshotURL = v
	}
	if v := os.Getenv("TRML_SCREENSHOT_EVERY"); v != "" {
		d, err := time.ParseDuration(v)
		if err == nil {
			c.ScreenshotEvery = d
		}
	}
	if v := os.Getenv("TRML_SCREENSHOT_MAC"); v != "" {
		c.ScreenshotMAC = v
	}
	return c
}

func Parse() (Config, error) {
	c := FromEnv()
	addr := flag.String("addr", c.Addr, "listen address")
	publicURL := flag.String("public-url", c.PublicURL, "public base URL (e.g. http://192.168.1.10:2300). If empty, uses the request's Host header.")
	defaultRefresh := flag.Int("refresh-rate", c.RefreshRate, "default refresh interval in seconds for newly-seen devices (15-3600)")
	screenshotURL := flag.String("screenshot-url", c.ScreenshotURL, "URL to capture periodically as the TRMNL image; empty disables the ticker")
	screenshotEvery := flag.Duration("screenshot-every", c.ScreenshotEvery, "screenshot ticker interval (minimum 15s)")
	screenshotMAC := flag.String("screenshot-mac", c.ScreenshotMAC, "device MAC for the screenshot ticker; empty uses the first registered device")
	flag.Parse()

	c.Addr = *addr
	c.PublicURL = *publicURL
	c.RefreshRate = *defaultRefresh
	c.ScreenshotURL = *screenshotURL
	c.ScreenshotEvery = *screenshotEvery
	c.ScreenshotMAC = *screenshotMAC

	if c.RefreshRate < 15 || c.RefreshRate > 3600 {
		return c, fmt.Errorf("-refresh-rate %d out of range [15, 3600]", c.RefreshRate)
	}
	if err := server.CheckScreenshotEvery(c.ScreenshotEvery); err != nil {
		return c, err
	}
	return c, nil
}
