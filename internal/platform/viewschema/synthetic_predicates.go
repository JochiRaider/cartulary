package viewschema

import (
	"slices"
	"strings"
)

// FullTextPredicateSuffix ends the key of the filter-only text predicate
// (Core 01 REQ-01-719). The key is the schema's field-key prefix followed by
// this suffix.
const FullTextPredicateSuffix = ".full_text"

// RecordIDPredicateSuffix ends the key of the filter-only record-ID predicate
// (Core 01 REQ-01-720). The key is the schema's field-key prefix followed by
// this suffix.
const RecordIDPredicateSuffix = ".record_id"

// RecordIDPredicateMaxValues is the most record identifiers one record-ID
// operand may hold after duplicates coalesce (Core 01 REQ-01-720).
const RecordIDPredicateMaxValues = 100

// IsFullTextPredicate reports whether fieldKey names a text predicate.
func IsFullTextPredicate(fieldKey string) bool {
	return strings.HasSuffix(fieldKey, FullTextPredicateSuffix)
}

// IsRecordIDPredicate reports whether fieldKey names a record-ID predicate.
func IsRecordIDPredicate(fieldKey string) bool {
	return strings.HasSuffix(fieldKey, RecordIDPredicateSuffix)
}

// fullTextSources names, for each declared text predicate, the fields whose
// text it searches: exactly the fields its Core 01 §7.4 schema section names
// (REQ-01-719). No other code knows a predicate's sources.
var fullTextSources = map[string][]string{
	"evidence.full_text": {"evidence.title"},
	"finding.full_text":  {"finding.statement"},
	"host.full_text":     {"host.display_name", "host.hostname", "host.fqdn"},
	"identity.full_text": {"identity.display_name", "identity.upn", "identity.email", "identity.sam_account_name"},
	"note.full_text":     {"note.title", "note.body"},
	"timeline.full_text": {
		"timeline.activity_synopsis_text",
		"timeline.raw_activity_text",
		"timeline.device_object_text",
		"timeline.ip_address_text",
		"timeline.data_source_text",
		"timeline.mitre_stage_text",
	},
}

// FullTextSources returns, in declared order, the source fields of the text
// predicate fieldKey, or false when it has none.
func FullTextSources(fieldKey string) ([]string, bool) {
	sources, ok := fullTextSources[fieldKey]
	return slices.Clone(sources), ok
}
