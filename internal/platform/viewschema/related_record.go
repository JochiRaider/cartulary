package viewschema

import (
	"slices"
	"strings"
)

// RelatedRecordPredicateSuffix ends the key of the filter-only related-record
// predicate (Core 01 REQ-01-709). The key is the schema's field-key prefix
// followed by this suffix.
const RelatedRecordPredicateSuffix = ".related_record"

// IsRelatedRecordPredicate reports whether fieldKey names a related-record
// predicate.
func IsRelatedRecordPredicate(fieldKey string) bool {
	return strings.HasSuffix(fieldKey, RelatedRecordPredicateSuffix)
}

// relatedReferenceContracts are the direct reference contracts whose value is
// one same-incident record identifier.
var relatedReferenceContracts = []string{
	"same_incident_record_ref_v1",
	"same_incident_party_ref_v1",
	"same_incident_decision_ref_v1",
}

// RelatedReferenceFields returns, in key order, the fields of the schema whose
// current value is one same-incident record identifier. A row is related to a
// record when one of these fields holds it.
func (s Schema) RelatedReferenceFields() []string {
	keys := []string{}
	for key, field := range s.fields {
		if field.DirectReferenceContractID != nil && slices.Contains(relatedReferenceContracts, *field.DirectReferenceContractID) {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys
}
