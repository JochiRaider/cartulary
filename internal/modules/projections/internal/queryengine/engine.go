package queryengine

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/collectionvalue"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/querypage"
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

type FieldKind string

const (
	FieldKindText       FieldKind = "text"
	FieldKindTimestamp  FieldKind = "timestamp"
	FieldKindDate       FieldKind = "date"
	FieldKindBool       FieldKind = "bool"
	FieldKindNumber     FieldKind = "number"
	FieldKindCollection FieldKind = "collection"
)

type Field struct {
	Key     string
	Expr    sqlshape.Fragment
	Kind    FieldKind
	Ordered bool
}

type Surface struct {
	ViewSchemaID   string
	FromSQL        sqlshape.Fragment
	RecordExpr     sqlshape.Fragment
	IncidentExpr   sqlshape.Fragment
	WhereSQL       sqlshape.Fragment
	Fields         []Field
	GroupingFields []string
	// ReferenceFields are the fields whose value is one record identifier.
	// Each of their cells also carries the label and base surface of that
	// record (Core 01 REQ-01-615a). CompileSurface derives them from the view
	// schema; a plan never lists them.
	ReferenceFields []string
	// UserFields are the fields whose value is one user identifier. Each of
	// their cells also carries that user's current display name, which the
	// field sorts by (Core 01 REQ-01-725). CompileSurface derives them too.
	UserFields []string
}

// CompileSurface validates one private executable plan and returns a defensive
// copy whose grouping fields are derived from the canonical view schema.
func CompileSurface(surface Surface) (Surface, error) {
	if strings.TrimSpace(surface.ViewSchemaID) == "" {
		return Surface{}, fmt.Errorf("empty view_schema_id")
	}
	for member, fragment := range map[string]sqlshape.Fragment{
		"from_sql":      surface.FromSQL,
		"record_expr":   surface.RecordExpr,
		"incident_expr": surface.IncidentExpr,
		"where_sql":     surface.WhereSQL,
	} {
		if err := validateCompiledSQLFragment(surface.ViewSchemaID, member, fragment, member == "where_sql"); err != nil {
			return Surface{}, err
		}
	}
	fields := make([]Field, 0, len(surface.Fields))
	seenFieldKeys := make(map[string]struct{}, len(surface.Fields))
	for _, field := range surface.Fields {
		if strings.TrimSpace(field.Key) == "" {
			return Surface{}, fmt.Errorf("%s declares query field with empty key", surface.ViewSchemaID)
		}
		if err := validateCompiledSQLFragment(surface.ViewSchemaID, "field "+field.Key+" expr", field.Expr, false); err != nil {
			return Surface{}, err
		}
		if err := validateFieldKind(field.Kind); err != nil {
			return Surface{}, fmt.Errorf("%s query field %s: %w", surface.ViewSchemaID, field.Key, err)
		}
		if _, exists := seenFieldKeys[field.Key]; exists {
			return Surface{}, fmt.Errorf("%s declares duplicate query field %s", surface.ViewSchemaID, field.Key)
		}
		seenFieldKeys[field.Key] = struct{}{}
		fields = append(fields, field)
	}
	if len(fields) == 0 {
		return Surface{}, fmt.Errorf("%s has no query fields", surface.ViewSchemaID)
	}
	schema, ok := viewschema.Lookup(surface.ViewSchemaID)
	if !ok {
		return Surface{}, fmt.Errorf("%s has no registered view schema", surface.ViewSchemaID)
	}
	schemaFields := schema.Fields()
	for fieldKey := range seenFieldKeys {
		if _, exists := schemaFields[fieldKey]; !exists {
			return Surface{}, fmt.Errorf("%s maps unknown schema field %s", surface.ViewSchemaID, fieldKey)
		}
	}
	for fieldKey := range schemaFields {
		if _, exists := seenFieldKeys[fieldKey]; !exists {
			return Surface{}, fmt.Errorf("%s does not map schema field %s", surface.ViewSchemaID, fieldKey)
		}
	}
	groupingFields := schema.GroupingFields()
	for _, fieldKey := range groupingFields {
		if _, exists := seenFieldKeys[fieldKey]; !exists {
			return Surface{}, fmt.Errorf("%s grouping field %s is not mapped", surface.ViewSchemaID, fieldKey)
		}
	}
	referenceFields := schema.RelatedReferenceFields()
	for _, fieldKey := range referenceFields {
		if _, exists := seenFieldKeys[fieldKey]; !exists {
			return Surface{}, fmt.Errorf("%s reference field %s is not mapped", surface.ViewSchemaID, fieldKey)
		}
	}
	userFields := schema.UserFields()
	for _, fieldKey := range userFields {
		if _, exists := seenFieldKeys[fieldKey]; !exists {
			return Surface{}, fmt.Errorf("%s user field %s is not mapped", surface.ViewSchemaID, fieldKey)
		}
	}
	return Surface{
		ViewSchemaID:    surface.ViewSchemaID,
		FromSQL:         surface.FromSQL,
		RecordExpr:      surface.RecordExpr,
		IncidentExpr:    surface.IncidentExpr,
		WhereSQL:        surface.WhereSQL,
		Fields:          fields,
		GroupingFields:  append([]string(nil), groupingFields...),
		ReferenceFields: append([]string(nil), referenceFields...),
		UserFields:      append([]string(nil), userFields...),
	}, nil
}

