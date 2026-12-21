// SPDX-License-Identifier: Apache-2.0

package picturetest

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
)

// PNG returns an encoded PNG of the given size. Keep the size small: the
// pixels are allocated.
func PNG(w, h int) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// JPEG returns an encoded JPEG of the given size.
func JPEG(w, h int) []byte {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, w, h)), nil); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// GIF returns an encoded GIF of the given size.
func GIF(w, h int) []byte {
	var buf bytes.Buffer
	pal := image.NewPaletted(image.Rect(0, 0, w, h), color.Palette{color.Black, color.White})
	if err := gif.Encode(&buf, pal, nil); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

// WebPLossy returns the header of a lossy WebP file that claims the size. Only
// the header is real: the image data is missing, which is enough for a size
// check and never decodes.
func WebPLossy(w, h int) []byte {
	p := []byte{0, 0, 0, 0x9d, 0x01, 0x2a, 0, 0, 0, 0}
	binary.LittleEndian.PutUint16(p[6:], uint16(w)) //nolint:gosec // Test sizes are small.
	binary.LittleEndian.PutUint16(p[8:], uint16(h)) //nolint:gosec // Test sizes are small.
	return riff("VP8 ", p)
}

// WebPLossless returns the header of a lossless WebP file that claims the size.
func WebPLossless(w, h int) []byte {
	p := make([]byte, 5)
	p[0] = 0x2f
	binary.LittleEndian.PutUint32(p[1:], uint32(w-1)|uint32(h-1)<<14) //nolint:gosec // Test sizes are small.
	return riff("VP8L", p)
}

// WebPExtended returns the header of an extended WebP file that claims the
// canvas size.
func WebPExtended(w, h int) []byte {
	p := make([]byte, 10)
	put24(p[4:], w-1)
	put24(p[7:], h-1)
	return riff("VP8X", p)
}

func put24(b []byte, v int) {
	b[0], b[1], b[2] = byte(v), byte(v>>8), byte(v>>16) //nolint:gosec // The low bytes are the point.
}

func riff(fourcc string, payload []byte) []byte {
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(4+8+len(payload))) //nolint:gosec // A few bytes.
	b.WriteString("WEBP")
	b.WriteString(fourcc)
	_ = binary.Write(&b, binary.LittleEndian, uint32(len(payload))) //nolint:gosec // A few bytes.
	b.Write(payload)
	return b.Bytes()
}
