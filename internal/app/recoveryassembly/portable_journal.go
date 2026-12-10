package recoveryassembly

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/application"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// portableRestoreJournal stores portable restore records in the target
// database's recovery_portable_journal, which Recovery only reads and
// appends to. A terminal record commits with the operator journal's terminal
// record and its administrative-audit summary, in one transaction.
type portableRestoreJournal struct {
	db       dbport.DB
	evidence *recoveryEvidenceRepository
}

func NewPortableRestoreJournal(
	db dbport.DB,
	loadKey func() (recovery.RecoveryEncryptionKey, error),
) (application.PortableRestoreJournal, error) {
	if db == nil {
		return nil, fmt.Errorf("portable restore journal requires the target database")
	}
	if loadKey == nil {
		return nil, fmt.Errorf("portable restore journal requires recovery key loader")
	}
	return &portableRestoreJournal{db: db, evidence: &recoveryEvidenceRepository{db: db, loadKey: loadKey}}, nil
}

func (journal *portableRestoreJournal) ReadRecord(ctx context.Context, operationID uuid.UUID, kind application.PortableRecordKind) (recovery.OperatorRecoveryJournalEnvelope, error) {
	if operationID == uuid.Nil || !kind.Valid() {
		return recovery.OperatorRecoveryJournalEnvelope{}, fmt.Errorf("portable restore record lookup requires exact identities")
	}
	var envelope recovery.OperatorRecoveryJournalEnvelope
	err := journal.db.QueryRow(ctx, `SELECT recovery_portable_journal_id::text, envelope_schema_id, encryption_mode,
 key_fingerprint_sha256, payload_sha256, sealed_payload
 FROM public.recovery_portable_journal WHERE operation_id=$1 AND record_kind=$2`, operationID, string(kind)).Scan(
		&envelope.RecordID, &envelope.SchemaID, &envelope.EncryptionMode,
		&envelope.KeyFingerprintSHA256, &envelope.PayloadSHA256, &envelope.SealedPayload)
	if errors.Is(err, pgx.ErrNoRows) {
		return recovery.OperatorRecoveryJournalEnvelope{}, application.ErrPortableRecordNotFound
	}
	if err != nil {
		return recovery.OperatorRecoveryJournalEnvelope{}, fmt.Errorf("read portable restore %s record: %w", kind, err)
	}
	return envelope, nil
}

func (journal *portableRestoreJournal) AppendIntent(ctx context.Context, operationID uuid.UUID, sealed recovery.OperatorRecoveryJournalEnvelope) error {
	tx, err := journal.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin portable restore intent transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := appendPortableRecord(ctx, tx, operationID, application.PortableRecordIntent, sealed); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit portable restore intent transaction: %w", err)
	}
	return nil
}

func (journal *portableRestoreJournal) AppendCompletion(ctx context.Context, sealed recovery.OperatorRecoveryJournalEnvelope, record application.RecoveryCompletionRecord) error {
	if record.Operation != application.OperationRestoreBundle {
		return fmt.Errorf("portable restore completion must record a restore bundle")
	}
	completion, err := journal.evidence.prepareCompletion(record)
	if err != nil {
		return err
	}
	tx, err := journal.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin portable restore terminal transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := appendPortableRecord(ctx, tx, completion.record.OperationID, application.PortableRecordCompletion, sealed); err != nil {
		return err
	}
	if err := completion.append(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit portable restore terminal transaction: %w", err)
	}
	return nil
}

func appendPortableRecord(ctx context.Context, tx pgx.Tx, operationID uuid.UUID, kind application.PortableRecordKind, sealed recovery.OperatorRecoveryJournalEnvelope) error {
	if operationID == uuid.Nil || !kind.Valid() {
		return fmt.Errorf("portable restore record requires exact identities")
	}
	if _, err := tx.Exec(ctx, `INSERT INTO public.recovery_portable_journal (
    recovery_portable_journal_id, operation_id, record_kind, envelope_schema_id, encryption_mode,
    key_fingerprint_sha256, payload_sha256, sealed_payload
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, sealed.RecordID, operationID, string(kind), sealed.SchemaID, sealed.EncryptionMode,
		sealed.KeyFingerprintSHA256, sealed.PayloadSHA256, sealed.SealedPayload); err != nil {
		return fmt.Errorf("append portable restore %s record: %w", kind, err)
	}
	return nil
}
