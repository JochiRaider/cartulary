package links

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/internal/rowstore"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// RecordReferenceDirection names which endpoint of a link the addressed record
// is (Core 01 REQ-01-712).
type RecordReferenceDirection string

const (
	// RecordReferenceIncoming: the addressed record is the link destination,
	// with any field key.
	RecordReferenceIncoming RecordReferenceDirection = "incoming"
	// RecordReferenceOutgoing: the addressed record is the link source and the
	// link holds no field key.
	RecordReferenceOutgoing RecordReferenceDirection = "outgoing"
)

// recordReferenceLinkTypes is the closed membership of the record-reference
// read. A link type added to the vocabulary later is not listed until this
// membership is amended.
var recordReferenceLinkTypes = []vocabulary.LinkType{
	vocabulary.LinkTypeReferencesRecord,
	vocabulary.LinkTypeSupportedBy,
	vocabulary.LinkTypeReferencesArtifact,
	vocabulary.LinkTypeAttachedEvidence,
	vocabulary.LinkTypeDerivedFrom,
	vocabulary.LinkTypeSupersedes,
}

// RecordReferenceFact is one active link of the addressed record that the
// membership admits, seen from the addressed record.
type RecordReferenceFact struct {
	ID            uuid.UUID
	Direction     RecordReferenceDirection
	LinkType      vocabulary.LinkType
	FieldKey      *string
	CounterpartID uuid.UUID
	CreatedAt     time.Time
}

// ErrRecordReferenceSubjectNotFound conceals an addressed record that is
// absent, soft-deleted, merged away, in another incident, or in an incident
// the caller cannot read. The cases are indistinguishable.
var ErrRecordReferenceSubjectNotFound = errors.New("links: record reference subject not found")

// RecordReferenceAccess re-derives read authorization inside the read's
// transaction: current membership of the incident in any role, in any
// lifecycle state.
type RecordReferenceAccess interface {
	CanReadIncidentTx(ctx context.Context, tx pgx.Tx, incidentID, actorUserID uuid.UUID) (bool, error)
}

// RecordReferencePresentations lets the owner of the addressed record withhold
// the links its own route already presents, such as the null-field bindings
// a Note's association read presents (Core 01 REQ-01-675).
type RecordReferencePresentations interface {
	// PresentationForTx returns nil when no owner route presents links of the
	// subject.
	PresentationForTx(ctx context.Context, tx pgx.Tx, subject recordenvelope.Envelope) (RecordReferencePresentation, error)
}

// RecordReferencePresentation decides for one subject whether an owner route
// presents a link to a live counterpart in the subject's incident.
type RecordReferencePresentation interface {
	PresentsTx(ctx context.Context, tx pgx.Tx, fact RecordReferenceFact, counterpart recordenvelope.Envelope) (bool, error)
}

// RecordReferenceCounterpart is the safe description of a listed counterpart:
// its REQ-01-333a display text and its REQ-01-615a base surface, empty when the
// record type has none.
type RecordReferenceCounterpart struct {
	DisplayText  string
	ViewSchemaID string
}

// RecordReferenceCounterparts describes live counterparts in one incident. The
// composing application supplies labels and surfaces.
type RecordReferenceCounterparts interface {
	DescribeTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordIDs []uuid.UUID) (map[uuid.UUID]RecordReferenceCounterpart, error)
}

type recordReferenceEnvelopes interface {
	LoadEnvelopeTx(context.Context, pgx.Tx, uuid.UUID) (recordenvelope.Envelope, error)
	LoadEnvelopesTx(context.Context, pgx.Tx, []uuid.UUID) (map[uuid.UUID]recordenvelope.Envelope, error)
}

// RecordReferenceRead requests one page. At least one direction is set.
type RecordReferenceRead struct {
	ActorUserID uuid.UUID
	IncidentID  uuid.UUID
	RecordID    uuid.UUID
	Incoming    bool
	Outgoing    bool
	Limit       int
	BeforeTime  *time.Time
	BeforeID    uuid.UUID
}

// RecordReferenceItem is one listed reference.
type RecordReferenceItem struct {
	ItemRef      string
	Direction    RecordReferenceDirection
	LinkType     vocabulary.LinkType
	FieldKey     *string
	RecordID     uuid.UUID
	ViewSchemaID string
	DisplayText  string
}

// RecordReferencePage is one page and the keyset position of its last item.
type RecordReferencePage struct {
	Items    []RecordReferenceItem
	HasMore  bool
	LastTime time.Time
	LastID   uuid.UUID
}

