package queryengine

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/querypage"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
	"github.com/google/uuid"
)

func TestCompileSurfaceOwnsExecutablePlanValidation(t *testing.T) {
	valid := TimelinePlans()[0]
	tests := map[string]struct {
		mutate func(*Surface)
		want   string
	}{
		"empty view": {
			mutate: func(surface *Surface) { surface.ViewSchemaID = "" },
			want:   "empty view_schema_id",
		},
		"unknown view": {
			mutate: func(surface *Surface) { surface.ViewSchemaID = "cartulary.view.missing.v1" },
			want:   "no registered view schema",
		},
		"empty from": {
			mutate: func(surface *Surface) { surface.FromSQL = sqlshape.Literal("") },
			want:   "empty from_sql",
		},
		"statement separator": {
			mutate: func(surface *Surface) { surface.WhereSQL = sqlshape.Literal("TRUE; DROP TABLE projection") },
			want:   `where_sql contains forbidden SQL token ";"`,
		},
		"placeholder": {
			mutate: func(surface *Surface) { surface.RecordExpr = sqlshape.Literal("$1") },
			want:   `record_expr contains forbidden SQL token "$"`,
		},
		"empty field key": {
			mutate: func(surface *Surface) { surface.Fields[0].Key = " " },
			want:   "declares query field with empty key",
		},
		"empty field expression": {
			mutate: func(surface *Surface) { surface.Fields[0].Expr = sqlshape.Literal("") },
			want:   "has empty field ",
		},
		"empty fields": {
			mutate: func(surface *Surface) { surface.Fields = nil },
			want:   "has no query fields",
		},
		"duplicate field": {
			mutate: func(surface *Surface) { surface.Fields = append(surface.Fields, surface.Fields[0]) },
			want:   "duplicate query field",
		},
		"unsupported kind": {
			mutate: func(surface *Surface) { surface.Fields[0].Kind = FieldKind("opaque") },
			want:   "unsupported field kind",
		},
		"missing schema field": {
			mutate: func(surface *Surface) { surface.Fields = surface.Fields[1:] },
			want:   "does not map schema field",
		},
		"unknown schema field": {
			mutate: func(surface *Surface) { surface.Fields[0].Key = "timeline.unknown" },
			want:   "maps unknown schema field",
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			surface := cloneSurface(valid)
			test.mutate(&surface)
			_, err := CompileSurface(surface)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("CompileSurface error = %v, want containing %q", err, test.want)
			}
		})
	}
}

func TestCompileSurfaceReturnsImmutableSchemaDerivedPlan(t *testing.T) {
	input := cloneSurface(TimelinePlans()[0])
	input.GroupingFields = []string{"caller-controlled"}
	compiled, err := CompileSurface(input)
	if err != nil {
		t.Fatalf("CompileSurface: %v", err)
	}
	if len(compiled.GroupingFields) == 0 || compiled.GroupingFields[0] == "caller-controlled" {
		t.Fatalf("grouping fields were not derived from the schema: %#v", compiled.GroupingFields)
	}
	originalKey := compiled.Fields[0].Key
	input.Fields[0].Key = "mutated-input"
	input.GroupingFields[0] = "mutated-input"
	if compiled.Fields[0].Key != originalKey || compiled.GroupingFields[0] == "mutated-input" {
		t.Fatalf("compiled plan aliases input slices: %#v", compiled)
	}
	compiled.Fields[0].Key = "mutated-output"
	again, err := CompileSurface(TimelinePlans()[0])
	if err != nil {
		t.Fatalf("CompileSurface again: %v", err)
	}
	if again.Fields[0].Key != originalKey {
		t.Fatalf("compiled plan mutation escaped: got %q want %q", again.Fields[0].Key, originalKey)
	}
}

func cloneSurface(surface Surface) Surface {
	surface.Fields = append([]Field(nil), surface.Fields...)
	surface.GroupingFields = append([]string(nil), surface.GroupingFields...)
	return surface
}

