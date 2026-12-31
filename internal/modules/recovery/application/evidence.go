package application

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

const (
	RecoveryJournalPayloadSchemaID = recovery.RecoveryJournalPayloadSchemaID
	RecoveryAuditSummarySchemaID   = "cartulary.operator_recovery_audit_summary.v3"
)

type ArtifactCount struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
}

type RecoveryAdmissionRecord struct {
	OperationID        uuid.UUID
	Operation          Operation
	AttemptID          *string
	StartedAt          time.Time
	BackupSetID        *uuid.UUID
	ConsistencyPointAt *time.Time
	ArtifactKinds      []string
}

type RecoveryCompletionRecord struct {
	OperationID        uuid.UUID
	Operation          Operation
	AttemptID          *string
	StartedAt          time.Time
	CompletedAt        time.Time
	Result             ResultStatus
	BackupSetID        *uuid.UUID
	ConsistencyPointAt *time.Time
	ArtifactCounts     []ArtifactCount
	ErrorCode          *string
	ErrorReason        *string
	RestoreGeneration  *recovery.RestoreGenerationEvidence
	TargetBindings     *recovery.TargetBindingDigests
}

// ErrOperationIdentityUsed reports journal evidence that an operation identity
// already holds and that the write at hand may not add to: an admission the
// rule refuses, or a second terminal record.
var ErrOperationIdentityUsed = errors.New("recovery operation identity already holds journal evidence")

// ErrOperationIdentityMismatch reports an operation ID whose journal evidence
// belongs to another operation. A supplied ID never authorizes a different
// operation (Core 01 REQ-01-593).
var ErrOperationIdentityMismatch = errors.New("recovery operation ID holds journal evidence of another operation")

// AdmissionRule names the prior journal evidence that refuses an admission.
type AdmissionRule int

const (
	// AdmitUnused admits an identity that holds no journal evidence.
	AdmitUnused AdmissionRule = iota + 1
	// AdmitUncompleted also admits an identity that holds an admission and no
	// terminal record. An interrupted restore leaves exactly that, and its
	// target marker, not the journal, decides whether it may run again.
	AdmitUncompleted
)

// Refuses reports whether the rule refuses an identity that holds prior. An
// unknown rule refuses everything.
func (rule AdmissionRule) Refuses(prior RecoveryOperationEvidence) bool {
	switch rule {
	case AdmitUnused:
		return prior.Exists()
	case AdmitUncompleted:
		return prior.Completion != nil
	default:
		return true
	}
}

// RecoveryEvidenceRepository is the operator recovery journal. Every write for
// one operation ID is serialized, whether or not the operation holds the
// recovery-operation exclusion, so the journal itself decides what an identity
// may record.
type RecoveryEvidenceRepository interface {
	// AppendAdmission is the admission step. In one serialized step it reads
	// the evidence the identity holds, applies the rule and appends the
	// admission record. It returns the evidence held before the append. A
	// refusal writes nothing and returns that evidence with an error that
	// wraps ErrOperationIdentityUsed or ErrOperationIdentityMismatch.
	AppendAdmission(context.Context, RecoveryAdmissionRecord, AdmissionRule) (RecoveryOperationEvidence, error)
	// AppendCompletion appends the terminal record of one operation identity
	// and attempt. It refuses a second one with ErrOperationIdentityUsed.
	AppendCompletion(context.Context, RecoveryCompletionRecord) error
	// FindEvidence returns the admission and terminal evidence recorded for one
	// operation identity and attempt. An operation ID that holds evidence of
	// another operation fails with ErrOperationIdentityMismatch.
	FindEvidence(context.Context, uuid.UUID, Operation, *string) (RecoveryOperationEvidence, error)
}

// RecoveryOperationEvidence is the journal evidence held for one operation
// identity and attempt.
type RecoveryOperationEvidence struct {
	// Admitted reports a recorded admission.
	Admitted bool
	// Completion is the terminal record, or nil.
	Completion *RecoveryCompletionRecord
}

// Exists reports whether the identity holds any journal evidence.
func (evidence RecoveryOperationEvidence) Exists() bool {
	return evidence.Admitted || evidence.Completion != nil
}

