// Package deckimage makes an exported image block's pixels from an evidence
// file (Report Composition REQ-RC-123 and REQ-RC-124): it reads the header
// first, decodes only PNG, JPEG and GIF, keeps the crop, fills each cover with
// opaque black and encodes a new PNG that carries no metadata.
package deckimage

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
)

const (
	// MaxPixels is the largest image a header may declare (REQ-RC-123).
	MaxPixels = 40_000_000
	// MaxSixteenBitPixels is the largest image a header declaring 16-bit
	// samples may declare. Such an image decodes at eight bytes a pixel, so
	// both bounds keep a decoded image within 160 MB (REQ-RC-123).
	MaxSixteenBitPixels = 20_000_000
	// MaxProgressiveSamples bounds a progressive JPEG's samples, summed over
	// its components at their sampling (REQ-RC-123). The progressive decoder
	// keeps every coefficient, four bytes a sample, until the last scan, so
	// the bound keeps them within 120 MB.
	MaxProgressiveSamples = 30_000_000
	// MaxEncodedBytes bounds the encoded result (REQ-RC-124).
	MaxEncodedBytes = 10 << 20
)

var (
	// ErrUnsupportedType: the bytes are not a PNG, JPEG or GIF this package
	// can decode, including a file cut short.
	ErrUnsupportedType = errors.New("deck image: not a decodable PNG, JPEG or GIF")
	// ErrTooManyPixels: the header declares more than MaxPixels, more than
	// MaxSixteenBitPixels with 16-bit samples, or a progressive JPEG of more
	// than MaxProgressiveSamples samples.
	ErrTooManyPixels = errors.New("deck image: header declares too many pixels")
	// ErrEncodedTooLarge: the encoded result exceeds MaxEncodedBytes.
	ErrEncodedTooLarge = errors.New("deck image: encoded image exceeds its bound")
	// ErrCropOutsideImage: the crop keeps no pixel of the image.
	ErrCropOutsideImage = errors.New("deck image: crop lies outside the image")
)

// Area is a crop or cover in the original's stored pixel grid. The grid is the
// decoded file as stored: orientation metadata is not applied, because no
// metadata is carried over. W and H are positive (Table 7-F3).
type Area struct {
	X, Y, W, H int64
}

type format struct {
	magic        [][]byte
	decodeConfig func([]byte) (image.Config, error)
	// bound refuses, before any decoding, a header whose decoding would pass
	// REQ-RC-123's memory bound.
	bound  func([]byte, image.Config) error
	decode func([]byte, image.Config) (image.Image, error)
}

var formats = []format{
	{
		magic:        [][]byte{[]byte("\x89PNG\r\n\x1a\n")},
		decodeConfig: func(file []byte) (image.Config, error) { return png.DecodeConfig(bytes.NewReader(file)) },
		bound:        pixelBound,
		decode:       func(file []byte, _ image.Config) (image.Image, error) { return png.Decode(bytes.NewReader(file)) },
	},
	{
		magic:        [][]byte{{0xff, 0xd8, 0xff}},
		decodeConfig: func(file []byte) (image.Config, error) { return jpeg.DecodeConfig(bytes.NewReader(file)) },
		bound:        jpegBound,
		decode:       func(file []byte, _ image.Config) (image.Image, error) { return jpeg.Decode(bytes.NewReader(file)) },
	},
	{
		magic:        [][]byte{[]byte("GIF87a"), []byte("GIF89a")},
		decodeConfig: func(file []byte) (image.Config, error) { return gif.DecodeConfig(bytes.NewReader(file)) },
		bound:        pixelBound,
		decode:       decodeFirstGIFFrame,
	},
}

// decodeFirstGIFFrame draws the first frame on the logical screen, as a
// browser shows a GIF before it animates; later frames are never decoded.
func decodeFirstGIFFrame(file []byte, config image.Config) (image.Image, error) {
	frame, err := gif.Decode(bytes.NewReader(file))
	if err != nil {
		return nil, err
	}
	screen := image.NewNRGBA(image.Rect(0, 0, config.Width, config.Height))
	draw.Draw(screen, frame.Bounds(), frame, frame.Bounds().Min, draw.Src)
	return screen, nil
}

// Render returns the PNG of file's pixels inside crop (all of them when crop
// is nil) with every cover filled opaque black. The same file, crop and covers
// always give the same bytes.
func Render(file []byte, crop *Area, covers []Area) ([]byte, error) {
	decoder, ok := detect(file)
	if !ok {
		return nil, ErrUnsupportedType
	}
	config, err := decoder.decodeConfig(file)
	if err != nil {
		return nil, ErrUnsupportedType
	}
	if config.Width < 1 || config.Height < 1 {
		return nil, ErrUnsupportedType
	}
	if err := decoder.bound(file, config); err != nil {
		return nil, err
	}
	bounds := image.Rect(0, 0, config.Width, config.Height)
	kept := bounds
	if crop != nil {
		var inside bool
		if kept, inside = clip(*crop, bounds); !inside {
			return nil, ErrCropOutsideImage
		}
	}
	decoded, err := decoder.decode(file, config)
	if err != nil || decoded.Bounds() != bounds {
		return nil, ErrUnsupportedType
	}
	pixels := keptPixels(decoded, kept)
	black := image.NewUniform(color.NRGBA{A: 0xff})
	for _, cover := range covers {
		if area, inside := clip(cover, kept); inside {
			draw.Draw(pixels, area, black, image.Point{}, draw.Src)
		}
	}
	var encoded bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.DefaultCompression}
	if err := encoder.Encode(&encoded, pixels); err != nil {
		return nil, err
	}
	if encoded.Len() > MaxEncodedBytes {
		return nil, ErrEncodedTooLarge
	}
	return encoded.Bytes(), nil
}

