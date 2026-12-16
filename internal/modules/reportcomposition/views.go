package reportcomposition

import (
	"encoding/json"
	"fmt"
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

// newResourceView returns the stored draft's arrays as storedDraftArrays
// reads them, in their canonical encoding, which is how they are stored. Its
// error is a stored draft that is not one object of the three arrays.
func newResourceView(record resourceRecord, bound []int64) (resourceView, error) {
	var arrays [3]json.RawMessage
	deckOps, diagramDecls, authoredTexts := storedDraftArrays(record.Draft)
	for i, value := range []any{deckOps, diagramDecls, authoredTexts} {
		if _, ok := value.([]any); !ok {
			return resourceView{}, fmt.Errorf("reportcomposition: stored draft of %s is not one object of the three arrays", record.CompositionID)
		}
		encoded, err := canonicalJSON(value)
		if err != nil {
			return resourceView{}, err
		}
		arrays[i] = encoded
	}
	return resourceView{
		AuthoredAgainstSnapshotID: record.AuthoredAgainstSnapshotID,
		AuthoredTexts:             arrays[2],
		CompositionID:             record.CompositionID,
		DeckOps:                   arrays[0],
		DiagramDecls:              arrays[1],
		DraftVersion:              record.DraftVersion,
		IncidentID:                record.IncidentID,
		LatestCompositionVersion:  optionalCompositionVersion(record.LatestCompositionVersion),
		ReleaseBoundVersions:      boundVersionIDs(bound),
		RetiredAt:                 utcTime(record.RetiredAt),
		TemplateID:                record.TemplateID,
		TemplateVersion:           record.TemplateVersion,
	}, nil
}

// listView is the list route's data member (REQ-RC-034a): one page of
// resources.
type listView struct {
	CompositionResources []listItemView `json:"composition_resources"`
}

// listItemView is cartulary.report_composition_list_item.v1 (REQ-RC-034a):
// the Table 6-G members without the draft arrays, which a client reads
// through the resource route.
type listItemView struct {
	AuthoredAgainstSnapshotID *string    `json:"authored_against_snapshot_id"`
	CompositionID             uuid.UUID  `json:"composition_id"`
	DraftVersion              int64      `json:"draft_version"`
	IncidentID                uuid.UUID  `json:"incident_id"`
	LatestCompositionVersion  *string    `json:"latest_composition_version"`
	ReleaseBoundVersions      []string   `json:"release_bound_versions"`
	RetiredAt                 *time.Time `json:"retired_at"`
	TemplateID                string     `json:"template_id"`
	TemplateVersion           string     `json:"template_version"`
}

func newListItemView(record resourceRecord, bound []int64) listItemView {
	return listItemView{
		AuthoredAgainstSnapshotID: record.AuthoredAgainstSnapshotID,
		CompositionID:             record.CompositionID,
		DraftVersion:              record.DraftVersion,
		IncidentID:                record.IncidentID,
		LatestCompositionVersion:  optionalCompositionVersion(record.LatestCompositionVersion),
		ReleaseBoundVersions:      boundVersionIDs(bound),
		RetiredAt:                 utcTime(record.RetiredAt),
		TemplateID:                record.TemplateID,
		TemplateVersion:           record.TemplateVersion,
	}
}

// boundVersionIDs names the release-bound versions, never null.
func boundVersionIDs(bound []int64) []string {
	versions := make([]string, 0, len(bound))
	for _, version := range bound {
		versions = append(versions, FormatCompositionVersion(version))
	}
	return versions
}

func utcTime(at *time.Time) *time.Time {
	if at == nil {
		return nil
	}
	value := at.UTC()
	return &value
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

// newVersionView is a version's view; bound says a release binds it.
func newVersionView(version versionRecord, bound bool) versionView {
	return versionView{
		CanonicalComposition: version.CanonicalComposition,
		CompositionID:        version.CompositionID,
		CompositionSHA256:    version.CompositionSHA256,
		CompositionVersion:   FormatCompositionVersion(version.CompositionVersion),
		CreatedAt:            version.CreatedAt.UTC(),
		ReleaseBound:         bound,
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

// validationSummary is cartulary.report_composition_validation_summary.v3
// (Table 12-C): the first maxSummaryIssues distinct issues and the count of
// all of them. A draft names no version; see local_validation.go for what
// each source states.
type validationSummary struct {
	CompositionID      *uuid.UUID         `json:"composition_id"`
	CompositionSHA256  *string            `json:"composition_sha256"`
	CompositionVersion *string            `json:"composition_version"`
	IssueCount         int                `json:"issue_count"`
	Issues             []compositionIssue `json:"issues"`
	Stage              *string            `json:"stage"`
	Valid              bool               `json:"valid"`
	ValidationScope    string             `json:"validation_scope"`
}

// compositionIssue is composition_issue.v1 (Table 12-D). SafeDetails holds
// only the Table 12-F keys safeDetails carries.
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
	formatted := FormatCompositionVersion(*value)
	return &formatted
}
