package viewschema

import "slices"

// ReadKindUser is the read kind of a field that holds one user identifier.
// Its cell also carries that user's current display name, which is what a
// reader is shown and what a sort follows, while the identifier stays the
// value of every write, filter and comparison (Core 01 REQ-01-725).
const ReadKindUser = "user"

// UserFields returns, in key order, the fields of the schema whose value is
// one user identifier.
func (s Schema) UserFields() []string {
	keys := []string{}
	for key, field := range s.fields {
		if field.ReadKind == ReadKindUser {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys
}