// TestRelatedRecordFilterSQL checks the Core 01 REQ-01-709 predicate on every
// surface that declares it: the operand is bound once, the link lookup names
// only the operand and the statement's incident, an inactive or merged operand
// matches nothing, and each direct reference field of the surface is compared
// with the operand.
func TestRelatedRecordFilterSQL(t *testing.T) {
	const operand = "00000000-0000-4000-8000-000000000931"
	incidentID := uuid.MustParse("00000000-0000-0000-0000-000000000930")
	window := querypage.Window{Limit: 25}
	sortByID := []viewschema.SortEntry{{FieldKey: "record_id", Direction: "asc"}}

	requirePredicate := func(t *testing.T, sqlText string, args []any, references int) {
		t.Helper()
		bound := 0
		position := 0
		for index, arg := range args {
			if arg == operand {
				bound++
				position = index + 1
			}
		}
		if bound != 1 {
			t.Fatalf("operand must be bound exactly once, got %d in %#v", bound, args)
		}
		if len(args) == 0 || args[0] != incidentID {
			t.Fatalf("the incident must be the first parameter, got %#v", args)
		}
		// Compare without whitespace: fragment spacing is not part of the contract.
		compact := func(text string) string { return strings.Join(strings.Fields(text), "") }
		placeholder := fmt.Sprintf("$%d::uuid", position)
		readable := sqlText
		sqlText = compact(sqlText)
		for _, want := range []string{
			"FROM records operand",
			"operand.record_id = " + placeholder,
			"operand.deleted_at IS NULL",
			"merged.host_state = 'merged'",
			"merged.identity_state = 'merged'",
			// The lookup and the operand check are scoped by the statement's
			// incident parameter, never by a column of the surface row, so
			// neither is evaluated again for each row.
			"operand.incident_id = $1::uuid",
			"rl.incident_id = $1::uuid AND rl.src_record_id = " + placeholder,
			"rl.incident_id = $1::uuid AND rl.dst_record_id = " + placeholder,
			"FROM active_record_links_v1 rl",
		} {
			if !strings.Contains(sqlText, compact(want)) {
				t.Fatalf("related-record SQL lacks %q:\n%s", want, readable)
			}
		}
		if got := strings.Count(sqlText, compact(")::text = "+placeholder+"::text")); got != references {
			t.Fatalf("related-record SQL compares %d direct reference fields, want %d:\n%s", got, references, readable)
		}
		if referencesBaseTable(readable, "record_links") {
			t.Fatalf("related-record SQL must read links through the active-link view:\n%s", readable)
		}
	}

	plans := map[string]Surface{}
	for _, group := range [][]Surface{TimelinePlans(), EvidencePlans(), AssessmentPlans(), TaskRequestPlans(), ArtifactPlans()} {
		for _, plan := range group {
			plans[plan.ViewSchemaID] = plan
		}
	}
	declared := 0
	for _, resource := range viewschema.ListPublicResources() {
		for _, predicate := range resource.SyntheticFilterPredicates {
			if !viewschema.IsRelatedRecordPredicate(predicate.FieldKey) {
				continue
			}
			declared++
			filter := viewschema.Filter{FieldKey: predicate.FieldKey, Op: "eq", Arg: map[string]any{"value": operand}}
			query := viewschema.QueryMeta{Sort: sortByID, Filters: []viewschema.Filter{filter}}
			schema, _ := viewschema.Lookup(resource.ViewSchemaID)
			t.Run(resource.ViewSchemaID, func(t *testing.T) {
				var sqlText sqlshape.Fragment
				var args []any
				var err error
				references := len(schema.RelatedReferenceFields())
				switch resource.ViewSchemaID {
				case "cartulary.view.hosts.v1":
					sqlText, args, err = buildHostQueryPageSQL(incidentID, query, window)
				case "cartulary.view.identities.v1":
					sqlText, args, err = buildIdentityQueryPageSQL(incidentID, query, window)
				default:
					plan, ok := plans[resource.ViewSchemaID]
					if !ok {
						t.Fatalf("no query plan for %s", resource.ViewSchemaID)
					}
					compiled, compileErr := CompileSurface(plan)
					if compileErr != nil {
						t.Fatalf("CompileSurface: %v", compileErr)
					}
					sqlText, args, err = BuildQueryPageSQL(incidentID, compiled, query, window)
				}
				if err != nil {
					t.Fatalf("build page SQL: %v", err)
				}
				requirePredicate(t, sqlshape.Text(sqlText), args, references)
			})
		}
	}
	if declared == 0 {
		t.Fatal("no view schema declares a related-record predicate")
	}

	t.Run("rejects another operator", func(t *testing.T) {
		var builder sqlshape.Builder
		args := []any{}
		filter := viewschema.Filter{FieldKey: "timeline.related_record", Op: "contains_any", Arg: map[string]any{"values": []any{operand}}}
		err := appendRelatedRecordFilter(&builder, &args, sqlshape.Literal("p.record_id"), nil, filter)
		if err == nil || len(args) != 0 {
			t.Fatalf("a non-eq related-record filter must fail before binding, got %v %#v", err, args)
		}
	})
}

