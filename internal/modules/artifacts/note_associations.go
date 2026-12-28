package artifacts

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

type NoteAssociationAccess interface {
	CheckTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, admission.Requirement) (admission.Grant, error)
}

type NoteAssociationLinks interface {
	ListAssociationsTx(context.Context, pgx.Tx, links.AssociationLookup) ([]links.AssociationLink, error)
	LoadAssociationTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID) (links.AssociationLink, vocabulary.LinkType, error)
	EnsureAssociationTx(context.Context, pgx.Tx, links.UpsertLinkCommand) (links.RecordLinkCommandResult, error)
	TombstoneActiveLinkCommandTx(context.Context, pgx.Tx, links.TombstoneActiveLinkCommand) (links.RecordLinkCommandResult, bool, error)
	IsMergedEndpointTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID) (bool, error)
}

// Counterpart rows are contributed by their source/projection owners. Artifacts
// never queries or mutates another owner's source tables.
type NoteAssociationRows interface {
	LabelTx(context.Context, pgx.Tx, recordenvelope.Envelope) (string, error)
	LoadEvidenceTx(context.Context, pgx.Tx, uuid.UUID) (map[string]any, error)
	RefreshEvidenceTx(context.Context, pgx.Tx, uuid.UUID) error
}

type NoteAssociations struct {
	mutations *MutationFacade
	access    NoteAssociationAccess
	links     NoteAssociationLinks
	rows      NoteAssociationRows
}

func NewNoteAssociations(mutations *MutationFacade, access NoteAssociationAccess, linkStore NoteAssociationLinks, rows NoteAssociationRows) (*NoteAssociations, error) {
	if mutations == nil || isNilCapability(access) || isNilCapability(linkStore) || isNilCapability(rows) {
		return nil, fmt.Errorf("artifacts: Note association dependencies are required")
	}
	return &NoteAssociations{mutations: mutations, access: access, links: linkStore, rows: rows}, nil
}

type NoteAssociationItem struct {
	ItemRef       string    `json:"item_ref"`
	CounterpartID uuid.UUID `json:"counterpart_record_id"`
	ViewSchemaID  string    `json:"view_schema_id"`
	DisplayLabel  string    `json:"display_label"`
	Direction     string    `json:"direction"`
}

type NoteAssociationRead struct {
	ActorUserID uuid.UUID
	IncidentID  uuid.UUID
	NoteID      uuid.UUID
	Kind        NoteAssociationKind
	Limit       int
	BeforeTime  *time.Time
	BeforeID    uuid.UUID
}

type NoteAssociationPage struct {
	NoteID     uuid.UUID
	RowVersion int64
	Items      []NoteAssociationItem
	HasMore    bool
	LastTime   time.Time
	LastID     uuid.UUID
}

// noteAssociationBinding is one null-field link kind of the Note association
// read (Core 01 REQ-01-675), seen from the Note. The table is the single
// declaration that the association read, its mutation and the record-reference
// presentation all consult.
type noteAssociationBinding struct {
	kind     NoteAssociationKind
	linkType vocabulary.LinkType
	// incoming: the counterpart is the link source; outgoing: the Note is.
	incoming, outgoing bool
	counterpartTypes   []string
	// counterpartNote requires an Artifact counterpart to be a Note.
	counterpartNote bool
}

var noteAssociationBindings = []noteAssociationBinding{
	{kind: NoteAssociationSource, linkType: vocabulary.LinkTypeReferencesArtifact, incoming: true, counterpartTypes: []string{"timeline_event", "host", "identity", "evidence"}},
	{kind: NoteAssociationEvidence, linkType: vocabulary.LinkTypeAttachedEvidence, outgoing: true, counterpartTypes: []string{"evidence"}},
	// A related-note read lists the Note's outgoing references only; a Note
	// that cites this one is listed by the record-reference read.
	{kind: NoteAssociationRelatedNote, linkType: vocabulary.LinkTypeReferencesArtifact, outgoing: true, counterpartTypes: []string{"artifact"}, counterpartNote: true},
}

