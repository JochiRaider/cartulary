package deckimage_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"image"
	"image/color"
	"image/color/palette"
	"image/gif"
	"image/jpeg"
	"image/png"
	"math/rand/v2"
	"os"
	"runtime"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition/deckimage"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

// secret is a colour that appears only inside covered areas.
var secret = color.NRGBA{R: 13, G: 37, B: 201, A: 255}

func gradient(width, height int) *image.NRGBA {
	picture := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			picture.SetNRGBA(x, y, color.NRGBA{R: uint8(x * 7), G: uint8(y * 11), B: 90, A: uint8(128 + x%128)})
		}
	}
	return picture
}

func encodePNG(t *testing.T, picture image.Image) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, picture); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func decodePNG(t *testing.T, file []byte) *image.NRGBA {
	t.Helper()
	decoded, err := png.Decode(bytes.NewReader(file))
	if err != nil {
		t.Fatal(err)
	}
	out := image.NewNRGBA(decoded.Bounds())
	for y := decoded.Bounds().Min.Y; y < decoded.Bounds().Max.Y; y++ {
		for x := decoded.Bounds().Min.X; x < decoded.Bounds().Max.X; x++ {
			out.Set(x, y, decoded.At(x, y))
		}
	}
	return out
}

func render(t *testing.T, file []byte, crop *deckimage.Area, covers ...deckimage.Area) []byte {
	t.Helper()
	before := sha256.Sum256(file)
	out, err := deckimage.Render(file, crop, covers)
	if err != nil {
		t.Fatal(err)
	}
	if sha256.Sum256(file) != before {
		t.Fatal("rendering changed the original's bytes")
	}
	return out
}

