package reportcomposition_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math/rand/v2"
	"net/http"
	"reflect"
	"strings"
	"testing"

	evidenceflowtest "github.com/JochiRaider/cartulary/internal/modules/evidence/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition/deckimage"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// The bounds of REQ-RC-133 and Table 13-A that one export's images share.
const (
	exportImageCount = 250
	exportImageBytes = 100 << 20
)

// screenshotPNG is a small PNG whose shade sets its bytes.
func screenshotPNG(t *testing.T, shade uint8) []byte {
	t.Helper()
	picture := image.NewNRGBA(image.Rect(0, 0, 4, 3))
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

// noisePNG is a side by side PNG of random, partly transparent pixels.
// Random pixels do not compress, so the PNG the export makes from it holds
// about four bytes per pixel.
func noisePNG(t *testing.T, side int) []byte {
	t.Helper()
	picture := image.NewNRGBA(image.Rect(0, 0, side, side))
	random := rand.New(rand.NewPCG(5, 6))
	for i := range picture.Pix {
		picture.Pix[i] = uint8(random.Uint32())
	}
	var encoded bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&encoded, picture); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// imageBlock is an image block of the whole file, without crop or covers.
func imageBlock(blockID, recordID, fileSHA256 string) string {
	return fmt.Sprintf(`{"block_id":%q,"kind":"image","height":null,"step":0,"dimmed":false,"sources":[],"text":null,"diagram":null,"image":{"evidence_record_id":%q,"file_sha256":%q,"crop":null,"covers":[],"badge":null,"alt":"Screen","caption":"","marks":[]}}`, blockID, recordID, fileSHA256)
}

// imageBlocks is count image blocks of the same file, img001 onwards.
func imageBlocks(count int, recordID, fileSHA256 string) []string {
	blocks := make([]string, count)
	for i := range blocks {
		blocks[i] = imageBlock(fmt.Sprintf("img%03d", i+1), recordID, fileSHA256)
	}
	return blocks
}

// blocksDeck puts blocks on slides of one full-width column, 30 to a slide,
// the Table 13-A limit.
func blocksDeck(blocks []string) json.RawMessage {
	var slides []string
	for start := 0; start < len(blocks); start += 30 {
		number := len(slides) + 1
		slides = append(slides, fmt.Sprintf(`{"slide_id":"pictures%d","title":"Pictures %d","notes":"","rows":[{"height":null,"columns":[{"width":12,"blocks":[%s]}]}]}`,
			number, number, strings.Join(blocks[start:min(start+30, len(blocks))], ",")))
	}
	return json.RawMessage(`{"schema_id":"cartulary.report_composition.v2","slides":[` + strings.Join(slides, ",") + `]}`)
}

// imageEvidence makes an available evidence record of incidentID whose file
// is file, through the Evidence routes as the admin: create the record,
// upload and verify the blob, attach it, then mark the record available. It
// returns the record and the blob.
func (f *exportFixture) imageEvidence(incidentID, label string, file []byte) (recordID, blobID string) {
	f.t.Helper()
	base := f.harness.Server.HTTP.URL
	admin := f.actors["admin"]
	recordID = f.data(f.do("admin", http.MethodPost, base+"/api/v1/incidents/"+incidentID+"/views/cartulary.view.evidence.v1/rows", map[string]any{
		"client_txn_id": label + "-record", "evidence.title": "Deck image " + label, "evidence.lifecycle_state": "received",
	}), http.StatusCreated)["row"].(map[string]any)["record_id"].(string)
	slot := f.data(f.do("admin", http.MethodPost, base+"/api/v1/object-blobs", map[string]any{
		"incident_id": incidentID, "client_txn_id": label + "-blob", "byte_size": len(file),
		"filename_hint": label + ".png", "content_type_hint": "image/png", "sha256_hex": sha256Hex(file),
	}), http.StatusCreated)
	blobID = slot["object_blob_id"].(string)
	target := slot["upload_target"].(map[string]any)
	href := target["href"].(string)
	if strings.HasPrefix(href, "/") {
		href = base + href
	}
	upload, err := http.NewRequestWithContext(f.t.Context(), http.MethodPut, href, bytes.NewReader(file))
	if err != nil {
		f.t.Fatal(err)
	}
	upload.Header.Set("Content-Type", "image/png")
	if headers, ok := target["headers"].(map[string]any); ok {
		for name, value := range headers {
			upload.Header.Set(name, value.(string))
		}
	}
	httptestx.WithCookies(admin.Session, admin.CSRF)(upload)
	httptestx.WithHeader(authn.CSRFHeaderName, admin.CSRF.Value)(upload)
	response, err := http.DefaultClient.Do(upload)
	if err != nil {
		f.t.Fatal(err)
	}
	answer, _ := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		f.t.Fatalf("upload %s: status %d: %s", label, response.StatusCode, answer)
	}
	evidenceflowtest.VerifyUploadedBlob(f.t, http.DefaultClient, base, admin.Session, admin.CSRF, blobID, label+"-verify")
	// The record is at row version 1 when created and 2 once attached.
	f.data(f.do("admin", http.MethodPost, base+"/api/v1/evidence-records/"+recordID+"/attach-blob", map[string]any{
		"object_blob_id": blobID, "base_row_version": 1, "client_txn_id": label + "-attach",
	}), http.StatusOK)
	f.data(f.do("admin", http.MethodPatch, base+"/api/v1/records/"+recordID, map[string]any{
		"view_schema_id": "cartulary.view.evidence.v1", "base_row_version": 2, "client_txn_id": label + "-available",
		"changes": []map[string]any{{"field_key": "evidence.lifecycle_state", "value": "available"}},
	}), http.StatusOK)
	return recordID, blobID
}

