package rollback

import (
	"database/sql"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

// sourceReader reads the typed members of a retained source that its owner's
// admission accepted. Admission settles which members a source has and of
// which type, so the reader repairs nothing: a member that is missing or of
// another type refuses the value.
type sourceReader struct {
	source map[string]any
	err    error
}

func (r *sourceReader) text(member string) *string {
	raw, present := r.source[member]
	text, isText := raw.(string)
	if !present || (raw != nil && !isText) {
		r.err = rollbackcontract.ErrTargetNotReversible
		return nil
	}
	if raw == nil {
		return nil
	}
	return &text
}

func (r *sourceReader) uuid(member string) *uuid.UUID {
	text := r.text(member)
	if text == nil {
		return nil
	}
	parsed, err := uuid.Parse(*text)
	if err != nil {
		r.err = rollbackcontract.ErrTargetNotReversible
		return nil
	}
	return &parsed
}

func (r *sourceReader) time(member string) *time.Time {
	text := r.text(member)
	if text == nil {
		return nil
	}
	parsed, err := time.Parse(time.RFC3339Nano, *text)
	if err != nil {
		r.err = rollbackcontract.ErrTargetNotReversible
		return nil
	}
	utc := parsed.UTC()
	return &utc
}

func nullableSQLString(value *string) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *value, Valid: true}
}

func nullableSQLTime(value *time.Time) sql.NullTime {
	if value == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: value.UTC(), Valid: true}
}

func nullableSQLUUID(value *uuid.UUID) sql.NullString {
	if value == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: value.String(), Valid: true}
}
