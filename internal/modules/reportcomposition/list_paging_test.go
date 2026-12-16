package reportcomposition

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/pagination"
)

// A list cursor carries exactly a keyset position of REQ-RC-031a's order. An
// offset cursor of the earlier list, or any position that is not one the list
// wrote, is not continued.
func TestCompositionListCursorPositions_Unit(t *testing.T) {
	position := listPosition{Retired: true, TemplateID: "Tpl-z", TemplateVersion: "10", CompositionID: uuid.New()}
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
	offset := keyset(nil)
	offset.Mode = pagination.ModeOffset
	if _, ok := listPositionFromCursor(offset); ok {
		t.Fatal("an offset cursor continued the keyset list")
	}
	for name, change := range map[string]func(map[string]string){
		"extra member":             func(p map[string]string) { p["offset"] = "2" },
		"missing member":           func(p map[string]string) { delete(p, cursorLastTemplateVersion) },
		"retired spelled 1":        func(p map[string]string) { p[cursorLastRetired] = "1" },
		"uppercase composition":    func(p map[string]string) { p[cursorLastCompositionID] = strings.ToUpper(p[cursorLastCompositionID]) },
		"template outside grammar": func(p map[string]string) { p[cursorLastTemplateID] = "tpl/z" },
		"empty version":            func(p map[string]string) { p[cursorLastTemplateVersion] = "" },
	} {
		if _, ok := listPositionFromCursor(keyset(change)); ok {
			t.Errorf("%s: a position the list never writes was continued", name)
		}
	}
}
