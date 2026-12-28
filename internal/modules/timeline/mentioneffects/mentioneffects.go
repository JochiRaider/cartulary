package mentioneffects

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/timeline/rowpresenter"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/sourcelocking"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/sourcerepository"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/versionid"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/workbookprojection"
)

var ErrSourceRecordNotFound = errors.New("timeline mention effects: source record not found")

type RecordPort interface {
	sourcelocking.EnvelopeReader
	LoadEnvelopeTx(context.Context, pgx.Tx, uuid.UUID, bool) (sourcerepository.Envelope, error)
	AdvanceVersionTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, time.Time) (int64, error)
}

// CollectionPort is the Timeline projection source's collection-fact reader.
type CollectionPort interface {
	workbookprojection.CollectionFactReader
}

type Provider struct {
	records     RecordPort
	collections CollectionPort
	projections workbookprojection.Writer
	source      *sourcelocking.Repository
}

func NewProvider(records RecordPort, collections CollectionPort, projections workbookprojection.Writer) *Provider {
	return &Provider{
		records:     records,
		collections: collections,
		projections: projections,
		source:      sourcelocking.New(records),
	}
}

type ActionState struct {
	SourceRecordID  uuid.UUID
	RowVersion      int64
	BeforeVersionID string
	BeforeRow       map[string]any
}

type ActionCommand struct {
	IncidentID  uuid.UUID
	ActorUserID uuid.UUID
	EffectiveAt time.Time
}

type ActionResult struct {
	SourceRecordID  uuid.UUID
	RowVersion      int64
	BeforeVersionID string
	AfterVersionID  string
	BeforeRow       map[string]any
	AfterRow        map[string]any
}

func (p *Provider) PrepareMentionActionTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (ActionState, error) {
	record, row, err := p.loadRecordAndRowTx(ctx, tx, recordID)
	if err != nil {
		return ActionState{}, err
	}
	return ActionState{
		SourceRecordID:  record.RecordID,
		RowVersion:      record.RowVersion,
		BeforeVersionID: versionid.Format(record.RecordID, record.RowVersion),
		BeforeRow:       row,
	}, nil
}

func (p *Provider) ApplyMentionActionEffectsTx(ctx context.Context, tx pgx.Tx, state ActionState, command ActionCommand) (ActionResult, error) {
	if p == nil || p.records == nil || p.collections == nil || p.projections == nil || p.source == nil {
		return ActionResult{}, errors.New("timeline mention effect dependencies are required")
	}
	rowVersion, err := p.records.AdvanceVersionTx(ctx, tx, state.SourceRecordID, command.ActorUserID, command.EffectiveAt)
	if err != nil {
		return ActionResult{}, err
	}
	if _, err := tx.Exec(ctx, `
UPDATE timeline_events
   SET row_version = $2,
       edited_at = $3,
       updated_by_user_id = $4
 WHERE record_id = $1
`, state.SourceRecordID, rowVersion, command.EffectiveAt.UTC(), command.ActorUserID); err != nil {
		return ActionResult{}, fmt.Errorf("persist mention source record: %w", err)
	}
	record, afterRow, err := p.loadRecordAndRowTx(ctx, tx, state.SourceRecordID)
	if err != nil {
		return ActionResult{}, err
	}
	derived := workbookprojection.Derive(record, nil)
	facts, err := p.collections.LoadTimelineCollectionFactsTx(ctx, tx, derived.IncidentID, derived.RecordID)
	if err != nil {
		return ActionResult{}, err
	}
	workbookprojection.ApplyCollectionFacts(&derived, facts)
	if err := p.projections.ApplyTimelineMutationTx(ctx, tx, workbookprojection.ProjectionMutation{
		Kind:     workbookprojection.ProjectionMutationUpsert,
		RecordID: state.SourceRecordID,
		Input:    derived.ProjectionInput(),
	}); err != nil {
		return ActionResult{}, err
	}
	return ActionResult{
		SourceRecordID:  state.SourceRecordID,
		RowVersion:      rowVersion,
		BeforeVersionID: state.BeforeVersionID,
		AfterVersionID:  versionid.Format(state.SourceRecordID, rowVersion),
		BeforeRow:       state.BeforeRow,
		AfterRow:        afterRow,
	}, nil
}

func (p *Provider) loadRecordAndRowTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (sourcerepository.Snapshot, map[string]any, error) {
	if p == nil || p.source == nil || p.collections == nil {
		return sourcerepository.Snapshot{}, nil, errors.New("timeline mention effect dependencies are required")
	}
	record, err := p.source.LoadTx(ctx, tx, recordID)
	if errors.Is(err, sourcerepository.ErrNotFound) {
		return sourcerepository.Snapshot{}, nil, ErrSourceRecordNotFound
	}
	if err != nil {
		return sourcerepository.Snapshot{}, nil, err
	}
	derived := workbookprojection.Derive(record, nil)
	facts, err := p.collections.LoadTimelineCollectionFactsTx(ctx, tx, derived.IncidentID, derived.RecordID)
	if err != nil {
		return sourcerepository.Snapshot{}, nil, err
	}
	workbookprojection.ApplyCollectionFacts(&derived, facts)
	return record, rowpresenter.BuildRow(derived.PresenterRecord()), nil
}
