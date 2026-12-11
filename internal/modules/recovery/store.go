package recovery

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	sqlc "github.com/JochiRaider/cartulary/internal/gen/sql"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

const (
	VerificationUnverified VerificationState = "unverified"
	VerificationVerified   VerificationState = "verified"
	VerificationFailed     VerificationState = "failed"

	MinimumRetentionDuration     = 30 * 24 * time.Hour
	latestSuccessfulBackupMaxAge = 24 * time.Hour
)

var (
	ErrBackupSetNotFound           = errors.New("recovery: backup set not found")
	ErrNoSuccessfulRetainedBackup  = errors.New("recovery: no successful retained backup")
	ErrLatestSuccessfulBackupStale = errors.New("recovery: latest successful retained backup is older than 24 hours")
	ErrInvalidBackupMetadata       = errors.New("recovery: invalid backup metadata")
	ErrInvalidVerificationState    = errors.New("recovery: invalid verification state")
	errInvalidVerificationBasis    = errors.New("recovery: invalid verification basis")
	ErrRetentionFloor              = errors.New("recovery: retention floor not satisfied")
)

type VerificationState string

type Store struct {
	pool dbport.DB
}

type BackupSet struct {
	BackupSetID                           uuid.UUID
	ConsistencyPointAt                    time.Time
	PostgresRestoreAnchor                 string
	ObjectStoreRestoreAnchor              string
	PostgresArtifactKey                   string
	PostgresArtifactSHA256                string
	PostgresArtifactSizeBytes             int64
	ObjectStoreArtifactKey                string
	ObjectStoreArtifactSHA256             string
	ObjectStoreArtifactSizeBytes          int64
	IntegrityManifestKey                  string
	IntegrityManifestSHA256               string
	IntegrityManifestSizeBytes            int64
	CreatedAt                             time.Time
	RetainedUntil                         time.Time
	PostgresRestoreAnchorRetainedUntil    time.Time
	ObjectStoreRestoreAnchorRetainedUntil time.Time
	VerificationState                     VerificationState
	LastVerifiedRestoreAt                 *time.Time
	LastVerificationBasisSHA256           string
}

// clone copies the metadata, including the time its pointer field refers to.
func (backupSet BackupSet) clone() BackupSet {
	if backupSet.LastVerifiedRestoreAt != nil {
		verifiedAt := *backupSet.LastVerifiedRestoreAt
		backupSet.LastVerifiedRestoreAt = &verifiedAt
	}
	return backupSet
}

type CreateRestoreVerificationRunParams struct {
	RestoreVerificationRunID uuid.UUID
	BackupSetID              uuid.UUID
	StartedAt                time.Time
	CompletedAt              time.Time
	VerificationState        VerificationState
	VerificationBasisSHA256  string
	FailureReason            string
	FailureMessage           string
}

type createBackupSetParams struct {
	BackupSetID                           uuid.UUID
	ConsistencyPointAt                    time.Time
	PostgresRestoreAnchor                 string
	ObjectStoreRestoreAnchor              string
	PostgresArtifactKey                   string
	PostgresArtifactSHA256                string
	PostgresArtifactSizeBytes             int64
	ObjectStoreArtifactKey                string
	ObjectStoreArtifactSHA256             string
	ObjectStoreArtifactSizeBytes          int64
	IntegrityManifestKey                  string
	IntegrityManifestSHA256               string
	IntegrityManifestSizeBytes            int64
	CreatedAt                             time.Time
	RetainedUntil                         time.Time
	PostgresRestoreAnchorRetainedUntil    time.Time
	ObjectStoreRestoreAnchorRetainedUntil time.Time
}

func NewStore(pool dbport.DB) *Store {
	return &Store{pool: pool}
}

