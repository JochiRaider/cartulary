package pgcontract

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
)

// fakeServer stands behind a real database/sql handle: it records every
// statement, answers a query with one canned row, and fails the statements
// its fail function names. A step so runs as its callers run it, without a
// PostgreSQL driver in this package's tests.
type fakeServer struct {
	statements []string
	arguments  [][]any
	row        []driver.Value
	fail       func(statement string) error
}

func (s *fakeServer) open(t *testing.T) *sql.DB {
	t.Helper()
	db := sql.OpenDB(fakeConnector{s})
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func (s *fakeServer) receive(statement string, named []driver.NamedValue) error {
	arguments := make([]any, len(named))
	for index, argument := range named {
		arguments[index] = argument.Value
	}
	s.statements = append(s.statements, statement)
	s.arguments = append(s.arguments, arguments)
	if s.fail == nil {
		return nil
	}
	return s.fail(statement)
}

type fakeConnector struct{ server *fakeServer }

func (c fakeConnector) Connect(context.Context) (driver.Conn, error) { return fakeConn(c), nil }
func (fakeConnector) Driver() driver.Driver                          { return nil }

type fakeConn struct{ server *fakeServer }

func (fakeConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("the fake server prepares nothing")
}
func (fakeConn) Close() error { return nil }
func (fakeConn) Begin() (driver.Tx, error) {
	return nil, errors.New("the fake server begins nothing")
}

func (c fakeConn) ExecContext(_ context.Context, statement string, arguments []driver.NamedValue) (driver.Result, error) {
	return driver.RowsAffected(0), c.server.receive(statement, arguments)
}

func (c fakeConn) QueryContext(_ context.Context, statement string, arguments []driver.NamedValue) (driver.Rows, error) {
	if err := c.server.receive(statement, arguments); err != nil {
		return nil, err
	}
	return &fakeRows{row: c.server.row}, nil
}

type fakeRows struct {
	row  []driver.Value
	read bool
}

func (r *fakeRows) Columns() []string { return make([]string, len(r.row)) }
func (*fakeRows) Close() error        { return nil }
func (r *fakeRows) Next(destination []driver.Value) error {
	if r.read {
		return io.EOF
	}
	r.read = true
	copy(destination, r.row)
	return nil
}

// Each step sends the server exactly its declared statements, in order, with
// a database name quoted as the PostgreSQL driver quotes an identifier, and
// names the statement that failed.
func TestStepsRunDeclaredStatements(t *testing.T) {
	const name, quoted = "na\"me\x00", `"na""me"`
	steps := []struct {
		step      string
		run       func(context.Context, *sql.DB) error
		want      []string
		arguments [][]any
		failures  []string
	}{
		{
			step: "InitializeCluster", run: func(ctx context.Context, db *sql.DB) error { return InitializeCluster(ctx, db) },
			want: []string{clusterPrerequisites.text}, arguments: [][]any{{}},
			failures: []string{"initialize postgres prerequisites: "},
		},
		{
			step: "CreateDatabase", run: func(ctx context.Context, db *sql.DB) error { return CreateDatabase(ctx, db, "ct_fixture") },
			want: []string{`CREATE DATABASE "ct_fixture"`}, arguments: [][]any{{}},
			failures: []string{"create test database ct_fixture: "},
		},
		{
			step: "PrepareFreshDatabase", run: func(ctx context.Context, db *sql.DB) error { return PrepareFreshDatabase(ctx, db, name) },
			want:      []string{freshDatabasePrerequisites.text, fmt.Sprintf(databaseGrants.text, quoted, quoted)},
			arguments: [][]any{{}, {}},
			failures:  []string{"prepare fresh database prerequisites: ", ""},
		},
		{
			step: "GrantDatabase", run: func(ctx context.Context, db *sql.DB) error { return GrantDatabase(ctx, db, name) },
			want: []string{fmt.Sprintf(databaseGrants.text, quoted, quoted)}, arguments: [][]any{{}},
			failures: []string{""},
		},
		{
			step: "SealTemplate", run: func(ctx context.Context, db *sql.DB) error { return SealTemplate(ctx, db, name) },
			want: []string{
				templateTerminateConnections.text,
				`ALTER DATABASE "na""me" WITH ALLOW_CONNECTIONS false`,
				`ALTER DATABASE "na""me" WITH IS_TEMPLATE true`,
				templateCheckpoint.text,
			},
			// The terminated database is a statement argument, not an identifier.
			arguments: [][]any{{name}, {}, {}, {}},
			failures: []string{
				"terminate template database connections: ", "disable template database connections: ",
				"mark template database as template: ", "settle template initialization checkpoint: ",
			},
		},
		{
			step: "AdoptSeedTemplate", run: func(ctx context.Context, db *sql.DB) error {
				return AdoptSeedTemplate(ctx, db, SeedTemplateName(), "ct_tpl_fixture")
			},
			want: []string{`ALTER DATABASE "` + SeedTemplateName() + `" RENAME TO "ct_tpl_fixture"`}, arguments: [][]any{{}},
			failures: []string{"adopt seed template ct_tpl_fixture: "},
		},
	}
	for _, c := range steps {
		t.Run(c.step, func(t *testing.T) {
			server := &fakeServer{}
			if err := c.run(t.Context(), server.open(t)); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(server.statements, c.want) {
				t.Fatalf("statements = %q, want %q", server.statements, c.want)
			}
			for index, arguments := range server.arguments {
				if !slices.Equal(arguments, c.arguments[index]) {
					t.Fatalf("statement %d arguments = %q, want %q", index, arguments, c.arguments[index])
				}
			}
			// A failed statement ends the step there and stays the error's cause.
			for index, prefix := range c.failures {
				injected := errors.New("injected statement failure")
				failing := &fakeServer{fail: func(statement string) error {
					if statement == c.want[index] {
						return injected
					}
					return nil
				}}
				err := c.run(t.Context(), failing.open(t))
				if !errors.Is(err, injected) || !strings.HasPrefix(err.Error(), prefix) || len(failing.statements) != index+1 {
					t.Fatalf("failure of statement %d: error %v after %d statements, want prefix %q", index, err, len(failing.statements), prefix)
				}
			}
		})
	}

	t.Run("ClusterIdentity", func(t *testing.T) {
		server := &fakeServer{row: []driver.Value{"4611686018427387904"}}
		identity, err := ClusterIdentity(t.Context(), server.open(t))
		if err != nil || identity != "4611686018427387904" || !slices.Equal(server.statements, []string{clusterIdentity.text}) {
			t.Fatalf("identity %q, %v, statements %q", identity, err, server.statements)
		}
		injected := errors.New("injected query failure")
		failing := &fakeServer{fail: func(string) error { return injected }}
		if identity, err := ClusterIdentity(t.Context(), failing.open(t)); !errors.Is(err, injected) || identity != "" {
			t.Fatalf("failed query returned %q, %v", identity, err)
		}
	})
}

// A server is admitted only with the required version, data checksums, lz4
// and the builtin C.UTF-8 database collation, and a refusal names the first
// fact that failed.
func TestVerifyServerNamesTheFailedFact(t *testing.T) {
	const required = 180006
	for name, c := range map[string]struct {
		row  []driver.Value
		fail error
		want error
	}{
		"admitted":           {row: []driver.Value{int64(required), "on", true, true}},
		"older_version":      {row: []driver.Value{int64(required - 1), "on", true, true}, want: ErrServerVersionMismatch},
		"newer_version":      {row: []driver.Value{int64(required + 1), "off", false, false}, want: ErrServerVersionMismatch},
		"checksums_disabled": {row: []driver.Value{int64(required), "off", false, false}, want: ErrDataChecksumsDisabled},
		"lz4_unsupported":    {row: []driver.Value{int64(required), "on", false, false}, want: ErrLZ4CompressionUnsupported},
		"other_collation":    {row: []driver.Value{int64(required), "on", true, false}, want: ErrDatabaseCollationMismatch},
		"unreadable_row":     {row: []driver.Value{"not a version", "on", true, true}, want: ErrServerFactsUnreadable},
		"failed_query":       {fail: errors.New("injected query failure"), want: ErrServerFactsUnreadable},
	} {
		t.Run(name, func(t *testing.T) {
			server := &fakeServer{row: c.row, fail: func(string) error { return c.fail }}
			if err := VerifyServer(t.Context(), server.open(t), required); !errors.Is(err, c.want) {
				t.Fatalf("verification = %v, want %v", err, c.want)
			}
			if !slices.Equal(server.statements, []string{serverFacts.text}) {
				t.Fatalf("statements = %q, want the declared server-facts query", server.statements)
			}
		})
	}
}
