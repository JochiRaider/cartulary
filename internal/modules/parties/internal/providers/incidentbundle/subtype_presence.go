package incidentbundle

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/records/subtypepresence"
)

type incidentBundleSubtypeSource struct{}

func SubtypeContribution() subtypepresence.Contribution {
	return subtypepresence.Contribution{
		FamilyID: "parties",
		Source:   incidentBundleSubtypeSource{},
	}
}

func (incidentBundleSubtypeSource) SupportedRecordTypes() []subtypepresence.RecordType {
	return []subtypepresence.RecordType{subtypepresence.RecordTypeParty}
}

func (incidentBundleSubtypeSource) VisitSubtypeBindingsTx(
	ctx context.Context,
	tx pgx.Tx,
	incidentID uuid.UUID,
	visit func(subtypepresence.Binding) error,
) error {
	rows, err := tx.Query(ctx, `
SELECT record_id, incident_id
  FROM parties
 WHERE incident_id = $1
 ORDER BY record_id
`, incidentID)
	if err != nil {
		return fmt.Errorf("query Party subtype bindings: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var binding subtypepresence.Binding
		binding.RecordType = subtypepresence.RecordTypeParty
		if err := rows.Scan(&binding.RecordID, &binding.IncidentID); err != nil {
			return fmt.Errorf("scan Party subtype binding: %w", err)
		}
		if err := visit(binding); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("read Party subtype bindings: %w", err)
	}
	return nil
}
