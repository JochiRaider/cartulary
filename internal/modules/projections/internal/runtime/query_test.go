package runtime

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/projections/internal/queryengine"
	"github.com/JochiRaider/cartulary/internal/platform/querypage"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

func TestGenericProjectionPageSQLIsKeysetBounded(t *testing.T) {
	for _, viewSchemaID := range []string{assessmentsViewSchemaID, indicatorsViewSchemaID} {
		t.Run(viewSchemaID, func(t *testing.T) {
			surface := querySurfacesForTest()[viewSchemaID]
			positionID := "00000000-0000-0000-0000-000000000901"
			sqlText, args, err := queryengine.BuildQueryPageSQL(
				uuid.MustParse("00000000-0000-0000-0000-000000000900"),
				surface,
				viewschema.QueryMeta{Sort: []viewschema.SortEntry{{FieldKey: "record_id", Direction: "asc"}}},
				querypage.Window{Limit: 25, Position: map[string]string{"record_id": `"` + positionID + `"`}},
			)
			if err != nil {
				t.Fatalf("build generic page SQL: %v", err)
			}
			if !strings.Contains(sqlshape.Text(sqlText), "record_id >") || !strings.Contains(sqlshape.Text(sqlText), " LIMIT $") || strings.Contains(strings.ToUpper(sqlshape.Text(sqlText)), "OFFSET") {
				t.Fatalf("generic page SQL is not bounded keyset retrieval: %s", sqlText)
			}
			if got := args[len(args)-1]; got != 26 {
				t.Fatalf("generic page SQL limit argument = %#v, want 26", got)
			}
		})
	}
}

func TestGenericProjectionSurfaceMatrixCoversRegisteredViews(t *testing.T) {
	expected := map[string]bool{
		assessmentsViewSchemaID:          true,
		commLogViewSchemaID:              true,
		decisionsViewSchemaID:            true,
		evidenceViewSchemaID:             true,
		findingsViewSchemaID:             true,
		forensicKeywordsViewSchemaID:     true,
		handoffViewSchemaID:              true,
		indicatorsViewSchemaID:           true,
		investigativeQueriesViewSchemaID: true,
		lessonViewSchemaID:               true,
		notesViewSchemaID:                true,
		partiesViewSchemaID:              true,
		statusReviewViewSchemaID:         true,
		taskRequestsViewSchemaID:         true,
		timelineViewSchemaID:             true,
	}
	surfaces := querySurfacesForTest()
	if !reflect.DeepEqual(surfaceKeySet(surfaces), expected) {
		t.Fatalf("generic projection surface matrix changed:\ngot  %#v\nwant %#v", surfaceKeySet(surfaces), expected)
	}
	for viewSchemaID, surface := range surfaces {
		schema, ok := viewschema.Lookup(viewSchemaID)
		if !ok {
			t.Fatalf("generic projection surface %s has no registered view schema", viewSchemaID)
		}
		fields := schema.Fields()
		for _, field := range surface.Fields {
			if _, ok := fields[field.Key]; !ok {
				t.Fatalf("generic projection surface %s maps unknown field %s", viewSchemaID, field.Key)
			}
		}
		gotFieldKeys := surfaceFieldKeys(surface)
		wantFieldKeys := schemaFieldKeys(fields)
		if !reflect.DeepEqual(gotFieldKeys, wantFieldKeys) {
			t.Fatalf("%s generic projection fields drifted from schema registry:\ngot  %#v\nwant %#v", viewSchemaID, gotFieldKeys, wantFieldKeys)
		}
	}
}

