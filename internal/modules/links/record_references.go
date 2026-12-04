package links

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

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
var recordReferenceLinkTypes = []LinkType{
	LinkTypeReferencesRecord,
	LinkTypeSupportedBy,
	LinkTypeReferencesArtifact,
	LinkTypeAttachedEvidence,
	LinkTypeDerivedFrom,
	LinkTypeSupersedes,
}

// RecordReferenceLinkTypes returns the closed membership of the read.
func RecordReferenceLinkTypes() []LinkType { return slices.Clone(recordReferenceLinkTypes) }

// RecordReferenceWindow is one bounded keyset window of the read.
type RecordReferenceWindow struct {
	IncidentID uuid.UUID
	RecordID   uuid.UUID
	Incoming   bool
	Outgoing   bool
	Limit      int
	BeforeTime *time.Time
	BeforeID   uuid.UUID
}

// RecordReferenceFact is one active link of the addressed record that the
// membership admits, seen from the addressed record.
type RecordReferenceFact struct {
	ID            uuid.UUID
	Direction     RecordReferenceDirection
	LinkType      LinkType
	FieldKey      *string
	CounterpartID uuid.UUID
	CreatedAt     time.Time
}

// recordReferenceWindowSQL reads one keyset window. UNION ALL lets each
// direction use its own endpoint index; endpoints are distinct by constraint,
// so a link appears in one branch only.
const recordReferenceWindowSQL = `
SELECT l.record_link_id, l.direction, l.link_type, l.field_key, l.counterpart_id, l.created_at
FROM (
 SELECT record_link_id, 'outgoing' AS direction, link_type, field_key, dst_record_id AS counterpart_id, created_at
   FROM record_links
  WHERE $3 AND incident_id = $1 AND src_record_id = $2 AND field_key IS NULL
    AND link_type = ANY($5::text[]) AND deleted_at IS NULL
 UNION ALL
 SELECT record_link_id, 'incoming' AS direction, link_type, field_key, src_record_id AS counterpart_id, created_at
   FROM record_links
  WHERE $4 AND incident_id = $1 AND dst_record_id = $2
    AND link_type = ANY($5::text[]) AND deleted_at IS NULL
) l
WHERE ($6::timestamptz IS NULL OR (l.created_at, l.record_link_id) < ($6, $7::uuid))
ORDER BY l.created_at DESC, l.record_link_id DESC
LIMIT $8`

func recordReferenceWindowArgs(w RecordReferenceWindow) []any {
	types := make([]string, 0, len(recordReferenceLinkTypes))
	for _, linkType := range recordReferenceLinkTypes {
		types = append(types, linkType.String())
	}
	return []any{w.IncidentID, w.RecordID, w.Outgoing, w.Incoming, types, w.BeforeTime, w.BeforeID, w.Limit}
}

// ListRecordReferencesTx reads one window of member links in link creation
// time descending, then link identity descending. Counterpart eligibility is
// decided by RecordReferences.
func (s *Store) ListRecordReferencesTx(ctx context.Context, tx pgx.Tx, w RecordReferenceWindow) ([]RecordReferenceFact, error) {
	if w.Limit < 1 || w.Limit > 501 || (!w.Incoming && !w.Outgoing) {
		return nil, fmt.Errorf("links: invalid record reference window")
	}
	rows, err := tx.Query(ctx, recordReferenceWindowSQL, recordReferenceWindowArgs(w)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	facts := make([]RecordReferenceFact, 0)
	for rows.Next() {
		var fact RecordReferenceFact
		var direction, linkType string
		if err := rows.Scan(&fact.ID, &direction, &linkType, &fact.FieldKey, &fact.CounterpartID, &fact.CreatedAt); err != nil {
			return nil, err
		}
		fact.Direction = RecordReferenceDirection(direction)
		if fact.LinkType, err = ParseLinkType(linkType); err != nil {
			return nil, err
		}
		facts = append(facts, fact)
	}
	return facts, rows.Err()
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

// MergedEntityFacts reports which of the given records of an incident are a
// Host or an Identity in state merged (Core 02 REQ-02-170). The entity owner
// answers; Links never reads entity tables.
type MergedEntityFacts interface {
	MergedRecordIDsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordIDs []uuid.UUID) (map[uuid.UUID]bool, error)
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
	LinkType     LinkType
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
	store         *Store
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

func NewRecordReferences(pool dbport.DB, deps RecordReferenceDependencies) (*RecordReferences, error) {
	if pool == nil || deps.Access == nil || deps.Merged == nil || deps.Presentations == nil || deps.Counterparts == nil {
		return nil, errors.New("links: record reference dependencies are required")
	}
	return &RecordReferences{
		pool:          pool,
		store:         NewStore(deps.Merged),
		envelopes:     recordenvelope.Reader{},
		access:        deps.Access,
		merged:        deps.Merged,
		presentations: deps.Presentations,
		counterparts:  deps.Counterparts,
	}, nil
}

// List reads one page in one transaction. Authorization and the subject are
// re-derived for every page, and the access check's share locks hold the
// caller's membership stable until the page is read; it writes nothing.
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
	presentation, err := r.presentations.PresentationForTx(ctx, tx, subject)
	if err != nil {
		return RecordReferencePage{}, err
	}
	window := RecordReferenceWindow{IncidentID: subject.IncidentID, RecordID: subject.RecordID, Incoming: request.Incoming, Outgoing: request.Outgoing, Limit: request.Limit + 1, BeforeTime: request.BeforeTime, BeforeID: request.BeforeID}
	page := RecordReferencePage{Items: []RecordReferenceItem{}}
	// Only an eligible lookahead establishes another page. The scan position
	// and the public continuation position differ when excluded links
	// intervene.
	for {
		facts, err := r.store.ListRecordReferencesTx(ctx, tx, window)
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
				return r.describeTx(ctx, tx, subject.IncidentID, page)
			}
			page.Items = append(page.Items, RecordReferenceItem{ItemRef: RecordLinkItemRef(fact.ID), Direction: fact.Direction, LinkType: fact.LinkType, FieldKey: fact.FieldKey, RecordID: fact.CounterpartID})
			page.LastTime, page.LastID = fact.CreatedAt, fact.ID
		}
		if len(facts) < window.Limit {
			return r.describeTx(ctx, tx, subject.IncidentID, page)
		}
		last := facts[len(facts)-1]
		window.BeforeTime, window.BeforeID = &last.CreatedAt, last.ID
	}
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

func (r *RecordReferences) describeTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, page RecordReferencePage) (RecordReferencePage, error) {
	ids := make([]uuid.UUID, 0, len(page.Items))
	for _, item := range page.Items {
		ids = append(ids, item.RecordID)
	}
	described, err := r.counterparts.DescribeTx(ctx, tx, incidentID, ids)
	if err != nil {
		return RecordReferencePage{}, err
	}
	for i := range page.Items {
		counterpart, ok := described[page.Items[i].RecordID]
		if !ok || counterpart.DisplayText == "" {
			return RecordReferencePage{}, fmt.Errorf("links: record reference counterpart %s has no description", page.Items[i].RecordID)
		}
		page.Items[i].DisplayText, page.Items[i].ViewSchemaID = counterpart.DisplayText, counterpart.ViewSchemaID
	}
	return page, tx.Commit(ctx)
}
