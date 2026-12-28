package assessments

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	assessmentpolicy "github.com/JochiRaider/cartulary/internal/modules/assessments/internal/policy"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type CreateOutcome string

const (
	CreateOutcomeCommitted CreateOutcome = "committed"
	CreateOutcomeReplayed  CreateOutcome = "replayed"
)

var ErrClientTxnConflict = errors.New("assessments: client transaction conflict")

type CreateInput struct {
	ClientTxnID     string
	SubjectRef      uuid.UUID
	SubjectType     string
	AssessmentState string
	ConfidenceScore *int
	Rationale       string
	Assessor        *uuid.UUID
	AssessedAt      *time.Time
	SupportRefs     []uuid.UUID
}

type CreateIdempotencyKey struct {
	RouteKey    string
	ActorUserID uuid.UUID
	ScopeKey    string
	ClientTxnID string
}

type CreateCommand struct {
	ActorUserID uuid.UUID
	IncidentID  uuid.UUID
	Input       CreateInput
	RequestID   string
	Now         time.Time
}

type CreateResult struct {
	Outcome      CreateOutcome
	CanonicalRow map[string]any
	RecordID     uuid.UUID
	ChangeSetID  uuid.UUID
	RowVersion   int64
}

type CreateIdempotencyRecord struct {
	RequestHash []byte
	// DefaultAssessedAt is the create-time default assessment time. A receipt
	// retains it independently of an explicitly supplied assessment time and
	// of the returned row, and a replay compares against it (Core 01
	// REQ-01-061).
	DefaultAssessedAt time.Time
	Result            CreateResult
}

type RecordEnvelopeCreate struct {
	IncidentID uuid.UUID
	ActorID    uuid.UUID
	Now        time.Time
}

type SupportLinkMutation struct {
	RecordLinkID uuid.UUID
	Operation    string
	BeforeValue  map[string]any
	AfterValue   map[string]any
}

type CreateIdempotencyPort interface {
	// AdmitCreateTx serializes the scoped identity before reading its receipt.
	AdmitCreateTx(context.Context, pgx.Tx, CreateIdempotencyKey) (CreateIdempotencyRecord, bool, error)
	StoreCreateTx(context.Context, pgx.Tx, CreateIdempotencyKey, CreateIdempotencyRecord) error
}

type CreateReferences struct {
	SubjectRef  uuid.UUID
	SubjectType string
	SupportRefs []uuid.UUID
}

// ReferenceAdmissionResult describes only facts protected through the caller's
// transaction. An admission error must not return usable partial facts.
type ReferenceAdmissionResult struct {
	SubjectValid bool
	SupportValid bool
}

type ReferenceAdmission interface {
	AdmitAssessmentReferencesTx(context.Context, pgx.Tx, uuid.UUID, CreateReferences) (ReferenceAdmissionResult, error)
}

type AssessorValidator interface {
	ValidateAssessmentAssessorTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID) (bool, error)
}

type RecordEnvelopeCreator interface {
	CreateAssessmentEnvelopeTx(context.Context, pgx.Tx, RecordEnvelopeCreate) (uuid.UUID, error)
}

type InitialSupportLinkApplier interface {
	ApplyInitialAssessmentSupportLinksTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, uuid.UUID, []uuid.UUID, time.Time) ([]SupportLinkMutation, error)
}

type AssessmentProjectionPort interface {
	RefreshAndLoadAssessmentRowTx(context.Context, pgx.Tx, uuid.UUID) (map[string]any, error)
}

// IncidentLifecyclePort re-reads the addressed incident's lifecycle inside the
// create transaction (REQ-01-590, REQ-01-591). A closed incident is reported
// as the port's typed denial, which the route adapter maps to incident_closed.
type IncidentLifecyclePort interface {
	RequireOpenTx(context.Context, pgx.Tx, uuid.UUID) error
}

// FacadeDependencies are the participants of an interactive create: the ones
// every create has, and the four only this path has.
type FacadeDependencies struct {
	CreateDependencies
	Idempotency  CreateIdempotencyPort
	Incidents    IncidentLifecyclePort
	SupportLinks InitialSupportLinkApplier
	ChangeSets   CreateChangeSetOpener
}

