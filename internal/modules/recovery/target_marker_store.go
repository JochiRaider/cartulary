package recovery

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// TargetMarkerMaximumBytes bounds the stored target-admission marker document.
const TargetMarkerMaximumBytes = 65536

var (
	// ErrTargetMarkerNotIssued reports the seeded, still unissued marker.
	ErrTargetMarkerNotIssued = errors.New("recovery: restore target marker has not been issued")
	// ErrTargetMarkerConflict reports a marker that changed since it was read,
	// or a replacement that would change an issued target generation.
	ErrTargetMarkerConflict = errors.New("recovery: restore target marker changed during preparation")
)

// TargetMarker is the target-admission marker that Recovery keeps in the
// target database: the current restore target marker document and the target
// generation it names. The generation never changes once issued. Recovery's
// application layer owns the document's meaning; this store reads and
// replaces it as one value.
type TargetMarker struct {
	GenerationID uuid.UUID
	Body         []byte
}

func (marker TargetMarker) issued() bool {
	return marker.GenerationID != uuid.Nil || len(marker.Body) != 0
}

func (marker TargetMarker) validIssued() bool {
	return marker.GenerationID != uuid.Nil && len(marker.Body) >= 2 && len(marker.Body) <= TargetMarkerMaximumBytes
}

// ReadTargetMarker returns the issued marker, or ErrTargetMarkerNotIssued
// while the seeded singleton holds none.
func ReadTargetMarker(ctx context.Context, database targetStateQuery) (TargetMarker, error) {
	var generation *string
	var body []byte
	var count int64
	err := database.QueryRow(ctx, `SELECT target_generation_id::text, marker_body,
 (SELECT count(*) FROM public.recovery_target_marker) FROM public.recovery_target_marker WHERE singleton`).Scan(&generation, &body, &count)
	if errors.Is(err, pgx.ErrNoRows) {
		return TargetMarker{}, fmt.Errorf("%w: restore target marker singleton is missing", ErrTargetIncomplete)
	}
	if err != nil {
		return TargetMarker{}, fmt.Errorf("read restore target marker: %w", err)
	}
	if count != 1 {
		return TargetMarker{}, ErrTargetIncomplete
	}
	if generation == nil && body == nil {
		return TargetMarker{}, ErrTargetMarkerNotIssued
	}
	if generation == nil {
		return TargetMarker{}, ErrTargetIncomplete
	}
	id, err := uuid.Parse(*generation)
	if err != nil || id.String() != *generation {
		return TargetMarker{}, ErrTargetIncomplete
	}
	marker := TargetMarker{GenerationID: id, Body: body}
	if !marker.validIssued() {
		return TargetMarker{}, ErrTargetIncomplete
	}
	return marker, nil
}

// PublishTargetMarker replaces previous with next. A zero previous issues the
// marker, which succeeds only while none is issued. Otherwise next must keep
// previous's generation, and the replacement succeeds only while the stored
// marker still equals previous. Either way a lost race fails with
// ErrTargetMarkerConflict and changes nothing.
func PublishTargetMarker(ctx context.Context, database dbport.DB, previous, next TargetMarker) error {
	if database == nil || !next.validIssued() {
		return fmt.Errorf("%w: invalid restore target marker", ErrTargetIncomplete)
	}
	var result interface{ RowsAffected() int64 }
	var err error
	if !previous.issued() {
		result, err = database.Exec(ctx, `UPDATE public.recovery_target_marker
 SET target_generation_id=$1, marker_body=$2
 WHERE singleton AND target_generation_id IS NULL AND marker_body IS NULL`, next.GenerationID, next.Body)
	} else {
		if !previous.validIssued() || previous.GenerationID != next.GenerationID {
			return ErrTargetMarkerConflict
		}
		result, err = database.Exec(ctx, `UPDATE public.recovery_target_marker
 SET marker_body=$1
 WHERE singleton AND target_generation_id=$2 AND marker_body=$3`, next.Body, previous.GenerationID, previous.Body)
	}
	if err != nil {
		return fmt.Errorf("publish restore target marker: %w", err)
	}
	if result.RowsAffected() != 1 {
		return ErrTargetMarkerConflict
	}
	return nil
}
