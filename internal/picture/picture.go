// SPDX-License-Identifier: Apache-2.0

// Package picture checks the pictures of wishes and serves them from the API.
//
// A picture comes from an upload, which is the only input: the server never fetches an address a
// person typed to get one, so no outbound request is made here. What a person sends is untrusted
// bytes. Inspect decides what they are from the bytes alone: the type is sniffed, the size and the
// dimensions are bounded, and neither a client filename nor a client content type is looked at.
// The object key is random and made on the server (NewKey).
//
// Serve answers a request for a picture. The package imports only the standard library and the
// object store client, so it can never reach the tables of lists, wishes or reservations: which
// key a request may read comes from the access lookup of the caller (boundary_test.go).
package picture

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"io"
	"net/http"

	// The decoders register their formats with image.DecodeConfig. Only the
	// headers are read, a picture is never decoded in full here.
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

const (
	// MaxBytes is the largest picture the server accepts.
	MaxBytes = 5 << 20
	// MaxSide is the longest side in pixels.
	MaxSide = 6000
	// MaxPixels bounds the area, because a browser decodes the whole bitmap.
	MaxPixels = 24_000_000
)

var (
	// ErrEmpty is returned for a body without a byte.
	ErrEmpty = errors.New("picture is empty")
	// ErrTooLarge is returned for a body over MaxBytes.
	ErrTooLarge = errors.New("picture is too large")
	// ErrUnsupported is returned for bytes that are no accepted image type.
	ErrUnsupported = errors.New("picture type is not supported")
	// ErrUnreadable is returned for bytes with the signature of an accepted type
	// whose header cannot be read: a truncated or a made up file.
	ErrUnreadable = errors.New("picture cannot be read")
	// ErrDimensions is returned for an image with a size over the limits.
	ErrDimensions = errors.New("picture dimensions are not acceptable")
)

// Accepted image types, the only values Image.Type and the response content
// type ever take.
const (
	TypeJPEG = "image/jpeg"
	TypePNG  = "image/png"
	TypeGIF  = "image/gif"
	TypeWebP = "image/webp"
)

// Image is a picture that passed Inspect.
type Image struct {
	// Type is one of the accepted types, found from the bytes.
	Type          string
	Width, Height int
	Data          []byte
}

// Inspect reads at most MaxBytes of r and checks them. The reader is not
// closed. A reader that fails returns its error unchanged, so the caller can
// tell a size limit it set itself (http.MaxBytesError) from the rest.
func Inspect(r io.Reader) (Image, error) {
	// One byte more than allowed tells a full body from a truncated one.
	data, err := io.ReadAll(io.LimitReader(r, MaxBytes+1))
	if err != nil {
		return Image{}, fmt.Errorf("read picture: %w", err)
	}
	if len(data) == 0 {
		return Image{}, ErrEmpty
	}
	if len(data) > MaxBytes {
		return Image{}, ErrTooLarge
	}
	typ := http.DetectContentType(data)
	var w, h int
	switch typ {
	case TypeJPEG, TypePNG, TypeGIF:
		cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			return Image{}, fmt.Errorf("%w: %w", ErrUnreadable, err)
		}
		w, h = cfg.Width, cfg.Height
	case TypeWebP:
		w, h, err = webpSize(data)
		if err != nil {
			return Image{}, fmt.Errorf("%w: %w", ErrUnreadable, err)
		}
	default:
		return Image{}, ErrUnsupported
	}
	if w < 1 || h < 1 || w > MaxSide || h > MaxSide || w*h > MaxPixels {
		return Image{}, ErrDimensions
	}
	return Image{Type: typ, Width: w, Height: h, Data: data}, nil
}

// webpSize reads the canvas size from the first chunk of a WebP file: lossy
// (VP8), lossless (VP8L) or extended (VP8X). The standard library has no WebP
// decoder, and the size is all that is needed.
func webpSize(b []byte) (width, height int, err error) {
	if len(b) < 20 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WEBP" {
		return 0, 0, errors.New("not a webp container")
	}
	chunk, p := string(b[12:16]), b[20:]
	switch chunk {
	case "VP8 ":
		if len(p) < 10 || p[3] != 0x9d || p[4] != 0x01 || p[5] != 0x2a {
			return 0, 0, errors.New("bad lossy header")
		}
		return int(binary.LittleEndian.Uint16(p[6:8]) & 0x3fff), int(binary.LittleEndian.Uint16(p[8:10]) & 0x3fff), nil
	case "VP8L":
		if len(p) < 5 || p[0] != 0x2f {
			return 0, 0, errors.New("bad lossless header")
		}
		bits := binary.LittleEndian.Uint32(p[1:5])
		return int(bits&0x3fff) + 1, int(bits>>14&0x3fff) + 1, nil
	case "VP8X":
		if len(p) < 10 {
			return 0, 0, errors.New("bad extended header")
		}
		return 1 + (int(p[4]) | int(p[5])<<8 | int(p[6])<<16), 1 + (int(p[7]) | int(p[8])<<8 | int(p[9])<<16), nil
	default:
		return 0, 0, errors.New("unknown webp chunk")
	}
}

// NewKey returns a random object key. It carries nothing from the upload: no
// filename, no type, no owner and no wish.
func NewKey() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("make picture key: %w", err)
	}
	return "pictures/" + hex.EncodeToString(b[:]), nil
}
