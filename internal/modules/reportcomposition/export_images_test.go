package reportcomposition

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/png"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/evidence/imageport"
)

type fakeImageReader struct {
	file  imageport.File
	err   error
	reads []uuid.UUID
}

func (reader *fakeImageReader) Read(_ context.Context, incidentID, recordID uuid.UUID) (imageport.File, error) {
	reader.reads = append(reader.reads, incidentID, recordID)
	return reader.file, reader.err
}

func TestCompositionExportImageReasons_Unit(t *testing.T) {
	incidentID, recordID := uuid.New(), uuid.New()
	var screenshot bytes.Buffer
	if err := png.Encode(&screenshot, image.NewGray(image.Rect(0, 0, 4, 3))); err != nil {
		t.Fatal(err)
	}
	// file is a file as the reader returns it; on reads blocks set up on it.
	file := func(content []byte) imageport.File {
		digest := sha256.Sum256(content)
		return imageport.File{Bytes: content, SizeBytes: int64(len(content)), SHA256: hex.EncodeToString(digest[:])}
	}
	on := func(content []byte) ImageBody {
		return ImageBody{EvidenceRecordID: recordID.String(), FileSHA256: file(content).SHA256, Covers: []Area{{X: 0, Y: 0, W: 1, H: 1}}, Marks: []Mark{}}
	}
	body := func() ImageBody { return on(screenshot.Bytes()) }
	webp, gif := []byte("RIFF\x24\x00\x00\x00WEBPVP8 "), []byte("GIF89a\xff\xff\xff\xff\x00\x00\x00")
	var replacement bytes.Buffer
	if err := png.Encode(&replacement, image.NewGray(image.Rect(0, 0, 3, 4))); err != nil {
		t.Fatal(err)
	}
	outside := body()
	outside.Crop = &Area{X: 100, Y: 100, W: 5, H: 5}
	cases := []struct {
		name   string
		reader *fakeImageReader
		body   ImageBody
		want   *imageFailure
	}{
		{"not a record identifier", &fakeImageReader{}, ImageBody{EvidenceRecordID: "evidence-1"}, imageUnavailable("not_found")},
		{"missing or another incident's", &fakeImageReader{err: imageport.ErrNotFound}, body(), imageUnavailable("not_found")},
		{"no file", &fakeImageReader{err: &imageport.Unavailable{ReasonCode: "no_visible_blob"}}, body(), imageUnavailable("not_uploaded")},
		{"upload pending", &fakeImageReader{err: &imageport.Unavailable{ReasonCode: "blob_pending"}}, body(), imageUnavailable("not_uploaded")},
		{"upload failed", &fakeImageReader{err: &imageport.Unavailable{ReasonCode: "blob_failed"}}, body(), imageUnavailable("not_uploaded")},
		{"quarantined", &fakeImageReader{err: &imageport.Unavailable{ReasonCode: "evidence_quarantined"}}, body(), imageUnavailable("quarantined")},
		{"missing or altered bytes", &fakeImageReader{err: &imageport.Unavailable{ReasonCode: "blob_missing"}}, body(), imageUnavailable("file_unavailable")},
		{"inconsistent", &fakeImageReader{err: &imageport.Unavailable{ReasonCode: "evidence_inconsistent"}}, body(), imageUnavailable("not_previewable")},
		{"not an image", &fakeImageReader{err: &imageport.Unavailable{ReasonCode: "unsupported_preview"}}, body(), imageUnavailable("not_previewable")},
		{"over the preview ceiling", &fakeImageReader{err: &imageport.Unavailable{ReasonCode: "preview_payload_too_large"}}, body(), imageUnavailable("too_large")},
		{"an image type the export cannot decode", &fakeImageReader{file: file(webp)}, on(webp), imageUnavailable("unsupported_type")},
		{"too many pixels", &fakeImageReader{file: file(gif)}, on(gif), imageUnavailable("too_large")},
		{"a crop that keeps no pixel", &fakeImageReader{file: file(screenshot.Bytes())}, outside, imageUnavailable("crop_outside_image")},
		{"a file replaced after the covers were set", &fakeImageReader{file: file(replacement.Bytes())}, body(), imageUnavailable("file_changed")},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			pixels, failure, err := exportImagePNG(context.Background(), test.reader, incidentID, test.body)
			if err != nil || pixels != nil || failure == nil || *failure != *test.want {
				t.Fatalf("got %v, %v, %v; want %v", len(pixels), failure, err, test.want)
			}
		})
	}
	t.Run("an encoded image over its bound", func(t *testing.T) {
		noise := image.NewNRGBA(image.Rect(0, 0, 1900, 1400))
		random := rand.New(rand.NewPCG(3, 4))
		for i := range noise.Pix {
			noise.Pix[i] = uint8(random.Uint32())
		}
		var large bytes.Buffer
		if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&large, noise); err != nil {
			t.Fatal(err)
		}
		_, failure, err := exportImagePNG(context.Background(), &fakeImageReader{file: file(large.Bytes())}, incidentID, on(large.Bytes()))
		if err != nil || failure == nil || *failure != (imageFailure{ReasonCode: "image_too_large"}) {
			t.Fatalf("got %v, %v", failure, err)
		}
	})
	t.Run("the reader is asked for the deck's incident and the block's record", func(t *testing.T) {
		reader := &fakeImageReader{file: file(screenshot.Bytes())}
		pixels, failure, err := exportImagePNG(context.Background(), reader, incidentID, body())
		if err != nil || failure != nil || !bytes.HasPrefix(pixels, []byte("\x89PNG")) {
			t.Fatalf("got %d bytes, %v, %v", len(pixels), failure, err)
		}
		if len(reader.reads) != 2 || reader.reads[0] != incidentID || reader.reads[1] != recordID {
			t.Fatalf("reads %v", reader.reads)
		}
	})
	t.Run("other failures are errors, not image reasons", func(t *testing.T) {
		for name, test := range map[string]struct {
			reader *fakeImageReader
			body   ImageBody
		}{
			"object store down": {&fakeImageReader{err: errors.New("object store unavailable")}, body()},
			"unknown reason":    {&fakeImageReader{err: &imageport.Unavailable{ReasonCode: "something_new"}}, body()},
		} {
			if _, failure, err := exportImagePNG(context.Background(), test.reader, incidentID, test.body); err == nil || failure != nil {
				t.Fatalf("%s: failure %v, err %v", name, failure, err)
			}
		}
	})
}
