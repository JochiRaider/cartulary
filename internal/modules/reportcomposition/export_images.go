package reportcomposition

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/evidence/imageport"
	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition/deckimage"
)

// ImageReader reads the evidence files of image blocks for the export Job.
// Only this file names Evidence's image port.
type ImageReader = imageport.Reader

// imageFailure is a Table 11-B failure of one image block: reason
// image_unavailable with an image_reason, or image_too_large.
type imageFailure struct {
	ReasonCode  string
	ImageReason string
}

func imageUnavailable(imageReason string) *imageFailure {
	return &imageFailure{ReasonCode: "image_unavailable", ImageReason: imageReason}
}

// imageReasons maps the Evidence reader's Core 01 §3.3.6.2 reason codes onto
// REQ-RC-123's image reasons.
var imageReasons = map[string]string{
	"no_visible_blob":           "not_uploaded",
	"blob_pending":              "not_uploaded",
	"blob_failed":               "not_uploaded",
	"evidence_quarantined":      "quarantined",
	"blob_missing":              "file_unavailable",
	"evidence_inconsistent":     "not_previewable",
	"unsupported_preview":       "not_previewable",
	"preview_payload_too_large": "too_large",
}

// exportImagePNG makes one image block's exported pixels inside the export Job
// (REQ-RC-123, REQ-RC-124). A failure the block causes is an imageFailure; any
// other error, such as an unavailable object store, is returned as an error.
func exportImagePNG(ctx context.Context, reader imageport.Reader, incidentID uuid.UUID, body ImageBody) ([]byte, *imageFailure, error) {
	recordID, err := uuid.Parse(body.EvidenceRecordID)
	if err != nil || recordID.String() != body.EvidenceRecordID {
		return nil, imageUnavailable("not_found"), nil
	}
	file, err := reader.Read(ctx, incidentID, recordID)
	var unavailable *imageport.Unavailable
	switch {
	case errors.Is(err, imageport.ErrNotFound):
		return nil, imageUnavailable("not_found"), nil
	case errors.As(err, &unavailable):
		reason, known := imageReasons[unavailable.ReasonCode]
		if !known {
			return nil, nil, fmt.Errorf("evidence image reader returned unknown reason %q", unavailable.ReasonCode)
		}
		return nil, imageUnavailable(reason), nil
	case err != nil:
		return nil, nil, err
	}
	// The crop, covers and marks were set on the file body.FileSHA256 names;
	// a replaced file must not receive them (REQ-RC-123).
	if file.SHA256 != body.FileSHA256 {
		return nil, imageUnavailable("file_changed"), nil
	}
	var crop *deckimage.Area
	if body.Crop != nil {
		crop = &deckimage.Area{X: body.Crop.X, Y: body.Crop.Y, W: body.Crop.W, H: body.Crop.H}
	}
	covers := make([]deckimage.Area, len(body.Covers))
	for i, cover := range body.Covers {
		covers[i] = deckimage.Area{X: cover.X, Y: cover.Y, W: cover.W, H: cover.H}
	}
	pixels, err := deckimage.Render(file.Bytes, crop, covers)
	switch {
	case errors.Is(err, deckimage.ErrUnsupportedType):
		return nil, imageUnavailable("unsupported_type"), nil
	case errors.Is(err, deckimage.ErrTooManyPixels):
		return nil, imageUnavailable("too_large"), nil
	case errors.Is(err, deckimage.ErrCropOutsideImage):
		return nil, imageUnavailable("crop_outside_image"), nil
	case errors.Is(err, deckimage.ErrEncodedTooLarge):
		return nil, &imageFailure{ReasonCode: "image_too_large"}, nil
	case err != nil:
		return nil, nil, err
	}
	return pixels, nil, nil
}
