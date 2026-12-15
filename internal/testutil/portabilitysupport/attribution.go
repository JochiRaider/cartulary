package portabilitysupport

import "github.com/google/uuid"

// ImportedAttribution is one historical-attribution row as owner tests record
// and compare it: the source row and column, the historical actor, and the
// local user the import bound.
type ImportedAttribution struct {
	SourceTable   string
	SourceRowID   string
	SourceColumn  string
	SourceActorID string
	LocalUserID   uuid.UUID
}
