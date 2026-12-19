package reportcomposition

import (
	"time"

	"github.com/google/uuid"
)

// resourceRecord is a deck resource as report_compositions stores it.
type resourceRecord struct {
	CompositionID   uuid.UUID
	IncidentID      uuid.UUID
	Title           string
	DraftVersion    int64
	UpdatedByUserID uuid.UUID
	CreatedAt       time.Time
	UpdatedAt       time.Time
	RetiredAt       *time.Time
	// Document is the stored document: its canonical bytes and digest. A
	// metadata read leaves the bytes nil.
	Document storedDocument
}

// mutationResult is the response of a create, save or retire request: the
// committed view and its status, or the decoded receipt of an earlier
// identical request when replayed.
type mutationResult struct {
	payload any
	status  int
	// jobID is the Job a fresh export start admitted, which the route hands
	// to the runner once committed; a replay leaves it nil.
	jobID uuid.UUID
}
