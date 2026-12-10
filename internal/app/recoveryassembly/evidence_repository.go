package recoveryassembly

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/application"
	"github.com/JochiRaider/cartulary/internal/platform/administrativeaudit"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type recoveryEvidenceRepository struct {
	db      dbport.DB
	loadKey func() (recovery.RecoveryEncryptionKey, error)
}

type recoveryJournalAdmissionPayload struct {
	SchemaID           string                `json:"schema_id"`
	RecordKind         string                `json:"record_kind"`
	OperationID        uuid.UUID             `json:"operation_id"`
	Operation          application.Operation `json:"operation"`
	AttemptID          *string               `json:"attempt_id"`
	StartedAt          time.Time             `json:"started_at"`
	BackupSetID        *uuid.UUID            `json:"backup_set_id"`
	ConsistencyPointAt *time.Time            `json:"consistency_point_at"`
	ArtifactKinds      []string              `json:"artifact_kinds"`
}

type recoveryAuditSummary struct {
	SchemaID           string                      `json:"schema_id"`
	OperationID        uuid.UUID                   `json:"operation_id"`
	Operation          application.Operation       `json:"operation"`
	AttemptID          *string                     `json:"attempt_id"`
	Result             application.ResultStatus    `json:"result"`
	StartedAt          time.Time                   `json:"started_at"`
	CompletedAt        time.Time                   `json:"completed_at"`
	BackupSetID        *uuid.UUID                  `json:"backup_set_id"`
	ConsistencyPointAt *time.Time                  `json:"consistency_point_at"`
	ArtifactCounts     []application.ArtifactCount `json:"artifact_counts"`
	ErrorCode          *string                     `json:"error_code"`
	ErrorReason        *string                     `json:"error_reason"`
}

func NewRecoveryEvidenceRepository(
	db dbport.DB,
	loadKey func() (recovery.RecoveryEncryptionKey, error),
) (application.RecoveryEvidenceRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("recovery evidence repository requires writable database")
	}
	if loadKey == nil {
		return nil, fmt.Errorf("recovery evidence repository requires recovery key loader")
	}
	return &recoveryEvidenceRepository{db: db, loadKey: loadKey}, nil
}

func (repository *recoveryEvidenceRepository) AppendAdmission(ctx context.Context, record application.RecoveryAdmissionRecord) error {
	record, err := application.NormalizeAdmissionRecord(record)
	if err != nil {
		return err
	}
	payload := recoveryJournalAdmissionPayload{
		SchemaID:           application.RecoveryJournalPayloadSchemaID,
		RecordKind:         "admission",
		OperationID:        record.OperationID,
		Operation:          record.Operation,
		AttemptID:          record.AttemptID,
		StartedAt:          record.StartedAt,
		BackupSetID:        record.BackupSetID,
		ConsistencyPointAt: record.ConsistencyPointAt,
		ArtifactKinds:      record.ArtifactKinds,
	}
	envelope, err := repository.encryptPayload(record.OperationID, record.Operation, "admission", payload)
	if err != nil {
		return err
	}
	tx, err := repository.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin recovery admission evidence transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := appendRecoveryJournalEnvelope(ctx, tx, recoveryJournalEnvelopeRecord{
		OperationID: record.OperationID,
		Operation:   record.Operation,
		Result:      "started",
		BackupSetID: record.BackupSetID,
		Envelope:    envelope,
		RecordedAt:  record.StartedAt,
	}); err != nil {
		return err
	}
	// A backup_create admission and its candidate commit together, so the
	// register never holds a candidate the journal did not admit, nor the
	// reverse.
	if record.Operation == application.OperationBackupCreate {
		if err := recovery.RecordBackupCandidate(ctx, tx, *record.BackupSetID, record.OperationID, record.StartedAt); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit recovery admission evidence transaction: %w", err)
	}
	return nil
}

func (repository *recoveryEvidenceRepository) AppendCompletion(ctx context.Context, record application.RecoveryCompletionRecord) error {
	completion, err := repository.prepareCompletion(record)
	if err != nil {
		return err
	}
	tx, err := repository.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin recovery terminal evidence transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := completion.append(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit recovery terminal evidence transaction: %w", err)
	}
	return nil
}

