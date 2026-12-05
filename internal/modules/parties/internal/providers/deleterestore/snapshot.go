package deleterestore

import (
	"fmt"
	"strings"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
	shape "github.com/JochiRaider/cartulary/internal/modules/revisions/deleterestorecontract"
)

// snapshotFieldGroups is the exact retained source shape: the record identity,
// then the registry's required source columns, then its optional ones.
var snapshotFieldGroups = func() []shape.SourceFieldGroup {
	var required, optional []string
	for _, field := range policy.Fields() {
		if field.Required {
			required = append(required, field.SourceColumn)
		} else {
			optional = append(optional, field.SourceColumn)
		}
	}
	return []shape.SourceFieldGroup{
		{Names: "record_id incident_id", Kind: shape.SourceUUID, Nullable: false},
		{Names: strings.Join(required, " "), Kind: shape.SourceString, Nullable: false},
		{Names: strings.Join(optional, " "), Kind: shape.SourceString, Nullable: true},
	}
}()

func ValidateSnapshotSource(record, source map[string]any) error {
	if err := shape.ValidateSourceObject(record, source, snapshotFieldGroups...); err != nil {
		return err
	}
	for _, field := range policy.Fields() {
		raw, present := source[field.SourceColumn]
		if !present {
			return fmt.Errorf("missing Party snapshot field %q", field.FieldKey)
		}
		var text *string
		if raw != nil {
			value, ok := raw.(string)
			if !ok {
				return fmt.Errorf("invalid Party snapshot field %q", field.FieldKey)
			}
			text = &value
		}
		if !policy.IsStoredExact(field.FieldKey, text) {
			return fmt.Errorf("noncanonical Party snapshot field %q", field.FieldKey)
		}
	}
	return nil
}
