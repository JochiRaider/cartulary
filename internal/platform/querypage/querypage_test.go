package querypage

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

func TestAppendKeysetBuildsNullsLastLexicographicPredicate(t *testing.T) {
	var builder sqlshape.Builder
	args := []any{"incident"}
	err := AppendKeyset(&builder, &args, []viewschema.SortEntry{
		{FieldKey: "state", Direction: "asc"},
		{FieldKey: "record_id", Direction: "desc"},
	}, map[string]Field{
		"state":     {Expression: sqlshape.Literal("p.state")},
		"record_id": {Expression: sqlshape.Literal("p.record_id"), Cast: sqlshape.Literal("uuid")},
	}, map[string]string{
		"state":     `"open"`,
		"record_id": `"00000000-0000-0000-0000-000000000001"`,
	})
	if err != nil {
		t.Fatalf("append keyset: %v", err)
	}
	want := `
   AND (((p.state > $2 OR p.state IS NULL)) OR (p.state IS NOT DISTINCT FROM $2 AND (p.record_id < $3::uuid OR p.record_id IS NULL)))`
	if strings.Join(strings.Fields(sqlshape.Text(builder.Fragment())), "") != strings.Join(strings.Fields(want), "") {
		t.Fatalf("keyset SQL\ngot  %q\nwant %q", sqlshape.Text(builder.Fragment()), want)
	}
	if !reflect.DeepEqual(args, []any{"incident", "open", "00000000-0000-0000-0000-000000000001"}) {
		t.Fatalf("keyset args = %#v", args)
	}
}

func TestAppendKeysetRejectsIncompletePositionAndFinishBoundsRows(t *testing.T) {
	var builder sqlshape.Builder
	err := AppendKeyset(&builder, &[]any{}, []viewschema.SortEntry{
		{FieldKey: "state", Direction: "asc"},
		{FieldKey: "record_id", Direction: "asc"},
	}, map[string]Field{
		"state":     {Expression: sqlshape.Literal("p.state")},
		"record_id": {Expression: sqlshape.Literal("p.record_id"), Cast: sqlshape.Literal("uuid")},
	}, map[string]string{"state": `"open"`})
	if err == nil {
		t.Fatal("incomplete cursor position was accepted")
	}

	builder = sqlshape.Builder{}
	err = AppendKeyset(&builder, &[]any{}, []viewschema.SortEntry{{FieldKey: "record_id", Direction: "asc"}}, map[string]Field{
		"record_id": {Expression: sqlshape.Literal("p.record_id"), Cast: sqlshape.Literal("uuid")},
	}, map[string]string{})
	if err != nil {
		t.Fatalf("empty position is the first page: %v", err)
	}

	rows := []map[string]any{{"record_id": "1"}, {"record_id": "2"}, {"record_id": "3"}}
	page := Finish(rows, 2)
	if !page.HasMore || len(page.Rows) != 2 || page.Rows[1]["record_id"] != "2" {
		t.Fatalf("bounded page = %#v", page)
	}
}