// preparedCompletion is a sealed operator-journal terminal record with its
// administrative-audit summary, ready to append in the caller's transaction.
type preparedCompletion struct {
	record   application.RecoveryCompletionRecord
	envelope recovery.OperatorRecoveryJournalEnvelope
	summary  recoveryAuditSummary
}

func (repository *recoveryEvidenceRepository) prepareCompletion(record application.RecoveryCompletionRecord) (preparedCompletion, error) {
	record, err := application.NormalizeCompletionRecord(record)
	if err != nil {
		return preparedCompletion{}, err
	}
	body, err := application.EncodeRecoveryCompletion(record)
	if err != nil {
		return preparedCompletion{}, err
	}
	envelope, err := repository.encryptPayloadBytes(record.OperationID, record.Operation, "completion", body)
	if err != nil {
		return preparedCompletion{}, err
	}
	return preparedCompletion{record: record, envelope: envelope, summary: recoveryAuditSummary{
		SchemaID:           application.RecoveryAuditSummarySchemaID,
		OperationID:        record.OperationID,
		Operation:          record.Operation,
		AttemptID:          record.AttemptID,
		Result:             record.Result,
		StartedAt:          record.StartedAt,
		CompletedAt:        record.CompletedAt,
		BackupSetID:        record.BackupSetID,
		ConsistencyPointAt: record.ConsistencyPointAt,
		ArtifactCounts:     record.ArtifactCounts,
		ErrorCode:          record.ErrorCode,
		ErrorReason:        record.ErrorReason,
	}}, nil
}

func (completion preparedCompletion) append(ctx context.Context, tx pgx.Tx) error {
	record := completion.record
	if err := appendRecoveryJournalEnvelope(ctx, tx, recoveryJournalEnvelopeRecord{
		OperationID: record.OperationID,
		Operation:   record.Operation,
		Result:      string(record.Result),
		BackupSetID: record.BackupSetID,
		ErrorCode:   record.ErrorCode,
		ErrorReason: record.ErrorReason,
		Envelope:    completion.envelope,
		RecordedAt:  record.CompletedAt,
	}); err != nil {
		return err
	}
	return appendRecoveryAuditSummary(ctx, tx, record, completion.summary)
}

func (repository *recoveryEvidenceRepository) FindEvidence(ctx context.Context, operationID uuid.UUID, operation application.Operation, attemptID *string) (application.RecoveryOperationEvidence, error) {
	if repository == nil || repository.db == nil || operationID == uuid.Nil {
		return application.RecoveryOperationEvidence{}, fmt.Errorf("recovery evidence lookup requires exact identities")
	}
	rows, err := repository.db.Query(ctx, `SELECT result,envelope_schema_id,encryption_mode,key_fingerprint_sha256,payload_sha256,operator_recovery_journal_id::text,sealed_payload
 FROM operator_recovery_journal WHERE operation_id=$1 AND operation=$2
 ORDER BY created_at,operator_recovery_journal_id`, operationID, operation)
	if err != nil {
		return application.RecoveryOperationEvidence{}, fmt.Errorf("query Recovery evidence: %w", err)
	}
	defer rows.Close()
	key, err := repository.loadKey()
	if err != nil {
		return application.RecoveryOperationEvidence{}, err
	}
	var evidence application.RecoveryOperationEvidence
	var selectedBody []byte
	for rows.Next() {
		var result string
		var envelope recovery.OperatorRecoveryJournalEnvelope
		if err := rows.Scan(&result, &envelope.SchemaID, &envelope.EncryptionMode, &envelope.KeyFingerprintSHA256, &envelope.PayloadSHA256, &envelope.RecordID, &envelope.SealedPayload); err != nil {
			return application.RecoveryOperationEvidence{}, err
		}
		if result == "started" {
			body, err := recovery.DecryptOperatorRecoveryJournalPayload(key, recoveryEvidenceAAD(operationID, operation, "admission"), envelope)
			if err != nil {
				return application.RecoveryOperationEvidence{}, err
			}
			admission, err := decodeRecoveryAdmission(body)
			if err != nil {
				return application.RecoveryOperationEvidence{}, err
			}
			if admission.OperationID != operationID || admission.Operation != operation {
				return application.RecoveryOperationEvidence{}, fmt.Errorf("recovery admission identity mismatch")
			}
			if sameOptionalString(admission.AttemptID, attemptID) {
				evidence.Admitted = true
			}
			continue
		}
		body, err := recovery.DecryptOperatorRecoveryJournalPayload(key, recoveryEvidenceAAD(operationID, operation, "completion"), envelope)
		if err != nil {
			return application.RecoveryOperationEvidence{}, err
		}
		record, err := application.DecodeRecoveryCompletion(body)
		if err != nil {
			return application.RecoveryOperationEvidence{}, err
		}
		if record.OperationID != operationID || record.Operation != operation {
			return application.RecoveryOperationEvidence{}, fmt.Errorf("recovery completion identity mismatch")
		}
		if !sameOptionalString(record.AttemptID, attemptID) {
			continue
		}
		if evidence.Completion != nil && !bytes.Equal(selectedBody, body) {
			return application.RecoveryOperationEvidence{}, fmt.Errorf("conflicting Recovery terminal evidence")
		}
		evidence.Completion = &record
		selectedBody = body
	}
	if err := rows.Err(); err != nil {
		return application.RecoveryOperationEvidence{}, err
	}
	return evidence, nil
}

