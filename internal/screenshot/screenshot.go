package screenshot

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/pmdroid/trml-go/internal/render"

	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
)

type Client struct {
	mu      sync.Mutex
	ctx     context.Context
	cancel  context.CancelFunc
	initErr error
}

var Global = &Client{}

func (c *Client) initLocked() {
	if c.ctx != nil || c.initErr != nil {
		return
	}
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("disable-setuid-sandbox", true),
		chromedp.Flag("no-first-run", true),
		chromedp.Flag("no-default-browser-check", true),
	)
	allocCtx, allocCancel := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, cancel := chromedp.NewContext(allocCtx, chromedp.WithErrorf(func(string, ...any) {}))
	if err := chromedp.Run(ctx); err != nil {
		c.initErr = fmt.Errorf("chromium: %w", err)
		log.Printf("chromedp init: %v (screenshot disabled)", err)
		allocCancel()
		cancel()
		return
	}
	c.ctx = ctx
	c.cancel = func() {
		cancel()
		allocCancel()
	}
	log.Printf("chromedp: headless Chromium ready")
}

func (c *Client) ScreenshotURL(url string, headers map[string]string) ([]byte, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.initLocked()
	if c.initErr != nil {
		return nil, c.initErr
	}
	var buf []byte
	taskCtx, taskCancel := context.WithTimeout(c.ctx, 30*time.Second)
	defer taskCancel()

	actions := []chromedp.Action{
		chromedp.EmulateViewport(int64(render.Width), int64(render.Height)),
	}

	if len(headers) > 0 {
		hdrs := make(network.Headers)
		for k, v := range headers {
			hdrs[k] = v
		}
		actions = append(actions, network.SetExtraHTTPHeaders(hdrs))
	}

	actions = append(actions,
		chromedp.Navigate(url),
		chromedp.WaitReady("html"),
		chromedp.Sleep(3*time.Second),
		chromedp.CaptureScreenshot(&buf),
	)

	err := chromedp.Run(taskCtx, actions...)
	if err != nil {
		return nil, fmt.Errorf("screenshot: %w", err)
	}
	return buf, nil
}