type RecoveryEvidenceRepositoryFactory func(dbport.DB) (RecoveryEvidenceRepository, error)

func NormalizeAdmissionRecord(record RecoveryAdmissionRecord) (RecoveryAdmissionRecord, error) {
	if err := validateEvidenceIdentity(record.OperationID, record.Operation, record.AttemptID); err != nil {
		return RecoveryAdmissionRecord{}, err
	}
	record.StartedAt = record.StartedAt.UTC()
	if record.StartedAt.IsZero() {
		return RecoveryAdmissionRecord{}, fmt.Errorf("recovery admission started_at is required")
	}
	// A backup_create admission names the candidate it allocated, which the
	// same transaction records in the candidate register (REQ-01-596 step 2).
	if record.Operation == OperationBackupCreate && (record.BackupSetID == nil || *record.BackupSetID == uuid.Nil) {
		return RecoveryAdmissionRecord{}, fmt.Errorf("backup_create admission requires its candidate backup_set_id")
	}
	record.ConsistencyPointAt = normalizedTimePointer(record.ConsistencyPointAt)
	record.ArtifactKinds = normalizedArtifactKinds(record.ArtifactKinds)
	return record, nil
}

// times is what the record gives the outcome it holds.
func (record RecoveryCompletionRecord) times() *RecordedTimes {
	return &RecordedTimes{StartedAt: record.StartedAt, CompletedAt: record.CompletedAt}
}

func NormalizeCompletionRecord(record RecoveryCompletionRecord) (RecoveryCompletionRecord, error) {
	if record.TargetBindings != nil {
		b := *record.TargetBindings
		if !isLowerSHA256(b.DatabaseSHA256) || !isLowerSHA256(b.ObjectStoreSHA256) || !isLowerSHA256(b.ReferencePackStorageSHA256) || !isLowerSHA256(b.ExportOutputsSHA256) {
			return RecoveryCompletionRecord{}, fmt.Errorf("restore target binding digests are invalid")
		}
		record.TargetBindings = &b
	} else if record.RestoreGeneration != nil {
		return RecoveryCompletionRecord{}, fmt.Errorf("restore completion target binding digests are required")
	}
	if err := validateEvidenceIdentity(record.OperationID, record.Operation, record.AttemptID); err != nil {
		return RecoveryCompletionRecord{}, err
	}
	record.StartedAt = record.StartedAt.UTC()
	record.CompletedAt = record.CompletedAt.UTC()
	if record.StartedAt.IsZero() || record.CompletedAt.IsZero() {
		return RecoveryCompletionRecord{}, fmt.Errorf("recovery completion timestamps are required")
	}
	if record.CompletedAt.Before(record.StartedAt) {
		return RecoveryCompletionRecord{}, fmt.Errorf("recovery completion completed_at precedes started_at")
	}
	switch record.Result {
	case ResultSucceeded, ResultNoOp:
		// Core 01 REQ-01-595: only a due run with nothing due and a prune that
		// removed nothing end without doing their work.
		if record.Result == ResultNoOp && record.Operation != OperationRestoreVerifyDue && record.Operation != OperationBackupPrune {
			return RecoveryCompletionRecord{}, fmt.Errorf("recovery completion no_op is only valid for restore_verify_due and backup_prune")
		}
		if record.ErrorCode != nil || record.ErrorReason != nil {
			return RecoveryCompletionRecord{}, fmt.Errorf("successful recovery completion must not contain error fields")
		}
	default:
		if record.Result != ResultFailed {
			return RecoveryCompletionRecord{}, fmt.Errorf("recovery completion result %q is invalid", record.Result)
		}
		if normalizedOptionalString(record.ErrorCode) == nil || normalizedOptionalString(record.ErrorReason) == nil {
			return RecoveryCompletionRecord{}, fmt.Errorf("failed recovery completion requires error code and reason")
		}
		record.ErrorCode = normalizedOptionalString(record.ErrorCode)
		record.ErrorReason = normalizedOptionalString(record.ErrorReason)
	}
	record.ConsistencyPointAt = normalizedTimePointer(record.ConsistencyPointAt)
	counts, err := normalizedArtifactCounts(record.ArtifactCounts)
	if err != nil {
		return RecoveryCompletionRecord{}, err
	}
	record.ArtifactCounts = counts
	perTarget := record.Result != ResultNoOp && (record.Operation == OperationRestoreLatest || record.Operation == OperationRestoreBundle || record.Operation == OperationRestoreVerifyLatest ||
		(record.Operation == OperationRestoreVerifyDue && record.AttemptID != nil))
	if perTarget && record.RestoreGeneration != nil {
		generation := record.RestoreGeneration
		if generation == nil || generation.TargetGenerationID == uuid.Nil || !isLowerSHA256(generation.RecoveryStateCatalogSHA256) || !isLowerSHA256(generation.CodecRegistrySHA256) || record.TargetBindings == nil || record.BackupSetID == nil || *record.BackupSetID == uuid.Nil || record.ConsistencyPointAt == nil {
			return RecoveryCompletionRecord{}, fmt.Errorf("admitted restore completion generation and identity are required")
		}
		copied := *generation
		record.RestoreGeneration = &copied
	} else if record.RestoreGeneration != nil || record.TargetBindings != nil {
		return RecoveryCompletionRecord{}, fmt.Errorf("restore generation and bindings must be paired on a per-target completion")
	} else if perTarget && record.Result == ResultSucceeded {
		return RecoveryCompletionRecord{}, fmt.Errorf("successful restore completion requires admitted generation and bindings")
	}
	return record, nil
}

