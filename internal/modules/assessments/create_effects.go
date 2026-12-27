package assessments

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// CreateChangeSet describes the change set an interactive create opens.
type CreateChangeSet struct {
	IncidentID  uuid.UUID
	ActorUserID uuid.UUID
	RouteKey    string
	ClientTxnID string
	RequestID   string
	CreatedAt   time.Time
}

// CreateChangeSetOpener opens the change set of an interactive create. An
// imported assessment joins the change set its import opened.
type CreateChangeSetOpener interface {
	OpenAssessmentCreateChangeSetTx(context.Context, pgx.Tx, CreateChangeSet) (uuid.UUID, error)
}

// CreateHistory holds the Revisions facts of one created assessment: its place
// in the change set, the version it reached, the row it serves and the support
// links written with it. Link mutations follow the record mutation in order.
type CreateHistory struct {
	ChangeSetID   uuid.UUID
	SequenceNo    int
	RecordID      uuid.UUID
	RowVersion    int64
	ServedRow     map[string]any
	LinkMutations []SupportLinkMutation
}

// CreateHistoryAppender records the Revisions facts of a created assessment in
// the caller's transaction.
type CreateHistoryAppender interface {
	AppendAssessmentCreateHistoryTx(context.Context, pgx.Tx, CreateHistory) error
}

// CreatePublication is the public effect of one created assessment: who
// created which version in which change set, where it falls among that change
// set's effects, the public fields that changed and the row that serves them.
type CreatePublication struct {
	IncidentID       uuid.UUID
	RecordID         uuid.UUID
	ChangeSetID      uuid.UUID
	ActorUserID      uuid.UUID
	RowVersion       int64
	ClientTxnID      string
	MutationOrdinal  int
	CreatedAt        time.Time
	ChangedFieldKeys []string
	ServedRow        map[string]any
}

// CreatePublisher publishes the public effect of a created assessment in the
// caller's transaction.
type CreatePublisher interface {
	PublishAssessmentCreatedTx(context.Context, pgx.Tx, CreatePublication) error
}

// createdAssessment is one assessment whose source row, envelope, support
// links and served row are written and whose effects are not yet recorded.
type createdAssessment struct {
	IncidentID    uuid.UUID
	ActorUserID   uuid.UUID
	ClientTxnID   string
	ChangeSetID   uuid.UUID
	SequenceNo    int
	RecordID      uuid.UUID
	RowVersion    int64
	ServedRow     map[string]any
	LinkMutations []SupportLinkMutation
	CreatedAt     time.Time
}

// assessmentCreateEffects records what every assessment create records,
// whichever path created it.
type assessmentCreateEffects struct {
	history   CreateHistoryAppender
	publisher CreatePublisher
}

// recordTx appends the history of a created assessment and then publishes it.
// A create changes every public field the row serves, and its event takes the
// order of its record mutation within the change set.
func (effects assessmentCreateEffects) recordTx(ctx context.Context, tx pgx.Tx, created createdAssessment) error {
	if created.SequenceNo < 1 {
		return errors.New("record assessment create: mutation sequence must be positive")
	}
	if err := effects.history.AppendAssessmentCreateHistoryTx(ctx, tx, CreateHistory{
		ChangeSetID:   created.ChangeSetID,
		SequenceNo:    created.SequenceNo,
		RecordID:      created.RecordID,
		RowVersion:    created.RowVersion,
		ServedRow:     created.ServedRow,
		LinkMutations: created.LinkMutations,
	}); err != nil {
		return fmt.Errorf("append assessment create history: %w", err)
	}
	if err := effects.publisher.PublishAssessmentCreatedTx(ctx, tx, CreatePublication{
		IncidentID:       created.IncidentID,
		RecordID:         created.RecordID,
		ChangeSetID:      created.ChangeSetID,
		ActorUserID:      created.ActorUserID,
		RowVersion:       created.RowVersion,
		ClientTxnID:      created.ClientTxnID,
		MutationOrdinal:  created.SequenceNo - 1,
		CreatedAt:        created.CreatedAt.UTC(),
		ChangedFieldKeys: servedFieldKeys(created.ServedRow),
		ServedRow:        created.ServedRow,
	}); err != nil {
		return fmt.Errorf("publish assessment create: %w", err)
	}
	return nil
}

// servedFieldKeys lists, sorted, every public field the served row carries.
func servedFieldKeys(row map[string]any) []string {
	cells, _ := row["cells"].(map[string]any)
	keys := make([]string, 0, len(cells))
	for key := range cells {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
