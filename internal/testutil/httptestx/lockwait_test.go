package httptestx

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/harnessruntime/lockwaits"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

// TestLockWaitSnapshotNamesBlockedAndBlockingSessions covers TH-HARNESS-REQ-864
// and AC-159: a request held behind a lock is recorded as a blocked session
// naming its blocker, with wait events and statement kinds, and no statement
// text or parameters, in the run root.
func TestLockWaitSnapshotNamesBlockedAndBlockingSessions(t *testing.T) {
	postgresHarness := pgtest.Start(t)
	testDB := postgresHarness.PrepareIsolatedDatabaseT(t, "httptestx-lock-wait")
	db, err := sql.Open("pgx", testDB.DSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	holder, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer holder.Close()
	waiter, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer waiter.Close()
	var holderPID, waiterPID int64
	if err := holder.QueryRowContext(ctx, `SELECT pg_backend_pid()`).Scan(&holderPID); err != nil {
		t.Fatal(err)
	}
	if err := waiter.QueryRowContext(ctx, `SELECT pg_backend_pid()`).Scan(&waiterPID); err != nil {
		t.Fatal(err)
	}
	if _, err := holder.ExecContext(ctx, `SELECT pg_advisory_lock(864)`); err != nil {
		t.Fatal(err)
	}
	waited := make(chan error, 1)
	go func() {
		_, err := waiter.ExecContext(ctx, `SELECT /* sentinel-statement-text */ pg_advisory_lock($1), $2::text`, 864, "sentinel-parameter-value")
		waited <- err
	}()
	var snapshot lockwaits.Snapshot
	for {
		snapshot, err = lockwaits.SnapshotDB(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		if snapshot.Blocked() > 0 || ctx.Err() != nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	byPID := map[int64]lockwaits.Session{}
	for _, session := range snapshot.Sessions {
		byPID[session.PID] = session
	}
	blocked, blocking := byPID[waiterPID], byPID[holderPID]
	if len(blocked.BlockingPIDs) != 1 || blocked.BlockingPIDs[0] != holderPID || blocked.WaitEventType != "Lock" || blocked.WaitEvent != "advisory" || blocked.StatementKind != "select" || blocked.State != "active" {
		t.Fatalf("blocked session = %+v in %+v", blocked, snapshot)
	}
	if blocking.PID != holderPID || len(blocking.BlockingPIDs) != 0 || blocking.StatementKind != "select" || blocking.BackendType != "client backend" {
		t.Fatalf("blocking session = %+v in %+v", blocking, snapshot)
	}

	lookup := privateRunRoot(t)
	path, _, err := recordLockWaitsTo(ctx, db, lookup)
	if err != nil {
		t.Fatal(err)
	}
	results, _ := lookup("CARTULARY_TEST_RESULTS_DIR")
	file := filepath.Join(results, "run", filepath.FromSlash(path))
	info, err := os.Lstat(file)
	if err != nil || info.Mode().Perm() != 0o600 || !strings.HasPrefix(path, lockWaitDirectory+"/") {
		t.Fatalf("snapshot file %s = %v, %v", path, info, err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var recorded lockwaits.Snapshot
	if err := json.Unmarshal(data, &recorded); err != nil || recorded.Blocked() == 0 {
		t.Fatalf("recorded snapshot = %s, %v", data, err)
	}
	for _, text := range []string{"sentinel", "pg_advisory_lock", "/*", testDB.Name} {
		if strings.Contains(string(data), text) {
			t.Fatalf("snapshot carries statement text or identity %q: %s", text, data)
		}
	}

	if _, err := holder.ExecContext(ctx, `SELECT pg_advisory_unlock(864)`); err != nil {
		t.Fatal(err)
	}
	if err := <-waited; err != nil {
		t.Fatal(err)
	}
	if _, err := waiter.ExecContext(ctx, `SELECT pg_advisory_unlock(864)`); err != nil {
		t.Fatal(err)
	}
}

// privateRunRoot is a run root of the test's own, so the snapshot it writes
// stays out of the suite's evidence.
func privateRunRoot(t *testing.T) func(string) (string, bool) {
	t.Helper()
	results := t.TempDir()
	if err := os.Chmod(results, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(results, "run"), 0o700); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"CARTULARY_TEST_RESULTS_DIR": results, "CARTULARY_TEST_RUN_ID": "run", "CARTULARY_WORK_UNIT_ID": "go:harness.browser:lock-wait"}
	return func(key string) (string, bool) {
		value, ok := env[key]
		return value, ok
	}
}
