// SPDX-License-Identifier: Apache-2.0

package picture_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ostendorf-cloud/wishlist/internal/picture"
	"github.com/ostendorf-cloud/wishlist/internal/picture/picturetest"
)

func TestInspect(t *testing.T) {
	t.Parallel()
	padded := func(b []byte, n int) []byte {
		return append(bytes.Clone(b), make([]byte, n-len(b))...)
	}
	tests := []struct {
		name     string
		in       []byte
		wantType string
		wantW    int
		wantH    int
		wantErr  error
	}{
		{name: "png", in: picturetest.PNG(3, 2), wantType: picture.TypePNG, wantW: 3, wantH: 2},
		{name: "jpeg", in: picturetest.JPEG(4, 5), wantType: picture.TypeJPEG, wantW: 4, wantH: 5},
		{name: "gif", in: picturetest.GIF(6, 7), wantType: picture.TypeGIF, wantW: 6, wantH: 7},
		{name: "webp lossy", in: picturetest.WebPLossy(800, 600), wantType: picture.TypeWebP, wantW: 800, wantH: 600},
		{name: "webp lossless", in: picturetest.WebPLossless(640, 480), wantType: picture.TypeWebP, wantW: 640, wantH: 480},
		{name: "webp extended", in: picturetest.WebPExtended(1024, 768), wantType: picture.TypeWebP, wantW: 1024, wantH: 768},
		{name: "extended width crossing a byte", in: picturetest.WebPExtended(256, 257), wantType: picture.TypeWebP, wantW: 256, wantH: 257},
		{name: "longest side", in: picturetest.WebPLossless(picture.MaxSide, 1), wantType: picture.TypeWebP, wantW: picture.MaxSide, wantH: 1},
		{name: "largest area", in: picturetest.WebPExtended(6000, 4000), wantType: picture.TypeWebP, wantW: 6000, wantH: 4000},
		{name: "exactly the byte limit", in: padded(picturetest.PNG(1, 1), picture.MaxBytes), wantType: picture.TypePNG, wantW: 1, wantH: 1},

		{name: "empty", in: nil, wantErr: picture.ErrEmpty},
		{name: "one byte over the limit", in: padded(picturetest.PNG(1, 1), picture.MaxBytes+1), wantErr: picture.ErrTooLarge},
		{name: "plain text", in: []byte("hello"), wantErr: picture.ErrUnsupported},
		{name: "html", in: []byte("<!DOCTYPE html><html><script>alert(1)</script>"), wantErr: picture.ErrUnsupported},
		{name: "svg", in: []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), wantErr: picture.ErrUnsupported},
		{name: "pdf", in: []byte("%PDF-1.7 not a picture"), wantErr: picture.ErrUnsupported},
		{name: "bmp", in: []byte("BM\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00"), wantErr: picture.ErrUnsupported},
		{name: "png signature without a header", in: []byte("\x89PNG\r\n\x1a\n"), wantErr: picture.ErrUnreadable},
		{name: "truncated jpeg", in: picturetest.JPEG(4, 4)[:6], wantErr: picture.ErrUnreadable},
		{name: "side one over the limit", in: picturetest.WebPLossless(picture.MaxSide+1, 1), wantErr: picture.ErrDimensions},
		{name: "area one row over the limit", in: picturetest.WebPExtended(6000, 4001), wantErr: picture.ErrDimensions},
		{name: "webp of zero width", in: picturetest.WebPLossy(0, 10), wantErr: picture.ErrDimensions},
		{name: "webp with a lossless signature and no size", in: []byte("RIFF\x00\x00\x00\x00WEBPVP8L\x00\x00\x00\x00\x00\x00\x00\x00"), wantErr: picture.ErrUnreadable},
		{name: "wide png over the side limit", in: picturetest.PNG(picture.MaxSide+1, 1), wantErr: picture.ErrDimensions},
		{name: "webp container without a chunk", in: []byte("RIFF\x00\x00\x00\x00WEBPVP"), wantErr: picture.ErrUnreadable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := picture.Inspect(bytes.NewReader(tt.in))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Inspect() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if got.Type != tt.wantType || got.Width != tt.wantW || got.Height != tt.wantH {
				t.Fatalf("Inspect() = %s %dx%d, want %s %dx%d", got.Type, got.Width, got.Height, tt.wantType, tt.wantW, tt.wantH)
			}
			if !bytes.Equal(got.Data, tt.in) {
				t.Fatal("Inspect() changed the bytes")
			}
		})
	}
}

func TestInspect_ReaderError(t *testing.T) {
	t.Parallel()
	boom := errors.New("boom")
	_, err := picture.Inspect(iotest.ErrReader(boom))
	if !errors.Is(err, boom) {
		t.Fatalf("Inspect() error = %v, want the reader's error", err)
	}
}

// TestInspect_ReadsNoMoreThanTheLimit feeds an endless reader: the call must
// end with ErrTooLarge instead of reading on.
func TestInspect_ReadsNoMoreThanTheLimit(t *testing.T) {
	t.Parallel()
	endless := iotest.DataErrReader(strings.NewReader(strings.Repeat("a", picture.MaxBytes+10)))
	_, err := picture.Inspect(endless)
	if !errors.Is(err, picture.ErrTooLarge) {
		t.Fatalf("Inspect() error = %v, want ErrTooLarge", err)
	}
}

func TestNewKey(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for range 100 {
		key, err := picture.NewKey()
		if err != nil {
			t.Fatalf("NewKey() error = %v", err)
		}
		if !strings.HasPrefix(key, "pictures/") || len(key) != len("pictures/")+32 {
			t.Fatalf("NewKey() = %q", key)
		}
		if seen[key] {
			t.Fatalf("NewKey() repeated %q", key)
		}
		seen[key] = true
	}
}
