package reportcomposition

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/pagination"
)

// A list cursor carries exactly a keyset position of REQ-RC-031a's order. An
// offset cursor, or any position that is not one the list wrote, is not
// continued.
func TestCompositionListCursorPositions_Unit(t *testing.T) {
	position := listPosition{Retired: true, UpdatedAt: time.Date(2026, 12, 17, 9, 30, 0, 123456000, time.UTC), CompositionID: uuid.New()}
	keyset := func(change func(map[string]string)) pagination.Cursor {
		cursor := pagination.Cursor{Version: pagination.CursorVersion, Mode: pagination.ModeKeyset, Position: position.cursorPosition()}
		if change != nil {
			change(cursor.Position)
		}
		return cursor
	}
	if got, ok := listPositionFromCursor(keyset(nil)); !ok || got != position {
		t.Fatalf("position round trip = %#v, %v", got, ok)
	}
	if got := position.cursorPosition()[cursorLastUpdatedAt]; got != "2026-12-17T09:30:00.123456Z" {
		t.Fatalf("cursor time = %q", got)
	}
	offset := keyset(nil)
	offset.Mode = pagination.ModeOffset
	if _, ok := listPositionFromCursor(offset); ok {
		t.Fatal("an offset cursor continued the keyset list")
	}
	for name, change := range map[string]func(map[string]string){
		"extra member":           func(p map[string]string) { p["offset"] = "2" },
		"missing member":         func(p map[string]string) { delete(p, cursorLastUpdatedAt) },
		"retired spelled 1":      func(p map[string]string) { p[cursorLastRetired] = "1" },
		"uppercase composition":  func(p map[string]string) { p[cursorLastCompositionID] = strings.ToUpper(p[cursorLastCompositionID]) },
		"time without fraction":  func(p map[string]string) { p[cursorLastUpdatedAt] = "2026-12-17T09:30:00Z" },
		"time with an offset":    func(p map[string]string) { p[cursorLastUpdatedAt] = "2026-12-17T10:30:00.123456+01:00" },
		"time with nanoseconds":  func(p map[string]string) { p[cursorLastUpdatedAt] = "2026-12-17T09:30:00.123456789Z" },
		"composition not a uuid": func(p map[string]string) { p[cursorLastCompositionID] = "deck-1" },
	} {
		if _, ok := listPositionFromCursor(keyset(change)); ok {
			t.Errorf("%s: a position the list never writes was continued", name)
		}
	}
}
