package deleterestore

import (
	"errors"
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
	fields, err := policy.ReadStoredSource(source)
	var invalid *policy.StoredSourceError
	if errors.As(err, &invalid) {
		return fmt.Errorf("invalid Party snapshot field %q", invalid.FieldKey)
	}
	if err != nil {
		return err
	}
	for _, field := range fields {
		if !field.Present {
			return fmt.Errorf("missing Party snapshot field %q", field.Field.FieldKey)
		}
		if _, exact := field.AdmitExact(); !exact {
			return fmt.Errorf("noncanonical Party snapshot field %q", field.Field.FieldKey)
		}
	}
	return nil
}
