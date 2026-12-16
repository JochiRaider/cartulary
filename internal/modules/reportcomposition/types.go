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

var emptyJSONArray = json.RawMessage(`[]`)

type resourceRecord struct {
	CompositionID             uuid.UUID
	IncidentID                uuid.UUID
	CreatedByUserID           uuid.UUID
	TemplateID                string
	TemplateVersion           string
	DraftVersion              int64
	AuthoredAgainstSnapshotID *string
	DeckOps                   json.RawMessage
	DiagramDecls              json.RawMessage
	AuthoredTexts             json.RawMessage
	LatestCompositionVersion  *int64
	RetiredAt                 *time.Time
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
}

type versionRecord struct {
	CompositionID        uuid.UUID
	CompositionVersion   int64
	CompositionSHA256    string
	CanonicalComposition json.RawMessage
	CreatedByUserID      uuid.UUID
	CreatedAt            time.Time
	ReleaseBound         bool
}

type createDraftRequest struct {
	ClientTxnID               string
	TemplateID                string
	TemplateVersion           string
	AuthoredAgainstSnapshotID *string
	DeckOps                   json.RawMessage
	DiagramDecls              json.RawMessage
	AuthoredTexts             json.RawMessage
	Normalized                []byte
}

type updateDraftRequest struct {
	ClientTxnID               string
	BaseDraftVersion          int64
	AuthoredAgainstSnapshotID *string
	AuthoredAgainstPresent    bool
	DeckOps                   *json.RawMessage
	DiagramDecls              *json.RawMessage
	AuthoredTexts             *json.RawMessage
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
	InlineComposition  *json.RawMessage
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
	payload  any
	status   int
	replayed bool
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