// TestUserFieldOrdersByNameThenValue checks the Core 01 REQ-01-725 order of a
// user field: by the folded display name, then by the identifier, in one
// direction and with no user last, by the same comparator for a page, its
// continuation and the row before it.
func TestUserFieldOrdersByNameThenValue(t *testing.T) {
	const owner = "decision.owner_user_id"
	field := ViewField("cartulary.view.decisions.v1", owner, sqlshape.Literal("p.owner"), sqlshape.Fragment{})
	field.LabelKey = sqlshape.Literal("named.folded")
	folded := strings.Join(strings.Fields(sqlshape.Text(FoldSQL(sqlshape.Literal("($1)::text")))), "")
	window := func(direction string, before bool, position map[string]string) (string, []any, error) {
		var builder sqlshape.Builder
		args := []any{}
		err := AppendWindow(&builder, &args, []viewschema.SortEntry{{FieldKey: owner, Direction: direction}}, map[string]Field{owner: field}, Window{Position: position, Before: before, Limit: 2})
		return strings.Join(strings.Fields(sqlshape.Text(builder.Fragment())), ""), args, err
	}
	at := map[string]string{owner: `["Zoe Quill","00000000-0000-0000-0000-000000000001"]`}
	for _, tc := range []struct {
		direction string
		before    bool
		position  map[string]string
		want      string
	}{
		{"asc", false, nil, "ORDER BY named.folded ASC NULLS LAST, p.owner ASC NULLS LAST LIMIT $1"},
		{"desc", false, nil, "ORDER BY named.folded DESC NULLS LAST, p.owner DESC NULLS LAST LIMIT $1"},
		{"asc", false, at, "AND (((named.folded > FOLDED OR named.folded IS NULL)) OR (named.folded IS NOT DISTINCT FROM FOLDED AND (p.owner > $2::uuid OR p.owner IS NULL))) ORDER BY named.folded ASC NULLS LAST, p.owner ASC NULLS LAST LIMIT $3"},
		{"desc", true, at, "AND (((named.folded > FOLDED)) OR (named.folded IS NOT DISTINCT FROM FOLDED AND (p.owner > $2::uuid))) ORDER BY named.folded ASC NULLS FIRST, p.owner ASC NULLS FIRST LIMIT $3"},
		// Nothing follows the rows without a user; every row with one precedes them.
		{"asc", false, map[string]string{owner: "null"}, "AND (FALSE) ORDER BY named.folded ASC NULLS LAST, p.owner ASC NULLS LAST LIMIT $3"},
	} {
		got, args, err := window(tc.direction, tc.before, tc.position)
		if err != nil {
			t.Fatalf("%s before=%v: %v", tc.direction, tc.before, err)
		}
		want := strings.ReplaceAll(strings.Join(strings.Fields(tc.want), ""), "FOLDED", folded)
		if got != want {
			t.Fatalf("%s before=%v at %v\ngot  %s\nwant %s", tc.direction, tc.before, tc.position, got, want)
		}
		if tc.position != nil && tc.position[owner] != "null" && !reflect.DeepEqual(args[:2], []any{"Zoe Quill", "00000000-0000-0000-0000-000000000001"}) {
			t.Fatalf("position args = %#v", args)
		}
	}
	// A position without the name belongs to another order.
	for _, position := range []string{`"00000000-0000-0000-0000-000000000001"`, `["Zoe Quill"]`, `["Zoe Quill",null]`} {
		if _, _, err := window("asc", false, map[string]string{owner: position}); !errors.Is(err, ErrInvalidPosition) {
			t.Fatalf("position %s = %v, want ErrInvalidPosition", position, err)
		}
	}
}

// TestPositionForRowReadsTheSortedCell checks what a cursor stores of a row:
// the name and identifier of a user field, null for no user, and the value
// alone of a record reference, whose label its order does not use.
func TestPositionForRowReadsTheSortedCell(t *testing.T) {
	position := func(schemaID, fieldKey string, cell map[string]any) (string, error) {
		row := map[string]any{"cells": map[string]any{fieldKey: cell}}
		held, err := PositionForRow(schemaID, row, []viewschema.SortEntry{{FieldKey: fieldKey, Direction: "asc"}})
		return held[fieldKey], err
	}
	const decisions, tasks = "cartulary.view.decisions.v1", "cartulary.view.task_requests.v1"
	for _, tc := range []struct {
		schemaID, fieldKey string
		cell               map[string]any
		want               string
	}{
		{decisions, "decision.owner_user_id", map[string]any{"value": "u-1", "display_text": "Zoe Quill"}, `["Zoe Quill","u-1"]`},
		{decisions, "decision.owner_user_id", map[string]any{"value": nil}, `null`},
		{decisions, "decision.summary", map[string]any{"value": "Isolate"}, `"Isolate"`},
		{tasks, "task.requester_party_id", map[string]any{"value": "r-1", "display_text": "WS-01"}, `"r-1"`},
	} {
		if got, err := position(tc.schemaID, tc.fieldKey, tc.cell); err != nil || got != tc.want {
			t.Fatalf("%s position = %s, %v, want %s", tc.fieldKey, got, err, tc.want)
		}
	}
	if got, err := position(decisions, "decision.owner_user_id", map[string]any{"value": "u-1"}); err == nil {
		t.Fatalf("a user cell without its name gave position %s", got)
	}
}