func (s *Store) PublishCapturedBackup(
	ctx context.Context,
	captured CapturedBackup,
) (BackupSet, error) {
	manifest := captured.IntegrityManifest
	if captured.BackupSetID == uuid.Nil ||
		manifest.BackupSetID != captured.BackupSetID.String() ||
		captured.PostgresProof.LogicalRef != manifest.PostgresSnapshotRef ||
		captured.ObjectManifestProof.LogicalRef != manifest.ObjectStoreManifestRef ||
		captured.IntegrityProof.LogicalRef == "" {
		return BackupSet{}, fmt.Errorf(
			"%w: captured backup publication facts mismatch",
			ErrInvalidBackupMetadata,
		)
	}
	postgresKey := captured.PostgresProof.LogicalRef
	objectKey := captured.ObjectManifestProof.LogicalRef
	integrityKey := captured.IntegrityProof.LogicalRef
	return s.createCapturedBackupSet(ctx, createBackupSetParams{
		BackupSetID:                           captured.BackupSetID,
		ConsistencyPointAt:                    manifest.ConsistencyPointAt,
		PostgresRestoreAnchor:                 backupStorageAnchorScheme + postgresKey,
		ObjectStoreRestoreAnchor:              backupStorageAnchorScheme + objectKey,
		PostgresArtifactKey:                   postgresKey,
		PostgresArtifactSHA256:                captured.PostgresProof.PlaintextSHA256,
		PostgresArtifactSizeBytes:             captured.PostgresProof.PlaintextBytes,
		ObjectStoreArtifactKey:                objectKey,
		ObjectStoreArtifactSHA256:             captured.ObjectManifestProof.PlaintextSHA256,
		ObjectStoreArtifactSizeBytes:          captured.ObjectManifestProof.PlaintextBytes,
		IntegrityManifestKey:                  integrityKey,
		IntegrityManifestSHA256:               captured.IntegrityProof.PlaintextSHA256,
		IntegrityManifestSizeBytes:            captured.IntegrityProof.PlaintextBytes,
		CreatedAt:                             manifest.CreatedAt,
		RetainedUntil:                         manifest.RetainedUntil,
		PostgresRestoreAnchorRetainedUntil:    manifest.RetainedUntil,
		ObjectStoreRestoreAnchorRetainedUntil: manifest.RetainedUntil,
	})
}

func (s *Store) createCapturedBackupSet(ctx context.Context, params createBackupSetParams) (BackupSet, error) {
	normalized, err := normalizeCreateBackupSetParams(params)
	if err != nil {
		return BackupSet{}, err
	}

	row, err := sqlc.New(s.pool).CreateBackupSet(ctx, sqlc.CreateBackupSetParams{
		BackupSetID:                           pgUUID(normalized.BackupSetID),
		ConsistencyPointAt:                    pgTimestamptz(normalized.ConsistencyPointAt),
		PostgresRestoreAnchor:                 normalized.PostgresRestoreAnchor,
		ObjectStoreRestoreAnchor:              normalized.ObjectStoreRestoreAnchor,
		PostgresArtifactKey:                   normalized.PostgresArtifactKey,
		PostgresArtifactSha256:                normalized.PostgresArtifactSHA256,
		PostgresArtifactSizeBytes:             normalized.PostgresArtifactSizeBytes,
		ObjectStoreArtifactKey:                normalized.ObjectStoreArtifactKey,
		ObjectStoreArtifactSha256:             normalized.ObjectStoreArtifactSHA256,
		ObjectStoreArtifactSizeBytes:          normalized.ObjectStoreArtifactSizeBytes,
		IntegrityManifestKey:                  normalized.IntegrityManifestKey,
		IntegrityManifestSha256:               normalized.IntegrityManifestSHA256,
		IntegrityManifestSizeBytes:            normalized.IntegrityManifestSizeBytes,
		CreatedAt:                             pgTimestamptz(normalized.CreatedAt),
		RetainedUntil:                         pgTimestamptz(normalized.RetainedUntil),
		PostgresRestoreAnchorRetainedUntil:    pgTimestamptz(normalized.PostgresRestoreAnchorRetainedUntil),
		ObjectStoreRestoreAnchorRetainedUntil: pgTimestamptz(normalized.ObjectStoreRestoreAnchorRetainedUntil),
	})
	if err != nil {
		return BackupSet{}, fmt.Errorf("create backup set: %w", err)
	}
	return backupSetFromSQL(row)
}

