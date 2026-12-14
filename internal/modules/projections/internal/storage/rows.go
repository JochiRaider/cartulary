package storage

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

// projectionRowColumns turns a set of rows into the parameters of a
// one-statement write: one array per column of the row arguments. It returns
// nil for an empty set.
func projectionRowColumns[Input any](inputs []Input, rowArguments func(Input) ([]any, error), label string) ([]any, error) {
	if len(inputs) == 0 {
		return nil, nil
	}
	var columns [][]any
	for index, input := range inputs {
		arguments, err := rowArguments(input)
		if err != nil {
			return nil, err
		}
		if columns == nil {
			columns = make([][]any, len(arguments))
			for column := range columns {
				columns[column] = make([]any, len(inputs))
			}
		}
		if len(arguments) != len(columns) {
			return nil, fmt.Errorf("upsert %s projection rows: row %d has %d columns, want %d", label, index+1, len(arguments), len(columns))
		}
		for column, value := range arguments {
			columns[column][index] = value
		}
	}
	parameters := make([]any, len(columns))
	for column := range columns {
		parameters[column] = columns[column]
	}
	return parameters, nil
}

// projectionRowsWritten checks that a one-statement upsert wrote every row.
func projectionRowsWritten(tag pgconn.CommandTag, err error, rows int, label string) error {
	if err != nil {
		return fmt.Errorf("upsert %s projection rows: %w", label, err)
	}
	if tag.RowsAffected() != int64(rows) {
		return fmt.Errorf("upsert %s projection rows: wrote %d of %d", label, tag.RowsAffected(), rows)
	}
	return nil
}
