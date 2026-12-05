package projection

import (
	"reflect"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
)

// TestProjectionSourceFollowsRegistry pins the projection source to the
// registry. The statement names each source column in registry order between
// the row version and the envelope clock, and scanProjectionInput scans column
// N into the ProjectionInput field named after that column (display_name into
// DisplayName). ProjectionInput holds no Party value outside the registry.
func TestProjectionSourceFollowsRegistry(t *testing.T) {
	t.Parallel()
	fields := policy.Fields()
	qualified := make([]string, 0, len(fields))
	for _, column := range policy.SourceColumns() {
		qualified = append(qualified, "p."+column)
	}
	want := "SELECT p.record_id, p.incident_id, r.row_version, " + strings.Join(qualified, ", ") + ", r.updated_at FROM parties p"
	if got := strings.Join(strings.Fields(partyProjectionSourceSQL), " "); !strings.Contains(got, want) {
		t.Fatalf("projection source does not name the registry columns in order:\n got %s\nwant %s", got, want)
	}

	input, err := scanProjectionInput(columnNameScanner{})
	if err != nil {
		t.Fatalf("scan projection input: %v", err)
	}
	value := reflect.ValueOf(input)
	stringFields := 0
	for index := range value.NumField() {
		if value.Field(index).Type() == reflect.TypeFor[*string]() {
			stringFields++
		}
	}
	if stringFields != len(fields) {
		t.Fatalf("ProjectionInput holds %d Party values for %d registry fields", stringFields, len(fields))
	}
	for _, field := range fields {
		name := exportedName(field.SourceColumn)
		got, ok := value.FieldByName(name).Interface().(*string)
		if !ok || got == nil || *got != field.SourceColumn {
			t.Errorf("ProjectionInput.%s does not receive column %s", name, field.SourceColumn)
		}
	}
}

// columnNameScanner writes, into the Nth Party value target, the Nth registry
// source column's name.
type columnNameScanner struct{}

func (columnNameScanner) Scan(targets ...any) error {
	columns := policy.SourceColumns()
	position := 0
	for _, target := range targets {
		if pointer, ok := target.(**string); ok {
			column := columns[position]
			*pointer = &column
			position++
		}
	}
	return nil
}

func exportedName(column string) string {
	var name strings.Builder
	for _, part := range strings.Split(column, "_") {
		name.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return name.String()
}