func noteAssociationBindingFor(kind NoteAssociationKind) (noteAssociationBinding, bool) {
	for _, binding := range noteAssociationBindings {
		if binding.kind == kind {
			return binding, true
		}
	}
	return noteAssociationBinding{}, false
}

// admitsCounterpartTx reports whether a live counterpart in the Note's incident
// has a type this binding admits.
func (b noteAssociationBinding) admitsCounterpartTx(ctx context.Context, tx pgx.Tx, counterpart recordenvelope.Envelope) (bool, error) {
	if !slices.Contains(b.counterpartTypes, counterpart.RecordType) {
		return false, nil
	}
	if !b.counterpartNote {
		return true, nil
	}
	err := validateArtifactViewRecordTx(ctx, tx, counterpart.RecordID, NotesViewSchemaID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// associationView returns the base surface of a Note association counterpart.
// A Note is the only Artifact subtype an association admits.
func associationView(recordType string) string {
	artifactType := ""
	if recordType == "artifact" {
		artifactType = "note"
	}
	view, _ := viewschema.BaseSurfaceFor(recordType, artifactType)
	return view
}

func (o *NoteAssociations) noteTx(ctx context.Context, tx pgx.Tx, incidentID, noteID uuid.UUID) (recordenvelope.Envelope, error) {
	note, err := o.mutations.recordEnvelopes.LoadEnvelopeTx(ctx, tx, noteID, false)
	if err != nil {
		return recordenvelope.Envelope{}, err
	}
	if note.IncidentID != incidentID || note.RecordType != "artifact" || note.DeletedAt != nil {
		return recordenvelope.Envelope{}, pgx.ErrNoRows
	}
	if err := validateArtifactViewRecordTx(ctx, tx, noteID, NotesViewSchemaID); err != nil {
		return recordenvelope.Envelope{}, err
	}
	return note, nil
}

// noteMutationTargetTx classifies the addressed Note of a mutation in
// REQ-01-705 order. Records reports a missing or deleted record; a record of
// another incident, type or view is not found. Reads keep noteTx, where a
// deleted Note is simply not found.
func (o *NoteAssociations) noteMutationTargetTx(ctx context.Context, tx pgx.Tx, incidentID, noteID uuid.UUID) (recordenvelope.Envelope, error) {
	note, err := o.mutations.recordEnvelopes.ClassifyTargetTx(ctx, tx, noteID, records.TargetLockNone)
	if err != nil {
		return recordenvelope.Envelope{}, err
	}
	if note.IncidentID != incidentID || note.RecordType != "artifact" {
		return recordenvelope.Envelope{}, pgx.ErrNoRows
	}
	if err := validateArtifactViewRecordTx(ctx, tx, noteID, NotesViewSchemaID); err != nil {
		return recordenvelope.Envelope{}, err
	}
	return note, nil
}

func (o *NoteAssociations) List(ctx context.Context, request NoteAssociationRead) (NoteAssociationPage, error) {
	binding, known := noteAssociationBindingFor(request.Kind)
	if !known || request.Limit < 1 || request.Limit > 500 {
		return NoteAssociationPage{}, &ValidationError{Field: "kind", ReasonCode: mutationreason.InvalidValue}
	}
	tx, err := o.mutations.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return NoteAssociationPage{}, err
	}
	defer tx.Rollback(ctx)
	if _, err := o.access.CheckTx(ctx, tx, request.IncidentID, request.ActorUserID, admission.Requirement{AllowedRoles: admission.RolesMember, Lifecycle: admission.LifecycleAny}); err != nil {
		return NoteAssociationPage{}, err
	}
	note, err := o.noteTx(ctx, tx, request.IncidentID, request.NoteID)
	if err != nil {
		return NoteAssociationPage{}, err
	}
	// Hold the Note version stable while obtaining the corresponding page.
	if _, err := o.mutations.recordEnvelopes.LoadEnvelopeForShareTx(ctx, tx, note.RecordID); err != nil {
		return NoteAssociationPage{}, err
	}
	note, err = o.noteTx(ctx, tx, request.IncidentID, request.NoteID)
	if err != nil {
		return NoteAssociationPage{}, err
	}
	lookup := links.AssociationLookup{IncidentID: request.IncidentID, RecordID: request.NoteID, LinkType: binding.linkType, Incoming: binding.incoming, Outgoing: binding.outgoing, Limit: request.Limit + 1, BeforeTime: request.BeforeTime, BeforeID: request.BeforeID}
	page := NoteAssociationPage{NoteID: note.RecordID, RowVersion: note.RowVersion, Items: []NoteAssociationItem{}}
	// Links supplies bounded canonical windows; this owner decides eligibility.
	// Only an eligible lookahead establishes another page. Scan position and the
	// public continuation position differ when excluded counterparts intervene.
	for {
		facts, err := o.links.ListAssociationsTx(ctx, tx, lookup)
		if err != nil {
			return NoteAssociationPage{}, err
		}
		for _, fact := range facts {
			counterpart, err := o.mutations.recordEnvelopes.LoadEnvelopeTx(ctx, tx, fact.CounterpartID, false)
			if errors.Is(err, recordenvelope.ErrEnvelopeNotFound) {
				continue
			}
			if err != nil {
				return NoteAssociationPage{}, err
			}
			if counterpart.DeletedAt != nil || counterpart.IncidentID != note.IncidentID {
				continue
			}
			if admitted, err := binding.admitsCounterpartTx(ctx, tx, counterpart); err != nil {
				return NoteAssociationPage{}, err
			} else if !admitted {
				continue
			}
			if len(page.Items) == request.Limit {
				page.HasMore = true
				return page, tx.Commit(ctx)
			}
			label, err := o.rows.LabelTx(ctx, tx, counterpart)
			if err != nil {
				return NoteAssociationPage{}, err
			}
			direction := "outgoing"
			if fact.TargetID == note.RecordID {
				direction = "incoming"
			}
			page.Items = append(page.Items, NoteAssociationItem{ItemRef: associationItemRef(fact.ID), CounterpartID: counterpart.RecordID, ViewSchemaID: associationView(counterpart.RecordType), DisplayLabel: label, Direction: direction})
			page.LastTime, page.LastID = fact.CreatedAt, fact.ID
		}
		if len(facts) < lookup.Limit {
			return page, tx.Commit(ctx)
		}
		last := facts[len(facts)-1]
		lookup.BeforeTime, lookup.BeforeID = &last.CreatedAt, last.ID
	}
}

func (o *NoteAssociations) validateCounterpartTx(ctx context.Context, tx pgx.Tx, note recordenvelope.Envelope, kind NoteAssociationKind, id uuid.UUID) (recordenvelope.Envelope, error) {
	binding, known := noteAssociationBindingFor(kind)
	other, err := o.mutations.recordEnvelopes.LoadEnvelopeTx(ctx, tx, id, false)
	if err != nil && !errors.Is(err, recordenvelope.ErrEnvelopeNotFound) {
		return recordenvelope.Envelope{}, err
	}
	if !known || err != nil || other.IncidentID != note.IncidentID || other.DeletedAt != nil || id == note.RecordID {
		return recordenvelope.Envelope{}, &ValidationError{Field: "actions", ReasonCode: mutationreason.InvalidValue}
	}
	// Core 02 REQ-02-273: a merged Host or Identity fails as a soft-deleted
	// counterpart does.
	merged, err := o.links.IsMergedEndpointTx(ctx, tx, note.IncidentID, id)
	if err != nil {
		return recordenvelope.Envelope{}, err
	}
	if merged {
		return recordenvelope.Envelope{}, &ValidationError{Field: "actions", ReasonCode: mutationreason.InvalidValue}
	}
	admitted, err := binding.admitsCounterpartTx(ctx, tx, other)
	if err != nil {
		return recordenvelope.Envelope{}, err
	}
	if !admitted {
		return recordenvelope.Envelope{}, &ValidationError{Field: "actions", ReasonCode: mutationreason.InvalidValue}
	}
	return other, nil
}
