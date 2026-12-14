package timeline

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/records"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/sourcerepository"
)

var errReferencePreparationChanged = errors.New("timeline: reference preparation changed")

// referencePreparation carries one request's automatic reference decisions
// across its attempts.
type referencePreparation struct {
	// initial freezes the first candidate decision of every submitted token for
	// the whole request (REQ-03-277); a retried attempt keeps it.
	initial preparedAutoResolution
	// auto holds the current attempt's decisions, confirmed once its reference
	// envelopes are protected.
	auto preparedAutoResolution
}
type referenceRow struct {
	recordID uuid.UUID
	changes  []PatchChange
}

func (s *store) prepareCreateReferencesTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, request CreateRequest, auto bool) (preparedAutoResolution, error) {
	rows := []referenceRow{{changes: []PatchChange{
		{FieldKey: "timeline.host_refs", ActionPayload: request.HostRefs},
		{FieldKey: "timeline.identity_refs", ActionPayload: request.IdentityRefs},
		{FieldKey: "timeline.attached_evidence_ids", ActionPayload: request.AttachedEvidence},
	}}}
	plan := &referencePreparation{}
	if err := s.prepareReferencesTx(ctx, tx, incidentID, rows, referenceScopeBatch, auto, plan); err != nil {
		return nil, err
	}
	return plan.auto, nil
}

// referenceScope says how a preparation classifies its source rows.
type referenceScope uint8

const (
	// referenceScopeBatch keeps the whole-request contract of create, clipboard
	// paste and bulk mutation: every ineligible target is not found.
	referenceScopeBatch referenceScope = iota
	// referenceScopeAddressed classifies the one record a PATCH or conflict
	// resolution addresses in REQ-01-705 order, through the Records classifier:
	// missing is not found, soft-deleted must be restored, any other type or
	// incident is not found.
	referenceScopeAddressed
)

func classifyReferenceSource(envelope sourcerepository.Envelope, present bool, scope referenceScope) error {
	if scope == referenceScopeAddressed {
		switch err := records.ClassifyTargetPresence(present, envelope.DeletedAt); {
		case errors.Is(err, records.ErrTargetNotFound):
			return ErrRecordNotFound
		case errors.Is(err, records.ErrTargetDeleted):
			return ErrRecordDeleted
		}
	} else if !present || envelope.DeletedAt != nil {
		return ErrRecordNotFound
	}
	if envelope.RecordType != "timeline_event" {
		return ErrRecordNotFound
	}
	return nil
}

// Discovery is provisional until all source envelopes have been protected and
// their versions still match. The caller rolls back an obsolete attempt in full.
func (s *store) prepareReferencesTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, rows []referenceRow, scope referenceScope, auto bool, plan *referencePreparation) error {
	sourceIDs := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		if row.recordID != uuid.Nil {
			sourceIDs = append(sourceIDs, row.recordID)
		}
	}
	before, err := s.recordStore.LoadEnvelopesTx(ctx, tx, sourceIDs, false)
	if err != nil {
		return err
	}
	for _, id := range sourceIDs {
		envelope, present := before[id]
		if err := classifyReferenceSource(envelope, present, scope); err != nil {
			return err
		}
		if incidentID == uuid.Nil {
			incidentID = envelope.IncidentID
		}
		if envelope.IncidentID != incidentID {
			return ErrRecordNotFound
		}
	}
	initial := plan.initial == nil
	if initial {
		plan.initial = make(preparedAutoResolution)
	}
	ids := append([]uuid.UUID(nil), sourceIDs...)
	var tokens []autoResolutionKey
	submitted := make(map[autoResolutionKey]bool)
	for _, row := range rows {
		for _, change := range row.changes {
			if change.ActionPayload == nil {
				continue
			}
			if isTimelineMentionCollection(change.FieldKey) {
				refs := make(map[uuid.UUID]bool)
				for _, action := range change.ActionPayload.Actions {
					switch action.Op {
					case "add_resolved_ref", "resolve_item":
						if action.ResolvedRecord != nil {
							ids = append(ids, *action.ResolvedRecord)
						}
					case "add_token":
						if key := (autoResolutionKey{change.FieldKey, action.RawText}); auto && !submitted[key] {
							submitted[key] = true
							tokens = append(tokens, key)
						}
					}
					switch action.Op {
					case "resolve_item", "dismiss_item", "revert_to_unresolved":
						if id, err := mentionIDFromItemRef(action.ItemRef); err == nil {
							refs[id] = true
						}
					}
				}
				if row.recordID != uuid.Nil && len(refs) > 0 {
					facts, err := s.mentionStore.LoadCollectionSourceFactsTx(ctx, tx, row.recordID, change.FieldKey)
					if err != nil {
						return err
					}
					for _, fact := range facts {
						if refs[fact.MentionID] && fact.ResolvedRecordID != nil {
							ids = append(ids, *fact.ResolvedRecordID)
						}
					}
				}
			} else if isTimelineAttachedEvidenceCollection(change.FieldKey) {
				for _, action := range change.ActionPayload.Actions {
					switch action.Op {
					case "add_record_ref":
						if action.LinkedRecordID != nil {
							ids = append(ids, *action.LinkedRecordID)
						}
					case "remove_record_ref":
						if id, err := parseRecordRefItemRef(action.ItemRef); err == nil {
							ids = append(ids, id)
						}
					}
				}
			}
		}
	}
	if initial {
		if err := s.freezeAutoResolutionTx(ctx, tx, incidentID, tokens, plan.initial); err != nil {
			return err
		}
	}
	for _, key := range tokens {
		if match := plan.initial[key]; match != nil {
			ids = append(ids, match.RecordID)
		}
	}
	var protected map[uuid.UUID]sourcerepository.Envelope
	if len(ids) > 0 {
		protected, err = s.recordStore.LoadEnvelopesForNoKeyUpdateTx(ctx, tx, ids)
		if err != nil {
			return err
		}
	}
	for _, id := range sourceIDs {
		current, present := protected[id]
		if err := classifyReferenceSource(current, present, scope); err != nil {
			return err
		}
		if current.IncidentID != incidentID {
			return ErrRecordNotFound
		}
		if current.RowVersion != before[id].RowVersion {
			return errReferencePreparationChanged
		}
	}
	plan.auto, err = s.confirmAutoResolutionTx(ctx, tx, incidentID, tokens, plan.initial, protected)
	return err
}
