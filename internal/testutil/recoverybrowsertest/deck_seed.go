package recoverybrowsertest

// The restored incident's deck (report builder BW-9.3): a screenshot uploaded
// to Evidence, a deck that shows it under a cover with a label and holds a
// chart, a table and colored code on a second slide, and one PDF export of
// that deck, all made through the public routes before the backup is taken.
// The browser test opens the deck on the restored deployment, finds both
// slides drawn, downloads the export kept from before the backup and exports
// again.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
)

const evidenceViewSchemaID = "cartulary.view.evidence.v1"

// readyDeck tells the browser test what the source deck held before the
// backup.
type readyDeck struct {
	CompositionID string `json:"composition_id"`
	// The document itself: the server returns the digest it stored beside the
	// document, so an equal digest does not show equal content.
	Document        reportcomposition.Deck `json:"document"`
	ImageBlockID    string                 `json:"image_block_id"`
	ExportID        string                 `json:"export_id"`
	ExportPDFSHA256 string                 `json:"export_pdf_sha256"`
	// The screenshot's background, which the picture shows, and the colour of
	// the area its cover hides, which neither the picture nor a PDF may show.
	BandRGB   [3]uint8 `json:"band_rgb"`
	SecretRGB [3]uint8 `json:"secret_rgb"`
	// The second slide, and what the builder draws for its three contents.
	ContentSlideID string     `json:"content_slide_id"`
	ChartLabels    []string   `json:"chart_labels"`
	TableCells     [][]string `json:"table_cells"`
	CodeText       string     `json:"code_text"`
}

var (
	deckBand   = color.RGBA{R: 31, G: 78, B: 121, A: 255}
	deckSecret = color.RGBA{R: 13, G: 37, B: 201, A: 255}
	// The secret's area, which the deck covers exactly.
	deckSecretArea = image.Rect(40, 40, 120, 80)

	deckChartLabels = []string{"Sign-in failures", "4 Nov", "Failed", "Locked out"}
	deckTableCells  = [][]string{{"Host", "State"}, {"WS-207", "Isolated"}, {"DC-01", "Watched"}}
)

const (
	deckContentSlideID = "s_restored_content"
	deckChart          = "xychart\n" +
		"  title \"Sign-in failures\"\n" +
		"  x-axis \"Day\" [\"3 Nov\", \"4 Nov\"]\n" +
		"  y-axis \"Count\" 0 --> 100\n" +
		"  bar \"Failed\" [42, 61]\n" +
		"  line \"Locked out\" [2, 5]\n"
	deckCode         = "# Accounts that may sign in\nGet-ADUser -Filter 'Enabled -eq $true'"
	deckCodeLanguage = "powershell"
)

// deckContentSlide holds a chart beside a table and a colored code block.
func deckContentSlide() reportcomposition.Slide {
	rows := make([][]reportcomposition.TableCell, len(deckTableCells))
	for at, texts := range deckTableCells {
		for _, text := range texts {
			rows[at] = append(rows[at], reportcomposition.TableCell{Lines: [][]reportcomposition.InlineItem{{
				reportcomposition.Run{Kind: reportcomposition.InlinePlain, Text: text},
			}}})
		}
	}
	language := deckCodeLanguage
	return reportcomposition.Slide{
		SlideID: deckContentSlideID,
		Title:   "What the logs show",
		Rows: []reportcomposition.Row{{Columns: []reportcomposition.Column{
			{Width: 6, Blocks: []reportcomposition.Block{{
				BlockID: "b_restored_chart",
				Kind:    reportcomposition.BlockKindDiagram,
				Sources: []reportcomposition.Source{},
				Diagram: &reportcomposition.DiagramBody{
					DimmedBoxes: []string{},
					Marks:       []reportcomposition.Mark{},
					Mermaid:     deckChart,
					Positions:   []reportcomposition.Position{},
					Reveals:     []reportcomposition.Reveal{},
				},
			}}},
			{Width: 6, Blocks: []reportcomposition.Block{{
				BlockID: "b_restored_table_code",
				Kind:    reportcomposition.BlockKindText,
				Sources: []reportcomposition.Source{},
				Text: &reportcomposition.TextBody{
					Content: []reportcomposition.TextNode{
						reportcomposition.Table{
							Kind:   reportcomposition.TextNodeTable,
							Header: true,
							Widths: []int64{1, 1},
							Rows:   rows,
						},
						reportcomposition.CodeBlock{
							Kind:     reportcomposition.TextNodeCode,
							Language: &language,
							Text:     deckCode,
						},
					},
					Size: "small",
				},
			}}},
		}}},
	}
}

