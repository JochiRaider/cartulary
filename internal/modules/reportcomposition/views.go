package reportcomposition

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// The route views. Each type is one response schema of the NLSpec, with
// exactly the members its table names. Members are declared in byte order of
// their names: encoding/json writes a struct in declaration order and a
// decoded receipt in byte order, so a response and its replay are the same
// bytes. For the same reason a view holds its document as the strict decoder
// reads the canonical bytes, the form a decoded receipt holds, and its
// timestamps as text.

// timestampLayout is Reporting timestamp with six fractional digits, the
// resolution PostgreSQL stores.
const timestampLayout = "2006-01-02T15:04:05.000000Z"

func formatTimestamp(at time.Time) string {
	return at.UTC().Format(timestampLayout)
}

func formatOptionalTimestamp(at *time.Time) *string {
	if at == nil {
		return nil
	}
	text := formatTimestamp(*at)
	return &text
}

// resourceView is cartulary.report_composition_resource_view.v2 (Table 6-G).
type resourceView struct {
	CompositionID   uuid.UUID `json:"composition_id"`
	CreatedAt       string    `json:"created_at"`
	Document        any       `json:"document"`
	DocumentSHA256  string    `json:"document_sha256"`
	DraftVersion    int64     `json:"draft_version"`
	IncidentID      uuid.UUID `json:"incident_id"`
	RetiredAt       *string   `json:"retired_at"`
	Title           string    `json:"title"`
	UpdatedAt       string    `json:"updated_at"`
	UpdatedByUserID uuid.UUID `json:"updated_by_user_id"`
}

// newResourceView returns the stored document as the strict decoder reads
// its canonical bytes. Its error is stored bytes that are not one JSON
// value.
func newResourceView(record resourceRecord) (resourceView, error) {
	document, err := canonicaljson.DecodeStrict(record.Document.canonical)
	if err != nil {
		return resourceView{}, fmt.Errorf("reportcomposition: stored document of %s does not decode: %w", record.CompositionID, err)
	}
	return resourceView{
		CompositionID:   record.CompositionID,
		CreatedAt:       formatTimestamp(record.CreatedAt),
		Document:        document,
		DocumentSHA256:  record.Document.sha256,
		DraftVersion:    record.DraftVersion,
		IncidentID:      record.IncidentID,
		RetiredAt:       formatOptionalTimestamp(record.RetiredAt),
		Title:           record.Title,
		UpdatedAt:       formatTimestamp(record.UpdatedAt),
		UpdatedByUserID: record.UpdatedByUserID,
	}, nil
}

// listView is the list route's data member (REQ-RC-034a): one page of
// decks.
type listView struct {
	CompositionResources []listItemView `json:"composition_resources"`
}

// listItemView is cartulary.report_composition_list_item.v2 (REQ-RC-034a):
// the Table 6-G members without the document, which a client reads through
// the resource route.
type listItemView struct {
	CompositionID   uuid.UUID `json:"composition_id"`
	CreatedAt       string    `json:"created_at"`
	DocumentSHA256  string    `json:"document_sha256"`
	DraftVersion    int64     `json:"draft_version"`
	IncidentID      uuid.UUID `json:"incident_id"`
	RetiredAt       *string   `json:"retired_at"`
	Title           string    `json:"title"`
	UpdatedAt       string    `json:"updated_at"`
	UpdatedByUserID uuid.UUID `json:"updated_by_user_id"`
}

func newListItemView(record resourceRecord) listItemView {
	return listItemView{
		CompositionID:   record.CompositionID,
		CreatedAt:       formatTimestamp(record.CreatedAt),
		DocumentSHA256:  record.Document.sha256,
		DraftVersion:    record.DraftVersion,
		IncidentID:      record.IncidentID,
		RetiredAt:       formatOptionalTimestamp(record.RetiredAt),
		Title:           record.Title,
		UpdatedAt:       formatTimestamp(record.UpdatedAt),
		UpdatedByUserID: record.UpdatedByUserID,
	}
}

// exportView is cartulary.report_composition_export_view.v1 (REQ-RC-136).
type exportView struct {
	ByteSize        int64     `json:"byte_size"`
	CompositionID   uuid.UUID `json:"composition_id"`
	CreatedAt       string    `json:"created_at"`
	CreatedByUserID uuid.UUID `json:"created_by_user_id"`
	DocumentSHA256  string    `json:"document_sha256"`
	DraftVersion    int64     `json:"draft_version"`
	ExportID        uuid.UUID `json:"export_id"`
	PageCount       int64     `json:"page_count"`
	Pages           string    `json:"pages"`
	PDFSHA256       string    `json:"pdf_sha256"`
}

func newExportView(record exportRecord) exportView {
	return exportView{
		ByteSize:        record.ByteSize,
		CompositionID:   record.CompositionID,
		CreatedAt:       formatTimestamp(record.CreatedAt),
		CreatedByUserID: record.CreatedByUserID,
		DocumentSHA256:  record.DocumentSHA256,
		DraftVersion:    record.DraftVersion,
		ExportID:        record.ExportID,
		PageCount:       record.PageCount,
		Pages:           record.Pages,
		PDFSHA256:       record.PDFSHA256,
	}
}

// exportListView is the export list route's data member: one page of a
// deck's exports.
type exportListView struct {
	Exports []exportView `json:"exports"`
}
