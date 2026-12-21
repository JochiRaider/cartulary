// Package links owns record links and record tags: typed links between the
// records of one incident, the reference fields and collections they back, and
// record tags. It admits writes against live endpoints and the entity owner's
// merged facts, records each write's history, serves the record-reference read,
// and contributes its tables to history rollback, incident bundles and recovery.
package links

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
)

// Store writes record links, field references, collections and tags. It
// admits each fresh addition against live endpoints and merged-entity facts.
// Compose it with NewStore or NewMutationStore.
type Store struct {
	projections ProjectionRows
	merged      MergedEntityFacts
}

// MergedEntityFacts reports which of the given records of an incident are a
// Host or an Identity in state merged (Core 02 REQ-02-170). The entity owner
// answers; Links never reads entity tables.
type MergedEntityFacts interface {
	MergedRecordIDsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordIDs []uuid.UUID) (map[uuid.UUID]bool, error)
}

// ProjectionRows publishes relationship-derived cells in the mutation's
// transaction. Source owners retain responsibility for their record revisions.
type ProjectionRows interface {
	RefreshLinkedRecordsTx(context.Context, pgx.Tx, uuid.UUID, []uuid.UUID) error
}

// NewMutationStore composes ordinary relationship writes with their projection
// effects. NewStore is the storage capability of owners that publish their own
// complete projection scope (import and owner-composed writes). Both consult
// the entity owner's merged facts on every fresh link addition (Core 02
// REQ-02-273). Merge repointing and dependency reads use Coordinator, which
// adds no link.
func NewMutationStore(rows ProjectionRows, merged MergedEntityFacts) (*Store, error) {
	if rows == nil {
		return nil, errors.New("links: projection rows are required")
	}
	if merged == nil {
		return nil, errors.New("links: merged entity facts are required")
	}
	return &Store{projections: rows, merged: merged}, nil
}

var errRecordLinkNotFound = errors.New("links: record link not found")
var errFieldReferenceNotFound = errors.New("links: field reference not found")
var errTagNotFound = errors.New("links: tag not found")
var errInvalidTag = errors.New("links: invalid tag")
var errInvalidRecordLink = errors.New("links: invalid record link")

// NewStore composes relationship storage without projection effects, for
// owners that publish their own complete projection scope. Like
// NewMutationStore, it requires the entity owner's merged facts, which every
// fresh link addition consults.
func NewStore(merged MergedEntityFacts) (*Store, error) {
	if merged == nil {
		return nil, errors.New("links: merged entity facts are required")
	}
	return &Store{merged: merged}, nil
}

// HasActiveIncomingSupersedesLinkForUpdateTx reports whether an active
// supersedes link points at the record, locking the newest such link.
func (s *Store) HasActiveIncomingSupersedesLinkForUpdateTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordID uuid.UUID) (bool, error) {
	var linkID uuid.UUID
	if err := tx.QueryRow(ctx, `
SELECT record_link_id
  FROM record_links
 WHERE incident_id = $1
   AND dst_record_id = $2
   AND link_type = 'supersedes'
   AND deleted_at IS NULL
 ORDER BY created_at DESC, record_link_id DESC
 LIMIT 1
 FOR UPDATE
`, incidentID, recordID).Scan(&linkID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("query active incoming supersedes link: %w", err)
	}
	return true, nil
}

func validateRecordLinkCommand(linkType vocabulary.LinkType, provenance vocabulary.LinkProvenance, confidence *int, srcRecordID uuid.UUID, dstRecordID uuid.UUID) error {
	if srcRecordID == uuid.Nil || dstRecordID == uuid.Nil || srcRecordID == dstRecordID {
		return fmt.Errorf("%w: invalid endpoints", errInvalidRecordLink)
	}
	if linkType.String() == "" {
		return fmt.Errorf("%w: unsupported link type", errInvalidRecordLink)
	}
	switch provenance {
	case vocabulary.LinkProvenanceManual:
		if confidence != nil {
			return fmt.Errorf("%w: manual links must not carry confidence", errInvalidRecordLink)
		}
	case vocabulary.LinkProvenanceAutoMatch:
		if linkType != vocabulary.LinkTypeObservedOnHost && linkType != vocabulary.LinkTypeObservedAsIdentity {
			return fmt.Errorf("%w: auto_match provenance is only valid for entity observation links", errInvalidRecordLink)
		}
		if confidence == nil || *confidence != 100 {
			return fmt.Errorf("%w: auto_match confidence must be exactly 100", errInvalidRecordLink)
		}
	default:
		return fmt.Errorf("%w: unsupported provenance %q", errInvalidRecordLink, provenance.String())
	}
	return nil
}

// EndpointRole names one end of a directed link.
type EndpointRole string

// The two roles of an endpoint.
const (
	EndpointSource      EndpointRole = "source"
	EndpointDestination EndpointRole = "destination"
)