// TestReferenceCellMembers checks the Core 01 REQ-01-615a cell of a single
// record-reference field: every such field of a compiled plan selects one
// label-and-surface object scoped to the row's incident and to an active
// target, and the row builder places its two members beside the value.
func TestReferenceCellMembers(t *testing.T) {
	incidentID := uuid.MustParse("00000000-0000-0000-0000-000000000940")
	compact := func(text string) string { return strings.Join(strings.Fields(text), "") }
	referenceSurfaces := 0
	for _, group := range [][]Surface{TimelinePlans(), EvidencePlans(), AssessmentPlans(), TaskRequestPlans(), DecisionPlans(), ArtifactPlans(), IndicatorPlans(), PartyPlans()} {
		for _, plan := range group {
			compiled, err := CompileSurface(plan)
			if err != nil {
				t.Fatalf("CompileSurface %s: %v", plan.ViewSchemaID, err)
			}
			schema, _ := viewschema.Lookup(plan.ViewSchemaID)
			if want := schema.RelatedReferenceFields(); !slices.Equal(compiled.ReferenceFields, want) {
				t.Fatalf("%s reference fields = %v, want %v", plan.ViewSchemaID, compiled.ReferenceFields, want)
			}
			sqlText, _, err := BuildQueryPageSQL(incidentID, compiled, viewschema.QueryMeta{Sort: []viewschema.SortEntry{{FieldKey: "record_id", Direction: "asc"}}}, querypage.Window{Limit: 25})
			if err != nil {
				t.Fatalf("build page SQL for %s: %v", plan.ViewSchemaID, err)
			}
			text := compact(sqlshape.Text(sqlText))
			if got := strings.Count(text, compact("jsonb_build_object('display_text',")); got != len(compiled.ReferenceFields) {
				t.Fatalf("%s selects %d reference objects, want %d", plan.ViewSchemaID, got, len(compiled.ReferenceFields))
			}
			if len(compiled.ReferenceFields) == 0 {
				continue
			}
			referenceSurfaces++
			for _, want := range []string{
				"FROM records operand",
				"operand.incident_id = " + sqlshape.Text(compiled.IncidentExpr),
				"operand.deleted_at IS NULL",
				"merged.host_state = 'merged'",
				"merged.identity_state = 'merged'",
				"surface.view_schema_id IS NOT NULL",
			} {
				if !strings.Contains(text, compact(want)) {
					t.Fatalf("%s reference members lack %q", plan.ViewSchemaID, want)
				}
			}
			values := make([]any, rowValueCount(compiled))
			values[0] = uuid.MustParse("00000000-0000-0000-0000-000000000941")
			values[1] = int64(1)
			// The first reference has an active target; any other has none.
			values[len(compiled.Fields)+2] = map[string]any{"display_text": "WS-01", "view_schema_id": "cartulary.view.hosts.v1"}
			row, err := BuildRow(compiled, values)
			if err != nil {
				t.Fatalf("BuildRow %s: %v", plan.ViewSchemaID, err)
			}
			cells := row["cells"].(map[string]any)
			for index, fieldKey := range compiled.ReferenceFields {
				cell := cells[fieldKey].(map[string]any)
				if index == 0 {
					if cell["display_text"] != "WS-01" || cell["view_schema_id"] != "cartulary.view.hosts.v1" || len(cell) != 3 {
						t.Fatalf("%s cell %s = %#v", plan.ViewSchemaID, fieldKey, cell)
					}
					continue
				}
				if len(cell) != 1 {
					t.Fatalf("%s cell %s without a target must carry value only, got %#v", plan.ViewSchemaID, fieldKey, cell)
				}
			}
			if _, err := BuildRow(compiled, values[:len(values)-1]); err == nil {
				t.Fatalf("%s: a short row must be rejected", plan.ViewSchemaID)
			}
			values[len(compiled.Fields)+2] = map[string]any{"display_text": "WS-01"}
			if _, err := BuildRow(compiled, values); err == nil {
				t.Fatalf("%s: a reference object without a surface must be rejected", plan.ViewSchemaID)
			}
		}
	}
	if referenceSurfaces != 3 {
		t.Fatalf("expected the Assessments, Evidence and Task Requests plans to carry reference fields, got %d surfaces", referenceSurfaces)
	}
}

