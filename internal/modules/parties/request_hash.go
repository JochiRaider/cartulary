package parties

import (
	"crypto/sha256"

	"github.com/JochiRaider/cartulary/internal/gen/partypolicy"
	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

func createMutationRequestHash(values map[string]policy.Value) ([sha256.Size]byte, error) {
	fields := make(map[string]any, len(policy.FieldKeys()))
	for _, fieldKey := range policy.FieldKeys() {
		fields[fieldKey] = values[fieldKey].CanonicalHashValue()
	}
	return mutationRequestHash(map[string]any{
		"algorithm_id":   partypolicy.MutationRequestHashAlgorithmID,
		"operation_id":   workbookCreateOperation,
		"view_schema_id": ViewSchemaID,
		"fields":         fields,
	})
}

func patchMutationRequestHash(baseRowVersion int64, changes []patchChange) ([sha256.Size]byte, error) {
	preimageChanges := make([]map[string]any, 0, len(changes))
	for _, change := range changes {
		preimageChanges = append(preimageChanges, map[string]any{
			"field_key": change.fieldKey,
			"value":     change.value.CanonicalHashValue(),
		})
	}
	return mutationRequestHash(map[string]any{
		"algorithm_id":     partypolicy.MutationRequestHashAlgorithmID,
		"operation_id":     workbookPatchOperation,
		"view_schema_id":   ViewSchemaID,
		"base_row_version": baseRowVersion,
		"changes":          preimageChanges,
	})
}

func conflictMutationRequestHash(admission ConflictResolveAdmission) ([sha256.Size]byte, error) {
	return mutationRequestHash(map[string]any{
		"algorithm_id":        partypolicy.MutationRequestHashAlgorithmID,
		"operation_id":        workbookConflictResolveOperation,
		"record_id":           admission.claims.RecordID.String(),
		"view_schema_id":      admission.claims.ViewSchemaID,
		"field_key":           admission.claims.FieldKey,
		"current_row_version": admission.claims.CurrentRowVersion,
		"conflict_token":      admission.conflictToken,
		"resolution_kind":     admission.resolutionKind,
		"resolved_value":      admission.resolvedValue,
	})
}

func mutationRequestHash(preimage any) ([sha256.Size]byte, error) {
	canonical, err := canonicaljson.Marshal(preimage)
	if err != nil {
		return [sha256.Size]byte{}, err
	}
	return sha256.Sum256(canonical), nil
}
