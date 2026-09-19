package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type fakeShot struct {
	png     []byte
	err     error
	url     string
	headers map[string]string
	n       int
}

func (f *fakeShot) ScreenshotURL(url string, headers map[string]string) ([]byte, error) {
	f.n++
	f.url = url
	f.headers = headers
	if f.err != nil {
		return nil, f.err
	}
	return f.png, nil
}

func makeTestPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := uint8((x + y) * 255 / (w + h))
			img.Set(x, y, color.RGBA{v, v, v, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestCheckScreenshotEvery(t *testing.T) {
	if err := CheckScreenshotEvery(15 * time.Second); err != nil {
		t.Fatalf("15s: %v", err)
	}
	if err := CheckScreenshotEvery(60 * time.Second); err != nil {
		t.Fatalf("60s: %v", err)
	}
	if err := CheckScreenshotEvery(14 * time.Second); err == nil {
		t.Fatal("14s: expected error")
	}
	if err := CheckScreenshotEvery(0); err == nil {
		t.Fatal("0: expected error")
	}
}

func TestResolveScreenshotMAC(t *testing.T) {
	s := New("", 300)
	if got := s.ResolveScreenshotMAC(""); got != "" {
		t.Fatalf("empty map: got %q", got)
	}
	if got := s.ResolveScreenshotMAC("aa:bb:cc:dd:ee:ff"); got != "AABBCCDDEEFF" {
		t.Fatalf("preferred: got %q", got)
	}

	s.Lock()
	s.Device("CC")
	s.Device("AA")
	s.Device("BB")
	s.Unlock()

	if got := s.ResolveScreenshotMAC(""); got != "AA" {
		t.Fatalf("lowest: got %q want AA", got)
	}
	if got := s.ResolveScreenshotMAC("bb"); got != "BB" {
		t.Fatalf("preferred over lowest: got %q want BB", got)
	}
}

func TestScreenshotTickPreferredWithoutDevice(t *testing.T) {
	s := New("", 300)
	fake := &fakeShot{png: makeTestPNG(t, 8, 8)}
	s.screenshot = fake
	if err := s.ScreenshotTick("http://example.test/home", "ff:ee:dd:cc:bb:aa"); err != nil {
		t.Fatal(err)
	}
	st, ok := s.DeviceStatus("FFEEDDCCBBAA")
	if !ok || !st.HasCustomImage {
		t.Fatalf("ok=%v has=%v", ok, st.HasCustomImage)
	}
}

func TestScreenshotTickSkipEmpty(t *testing.T) {
	s := New("", 300)
	fake := &fakeShot{png: makeTestPNG(t, 8, 8)}
	s.screenshot = fake
	err := s.ScreenshotTick("http://example.test/display/home", "")
	if !errors.Is(err, ErrNoDevice) {
		t.Fatalf("got %v want ErrNoDevice", err)
	}
	if fake.n != 0 {
		t.Fatalf("screenshot calls: %d want 0", fake.n)
	}
}

func TestScreenshotTickPicksLowestMAC(t *testing.T) {
	s := New("", 300)
	fake := &fakeShot{png: makeTestPNG(t, 8, 8)}
	s.screenshot = fake
	s.Lock()
	s.Device("CC")
	s.Device("AA")
	s.Unlock()

	if err := s.ScreenshotTick("http://example.test/home", ""); err != nil {
		t.Fatal(err)
	}
	if fake.url != "http://example.test/home" {
		t.Fatalf("url: %q", fake.url)
	}
	if fake.headers != nil && len(fake.headers) != 0 {
		t.Fatalf("headers: %v", fake.headers)
	}
	st, ok := s.DeviceStatus("AA")
	if !ok || !st.HasCustomImage {
		t.Fatalf("device AA image: ok=%v has=%v", ok, st.HasCustomImage)
	}
	stCC, _ := s.DeviceStatus("CC")
	if stCC.HasCustomImage {
		t.Fatal("device CC should not have an image")
	}
}

func TestPushScreenshot(t *testing.T) {
	s := New("", 300)
	fake := &fakeShot{png: makeTestPNG(t, 16, 16)}
	s.screenshot = fake
	if err := s.PushScreenshot("aa:bb:cc:dd:ee:ff", "http://127.0.0.1:7777/display/home"); err != nil {
		t.Fatal(err)
	}
	if fake.url != "http://127.0.0.1:7777/display/home" {
		t.Fatalf("url: %q", fake.url)
	}
	if fake.headers != nil && len(fake.headers) != 0 {
		t.Fatalf("headers: %v", fake.headers)
	}
	s.Lock()
	d := s.devices["AABBCCDDEEFF"]
	bmp := append([]byte(nil), d.CustomImageBMP...)
	pngBytes := append([]byte(nil), d.CustomImagePNG...)
	at := d.CustomImageAt
	s.Unlock()
	if len(bmp) == 0 || !bytes.HasPrefix(bmp, []byte{'B', 'M'}) {
		t.Fatalf("bmp: len=%d prefix=%q", len(bmp), bmp[:min(2, len(bmp))])
	}
	if len(pngBytes) == 0 {
		t.Fatal("png empty")
	}
	if at.IsZero() {
		t.Fatal("CustomImageAt zero")
	}
}

func TestPushScreenshotCaptureError(t *testing.T) {
	s := New("", 300)
	s.screenshot = &fakeShot{err: errors.New("chromium down")}
	err := s.PushScreenshot("AA", "http://x")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestHandleAPIScreenshotSharesPush(t *testing.T) {
	s := New("", 300)
	fake := &fakeShot{png: makeTestPNG(t, 8, 8)}
	s.screenshot = fake
	mux := http.NewServeMux()
	s.RegisterRoutes(mux)

	body := bytes.NewBufferString(`{"url":"http://example.test/display/home"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/devices/aa:bb:cc:dd:ee:ff/screenshot", body)
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if fake.url != "http://example.test/display/home" {
		t.Fatalf("url: %q", fake.url)
	}
	if fake.headers["Authorization"] != "Bearer secret" {
		t.Fatalf("headers: %v", fake.headers)
	}
	var resp map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp["ok"] != true {
		t.Fatalf("resp: %v", resp)
	}
}
