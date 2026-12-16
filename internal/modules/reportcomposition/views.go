package reportcomposition

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/outputcontract"
)

// The route views. Each type is one response schema of the NLSpec, with
// exactly the members its table names. Members are declared in byte order of
// their names: encoding/json writes a struct in declaration order and a
// decoded receipt in byte order, so a response and its replay are the same
// bytes.

// resourceView is cartulary.report_composition_resource_view.v1 (Table 6-G).
type resourceView struct {
	AuthoredAgainstSnapshotID *string         `json:"authored_against_snapshot_id"`
	AuthoredTexts             json.RawMessage `json:"authored_texts"`
	CompositionID             uuid.UUID       `json:"composition_id"`
	DeckOps                   json.RawMessage `json:"deck_ops"`
	DiagramDecls              json.RawMessage `json:"diagram_decls"`
	DraftVersion              int64           `json:"draft_version"`
	IncidentID                uuid.UUID       `json:"incident_id"`
	LatestCompositionVersion  *string         `json:"latest_composition_version"`
	ReleaseBoundVersions      []string        `json:"release_bound_versions"`
	RetiredAt                 *time.Time      `json:"retired_at"`
	TemplateID                string          `json:"template_id"`
	TemplateVersion           string          `json:"template_version"`
}

func newResourceView(record resourceRecord, bound []int64) resourceView {
	versions := make([]string, 0, len(bound))
	for _, version := range bound {
		versions = append(versions, formatCompositionVersion(version))
	}
	var retiredAt *time.Time
	if record.RetiredAt != nil {
		value := record.RetiredAt.UTC()
		retiredAt = &value
	}
	return resourceView{
		AuthoredAgainstSnapshotID: record.AuthoredAgainstSnapshotID,
		AuthoredTexts:             record.AuthoredTexts,
		CompositionID:             record.CompositionID,
		DeckOps:                   record.DeckOps,
		DiagramDecls:              record.DiagramDecls,
		DraftVersion:              record.DraftVersion,
		IncidentID:                record.IncidentID,
		LatestCompositionVersion:  optionalCompositionVersion(record.LatestCompositionVersion),
		ReleaseBoundVersions:      versions,
		RetiredAt:                 retiredAt,
		TemplateID:                record.TemplateID,
		TemplateVersion:           record.TemplateVersion,
	}
}

// versionView is cartulary.report_composition_version_view.v1 (Table 6-H).
type versionView struct {
	CanonicalComposition json.RawMessage `json:"canonical_composition"`
	CompositionID        uuid.UUID       `json:"composition_id"`
	CompositionSHA256    string          `json:"composition_sha256"`
	CompositionVersion   string          `json:"composition_version"`
	CreatedAt            time.Time       `json:"created_at"`
	ReleaseBound         bool            `json:"release_bound"`
}

func newVersionView(version versionRecord) versionView {
	return versionView{
		CanonicalComposition: version.CanonicalComposition,
		CompositionID:        version.CompositionID,
		CompositionSHA256:    version.CompositionSHA256,
		CompositionVersion:   formatCompositionVersion(version.CompositionVersion),
		CreatedAt:            version.CreatedAt.UTC(),
		ReleaseBound:         version.ReleaseBound,
	}
}

// previewView is cartulary.report_composition_preview_view.v1 (Table 6-I).
type previewView struct {
	CompositionID              uuid.UUID       `json:"composition_id"`
	CompositionSHA256          *string         `json:"composition_sha256"`
	CompositionVersion         *string         `json:"composition_version"`
	DerivationVersion          string          `json:"derivation_version"`
	DraftVersion               *int64          `json:"draft_version"`
	GraphProjectionRefs        json.RawMessage `json:"graph_projection_refs"`
	IncidentID                 uuid.UUID       `json:"incident_id"`
	OutputKind                 string          `json:"output_kind"`
	OutputOptions              json.RawMessage `json:"output_options"`
	PreviewAttemptID           uuid.UUID       `json:"preview_attempt_id"`
	PreviewSourceSHA256        string          `json:"preview_source_sha256"`
	RecipientPartitionRefs     json.RawMessage `json:"recipient_partition_refs"`
	RedactionProfileID         string          `json:"redaction_profile_id"`
	RedactionProfileSHA256     string          `json:"redaction_profile_sha256"`
	RedactionProfileVersion    string          `json:"redaction_profile_version"`
	ReleaseScope               string          `json:"release_scope"`
	RenderAttemptID            uuid.UUID       `json:"render_attempt_id"`
	RenderEnvironmentProfileID string          `json:"render_environment_profile_id"`
	SnapshotID                 string          `json:"snapshot_id"`
	SourceKind                 string          `json:"source_kind"`
	TemplateID                 string          `json:"template_id"`
	TemplateVersion            string          `json:"template_version"`
}

func newPreviewView(source PreviewRenderSource) previewView {
	return previewView{
		CompositionID:              source.CompositionID,
		CompositionSHA256:          source.CompositionSHA256,
		CompositionVersion:         optionalCompositionVersion(source.CompositionVersion),
		DerivationVersion:          source.DerivationVersion,
		DraftVersion:               source.DraftVersion,
		GraphProjectionRefs:        source.GraphProjectionRefs,
		IncidentID:                 source.IncidentID,
		OutputKind:                 source.OutputKind,
		OutputOptions:              source.OutputOptions,
		PreviewAttemptID:           source.PreviewAttemptID,
		PreviewSourceSHA256:        source.PreviewSourceSHA256,
		RecipientPartitionRefs:     source.RecipientPartitionRefs,
		RedactionProfileID:         source.RedactionProfileID,
		RedactionProfileSHA256:     source.RedactionProfileSHA256,
		RedactionProfileVersion:    source.RedactionProfileVersion,
		ReleaseScope:               outputcontract.ReleaseScopeInternalDraft,
		RenderAttemptID:            source.RenderAttemptID,
		RenderEnvironmentProfileID: source.RenderEnvironmentProfile,
		SnapshotID:                 source.SnapshotID,
		SourceKind:                 source.SourceKind,
		TemplateID:                 source.TemplateID,
		TemplateVersion:            source.TemplateVersion,
	}
}

// validationSummary is cartulary.report_composition_validation_summary.v2
// (Table 12-C). A draft names no version; see local_validation.go for what
// each source states.
type validationSummary struct {
	CompositionID      *uuid.UUID         `json:"composition_id"`
	CompositionSHA256  *string            `json:"composition_sha256"`
	CompositionVersion *string            `json:"composition_version"`
	Issues             []compositionIssue `json:"issues"`
	Stage              *string            `json:"stage"`
	Valid              bool               `json:"valid"`
	ValidationScope    string             `json:"validation_scope"`
}

// compositionIssue is composition_issue.v1 (Table 12-D). SafeDetails holds
// only Table 12-F keys; issue() admits them.
type compositionIssue struct {
	Code        string            `json:"code"`
	MessageKey  string            `json:"message_key"`
	SafeDetails map[string]string `json:"safe_details"`
	Severity    string            `json:"severity"`
}

func optionalCompositionVersion(value *int64) *string {
	if value == nil {
		return nil
	}
	formatted := formatCompositionVersion(*value)
	return &formatted
}
