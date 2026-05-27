package render

import (
	"encoding/binary"
	"image"
	"io"
)

func EncodeBMP1(w io.Writer, img *image.Paletted) error {
	b := img.Bounds()
	width := b.Dx()
	height := b.Dy()
	rowBytes := ((width + 31) / 32) * 4
	imageSize := rowBytes * height
	const headerSize = 14 + 40 + 8
	fileSize := headerSize + imageSize

	fh := make([]byte, 14)
	fh[0] = 'B'
	fh[1] = 'M'
	binary.LittleEndian.PutUint32(fh[2:], uint32(fileSize))
	binary.LittleEndian.PutUint32(fh[10:], uint32(headerSize))
	if _, err := w.Write(fh); err != nil {
		return err
	}

	dib := make([]byte, 40)
	binary.LittleEndian.PutUint32(dib[0:], 40)
	binary.LittleEndian.PutUint32(dib[4:], uint32(width))
	binary.LittleEndian.PutUint32(dib[8:], uint32(height))
	binary.LittleEndian.PutUint16(dib[12:], 1)
	binary.LittleEndian.PutUint16(dib[14:], 1)
	binary.LittleEndian.PutUint32(dib[16:], 0)
	binary.LittleEndian.PutUint32(dib[20:], uint32(imageSize))
	binary.LittleEndian.PutUint32(dib[24:], 2835)
	binary.LittleEndian.PutUint32(dib[28:], 2835)
	binary.LittleEndian.PutUint32(dib[32:], 2)
	binary.LittleEndian.PutUint32(dib[36:], 0)
	if _, err := w.Write(dib); err != nil {
		return err
	}

	pal := []byte{
		0x00, 0x00, 0x00, 0x00,
		0xFF, 0xFF, 0xFF, 0x00,
	}
	if _, err := w.Write(pal); err != nil {
		return err
	}

	row := make([]byte, rowBytes)
	for y := height - 1; y >= 0; y-- {
		for i := range row {
			row[i] = 0
		}
		for x := 0; x < width; x++ {
			if img.ColorIndexAt(b.Min.X+x, b.Min.Y+y) == 0 {
				row[x/8] |= 1 << (7 - uint(x%8))
			}
		}
		if _, err := w.Write(row); err != nil {
			return err
		}
	}
	return nil
}
