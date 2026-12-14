package revisions

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/deleterestorecontract"
)

// viewSchemaIDsTx returns the view schema that serves each record, with one
// source read per record type in first-appearance order. A record type
// without a delete/restore source fails with errUnsupportedRecordType, and a
// record its source does not serve with pgx.ErrNoRows.
func (s *commandStore) viewSchemaIDsTx(ctx context.Context, tx pgx.Tx, records []RecordEnvelope) (map[uuid.UUID]string, error) {
	var recordTypes []string
	byType := make(map[string][]uuid.UUID)
	for _, record := range records {
		if _, seen := byType[record.RecordType]; !seen {
			recordTypes = append(recordTypes, record.RecordType)
		}
		byType[record.RecordType] = append(byType[record.RecordType], record.RecordID)
	}
	views := make(map[uuid.UUID]string, len(records))
	for _, recordType := range recordTypes {
		source, ok := s.deleteRestoreSources.Source(recordType)
		if !ok {
			return nil, errUnsupportedRecordType
		}
		recordIDs := byType[recordType]
		typeViews, err := source.ViewSchemaIDsTx(ctx, tx, recordIDs)
		if err != nil {
			return nil, err
		}
		for _, recordID := range recordIDs {
			view, found := typeViews[recordID]
			if !found {
				return nil, pgx.ErrNoRows
			}
			views[recordID] = view
		}
	}
	return views, nil
}

// viewSchemaIDTx returns the view schema that serves one record of source.
func viewSchemaIDTx(ctx context.Context, tx pgx.Tx, source deleterestorecontract.DeleteRestoreSource, recordID uuid.UUID) (string, error) {
	views, err := source.ViewSchemaIDsTx(ctx, tx, []uuid.UUID{recordID})
	if err != nil {
		return "", err
	}
	view, found := views[recordID]
	if !found {
		return "", pgx.ErrNoRows
	}
	return view, nil
}