type Facade struct {
	pool         dbport.DB
	idempotency  CreateIdempotencyPort
	incidents    IncidentLifecyclePort
	supportLinks InitialSupportLinkApplier
	changeSets   CreateChangeSetOpener
	creator      assessmentCreateService
}

func NewFacade(pool dbport.DB, dependencies FacadeDependencies) (*Facade, error) {
	var absent string
	switch {
	case isNilDependency(pool):
		absent = "database"
	case isNilDependency(dependencies.Idempotency):
		absent = "idempotency port"
	case isNilDependency(dependencies.Incidents):
		absent = "incident lifecycle port"
	case isNilDependency(dependencies.SupportLinks):
		absent = "support-link applier"
	case isNilDependency(dependencies.ChangeSets):
		absent = "change-set opener"
	default:
		absent = dependencies.CreateDependencies.missing()
	}
	if absent != "" {
		return nil, fmt.Errorf("construct assessment facade: %s is required", absent)
	}
	return &Facade{
		pool:         pool,
		idempotency:  dependencies.Idempotency,
		incidents:    dependencies.Incidents,
		supportLinks: dependencies.SupportLinks,
		changeSets:   dependencies.ChangeSets,
		creator:      newAssessmentCreateService(dependencies.CreateDependencies),
	}, nil
}

