package database_migrations_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/fixtureartifacts"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

func semanticCatalogState(t testing.TB, db catalogQuerier) catalogState {
	t.Helper()
	state, err := captureCatalog(t.Context(), db)
	if err != nil {
		t.Fatal(err)
	}
	return state
}

func requireSameCatalog(t testing.TB, reference, candidate catalogState) {
	t.Helper()
	for _, difference := range compareCatalogs(reference, candidate) {
		t.Errorf("catalog changed: %s", difference)
	}
}

// requireSameSchema compares everything except how the database got there.
func requireSameSchema(t testing.TB, reference, candidate catalogState) {
	t.Helper()
	reference, candidate = maps.Clone(reference), maps.Clone(candidate)
	for _, dimension := range catalogHistoryDimensions {
		delete(reference, dimension)
		delete(candidate, dimension)
	}
	requireSameCatalog(t, reference, candidate)
}

// writeCatalogState keeps the endpoint as evidence of the run. Two such files
// from different sources can be compared object by object.
func writeCatalogState(t *testing.T, db *sql.DB) {
	t.Helper()
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(map[string]any{"format": catalogStateFormat, "state": semanticCatalogState(t, db)}); err != nil {
		t.Fatal(err)
	}
	unit, err := fixtureartifacts.SelectedUnitRoot()
	if err != nil {
		t.Fatal("catalog evidence requires the Make harness unit directory: ", err)
	}
	path := filepath.Join(unit, "postgres-catalog-state.json")
	if err := os.WriteFile(path, encoded.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Logf("semantic catalog evidence: %s", path)
}

// TestCatalogComparisonReportsEachPlantedDifference_Integration covers the
// proof tool itself: a fact of each kind that a migration can change is changed
// once, and the comparison must name the object and the field. A kind without a
// planted change must at least have been captured.
func TestCatalogComparisonReportsEachPlantedDifference_Integration(t *testing.T) {
	db := pgtest.Start(t).EmptyMigrationDatabaseT(t).SQL()
	fixture := `
CREATE TABLE public.probe_parent (a integer, b integer, CONSTRAINT probe_parent_pk PRIMARY KEY (a, b));
CREATE TABLE public.probe_child (
    id integer NOT NULL, a integer, b integer, note text DEFAULT 'n' NOT NULL,
    CONSTRAINT probe_child_ck CHECK (id > 0),
    CONSTRAINT probe_child_fk FOREIGN KEY (a, b) REFERENCES public.probe_parent (a, b) ON DELETE CASCADE
);
CREATE INDEX probe_child_idx ON public.probe_child (a, b DESC) WHERE note IS NOT NULL;
CREATE SEQUENCE public.probe_seq OWNED BY public.probe_child.id;
CREATE VIEW public.probe_view AS SELECT id FROM public.probe_child WHERE id > 1;
CREATE FUNCTION public.probe_guard() RETURNS trigger LANGUAGE plpgsql SET search_path = pg_catalog, public AS $$ BEGIN RETURN NEW; END $$;
CREATE TRIGGER probe_guard BEFORE INSERT ON public.probe_child FOR EACH ROW EXECUTE FUNCTION public.probe_guard();
`
	if _, err := db.ExecContext(t.Context(), fixture); err != nil {
		t.Fatal(err)
	}
	reference := semanticCatalogState(t, db)
	requireSameCatalog(t, reference, semanticCatalogState(t, db))
	proved := map[string]bool{}
	for _, planted := range []struct{ change, want string }{
		{`ALTER TABLE public.probe_child DROP CONSTRAINT probe_child_fk`, "constraints probe_child.probe_child_fk :"},
		{`ALTER TABLE public.probe_child DROP CONSTRAINT probe_child_ck`, "constraints probe_child.probe_child_ck :"},
		{`ALTER TABLE public.probe_child DROP CONSTRAINT probe_child_fk, ADD CONSTRAINT probe_child_fk FOREIGN KEY (a, b) REFERENCES public.probe_parent (a, b)`, "constraints probe_child.probe_child_fk definition:"},
		{`ALTER TABLE public.probe_child DROP CONSTRAINT probe_child_ck, ADD CONSTRAINT probe_child_ck CHECK (id > 0) NOT VALID`, "constraints probe_child.probe_child_ck convalidated:"},
		{`DROP INDEX public.probe_child_idx; CREATE INDEX probe_child_idx ON public.probe_child (a, b DESC)`, "indexes probe_child_idx definition:"},
		{`DROP INDEX public.probe_child_idx; CREATE INDEX probe_child_idx ON public.probe_child (b DESC, a) WHERE note IS NOT NULL`, "indexes probe_child_idx key_options:"},
		{`ALTER TABLE public.probe_child ALTER COLUMN note DROP NOT NULL`, "columns probe_child.note attnotnull:"},
		{`ALTER TABLE public.probe_child ALTER COLUMN note SET DEFAULT 'm'`, "columns probe_child.note expression:"},
		{`ALTER TABLE public.probe_child ALTER COLUMN note SET STORAGE EXTERNAL`, "columns probe_child.note attstorage:"},
		{`ALTER TABLE public.probe_child DROP COLUMN a, ADD COLUMN a integer`, "columns probe_child.a position:"},
		{`ALTER TABLE public.probe_child ADD COLUMN later integer; ALTER TABLE public.probe_child DROP COLUMN later`, "altered_columns probe_child :"},
		{`GRANT UPDATE (note) ON public.probe_child TO cartulary_runtime`, "columns probe_child.note acl:"},
		{`GRANT DELETE ON public.probe_child TO cartulary_runtime`, "effective_privileges cartulary_runtime on table probe_child privileges:"},
		{`ALTER TABLE public.probe_child ENABLE ROW LEVEL SECURITY`, "relations probe_child relrowsecurity:"},
		{`ALTER TABLE public.probe_child SET (fillfactor = 70)`, "relations probe_child reloptions:"},
		{`ALTER TABLE public.probe_child DISABLE TRIGGER probe_guard`, "triggers probe_child.probe_guard tgenabled:"},
		{`GRANT EXECUTE ON FUNCTION public.probe_guard() TO PUBLIC`, "routines probe_guard() acl:"},
		{`ALTER FUNCTION public.probe_guard() SECURITY DEFINER`, "routines probe_guard() prosecdef:"},
		{`ALTER FUNCTION public.probe_guard() RESET search_path`, "routines probe_guard() proconfig:"},
		{`CREATE FUNCTION public.probe_guard(integer) RETURNS integer LANGUAGE sql AS 'SELECT 1'`, "routines probe_guard(integer) :"},
		{`ALTER SEQUENCE public.probe_seq MAXVALUE 9223372036854775806`, "sequences probe_seq seqmax: 9223372036854775807 -> 9223372036854775806"},
		{`ALTER SEQUENCE public.probe_seq OWNED BY NONE`, "sequences probe_seq owned_by:"},
		{`CREATE OR REPLACE VIEW public.probe_view AS SELECT id FROM public.probe_child WHERE id > 2`, "rules probe_view._RETURN definition:"},
		{`ALTER VIEW public.probe_view SET (security_invoker = true)`, "relations probe_view reloptions:"},
		{`INSERT INTO public.probe_parent VALUES (1, 1)`, "seeds probe_parent :"},
		{`COMMENT ON TABLE public.probe_child IS 'x'`, "comments table public.probe_child :"},
		{`CREATE TYPE public.probe_kind AS ENUM ('a')`, "types probe_kind :"},
		{`CREATE STATISTICS public.probe_stats ON a, b FROM public.probe_child`, "unexpected_kinds statistics object public.probe_stats :"},
		{`ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO cartulary_runtime`, "default_privileges cartulary_schema_owner * r :"},
		{`CREATE POLICY probe_policy ON public.probe_child USING (id > 0)`, "policies probe_child.probe_policy :"},
		{`ALTER SEQUENCE public.probe_seq OWNED BY NONE`, "dependencies sequence public.probe_seq "},
		{`CREATE TABLE public.goose_db_version AS SELECT 1 AS id, 1 AS version_id, true AS is_applied`, "ledger 1 :"},
	} {
		tx, err := db.BeginTx(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.ExecContext(t.Context(), planted.change); err != nil {
			t.Fatalf("%s: %v", planted.change, err)
		}
		differences := compareCatalogs(reference, semanticCatalogState(t, tx))
		if err := tx.Rollback(); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, difference := range differences {
			found = found || strings.HasPrefix(difference.String(), planted.want)
		}
		proved[strings.Fields(planted.want)[0]] = true
		if !found {
			t.Errorf("%s: want a difference %q, got %v", planted.change, planted.want, differences)
		}
	}
	requireSameCatalog(t, reference, semanticCatalogState(t, db))
	for dimension, objects := range reference {
		if !proved[dimension] && len(objects) == 0 {
			t.Errorf("no planted change and no captured object proves %q", dimension)
		}
	}
}