func validateCompiledSQLFragment(viewSchemaID string, member string, value sqlshape.Fragment, allowEmpty bool) error {
	trimmed := strings.TrimSpace(sqlshape.Text(value))
	if trimmed == "" {
		if allowEmpty {
			return nil
		}
		return fmt.Errorf("%s has empty %s", viewSchemaID, member)
	}
	for _, forbidden := range []string{"\x00", ";", "--", "/*", "*/", "$"} {
		if strings.Contains(trimmed, forbidden) {
			return fmt.Errorf("%s %s contains forbidden SQL token %q", viewSchemaID, member, forbidden)
		}
	}
	return nil
}

func validateFieldKind(kind FieldKind) error {
	switch kind {
	case FieldKindText, FieldKindTimestamp, FieldKindDate, FieldKindBool, FieldKindNumber, FieldKindCollection:
		return nil
	default:
		return fmt.Errorf("unsupported field kind %q", kind)
	}
}

func (d Surface) Field(key string) (Field, bool) {
	if key == "record_id" {
		return Field{Key: "record_id", Expr: d.RecordExpr, Kind: FieldKindText}, true
	}
	for _, field := range d.Fields {
		if field.Key == key {
			return field, true
		}
	}
	return Field{}, false
}

func ScanRows(rows pgx.Rows, definition Surface) ([]map[string]any, error) {
	result := make([]map[string]any, 0)
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, fmt.Errorf("read workbook row values: %w", err)
		}
		if len(values) != rowValueCount(definition) {
			return nil, fmt.Errorf("query workbook rows: unexpected value count %d", len(values))
		}
		row, err := BuildRow(definition, values)
		if err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate workbook rows: %w", err)
	}
	return result, nil
}

// LoadRowTx reads the surface row of one live record, or pgx.ErrNoRows when
// the surface does not serve it.
func LoadRowTx(
	ctx context.Context,
	tx pgx.Tx,
	definition Surface,
	recordID uuid.UUID,
) (map[string]any, error) {
	rows, err := LoadRowsTx(ctx, tx, definition, []uuid.UUID{recordID})
	if err != nil {
		return nil, err
	}
	row, ok := rows[recordID]
	if !ok {
		return nil, pgx.ErrNoRows
	}
	return row, nil
}