// RecordReferences is the Links-owned record-reference read of Core 01
// REQ-01-712: the active links that cite a record, and the null-field links it
// holds, as a derivation of current links (Core 02 REQ-02-273).
type RecordReferences struct {
	pool          dbport.DB
	envelopes     recordReferenceEnvelopes
	access        RecordReferenceAccess
	merged        MergedEntityFacts
	presentations RecordReferencePresentations
	counterparts  RecordReferenceCounterparts
}

// RecordReferenceDependencies are the peer capabilities the read consults.
type RecordReferenceDependencies struct {
	Access        RecordReferenceAccess
	Merged        MergedEntityFacts
	Presentations RecordReferencePresentations
	Counterparts  RecordReferenceCounterparts
}

// NewRecordReferences composes the record-reference read. It returns an error
// when a dependency is missing.
func NewRecordReferences(pool dbport.DB, deps RecordReferenceDependencies) (*RecordReferences, error) {
	if pool == nil || deps.Access == nil || deps.Merged == nil || deps.Presentations == nil || deps.Counterparts == nil {
		return nil, errors.New("links: record reference dependencies are required")
	}
	return &RecordReferences{
		pool:          pool,
		envelopes:     recordenvelope.Reader{},
		access:        deps.Access,
		merged:        deps.Merged,
		presentations: deps.Presentations,
		counterparts:  deps.Counterparts,
	}, nil
}

// List reads one page in one transaction. Authorization and the subject are
// re-derived for every page, and the access check's share locks hold the
// caller's membership stable until the page is read; it writes nothing. Any
// failure, cancellation included, returns no page.
func (r *RecordReferences) List(ctx context.Context, request RecordReferenceRead) (RecordReferencePage, error) {
	if request.Limit < 1 || request.Limit > 500 || (!request.Incoming && !request.Outgoing) {
		return RecordReferencePage{}, fmt.Errorf("links: invalid record reference read")
	}
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return RecordReferencePage{}, err
	}
	defer tx.Rollback(ctx)
	subject, err := r.subjectTx(ctx, tx, request)
	if err != nil {
		return RecordReferencePage{}, err
	}
	page, err := r.pageTx(ctx, tx, subject, request)
	if err != nil {
		return RecordReferencePage{}, err
	}
	if err := r.describeTx(ctx, tx, subject.IncidentID, page.Items); err != nil {
		return RecordReferencePage{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return RecordReferencePage{}, err
	}
	return page, nil
}

// pageTx scans windows until the page is full and an eligible lookahead
// exists, or the links run out. Only an eligible lookahead establishes another
// page, so the scan position and the public continuation position differ when
// excluded links intervene.
func (r *RecordReferences) pageTx(ctx context.Context, tx pgx.Tx, subject recordenvelope.Envelope, request RecordReferenceRead) (RecordReferencePage, error) {
	presentation, err := r.presentations.PresentationForTx(ctx, tx, subject)
	if err != nil {
		return RecordReferencePage{}, err
	}
	window := rowstore.ReferenceWindow{IncidentID: subject.IncidentID, RecordID: subject.RecordID, LinkTypes: recordReferenceLinkTypes, Incoming: request.Incoming, Outgoing: request.Outgoing, Limit: request.Limit + 1, BeforeTime: request.BeforeTime, BeforeID: request.BeforeID}
	page := RecordReferencePage{Items: []RecordReferenceItem{}}
	for {
		facts, err := listRecordReferenceWindowTx(ctx, tx, window)
		if err != nil {
			return RecordReferencePage{}, err
		}
		eligible, err := r.eligibleTx(ctx, tx, subject, presentation, facts)
		if err != nil {
			return RecordReferencePage{}, err
		}
		for _, fact := range eligible {
			if len(page.Items) == request.Limit {
				page.HasMore = true
				return page, nil
			}
			page.Items = append(page.Items, RecordReferenceItem{ItemRef: recordLinkItemRef(fact.ID), Direction: fact.Direction, LinkType: fact.LinkType, FieldKey: fact.FieldKey, RecordID: fact.CounterpartID})
			page.LastTime, page.LastID = fact.CreatedAt, fact.ID
		}
		if len(facts) < window.Limit {
			return page, nil
		}
		last := facts[len(facts)-1]
		window.BeforeTime, window.BeforeID = &last.CreatedAt, last.ID
	}
}