// TestUserCellNames checks the Core 01 REQ-01-725 cell of a user field: every
// such field of a compiled plan selects its user's display name with no test
// of that user's state, the row builder places the name beside the value, and
// a stored user without a name fails instead of showing an identifier.
func TestUserCellNames(t *testing.T) {
	incidentID := uuid.MustParse("00000000-0000-0000-0000-000000000950")
	compact := func(text string) string { return strings.Join(strings.Fields(text), "") }
	held := []string{}
	for _, group := range [][]Surface{TimelinePlans(), EvidencePlans(), AssessmentPlans(), TaskRequestPlans(), DecisionPlans(), ArtifactPlans(), IndicatorPlans(), PartyPlans()} {
		for _, plan := range group {
			compiled, err := CompileSurface(plan)
			if err != nil {
				t.Fatalf("CompileSurface %s: %v", plan.ViewSchemaID, err)
			}
			schema, _ := viewschema.Lookup(plan.ViewSchemaID)
			if want := schema.UserFields(); !slices.Equal(compiled.UserFields, want) {
				t.Fatalf("%s user fields = %v, want %v", plan.ViewSchemaID, compiled.UserFields, want)
			}
			held = append(held, compiled.UserFields...)
			sqlText, _, err := BuildQueryPageSQL(incidentID, compiled, viewschema.QueryMeta{Sort: []viewschema.SortEntry{{FieldKey: "record_id", Direction: "asc"}}}, querypage.Window{Limit: 25})
			if err != nil {
				t.Fatalf("build page SQL for %s: %v", plan.ViewSchemaID, err)
			}
			text := compact(sqlshape.Text(sqlText))
			for _, fieldKey := range compiled.UserFields {
				field, _ := compiled.Field(fieldKey)
				if want := compact("(SELECT named.display_name FROM users named WHERE named.id = " + sqlshape.Text(field.Expr) + ")"); strings.Count(text, want) != 1 {
					t.Fatalf("%s does not select the name of %s once", plan.ViewSchemaID, fieldKey)
				}
			}
			if len(compiled.UserFields) == 0 {
				continue
			}
			values := make([]any, rowValueCount(compiled))
			values[0], values[1] = uuid.MustParse("00000000-0000-0000-0000-000000000951"), int64(1)
			row, err := BuildRow(compiled, values)
			if err != nil {
				t.Fatalf("BuildRow %s without users: %v", plan.ViewSchemaID, err)
			}
			for _, fieldKey := range compiled.UserFields {
				if cell := row["cells"].(map[string]any)[fieldKey].(map[string]any); len(cell) != 1 {
					t.Fatalf("%s cell %s without a user must carry value only, got %#v", plan.ViewSchemaID, fieldKey, cell)
				}
			}
			for index, field := range compiled.Fields {
				if slices.Contains(compiled.UserFields, field.Key) {
					values[index+2] = "user of " + field.Key
				}
			}
			if _, err := BuildRow(compiled, values); err == nil {
				t.Fatalf("%s: a user without a name must be rejected", plan.ViewSchemaID)
			}
			names := values[len(values)-len(compiled.UserFields):]
			for index, fieldKey := range compiled.UserFields {
				names[index] = "name in " + fieldKey
			}
			if row, err = BuildRow(compiled, values); err != nil {
				t.Fatalf("BuildRow %s: %v", plan.ViewSchemaID, err)
			}
			for _, fieldKey := range compiled.UserFields {
				cell := row["cells"].(map[string]any)[fieldKey].(map[string]any)
				if cell["value"] != "user of "+fieldKey || cell["display_text"] != "name in "+fieldKey || len(cell) != 2 {
					t.Fatalf("%s cell %s = %#v", plan.ViewSchemaID, fieldKey, cell)
				}
			}
		}
	}
	if len(held) != 11 {
		t.Fatalf("expected eleven user fields, got %v", held)
	}
}