// ListRetainedBackupSetMetadata lists every published backup set. A set stays
// retained, and selectable, until prune disposes of it: retained_until is the
// earliest disposal time, not a selection rule (Core 01 REQ-01-573).
func (s *Store) ListRetainedBackupSetMetadata(ctx context.Context) ([]BackupSet, error) {
	rows, err := sqlc.New(s.pool).ListRetainedBackupSetMetadata(ctx)
	if err != nil {
		return nil, fmt.Errorf("list retained backup set metadata: %w", err)
	}
	backupSets := make([]BackupSet, 0, len(rows))
	for _, row := range rows {
		backupSet, err := backupSetFromSQL(row)
		if err != nil {
			return nil, err
		}
		backupSets = append(backupSets, backupSet)
	}
	return backupSets, nil
}

func (s *Store) RecordRestoreVerificationCompletion(ctx context.Context, params CreateRestoreVerificationRunParams) (BackupSet, error) {
	normalized, err := normalizeRestoreVerificationRunParams(params)
	if err != nil {
		return BackupSet{}, err
	}

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return BackupSet{}, fmt.Errorf("begin restore verification completion: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	queries := sqlc.New(tx)
	backupRow, err := queries.UpdateBackupSetVerificationState(ctx, sqlc.UpdateBackupSetVerificationStateParams{
		BackupSetID:                 pgUUID(normalized.BackupSetID),
		VerificationState:           string(normalized.VerificationState),
		LastVerifiedRestoreAt:       pgTimestamptz(normalized.CompletedAt),
		LastVerificationBasisSha256: pgOptionalText(normalized.VerificationBasisSHA256),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return BackupSet{}, ErrBackupSetNotFound
	}
	if err != nil {
		return BackupSet{}, fmt.Errorf("update backup verification state: %w", err)
	}
	if _, err := queries.CreateRestoreVerificationRun(ctx, sqlc.CreateRestoreVerificationRunParams{
		RestoreVerificationRunID: pgUUID(normalized.RestoreVerificationRunID),
		BackupSetID:              pgUUID(normalized.BackupSetID),
		StartedAt:                pgTimestamptz(normalized.StartedAt),
		CompletedAt:              pgTimestamptz(normalized.CompletedAt),
		VerificationState:        string(normalized.VerificationState),
		VerificationBasisSha256:  normalized.VerificationBasisSHA256,
		FailureReason:            pgOptionalText(normalized.FailureReason),
		FailureMessage:           pgOptionalText(normalized.FailureMessage),
	}); err != nil {
		return BackupSet{}, fmt.Errorf("create restore verification run: %w", err)
	}
	// Map the row before the commit, so no error can follow a committed
	// completion.
	backupSet, err := backupSetFromSQL(backupRow)
	if err != nil {
		return BackupSet{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return BackupSet{}, fmt.Errorf("commit restore verification completion: %w", err)
	}
	return backupSet, nil
}

// RecordedRestoreVerificationRuns returns, in ascending order, each ID among
// runIDs that a restore-verification run of the backup set records. Only such
// a run's stored artifact is verification evidence (Core 01 REQ-01-578).
func (s *Store) RecordedRestoreVerificationRuns(ctx context.Context, backupSetID uuid.UUID, runIDs []uuid.UUID) ([]uuid.UUID, error) {
	runs, err := s.RecordedRestoreVerificationStates(ctx, backupSetID, runIDs)
	if err != nil {
		return nil, err
	}
	recorded := make([]uuid.UUID, 0, len(runs))
	for _, run := range runs {
		recorded = append(recorded, run.RunID)
	}
	return recorded, nil
}

// RecordedRestoreVerificationRun is one restore-verification run row: the
// run and the state it recorded.
type RecordedRestoreVerificationRun struct {
	RunID uuid.UUID
	State VerificationState
}

// RecordedRestoreVerificationStates returns, in ascending run ID order, each
// run among runIDs that a restore-verification run of the backup set
// records, with the state it recorded.
func (s *Store) RecordedRestoreVerificationStates(ctx context.Context, backupSetID uuid.UUID, runIDs []uuid.UUID) ([]RecordedRestoreVerificationRun, error) {
	if s == nil || s.pool == nil {
		return nil, fmt.Errorf("list recorded restore verification runs: store is unavailable")
	}
	if len(runIDs) == 0 {
		return []RecordedRestoreVerificationRun{}, nil
	}
	rows, err := s.pool.Query(ctx, `SELECT run.restore_verification_run_id, run.verification_state
 FROM public.restore_verification_runs AS run
 WHERE run.backup_set_id = $1
   AND run.restore_verification_run_id = ANY($2::uuid[])
 ORDER BY run.restore_verification_run_id`, backupSetID, runIDs)
	if err != nil {
		return nil, fmt.Errorf("list recorded restore verification runs: %w", err)
	}
	defer rows.Close()
	recorded := []RecordedRestoreVerificationRun{}
	for rows.Next() {
		var run RecordedRestoreVerificationRun
		var state string
		if err := rows.Scan(&run.RunID, &state); err != nil {
			return nil, fmt.Errorf("list recorded restore verification runs: %w", err)
		}
		run.State = VerificationState(state)
		recorded = append(recorded, run)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list recorded restore verification runs: %w", err)
	}
	return recorded, nil
}

func normalizeCreateBackupSetParams(params createBackupSetParams) (createBackupSetParams, error) {
	if params.BackupSetID == uuid.Nil {
		return createBackupSetParams{}, fmt.Errorf("%w: backup_set_id is required", ErrInvalidBackupMetadata)
	}
	if params.ConsistencyPointAt.IsZero() {
		return createBackupSetParams{}, fmt.Errorf("%w: consistency_point_at is required", ErrInvalidBackupMetadata)
	}
	if params.CreatedAt.IsZero() {
		return createBackupSetParams{}, fmt.Errorf("%w: created_at is required", ErrInvalidBackupMetadata)
	}
	if params.RetainedUntil.IsZero() {
		return createBackupSetParams{}, fmt.Errorf("%w: retained_until is required", ErrInvalidBackupMetadata)
	}
	if params.PostgresRestoreAnchorRetainedUntil.IsZero() {
		return createBackupSetParams{}, fmt.Errorf("%w: postgres_restore_anchor_retained_until is required", ErrInvalidBackupMetadata)
	}
	if params.ObjectStoreRestoreAnchorRetainedUntil.IsZero() {
		return createBackupSetParams{}, fmt.Errorf("%w: object_store_restore_anchor_retained_until is required", ErrInvalidBackupMetadata)
	}
	if strings.TrimSpace(params.PostgresRestoreAnchor) == "" {
		return createBackupSetParams{}, fmt.Errorf("%w: postgres_restore_anchor is required", ErrInvalidBackupMetadata)
	}
	if strings.TrimSpace(params.ObjectStoreRestoreAnchor) == "" {
		return createBackupSetParams{}, fmt.Errorf("%w: object_store_restore_anchor is required", ErrInvalidBackupMetadata)
	}
	if strings.TrimSpace(params.PostgresArtifactKey) == "" {
		return createBackupSetParams{}, fmt.Errorf("%w: postgres_artifact_key is required", ErrInvalidBackupMetadata)
	}
	if strings.TrimSpace(params.ObjectStoreArtifactKey) == "" {
		return createBackupSetParams{}, fmt.Errorf("%w: object_store_artifact_key is required", ErrInvalidBackupMetadata)
	}
	if strings.TrimSpace(params.IntegrityManifestKey) == "" {
		return createBackupSetParams{}, fmt.Errorf("%w: integrity_manifest_key is required", ErrInvalidBackupMetadata)
	}
	if !validSHA256Hex(params.PostgresArtifactSHA256) {
		return createBackupSetParams{}, fmt.Errorf("%w: postgres_artifact_sha256 is required", ErrInvalidBackupMetadata)
	}
	if !validSHA256Hex(params.ObjectStoreArtifactSHA256) {
		return createBackupSetParams{}, fmt.Errorf("%w: object_store_artifact_sha256 is required", ErrInvalidBackupMetadata)
	}
	if !validSHA256Hex(params.IntegrityManifestSHA256) {
		return createBackupSetParams{}, fmt.Errorf("%w: integrity_manifest_sha256 is required", ErrInvalidBackupMetadata)
	}
	if params.PostgresArtifactSizeBytes <= 0 {
		return createBackupSetParams{}, fmt.Errorf("%w: postgres_artifact_size_bytes is required", ErrInvalidBackupMetadata)
	}
	if params.ObjectStoreArtifactSizeBytes <= 0 {
		return createBackupSetParams{}, fmt.Errorf("%w: object_store_artifact_size_bytes is required", ErrInvalidBackupMetadata)
	}
	if params.IntegrityManifestSizeBytes <= 0 {
		return createBackupSetParams{}, fmt.Errorf("%w: integrity_manifest_size_bytes is required", ErrInvalidBackupMetadata)
	}
	params.CreatedAt = params.CreatedAt.UTC()
	params.ConsistencyPointAt = params.ConsistencyPointAt.UTC()

	retentionFloor := params.CreatedAt.Add(MinimumRetentionDuration)
	params.RetainedUntil = params.RetainedUntil.UTC()
	if params.RetainedUntil.Before(retentionFloor) {
		return createBackupSetParams{}, fmt.Errorf("%w: retained_until before created_at plus 30 days", ErrRetentionFloor)
	}

	params.PostgresRestoreAnchorRetainedUntil = params.PostgresRestoreAnchorRetainedUntil.UTC()
	if params.PostgresRestoreAnchorRetainedUntil.Before(retentionFloor) {
		return createBackupSetParams{}, fmt.Errorf("%w: postgres_restore_anchor_retained_until before created_at plus 30 days", ErrRetentionFloor)
	}

	params.ObjectStoreRestoreAnchorRetainedUntil = params.ObjectStoreRestoreAnchorRetainedUntil.UTC()
	if params.ObjectStoreRestoreAnchorRetainedUntil.Before(retentionFloor) {
		return createBackupSetParams{}, fmt.Errorf("%w: object_store_restore_anchor_retained_until before created_at plus 30 days", ErrRetentionFloor)
	}

	return params, nil
}

func normalizeRestoreVerificationRunParams(params CreateRestoreVerificationRunParams) (CreateRestoreVerificationRunParams, error) {
	// The run ID is the attempt ID that names the run's stored artifact.
	if params.RestoreVerificationRunID == uuid.Nil {
		return CreateRestoreVerificationRunParams{}, fmt.Errorf("%w: restore_verification_run_id is required", ErrInvalidBackupMetadata)
	}
	if params.BackupSetID == uuid.Nil {
		return CreateRestoreVerificationRunParams{}, fmt.Errorf("%w: backup_set_id is required", ErrInvalidBackupMetadata)
	}
	if params.StartedAt.IsZero() {
		return CreateRestoreVerificationRunParams{}, fmt.Errorf("%w: started_at is required", ErrInvalidBackupMetadata)
	}
	if params.CompletedAt.IsZero() {
		return CreateRestoreVerificationRunParams{}, fmt.Errorf("%w: completed_at is required", ErrInvalidBackupMetadata)
	}
	params.StartedAt = params.StartedAt.UTC()
	params.CompletedAt = params.CompletedAt.UTC()
	if params.CompletedAt.Before(params.StartedAt) {
		return CreateRestoreVerificationRunParams{}, fmt.Errorf("%w: completed_at before started_at", ErrInvalidBackupMetadata)
	}
	if !validVerificationState(params.VerificationState) || params.VerificationState == VerificationUnverified {
		return CreateRestoreVerificationRunParams{}, ErrInvalidVerificationState
	}
	if !validSHA256Hex(params.VerificationBasisSHA256) {
		return CreateRestoreVerificationRunParams{}, errInvalidVerificationBasis
	}
	if params.VerificationState == VerificationFailed {
		if strings.TrimSpace(params.FailureReason) == "" || strings.TrimSpace(params.FailureMessage) == "" {
			return CreateRestoreVerificationRunParams{}, fmt.Errorf("%w: failed restore verification requires redacted failure details", ErrInvalidBackupMetadata)
		}
		params.FailureReason = strings.TrimSpace(params.FailureReason)
		params.FailureMessage = strings.TrimSpace(params.FailureMessage)
		return params, nil
	}
	if strings.TrimSpace(params.FailureReason) != "" || strings.TrimSpace(params.FailureMessage) != "" {
		return CreateRestoreVerificationRunParams{}, fmt.Errorf("%w: successful restore verification cannot include failure details", ErrInvalidBackupMetadata)
	}
	return params, nil
}

func validVerificationState(state VerificationState) bool {
	switch state {
	case VerificationUnverified, VerificationVerified, VerificationFailed:
		return true
	default:
		return false
	}
}

func validSHA256Hex(value string) bool {
	if len(value) != 64 {
		return false
	}
	for _, char := range value {
		if (char < '0' || char > '9') && (char < 'a' || char > 'f') {
			return false
		}
	}
	return true
}

func normalizeAsOf(asOf time.Time) time.Time {
	if asOf.IsZero() {
		return time.Now().UTC()
	}
	return asOf.UTC()
}

func backupSetFromSQL(row sqlc.BackupSet) (BackupSet, error) {
	backupSetID, err := uuidFromPG(row.BackupSetID)
	if err != nil {
		return BackupSet{}, fmt.Errorf("backup_set_id: %w", err)
	}
	consistencyPointAt, err := timeFromPG(row.ConsistencyPointAt)
	if err != nil {
		return BackupSet{}, fmt.Errorf("consistency_point_at: %w", err)
	}
	createdAt, err := timeFromPG(row.CreatedAt)
	if err != nil {
		return BackupSet{}, fmt.Errorf("created_at: %w", err)
	}
	retainedUntil, err := timeFromPG(row.RetainedUntil)
	if err != nil {
		return BackupSet{}, fmt.Errorf("retained_until: %w", err)
	}
	postgresAnchorRetainedUntil, err := timeFromPG(row.PostgresRestoreAnchorRetainedUntil)
	if err != nil {
		return BackupSet{}, fmt.Errorf("postgres_restore_anchor_retained_until: %w", err)
	}
	objectStoreAnchorRetainedUntil, err := timeFromPG(row.ObjectStoreRestoreAnchorRetainedUntil)
	if err != nil {
		return BackupSet{}, fmt.Errorf("object_store_restore_anchor_retained_until: %w", err)
	}
	state := VerificationState(row.VerificationState)
	if !validVerificationState(state) {
		return BackupSet{}, fmt.Errorf("%w: %s", ErrInvalidVerificationState, row.VerificationState)
	}
	return BackupSet{
		BackupSetID:                           backupSetID,
		ConsistencyPointAt:                    consistencyPointAt,
		PostgresRestoreAnchor:                 row.PostgresRestoreAnchor,
		ObjectStoreRestoreAnchor:              row.ObjectStoreRestoreAnchor,
		PostgresArtifactKey:                   row.PostgresArtifactKey,
		PostgresArtifactSHA256:                row.PostgresArtifactSha256,
		PostgresArtifactSizeBytes:             row.PostgresArtifactSizeBytes,
		ObjectStoreArtifactKey:                row.ObjectStoreArtifactKey,
		ObjectStoreArtifactSHA256:             row.ObjectStoreArtifactSha256,
		ObjectStoreArtifactSizeBytes:          row.ObjectStoreArtifactSizeBytes,
		IntegrityManifestKey:                  row.IntegrityManifestKey,
		IntegrityManifestSHA256:               row.IntegrityManifestSha256,
		IntegrityManifestSizeBytes:            row.IntegrityManifestSizeBytes,
		CreatedAt:                             createdAt,
		RetainedUntil:                         retainedUntil,
		PostgresRestoreAnchorRetainedUntil:    postgresAnchorRetainedUntil,
		ObjectStoreRestoreAnchorRetainedUntil: objectStoreAnchorRetainedUntil,
		VerificationState:                     state,
		LastVerifiedRestoreAt:                 optionalTimeFromPG(row.LastVerifiedRestoreAt),
		LastVerificationBasisSHA256:           optionalTextFromPG(row.LastVerificationBasisSha256),
	}, nil
}

func pgUUID(value uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: [16]byte(value), Valid: true}
}

func uuidFromPG(value pgtype.UUID) (uuid.UUID, error) {
	if !value.Valid {
		return uuid.UUID{}, errors.New("missing uuid")
	}
	return uuid.FromBytes(value.Bytes[:])
}

func pgTimestamptz(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: value.UTC(), Valid: true}
}

func pgOptionalText(value string) pgtype.Text {
	value = strings.TrimSpace(value)
	if value == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: value, Valid: true}
}

func timeFromPG(value pgtype.Timestamptz) (time.Time, error) {
	if !value.Valid {
		return time.Time{}, errors.New("missing timestamp")
	}
	return value.Time.UTC(), nil
}

func optionalTimeFromPG(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	parsed := value.Time.UTC()
	return &parsed
}

func optionalTextFromPG(value pgtype.Text) string {
	if !value.Valid {
		return ""
	}
	return value.String
}