// LoadRowsTx reads the surface rows of live records with one statement, keyed
// by record; a record the surface does not serve is absent.
func LoadRowsTx(
	ctx context.Context,
	tx pgx.Tx,
	definition Surface,
	recordIDs []uuid.UUID,
) (map[uuid.UUID]map[string]any, error) {
	var builder sqlshape.Builder
	builder.Write(sqlshape.Literal("SELECT "))
	if err := writeSelectList(&builder, definition); err != nil {
		return nil, err
	}
	builder.Write(sqlshape.Literal(" "))
	builder.Write(definition.FromSQL)
	builder.Write(sqlshape.Literal(" WHERE "))
	builder.Write(definition.RecordExpr)
	builder.Write(sqlshape.Literal(" = ANY($1::uuid[]) AND r.deleted_at IS NULL"))
	if !definition.WhereSQL.Empty() {
		builder.Write(sqlshape.Literal(" AND "))
		builder.Write(definition.WhereSQL)
	}
	rows, err := tx.Query(ctx, sqlshape.Text(builder.Fragment()), recordIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	loaded := make(map[uuid.UUID]map[string]any, len(recordIDs))
	for rows.Next() {
		values := make([]any, rowValueCount(definition))
		scanTargets := make([]any, len(values))
		for index := range values {
			scanTargets[index] = &values[index]
		}
		if err := rows.Scan(scanTargets...); err != nil {
			return nil, err
		}
		recordID, err := uuidValue(values[0])
		if err != nil {
			return nil, err
		}
		row, err := BuildRow(definition, values)
		if err != nil {
			return nil, err
		}
		loaded[recordID] = row
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return loaded, nil
}

func BuildQueryPageSQL(incidentID uuid.UUID, definition Surface, query viewschema.QueryMeta, window querypage.Window) (sqlshape.Fragment, []any, error) {
	var builder sqlshape.Builder
	builder.Write(sqlshape.Literal("SELECT "))
	if err := writeSelectList(&builder, definition); err != nil {
		return sqlshape.Fragment{}, nil, err
	}
	builder.Write(sqlshape.Literal(" "))
	builder.Write(definition.FromSQL)
	builder.Write(sqlshape.Literal(" WHERE "))
	builder.Write(definition.IncidentExpr)
	builder.Write(sqlshape.Literal(" = $1 AND r.deleted_at IS NULL"))
	if !definition.WhereSQL.Empty() {
		builder.Write(sqlshape.Literal(" AND "))
		builder.Write(definition.WhereSQL)
	}
	args := []any{incidentID}
	if len(window.TargetRecordIDs) > 0 {
		args = append(args, window.TargetRecordIDs)
		builder.Write(sqlshape.Format(" AND %s = ANY($2::uuid[])", definition.RecordExpr))
	}

	for _, filter := range querypage.ComparisonFilters(definition.ViewSchemaID, query.Filters) {
		if err := appendGenericFilter(&builder, &args, definition, filter); err != nil {
			return sqlshape.Fragment{}, nil, err
		}
	}
	pageFields := make(map[string]querypage.Field, len(definition.Fields)+1)
	pageFields["record_id"] = querypage.Field{Expression: definition.RecordExpr, Cast: sqlshape.Literal("uuid")}
	for _, field := range definition.Fields {
		var cast sqlshape.Fragment
		switch field.Kind {
		case FieldKindTimestamp:
			cast = sqlshape.Literal("timestamptz")
		case FieldKindDate:
			cast = sqlshape.Literal("date")
		case FieldKindNumber:
			cast = sqlshape.Literal("numeric")
		case FieldKindBool:
			cast = sqlshape.Literal("boolean")
		}
		pageFields[field.Key] = querypage.ViewField(definition.ViewSchemaID, field.Key, field.Expr, cast)
	}
	for _, fieldKey := range definition.UserFields {
		field := pageFields[fieldKey]
		field.LabelKey = userSQL(querypage.FoldSQL(userNameColumn), field.Expression)
		pageFields[fieldKey] = field
	}
	if err := querypage.AppendWindow(&builder, &args, query.Sort, pageFields, window); err != nil {
		return sqlshape.Fragment{}, nil, err
	}
	return builder.Fragment(), args, nil
}

func appendGenericFilter(builder *sqlshape.Builder, args *[]any, definition Surface, filter viewschema.Filter) error {
	if viewschema.IsFullTextPredicate(filter.FieldKey) {
		sources, err := fullTextSourceExprs(definition.ViewSchemaID, filter.FieldKey, func(key string) (sqlshape.Fragment, bool) {
			field, ok := definition.Field(key)
			return field.Expr, ok
		})
		if err != nil {
			return err
		}
		return appendFullTextFilter(builder, args, sources, filter)
	}
	if viewschema.IsRecordIDPredicate(filter.FieldKey) {
		return appendRecordIDFilter(builder, args, definition.RecordExpr, filter)
	}
	if filter.FieldKey == "note.tags" {
		return appendTagFilter(builder, args, definition.RecordExpr, filter)
	}
	if viewschema.IsRelatedRecordPredicate(filter.FieldKey) {
		references, err := relatedReferenceExprs(definition)
		if err != nil {
			return err
		}
		return appendRelatedRecordFilter(builder, args, definition.RecordExpr, references, filter)
	}
	field, ok := definition.Field(filter.FieldKey)
	if !ok {
		return fmt.Errorf("filter field %q not mapped for %s", filter.FieldKey, definition.ViewSchemaID)
	}
	if field.Kind == FieldKindCollection && strings.HasSuffix(field.Key, ".tags") {
		return appendTagFilter(builder, args, definition.RecordExpr, filter)
	}
	return appendScalarFilter(builder, args, definition.ViewSchemaID, field, filter)
}

// Use the same comparison for generic, Host and Identity readers. The query
// operand carries the key projected by querypage.ComparisonFilters.
func appendScalarFilter(builder *sqlshape.Builder, args *[]any, schemaID string, field Field, filter viewschema.Filter) error {
	contract, ok := viewschema.LookupField(schemaID, field.Key)
	if !ok || !slices.Contains(contract.FilterOps, filter.Op) {
		return fmt.Errorf("filter operator %q not mapped for %s", filter.Op, field.Key)
	}
	if field.Kind == FieldKindText {
		field.Expr = sqlshape.Format("(%s)::text", field.Expr)
		if viewschema.FoldsFilterOperands(field.Key, contract.ReadKind) {
			field.Expr = querypage.FoldSQL(field.Expr)
		}
	}
	switch filter.Op {
	case "eq":
		return appendEqualityFilter(builder, args, field, filter.Arg)
	case "prefix":
		value, _ := filter.Arg["value"].(string)
		builder.Write(sqlshape.Format("\n   AND starts_with(%s, %s)", field.Expr, bind(args, value)))
		return nil
	case "range":
		return appendRangeFilter(builder, args, field, filter.Arg)
	default:
		return fmt.Errorf("unsupported filter operator %q", filter.Op)
	}
}

// relatedReferenceExprs returns the row-local expressions of the surface's
// direct reference fields, which the related-record predicate compares with
// its operand.
func relatedReferenceExprs(definition Surface) ([]sqlshape.Fragment, error) {
	schema, ok := viewschema.Lookup(definition.ViewSchemaID)
	if !ok {
		return nil, fmt.Errorf("related-record filter: unknown view schema %s", definition.ViewSchemaID)
	}
	keys := schema.RelatedReferenceFields()
	references := make([]sqlshape.Fragment, 0, len(keys))
	for _, key := range keys {
		field, ok := definition.Field(key)
		if !ok {
			return nil, fmt.Errorf("related-record filter: reference field %q not mapped for %s", key, definition.ViewSchemaID)
		}
		references = append(references, field.Expr)
	}
	return references, nil
}

// appendRelatedRecordFilter keeps the rows related to one record (Core 01
// REQ-01-709): rows joined to it by an active typed link in either direction,
// and rows whose direct reference field holds it. An operand that is absent,
// deleted, merged away, or in another incident matches nothing, and the four
// cases are indistinguishable.
//
// The link lookup and the operand check name only the operand and the
// statement's incident parameter, never a column of the surface row. They are
// therefore evaluated once for the statement, from the operand's own links,
// and not once for every row of the surface.
func appendRelatedRecordFilter(
	builder *sqlshape.Builder,
	args *[]any,
	recordExpr sqlshape.Fragment,
	references []sqlshape.Fragment,
	filter viewschema.Filter,
) error {
	// Every page statement binds its incident as the first parameter.
	incidentExpr := sqlshape.Literal("$1::uuid")
	value, ok := filter.Arg["value"].(string)
	if filter.Op != "eq" || !ok {
		return fmt.Errorf("related-record filter %q requires eq with one record identifier", filter.FieldKey)
	}
	operand := sqlshape.Format("%s::uuid", bind(args, value))
	// Each alternative is a complete predicate, so every template stays balanced.
	alternatives := []sqlshape.Fragment{sqlshape.Format(`%s IN (
           SELECT rl.dst_record_id FROM active_record_links_v1 rl WHERE rl.incident_id = %s AND rl.src_record_id = %s
           UNION ALL
           SELECT rl.src_record_id FROM active_record_links_v1 rl WHERE rl.incident_id = %s AND rl.dst_record_id = %s)`,
		recordExpr, incidentExpr, operand, incidentExpr, operand)}
	for _, reference := range references {
		alternatives = append(alternatives, sqlshape.Format("(%s)::text = %s::text", reference, operand))
	}
	builder.Write(sqlshape.Format(`
   AND EXISTS (
       SELECT 1
         FROM records operand
        WHERE operand.incident_id = %s
          AND operand.record_id = %s
          AND %s)
   AND (%s)`, incidentExpr, operand, activeOperandSQL(), sqlshape.Join(alternatives, sqlshape.Literal("\n        OR "))))
	return nil
}

// fullTextSourceExprs resolves the source fields of the text predicate
// fieldKey (Core 01 REQ-01-719) to row-local expressions through the
// surface's own field mapping, in declared order.
func fullTextSourceExprs(viewSchemaID string, fieldKey string, fieldExpr func(string) (sqlshape.Fragment, bool)) ([]sqlshape.Fragment, error) {
	keys, ok := viewschema.FullTextSources(fieldKey)
	if !ok {
		return nil, fmt.Errorf("text filter %q declares no source fields", fieldKey)
	}
	sources := make([]sqlshape.Fragment, 0, len(keys))
	for _, key := range keys {
		source, ok := fieldExpr(key)
		if !ok {
			return nil, fmt.Errorf("text filter %q: source field %q not mapped for %s", fieldKey, key, viewSchemaID)
		}
		sources = append(sources, source)
	}
	return sources, nil
}

// appendFullTextFilter keeps the rows whose source fields together hold every
// query token as an exact token (Core 01 REQ-01-042, REQ-01-719). The sources
// are joined by a space with a null source read as empty, split into maximal
// runs of Unicode letters and numbers, and each run is folded as the query's
// tokens were (querypage.FoldSQL); the query holds the unique folded tokens, so
// the row's token set must contain all of them.
func appendFullTextFilter(builder *sqlshape.Builder, args *[]any, sources []sqlshape.Fragment, filter viewschema.Filter) error {
	query, _ := filter.Arg["query"].(string)
	// Replayable token spellings can contain a composed letter whose key
	// includes marks. Recover those keys without splitting them again.
	tokens := strings.Fields(fieldnorm.FoldCase(query))
	if filter.Op != "full_text" || len(tokens) == 0 || len(sources) == 0 {
		return fmt.Errorf("text filter %q requires full_text with at least one token over its source fields", filter.FieldKey)
	}
	texts := make([]sqlshape.Fragment, 0, len(sources))
	for _, source := range sources {
		texts = append(texts, sqlshape.Format("coalesce((%s)::text, '')", source))
	}
	queryTokens := bind(args, tokens)
	separator := bind(args, fieldnorm.TokenSeparatorPattern())
	builder.Write(sqlshape.Format("\n   AND ARRAY(SELECT %s FROM regexp_split_to_table(%s, %s) AS token WHERE token <> '') @> (%s::text[] COLLATE \"C\")",
		querypage.FoldSQL(sqlshape.Literal("token")), sqlshape.Join(texts, sqlshape.Literal("|| ' ' ||")), separator, queryTokens))
	return nil
}

// appendRecordIDFilter keeps the rows whose own record is one of the
// operand's identifiers (Core 01 REQ-01-720). The statement serves only the
// surface's active rows of the addressed incident, so an identifier that is
// absent, deleted, merged away, or in another incident matches nothing, and
// the four cases are indistinguishable.
func appendRecordIDFilter(builder *sqlshape.Builder, args *[]any, recordExpr sqlshape.Fragment, filter viewschema.Filter) error {
	values, _ := filter.Arg["values"].([]any)
	recordIDs := make([]string, 0, len(values))
	for _, value := range values {
		recordID, ok := value.(string)
		if !ok {
			return fmt.Errorf("record-ID filter %q holds a non-text identifier", filter.FieldKey)
		}
		recordIDs = append(recordIDs, recordID)
	}
	if filter.Op != "eq" || len(recordIDs) == 0 {
		return fmt.Errorf("record-ID filter %q requires eq with a set of record identifiers", filter.FieldKey)
	}
	builder.Write(sqlshape.Format("\n   AND (%s) = ANY(%s::uuid[])", recordExpr, bind(args, recordIDs)))
	return nil
}

func appendTagFilter(builder *sqlshape.Builder, args *[]any, recordExpr sqlshape.Fragment, filter viewschema.Filter) error {
	values, _ := filter.Arg["values"].([]any)
	textValues := make([]string, 0, len(values))
	for _, value := range values {
		if text, ok := value.(string); ok {
			textValues = append(textValues, text)
		}
	}
	switch filter.Op {
	case "contains_any":
		builder.Write(sqlshape.Format("\n   AND EXISTS (SELECT 1 FROM active_record_tags_v1 rt WHERE rt.record_id = %s AND rt.normalized_tag_name = ANY(%s::text[]))", recordExpr, bind(args, textValues)))
		return nil
	case "contains_all":
		for _, value := range values {
			builder.Write(sqlshape.Format("\n   AND EXISTS (SELECT 1 FROM active_record_tags_v1 rt WHERE rt.record_id = %s AND rt.normalized_tag_name = %s)", recordExpr, bind(args, value)))
		}
		return nil
	default:
		return fmt.Errorf("tag filter operator %q not mapped", filter.Op)
	}
}

func appendEqualityFilter(builder *sqlshape.Builder, args *[]any, field Field, arg map[string]any) error {
	if value, ok := arg["value"]; ok {
		builder.Write(sqlshape.Literal("\n   AND "))
		if value == nil {
			builder.Write(field.Expr)
			builder.Write(sqlshape.Literal(" IS NULL"))
			return nil
		}
		builder.Write(field.Expr)
		builder.Write(sqlshape.Literal(" = "))
		builder.Write(bindWithFieldCast(args, value, field))
		return nil
	}
	values, _ := arg["values"].([]any)
	builder.Write(sqlshape.Literal("\n   AND ("))
	for index, value := range values {
		if index > 0 {
			builder.Write(sqlshape.Literal(" OR "))
		}
		builder.Write(field.Expr)
		builder.Write(sqlshape.Literal(" = "))
		builder.Write(bindWithFieldCast(args, value, field))
	}
	builder.Write(sqlshape.Literal(")"))
	return nil
}

func appendRangeFilter(builder *sqlshape.Builder, args *[]any, field Field, arg map[string]any) error {
	for _, bound := range []struct {
		key string
		op  sqlshape.Fragment
	}{
		{key: "gt", op: sqlshape.Literal(">")},
		{key: "gte", op: sqlshape.Literal(">=")},
		{key: "lt", op: sqlshape.Literal("<")},
		{key: "lte", op: sqlshape.Literal("<=")},
	} {
		value, ok := arg[bound.key]
		if !ok {
			continue
		}
		builder.Write(sqlshape.Literal("\n   AND "))
		builder.Write(field.Expr)
		builder.Write(sqlshape.Literal(" "))
		builder.Write(bound.op)
		builder.Write(sqlshape.Literal(" "))
		builder.Write(bindWithFieldCast(args, value, field))
	}
	return nil
}

func bind(args *[]any, value any) sqlshape.Fragment {
	*args = append(*args, value)
	return sqlshape.Parameter(len(*args))
}

func bindWithFieldCast(args *[]any, value any, field Field) sqlshape.Fragment {
	placeholder := bind(args, value)
	switch field.Kind {
	case FieldKindTimestamp:
		return sqlshape.Concat(placeholder, sqlshape.Literal("::timestamptz"))
	case FieldKindDate:
		return sqlshape.Concat(placeholder, sqlshape.Literal("::date"))
	default:
		return placeholder
	}
}

// rowValueCount is the number of columns writeSelectList produces.
func rowValueCount(definition Surface) int {
	return len(definition.Fields) + 2 + len(definition.ReferenceFields) + len(definition.UserFields)
}

// writeSelectList writes the columns of every row statement: the record
// identifier, its version, one value for each field, one reference-member
// object for each reference field, then one display name for each user field.
// The page statement and the single-row load share it, so a row reads the same
// from either.
func writeSelectList(builder *sqlshape.Builder, definition Surface) error {
	builder.Write(definition.RecordExpr)
	builder.Write(sqlshape.Literal(", r.row_version"))
	for _, field := range definition.Fields {
		builder.Write(sqlshape.Literal(", "))
		builder.Write(field.Expr)
	}
	for _, fieldKey := range definition.ReferenceFields {
		field, ok := definition.Field(fieldKey)
		if !ok {
			return fmt.Errorf("reference field %q not mapped for %s", fieldKey, definition.ViewSchemaID)
		}
		builder.Write(sqlshape.Literal(", "))
		builder.Write(referenceMembersSQL(field.Expr, definition.IncidentExpr))
	}
	for _, fieldKey := range definition.UserFields {
		field, ok := definition.Field(fieldKey)
		if !ok {
			return fmt.Errorf("user field %q not mapped for %s", fieldKey, definition.ViewSchemaID)
		}
		builder.Write(sqlshape.Literal(", "))
		builder.Write(userSQL(userNameColumn, field.Expr))
	}
	return nil
}

// activeOperandSQL holds for the record aliased operand when it is neither
// deleted nor merged away. The related-record filter and the reference
// members share it, so a cell never offers a record its own filter would not
// match.
func activeOperandSQL() sqlshape.Fragment {
	return sqlshape.Literal(`operand.deleted_at IS NULL
          AND NOT EXISTS (SELECT 1 FROM host_grid_projection merged WHERE merged.record_id = operand.record_id AND merged.host_state = 'merged')
          AND NOT EXISTS (SELECT 1 FROM identity_grid_projection merged WHERE merged.record_id = operand.record_id AND merged.identity_state = 'merged')`)
}

// referenceMembersSQL renders, as one JSON object, the label and base surface
// of the record that a single reference field names (Core 01 REQ-01-615a). It
// is NULL unless that record is active, belongs to the row's incident, and
// has a base surface, so an absent, deleted, merged, or foreign target reads
// the same: the cell carries neither member.
func referenceMembersSQL(reference, incident sqlshape.Fragment) sqlshape.Fragment {
	return sqlshape.Format(`(SELECT %s
       %s
      WHERE operand.incident_id = %s
        AND operand.record_id = (%s)::uuid
        AND %s)`,
		referenceMembersObjectSQL(), referenceMembersFromSQL(), incident, reference, referenceMembersActiveSQL())
}

// referenceMembersObjectSQL, referenceMembersFromSQL and
// referenceMembersActiveSQL are the three parts every reader of reference
// members shares: the object, its source, and the active-target test.
func referenceMembersObjectSQL() sqlshape.Fragment {
	return sqlshape.Format(`jsonb_build_object('display_text', %s, 'view_schema_id', surface.view_schema_id)`,
		recordSummaryLabelSQL(sqlshape.Literal("operand.record_id"), sqlshape.Literal("operand.record_type")))
}

func referenceMembersFromSQL() sqlshape.Fragment {
	return sqlshape.Format(`FROM records operand
       CROSS JOIN LATERAL (SELECT %s AS view_schema_id) surface`,
		recordBaseSurfaceSQL(sqlshape.Literal("operand.record_id"), sqlshape.Literal("operand.record_type")))
}

func referenceMembersActiveSQL() sqlshape.Fragment {
	return sqlshape.Format(`%s
        AND surface.view_schema_id IS NOT NULL`, activeOperandSQL())
}

// ReferenceMembersTx reads the reference members of the given records of one
// incident inside a source transaction, for an owner that builds its row from
// source state. It applies the same object, source and active-target test as
// the compiled plans, so such a row carries the cells a page would.
func ReferenceMembersTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordIDs []uuid.UUID) (map[uuid.UUID]map[string]any, error) {
	members := make(map[uuid.UUID]map[string]any, len(recordIDs))
	if len(recordIDs) == 0 {
		return members, nil
	}
	query := sqlshape.Format(`SELECT operand.record_id, %s
       %s
      WHERE operand.incident_id = $1
        AND operand.record_id = ANY($2::uuid[])
        AND %s`, referenceMembersObjectSQL(), referenceMembersFromSQL(), referenceMembersActiveSQL())
	rows, err := tx.Query(ctx, sqlshape.Text(query), incidentID, recordIDs)
	if err != nil {
		return nil, fmt.Errorf("query reference members: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var recordID uuid.UUID
		var object any
		if err := rows.Scan(&recordID, &object); err != nil {
			return nil, fmt.Errorf("scan reference members: %w", err)
		}
		decoded, err := referenceMembers(object)
		if err != nil {
			return nil, fmt.Errorf("reference members of %s: %w", recordID, err)
		}
		members[recordID] = decoded
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate reference members: %w", err)
	}
	return members, nil
}

// referenceMembers reads the object referenceMembersSQL produced. A NULL
// yields no member.
func referenceMembers(value any) (map[string]any, error) {
	var decoded map[string]any
	switch typed := value.(type) {
	case nil:
		return nil, nil
	case map[string]any:
		decoded = typed
	case []byte:
		if err := json.Unmarshal(typed, &decoded); err != nil {
			return nil, err
		}
	case string:
		if err := json.Unmarshal([]byte(typed), &decoded); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("unexpected value %T", value)
	}
	members := make(map[string]any, 2)
	for _, member := range []string{"display_text", "view_schema_id"} {
		text, ok := decoded[member].(string)
		if !ok || text == "" {
			return nil, fmt.Errorf("member %s is missing", member)
		}
		members[member] = text
	}
	return members, nil
}

func BuildRow(definition Surface, values []any) (map[string]any, error) {
	recordID, err := uuidValue(values[0])
	if err != nil {
		return nil, err
	}
	cells := make(map[string]any, len(definition.Fields))
	fieldValues := make(map[string]any, len(definition.Fields))
	if len(values) != rowValueCount(definition) {
		return nil, fmt.Errorf("query workbook rows: unexpected value count %d", len(values))
	}
	for index, field := range definition.Fields {
		value := genericCellValue(field, values[index+2])
		fieldValues[field.Key] = value
		cells[field.Key] = map[string]any{"value": value}
	}
	for index, fieldKey := range definition.ReferenceFields {
		members, err := referenceMembers(values[len(definition.Fields)+2+index])
		if err != nil {
			return nil, fmt.Errorf("query workbook rows: reference members of %s: %w", fieldKey, err)
		}
		cell := cells[fieldKey].(map[string]any)
		for member, value := range members {
			cell[member] = value
		}
	}
	for index, fieldKey := range definition.UserFields {
		name := values[len(definition.Fields)+2+len(definition.ReferenceFields)+index]
		if err := AttachUserName(cells[fieldKey].(map[string]any), name); err != nil {
			return nil, fmt.Errorf("query workbook rows: user field %s: %w", fieldKey, err)
		}
	}
	row := map[string]any{
		"record_id":   recordID.String(),
		"row_version": values[1],
		"cells":       cells,
	}
	if len(definition.GroupingFields) > 0 {
		groupValues := make(map[string]any, len(definition.GroupingFields))
		for _, fieldKey := range definition.GroupingFields {
			groupValues[fieldKey] = fieldValues[fieldKey]
		}
		row["group_values"] = groupValues
	}
	return row, nil
}

func uuidValue(value any) (uuid.UUID, error) {
	switch typed := value.(type) {
	case uuid.UUID:
		return typed, nil
	case string:
		parsed, err := uuid.Parse(typed)
		if err != nil {
			return uuid.UUID{}, fmt.Errorf("query workbook rows: invalid record_id %q", typed)
		}
		return parsed, nil
	case []byte:
		if len(typed) == 16 {
			parsed, err := uuid.FromBytes(typed)
			if err != nil {
				return uuid.UUID{}, fmt.Errorf("query workbook rows: invalid binary record_id: %w", err)
			}
			return parsed, nil
		}
		parsed, err := uuid.Parse(string(typed))
		if err != nil {
			return uuid.UUID{}, fmt.Errorf("query workbook rows: invalid record_id bytes")
		}
		return parsed, nil
	case [16]byte:
		return uuid.UUID(typed), nil
	default:
		return uuid.UUID{}, fmt.Errorf("query workbook rows: record_id was %T", value)
	}
}

func genericCellValue(field Field, value any) any {
	if field.Kind == FieldKindCollection {
		if value != nil {
			if items, ok := collectionvalue.DecodeItems(value); ok {
				return collectionvalue.New(field.Ordered, items)
			}
		}
		return collectionvalue.New(field.Ordered, nil)
	}
	if value == nil {
		return nil
	}
	switch typed := value.(type) {
	case time.Time:
		if field.Kind == FieldKindDate {
			return typed.UTC().Format("2006-01-02")
		}
		return typed.UTC().Format(time.RFC3339Nano)
	case uuid.UUID:
		return typed.String()
	case []byte:
		if field.Kind == FieldKindText && len(typed) == 16 {
			if parsed, err := uuid.FromBytes(typed); err == nil {
				return parsed.String()
			}
		}
		return string(typed)
	case [16]byte:
		if field.Kind == FieldKindText {
			return uuid.UUID(typed).String()
		}
		return typed
	default:
		return typed
	}
}