// TestFullTextFilterSQL checks the Core 01 REQ-01-719 predicate on every
// surface that declares it: the query tokens are bound once as one array, and
// the row's tokens are split from exactly the declared source fields, each
// read through the surface's own field mapping and joined by a space, on
// viewquery's separator, then folded as the query's tokens were. That the
// separator and fold agree with viewquery on every code point is checked
// against PostgreSQL by TestFullTextSubstrateMatchesTheQuery.
func TestFullTextFilterSQL(t *testing.T) {
	compact := func(text string) string { return strings.Join(strings.Fields(text), "") }
	column := regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)
	declared := 0
	for _, resource := range viewschema.ListPublicResources() {
		for _, predicate := range resource.SyntheticFilterPredicates {
			if !viewschema.IsFullTextPredicate(predicate.FieldKey) {
				continue
			}
			declared++
			t.Run(predicate.FieldKey, func(t *testing.T) {
				filter := viewschema.Filter{FieldKey: predicate.FieldKey, Op: "full_text", Arg: map[string]any{"query": "alpha shell"}}
				page := buildTestPage(t, resource.ViewSchemaID, filter)
				keys, _ := viewschema.FullTextSources(predicate.FieldKey)
				texts := make([]string, 0, len(keys))
				for _, key := range keys {
					source, ok := page.fieldExpr(key)
					if !ok {
						t.Fatalf("source %s is not mapped", key)
					}
					alias := "p."
					if predicate.FieldKey == "timeline.full_text" {
						alias = "t."
					}
					name, local := strings.CutPrefix(sqlshape.Text(source), alias)
					if !local || !column.MatchString(name) {
						t.Fatalf("%s must read a projection column, got %s", key, sqlshape.Text(source))
					}
					texts = append(texts, "coalesce(("+sqlshape.Text(source)+")::text, '')")
				}
				want := `AND ARRAY(SELECT ` + sqlshape.Text(querypage.FoldSQL(sqlshape.Literal("token"))) + ` FROM regexp_split_to_table(` +
					strings.Join(texts, " || ' ' || ") + `, $3) AS token WHERE token <> '') @> ($2::text[] COLLATE "C")`
				if !strings.Contains(compact(page.sql), compact(want)) {
					t.Fatalf("text predicate SQL lacks %q:\n%s", want, page.sql)
				}
				if tokens, _ := page.args[1].([]string); !slices.Equal(tokens, []string{"alpha", "shell"}) {
					t.Fatalf("the tokens must be bound once as the second parameter, got %#v", page.args)
				}
				if len(page.args) < 3 || page.args[2] != fieldnorm.TokenSeparatorPattern() {
					t.Fatal("the separator must follow the tokens")
				}
			})
		}
	}
	if declared != 6 {
		t.Fatalf("expected six text predicates, got %d", declared)
	}

	// Notes keep the statement they had before the predicate was generalized:
	// title, then body, each read as empty when null.
	page := buildTestPage(t, "cartulary.view.notes.v1", viewschema.Filter{FieldKey: "note.full_text", Op: "full_text", Arg: map[string]any{"query": "alpha"}})
	if want := "regexp_split_to_table(coalesce((p.title)::text, '') || ' ' || coalesce((p.body)::text, ''), $3)"; !strings.Contains(compact(page.sql), compact(want)) {
		t.Fatalf("note text SQL lacks %q:\n%s", want, page.sql)
	}
	page = buildTestPage(t, hostsViewSchemaID, viewschema.Filter{FieldKey: "host.full_text", Op: "full_text", Arg: map[string]any{"query": "alpha"}})
	if want := "p.fqdn"; !strings.Contains(compact(page.sql), compact(want)) {
		t.Fatalf("host text SQL lacks %q:\n%s", want, page.sql)
	}

	for name, filter := range map[string]viewschema.Filter{
		"another operator": {FieldKey: "note.full_text", Op: "eq", Arg: map[string]any{"query": "alpha"}},
		"no tokens":        {FieldKey: "note.full_text", Op: "full_text", Arg: map[string]any{"query": " "}},
	} {
		t.Run("rejects "+name, func(t *testing.T) {
			var builder sqlshape.Builder
			args := []any{}
			if err := appendFullTextFilter(&builder, &args, []sqlshape.Fragment{sqlshape.Literal("p.title")}, filter); err == nil || len(args) != 0 {
				t.Fatalf("a malformed text filter must fail before binding, got %v %#v", err, args)
			}
		})
	}
	t.Run("rejects an undeclared predicate", func(t *testing.T) {
		if _, err := fullTextSourceExprs(taskRequestsViewSchemaID, "task.full_text", func(string) (sqlshape.Fragment, bool) { return sqlshape.Literal("p.title"), true }); err == nil {
			t.Fatal("a text predicate without declared sources must fail")
		}
	})
}