type recoveryJournalCompletionFields struct {
	SchemaID           string          `json:"schema_id"`
	RecordKind         string          `json:"record_kind"`
	OperationID        uuid.UUID       `json:"operation_id"`
	Operation          Operation       `json:"operation"`
	AttemptID          *string         `json:"attempt_id"`
	StartedAt          time.Time       `json:"started_at"`
	CompletedAt        time.Time       `json:"completed_at"`
	Result             ResultStatus    `json:"result"`
	BackupSetID        *uuid.UUID      `json:"backup_set_id"`
	ConsistencyPointAt *time.Time      `json:"consistency_point_at"`
	ArtifactCounts     []ArtifactCount `json:"artifact_counts"`
	ErrorCode          *string         `json:"error_code"`
	ErrorReason        *string         `json:"error_reason"`
}

type recoveryJournalCompletionPayload struct {
	recoveryJournalCompletionFields
	RestoreGeneration *recovery.RestoreGenerationEvidence `json:"restore_generation"`
	TargetBindings    *recovery.TargetBindingDigests      `json:"target_binding_digests"`
}

func artifactCountsFor(refs []ArtifactRef) []ArtifactCount {
	counts := make(map[string]int)
	for _, ref := range refs {
		kind := strings.TrimSpace(ref.Kind)
		if kind != "" {
			counts[kind]++
		}
	}
	out := make([]ArtifactCount, 0, len(counts))
	for kind, count := range counts {
		out = append(out, ArtifactCount{Kind: kind, Count: count})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Kind < out[j].Kind
	})
	return out
}

func validateEvidenceIdentity(operationID uuid.UUID, operation Operation, attemptID *string) error {
	if operationID == uuid.Nil {
		return fmt.Errorf("recovery evidence operation_id is required")
	}
	switch operation {
	case OperationBackupCreate, OperationBackupPrune, OperationBackupExportLatest, OperationRestoreBundle, OperationRestoreLatest, OperationRestoreVerifyLatest, OperationRestoreVerifyDue:
	default:
		return fmt.Errorf("recovery evidence operation %q is not mutating", operation)
	}
	if attemptID != nil && strings.TrimSpace(*attemptID) == "" {
		return fmt.Errorf("recovery evidence attempt_id must be null or non-empty")
	}
	return nil
}

func normalizedArtifactKinds(values []string) []string {
	set := make(map[string]struct{}, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" {
			set[value] = struct{}{}
		}
	}
	out := make([]string, 0, len(set))
	for value := range set {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func normalizedArtifactCounts(values []ArtifactCount) ([]ArtifactCount, error) {
	counts := make(map[string]int, len(values))
	for _, value := range values {
		kind := strings.TrimSpace(value.Kind)
		if kind == "" || value.Count < 0 {
			return nil, fmt.Errorf("recovery artifact count is invalid")
		}
		if _, duplicate := counts[kind]; duplicate {
			return nil, fmt.Errorf("recovery artifact count kind %q is duplicated", kind)
		}
		counts[kind] = value.Count
	}
	out := make([]ArtifactCount, 0, len(counts))
	for kind, count := range counts {
		out = append(out, ArtifactCount{Kind: kind, Count: count})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Kind < out[j].Kind
	})
	return out, nil
}

