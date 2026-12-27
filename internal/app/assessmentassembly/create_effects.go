package assessmentassembly

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/assessments"
	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	collabprotocol "github.com/JochiRaider/cartulary/internal/modules/collaboration/protocol"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
)

// RevisionHistory adapts Revisions to the two history ports of assessment
// creation. Every create path of the application shares it.
type RevisionHistory struct {
	appender       *revisions.Appender
	conflictFields conflicts.FieldResolver
}

func NewRevisionHistory(appender *revisions.Appender, conflictFields conflicts.FieldResolver) (*RevisionHistory, error) {
	if isNilDependency(appender) {
		return nil, errors.New("compose assessment revision history: revision appender is required")
	}
	if isNilDependency(conflictFields) {
		return nil, errors.New("compose assessment revision history: conflict fields are required")
	}
	return &RevisionHistory{appender: appender, conflictFields: conflictFields}, nil
}

func (h *RevisionHistory) OpenAssessmentCreateChangeSetTx(ctx context.Context, tx pgx.Tx, open assessments.CreateChangeSet) (uuid.UUID, error) {
	clientTxnID := open.ClientTxnID
	requestID := open.RequestID
	return h.appender.AppendChangeSetTx(ctx, tx, revisions.AppendChangeSetParams{
		IncidentID:  open.IncidentID,
		ActorUserID: open.ActorUserID,
		Source:      open.RouteKey,
		ClientTxnID: &clientTxnID,
		RequestID:   &requestID,
		CreatedAt:   open.CreatedAt,
	})
}

func (h *RevisionHistory) AppendAssessmentCreateHistoryTx(ctx context.Context, tx pgx.Tx, history assessments.CreateHistory) error {
	afterSnapshot, err := h.appender.CaptureRecordSnapshotTx(ctx, tx, history.RecordID)
	if err != nil {
		return err
	}
	afterVersion := fmt.Sprintf("assessment:%s:%d", history.RecordID, history.RowVersion)
	if err := h.appender.AppendRecordMutationTx(ctx, tx, revisions.AppendRecordMutationParams{
		ChangeSetID:    history.ChangeSetID,
		SequenceNo:     history.SequenceNo,
		TargetKind:     "assessment",
		RecordID:       history.RecordID,
		OperationKind:  "create",
		AfterVersionID: &afterVersion,
		AfterSnapshot:  &afterSnapshot,
	}); err != nil {
		return err
	}
	for index, mutation := range history.LinkMutations {
		if err := h.appender.AppendNonRowMutationTx(ctx, tx, revisions.AppendNonRowMutationParams{
			ChangeSetID:   history.ChangeSetID,
			SequenceNo:    history.SequenceNo + 1 + index,
			TargetKind:    "record_link",
			TargetID:      mutation.RecordLinkID.String(),
			OperationKind: mutation.Operation,
			BeforeValue:   mutation.BeforeValue,
			AfterValue:    mutation.AfterValue,
		}); err != nil {
			return err
		}
	}
	fields, err := h.conflictFields.ResolveViewSchema(assessments.AssessmentsViewSchemaID)
	if err != nil {
		return fmt.Errorf("resolve assessment conflict fields: %w", err)
	}
	return h.appender.AppendLiveRevisionTx(ctx, tx, revisions.LiveRevisionInput{
		ChangeSetID:   history.ChangeSetID,
		RecordID:      history.RecordID,
		RowVersion:    history.RowVersion,
		AfterSnapshot: &afterSnapshot,
		ConflictFacts: revisions.WritableValueFacts(fields, nil, history.ServedRow),
	})
}

type createPublisher struct {
	publications collaboration.RecordChangedAppender
}

// NewCreatePublisher adapts Collaboration to the publication port of
// assessment creation. Every create path of the application shares it.
func NewCreatePublisher(publications collaboration.RecordChangedAppender) (assessments.CreatePublisher, error) {
	if isNilDependency(publications) {
		return nil, errors.New("compose assessment create publisher: collaboration publication appender is required")
	}
	return createPublisher{publications: publications}, nil
}

func (p createPublisher) PublishAssessmentCreatedTx(ctx context.Context, tx pgx.Tx, publication assessments.CreatePublication) error {
	patch := collabprotocol.BuildViewRowPatch(publication.ServedRow, publication.ChangedFieldKeys)
	changeKind := "invalidate"
	if patch != nil {
		changeKind = "patch"
	}
	return p.publications.AppendRecordChangedTx(ctx, tx, collaboration.RecordChangeIntentInput{
		IncidentID:      publication.IncidentID,
		RecordID:        publication.RecordID,
		ChangeSetID:     publication.ChangeSetID,
		ActorUserID:     publication.ActorUserID,
		RowVersion:      publication.RowVersion,
		ClientTxnID:     publication.ClientTxnID,
		MutationOrdinal: publication.MutationOrdinal,
		CreatedAt:       publication.CreatedAt,
		PublicFieldKeys: publication.ChangedFieldKeys,
		AffectedViews: []collaboration.AffectedViewChange{{
			ViewSchemaID: assessments.AssessmentsViewSchemaID,
			RecordID:     publication.RecordID,
			RowVersion:   publication.RowVersion,
			ChangeKind:   changeKind,
			PatchCells:   patch,
		}},
	})
}
