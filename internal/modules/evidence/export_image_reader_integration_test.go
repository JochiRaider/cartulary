package evidence_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/evidence"
	"github.com/JochiRaider/cartulary/internal/modules/evidence/imageport"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

func screenshotPNG(t *testing.T, shade uint8) []byte {
	t.Helper()
	picture := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	for i := range picture.Pix {
		picture.Pix[i] = shade
	}
	picture.SetNRGBA(1, 1, color.NRGBA{R: 200, G: 10, B: 30, A: 255})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

func requireUnavailableImage(t *testing.T, err error, want string) {
	t.Helper()
	var unavailable *imageport.Unavailable
	if !errors.As(err, &unavailable) || unavailable.ReasonCode != want {
		t.Fatalf("read error = %v, want unavailable %s", err, want)
	}
}

// TestEvidenceExportImageReaderAppliesPreviewRules_Integration proves Core 01
// REQ-01-465a and the REQ-01-328a preview_kind member.
func TestEvidenceExportImageReaderAppliesPreviewRules_Integration(t *testing.T) {
	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "evidence-export-image-reader", TestRouteMode: appserver.TestRouteModeDisabled})
	login, adminID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	newIncident := func(key string) uuid.UUID {
		incident := appsupport.CreateIncident(t, harness.Server, login, map[string]any{
			"client_txn_id": "txn-" + key, "incident_key": key, "title": "Deck images " + key,
		})
		return storesupport.MustUUID(t, incident["incident_id"].(string))
	}
	incidentID, otherID := newIncident("deck-images"), newIncident("deck-images-other")
	attach := func(incident uuid.UUID, payload []byte, filename, contentType, txn string) (uuid.UUID, uuid.UUID) {
		recordID := uuid.New()
		seedEvidenceRecord(t, harness, incident, adminID, recordID)
		data := attachUploadedBlobWithMetadata(t, harness, login, incident, recordID, payload, filename, contentType, txn+"-blob", txn+"-attach")
		return recordID, storesupport.MustUUID(t, data["object_blob_id"].(string))
	}
	screenshot := screenshotPNG(t, 40)
	imageID, imageBlobID := attach(incidentID, screenshot, "screen.png", "image/png", "txn-deck-image")
	textID, _ := attach(incidentID, []byte("plain notes"), "notes.txt", "text/plain", "txn-deck-text")
	foreignID, _ := attach(otherID, screenshotPNG(t, 90), "other.png", "image/png", "txn-deck-foreign")
	bareID := uuid.New()
	seedEvidenceRecord(t, harness, incidentID, adminID, bareID)
	typed, ok := harness.ObjectStore.(objectstore.TypedStore)
	if !ok {
		t.Fatal("test object store is not typed")
	}
	newReader := func(previewMax int64) imageport.Reader {
		reader, err := evidence.NewExportImageReader(evidence.ExportImageReaderDependencies{Postgres: harness.Pool, ObjectStore: typed, PreviewMax: previewMax})
		if err != nil {
			t.Fatal(err)
		}
		return reader
	}
	reader := newReader(1 << 20)
	ctx := context.Background()
	unchanged := func() string {
		return structuredTableText(t, harness, "records", "evidence", "object_blobs",
			"evidence_custody_events", "route_idempotency", "change_sets",
			"change_set_mutations", "record_revisions", "evidence_access_handles",
			"evidence_grid_projection", "timeline_grid_projection")
	}

	t.Run("an image reads whole and unchanged without writing anything", func(t *testing.T) {
		before := unchanged()
		file, err := reader.Read(ctx, incidentID, imageID)
		if err != nil {
			t.Fatal(err)
		}
		digest := sha256.Sum256(screenshot)
		if !bytes.Equal(file.Bytes, screenshot) || file.SizeBytes != int64(len(screenshot)) || file.SHA256 != hex.EncodeToString(digest[:]) {
			t.Fatalf("read %d bytes with %s, want the uploaded file", len(file.Bytes), file.SHA256)
		}
		if unchanged() != before {
			t.Fatal("an export read changed evidence, custody, history, handles, idempotency or projections")
		}
	})

	t.Run("a record of another incident reads as missing", func(t *testing.T) {
		for _, recordID := range []uuid.UUID{foreignID, uuid.New()} {
			if _, err := reader.Read(ctx, incidentID, recordID); !errors.Is(err, imageport.ErrNotFound) {
				t.Fatalf("read %s = %v, want not found", recordID, err)
			}
		}
		if _, err := reader.Read(ctx, otherID, foreignID); err != nil {
			t.Fatalf("the record reads in its own incident: %v", err)
		}
	})

	t.Run("preview rules refuse with issuance's reasons", func(t *testing.T) {
		_, err := reader.Read(ctx, incidentID, textID)
		requireUnavailableImage(t, err, "unsupported_preview")
		_, err = reader.Read(ctx, incidentID, bareID)
		requireUnavailableImage(t, err, "no_visible_blob")
		_, err = newReader(int64(len(screenshot))-1).Read(ctx, incidentID, imageID)
		requireUnavailableImage(t, err, "preview_payload_too_large")
	})

	metadata := func(recordIDs ...uuid.UUID) []map[string]any {
		ids := make([]string, len(recordIDs))
		for i, id := range recordIDs {
			ids[i] = id.String()
		}
		response := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost,
			harness.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/evidence-metadata",
			map[string]any{"record_ids": ids}, authOptions(login)...)
		items := httptestx.RequireSuccessEnvelope(t, response, http.StatusOK)["data"].(map[string]any)["items"].([]any)
		out := make([]map[string]any, len(items))
		for i, item := range items {
			out[i] = item.(map[string]any)
		}
		return out
	}

	t.Run("metadata reports the preview kind apart from eligibility", func(t *testing.T) {
		items := metadata(imageID, textID, bareID)
		for i, want := range []any{"image_inline", "text_inline", nil} {
			if got := items[i]["preview_kind"]; got != want || len(items[i]) != 8 {
				t.Fatalf("item %d preview_kind = %#v (%d members), want %#v", i, got, len(items[i]), want)
			}
		}
	})

	t.Run("quarantine refuses the file until it ends", func(t *testing.T) {
		setState := func(state string) {
			t.Helper()
			if _, err := harness.DB.ExecContext(ctx, `
WITH blob AS (
UPDATE object_blobs SET upload_state = $3, updated_at = now() WHERE object_blob_id = $1 RETURNING object_blob_id
)
UPDATE evidence SET lifecycle_state = $3, upload_state = $3, updated_at = now()
 WHERE record_id = $2 AND object_blob_id IN (SELECT object_blob_id FROM blob)`, imageBlobID, imageID, state); err != nil {
				t.Fatal(err)
			}
		}
		setState("quarantined")
		_, err := reader.Read(ctx, incidentID, imageID)
		requireUnavailableImage(t, err, "evidence_quarantined")
		item := metadata(imageID)[0]
		if item["preview_kind"] != "image_inline" || item["preview_eligibility"].(map[string]any)["eligible"] != false {
			t.Fatalf("a quarantined image reports %#v", item)
		}
		setState("available")
		if file, err := reader.Read(ctx, incidentID, imageID); err != nil || !bytes.Equal(file.Bytes, screenshot) {
			t.Fatalf("after quarantine ends the read = %v", err)
		}
	})

	t.Run("a deleted record reads as missing", func(t *testing.T) {
		updateRecordDeletedState(t, harness, textID, true)
		if _, err := reader.Read(ctx, incidentID, textID); !errors.Is(err, imageport.ErrNotFound) {
			t.Fatalf("deleted record read = %v, want not found", err)
		}
	})

	t.Run("stored bytes that differ from the recorded digest are refused", func(t *testing.T) {
		var key string
		if err := harness.DB.QueryRowContext(ctx, `SELECT storage_key FROM object_blobs WHERE object_blob_id = $1`, imageBlobID).Scan(&key); err != nil {
			t.Fatal(err)
		}
		altered := bytes.Clone(screenshot)
		altered[len(altered)-1] ^= 0xff
		if _, err := typed.Put(ctx, objectstore.PutObjectRequest{Key: key, Body: bytes.NewReader(altered), Size: int64(len(altered)), ContentType: "image/png", Purpose: objectstore.PurposeProductUpload}); err != nil {
			t.Fatal(err)
		}
		_, err := reader.Read(ctx, incidentID, imageID)
		requireUnavailableImage(t, err, "blob_missing")
		if err := typed.Delete(ctx, objectstore.DeleteObjectRequest{Key: key, Purpose: objectstore.PurposeTestCleanup}); err != nil {
			t.Fatal(err)
		}
		_, err = reader.Read(ctx, incidentID, imageID)
		requireUnavailableImage(t, err, "blob_missing")
	})
}