// EndpointUnavailableError reports a link endpoint that is not an active
// record of the command's incident: absent, soft-deleted, in another incident,
// or, for a fresh addition, a Host or Identity in state merged (Core 02
// REQ-02-273). An owner returns for it exactly the error it returns for a
// soft-deleted endpoint.
type EndpointUnavailableError struct {
	Role     EndpointRole
	RecordID uuid.UUID
}

// Error names the endpoint's role and record.
func (e *EndpointUnavailableError) Error() string {
	return fmt.Sprintf("links: %s endpoint %s is not an active record of the incident", e.Role, e.RecordID)
}

// Unwrap returns the package's invalid-link cause.
func (e *EndpointUnavailableError) Unwrap() error {
	return errInvalidRecordLink
}

// validateActiveLinkEndpointsTx locks both endpoints and requires each to be
// an active record of the incident. Merge repointing uses it alone.
func validateActiveLinkEndpointsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, srcRecordID uuid.UUID, dstRecordID uuid.UUID) error {
	envelopes, err := records.NewStore().LoadEnvelopesForNoKeyUpdateTx(ctx, tx, []uuid.UUID{srcRecordID, dstRecordID})
	if err != nil {
		return fmt.Errorf("validate link endpoints: %w", err)
	}
	if !activeIncidentEnvelope(envelopes[srcRecordID], incidentID) {
		return &EndpointUnavailableError{Role: EndpointSource, RecordID: srcRecordID}
	}
	if !activeIncidentEnvelope(envelopes[dstRecordID], incidentID) {
		return &EndpointUnavailableError{Role: EndpointDestination, RecordID: dstRecordID}
	}
	return nil
}

// validateFreshLinkEndpointsTx admits the endpoints of a fresh link addition:
// both active records of the incident, and neither a merged Host or Identity
// (REQ-02-273). The merged read follows the endpoint locks, so a merge that
// commits first is seen.
func (s *Store) validateFreshLinkEndpointsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, srcRecordID uuid.UUID, dstRecordID uuid.UUID) error {
	if err := validateActiveLinkEndpointsTx(ctx, tx, incidentID, srcRecordID, dstRecordID); err != nil {
		return err
	}
	merged, err := s.mergedRecordIDsTx(ctx, tx, incidentID, []uuid.UUID{srcRecordID, dstRecordID})
	if err != nil {
		return err
	}
	if merged[srcRecordID] {
		return &EndpointUnavailableError{Role: EndpointSource, RecordID: srcRecordID}
	}
	if merged[dstRecordID] {
		return &EndpointUnavailableError{Role: EndpointDestination, RecordID: dstRecordID}
	}
	return nil
}

// IsMergedEndpointTx reports whether recordID is a Host or Identity of the
// incident in state merged, which no fresh link addition admits (Core 02
// REQ-02-273). An owner that rejects a soft-deleted endpoint before writing
// asks at that same point, so a merged endpoint fails with the same error in
// the same order. The addition itself re-validates under its endpoint locks.
func (s *Store) IsMergedEndpointTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordID uuid.UUID) (bool, error) {
	merged, err := s.mergedRecordIDsTx(ctx, tx, incidentID, []uuid.UUID{recordID})
	if err != nil {
		return false, err
	}
	return merged[recordID], nil
}

func (s *Store) mergedRecordIDsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	merged, err := s.merged.MergedRecordIDsTx(ctx, tx, incidentID, recordIDs)
	if err != nil {
		return nil, fmt.Errorf("read merged link endpoints: %w", err)
	}
	return merged, nil
}

func activeIncidentEnvelope(envelope recordenvelope.Envelope, incidentID uuid.UUID) bool {
	return envelope.RecordID != uuid.Nil && envelope.IncidentID == incidentID && envelope.DeletedAt == nil
}

func validateSupersedesEndpointsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, replacementRecordID uuid.UUID, supersededRecordID uuid.UUID) error {
	envelopes, err := records.NewStore().LoadEnvelopesForNoKeyUpdateTx(ctx, tx, []uuid.UUID{replacementRecordID, supersededRecordID})
	if err != nil {
		return fmt.Errorf("validate supersedes endpoints: %w", err)
	}
	src, dst := envelopes[replacementRecordID], envelopes[supersededRecordID]
	if !activeIncidentEnvelope(src, incidentID) {
		return &EndpointUnavailableError{Role: EndpointSource, RecordID: replacementRecordID}
	}
	if !activeIncidentEnvelope(dst, incidentID) {
		return &EndpointUnavailableError{Role: EndpointDestination, RecordID: supersededRecordID}
	}
	if src.RecordType != dst.RecordType || (src.RecordType != "timeline_event" && src.RecordType != "decision") {
		return fmt.Errorf("%w: supersedes endpoints must both be timeline events or both be decisions", errInvalidRecordLink)
	}
	return nil
}

func intPointersEqual(left *int, right *int) bool {
	switch {
	case left == nil && right == nil:
		return true
	case left == nil || right == nil:
		return false
	default:
		return *left == *right
	}
}