func normalizedOptionalString(value *string) *string {
	if value == nil {
		return nil
	}
	normalized := strings.TrimSpace(*value)
	if normalized == "" {
		return nil
	}
	return &normalized
}

func normalizedTimePointer(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	normalized := value.UTC()
	if normalized.IsZero() {
		return nil
	}
	return &normalized
}

// EncodeRecoveryCompletion shares the current closed journal shape across live
// and portable evidence stores.
func EncodeRecoveryCompletion(record RecoveryCompletionRecord) ([]byte, error) {
	record, err := NormalizeCompletionRecord(record)
	if err != nil {
		return nil, err
	}
	value := recoveryJournalCompletionPayload{
		recoveryJournalCompletionFields: recoveryJournalCompletionFields{SchemaID: RecoveryJournalPayloadSchemaID, RecordKind: "completion", OperationID: record.OperationID, Operation: record.Operation, AttemptID: record.AttemptID, StartedAt: record.StartedAt, CompletedAt: record.CompletedAt, Result: record.Result, BackupSetID: record.BackupSetID, ConsistencyPointAt: record.ConsistencyPointAt, ArtifactCounts: record.ArtifactCounts, ErrorCode: record.ErrorCode, ErrorReason: record.ErrorReason},
		RestoreGeneration:               record.RestoreGeneration, TargetBindings: record.TargetBindings,
	}
	return canonicaljson.Marshal(value)
}

// DecodeRecoveryCompletion admits only the exact current canonical encoding of
// one completion record. All current members are required, including nullable
// members: comparing the lossless admitted object with its typed projection
// rejects omitted fields and null-to-zero decoding at every nested struct
// boundary.
func DecodeRecoveryCompletion(body []byte) (RecoveryCompletionRecord, error) {
	admitted, err := canonicaljson.Canonicalize(body)
	if err != nil {
		return RecoveryCompletionRecord{}, fmt.Errorf("invalid Recovery journal JSON")
	}
	var value recoveryJournalCompletionPayload
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&value); err != nil {
		return RecoveryCompletionRecord{}, fmt.Errorf("decode Recovery completion payload: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return RecoveryCompletionRecord{}, fmt.Errorf("recovery completion payload has trailing content")
	}
	if value.SchemaID != RecoveryJournalPayloadSchemaID || value.RecordKind != "completion" {
		return RecoveryCompletionRecord{}, fmt.Errorf("unsupported Recovery journal payload schema or record kind")
	}
	projected, err := canonicaljson.Marshal(value)
	if err != nil || !bytes.Equal(admitted, projected) {
		return RecoveryCompletionRecord{}, fmt.Errorf("recovery completion payload has an incomplete or invalid shape")
	}
	if value.ArtifactCounts == nil || len(value.ArtifactCounts) > 128 {
		return RecoveryCompletionRecord{}, fmt.Errorf("recovery completion payload has invalid artifact counts")
	}
	record, err := NormalizeCompletionRecord(RecoveryCompletionRecord{OperationID: value.OperationID, Operation: value.Operation, AttemptID: value.AttemptID, StartedAt: value.StartedAt, CompletedAt: value.CompletedAt, Result: value.Result, BackupSetID: value.BackupSetID, ConsistencyPointAt: value.ConsistencyPointAt, ArtifactCounts: value.ArtifactCounts, ErrorCode: value.ErrorCode, ErrorReason: value.ErrorReason, RestoreGeneration: value.RestoreGeneration, TargetBindings: value.TargetBindings})
	if err != nil {
		return RecoveryCompletionRecord{}, err
	}
	canonical, err := EncodeRecoveryCompletion(record)
	if err != nil || !bytes.Equal(body, canonical) {
		return RecoveryCompletionRecord{}, fmt.Errorf("completion payload is not the exact current canonical encoding")
	}
	return record, nil
}
