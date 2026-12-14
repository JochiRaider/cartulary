package workbookprojection

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/timeline/sourcerepository"
)

type ProjectionInput struct {
	RecordID              uuid.UUID
	IncidentID            uuid.UUID
	RowVersion            int64
	DateEnteredText       *string
	AnalystText           *string
	MitreStageText        *string
	DeviceObjectText      *string
	IPAddressText         *string
	ActivityUTCText       *string
	ActivityLocalText     *string
	RawActivityText       *string
	ActivitySynopsisText  *string
	DataSourceText        *string
	RecordedAt            time.Time
	EditedAt              time.Time
	ActivitySortTS        *time.Time
	DateEnteredSortDay    *time.Time
	ActivityTimePairState string
	CaptureState          string
	ReplacementRecordID   *uuid.UUID
	EvidenceCount         int
	HasEvidence           bool
	HasUnresolvedMentions bool
	HostRefs              []MentionRef
	IdentityRefs          []MentionRef
	AttachedEvidence      []EvidenceRef
	Tags                  []TagRef
}

type ProjectionMutationKind string

const (
	ProjectionMutationUpsert ProjectionMutationKind = "upsert"
	ProjectionMutationDelete ProjectionMutationKind = "delete"
)

type ProjectionMutation struct {
	Kind     ProjectionMutationKind
	RecordID uuid.UUID
	Input    ProjectionInput
}

func (mutation ProjectionMutation) Validate() error {
	if mutation.RecordID == uuid.Nil {
		return errors.New("timeline projection mutation record_id is required")
	}
	switch mutation.Kind {
	case ProjectionMutationUpsert:
		if mutation.Input.RecordID != mutation.RecordID {
			return errors.New("timeline projection upsert record_id does not match input")
		}
		return validateProjectionInput(mutation.Input)
	case ProjectionMutationDelete:
		if !isZeroProjectionInput(mutation.Input) {
			return errors.New("timeline projection delete must not carry an input")
		}
		return nil
	default:
		return fmt.Errorf("unsupported timeline projection mutation kind %q", mutation.Kind)
	}
}

type CollectionFactReader interface {
	LoadTimelineCollectionFactsTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID) (CollectionFacts, error)
	// LoadTimelineCollectionFactsForRecordsTx loads a page of one incident's
	// records with a fixed number of reads.
	LoadTimelineCollectionFactsForRecordsTx(context.Context, pgx.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]CollectionFacts, error)
}

type Source struct {
	repository  *sourcerepository.Repository
	collections CollectionFactReader
}

func NewSource(envelopes sourcerepository.EnvelopeReader, collections CollectionFactReader) *Source {
	return &Source{
		repository:  sourcerepository.New(envelopes),
		collections: collections,
	}
}

// BuildProjectionMutationTx derives one record's row, or its removal when the
// record is not a live Timeline record.
func (s *Source) BuildProjectionMutationTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (ProjectionMutation, error) {
	if recordID == uuid.Nil {
		return ProjectionMutation{}, errors.New("timeline projection mutation record_id is required")
	}
	inputs, err := s.LoadProjectionInputsTx(ctx, tx, []uuid.UUID{recordID})
	if err != nil {
		return ProjectionMutation{}, err
	}
	if len(inputs) == 0 {
		return ProjectionMutation{Kind: ProjectionMutationDelete, RecordID: recordID}, nil
	}
	return ProjectionMutation{Kind: ProjectionMutationUpsert, RecordID: recordID, Input: inputs[0]}, nil
}

// LoadProjectionInputsTx derives the rows of the live Timeline records among a
// set of records, in record order, with one read per source and, for each
// incident, one read per fact family. Absent, deleted and foreign records are
// left out.
func (s *Source) LoadProjectionInputsTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) ([]ProjectionInput, error) {
	if s == nil || s.repository == nil || s.collections == nil {
		return nil, errors.New("timeline projection source dependencies are required")
	}
	snapshots, err := s.repository.LoadSetTx(ctx, tx, recordIDs)
	if err != nil {
		return nil, err
	}
	incidents := make([]uuid.UUID, 0, 1)
	incidentRecords := make(map[uuid.UUID][]uuid.UUID)
	for _, snapshot := range snapshots {
		if _, seen := incidentRecords[snapshot.IncidentID]; !seen {
			incidents = append(incidents, snapshot.IncidentID)
		}
		incidentRecords[snapshot.IncidentID] = append(incidentRecords[snapshot.IncidentID], snapshot.RecordID)
	}
	facts := make(map[uuid.UUID]CollectionFacts, len(snapshots))
	for _, incidentID := range incidents {
		incidentFacts, err := s.collections.LoadTimelineCollectionFactsForRecordsTx(ctx, tx, incidentID, incidentRecords[incidentID])
		if err != nil {
			return nil, err
		}
		for recordID, recordFacts := range incidentFacts {
			facts[recordID] = recordFacts
		}
	}
	inputs := make([]ProjectionInput, 0, len(snapshots))
	for _, snapshot := range snapshots {
		derived := Derive(snapshot, nil)
		ApplyCollectionFacts(&derived, facts[derived.RecordID])
		input := derived.ProjectionInput()
		if err := validateProjectionInput(input); err != nil {
			return nil, err
		}
		inputs = append(inputs, input)
	}
	return inputs, nil
}