func (f *Facade) Create(ctx context.Context, command CreateCommand) (CreateResult, error) {
	if f == nil {
		return CreateResult{}, errors.New("create assessment: facade is required")
	}
	if err := validateFacadeCreateCommand(command); err != nil {
		return CreateResult{}, err
	}
	if err := validateCreateInputShape(command.Input); err != nil {
		return CreateResult{}, err
	}
	tx, err := revisions.BeginTx(ctx, f.pool, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return CreateResult{}, fmt.Errorf("begin assessment create transaction: %w", err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = tx.Rollback(cleanup)
	}()

	key := createIdempotencyKey(command)
	existing, found, err := f.idempotency.AdmitCreateTx(ctx, tx, key)
	if err != nil {
		return CreateResult{}, fmt.Errorf("query assessment create idempotency: %w", err)
	}
	if found {
		// A receipt without its default context cannot be compared and fails
		// closed (REQ-01-061).
		if existing.DefaultAssessedAt.IsZero() {
			return CreateResult{}, errors.New("assessment create idempotency: receipt has no default assessment time")
		}
		if !bytes.Equal(existing.RequestHash, createRequestHash(command.Input, command.ActorUserID, existing.DefaultAssessedAt)) {
			return CreateResult{}, ErrClientTxnConflict
		}
		result := existing.Result
		result.Outcome = CreateOutcomeReplayed
		return result, nil
	}
	// A committed replay above returns its original result after closure; a
	// fresh create re-reads the incident lifecycle in this transaction before
	// any reference admission or write (REQ-01-590, REQ-01-591).
	if err := f.incidents.RequireOpenTx(ctx, tx, command.IncidentID); err != nil {
		return CreateResult{}, err
	}

	input := command.Input
	now := command.Now.UTC().Truncate(time.Microsecond)
	create := newCreateContext(command.IncidentID, command.ActorUserID, input, now)
	recordID, err := f.creator.writeSourceTx(ctx, tx, create)
	if err != nil {
		return CreateResult{}, err
	}
	linkMutations, err := f.supportLinks.ApplyInitialAssessmentSupportLinksTx(
		ctx,
		tx,
		command.IncidentID,
		recordID,
		command.ActorUserID,
		create.SupportRefs,
		now,
	)
	if err != nil {
		return CreateResult{}, fmt.Errorf("apply assessment support links: %w", err)
	}
	row, rowVersion, err := f.creator.servedRowTx(ctx, tx, recordID)
	if err != nil {
		return CreateResult{}, err
	}
	changeSetID, err := f.changeSets.OpenAssessmentCreateChangeSetTx(ctx, tx, CreateChangeSet{
		IncidentID:  command.IncidentID,
		ActorUserID: command.ActorUserID,
		RouteKey:    key.RouteKey,
		ClientTxnID: input.ClientTxnID,
		RequestID:   command.RequestID,
		CreatedAt:   now,
	})
	if err != nil {
		return CreateResult{}, fmt.Errorf("open assessment create change set: %w", err)
	}
	// The record mutation is the first of the change set this create opened.
	if err := f.creator.effects.recordTx(ctx, tx, createdAssessment{
		IncidentID:    command.IncidentID,
		ActorUserID:   command.ActorUserID,
		ClientTxnID:   input.ClientTxnID,
		ChangeSetID:   changeSetID,
		SequenceNo:    1,
		RecordID:      recordID,
		RowVersion:    rowVersion,
		ServedRow:     row,
		LinkMutations: linkMutations,
		CreatedAt:     now,
	}); err != nil {
		return CreateResult{}, err
	}

	result := CreateResult{
		Outcome:      CreateOutcomeCommitted,
		CanonicalRow: row,
		RecordID:     recordID,
		ChangeSetID:  changeSetID,
		RowVersion:   rowVersion,
	}
	receipt := CreateIdempotencyRecord{
		RequestHash:       createRequestHash(input, command.ActorUserID, now),
		DefaultAssessedAt: now,
		Result:            result,
	}
	if err := f.idempotency.StoreCreateTx(ctx, tx, key, receipt); err != nil {
		if errors.Is(err, ErrClientTxnConflict) {
			return CreateResult{}, ErrClientTxnConflict
		}
		return CreateResult{}, fmt.Errorf("store assessment create idempotency: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return CreateResult{}, fmt.Errorf("commit assessment create transaction: %w", err)
	}
	return result, nil
}

func validateFacadeCreateCommand(command CreateCommand) error {
	switch {
	case command.ActorUserID == uuid.Nil:
		return errors.New("create assessment: actor user id is required")
	case command.IncidentID == uuid.Nil:
		return errors.New("create assessment: incident id is required")
	default:
		return nil
	}
}

func validateCreateInputShape(input CreateInput) error {
	switch {
	case strings.TrimSpace(input.ClientTxnID) == "":
		return &CreateValidationError{Field: "client_txn_id", ReasonCode: mutationreason.MissingRequiredField}
	case input.SubjectRef == uuid.Nil:
		return &CreateValidationError{Field: "assessment.subject_ref", ReasonCode: mutationreason.MissingRequiredField}
	case !assessmentpolicy.ValidSubjectType(input.SubjectType):
		return &CreateValidationError{Field: "assessment.subject_type", ReasonCode: mutationreason.InvalidValue}
	case !assessmentpolicy.ValidState(input.AssessmentState):
		return &CreateValidationError{Field: "assessment.assessment_state", ReasonCode: mutationreason.InvalidValue}
	case input.Rationale == "":
		return &CreateValidationError{Field: "assessment.rationale", ReasonCode: mutationreason.MissingRequiredField}
	// The owner holds the stored form on every create path; a transport's own
	// normalization is not relied on.
	case !assessmentpolicy.CanonicalRationale(input.Rationale):
		return &CreateValidationError{Field: "assessment.rationale", ReasonCode: mutationreason.InvalidValue}
	case !validConfidenceScore(input.ConfidenceScore):
		return &CreateValidationError{Field: "assessment.confidence_score", ReasonCode: mutationreason.InvalidValue}
	case len(input.SupportRefs) > assessmentpolicy.MaxInitialSupportReferences:
		return &CreateValidationError{Field: "assessment.support_refs", ReasonCode: mutationreason.InvalidValue}
	default:
		return nil
	}
}

func validConfidenceScore(value *int) bool {
	_, valid := assessmentpolicy.ConfidenceBand(value)
	return valid
}

func uniqueUUIDs(values []uuid.UUID) []uuid.UUID {
	seen := make(map[uuid.UUID]struct{}, len(values))
	unique := make([]uuid.UUID, 0, len(values))
	for _, value := range values {
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		unique = append(unique, value)
	}
	return unique
}
