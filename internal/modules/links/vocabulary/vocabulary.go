// Package vocabulary defines the closed link type and link provenance
// vocabularies and their stored tokens.
package vocabulary

import "fmt"

// LinkType is the closed set of link types. The zero value is invalid.
type LinkType uint8

// The link types, in token order. LinkTypeInvalid is the zero value.
const (
	LinkTypeInvalid LinkType = iota
	LinkTypeObservedOnHost
	LinkTypeObservedAsIdentity
	LinkTypeReferencesIndicator
	LinkTypeAttachedEvidence
	LinkTypeReferencesArtifact
	LinkTypeDerivedFrom
	LinkTypeMergedInto
	LinkTypeSupportedBy
	LinkTypeReferencesRecord
	LinkTypeSupersedes
)

var linkTypeTokens = [...]string{
	LinkTypeInvalid:             "",
	LinkTypeObservedOnHost:      "observed_on_host",
	LinkTypeObservedAsIdentity:  "observed_as_identity",
	LinkTypeReferencesIndicator: "references_indicator",
	LinkTypeAttachedEvidence:    "attached_evidence",
	LinkTypeReferencesArtifact:  "references_artifact",
	LinkTypeDerivedFrom:         "derived_from",
	LinkTypeMergedInto:          "merged_into",
	LinkTypeSupportedBy:         "supported_by",
	LinkTypeReferencesRecord:    "references_record",
	LinkTypeSupersedes:          "supersedes",
}

// ParseLinkType returns the link type whose stored token is value. It refuses
// the empty and unknown tokens.
func ParseLinkType(value string) (LinkType, error) {
	for candidate := LinkTypeObservedOnHost; candidate <= LinkTypeSupersedes; candidate++ {
		if linkTypeTokens[candidate] == value {
			return candidate, nil
		}
	}
	return LinkTypeInvalid, fmt.Errorf("links: invalid link type %q", value)
}

// String returns the stored token, or the empty string for an invalid value.
func (value LinkType) String() string {
	if value <= LinkTypeInvalid || int(value) >= len(linkTypeTokens) {
		return ""
	}
	return linkTypeTokens[value]
}

// MarshalText encodes the stored token.
func (value LinkType) MarshalText() ([]byte, error) {
	return []byte(value.String()), nil
}

// LinkProvenance is the closed set of link provenances. The zero value is
// invalid.
type LinkProvenance uint8

// The link provenances, in token order. LinkProvenanceInvalid is the zero value.
const (
	LinkProvenanceInvalid LinkProvenance = iota
	LinkProvenanceManual
	LinkProvenanceAutoMatch
	LinkProvenanceImport
	LinkProvenanceRollback
	LinkProvenanceSystem
)

var linkProvenanceTokens = [...]string{
	LinkProvenanceInvalid:   "",
	LinkProvenanceManual:    "manual",
	LinkProvenanceAutoMatch: "auto_match",
	LinkProvenanceImport:    "import",
	LinkProvenanceRollback:  "rollback",
	LinkProvenanceSystem:    "system",
}

// ParseLinkProvenance returns the provenance whose stored token is value. It
// refuses the empty and unknown tokens.
func ParseLinkProvenance(value string) (LinkProvenance, error) {
	for candidate := LinkProvenanceManual; candidate <= LinkProvenanceSystem; candidate++ {
		if linkProvenanceTokens[candidate] == value {
			return candidate, nil
		}
	}
	return LinkProvenanceInvalid, fmt.Errorf("links: invalid link provenance %q", value)
}

// String returns the stored token, or the empty string for an invalid value.
func (value LinkProvenance) String() string {
	if value <= LinkProvenanceInvalid || int(value) >= len(linkProvenanceTokens) {
		return ""
	}
	return linkProvenanceTokens[value]
}

// MarshalText encodes the stored token.
func (value LinkProvenance) MarshalText() ([]byte, error) {
	return []byte(value.String()), nil
}
