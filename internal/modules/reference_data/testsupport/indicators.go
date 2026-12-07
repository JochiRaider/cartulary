// Package testsupport supplies owner-controlled fixtures to other owners.
// These fixtures construct records; conformance expectations remain separately
// authored vectors exercised through the real consumer and persistence ports.
package testsupport

import (
	"context"
	"strings"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/jackc/pgx/v5"
)

// fixtureSetID is the current set this fixture reports.
var fixtureSetID = "rpset_" + strings.Repeat("0", 64)

// EvaluateIndicator evaluates against the packaged Base indicator registry
// through the production contract, including request validation and public
// error mapping.
func EvaluateIndicator(typ, kind, raw string) (reference_data.IndicatorEvaluation, error) {
	result := IndicatorRegistry{}.EvaluateIndicatorValue(context.Background(), reference_data.EvaluateIndicatorRequest{PackSetID: fixtureSetID, IndicatorTypeID: typ, ValueKind: kind, RawValue: raw})
	if result.Error != nil {
		return reference_data.IndicatorEvaluation{}, result.Error
	}
	return *result.Value, nil
}

// builtinIndicatorPolicy reads the packaged Base indicator registry. It is
// the fixture's only use of packformat.IndicatorPolicies.
func builtinIndicatorPolicy(typeID string) (packformat.IndicatorPolicy, reference_data.PackProvenance, error) {
	for _, policy := range packformat.IndicatorPolicies() {
		if policy.Type == typeID {
			return policy, reference_data.PackProvenance{}, nil
		}
	}
	return packformat.IndicatorPolicy{}, reference_data.PackProvenance{}, &reference_data.ConsumerError{Code: reference_data.ConsumerIndicatorTypeUnsupported}
}

// IndicatorRegistry is an in-memory fixture for caller tests which do not
// exercise Reference Data storage. Production composition must use the real
// Runtime.Consumer and Runtime.RegistryAssignments views.
type IndicatorRegistry struct{}

func (IndicatorRegistry) BeginTx(context.Context, pgx.Tx) (reference_data.RegistryAssignment, error) {
	return IndicatorRegistry{}, nil
}
func (IndicatorRegistry) RecordUsage(context.Context, string) error { return nil }
func (IndicatorRegistry) ResolveCurrentPackSet(context.Context) reference_data.ConsumerResult[reference_data.PackSet] {
	return reference_data.ConsumerResult[reference_data.PackSet]{Value: &reference_data.PackSet{ID: fixtureSetID}}
}
func (IndicatorRegistry) EvaluateIndicatorValue(_ context.Context, request reference_data.EvaluateIndicatorRequest) reference_data.ConsumerResult[reference_data.IndicatorEvaluation] {
	return reference_data.EvaluateIndicatorEntry(request, builtinIndicatorPolicy)
}
func (IndicatorRegistry) GetPackEntry(context.Context, reference_data.GetPackEntryRequest) reference_data.ConsumerResult[reference_data.PackEntry] {
	return reference_data.ConsumerResult[reference_data.PackEntry]{Error: &reference_data.ConsumerError{Code: "entry_not_found"}}
}
func (IndicatorRegistry) LookupPackEntries(context.Context, reference_data.LookupPackEntriesRequest) reference_data.ConsumerResult[reference_data.PackEntryPage] {
	return reference_data.ConsumerResult[reference_data.PackEntryPage]{Error: &reference_data.ConsumerError{Code: "pack_unavailable"}}
}
func (IndicatorRegistry) GetPackProvenance(context.Context, reference_data.GetPackProvenanceRequest) reference_data.ConsumerResult[reference_data.PackProvenance] {
	return reference_data.ConsumerResult[reference_data.PackProvenance]{Error: &reference_data.ConsumerError{Code: "pack_unavailable"}}
}

func (IndicatorRegistry) GetPackDescriptor(context.Context, reference_data.GetPackDescriptorRequest) reference_data.ConsumerResult[reference_data.PackDescriptor] {
	return reference_data.ConsumerResult[reference_data.PackDescriptor]{Error: &reference_data.ConsumerError{Code: "pack_unavailable"}}
}