// TestRecordIDFilterSQL checks the Core 01 REQ-01-720 predicate on every
// surface that declares it: the identifiers are bound once as one array and
// compared with the row's own record, so only the surface's active rows of
// the addressed incident can match.
func TestRecordIDFilterSQL(t *testing.T) {
	const (
		first  = "00000000-0000-4000-8000-000000000961"
		second = "00000000-0000-4000-8000-000000000962"
	)
	compact := func(text string) string { return strings.Join(strings.Fields(text), "") }
	declared := 0
	for _, resource := range viewschema.ListPublicResources() {
		for _, predicate := range resource.SyntheticFilterPredicates {
			if !viewschema.IsRecordIDPredicate(predicate.FieldKey) {
				continue
			}
			declared++
			t.Run(predicate.FieldKey, func(t *testing.T) {
				filter := viewschema.Filter{FieldKey: predicate.FieldKey, Op: "eq", Arg: map[string]any{"values": []any{first, second}}}
				page := buildTestPage(t, resource.ViewSchemaID, filter)
				want := "AND (" + sqlshape.Text(page.recordExpr) + ") = ANY($2::uuid[])"
				if !strings.Contains(compact(page.sql), compact(want)) {
					t.Fatalf("record-ID predicate SQL lacks %q:\n%s", want, page.sql)
				}
				if recordIDs, _ := page.args[1].([]string); !slices.Equal(recordIDs, []string{first, second}) {
					t.Fatalf("the identifiers must be bound once as the second parameter, got %#v", page.args)
				}
				if !strings.Contains(compact(page.sql), compact("= $1 AND r.deleted_at IS NULL")) {
					t.Fatalf("the statement must stay scoped to the incident's active rows:\n%s", page.sql)
				}
			})
		}
	}
	if declared != 6 {
		t.Fatalf("expected six record-ID predicates, got %d", declared)
	}

	for name, filter := range map[string]viewschema.Filter{
		"another operator": {FieldKey: "note.record_id", Op: "contains_any", Arg: map[string]any{"values": []any{first}}},
		"single value":     {FieldKey: "note.record_id", Op: "eq", Arg: map[string]any{"value": first}},
		"empty set":        {FieldKey: "note.record_id", Op: "eq", Arg: map[string]any{"values": []any{}}},
	} {
		t.Run("rejects "+name, func(t *testing.T) {
			var builder sqlshape.Builder
			args := []any{}
			if err := appendRecordIDFilter(&builder, &args, sqlshape.Literal("p.record_id"), filter); err == nil || len(args) != 0 {
				t.Fatalf("a malformed record-ID filter must fail before binding, got %v %#v", err, args)
			}
		})
	}
}