type ProjectionInputPage struct {
	Inputs       []ProjectionInput
	NextRecordID *uuid.UUID
}

func (s *Source) ListProjectionInputsTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, afterRecordID *uuid.UUID, limit int) (ProjectionInputPage, error) {
	if incidentID == uuid.Nil {
		return ProjectionInputPage{}, errors.New("timeline projection enumeration incident_id is required")
	}
	if limit <= 0 || limit > 1000 {
		return ProjectionInputPage{}, fmt.Errorf("timeline projection enumeration limit %d is outside 1..1000", limit)
	}
	if s == nil || s.repository == nil || s.collections == nil {
		return ProjectionInputPage{}, errors.New("timeline projection source dependencies are required")
	}
	sourcePage, err := s.repository.ListIncidentPageTx(ctx, tx, incidentID, afterRecordID, limit)
	if err != nil {
		return ProjectionInputPage{}, err
	}

	recordIDs := make([]uuid.UUID, 0, len(sourcePage.Snapshots))
	for _, snapshot := range sourcePage.Snapshots {
		recordIDs = append(recordIDs, snapshot.RecordID)
	}
	facts, err := s.collections.LoadTimelineCollectionFactsForRecordsTx(ctx, tx, incidentID, recordIDs)
	if err != nil {
		return ProjectionInputPage{}, err
	}
	inputs := make([]ProjectionInput, 0, len(sourcePage.Snapshots))
	for _, snapshot := range sourcePage.Snapshots {
		derived := Derive(snapshot, nil)
		ApplyCollectionFacts(&derived, facts[derived.RecordID])
		input := derived.ProjectionInput()
		if err := validateProjectionInput(input); err != nil {
			return ProjectionInputPage{}, err
		}
		inputs = append(inputs, input)
	}
	return ProjectionInputPage{
		Inputs:       inputs,
		NextRecordID: sourcePage.NextRecordID,
	}, nil
}

func validateProjectionInput(input ProjectionInput) error {
	switch {
	case input.RecordID == uuid.Nil:
		return errors.New("timeline projection input record_id is required")
	case input.IncidentID == uuid.Nil:
		return errors.New("timeline projection input incident_id is required")
	case input.RowVersion <= 0:
		return errors.New("timeline projection input row_version must be positive")
	case input.RecordedAt.IsZero():
		return errors.New("timeline projection input recorded_at is required")
	case input.EditedAt.IsZero():
		return errors.New("timeline projection input edited_at is required")
	case input.HostRefs == nil:
		return errors.New("timeline projection input host_refs is required")
	case input.IdentityRefs == nil:
		return errors.New("timeline projection input identity_refs is required")
	case input.AttachedEvidence == nil:
		return errors.New("timeline projection input attached_evidence is required")
	case input.Tags == nil:
		return errors.New("timeline projection input tags is required")
	}
	switch input.CaptureState {
	case "rough", "enriched", "reviewed", "superseded":
	default:
		return fmt.Errorf("timeline projection input capture_state %q is invalid", input.CaptureState)
	}
	switch input.ActivityTimePairState {
	case "disabled", "empty", "paired_generated", "paired_user_preserved", "paired_mismatch", "conversion_unavailable":
	default:
		return fmt.Errorf("timeline projection input activity_time_pair_state %q is invalid", input.ActivityTimePairState)
	}
	return nil
}

func isZeroProjectionInput(input ProjectionInput) bool {
	return input.RecordID == uuid.Nil &&
		input.IncidentID == uuid.Nil &&
		input.RowVersion == 0 &&
		input.DateEnteredText == nil &&
		input.AnalystText == nil &&
		input.MitreStageText == nil &&
		input.DeviceObjectText == nil &&
		input.IPAddressText == nil &&
		input.ActivityUTCText == nil &&
		input.ActivityLocalText == nil &&
		input.RawActivityText == nil &&
		input.ActivitySynopsisText == nil &&
		input.DataSourceText == nil &&
		input.RecordedAt.IsZero() &&
		input.EditedAt.IsZero() &&
		input.ActivitySortTS == nil &&
		input.DateEnteredSortDay == nil &&
		input.ActivityTimePairState == "" &&
		input.CaptureState == "" &&
		input.ReplacementRecordID == nil &&
		input.EvidenceCount == 0 &&
		!input.HasEvidence &&
		!input.HasUnresolvedMentions &&
		input.HostRefs == nil &&
		input.IdentityRefs == nil &&
		input.AttachedEvidence == nil &&
		input.Tags == nil
}