// pixelBound is the header bound for the colour model a header declares. Only
// PNG declares 16-bit samples; the decoders read every other model at 8 bits.
// A palette's model is a slice, so it compares unequal here without a panic.
func pixelBound(_ []byte, config image.Config) error {
	limit := int64(MaxPixels)
	switch config.ColorModel {
	case color.Gray16Model, color.RGBA64Model, color.NRGBA64Model:
		limit = MaxSixteenBitPixels
	}
	if int64(config.Width)*int64(config.Height) > limit {
		return ErrTooManyPixels
	}
	return nil
}

// jpegBound adds, for a progressive JPEG, the bound on its samples to the
// pixel bound.
func jpegBound(file []byte, config image.Config) error {
	if err := pixelBound(file, config); err != nil {
		return err
	}
	progressive, samples, ok := jpegFrame(file)
	switch {
	case !ok:
		return ErrUnsupportedType
	case progressive && samples > MaxProgressiveSamples:
		return ErrTooManyPixels
	}
	return nil
}

// jpegFrame reads a JPEG's frame header, the first SOFn segment before the
// first scan: whether it is progressive (SOF2), and its samples, the sum over
// its components of ceil(X*H/Hmax) * ceil(Y*V/Vmax) (ITU-T T.81 A.1.1). The
// walk is the builder's (apps/web/src/reportBuilder/view/storedImage.ts): a
// marker is 0xFF, any further 0xFF fill bytes, then its code; TEM and RSTn
// have no length. ok is false for anything else.
func jpegFrame(file []byte) (progressive bool, samples int64, ok bool) {
	for offset := 2; offset+4 <= len(file); {
		if file[offset] != 0xff {
			return false, 0, false
		}
		for offset+1 < len(file) && file[offset+1] == 0xff {
			offset++
		}
		if offset+4 > len(file) {
			return false, 0, false
		}
		marker := file[offset+1]
		if marker == 0x01 || marker >= 0xd0 && marker <= 0xd7 {
			offset += 2
			continue
		}
		if marker == 0xd8 || marker == 0xd9 || marker == 0xda {
			return false, 0, false
		}
		end := offset + 2 + int(binary.BigEndian.Uint16(file[offset+2:]))
		if end < offset+4 || end > len(file) {
			return false, 0, false
		}
		if marker < 0xc0 || marker > 0xcf || marker == 0xc4 || marker == 0xc8 || marker == 0xcc {
			offset = end
			continue
		}
		// P, Y, X, Nf, then three bytes a component: C, H<<4|V, Tq.
		segment := file[offset+4 : end]
		if len(segment) < 6 {
			return false, 0, false
		}
		height := int64(binary.BigEndian.Uint16(segment[1:]))
		width := int64(binary.BigEndian.Uint16(segment[3:]))
		components := int(segment[5])
		if components < 1 || len(segment) != 6+3*components {
			return false, 0, false
		}
		var hMax, vMax int64 = 1, 1
		for index := range components {
			sampling := segment[6+3*index+1]
			h, v := int64(sampling>>4), int64(sampling&0x0f)
			if h < 1 || v < 1 {
				return false, 0, false
			}
			hMax, vMax = max(hMax, h), max(vMax, v)
		}
		for index := range components {
			sampling := segment[6+3*index+1]
			h, v := int64(sampling>>4), int64(sampling&0x0f)
			samples += ceilDiv(width*h, hMax) * ceilDiv(height*v, vMax)
		}
		return marker == 0xc2, samples, true
	}
	return false, 0, false
}

func ceilDiv(a, b int64) int64 { return (a + b - 1) / b }

func detect(file []byte) (format, bool) {
	for _, candidate := range formats {
		for _, magic := range candidate.magic {
			if bytes.HasPrefix(file, magic) {
				return candidate, true
			}
		}
	}
	return format{}, false
}

// clip intersects an area with a rectangle in int64, so coordinates up to the
// document's finite-integer bound cannot overflow.
func clip(area Area, within image.Rectangle) (image.Rectangle, bool) {
	minX, minY := max(area.X, int64(within.Min.X)), max(area.Y, int64(within.Min.Y))
	maxX, maxY := min(area.X+area.W, int64(within.Max.X)), min(area.Y+area.H, int64(within.Max.Y))
	if area.W < 1 || area.H < 1 || minX >= maxX || minY >= maxY {
		return image.Rectangle{}, false
	}
	return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true
}

// keptPixels copies the kept area into a new non-premultiplied image whose
// origin is the kept area's origin. An NRGBA source is copied byte for byte;
// any other is converted.
func keptPixels(source image.Image, kept image.Rectangle) *image.NRGBA {
	pixels := image.NewNRGBA(kept)
	if nrgba, ok := source.(*image.NRGBA); ok {
		width := kept.Dx() * 4
		for y := kept.Min.Y; y < kept.Max.Y; y++ {
			from := nrgba.PixOffset(kept.Min.X, y)
			to := pixels.PixOffset(kept.Min.X, y)
			copy(pixels.Pix[to:to+width], nrgba.Pix[from:from+width])
		}
		return pixels
	}
	draw.Draw(pixels, kept, source, kept.Min, draw.Src)
	return pixels
}
