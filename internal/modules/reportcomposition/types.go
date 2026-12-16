package reportcomposition

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	CompositionSchemaID   = "cartulary.report_composition.v1"
	PreviewSourceSchemaID = "cartulary.report_composition_preview_source.v1"

	sourceKindDraft   = "draft"
	sourceKindVersion = "version"
	sourceKindInline  = "inline"
)

type resourceRecord struct {
	CompositionID             uuid.UUID
	IncidentID                uuid.UUID
	TemplateID                string
	TemplateVersion           string
	DraftVersion              int64
	AuthoredAgainstSnapshotID *string
	// Draft is the stored draft: one document of the three arrays, as
	// admitDraft encoded it. A metadata read leaves it nil.
	Draft                    json.RawMessage
	LatestCompositionVersion *int64
	RetiredAt                *time.Time
}

type versionRecord struct {
	CompositionID        uuid.UUID
	CompositionVersion   int64
	CompositionSHA256    string
	CanonicalComposition json.RawMessage
	CreatedAt            time.Time
}

// documentArrays are the document arrays a request supplies, decoded, with
// authored bodies in NFC. The store judges them with the stored draft after
// the replay check; an update leaves a nil array unchanged.
type documentArrays struct {
	DeckOps       []any
	DiagramDecls  []any
	AuthoredTexts []any
}

// A request's Normalized member is its canonical idempotency form: the
// values its readers admitted, in the strict decoder's value domain, encoded
// by Reporting's encoder. Encoding admitted values fails only on a server
// fault.
type createDraftRequest struct {
	ClientTxnID               string
	TemplateID                string
	TemplateVersion           string
	AuthoredAgainstSnapshotID *string
	Arrays                    documentArrays
	Normalized                []byte
}

type updateDraftRequest struct {
	ClientTxnID               string
	BaseDraftVersion          int64
	AuthoredAgainstSnapshotID *string
	AuthoredAgainstPresent    bool
	Arrays                    documentArrays
	Normalized                []byte
}

type draftVersionRequest struct {
	ClientTxnID      string
	BaseDraftVersion int64
	Normalized       []byte
}

type validateRequest struct {
	SourceKind         string
	CompositionVersion *int64
	// InlineComposition is the inline document as admission decoded it, or
	// nil when the source is not inline.
	InlineComposition map[string]any
}

type PreviewRequest struct {
	ClientTxnID              string
	SourceKind               string
	CompositionVersion       *int64
	SnapshotID               string
	DerivationVersion        string
	TemplateID               string
	TemplateVersion          string
	RedactionProfileID       string
	RedactionProfileVersion  string
	RedactionProfileSHA256   string
	RenderEnvironmentProfile string
	OutputKind               string
	OutputOptions            json.RawMessage
	RecipientPartitionRefs   json.RawMessage
	GraphProjectionRefs      json.RawMessage
	Normalized               []byte
}

// mutationResult is the response of a create, update, retire, freeze or
// preview request: the committed view and its status, or the decoded receipt
// of an earlier identical request when replayed.
type mutationResult struct {
	payload any
	status  int
}

// PreviewRenderSource is the immutable, typed projection Report Composition
// exposes to the Reporting worker. It contains only the persisted source and
// render-selection facts needed for an internal-draft render.
type PreviewRenderSource struct {
	PreviewAttemptID         uuid.UUID
	RenderAttemptID          uuid.UUID
	IncidentID               uuid.UUID
	CompositionID            uuid.UUID
	SourceKind               string
	DraftVersion             *int64
	CompositionVersion       *int64
	PreviewSourceSHA256      string
	CompositionSHA256        *string
	PreviewSourceJSON        json.RawMessage
	SnapshotID               string
	DerivationVersion        string
	TemplateID               string
	TemplateVersion          string
	RedactionProfileID       string
	RedactionProfileVersion  string
	RedactionProfileSHA256   string
	RenderEnvironmentProfile string
	OutputKind               string
	OutputOptions            json.RawMessage
	RecipientPartitionRefs   json.RawMessage
	GraphProjectionRefs      json.RawMessage
	CreatedByUserID          uuid.UUID
	CreatedAt                time.Time
}