func TestGenericProjectionContractQueryFieldsAreMapped(t *testing.T) {
	for viewSchemaID, surface := range querySurfacesForTest() {
		t.Run(viewSchemaID, func(t *testing.T) {
			schema, ok := viewschema.Lookup(viewSchemaID)
			if !ok {
				t.Fatalf("generic projection surface %s has no registered view schema", viewSchemaID)
			}
			for _, entry := range schema.DefaultSort() {
				if _, ok := surface.Field(entry.FieldKey); !ok {
					t.Fatalf("%s default sort field %s is not mapped", viewSchemaID, entry.FieldKey)
				}
			}
			for _, fieldKey := range schema.SortFields() {
				if _, ok := surface.Field(fieldKey); !ok {
					t.Fatalf("%s sort field %s is not mapped", viewSchemaID, fieldKey)
				}
			}
			for _, fieldKey := range schema.FilterFields() {
				if _, ok := surface.Field(fieldKey); !ok {
					t.Fatalf("%s filter field %s is not mapped", viewSchemaID, fieldKey)
				}
			}
			for _, fieldKey := range schema.GroupingFields() {
				if _, ok := surface.Field(fieldKey); !ok {
					t.Fatalf("%s grouping field %s is not mapped", viewSchemaID, fieldKey)
				}
			}
		})
	}
}

// sampleCellMembers are the columns after a row's values: no reference has a
// target, and every user has a name.
func sampleCellMembers(surface queryengine.Surface) []any {
	members := make([]any, len(surface.ReferenceFields), len(surface.ReferenceFields)+len(surface.UserFields))
	for _, fieldKey := range surface.UserFields {
		members = append(members, "name in "+fieldKey)
	}
	return members
}

func TestGenericProjectionRowShapeForEverySurface(t *testing.T) {
	recordID := uuid.MustParse("00000000-0000-0000-0000-000000000901")
	for viewSchemaID, surface := range querySurfacesForTest() {
		t.Run(viewSchemaID, func(t *testing.T) {
			schema, schemaOK := viewschema.Lookup(viewSchemaID)
			if !schemaOK {
				t.Fatalf("missing registered view schema %s", viewSchemaID)
			}
			values := make([]any, 0, len(surface.Fields)+2)
			values = append(values, recordID, int64(7))
			for _, field := range surface.Fields {
				values = append(values, sampleProjectionValue(field))
			}
			values = append(values, sampleCellMembers(surface)...)
			row, err := queryengine.BuildRow(surface, values)
			if err != nil {
				t.Fatalf("build generic row: %v", err)
			}
			wantRowKeys := []string{"cells", "record_id", "row_version"}
			if len(schema.GroupingFields()) > 0 {
				wantRowKeys = []string{"cells", "group_values", "record_id", "row_version"}
			}
			if !reflect.DeepEqual(sortedMapKeys(row), wantRowKeys) {
				t.Fatalf("%s row keys changed: %#v", viewSchemaID, sortedMapKeys(row))
			}
			if row["record_id"] != recordID.String() || row["row_version"] != int64(7) {
				t.Fatalf("%s row identity/version changed: %#v", viewSchemaID, row)
			}
			cells, cellsOK := row["cells"].(map[string]any)
			if !cellsOK || len(cells) != len(schema.Fields()) {
				t.Fatalf("%s cells changed: %#v", viewSchemaID, row["cells"])
			}
			for _, field := range surface.Fields {
				cell, ok := cells[field.Key].(map[string]any)
				if !ok {
					t.Fatalf("%s field %s cell shape changed: %#v", viewSchemaID, field.Key, cells[field.Key])
				}
				if _, ok := cell["value"]; !ok {
					t.Fatalf("%s field %s missing value wrapper: %#v", viewSchemaID, field.Key, cell)
				}
			}
			groupingFields := schema.GroupingFields()
			if len(groupingFields) == 0 {
				if _, exists := row["group_values"]; exists {
					t.Fatalf("%s must omit group_values: %#v", viewSchemaID, row["group_values"])
				}
			} else {
				groupValues, ok := row["group_values"].(map[string]any)
				if !ok || len(groupValues) != len(groupingFields) {
					t.Fatalf("%s group_values changed: %#v", viewSchemaID, row["group_values"])
				}
				for _, fieldKey := range groupingFields {
					if _, exists := groupValues[fieldKey]; !exists {
						t.Fatalf("%s group_values missing %s: %#v", viewSchemaID, fieldKey, groupValues)
					}
				}
			}
		})
	}
}

