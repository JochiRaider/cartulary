package reportcomposition

import (
	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
)

// listPosition is a resource's place in REQ-RC-031a's order: active before
// retired, then template_id, template_version and composition_id in code
// point order. A keyset cursor carries the last listed position, so a page
// never depends on how many resources precede it or on whether one of them
// was retired since.
type listPosition struct {
	Retired         bool
	TemplateID      string
	TemplateVersion string
	CompositionID   uuid.UUID
}

func listPositionOf(record resourceRecord) listPosition {
	return listPosition{
		Retired:         record.RetiredAt != nil,
		TemplateID:      record.TemplateID,
		TemplateVersion: record.TemplateVersion,
		CompositionID:   record.CompositionID,
	}
}

const (
	cursorLastRetired         = "last_retired"
	cursorLastTemplateID      = "last_template_id"
	cursorLastTemplateVersion = "last_template_version"
	cursorLastCompositionID   = "last_composition_id"
)

func (position listPosition) cursorPosition() map[string]string {
	retired := "false"
	if position.Retired {
		retired = "true"
	}
	return map[string]string{
		cursorLastRetired:         retired,
		cursorLastTemplateID:      position.TemplateID,
		cursorLastTemplateVersion: position.TemplateVersion,
		cursorLastCompositionID:   position.CompositionID.String(),
	}
}

// listPositionFromCursor reads a keyset cursor's position. Any other mode,
// including an offset cursor of the earlier list, or a position with other
// members, is not a list position.
func listPositionFromCursor(cursor pagination.Cursor) (listPosition, bool) {
	if cursor.Mode != pagination.ModeKeyset || len(cursor.Position) != 4 {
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
	compositionID, err := uuid.Parse(cursor.Position[cursorLastCompositionID])
	if err != nil || compositionID.String() != cursor.Position[cursorLastCompositionID] {
		return listPosition{}, false
	}
	position.CompositionID = compositionID
	position.TemplateID = cursor.Position[cursorLastTemplateID]
	position.TemplateVersion = cursor.Position[cursorLastTemplateVersion]
	if !textcontract.ValidIdentifier(position.TemplateID) || !textcontract.ValidIdentifier(position.TemplateVersion) {
		return listPosition{}, false
	}
	return position, true
}
