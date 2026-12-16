// Package projectionrefcontract owns Reporting's closed source_projection_ref.v2
// (Table 15-A) and the order of a graph_projection_refs array. Every boundary
// that admits graph references decodes them here: Reporting's release request
// and Composition's preview request.
package projectionrefcontract

import (
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
)

const (
	// ProjectionSchemaID is the one projection schema a reference may name.
	ProjectionSchemaID = "graph_projection.v2"
	// SourceOwnerNetworkFlowActivity is the one registered graph source owner.
	SourceOwnerNetworkFlowActivity = "network_flow_activity"
	// projectionResultPrefix leads every Graph Projection result identifier,
	// followed by the result's SHA-256.
	projectionResultPrefix = "gpres_"
)

// Ref is one source_projection_ref.v2.
type Ref struct {
	SourceOwnerID                 string `json:"source_owner_id"`
	GraphViewID                   string `json:"graph_view_id"`
	ProjectionResultID            string `json:"projection_result_id"`
	SourceSnapshotID              string `json:"source_snapshot_id"`
	ProjectionSchemaID            string `json:"projection_schema_id"`
	ProjectionVersion             string `json:"projection_version"`
	NormalizedConfigurationSHA256 string `json:"normalized_configuration_sha256"`
	NormalizedSourceSHA256        string `json:"normalized_source_sha256"`
	CanonicalOutputSHA256         string `json:"canonical_output_sha256"`
}

var (
	// ErrInvalid is an array that is not of closed Table 15-A objects.
	ErrInvalid = errors.New("projectionrefcontract: invalid source_projection_ref.v2")
	// ErrDuplicateView is two references to one graph_view_id.
	ErrDuplicateView = errors.New("projectionrefcontract: duplicate graph_view_id")
	// ErrUnsorted is references out of bytewise graph_view_id order.
	ErrUnsorted = errors.New("projectionrefcontract: graph_view_id out of order")
)

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Decode admits a graph_projection_refs array: closed Table 15-A objects with
// distinct graph_view_id values in bytewise order. A schema defect is
// ErrInvalid; a duplicate view, checked before order, is ErrDuplicateView.
func Decode(raw json.RawMessage) ([]Ref, error) {
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil || items == nil {
		return nil, ErrInvalid
	}
	refs := make([]Ref, 0, len(items))
	for _, item := range items {
		ref, ok := decodeRef(item)
		if !ok {
			return nil, ErrInvalid
		}
		refs = append(refs, ref)
	}
	seen := make(map[string]struct{}, len(refs))
	for _, ref := range refs {
		if _, repeated := seen[ref.GraphViewID]; repeated {
			return nil, ErrDuplicateView
		}
		seen[ref.GraphViewID] = struct{}{}
	}
	for index := 1; index < len(refs); index++ {
		if refs[index-1].GraphViewID > refs[index].GraphViewID {
			return nil, ErrUnsorted
		}
	}
	return refs, nil
}

func decodeRef(item map[string]json.RawMessage) (Ref, bool) {
	var ref Ref
	members := []struct {
		name   string
		target *string
		digest bool
	}{
		{"source_owner_id", &ref.SourceOwnerID, false},
		{"graph_view_id", &ref.GraphViewID, false},
		{"projection_result_id", &ref.ProjectionResultID, false},
		{"source_snapshot_id", &ref.SourceSnapshotID, false},
		{"projection_schema_id", &ref.ProjectionSchemaID, false},
		{"projection_version", &ref.ProjectionVersion, false},
		{"normalized_configuration_sha256", &ref.NormalizedConfigurationSHA256, true},
		{"normalized_source_sha256", &ref.NormalizedSourceSHA256, true},
		{"canonical_output_sha256", &ref.CanonicalOutputSHA256, true},
	}
	if len(item) != len(members) {
		return Ref{}, false
	}
	for _, member := range members {
		value, present := item[member.name]
		if !present || json.Unmarshal(value, member.target) != nil {
			return Ref{}, false
		}
		if member.digest && !sha256Hex.MatchString(*member.target) || !member.digest && !textcontract.ValidIdentifier(*member.target) {
			return Ref{}, false
		}
	}
	result, prefixed := strings.CutPrefix(ref.ProjectionResultID, projectionResultPrefix)
	return ref, prefixed && sha256Hex.MatchString(result) &&
		ref.SourceOwnerID == SourceOwnerNetworkFlowActivity && ref.ProjectionSchemaID == ProjectionSchemaID
}