func TestGenericProjectionNullAndCollectionCellShape(t *testing.T) {
	recordID := uuid.MustParse("00000000-0000-0000-0000-000000000902")
	for viewSchemaID, surface := range querySurfacesForTest() {
		t.Run(viewSchemaID, func(t *testing.T) {
			for fieldIndex, field := range surface.Fields {
				values := make([]any, 0, len(surface.Fields)+2)
				values = append(values, recordID, int64(9))
				for index, candidate := range surface.Fields {
					if index == fieldIndex {
						values = append(values, nil)
						continue
					}
					values = append(values, sampleProjectionValue(candidate))
				}
				values = append(values, sampleCellMembers(surface)...)
				row, err := queryengine.BuildRow(surface, values)
				if err != nil {
					t.Fatalf("build generic row with null %s: %v", field.Key, err)
				}
				cells := row["cells"].(map[string]any)
				cell := cells[field.Key].(map[string]any)
				got := cell["value"]
				if field.Kind == queryengine.FieldKindCollection {
					want := map[string]any{
						"kind":    "collection_value_v1",
						"ordered": field.Ordered,
						"items":   []map[string]any{},
					}
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("%s collection null shape for %s changed:\ngot  %#v\nwant %#v", viewSchemaID, field.Key, got, want)
					}
					continue
				}
				if got != nil {
					t.Fatalf("%s scalar null shape for %s changed: %#v", viewSchemaID, field.Key, got)
				}
			}
		})
	}
}

func TestArtifactProjectionSurfacesUseContractFilters(t *testing.T) {
	tests := map[string]string{
		commLogViewSchemaID:              "comm_log",
		findingsViewSchemaID:             "finding",
		forensicKeywordsViewSchemaID:     "forensic_keyword",
		handoffViewSchemaID:              "handoff",
		investigativeQueriesViewSchemaID: "investigative_query",
		lessonViewSchemaID:               "lesson",
		notesViewSchemaID:                "note",
		statusReviewViewSchemaID:         "status_review",
	}
	surfaces := querySurfacesForTest()
	for viewSchemaID, artifactType := range tests {
		t.Run(viewSchemaID, func(t *testing.T) {
			surface, ok := surfaces[viewSchemaID]
			if !ok {
				t.Fatalf("missing generic projection surface %s", viewSchemaID)
			}
			schema, ok := viewschema.Lookup(viewSchemaID)
			if !ok {
				t.Fatalf("%s missing view schema", viewSchemaID)
			}
			filter, ok := schema.CanonicalSourceFilter()
			if !ok || filter.Kind != "artifact_type" || filter.Field != "artifact_type" || filter.Value != artifactType {
				t.Fatalf("%s canonical artifact filter got %#v want artifact_type=%q", viewSchemaID, filter, artifactType)
			}
			if !strings.Contains(sqlshape.Text(surface.WhereSQL), "p.artifact_type = E'"+artifactType+"'") {
				t.Fatalf("%s whereSQL does not use contract artifact filter: %q", viewSchemaID, surface.WhereSQL)
			}
		})
	}
}

func sampleProjectionValue(field queryengine.Field) any {
	switch field.Kind {
	case queryengine.FieldKindTimestamp, queryengine.FieldKindDate:
		return time.Date(2026, 7, 1, 10, 15, 0, 123, time.UTC)
	case queryengine.FieldKindBool:
		return true
	case queryengine.FieldKindNumber:
		return int64(42)
	case queryengine.FieldKindCollection:
		items := []map[string]any{{
			"item_ref":         "record_ref:00000000-0000-0000-0000-000000000903",
			"item_kind":        "record_ref",
			"display_text":     "record:00000000-0000-0000-0000-000000000903",
			"linked_record_id": "00000000-0000-0000-0000-000000000903",
		}}
		payload, err := json.Marshal(items)
		if err != nil {
			panic(err)
		}
		return string(payload)
	default:
		return "sample " + field.Key
	}
}