// testPage is one page statement and the mapping its surface reads fields
// through.
type testPage struct {
	sql        string
	args       []any
	recordExpr sqlshape.Fragment
	fieldExpr  func(string) (sqlshape.Fragment, bool)
}

// buildTestPage builds the first page of a surface under one filter: through
// the Hosts or Identities builder, or through the surface's compiled plan.
func buildTestPage(t *testing.T, viewSchemaID string, filter viewschema.Filter) testPage {
	t.Helper()
	incidentID := uuid.MustParse("00000000-0000-0000-0000-000000000960")
	query := viewschema.QueryMeta{Sort: []viewschema.SortEntry{{FieldKey: "record_id", Direction: "asc"}}, Filters: []viewschema.Filter{filter}}
	window := querypage.Window{Limit: 25}
	var (
		page testPage
		text sqlshape.Fragment
		err  error
	)
	switch viewSchemaID {
	case hostsViewSchemaID:
		text, page.args, err = buildHostQueryPageSQL(incidentID, query, window)
		page.recordExpr, page.fieldExpr = sqlshape.Literal("p.record_id"), hostTextExpr
	case identitiesViewSchemaID:
		text, page.args, err = buildIdentityQueryPageSQL(incidentID, query, window)
		page.recordExpr, page.fieldExpr = sqlshape.Literal("p.record_id"), identityTextExpr
	default:
		var plan *Surface
		for _, group := range [][]Surface{TimelinePlans(), EvidencePlans(), AssessmentPlans(), TaskRequestPlans(), DecisionPlans(), ArtifactPlans(), IndicatorPlans(), PartyPlans()} {
			for index := range group {
				if group[index].ViewSchemaID == viewSchemaID {
					plan = &group[index]
				}
			}
		}
		if plan == nil {
			t.Fatalf("no query plan for %s", viewSchemaID)
		}
		compiled, compileErr := CompileSurface(*plan)
		if compileErr != nil {
			t.Fatalf("CompileSurface: %v", compileErr)
		}
		text, page.args, err = BuildQueryPageSQL(incidentID, compiled, query, window)
		page.recordExpr = compiled.RecordExpr
		page.fieldExpr = func(key string) (sqlshape.Fragment, bool) {
			field, ok := compiled.Field(key)
			return field.Expr, ok
		}
	}
	if err != nil {
		t.Fatalf("build %s page SQL: %v", viewSchemaID, err)
	}
	page.sql = sqlshape.Text(text)
	return page
}