func TestDeckImageRoundTripsEachFormat_Unit(t *testing.T) {
	source := gradient(37, 23)
	t.Run("png keeps every pixel exactly", func(t *testing.T) {
		got := decodePNG(t, render(t, encodePNG(t, source), nil))
		if !bytes.Equal(got.Pix, source.Pix) || got.Rect != source.Rect {
			t.Fatal("PNG pixels changed")
		}
	})
	t.Run("jpeg keeps the decoded pixels", func(t *testing.T) {
		var file bytes.Buffer
		if err := jpeg.Encode(&file, source, &jpeg.Options{Quality: 90}); err != nil {
			t.Fatal(err)
		}
		want, err := jpeg.Decode(bytes.NewReader(file.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		got := decodePNG(t, render(t, file.Bytes(), nil))
		for y := range 23 {
			for x := range 37 {
				if color.NRGBAModel.Convert(want.At(x, y)) != got.NRGBAAt(x, y) {
					t.Fatalf("JPEG pixel %d,%d changed", x, y)
				}
			}
		}
	})
	t.Run("gif shows its first frame on the logical screen", func(t *testing.T) {
		first := image.NewPaletted(image.Rect(2, 3, 12, 9), palette.Plan9)
		for i := range first.Pix {
			first.Pix[i] = uint8(i % 200)
		}
		second := image.NewPaletted(image.Rect(0, 0, 16, 12), palette.Plan9)
		var file bytes.Buffer
		if err := gif.EncodeAll(&file, &gif.GIF{Image: []*image.Paletted{first, second}, Delay: []int{10, 10}, Config: image.Config{Width: 16, Height: 12}}); err != nil {
			t.Fatal(err)
		}
		got := decodePNG(t, render(t, file.Bytes(), nil))
		if got.Rect != image.Rect(0, 0, 16, 12) {
			t.Fatalf("GIF bounds %v", got.Rect)
		}
		for y := range 12 {
			for x := range 16 {
				want := color.NRGBA{}
				if (image.Point{X: x, Y: y}).In(first.Rect) {
					want = color.NRGBAModel.Convert(first.At(x, y)).(color.NRGBA)
				}
				if got.NRGBAAt(x, y) != want {
					t.Fatalf("GIF pixel %d,%d = %v want %v", x, y, got.NRGBAAt(x, y), want)
				}
			}
		}
	})
}

func TestDeckImageCropsAndCovers_Unit(t *testing.T) {
	source := gradient(40, 30)
	for y := 10; y < 14; y++ {
		for x := 20; x < 26; x++ {
			source.SetNRGBA(x, y, secret)
		}
	}
	file := encodePNG(t, source)
	t.Run("a cover leaves no covered value", func(t *testing.T) {
		got := decodePNG(t, render(t, file, nil, deckimage.Area{X: 20, Y: 10, W: 6, H: 4}))
		for y := range 30 {
			for x := range 40 {
				pixel := got.NRGBAAt(x, y)
				if pixel == secret {
					t.Fatalf("covered value survives at %d,%d", x, y)
				}
				inside := x >= 20 && x < 26 && y >= 10 && y < 14
				if inside && pixel != (color.NRGBA{A: 255}) || !inside && pixel != source.NRGBAAt(x, y) {
					t.Fatalf("pixel %d,%d = %v", x, y, pixel)
				}
			}
		}
	})
	t.Run("a crop keeps exactly its area, clipped to the image", func(t *testing.T) {
		got := decodePNG(t, render(t, file, &deckimage.Area{X: 30, Y: -5, W: 50, H: 10}))
		if got.Rect.Dx() != 10 || got.Rect.Dy() != 5 {
			t.Fatalf("cropped size %v", got.Rect)
		}
		for y := range 5 {
			for x := range 10 {
				if got.NRGBAAt(x, y) != source.NRGBAAt(30+x, y) {
					t.Fatalf("cropped pixel %d,%d changed", x, y)
				}
			}
		}
	})
	t.Run("a cover outside the crop changes nothing", func(t *testing.T) {
		crop := &deckimage.Area{X: 0, Y: 0, W: 10, H: 10}
		if !bytes.Equal(render(t, file, crop), render(t, file, crop, deckimage.Area{X: 20, Y: 10, W: 6, H: 4})) {
			t.Fatal("a cover outside the crop changed the image")
		}
	})
	t.Run("a crop that keeps no pixel is refused", func(t *testing.T) {
		for _, crop := range []deckimage.Area{{X: 40, Y: 0, W: 5, H: 5}, {X: -9, Y: -9, W: 9, H: 40}, {X: 1 << 53, Y: 1 << 53, W: 1 << 53, H: 1 << 53}} {
			if _, err := deckimage.Render(file, &crop, nil); !errors.Is(err, deckimage.ErrCropOutsideImage) {
				t.Fatalf("crop %v: %v", crop, err)
			}
		}
	})
	t.Run("the same file, crop and covers give the same bytes", func(t *testing.T) {
		crop := &deckimage.Area{X: 3, Y: 4, W: 30, H: 20}
		cover := deckimage.Area{X: 20, Y: 10, W: 6, H: 4}
		if !bytes.Equal(render(t, file, crop, cover), render(t, bytes.Clone(file), crop, cover)) {
			t.Fatal("two renders differ")
		}
	})
}

func pngChunks(t *testing.T, file []byte) []string {
	t.Helper()
	var names []string
	for rest := file[8:]; len(rest) >= 12; {
		length := binary.BigEndian.Uint32(rest)
		names = append(names, string(rest[4:8]))
		rest = rest[12+length:]
	}
	return names
}

func withChunk(file []byte, name string, data []byte) []byte {
	chunk := binary.BigEndian.AppendUint32(nil, uint32(len(data)))
	chunk = append(chunk, name...)
	chunk = append(chunk, data...)
	chunk = binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(append([]byte(name), data...)))
	// After the signature and the 25-byte IHDR chunk.
	return append(append(bytes.Clone(file[:33]), chunk...), file[33:]...)
}

func TestDeckImageCarriesNoMetadata_Unit(t *testing.T) {
	source := gradient(8, 8)
	tagged := withChunk(encodePNG(t, source), "tEXt", []byte("Author\x00Jane Analyst GPS 51.5N"))
	tagged = withChunk(tagged, "gAMA", []byte{0, 0, 0xb1, 0x8f})
	var jpegFile bytes.Buffer
	if err := jpeg.Encode(&jpegFile, source, nil); err != nil {
		t.Fatal(err)
	}
	payload := []byte("Exif\x00\x00GPS 51.5N Jane Analyst ")
	exif := append(binary.BigEndian.AppendUint16([]byte{0xff, 0xe1}, uint16(2+len(payload))), payload...)
	taggedJPEG := append(append([]byte{0xff, 0xd8}, exif...), jpegFile.Bytes()[2:]...)
	for name, file := range map[string][]byte{"png": tagged, "jpeg": taggedJPEG} {
		out := render(t, file, nil)
		if chunks := pngChunks(t, out); chunks[0] != "IHDR" || chunks[len(chunks)-1] != "IEND" {
			t.Fatalf("%s: chunks %v", name, chunks)
		} else {
			for _, chunk := range chunks[1 : len(chunks)-1] {
				if chunk != "IDAT" {
					t.Fatalf("%s: encoded image carries %s", name, chunk)
				}
			}
		}
		if bytes.Contains(out, []byte("Jane")) || bytes.Contains(out, []byte("GPS")) {
			t.Fatalf("%s: metadata survived", name)
		}
	}
}

func pngHeader(width, height uint32) []byte {
	return pngHeaderWith(width, height, 8, 6)
}

// pngHeaderWith is a PNG signature and an IHDR chunk with the given sample
// depth and colour type, and no image data.
func pngHeaderWith(width, height uint32, bitDepth, colorType byte) []byte {
	data := binary.BigEndian.AppendUint32(nil, width)
	data = binary.BigEndian.AppendUint32(data, height)
	data = append(data, bitDepth, colorType, 0, 0, 0)
	return append([]byte("\x89PNG\r\n\x1a\n"), pngChunk("IHDR", data)...)
}

func pngChunk(kind string, data []byte) []byte {
	chunk := binary.BigEndian.AppendUint32(nil, uint32(len(data)))
	chunk = append(chunk, kind...)
	chunk = append(chunk, data...)
	return binary.BigEndian.AppendUint32(chunk, crc32.ChecksumIEEE(append([]byte(kind), data...)))
}

// jpegHeader is a JFIF segment and a frame header; Go reads the size from
// the frame header once it has seen JFIF.
func jpegHeader(width, height uint16) []byte {
	return jpegFrameHeader(0xc0, width, height, 0x11)
}

// jpegFrameHeader is a JPEG cut off after its frame header: SOFn marker, the
// size, and one component for each H<<4|V sampling byte.
func jpegFrameHeader(marker byte, width, height uint16, sampling ...byte) []byte {
	frame := []byte{0xff, 0xd8, 0xff, 0xe0, 0, 16, 'J', 'F', 'I', 'F', 0, 1, 1, 0, 0, 1, 0, 1, 0, 0}
	frame = append(frame, 0xff, marker)
	frame = binary.BigEndian.AppendUint16(frame, uint16(8+3*len(sampling)))
	frame = append(frame, 8)
	frame = binary.BigEndian.AppendUint16(frame, height)
	frame = binary.BigEndian.AppendUint16(frame, width)
	frame = append(frame, byte(len(sampling)))
	for index, value := range sampling {
		frame = append(frame, byte(index+1), value, 0)
	}
	return frame
}

func gifHeader(width, height uint16) []byte {
	header := []byte("GIF89a")
	header = binary.LittleEndian.AppendUint16(header, width)
	header = binary.LittleEndian.AppendUint16(header, height)
	return append(header, 0, 0, 0)
}

func TestDeckImageRefusesHostileFiles_Unit(t *testing.T) {
	t.Run("a huge declared size is refused before decoding", func(t *testing.T) {
		for name, file := range map[string][]byte{
			"png":                      pngHeader(100_000, 100_000),
			"jpeg":                     jpegHeader(65_000, 65_000),
			"gif":                      gifHeader(65_535, 65_535),
			"one over the pixel bound": pngHeader(40_000_001, 1),
		} {
			runtime.GC()
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			_, err := deckimage.Render(file, nil, nil)
			runtime.ReadMemStats(&after)
			if !errors.Is(err, deckimage.ErrTooManyPixels) {
				t.Fatalf("%s: %v", name, err)
			}
			if grew := after.TotalAlloc - before.TotalAlloc; grew > 10<<20 {
				t.Fatalf("%s: refusing allocated %d bytes", name, grew)
			}
		}
	})
	t.Run("exactly the pixel bound passes the size check", func(t *testing.T) {
		// The body is missing, so decoding then fails as a bad file.
		if _, err := deckimage.Render(pngHeader(8_000, 5_000), nil, nil); !errors.Is(err, deckimage.ErrUnsupportedType) {
			t.Fatalf("a header at the bound: %v", err)
		}
	})
	t.Run("16-bit samples halve the pixel bound", func(t *testing.T) {
		// Grey, RGB, grey with alpha and RGBA, each with 16-bit samples.
		for _, colorType := range []byte{0, 2, 4, 6} {
			if _, err := deckimage.Render(pngHeaderWith(5_000, 4_001, 16, colorType), nil, nil); !errors.Is(err, deckimage.ErrTooManyPixels) {
				t.Fatalf("colour type %d, one row over the 16-bit bound: %v", colorType, err)
			}
			if _, err := deckimage.Render(pngHeaderWith(5_000, 4_000, 16, colorType), nil, nil); !errors.Is(err, deckimage.ErrUnsupportedType) {
				t.Fatalf("colour type %d, at the 16-bit bound: %v", colorType, err)
			}
		}
		// The same size with 8-bit samples or a palette is within MaxPixels.
		// Go reads a paletted header's size once it reaches the image data.
		paletted := append(pngHeaderWith(5_000, 4_001, 8, 3), pngChunk("PLTE", []byte{0, 0, 0})...)
		paletted = append(paletted, pngChunk("IDAT", nil)...)
		for _, header := range [][]byte{pngHeaderWith(5_000, 4_001, 8, 6), paletted} {
			if _, err := deckimage.Render(header, nil, nil); !errors.Is(err, deckimage.ErrUnsupportedType) {
				t.Fatalf("an 8-bit header over the 16-bit bound: %v", err)
			}
		}
	})
	t.Run("a progressive JPEG is bounded by its samples", func(t *testing.T) {
		// 30 million samples: 10 million pixels in full colour, 20 million
		// at 4:2:0, 30 million in grey. One row more passes the bound; the
		// same sizes as baseline JPEG are within MaxPixels.
		for name, frame := range map[string]struct {
			width, height uint16
			sampling      []byte
		}{
			"4:4:4": {5_000, 6_000, []byte{0x11, 0x11, 0x11}},
			"4:2:0": {5_000, 4_000, []byte{0x22, 0x11, 0x11}},
			"grey":  {6_000, 5_000, []byte{0x11}},
		} {
			height := frame.height
			if name == "4:4:4" {
				height = 2_000
			}
			if _, err := deckimage.Render(jpegFrameHeader(0xc2, frame.width, height, frame.sampling...), nil, nil); !errors.Is(err, deckimage.ErrUnsupportedType) {
				t.Fatalf("%s at the bound: %v", name, err)
			}
			if _, err := deckimage.Render(jpegFrameHeader(0xc2, frame.width, height+1, frame.sampling...), nil, nil); !errors.Is(err, deckimage.ErrTooManyPixels) {
				t.Fatalf("%s one row over the bound: %v", name, err)
			}
			if _, err := deckimage.Render(jpegFrameHeader(0xc0, frame.width, height+1, frame.sampling...), nil, nil); !errors.Is(err, deckimage.ErrUnsupportedType) {
				t.Fatalf("%s as baseline: %v", name, err)
			}
		}
	})
	file := encodePNG(t, gradient(12, 9))
	var jpegFile, gifFile bytes.Buffer
	if err := jpeg.Encode(&jpegFile, gradient(12, 9), nil); err != nil {
		t.Fatal(err)
	}
	if err := gif.Encode(&gifFile, gradient(12, 9), nil); err != nil {
		t.Fatal(err)
	}
	t.Run("a JPEG whose segments do not chain is refused", func(t *testing.T) {
		// A segment length running past its bytes, as a decoder that skips
		// junk would accept. Such junk could hide a progressive frame header.
		broken := append([]byte{0xff, 0xd8, 0xff, 0xe1, 0, 9}, []byte("Exif\x00\x00")...)
		broken = append(broken, jpegFile.Bytes()[2:]...)
		if _, err := deckimage.Render(broken, nil, nil); !errors.Is(err, deckimage.ErrUnsupportedType) {
			t.Fatalf("a JPEG with junk between segments: %v", err)
		}
	})
	t.Run("other types and cut-off files are refused", func(t *testing.T) {
		for name, bad := range map[string][]byte{
			"empty":       nil,
			"webp":        []byte("RIFF\x24\x00\x00\x00WEBPVP8 "),
			"bmp":         append([]byte("BM"), make([]byte, 60)...),
			"tiff":        []byte("II*\x00\x08\x00\x00\x00"),
			"svg":         []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`),
			"cut png":     file[:len(file)-20],
			"cut jpeg":    jpegFile.Bytes()[:jpegFile.Len()/2],
			"cut gif":     gifFile.Bytes()[:gifFile.Len()/2],
			"zero pixels": pngHeader(0, 5),
		} {
			if _, err := deckimage.Render(bad, nil, nil); !errors.Is(err, deckimage.ErrUnsupportedType) {
				t.Fatalf("%s: %v", name, err)
			}
		}
	})
	t.Run("data after the image is not copied", func(t *testing.T) {
		for name, good := range map[string][]byte{"png": file, "jpeg": jpegFile.Bytes(), "gif": gifFile.Bytes()} {
			padded := append(bytes.Clone(good), []byte("trailing secret payload")...)
			if !bytes.Equal(render(t, padded, nil), render(t, good, nil)) {
				t.Fatalf("%s: trailing data changed the image", name)
			}
		}
	})
	t.Run("an encoded image over 10 MiB is refused", func(t *testing.T) {
		noise := image.NewNRGBA(image.Rect(0, 0, 1900, 1400))
		random := rand.New(rand.NewPCG(1, 2))
		for i := range noise.Pix {
			noise.Pix[i] = uint8(random.Uint32())
		}
		var large bytes.Buffer
		if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&large, noise); err != nil {
			t.Fatal(err)
		}
		if _, err := deckimage.Render(large.Bytes(), nil, nil); !errors.Is(err, deckimage.ErrEncodedTooLarge) {
			t.Fatalf("noise image: %v", err)
		}
		if _, err := deckimage.Render(large.Bytes(), &deckimage.Area{X: 0, Y: 0, W: 1900, H: 700}, nil); err != nil {
			t.Fatalf("half of it: %v", err)
		}
	})
}

// TestWalkthroughCoveredImage_Unit checks the PNG prior to Chromium's PDF
// encoding, which strips metadata and can embed a picture more than once.
func TestWalkthroughCoveredImage_Unit(t *testing.T) {
	const root = "fixtures/report-builder/v4/identity/"
	read := func(name string) []byte {
		t.Helper()
		//cartulary:reads fixtures/report-builder/v4
		data, err := os.ReadFile(checkout.Path(t, root+name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	// Only the image blocks are read here: a text block's content is the
	// module's own to decode.
	var deck struct {
		Slides []struct {
			Rows []struct {
				Columns []struct {
					Blocks []struct {
						BlockID string                       `json:"block_id"`
						Image   *reportcomposition.ImageBody `json:"image"`
					} `json:"blocks"`
				} `json:"columns"`
			} `json:"rows"`
		} `json:"slides"`
	}
	if err := json.Unmarshal(read("decks/walkthrough.v3.json"), &deck); err != nil {
		t.Fatal(err)
	}
	var table *reportcomposition.ImageBody
	for _, slide := range deck.Slides {
		for _, row := range slide.Rows {
			for _, column := range row.Columns {
				for _, block := range column.Blocks {
					if block.BlockID == "covered-table" {
						if table != nil {
							t.Fatal("repeated table")
						}
						table = block.Image
					}
				}
			}
		}
	}
	if table == nil || table.Crop == nil || len(table.Covers) != 1 {
		t.Fatal("missing covered table, crop or cover")
	}
	file := read("images/sign-ins.png")
	if fmt.Sprintf("%x", sha256.Sum256(file)) != table.FileSHA256 {
		t.Fatal("unbound table")
	}
	area := func(a reportcomposition.Area) deckimage.Area { return deckimage.Area{X: a.X, Y: a.Y, W: a.W, H: a.H} }
	crop, cover := area(*table.Crop), area(table.Covers[0])
	pngBytes := render(t, file, &crop, cover)
	if !bytes.Equal(pngBytes, render(t, file, &crop, cover)) {
		t.Fatal("render changed between calls")
	}
	chunks := pngChunks(t, pngBytes)
	if len(chunks) < 3 || chunks[0] != "IHDR" || chunks[len(chunks)-1] != "IEND" {
		t.Fatalf("PNG chunks %v", chunks)
	}
	for _, chunk := range chunks[1 : len(chunks)-1] {
		if chunk != "IDAT" {
			t.Fatalf("PNG carries %s", chunk)
		}
	}
	original, got := decodePNG(t, file), decodePNG(t, pngBytes)
	if got.Bounds() != image.Rect(0, 0, int(crop.W), int(crop.H)) {
		t.Fatalf("crop bounds %v", got.Bounds())
	}
	covered := image.Rect(int(cover.X), int(cover.Y), int(cover.X+cover.W), int(cover.Y+cover.H))
	if covered.Empty() || !covered.In(got.Bounds().Add(image.Pt(int(crop.X), int(crop.Y)))) {
		t.Fatal("cover outside crop")
	}
	changed := false
	for y := range got.Rect.Dy() {
		for x := range got.Rect.Dx() {
			src := image.Pt(x+int(crop.X), y+int(crop.Y))
			want := original.NRGBAAt(src.X, src.Y)
			if src.In(covered) {
				black := color.NRGBA{A: 255}
				changed = changed || want != black
				want = black
			}
			if got.NRGBAAt(x, y) != want {
				t.Fatalf("pixel mismatch at %d,%d", x, y)
			}
		}
	}
	if !changed {
		t.Fatal("cover hides no non-black pixels")
	}
}
