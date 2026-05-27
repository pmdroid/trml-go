package render

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"math"

	_ "golang.org/x/image/bmp"
	xdraw "golang.org/x/image/draw"

	"github.com/makeworld-the-better-one/dither/v2"
)

func NormalizeToBMP(src []byte) (bmpBytes, pngBytes []byte, err error) {
	img, err := decodeImage(src)
	if err != nil {
		return nil, nil, fmt.Errorf("decode: %w", err)
	}
	fit := fitTo800x480(img)
	paletted := ditherTo1Bit(fit)

	var bmpBuf bytes.Buffer
	if err := EncodeBMP1(&bmpBuf, paletted); err != nil {
		return nil, nil, fmt.Errorf("bmp encode: %w", err)
	}

	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, paletted); err != nil {
		return nil, nil, fmt.Errorf("png encode: %w", err)
	}
	return bmpBuf.Bytes(), pngBuf.Bytes(), nil
}

func decodeImage(src []byte) (image.Image, error) {
	img, _, err := image.Decode(bytes.NewReader(src))
	return img, err
}

func fitTo800x480(src image.Image) image.Image {
	const W, H = Width, Height
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw == 0 || sh == 0 {
		return image.NewRGBA(image.Rect(0, 0, W, H))
	}
	scale := math.Max(float64(W)/float64(sw), float64(H)/float64(sh))
	nw := int(math.Round(float64(sw) * scale))
	nh := int(math.Round(float64(sh) * scale))
	scaled := image.NewRGBA(image.Rect(0, 0, nw, nh))
	xdraw.CatmullRom.Scale(scaled, scaled.Bounds(), src, sb, xdraw.Over, nil)

	ox := (nw - W) / 2
	oy := (nh - H) / 2
	out := image.NewRGBA(image.Rect(0, 0, W, H))
	xdraw.Copy(out, image.Point{}, scaled, image.Rect(ox, oy, ox+W, oy+H), xdraw.Src, nil)
	return out
}

func ditherTo1Bit(src image.Image) *image.Paletted {
	d := dither.NewDitherer([]color.Color{color.White, color.Black})
	d.Matrix = dither.FloydSteinberg
	d.Serpentine = true
	return d.DitherPaletted(src)
}
