package reportcomposition

import (
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/pagination"
)

// listPosition is a deck's place in REQ-RC-031a's order: active before
// retired, then updated_at descending, then composition_id in code point
// order. A keyset cursor carries the last listed position, so a page never
// depends on how many decks precede it or on whether one of them changed
// since.
type listPosition struct {
	Retired       bool
	UpdatedAt     time.Time
	CompositionID uuid.UUID
}

func listPositionOf(record resourceRecord) listPosition {
	return listPosition{
		Retired:       record.RetiredAt != nil,
		UpdatedAt:     record.UpdatedAt.UTC(),
		CompositionID: record.CompositionID,
	}
}

const (
	cursorLastRetired       = "last_retired"
	cursorLastUpdatedAt     = "last_updated_at"
	cursorLastCompositionID = "last_composition_id"
)

func (position listPosition) cursorPosition() map[string]string {
	retired := "false"
	if position.Retired {
		retired = "true"
	}
	return map[string]string{
		cursorLastRetired:       retired,
		cursorLastUpdatedAt:     formatTimestamp(position.UpdatedAt),
		cursorLastCompositionID: position.CompositionID.String(),
	}
}

// listPositionFromCursor reads a keyset cursor's position. A cursor of any
// other mode, or a position with other members or another spelling of its
// values, is not a list position.
func listPositionFromCursor(cursor pagination.Cursor) (listPosition, bool) {
	if cursor.Mode != pagination.ModeKeyset || len(cursor.Position) != 3 {
		return listPosition{}, false
	}
	var position listPosition
	switch cursor.Position[cursorLastRetired] {
	case "true":
		position.Retired = true
	case "false":
	default:
		return listPosition{}, false
	}
	updatedAt, err := time.Parse(timestampLayout, cursor.Position[cursorLastUpdatedAt])
	if err != nil || formatTimestamp(updatedAt) != cursor.Position[cursorLastUpdatedAt] {
		return listPosition{}, false
	}
	position.UpdatedAt = updatedAt
	compositionID, err := uuid.Parse(cursor.Position[cursorLastCompositionID])
	if err != nil || compositionID.String() != cursor.Position[cursorLastCompositionID] {
		return listPosition{}, false
	}
	position.CompositionID = compositionID
	return position, true
}
