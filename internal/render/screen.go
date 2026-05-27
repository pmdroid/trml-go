package render

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"
	"time"

	"github.com/pmdroid/trml-go/internal/device"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

func Screen(d *device.Device, kind string) *image.Paletted {
	img := image.NewPaletted(image.Rect(0, 0, Width, Height), Palette)
	draw.Draw(img, img.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	DrawRect(img, 0, 0, Width-1, Height-1, 1)
	DrawRect(img, 1, 1, Width-2, Height-2, 1)

	for y := 10; y < 60; y++ {
		for x := 10; x < Width-10; x++ {
			img.SetColorIndex(x, y, 1)
		}
	}
	DrawTextScaled(img, 24, 20, "TRMNL  BYOS  //  trml-go", 3, 0)

	face := basicfont.Face7x13

	if kind == "setup" {
		DrawTextScaled(img, 30, 100, "Welcome!", 5, 1)
		DrawTextFace(img, 30, 210, "Device: "+d.MAC, face)
		DrawTextFace(img, 30, 240, "Friendly ID: "+d.FriendlyID, face)
		DrawTextFace(img, 30, 290, "Setup complete. The device will now poll /api/display", face)
		DrawTextFace(img, 30, 310, "on its configured refresh cadence.", face)
		DrawTextFace(img, 30, 450, "Generated "+time.Now().Format(time.RFC3339), face)
		return img
	}

	msg := d.Message
	if msg == "" {
		msg = "Hello from trml-go"
	}
	lines := WrapText(msg, 28)
	y := 100
	for _, ln := range lines {
		DrawTextScaled(img, 30, y, ln, 3, 1)
		y += 50
		if y > 260 {
			break
		}
	}

	boxTop := 310
	DrawRect(img, 20, boxTop, Width-20, boxTop+130, 1)
	DrawTextFace(img, 32, boxTop+22, "DEVICE STATS", face)

	col1 := 32
	col2 := 420
	row := boxTop + 50
	DrawTextFace(img, col1, row, fmt.Sprintf("MAC:      %s", formatMAC(d.MAC)), face)
	DrawTextFace(img, col2, row, fmt.Sprintf("ID:       %s", d.FriendlyID), face)
	row += 20
	bv := fmt.Sprintf("%.2f V", d.BatteryVoltage)
	if d.BatteryVoltage == 0 {
		bv = "—"
	}
	DrawTextFace(img, col1, row, fmt.Sprintf("Battery:  %s (%d%%)", bv, d.PercentCharged), face)
	DrawTextFace(img, col2, row, fmt.Sprintf("WiFi:     %d dBm", d.RSSI), face)
	row += 20
	DrawTextFace(img, col1, row, fmt.Sprintf("Firmware: %s", orDash(d.FirmwareVersion)), face)
	DrawTextFace(img, col2, row, fmt.Sprintf("Refresh:  %ds", d.RefreshRate))
	row += 20
	DrawTextFace(img, col1, row, fmt.Sprintf("Wake:     %s", orDash(d.WakeReason)), face)
	last := "—"
	if !d.LastSeen.IsZero() {
		last = d.LastSeen.Format("15:04:05")
	}
	DrawTextFace(img, col2, row, fmt.Sprintf("Seen:     %s", last), face)

	DrawTextFace(img, 30, Height-20, "Rendered "+time.Now().Format(time.RFC3339), face)

	return img
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func formatMAC(mac string) string {
	if len(mac) != 12 {
		return mac
	}
	parts := make([]string, 6)
	for i := 0; i < 6; i++ {
		parts[i] = mac[i*2 : i*2+2]
	}
	return strings.Join(parts, ":")
}

func WrapText(s string, cols int) []string {
	words := strings.Fields(s)
	var lines []string
	cur := ""
	for _, w := range words {
		if cur == "" {
			cur = w
			continue
		}
		if len(cur)+1+len(w) > cols {
			lines = append(lines, cur)
			cur = w
		} else {
			cur += " " + w
		}
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

func DrawRect(img *image.Paletted, x0, y0, x1, y1 int, idx uint8) {
	for x := x0; x <= x1; x++ {
		img.SetColorIndex(x, y0, idx)
		img.SetColorIndex(x, y1, idx)
	}
	for y := y0; y <= y1; y++ {
		img.SetColorIndex(x0, y, idx)
		img.SetColorIndex(x1, y, idx)
	}
}

func DrawTextScaled(img *image.Paletted, x, y int, s string, scale int, fg uint8) {
	face := basicfont.Face7x13
	w := len(s)*face.Advance + 4
	h := face.Height + 4
	tmp := image.NewPaletted(image.Rect(0, 0, w, h), Palette)
	DrawTextFace(tmp, 1, face.Ascent+1, s, face)

	if scale < 1 {
		scale = 1
	}
	for ty := 0; ty < h; ty++ {
		for tx := 0; tx < w; tx++ {
			if tmp.ColorIndexAt(tx, ty) == 0 {
				continue
			}
			px := x + tx*scale
			py := y + ty*scale
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					img.SetColorIndex(px+dx, py+dy, fg)
				}
			}
		}
	}
}

func DrawTextFace(img *image.Paletted, x, y int, s string, face ...font.Face) {
	f := font.Face(basicfont.Face7x13)
	if len(face) > 0 && face[0] != nil {
		f = face[0]
	}
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(color.Black),
		Face: f,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(s)
}
