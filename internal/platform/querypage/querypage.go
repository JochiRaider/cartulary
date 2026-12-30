package querypage

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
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
	// LabelKey is the folded label a user field orders by before its value
	// (Core 01 REQ-01-725). Other fields order by their value alone.
	LabelKey sqlshape.Fragment
}

func (f Field) key(value sqlshape.Fragment) sqlshape.Fragment {
	if f.Key != nil {
		return f.Key(value)
	}
	return value
}

// foldedText is the ordering key of text (REQ-01-488).
func foldedText(value sqlshape.Fragment) sqlshape.Fragment {
	return FoldSQL(sqlshape.Format("(%s)::text", value))
}

// term is one ordering expression, with the key a cursor position has under
// the same ordering. A sort entry orders by one term, or by two when its
// field has a label.
type term struct {
	expression sqlshape.Fragment
	key        func(sqlshape.Fragment) sqlshape.Fragment
	descending bool
}

func (f Field) terms(descending bool) []term {
	value := term{expression: f.key(f.Expression), key: f.key, descending: descending}
	if f.LabelKey.Empty() {
		return []term{value}
	}
	return []term{{expression: f.LabelKey, key: foldedText, descending: descending}, value}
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
		f.Key = foldedText
	case viewschema.ReadKindUser:
		f.Cast = sqlshape.Literal("uuid")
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
	terms := make([]term, 0, len(order))
	for _, entry := range order {
		field, ok := fields[entry.FieldKey]
		if !ok {
			return fmt.Errorf("query sort field %q not mapped", entry.FieldKey)
		}
		terms = append(terms, field.terms(entry.Direction == "desc")...)
	}
	for i, term := range terms {
		if i > 0 {
			builder.Write(sqlshape.Literal(", "))
		}
		builder.Write(term.expression)
		if term.descending != window.Before {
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
	values := make([]any, 0, len(sort))
	terms := make([]term, 0, len(sort))
	placeholders := make([]sqlshape.Fragment, 0, len(sort))
	for _, entry := range sort {
		field, ok := fields[entry.FieldKey]
		if !ok || field.Expression.Empty() {
			return fmt.Errorf("query page sort field %q not mapped", entry.FieldKey)
		}
		encoded, ok := position[entry.FieldKey]
		if !ok {
			return fmt.Errorf("%w: missing sort field %q", ErrInvalidPosition, entry.FieldKey)
		}
		fieldTerms := field.terms(entry.Direction == "desc")
		fieldValues, err := decodePosition(encoded, len(fieldTerms))
		if err != nil {
			return fmt.Errorf("%w: field %q: %v", ErrInvalidPosition, entry.FieldKey, err)
		}
		for index, term := range fieldTerms {
			*args = append(*args, fieldValues[index])
			placeholder := sqlshape.Parameter(len(*args))
			if index == len(fieldTerms)-1 && !field.Cast.Empty() {
				placeholder = sqlshape.Concat(placeholder, sqlshape.Literal("::"), field.Cast)
			}
			placeholders = append(placeholders, term.key(placeholder))
		}
		terms = append(terms, fieldTerms...)
		values = append(values, fieldValues...)
	}

	builder.Write(sqlshape.Literal("\n   AND ("))
	wroteBranch := false
	for index, term := range terms {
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
			builder.Write(terms[previous].expression)
			builder.Write(sqlshape.Literal(" IS NOT DISTINCT FROM "))
			builder.Write(placeholders[previous])
		}
		if index > 0 {
			builder.Write(sqlshape.Literal(" AND "))
		}
		expr := term.expression
		builder.Write(sqlshape.Literal("("))
		builder.Write(expr)
		if values[index] == nil {
			builder.Write(sqlshape.Literal(" IS NOT NULL"))
		} else {
			if term.descending != before {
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

// decodePosition reads one sort entry's position: its value, or, for a field
// with a label, the pair PositionForRow writes. A null stands for every term.
func decodePosition(encoded string, terms int) ([]any, error) {
	decoder := json.NewDecoder(strings.NewReader(encoded))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if terms == 1 {
		return []any{value}, nil
	}
	if value == nil {
		return make([]any, terms), nil
	}
	pair, ok := value.([]any)
	if !ok || len(pair) != terms || slices.Contains(pair, nil) {
		return nil, fmt.Errorf("want a label and a value, got %s", encoded)
	}
	return pair, nil
}

func AppendLimit(builder *sqlshape.Builder, args *[]any, limit int) error {
	if limit < 1 {
		return fmt.Errorf("query page limit must be positive")
	}
	*args = append(*args, limit+1)
	builder.Write(sqlshape.Format(" LIMIT %s", sqlshape.Parameter(len(*args))))
	return nil
}