// decodeRecoveryAdmission strictly decodes one admission payload.
func decodeRecoveryAdmission(body []byte) (recoveryJournalAdmissionPayload, error) {
	var payload recoveryJournalAdmissionPayload
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil {
		return recoveryJournalAdmissionPayload{}, fmt.Errorf("decode Recovery admission payload: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return recoveryJournalAdmissionPayload{}, fmt.Errorf("recovery admission payload has trailing content")
	}
	if payload.SchemaID != application.RecoveryJournalPayloadSchemaID || payload.RecordKind != "admission" {
		return recoveryJournalAdmissionPayload{}, fmt.Errorf("unsupported Recovery journal payload schema or record kind")
	}
	return payload, nil
}

func sameOptionalString(left *string, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func (repository *recoveryEvidenceRepository) encryptPayload(
	operationID uuid.UUID,
	operation application.Operation,
	recordKind string,
	payload any,
) (recovery.OperatorRecoveryJournalEnvelope, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return recovery.OperatorRecoveryJournalEnvelope{}, fmt.Errorf("encode operator recovery journal payload: %w", err)
	}
	return repository.encryptPayloadBytes(operationID, operation, recordKind, body)
}

func (repository *recoveryEvidenceRepository) encryptPayloadBytes(operationID uuid.UUID, operation application.Operation, recordKind string, body []byte) (recovery.OperatorRecoveryJournalEnvelope, error) {
	key, err := repository.loadKey()
	if err != nil {
		return recovery.OperatorRecoveryJournalEnvelope{}, err
	}
	envelope, err := recovery.EncryptOperatorRecoveryJournalPayload(
		key,
		uuid.NewString(),
		recoveryEvidenceAAD(operationID, operation, recordKind),
		body,
	)
	if err != nil {
		return recovery.OperatorRecoveryJournalEnvelope{}, err
	}
	return envelope, nil
}

type recoveryJournalEnvelopeRecord struct {
	OperationID uuid.UUID
	Operation   application.Operation
	Result      string
	BackupSetID *uuid.UUID
	ErrorCode   *string
	ErrorReason *string
	Envelope    recovery.OperatorRecoveryJournalEnvelope
	RecordedAt  time.Time
}

func appendRecoveryJournalEnvelope(ctx context.Context, tx pgx.Tx, record recoveryJournalEnvelopeRecord) error {
	if _, err := tx.Exec(ctx, `
INSERT INTO operator_recovery_journal (
    operation_id,
    operation,
    result,
    backup_set_id,
    error_code,
    reason_code,
    envelope_schema_id,
    encryption_mode,
    key_fingerprint_sha256,
    payload_sha256,
    operator_recovery_journal_id,
    sealed_payload,
    created_at
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
`, record.OperationID, record.Operation, record.Result, record.BackupSetID, record.ErrorCode, record.ErrorReason, record.Envelope.SchemaID, record.Envelope.EncryptionMode, record.Envelope.KeyFingerprintSHA256, record.Envelope.PayloadSHA256, record.Envelope.RecordID, record.Envelope.SealedPayload, record.RecordedAt); err != nil {
		return fmt.Errorf("append operator recovery journal: %w", err)
	}
	return nil
}

func appendRecoveryAuditSummary(
	ctx context.Context,
	tx pgx.Tx,
	record application.RecoveryCompletionRecord,
	summary recoveryAuditSummary,
) error {
	reasonCode := record.ErrorReason
	operationID := record.OperationID.String()
	raw := administrativeaudit.RawEvent{
		EventSource: "operator.recovery." + string(record.Operation),
		EventKind:   "operator_recovery_" + string(record.Result),
		ReasonCode:  reasonCode,
		RequestID:   &operationID,
		After:       summary,
		OccurredAt:  record.CompletedAt,
	}
	actionCode, targetKind, targetID, changes, projected := recoveryAuditProjection(record)
	if !projected {
		if _, err := administrativeaudit.AppendRawTx(ctx, tx, raw); err != nil {
			return fmt.Errorf("append operator recovery raw audit summary: %w", err)
		}
		return nil
	}
	if _, err := administrativeaudit.AppendTx(ctx, tx, raw, administrativeaudit.Event{
		ScopeKind:  administrativeaudit.ScopeDeployment,
		OccurredAt: record.CompletedAt,
		ActorKind:  administrativeaudit.ActorOperator,
		Source:     administrativeaudit.SourceOperator,
		ActionCode: actionCode,
		TargetKind: targetKind,
		TargetID:   &targetID,
		Changes:    changes,
		ReasonCode: reasonCode,
	}); err != nil {
		return fmt.Errorf("append operator recovery audit summary: %w", err)
	}
	return nil
}

func recoveryAuditProjection(record application.RecoveryCompletionRecord) (string, string, string, []administrativeaudit.Change, bool) {
	changes := []administrativeaudit.Change{
		administrativeaudit.Visible("operation", nil, record.Operation),
		administrativeaudit.Visible("result", nil, record.Result),
	}
	if record.ErrorCode != nil {
		changes = append(changes, administrativeaudit.Visible("error_code", nil, *record.ErrorCode))
	}
	if record.ErrorReason != nil {
		changes = append(changes, administrativeaudit.Visible("reason_code", nil, *record.ErrorReason))
	}
	switch record.Operation {
	case application.OperationBackupCreate:
		if record.Result != application.ResultSucceeded || record.BackupSetID == nil {
			return "", "", "", nil, false
		}
		targetID := record.BackupSetID.String()
		changes = append(changes, administrativeaudit.Visible("backup_set_id", nil, targetID))
		return administrativeaudit.ActionBackupCreated, administrativeaudit.TargetBackupSet, targetID, changes, true
	case application.OperationRestoreLatest, application.OperationRestoreBundle:
		actionCode := administrativeaudit.ActionRestoreCompleted
		if record.Result == application.ResultStatus("failed") {
			actionCode = administrativeaudit.ActionRestoreFailed
		}
		return actionCode, administrativeaudit.TargetRestoreOperation, record.OperationID.String(), changes, true
	case application.OperationRestoreVerifyLatest, application.OperationRestoreVerifyDue:
		return administrativeaudit.ActionRestoreVerificationCompleted, administrativeaudit.TargetRestoreOperation, record.OperationID.String(), changes, true
	default:
		return "", "", "", nil, false
	}
}

func recoveryEvidenceAAD(operationID uuid.UUID, operation application.Operation, recordKind string) string {
	return application.RecoveryJournalPayloadSchemaID + "\n" + operationID.String() + "\n" + string(operation) + "\n" + recordKind
}
