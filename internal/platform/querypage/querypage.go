package querypage

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

var ErrInvalidPosition = errors.New("invalid query page position")

// Window is the validated database retrieval window derived from an opaque
// workbook cursor. Position values retain the cursor's canonical JSON scalar
// encoding so providers can bind them using their storage field types.
type Window struct {
	Limit    int
	Position map[string]string
	// TargetRecordIDs and Before are private bounded locator selections. They
	// are never admitted from an ordinary public query request.
	TargetRecordIDs []string
	Before          bool
}

type Result struct {
	Rows    []map[string]any
	HasMore bool
}

type Field struct {
	Expression sqlshape.Fragment
	Cast       sqlshape.Fragment
	Key        func(sqlshape.Fragment) sqlshape.Fragment
}

func (f Field) key(value sqlshape.Fragment) sqlshape.Fragment {
	if f.Key != nil {
		return f.Key(value)
	}
	return value
}

// ViewField projects the ordering declared by the schema. Keys accept both
// database columns and cursor display values, preserving NULL on both sides.
func ViewField(schemaID, name string, expression, cast sqlshape.Fragment) Field {
	f := Field{Expression: expression, Cast: cast}
	if name == "record_id" {
		return f
	}
	contract, ok := viewschema.LookupField(schemaID, name)
	if !ok {
		return f
	}
	switch contract.ReadKind {
	case "text":
		f.Key = func(value sqlshape.Fragment) sqlshape.Fragment {
			return FoldSQL(sqlshape.Format("(%s)::text", value))
		}
	case "enum":
		f.Key = func(value sqlshape.Fragment) sqlshape.Fragment {
			var builder sqlshape.Builder
			builder.Write(sqlshape.Format("CASE (%s)::text", value))
			for i, token := range contract.EnumValues {
				builder.Write(sqlshape.Format("WHEN %s THEN %s", sqlshape.Quote(token), sqlshape.Number(i)))
			}
			builder.Write(sqlshape.Literal("END"))
			return builder.Fragment()
		}
	}
	return f
}

// AppendWindow uses one comparator for ORDER BY, continuation and Locate.
func AppendWindow(builder *sqlshape.Builder, args *[]any, order []viewschema.SortEntry, fields map[string]Field, window Window) error {
	if err := appendKeyset(builder, args, order, fields, window.Position, window.Before); err != nil {
		return err
	}
	builder.Write(sqlshape.Literal(" ORDER BY "))
	for i, entry := range order {
		field, ok := fields[entry.FieldKey]
		if !ok {
			return fmt.Errorf("query sort field %q not mapped", entry.FieldKey)
		}
		if i > 0 {
			builder.Write(sqlshape.Literal(", "))
		}
		builder.Write(field.key(field.Expression))
		if (entry.Direction == "desc") != window.Before {
			builder.Write(sqlshape.Literal(" DESC"))
		} else {
			builder.Write(sqlshape.Literal(" ASC"))
		}
		if window.Before {
			builder.Write(sqlshape.Literal(" NULLS FIRST"))
		} else {
			builder.Write(sqlshape.Literal(" NULLS LAST"))
		}
	}
	return AppendLimit(builder, args, window.Limit)
}

func Finish(rows []map[string]any, limit int) Result {
	if limit < 1 || len(rows) <= limit {
		return Result{Rows: rows, HasMore: false}
	}
	return Result{Rows: rows[:limit], HasMore: true}
}

func AppendKeyset(builder *sqlshape.Builder, args *[]any, sort []viewschema.SortEntry, fields map[string]Field, position map[string]string) error {
	return appendKeyset(builder, args, sort, fields, position, false)
}

// AppendBefore selects positions strictly before the boundary in the ordinary
// NULLS LAST comparator. Callers reverse ORDER BY with NULLS FIRST.
func AppendBefore(builder *sqlshape.Builder, args *[]any, sort []viewschema.SortEntry, fields map[string]Field, position map[string]string) error {
	return appendKeyset(builder, args, sort, fields, position, true)
}

func appendKeyset(builder *sqlshape.Builder, args *[]any, sort []viewschema.SortEntry, fields map[string]Field, position map[string]string, before bool) error {
	if len(position) == 0 {
		return nil
	}
	values := make([]any, len(sort))
	expressions := make([]sqlshape.Fragment, len(sort))
	placeholders := make([]sqlshape.Fragment, len(sort))
	for index, entry := range sort {
		field, ok := fields[entry.FieldKey]
		if !ok || field.Expression.Empty() {
			return fmt.Errorf("query page sort field %q not mapped", entry.FieldKey)
		}
		encoded, ok := position[entry.FieldKey]
		if !ok {
			return fmt.Errorf("%w: missing sort field %q", ErrInvalidPosition, entry.FieldKey)
		}
		decoder := json.NewDecoder(strings.NewReader(encoded))
		decoder.UseNumber()
		if err := decoder.Decode(&values[index]); err != nil {
			return fmt.Errorf("%w: field %q: %v", ErrInvalidPosition, entry.FieldKey, err)
		}
		*args = append(*args, values[index])
		placeholders[index] = sqlshape.Parameter(len(*args))
		if !field.Cast.Empty() {
			placeholders[index] = sqlshape.Concat(placeholders[index], sqlshape.Literal("::"), field.Cast)
		}
		expressions[index] = field.key(field.Expression)
		placeholders[index] = field.key(placeholders[index])
	}

	builder.Write(sqlshape.Literal("\n   AND ("))
	wroteBranch := false
	for index, entry := range sort {
		if values[index] == nil && !before {
			continue
		}
		if wroteBranch {
			builder.Write(sqlshape.Literal(" OR "))
		}
		builder.Write(sqlshape.Literal("("))
		for previous := 0; previous < index; previous++ {
			if previous > 0 {
				builder.Write(sqlshape.Literal(" AND "))
			}
			builder.Write(expressions[previous])
			builder.Write(sqlshape.Literal(" IS NOT DISTINCT FROM "))
			builder.Write(placeholders[previous])
		}
		if index > 0 {
			builder.Write(sqlshape.Literal(" AND "))
		}
		expr := expressions[index]
		builder.Write(sqlshape.Literal("("))
		builder.Write(expr)
		if values[index] == nil {
			builder.Write(sqlshape.Literal(" IS NOT NULL"))
		} else {
			if (entry.Direction == "desc") != before {
				builder.Write(sqlshape.Literal(" < "))
			} else {
				builder.Write(sqlshape.Literal(" > "))
			}
			builder.Write(placeholders[index])
			if !before {
				builder.Write(sqlshape.Format(" OR %s IS NULL", expr))
			}
		}
		builder.Write(sqlshape.Literal(")"))
		builder.Write(sqlshape.Literal(")"))
		wroteBranch = true
	}
	if !wroteBranch {
		builder.Write(sqlshape.Literal("FALSE"))
	}
	builder.Write(sqlshape.Literal(")"))
	return nil
}

func AppendLimit(builder *sqlshape.Builder, args *[]any, limit int) error {
	if limit < 1 {
		return fmt.Errorf("query page limit must be positive")
	}
	*args = append(*args, limit+1)
	builder.Write(sqlshape.Format(" LIMIT %s", sqlshape.Parameter(len(*args))))
	return nil
}