// setEvidenceState puts an evidence record and its blob into state, as
// Evidence's own image reader test quarantines a file and ends the
// quarantine.
func (f *exportFixture) setEvidenceState(recordID, blobID, state string) {
	f.t.Helper()
	result, err := f.harness.DB.ExecContext(f.t.Context(), `
WITH blob AS (
UPDATE object_blobs SET upload_state = $3, updated_at = now() WHERE object_blob_id = $1 RETURNING object_blob_id
)
UPDATE evidence SET lifecycle_state = $3, upload_state = $3, updated_at = now()
 WHERE record_id = $2 AND object_blob_id IN (SELECT object_blob_id FROM blob)`, blobID, recordID, state)
	if err != nil {
		f.t.Fatal(err)
	}
	if changed, err := result.RowsAffected(); err != nil || changed != 1 {
		f.t.Fatalf("evidence %s moved %d rows to %s: %v", recordID, changed, state, err)
	}
}

// TestCompositionExportImageBounds_Integration proves REQ-RC-133's image
// bounds (Table 13-A, Table 11-B export_too_large): an export of 251 image
// blocks, and one whose made images total more than 100 MiB, each fail with
// export_too_large before the renderer is called and store nothing; the
// same deck with 250 image blocks exports, so the count bound is exactly 250.
func TestCompositionExportImageBounds_Integration(t *testing.T) {
	f, recorder := startRecordedExportFixture(t, "deck-image-bounds", 0)
	small := screenshotPNG(t, 40)
	smallID, _ := f.imageEvidence(f.incidentID, "bounds-small", small)

	// 251 image blocks of one small file: nine slides, the last with 11.
	counted := f.createDeck("counted", "Counted", blocksDeck(imageBlocks(exportImageCount+1, smallID, sha256Hex(small))))
	tooMany := f.startedJob("editor", counted, "too-many")
	if details := f.failedWith(tooMany); !reflect.DeepEqual(details, map[string]any{"reason_code": "export_too_large"}) {
		t.Fatalf("251 images details = %#v, want export_too_large", details)
	}
	if calls := recorder.deckCalls(); len(calls) != 0 || f.exportsOf(counted) != 0 || f.inputsOf(tooMany) != 0 {
		t.Fatalf("251 images reached the renderer %d times or stored an export", len(calls))
	}
	f.data(f.do("editor", http.MethodPatch, f.collection+"/"+counted["composition_id"].(string), map[string]any{
		"client_txn_id": "at-limit", "base_draft_version": 1, "document": blocksDeck(imageBlocks(exportImageCount, smallID, sha256Hex(small))),
	}), http.StatusOK)
	atLimit := f.data(f.start("editor", counted["composition_id"].(string), "at-limit-export", 2, ""), http.StatusAccepted)["job_id"].(string)
	f.exportedID(atLimit)
	if calls := recorder.deckCalls(); len(calls) != 1 || len(calls[0].Images) != exportImageCount || calls[0].ExpectedPages != 9 {
		t.Fatalf("250 images: %d stage requests", len(calls))
	}

	// The Job makes each image with deckimage.Render (export_images.go) and
	// adds the made PNG's length to the export's total, so made is exactly
	// what one block of this file adds. count blocks of it are the fewest
	// whose total passes 100 MiB; count stays under 250, so only the byte
	// bound is crossed. A made image is about 4 MiB: within the 10 MiB image
	// bound and Evidence's 32 MiB default preview ceiling.
	noise := noisePNG(t, 1024)
	made, err := deckimage.Render(noise, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	count := exportImageBytes/len(made) + 1
	if count > exportImageCount || len(made) > deckimage.MaxEncodedBytes || (count-1)*len(made) > exportImageBytes || count*len(made) <= exportImageBytes {
		t.Fatalf("%d blocks of %d made bytes do not cross the byte bound alone", count, len(made))
	}
	noiseID, _ := f.imageEvidence(f.incidentID, "bounds-noise", noise)
	heavy := f.createDeck("heavy", "Heavy", blocksDeck(imageBlocks(count, noiseID, sha256Hex(noise))))
	tooLarge := f.startedJob("editor", heavy, "too-large")
	if details := f.failedWith(tooLarge); !reflect.DeepEqual(details, map[string]any{"reason_code": "export_too_large"}) {
		t.Fatalf("%d bytes of images details = %#v, want export_too_large", count*len(made), details)
	}
	if calls := recorder.deckCalls(); len(calls) != 1 || f.exportsOf(heavy) != 0 || f.inputsOf(tooLarge) != 0 {
		t.Fatalf("over 100 MiB of images reached the renderer or stored an export (%d stage requests)", len(calls))
	}
}

// TestCompositionExportForeignImage_Integration proves REQ-RC-123's first
// condition, Core 04 REQ-04-046f and AC-686 for an export (RC-FIX-109's
// other-incident row): a deck of incident A whose image block names a real
// evidence record of incident B, exported by a member of both incidents and
// by a member of A alone, fails with image_unavailable and image_reason
// not_found, the reason for a record that does not exist, naming the slide
// and block, and no stage request carries B's pixels. The same image made
// from A's own record exports, so the refusal is the incident's.
func TestCompositionExportForeignImage_Integration(t *testing.T) {
	const prefix = "deck-foreign-image"
	f, recorder := startRecordedExportFixture(t, prefix, 0)
	other := scenariotest.CreateIncident(t, f.harness.Server, f.actors["admin"], map[string]any{
		"client_txn_id": prefix + "-other", "incident_key": "IR-DECK-FOREIGN-OTHER", "title": "Other incident",
	})["incident_id"].(string)
	scenariotest.CreateMembership(t, f.harness.Server, f.actors["admin"], other, map[string]any{
		"client_txn_id": prefix + "-other-editor", "user_id": f.userIDs["editor"], "role": "editor",
	})
	foreignFile, ownFile := screenshotPNG(t, 90), screenshotPNG(t, 40)
	foreignID, _ := f.imageEvidence(other, "foreign", foreignFile)

	foreign := f.createDeck("foreign", "Foreign", exportDeck(imageBlock("shot", foreignID, sha256Hex(foreignFile))))
	want := map[string]any{"reason_code": "image_unavailable", "image_reason": "not_found", "slide_number": float64(3), "slide_id": "slide3", "block_id": "shot"}
	// The editor is a member of both incidents; the reviewer of A alone.
	for _, role := range []string{"editor", "reviewer"} {
		jobID := f.startedJob(role, foreign, "foreign-"+role)
		if details := f.failedWith(jobID); !reflect.DeepEqual(details, want) {
			t.Fatalf("%s: foreign image details = %#v, want %#v", role, details, want)
		}
	}
	if calls := recorder.deckCalls(); len(calls) != 0 || f.exportsOf(foreign) != 0 {
		t.Fatalf("a deck naming another incident's record reached the renderer %d times or stored an export", len(calls))
	}

	ownID, _ := f.imageEvidence(f.incidentID, "own", ownFile)
	own := f.createDeck("own", "Own", exportDeck(imageBlock("shot", ownID, sha256Hex(ownFile))))
	f.exportedID(f.startedJob("editor", own, "own"))
	pixels, err := deckimage.Render(ownFile, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	calls := recorder.deckCalls()
	if len(calls) != 1 || len(calls[0].Images) != 1 || calls[0].Images[0].BlockID != "shot" || !bytes.Equal(calls[0].Images[0].Bytes, pixels) {
		t.Fatalf("the incident's own image was not sent as its made pixels (%d stage requests)", len(calls))
	}
}

// TestCompositionExportImageQuarantinedAfterAdmission_Integration proves
// REQ-RC-123's preview condition, Core 04 REQ-04-046f and AC-685 for an
// export (RC-FIX-111): an evidence file quarantined after the export is
// admitted and before its Job reads the image fails the export with
// image_unavailable and image_reason quarantined, naming the slide and the
// block, and stores nothing; once the quarantine ends the deck exports. The
// server runs one Job attempt at a time, so the export stays queued behind a
// held one while the file is quarantined.
func TestCompositionExportImageQuarantinedAfterAdmission_Integration(t *testing.T) {
	f, recorder := startRecordedExportFixture(t, "deck-image-quarantine", 1)
	file := screenshotPNG(t, 60)
	recordID, blobID := f.imageEvidence(f.incidentID, "quarantine", file)
	pictured := f.createDeck("pictured", "Pictured", exportDeck(imageBlock("shot", recordID, sha256Hex(file))))
	plain := f.createDeck("plain", "Plain", exportDeck())

	blocker, release := f.holdAttemptSlot("editor", plain, "blocker")
	admitted := f.startedJob("editor", pictured, "admitted-before-quarantine")
	f.setEvidenceState(recordID, blobID, "quarantined")
	if status := f.jobStatus(admitted); status != "queued" {
		t.Fatalf("the export is %s when its file is quarantined, want queued", status)
	}
	release()

	f.exportedID(blocker)
	want := map[string]any{"reason_code": "image_unavailable", "image_reason": "quarantined", "slide_number": float64(3), "slide_id": "slide3", "block_id": "shot"}
	if details := f.failedWith(admitted); !reflect.DeepEqual(details, want) {
		t.Fatalf("quarantined image details = %#v, want %#v", details, want)
	}
	if f.exportsOf(pictured) != 0 || f.inputsOf(admitted) != 0 {
		t.Fatal("an export of a quarantined image stored an export or kept its input")
	}
	for _, call := range recorder.deckCalls() {
		if call.DocumentSHA256 == pictured["document_sha256"] {
			t.Fatal("the deck with a quarantined image reached the renderer")
		}
	}

	f.setEvidenceState(recordID, blobID, "available")
	f.exportedID(f.startedJob("editor", pictured, "after-quarantine"))
	calls := recorder.deckCalls()
	if last := calls[len(calls)-1]; last.DocumentSHA256 != pictured["document_sha256"] || len(last.Images) != 1 || last.Images[0].BlockID != "shot" {
		t.Fatalf("after the quarantine the export sent %s with %d images", last.DocumentSHA256, len(last.Images))
	}
}
