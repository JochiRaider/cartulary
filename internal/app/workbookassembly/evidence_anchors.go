package workbookassembly

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	"github.com/JochiRaider/cartulary/internal/modules/evidence"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
)

// TimelineEvidenceAnchors is the Timeline-owned addition of a created
// Evidence to timeline.attached_evidence_ids.
type TimelineEvidenceAnchors interface {
	AddAnchoredEvidenceTx(context.Context, pgx.Tx, timeline.AnchoredEvidenceAddition) (int, error)
}

const timelineAnchorRecordType = "timeline_event"

// evidenceAnchors attaches an anchored Evidence create to its anchor (Core
// 01 REQ-01-713). Timeline owns the collection its anchor's relationship
// belongs to, so a Timeline anchor goes through Timeline's own collection
// addition; every other anchor gets an attached_evidence relationship
// without a field, and its row version is unchanged.
type evidenceAnchors struct {
	timeline  TimelineEvidenceAnchors
	links     *links.Store
	revisions *revisions.Appender
}

// NewEvidenceAnchorAttacher composes the anchor writes of the Evidence
// create. Link projection rows refresh the dependent counts of both ends.
func NewEvidenceAnchorAttacher(timelineAnchors TimelineEvidenceAnchors, linkRows links.ProjectionRows, appender *revisions.Appender) (evidence.AnchorAttacher, error) {
	if isNilDependency(timelineAnchors) || appender == nil {
		return nil, fmt.Errorf("compose Evidence anchors: Timeline anchors and Revisions are required")
	}
	linkStore, err := links.NewMutationStore(linkRows, hostidentity.NewSourceFacts())
	if err != nil {
		return nil, fmt.Errorf("compose Evidence anchors: %w", err)
	}
	return evidenceAnchors{timeline: timelineAnchors, links: linkStore, revisions: appender}, nil
}

// NewEvidenceAnchorFacts reads merged Host and Identity state for anchor
// validation.
func NewEvidenceAnchorFacts() evidence.AnchorFacts {
	return hostidentity.NewSourceFacts()
}

func (a evidenceAnchors) AttachAnchorTx(ctx context.Context, tx pgx.Tx, attachment evidence.AnchorAttachment) (evidence.AnchorAttachmentResult, error) {
	if attachment.AnchorRecordType == timelineAnchorRecordType {
		next, err := a.timeline.AddAnchoredEvidenceTx(ctx, tx, timeline.AnchoredEvidenceAddition{
			IncidentID:       attachment.IncidentID,
			TimelineRecordID: attachment.AnchorRecordID,
			EvidenceRecordID: attachment.EvidenceRecordID,
			ActorUserID:      attachment.ActorUserID,
			ChangeSetID:      attachment.ChangeSetID,
			ClientTxnID:      attachment.ClientTxnID,
			SequenceNo:       attachment.SequenceNo,
			MutationOrdinal:  attachment.MutationOrdinal,
			Now:              attachment.Now,
		})
		if err != nil {
			return evidence.AnchorAttachmentResult{}, evidenceAnchorError(err)
		}
		fieldKey := timeline.AttachedEvidenceFieldKey
		return evidence.AnchorAttachmentResult{FieldKey: &fieldKey, NextSequenceNo: next}, nil
	}
	result, err := a.links.UpsertLinkCommandTx(ctx, tx, links.UpsertLinkCommand{
		IncidentID:  attachment.IncidentID,
		SrcRecordID: attachment.AnchorRecordID,
		DstRecordID: attachment.EvidenceRecordID,
		LinkType:    vocabulary.LinkTypeAttachedEvidence,
		Provenance:  vocabulary.LinkProvenanceManual,
		OwnerUserID: attachment.ActorUserID,
		Now:         attachment.Now,
	})
	if err != nil {
		return evidence.AnchorAttachmentResult{}, evidenceAnchorError(err)
	}
	mutation, created := result.Mutation()
	if !created {
		return evidence.AnchorAttachmentResult{}, errors.New("compose Evidence anchor: the relationship to a created Evidence already existed")
	}
	if err := a.revisions.AppendNonRowMutationTx(ctx, tx, revisions.AppendNonRowMutationParams{
		ChangeSetID:   attachment.ChangeSetID,
		SequenceNo:    attachment.SequenceNo,
		TargetKind:    mutation.TargetKind(),
		TargetID:      mutation.TargetID(),
		OperationKind: mutation.OperationKind(),
		BeforeValue:   mutation.BeforeValue(),
		AfterValue:    mutation.AfterValue(),
	}); err != nil {
		return evidence.AnchorAttachmentResult{}, err
	}
	return evidence.AnchorAttachmentResult{NextSequenceNo: attachment.SequenceNo + 1}, nil
}

// evidenceAnchorError maps the anchor owner's refusals onto the Evidence
// anchor contract: an endpoint no longer available under the write's locks
// fails as an invalid anchor, and a Timeline row whose state refuses the
// addition fails as the ordinary collection addition would.
func evidenceAnchorError(err error) error {
	var unavailable *links.EndpointUnavailableError
	if errors.As(err, &unavailable) || errors.Is(err, timeline.ErrAnchorUnavailable) {
		return evidence.ErrAnchorUnavailable
	}
	var transition *timeline.IllegalTransitionError
	if errors.As(err, &transition) {
		return &evidence.LifecycleValidationError{
			FromStatus:     transition.FromStatus,
			ToStatus:       transition.ToStatus,
			ViolatedGuards: append([]string(nil), transition.ViolatedGuards...),
			ReasonCode:     transition.ReasonCode,
		}
	}
	return err
}