// listRecordReferenceWindowTx reads one window of member links in link
// creation time descending, then link identity descending. A window holds
// links whose counterparts are not yet checked, so only pageTx reads one: it
// re-derives authorization and eligibility for every window.
func listRecordReferenceWindowTx(ctx context.Context, tx pgx.Tx, window rowstore.ReferenceWindow) ([]RecordReferenceFact, error) {
	if window.Limit < 1 || window.Limit > 501 || (!window.Incoming && !window.Outgoing) {
		return nil, fmt.Errorf("links: invalid record reference window")
	}
	references, err := rowstore.ListReferenceWindowTx(ctx, tx, window)
	if err != nil {
		return nil, err
	}
	facts := make([]RecordReferenceFact, len(references))
	for index, reference := range references {
		direction := RecordReferenceOutgoing
		if reference.Incoming {
			direction = RecordReferenceIncoming
		}
		facts[index] = RecordReferenceFact{
			ID: reference.RecordLinkID, Direction: direction, LinkType: reference.LinkType,
			FieldKey: reference.FieldKey, CounterpartID: reference.CounterpartID, CreatedAt: reference.CreatedAt,
		}
	}
	return facts, nil
}

func (r *RecordReferences) subjectTx(ctx context.Context, tx pgx.Tx, request RecordReferenceRead) (recordenvelope.Envelope, error) {
	visible, err := r.access.CanReadIncidentTx(ctx, tx, request.IncidentID, request.ActorUserID)
	if err != nil {
		return recordenvelope.Envelope{}, err
	}
	if !visible {
		return recordenvelope.Envelope{}, ErrRecordReferenceSubjectNotFound
	}
	subject, err := r.envelopes.LoadEnvelopeTx(ctx, tx, request.RecordID)
	if errors.Is(err, recordenvelope.ErrEnvelopeNotFound) {
		return recordenvelope.Envelope{}, ErrRecordReferenceSubjectNotFound
	}
	if err != nil {
		return recordenvelope.Envelope{}, err
	}
	if subject.IncidentID != request.IncidentID || subject.DeletedAt != nil {
		return recordenvelope.Envelope{}, ErrRecordReferenceSubjectNotFound
	}
	merged, err := r.merged.MergedRecordIDsTx(ctx, tx, subject.IncidentID, []uuid.UUID{subject.RecordID})
	if err != nil {
		return recordenvelope.Envelope{}, err
	}
	if merged[subject.RecordID] {
		return recordenvelope.Envelope{}, ErrRecordReferenceSubjectNotFound
	}
	return subject, nil
}

// eligibleTx keeps, in window order, the facts whose counterpart is live in the
// subject's incident and that no owner route of the subject presents.
func (r *RecordReferences) eligibleTx(ctx context.Context, tx pgx.Tx, subject recordenvelope.Envelope, presentation RecordReferencePresentation, facts []RecordReferenceFact) ([]RecordReferenceFact, error) {
	ids := make([]uuid.UUID, 0, len(facts))
	for _, fact := range facts {
		ids = append(ids, fact.CounterpartID)
	}
	counterparts, err := r.envelopes.LoadEnvelopesTx(ctx, tx, ids)
	if err != nil {
		return nil, err
	}
	eligible := make([]RecordReferenceFact, 0, len(facts))
	for _, fact := range facts {
		counterpart, ok := counterparts[fact.CounterpartID]
		if !ok || counterpart.DeletedAt != nil || counterpart.IncidentID != subject.IncidentID {
			continue
		}
		if presentation != nil {
			presented, err := presentation.PresentsTx(ctx, tx, fact, counterpart)
			if err != nil {
				return nil, err
			}
			if presented {
				continue
			}
		}
		eligible = append(eligible, fact)
	}
	return eligible, nil
}

// describeTx labels each listed counterpart in place.
func (r *RecordReferences) describeTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, items []RecordReferenceItem) error {
	ids := make([]uuid.UUID, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.RecordID)
	}
	described, err := r.counterparts.DescribeTx(ctx, tx, incidentID, ids)
	if err != nil {
		return err
	}
	for i := range items {
		counterpart, ok := described[items[i].RecordID]
		if !ok || counterpart.DisplayText == "" {
			return fmt.Errorf("links: record reference counterpart %s has no description", items[i].RecordID)
		}
		items[i].DisplayText, items[i].ViewSchemaID = counterpart.DisplayText, counterpart.ViewSchemaID
	}
	return nil
}
