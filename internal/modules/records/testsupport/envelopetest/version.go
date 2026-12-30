package envelopetest

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/fixturesql"
)

// Advance describes a later version of one envelope, as a production write
// would leave it.
type Advance struct {
	RecordID uuid.UUID
	// RowVersion, when positive, raises row_version to at least this value. The
	// zero value moves it to the next version.
	RowVersion int64
	// At becomes updated_at. The zero value uses the database clock. An instant
	// before the record's creation moves the creation there too, so the clocks
	// stay in order.
	At time.Time
	// KeepClock leaves updated_at as it is. It excludes At.
	KeepClock bool
	// UpdatedBy, when set, becomes the last writer.
	UpdatedBy uuid.UUID
}

// AdvanceRecord writes a later version of one envelope. The Host/Identity
// source mirror follows in the same transaction.
func AdvanceRecord(t testing.TB, db any, advance Advance) {
	t.Helper()
	if advance.KeepClock && !advance.At.IsZero() {
		t.Fatalf("advance record fixture: At and KeepClock are exclusive")
	}
	var updatedBy any
	if advance.UpdatedBy != uuid.Nil {
		updatedBy = advance.UpdatedBy
	}
	changeAndMirror(t, db, "advance record fixture", advance.RecordID, sqlshape.Command(`
WITH instant AS (
    SELECT CASE WHEN $5::boolean THEN updated_at
                ELSE COALESCE($3::timestamptz, clock_timestamp())
           END AS at
      FROM records
     WHERE record_id = $1
)
UPDATE records
   SET row_version = CASE WHEN $2::bigint > 0 THEN GREATEST(row_version, $2::bigint) ELSE row_version + 1 END,
       created_at = LEAST(created_at, instant.at),
       updated_at = instant.at,
       updated_by_user_id = COALESCE($4::uuid, updated_by_user_id)
  FROM instant
 WHERE record_id = $1
`), advance.RecordID, advance.RowVersion, orDefault(advance.At), updatedBy, advance.KeepClock)
}

// SetRowVersion sets an envelope's version, up or down, and leaves its clocks.
// The Host/Identity source mirror follows in the same transaction.
func SetRowVersion(t testing.TB, db any, recordID uuid.UUID, rowVersion int64) {
	t.Helper()
	changeAndMirror(t, db, "set record fixture version", recordID, sqlshape.Command(`
UPDATE records SET row_version = $2 WHERE record_id = $1
`), recordID, rowVersion)
}

// SetClock makes an envelope created and last updated at one instant. The
// Host/Identity source mirror follows in the same transaction.
func SetClock(t testing.TB, db any, recordID uuid.UUID, at time.Time) {
	t.Helper()
	changeAndMirror(t, db, "set record fixture clock", recordID, sqlshape.Command(`
UPDATE records SET created_at = $2, updated_at = $2 WHERE record_id = $1
`), recordID, at)
}

func changeAndMirror(t testing.TB, db any, what string, recordID uuid.UUID, statement sqlshape.Statement, args ...any) {
	t.Helper()
	if err := fixturesql.InTransaction(db, func(tx any) error {
		fixturesql.Change(t, tx, what, statement, args...)
		return mirrorEnvelope(tx, recordID)
	}); err != nil {
		t.Fatalf("%s: %v", what, err)
	}
}