func TestGenericProjectionGroupedRowIsFullViewRow(t *testing.T) {
	recordID := uuid.MustParse("00000000-0000-0000-0000-000000000807")
	groupBy := "host.host_state"
	row, err := queryengine.BuildRow(queryengine.Surface{
		ViewSchemaID:   "cartulary.view.hosts.v1",
		RecordExpr:     sqlshape.Literal("h.record_id"),
		GroupingFields: []string{"host.host_state", "host.criticality"},
		Fields: []queryengine.Field{
			{Key: "host.display_name", Kind: queryengine.FieldKindText},
			{Key: "host.host_state", Kind: queryengine.FieldKindText},
			{Key: "host.criticality", Kind: queryengine.FieldKindText},
			{Key: "host.edited_at", Kind: queryengine.FieldKindTimestamp},
		},
	}, []any{
		recordID,
		int64(12),
		"Host A",
		"reviewed",
		"critical",
		time.Date(2026, 5, 16, 12, 30, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("build grouped workbook row: %v", err)
	}

	if !reflect.DeepEqual(sortedMapKeys(row), []string{"cells", "group_values", "record_id", "row_version"}) {
		t.Fatalf("grouped workbook response row must remain a full row resource, got keys %#v in %#v", sortedMapKeys(row), row)
	}
	if row["record_id"] != recordID.String() || row["row_version"] != int64(12) {
		t.Fatalf("grouped workbook row must keep top-level record identity and version, got %#v", row)
	}
	cells, ok := row["cells"].(map[string]any)
	if !ok || len(cells) != 4 {
		t.Fatalf("grouped workbook row must serialize field cells, got %#v", row["cells"])
	}
	groupValues, ok := row["group_values"].(map[string]any)
	if !ok || len(groupValues) != 2 || groupValues[groupBy] != "reviewed" || groupValues["host.criticality"] != "critical" {
		t.Fatalf("grouped workbook row must serialize group_values without a header row, got %#v", row["group_values"])
	}

	payload, err := json.Marshal(row)
	if err != nil {
		t.Fatalf("marshal grouped workbook row: %v", err)
	}
	encoded := string(payload)
	for _, forbidden := range []string{
		`"row_kind"`,
		`"is_group_header"`,
		`"subtotal"`,
		`"writable"`,
		`"group_header_id"`,
		`"mutation_target"`,
		`"paste_target"`,
		`"target_record_id"`,
	} {
		if strings.Contains(encoded, forbidden) {
			t.Fatalf("grouped workbook row serialized presentation-only marker %s: %s", forbidden, encoded)
		}
	}
}

func TestGenericProjectionCollectionAcceptsDecodedJSONB(t *testing.T) {
	recordID := uuid.MustParse("00000000-0000-0000-0000-000000000808")
	items := []any{map[string]any{
		"item_ref":     "entity_mention:00000000-0000-0000-0000-000000000809",
		"item_kind":    "unresolved_mention",
		"display_text": "WS-023",
	}}
	row, err := queryengine.BuildRow(queryengine.Surface{
		ViewSchemaID: "cartulary.view.timeline.v2",
		RecordExpr:   sqlshape.Literal("t.record_id"),
		Fields: []queryengine.Field{{
			Key:     "timeline.host_refs",
			Kind:    queryengine.FieldKindCollection,
			Ordered: true,
		}},
	}, []any{recordID, int64(4), items})
	if err != nil {
		t.Fatalf("build row with decoded JSONB collection: %v", err)
	}

	cells := row["cells"].(map[string]any)
	cell := cells["timeline.host_refs"].(map[string]any)
	value := cell["value"].(map[string]any)
	got := value["items"].([]map[string]any)
	if !reflect.DeepEqual(got, []map[string]any{items[0].(map[string]any)}) {
		t.Fatalf("decoded JSONB collection changed: got %#v", got)
	}
}

// REQ-01-067: ordered=false collections serialize in label order (folded
// label, raw label, item_ref); ordered=true collections keep authoritative
// stored order. Core 01 declares only the Timeline host and identity references
// ordered.
func TestGenericProjectionCollectionCanonicalOrder(t *testing.T) {
	recordID := uuid.MustParse("00000000-0000-0000-0000-000000000904")
	item := func(suffix, label string) map[string]any {
		id := "00000000-0000-0000-0000-00000000090" + suffix
		return map[string]any{
			"item_ref":         "record_ref:" + id,
			"item_kind":        "record_ref",
			"display_text":     label,
			"linked_record_id": id,
		}
	}
	refs := func(items []map[string]any) []string {
		out := make([]string, 0, len(items))
		for _, entry := range items {
			ref, _ := entry["item_ref"].(string)
			out = append(out, ref)
		}
		return out
	}
	const prefix = "record_ref:00000000-0000-0000-0000-00000000090"
	storedOrder := []string{prefix + "c", prefix + "a", prefix + "b"}
	// Label order: Alpha (c), Mike (b), Zulu (a).
	canonicalOrder := []string{prefix + "c", prefix + "b", prefix + "a"}
	forms := map[string]func(*testing.T, []map[string]any) any{
		"json string": func(t *testing.T, items []map[string]any) any {
			payload, err := json.Marshal(items)
			if err != nil {
				t.Fatalf("marshal items: %v", err)
			}
			return string(payload)
		},
		"json bytes": func(t *testing.T, items []map[string]any) any {
			payload, err := json.Marshal(items)
			if err != nil {
				t.Fatalf("marshal items: %v", err)
			}
			return payload
		},
		"decoded any": func(_ *testing.T, items []map[string]any) any {
			decoded := make([]any, 0, len(items))
			for _, entry := range items {
				decoded = append(decoded, entry)
			}
			return decoded
		},
		"decoded maps": func(_ *testing.T, items []map[string]any) any { return items },
	}
	var ordered []string
	for viewSchemaID, surface := range querySurfacesForTest() {
		for fieldIndex, field := range surface.Fields {
			if field.Kind != queryengine.FieldKindCollection {
				continue
			}
			if field.Ordered {
				ordered = append(ordered, field.Key)
			}
			for formName, form := range forms {
				t.Run(viewSchemaID+"/"+field.Key+"/"+formName, func(t *testing.T) {
					// Labels run opposite to item_ref so an item_ref order cannot pass.
					items := []map[string]any{item("c", "Alpha"), item("a", "Zulu"), item("b", "Mike")}
					values := make([]any, 0, len(surface.Fields)+2)
					values = append(values, recordID, int64(3))
					for index, candidate := range surface.Fields {
						if index == fieldIndex {
							values = append(values, form(t, items))
							continue
						}
						values = append(values, sampleProjectionValue(candidate))
					}
					values = append(values, sampleCellMembers(surface)...)
					row, err := queryengine.BuildRow(surface, values)
					if err != nil {
						t.Fatalf("build row: %v", err)
					}
					value := row["cells"].(map[string]any)[field.Key].(map[string]any)["value"].(map[string]any)
					if value["ordered"] != field.Ordered {
						t.Fatalf("ordered flag got %#v want %v", value["ordered"], field.Ordered)
					}
					want := canonicalOrder
					if field.Ordered {
						want = storedOrder
					}
					if got := refs(value["items"].([]map[string]any)); !slices.Equal(got, want) {
						t.Fatalf("item order got %v want %v", got, want)
					}
					if got := refs(items); !slices.Equal(got, storedOrder) {
						t.Fatalf("caller items reordered: %v", got)
					}
				})
			}
		}
	}
	slices.Sort(ordered)
	ordered = slices.Compact(ordered)
	if want := []string{"timeline.host_refs", "timeline.identity_refs"}; !slices.Equal(ordered, want) {
		t.Fatalf("ordered collection fields got %v want %v", ordered, want)
	}
}

func surfaceKeySet(surfaces map[string]queryengine.Surface) map[string]bool {
	keys := make(map[string]bool, len(surfaces))
	for key := range surfaces {
		keys[key] = true
	}
	return keys
}

func querySurfacesForTest() map[string]queryengine.Surface {
	return contractPlansForTest()
}

func surfaceFieldKeys(surface queryengine.Surface) []string {
	keys := make([]string, 0, len(surface.Fields))
	seen := map[string]struct{}{}
	for _, field := range surface.Fields {
		if _, ok := seen[field.Key]; ok {
			keys = append(keys, "DUPLICATE:"+field.Key)
			continue
		}
		seen[field.Key] = struct{}{}
		keys = append(keys, field.Key)
	}
	slices.Sort(keys)
	return keys
}

func schemaFieldKeys(fields map[string]viewschema.Field) []string {
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

func sortedMapKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	for i := 0; i < len(keys)-1; i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	return keys
}
