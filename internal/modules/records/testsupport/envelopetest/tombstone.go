package envelopetest

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/testutil/fixturesql"
)

// Tombstone describes a SQL soft delete for fixtures that bypass the
// production delete command.
type Tombstone struct {
	RecordID  uuid.UUID
	DeletedBy uuid.UUID
	// At is the deletion instant. The zero value uses the database clock.
	At time.Time
	// AtLastUpdate deletes at the record's current updated_at, leaving the
	// envelope clocks and version unchanged. It suits synthetic barrier
	// tombstones that a fixture later undoes. It excludes At.
	AtLastUpdate bool
	// RowVersion, when positive, raises row_version to at least this value,
	// as a production delete advances it.
	RowVersion int64
}

// The deletion instant is read once. Every later write only raises updated_at,
// so created_at <= deleted_at <= updated_at holds between the statements too.
var readTombstoneInstantStatement = sqlshape.Command(`
SELECT CASE WHEN $2::boolean THEN updated_at
            ELSE COALESCE($3::timestamptz, clock_timestamp())
       END,
       created_at
  FROM records
 WHERE record_id = $1
`)

// Envelope clock and version columns are written only when they change, so a
// tombstone at the last update leaves every mirror-checked column untouched.
// One statement writes both: the deferred Entities trigger compares the source row
// with the envelope as each update left it, not only as the last one did.
var advanceTombstoneStatement = sqlshape.Command(`
UPDATE records
   SET updated_at = GREATEST(updated_at, $2::timestamptz),
       row_version = GREATEST(row_version, $3::bigint)
 WHERE record_id = $1
   AND (updated_at < $2::timestamptz OR row_version < $3::bigint)
`)

var setTombstoneStatement = sqlshape.Command(`
UPDATE records
   SET deleted_at = $2,
       deleted_by_user_id = $3
 WHERE record_id = $1
`)

// The Host and Identity source rows mirror their Records envelope; the
// deferred Entities triggers reject any committed difference.
var envelopeMirrorStatements = []sqlshape.Statement{
	sqlshape.Command(`
UPDATE hosts AS source
   SET row_version = envelope.row_version,
       created_at = envelope.created_at,
       updated_at = envelope.updated_at,
       created_by_user_id = envelope.created_by_user_id,
       updated_by_user_id = envelope.updated_by_user_id
  FROM records AS envelope
 WHERE source.record_id = envelope.record_id
   AND envelope.record_id = $1
   AND (source.row_version, source.created_at, source.updated_at,
        source.created_by_user_id, source.updated_by_user_id)
       IS DISTINCT FROM
       (envelope.row_version, envelope.created_at, envelope.updated_at,
        envelope.created_by_user_id, envelope.updated_by_user_id)
`),
	sqlshape.Command(`
UPDATE identities AS source
   SET row_version = envelope.row_version,
       created_at = envelope.created_at,
       updated_at = envelope.updated_at,
       created_by_user_id = envelope.created_by_user_id,
       updated_by_user_id = envelope.updated_by_user_id
  FROM records AS envelope
 WHERE source.record_id = envelope.record_id
   AND envelope.record_id = $1
   AND (source.row_version, source.created_at, source.updated_at,
        source.created_by_user_id, source.updated_by_user_id)
       IS DISTINCT FROM
       (envelope.row_version, envelope.created_at, envelope.updated_at,
        envelope.created_by_user_id, envelope.updated_by_user_id)
`),
}

// SoftDeleteRecord tombstones one Records row without leaving an illegal
// envelope (Core 01 REQ-01-651: created_at <= deleted_at <= updated_at), at
// commit or between its statements. updated_at advances to the deletion
// instant only when it is earlier, and row_version only when the Tombstone
// asks. The Host/Identity source mirror follows the envelope in the same
// transaction, touching only mirror rows that differ; a caller-supplied pgx.Tx
// or *sql.Tx is used as that transaction. A missing record, or a deletion
// instant before the record's creation, fails the test.
func SoftDeleteRecord(t testing.TB, db any, tombstone Tombstone) {
	t.Helper()
	if tombstone.AtLastUpdate && !tombstone.At.IsZero() {
		t.Fatalf("soft-delete record fixture: At and AtLastUpdate are exclusive")
	}
	var requested any
	if !tombstone.At.IsZero() {
		requested = tombstone.At
	}
	err := fixturesql.InTransaction(db, func(tx any) error {
		var at, createdAt time.Time
		if err := fixturesql.QueryRow(tx, readTombstoneInstantStatement, []any{tombstone.RecordID, tombstone.AtLastUpdate, requested}, &at, &createdAt); err != nil {
			if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("record %s is missing", tombstone.RecordID)
			}
			return err
		}
		if at.Before(createdAt) {
			return fmt.Errorf("record %s was created after the deletion instant", tombstone.RecordID)
		}
		if _, err := fixturesql.Exec(tx, advanceTombstoneStatement, tombstone.RecordID, at, tombstone.RowVersion); err != nil {
			return err
		}
		if _, err := fixturesql.Exec(tx, setTombstoneStatement, tombstone.RecordID, at, tombstone.DeletedBy); err != nil {
			return err
		}
		return mirrorEnvelope(tx, tombstone.RecordID)
	})
	if err != nil {
		t.Fatalf("soft-delete record fixture: %v", err)
	}
}

// RestoreRecord clears a tombstone and nothing else: the clocks and the version
// stay as the delete left them, unlike a production restore.
func RestoreRecord(t testing.TB, db any, recordID uuid.UUID) {
	t.Helper()
	fixturesql.Change(t, db, "restore record fixture", sqlshape.Command(`
UPDATE records
   SET deleted_at = NULL,
       deleted_by_user_id = NULL
 WHERE record_id = $1
`), recordID)
}

// DeleteAsNextVersion tombstones an envelope and moves it to its next version,
// both by one actor, as the delete command leaves it. A zero instant is the
// database clock.
func DeleteAsNextVersion(t testing.TB, db any, recordID, actorUserID uuid.UUID, at time.Time) {
	t.Helper()
	changeAndMirror(t, db, "delete record fixture as next version", recordID, sqlshape.Command(`
WITH instant AS (
    SELECT COALESCE($3::timestamptz, clock_timestamp()) AS at
)
UPDATE records
   SET row_version = row_version + 1,
       created_at = LEAST(created_at, instant.at),
       updated_at = instant.at,
       updated_by_user_id = $2,
       deleted_at = instant.at,
       deleted_by_user_id = $2
  FROM instant
 WHERE record_id = $1
`), recordID, actorUserID, orDefault(at))
}

// RestoreAsNextVersion clears a tombstone and moves the envelope to its next
// version, by one actor, as the restore command leaves it.
func RestoreAsNextVersion(t testing.TB, db any, recordID, actorUserID uuid.UUID) {
	t.Helper()
	if err := fixturesql.InTransaction(db, func(tx any) error {
		RestoreRecord(t, tx, recordID)
		AdvanceRecord(t, tx, Advance{RecordID: recordID, UpdatedBy: actorUserID})
		return nil
	}); err != nil {
		t.Fatalf("restore record fixture as next version: %v", err)
	}
}

func mirrorEnvelope(tx any, recordID uuid.UUID) error {
	for _, mirror := range envelopeMirrorStatements {
		if _, err := fixturesql.Exec(tx, mirror, recordID); err != nil {
			return err
		}
	}
	return nil
}