// deckScreenshot is a 320 by 180 PNG of one colour with a secret rectangle.
func deckScreenshot() ([]byte, error) {
	picture := image.NewRGBA(image.Rect(0, 0, 320, 180))
	for y := range 180 {
		for x := range 320 {
			if (image.Point{X: x, Y: y}).In(deckSecretArea) {
				picture.SetRGBA(x, y, deckSecret)
			} else {
				picture.SetRGBA(x, y, deckBand)
			}
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, picture); err != nil {
		return nil, fmt.Errorf("encode deck screenshot: %w", err)
	}
	return out.Bytes(), nil
}

func seedSourceDeck(ctx context.Context, client *http.Client, origin string, csrf string, incidentID string, suffix string) (readyDeck, error) {
	screenshot, err := deckScreenshot()
	if err != nil {
		return readyDeck{}, err
	}
	digest := sha256.Sum256(screenshot)
	fileSHA256 := hex.EncodeToString(digest[:])
	recordID, err := uploadDeckScreenshot(ctx, client, origin, csrf, incidentID, suffix, screenshot)
	if err != nil {
		return readyDeck{}, err
	}

	const imageBlockID = "b_restored_image"
	// The deck is written with the owner's document types, so a change to the
	// stored form stops this fixture's build and not its request.
	document := reportcomposition.Deck{
		SchemaID: reportcomposition.DocumentSchemaID,
		Slides: []reportcomposition.Slide{{
			SlideID: "s_restored",
			Title:   "Restored briefing",
			Rows: []reportcomposition.Row{{Columns: []reportcomposition.Column{
				{Width: 5, Blocks: []reportcomposition.Block{{
					BlockID: "b_restored_text",
					Kind:    reportcomposition.BlockKindText,
					Sources: []reportcomposition.Source{},
					Text: &reportcomposition.TextBody{
						Content: []reportcomposition.TextNode{reportcomposition.Paragraph{
							Kind: reportcomposition.TextNodeParagraph,
							Lines: [][]reportcomposition.InlineItem{{
								reportcomposition.Run{Kind: reportcomposition.InlinePlain, Text: "One account entered a password."},
							}},
						}},
						Size: "normal",
					},
				}}},
				{Width: 7, Blocks: []reportcomposition.Block{{
					BlockID: imageBlockID,
					Kind:    reportcomposition.BlockKindImage,
					Sources: []reportcomposition.Source{},
					Image: &reportcomposition.ImageBody{
						EvidenceRecordID: recordID,
						FileSHA256:       fileSHA256,
						Covers: []reportcomposition.Area{{
							X: int64(deckSecretArea.Min.X),
							Y: int64(deckSecretArea.Min.Y),
							W: int64(deckSecretArea.Dx()),
							H: int64(deckSecretArea.Dy()),
						}},
						Alt:     "The phishing login page",
						Caption: "Captured before the backup",
						Marks: []reportcomposition.Mark{{
							Kind: reportcomposition.MarkKindLabel, Color: "navy",
							X: 160, Y: 120, W: 120, Text: "Login form",
						}},
					},
				}}},
			}}},
		}, deckContentSlide()},
	}
	incidentPath := origin + "/api/v1/incidents/" + url.PathEscape(incidentID)
	deck, err := doSourceJSON(ctx, client, http.MethodPost, incidentPath+"/report-compositions", csrf, map[string]any{
		"client_txn_id": "txn-restore-browser-deck-" + suffix,
		"title":         "Restored briefing",
		"document":      document,
	})
	if err != nil {
		return readyDeck{}, fmt.Errorf("create source deck: %w", err)
	}
	compositionID, err := stringAt(deck, "data", "composition_id")
	if err != nil {
		return readyDeck{}, err
	}
	draftVersion, err := numberAt(deck, "data", "draft_version")
	if err != nil {
		return readyDeck{}, err
	}
	compositionPath := incidentPath + "/report-compositions/" + url.PathEscape(compositionID)
	started, err := doSourceJSON(ctx, client, http.MethodPost, compositionPath+"/exports", csrf, map[string]any{
		"client_txn_id":      "txn-restore-browser-export-" + suffix,
		"base_draft_version": draftVersion,
		"pages":              "slides",
	})
	if err != nil {
		return readyDeck{}, fmt.Errorf("start source deck export: %w", err)
	}
	if err := awaitSourceJob(ctx, client, origin, started, 2*time.Minute); err != nil {
		return readyDeck{}, fmt.Errorf("source deck export: %w", err)
	}
	listed, err := getSourceJSON(ctx, client, compositionPath+"/exports")
	if err != nil {
		return readyDeck{}, fmt.Errorf("list source deck exports: %w", err)
	}
	exports, ok := mapAt(listed, "data")["exports"].([]any)
	if !ok || len(exports) != 1 {
		return readyDeck{}, fmt.Errorf("source deck has %d exports, want 1", len(exports))
	}
	exported, _ := exports[0].(map[string]any)
	exportID, err := stringAt(exported, "export_id")
	if err != nil {
		return readyDeck{}, err
	}
	pdfSHA256, err := stringAt(exported, "pdf_sha256")
	if err != nil {
		return readyDeck{}, err
	}
	pdf, err := getSourceBytes(ctx, client, compositionPath+"/exports/"+url.PathEscape(exportID)+"/content")
	if err != nil {
		return readyDeck{}, fmt.Errorf("download source deck export: %w", err)
	}
	if got := sha256.Sum256(pdf); hex.EncodeToString(got[:]) != pdfSHA256 {
		return readyDeck{}, errors.New("source deck export bytes differ from their recorded digest")
	}
	return readyDeck{
		CompositionID:   compositionID,
		Document:        document,
		ImageBlockID:    imageBlockID,
		ExportID:        exportID,
		ExportPDFSHA256: pdfSHA256,
		BandRGB:         [3]uint8{deckBand.R, deckBand.G, deckBand.B},
		SecretRGB:       [3]uint8{deckSecret.R, deckSecret.G, deckSecret.B},
		ContentSlideID:  deckContentSlideID,
		ChartLabels:     deckChartLabels,
		TableCells:      deckTableCells,
		CodeText:        deckCode,
	}, nil
}

// uploadDeckScreenshot makes an available evidence record holding the PNG,
// as an analyst attaching a screenshot does, and returns its record ID.
func uploadDeckScreenshot(ctx context.Context, client *http.Client, origin string, csrf string, incidentID string, suffix string, screenshot []byte) (string, error) {
	created, err := doSourceJSON(ctx, client, http.MethodPost, origin+"/api/v1/incidents/"+url.PathEscape(incidentID)+"/views/"+evidenceViewSchemaID+"/rows", csrf, map[string]any{
		"client_txn_id":                 "txn-restore-browser-evidence-" + suffix,
		"evidence.collector_party_text": "Recovery analyst",
		"evidence.title":                "Phishing login page",
	})
	if err != nil {
		return "", fmt.Errorf("create source evidence: %w", err)
	}
	recordID, err := stringAt(created, "data", "row", "record_id")
	if err != nil {
		return "", err
	}
	slot, err := doSourceJSON(ctx, client, http.MethodPost, origin+"/api/v1/object-blobs", csrf, map[string]any{
		"byte_size":         len(screenshot),
		"client_txn_id":     "txn-restore-browser-blob-" + suffix,
		"content_type_hint": "image/png",
		"filename_hint":     "login-page.png",
		"incident_id":       incidentID,
	})
	if err != nil {
		return "", fmt.Errorf("create source object blob slot: %w", err)
	}
	blobID, err := stringAt(slot, "data", "object_blob_id")
	if err != nil {
		return "", err
	}
	target := mapAt(slot, "data", "upload_target")
	href, err := stringAt(target, "href")
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(href, "/api/v1/object-uploads/") {
		return "", fmt.Errorf("upload target %q is not an upload capability path", href)
	}
	upload, err := http.NewRequestWithContext(ctx, http.MethodPut, origin+href, bytes.NewReader(screenshot))
	if err != nil {
		return "", err
	}
	if headers, ok := target["headers"].(map[string]any); ok {
		for name, value := range headers {
			if text, ok := value.(string); ok {
				upload.Header.Set(name, text)
			}
		}
	}
	upload.Header.Set(authn.CSRFHeaderName, csrf)
	if err := sendSourceRequest(client, upload); err != nil {
		return "", fmt.Errorf("upload source screenshot: %w", err)
	}
	verify, err := doSourceJSON(ctx, client, http.MethodPost, origin+"/api/v1/object-blobs/"+url.PathEscape(blobID)+"/verify", csrf, map[string]any{
		"client_txn_id": "txn-restore-browser-verify-" + suffix,
	})
	if err != nil {
		return "", fmt.Errorf("verify source screenshot: %w", err)
	}
	if err := awaitSourceJob(ctx, client, origin, verify, 30*time.Second); err != nil {
		return "", fmt.Errorf("verify source screenshot: %w", err)
	}
	rowVersion, err := numberAt(created, "data", "row", "row_version")
	if err != nil {
		return "", err
	}
	attached, err := doSourceJSON(ctx, client, http.MethodPost, origin+"/api/v1/evidence-records/"+url.PathEscape(recordID)+"/attach-blob", csrf, map[string]any{
		"base_row_version": rowVersion,
		"client_txn_id":    "txn-restore-browser-attach-" + suffix,
		"object_blob_id":   blobID,
	})
	if err != nil {
		return "", fmt.Errorf("attach source screenshot: %w", err)
	}
	if rowVersion, err = numberAt(attached, "data", "row", "row_version"); err != nil {
		return "", err
	}
	if _, err := doSourceJSON(ctx, client, http.MethodPatch, origin+"/api/v1/records/"+url.PathEscape(recordID), csrf, map[string]any{
		"view_schema_id":   evidenceViewSchemaID,
		"base_row_version": rowVersion,
		"client_txn_id":    "txn-restore-browser-available-" + suffix,
		"changes":          []any{map[string]any{"field_key": "evidence.lifecycle_state", "value": "available"}},
	}); err != nil {
		return "", fmt.Errorf("make source screenshot available: %w", err)
	}
	// The deck's export reads the file only once Evidence offers it.
	deadline := time.Now().Add(30 * time.Second)
	for {
		query, err := doSourceJSON(ctx, client, http.MethodPost, origin+"/api/v1/incidents/"+url.PathEscape(incidentID)+"/views/"+evidenceViewSchemaID+"/query", csrf, map[string]any{})
		if err != nil {
			return "", fmt.Errorf("query source evidence: %w", err)
		}
		rows, _ := mapAt(query, "data")["rows"].([]any)
		for _, candidate := range rows {
			row, _ := candidate.(map[string]any)
			if id, _ := row["record_id"].(string); id != recordID {
				continue
			}
			if cellValue(row, "evidence.lifecycle_state") == "available" && cellValue(row, "evidence.upload_state") == "available" {
				return recordID, nil
			}
		}
		if time.Now().After(deadline) {
			return "", errors.New("source screenshot did not become available")
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// awaitSourceJob follows the Job a 202 response names until it succeeds.
func awaitSourceJob(ctx context.Context, client *http.Client, origin string, accepted map[string]any, limit time.Duration) error {
	jobID, err := stringAt(accepted, "data", "job_id")
	if err != nil {
		return err
	}
	deadline := time.Now().Add(limit)
	for {
		job, err := getSourceJSON(ctx, client, origin+"/api/v1/jobs/"+url.PathEscape(jobID))
		if err != nil {
			return err
		}
		switch status, _ := mapAt(job, "data")["status"].(string); status {
		case "succeeded":
			return nil
		case "failed", "canceled":
			return fmt.Errorf("job %s ended %s: %v", jobID, status, mapAt(job, "data")["error_summary"])
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("job %s did not finish within %s", jobID, limit)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func getSourceBytes(ctx context.Context, client *http.Client, endpoint string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s returned %d", endpoint, resp.StatusCode)
	}
	return raw, nil
}

func getSourceJSON(ctx context.Context, client *http.Client, endpoint string) (map[string]any, error) {
	raw, err := getSourceBytes(ctx, client, endpoint)
	if err != nil {
		return nil, err
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		return nil, fmt.Errorf("decode GET %s response: %w", endpoint, err)
	}
	return decoded, nil
}

func sendSourceRequest(client *http.Client, req *http.Request) error {
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s returned %d: %s", req.Method, req.URL.Path, resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	return nil
}

// mapAt is the object at path, or an empty one.
func mapAt(value map[string]any, path ...string) map[string]any {
	current := value
	for _, key := range path {
		next, ok := current[key].(map[string]any)
		if !ok {
			return map[string]any{}
		}
		current = next
	}
	return current
}

func numberAt(value map[string]any, path ...string) (int64, error) {
	parent := mapAt(value, path[:len(path)-1]...)
	number, ok := parent[path[len(path)-1]].(float64)
	if !ok || number < 1 || number != float64(int64(number)) {
		return 0, fmt.Errorf("response path %s is not a positive integer", strings.Join(path, "."))
	}
	return int64(number), nil
}

func cellValue(row map[string]any, field string) any {
	cell, ok := mapAt(row, "cells")[field].(map[string]any)
	if !ok {
		return nil
	}
	return cell["value"]
}
