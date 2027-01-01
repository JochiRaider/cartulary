import assert from "node:assert/strict";
import { existsSync, readFileSync, mkdtempSync, writeFileSync, rmSync } from "node:fs";
import os from "node:os";
import path from "node:path";
import test from "node:test";
import { registerJSONShapeTests } from "./test-json-shapes.mjs";
import { catalogDDLSource } from "../../../database-migrations/catalog-ddl-source.mjs";
import { collectCatalogObjects } from "../../../database-migrations/catalog-objects.mjs";
import { catalogPolicyViolations, requireCatalogPolicy } from "../../../database-migrations/catalog-policy.mjs";
import { migrationVersion, requireMigrationDirectives } from "../../../database-migrations/migration-catalog.mjs";
import { schemaDigest } from "../../../database-migrations/schema-digest.mjs";
import { allocateOwnership } from "../../../database-migrations/owner-allocation.mjs";
import { collectForeignKeyCoverage, requireForeignKeyCoverage, requireNoRedundantIndex } from "../../../database-migrations/foreign-key-coverage.mjs";
import { validateSchemaObjectOwnership, validateSchemaObjectOwnershipManifestShape } from "../database-contract-drift/schema-object-ownership.mjs";
import { validateSchemaSync } from "../../contract/schema-registry.mjs";
import validateHarnessRunManifest from "../../contract/generated/schema-validators/validateCartularyHarnessRunManifest.cjs";
import validateHarnessRunSummary from "../../contract/generated/schema-validators/validateCartularyHarnessRunSummary.cjs";
import validateHarnessRuntimePlan from "../../contract/generated/schema-validators/validateCartularyHarnessRuntimePlan.cjs";
import validateHarnessUnitEvent from "../../contract/generated/schema-validators/validateCartularyHarnessUnitEvent.cjs";
import validateHarnessWorkGraph from "../../contract/generated/schema-validators/validateCartularyHarnessWorkGraph.cjs";
const root = path.resolve(import.meta.dirname, "../../../..");
function readJSON(relative) {
  return JSON.parse(readFileSync(path.join(root, relative), "utf8"));
}
export function registerBoundariesTests() {
  registerJSONShapeTests();
  test("migration_fk_coverage: derived key prefixes and exact manifest claims", () => {
    const table = `CREATE TABLE public.child (a int, b int, c int,
      CONSTRAINT child_fk FOREIGN KEY(a,b) REFERENCES public.parent(a,b));`;
    const collect = (...sources) => collectForeignKeyCoverage(sources.map((source, i) => ({ filename: `${i}.sql`, source })));
    for (const [definition, covered] of [
      ["(a,b)", true], ["(a DESC,b,c)", true], ["(b,a)", false], ["(a,c,b)", false],
      ["(a) INCLUDE (b)", false], ["(a,b) WHERE a IS NOT NULL", false], ["((a+0),b)", false],
      ["USING hash (a)", false], ["(a,b) NULLS NOT DISTINCT", true],
      ["(a,b) INCLUDE (c)", true], ["(a,b,(c+1))", true],
    ]) {
      const facts = collect(table, `CREATE INDEX candidate ON public.child ${definition};`);
      assert.equal(facts[0].coveringIndexes.length > 0, covered, definition);
      if (covered) assert.doesNotThrow(() => requireForeignKeyCoverage(facts));
      else assert.throws(() => requireForeignKeyCoverage(facts), /Uncovered foreign key public.child.child_fk/u);
    }
    for (const kind of ["PRIMARY KEY", "UNIQUE"]) {
      assert.doesNotThrow(() => requireForeignKeyCoverage(collect(table,
        `ALTER TABLE public.child ADD CONSTRAINT child_key ${kind}(a,b);`)));
      assert.throws(() => requireForeignKeyCoverage(collect(table,
        `ALTER TABLE public.child ADD CONSTRAINT child_key ${kind}(a,b); ALTER TABLE public.child DROP CONSTRAINT child_key;`)), /Uncovered/u);
      assert.throws(() => collect(table, `ALTER TABLE public.child ADD CONSTRAINT child_key ${kind}(a,b) INCLUDE (c);`), /backing index .* suffix/u);
    }
    const index = "CREATE INDEX candidate ON public.child(a,b);";
    assert.doesNotThrow(() => requireForeignKeyCoverage(collect(table, index, "ALTER TABLE public.child DROP COLUMN c;")));
    for (const definition of ["(a,b) INCLUDE (c)", "(a,b,(c+1))"]) {
      const dependentIndex = `CREATE INDEX candidate ON public.child ${definition};`;
      assert.throws(() => collect(table, dependentIndex, "ALTER TABLE public.child DROP COLUMN c;"), /drop referenced or unresolved key column/u);
      assert.throws(() => collect(table, dependentIndex, "ALTER TABLE public.child RENAME COLUMN c TO renamed; ALTER TABLE public.child DROP COLUMN renamed;"), /drop referenced or unresolved key column/u);
      assert.doesNotThrow(() => requireForeignKeyCoverage(collect(table, dependentIndex,
        "DROP INDEX public.candidate; ALTER TABLE public.child DROP COLUMN c;", index)));
    }
    assert.throws(() => requireForeignKeyCoverage(collect(table, index, "DROP INDEX public.candidate;")), /Uncovered/u);
    const facts = collect(table, index);
    const otherIndex = "CREATE INDEX other ON public.child(c);";
    assert.deepEqual(collect(table, index, otherIndex), collect(table, otherIndex, index));
    assert.deepEqual(collect(table, index, "DROP INDEX public.candidate;", index), facts);
    assert.deepEqual(collect(table, index, "DROP TABLE public.child;"), []);
    assert.deepEqual(collect(table, index, "ALTER TABLE public.child DROP CONSTRAINT child_fk;"), []);
    const renamed = collect(table, index, "ALTER TABLE public.child RENAME COLUMN a TO renamed;");
    assert.deepEqual(renamed[0].columns, ["renamed", "b"]);
    assert.doesNotThrow(() => requireForeignKeyCoverage(renamed));
    const entries = [{ object_kind: "constraint", qualified_name: "public.child.child_fk", foreign_key_index_status: "covered" }];
    requireForeignKeyCoverage(facts, entries);
    assert.throws(() => requireForeignKeyCoverage(facts, []), /Missing foreign keys/u);
    assert.throws(() => requireForeignKeyCoverage(facts, [{ ...entries[0], foreign_key_index_status: "not_applicable" }]), /status mismatch/u);
    assert.throws(() => requireForeignKeyCoverage([], entries), /status mismatch/u);
    // Source assertions are checked only at the final head, not at each prefix.
    assert.doesNotThrow(() => requireForeignKeyCoverage(collect(table, index)));
    assert.deepEqual(collect(table, index, "-- DROP INDEX public.candidate;\nDO $$ BEGIN DROP INDEX public.candidate; END $$;"), facts);
    assert.deepEqual(collect("CREATE TABLE public.copy AS WITH x AS (SELECT 1) SELECT * FROM x;"), []);
    assert.deepEqual(collect("CREATE TABLE public.inline (id int CONSTRAINT inline_fk REFERENCES public.parent(id), CONSTRAINT inline_pk PRIMARY KEY(id));")[0].coveringIndexes, ["public.inline_pk"]);
    for (const invalid of ["CREATE INDEX candidate ON public.child (a,b", "CREATE INDEX candidate ON public.child(a,b) SOMETHING;", "ALTER TABLE public.child RENAME TO other;", 'CREATE INDEX "quoted" ON public.child(a,b);']) {
      assert.throws(() => collect(table, invalid), /unsupported key-bearing DDL/u);
    }
  });
  test("migration_index_repeats: an index that repeats a constraint's key is rejected", () => {
    const table = `CREATE TABLE public.child (a int, b int, c int,
      CONSTRAINT child_key UNIQUE (a, b), CONSTRAINT child_pk PRIMARY KEY (c));`;
    const check = (...sources) => requireNoRedundantIndex(sources.map((source, i) => ({ filename: `${i}.sql`, source })));
    assert.doesNotThrow(() => check(table));
    for (const [statement, constraint] of [
      ["CREATE INDEX candidate ON public.child (a,b);", "child_key"],
      ["CREATE INDEX candidate ON public.child USING btree (a ASC, b NULLS LAST);", "child_key"],
      ["CREATE UNIQUE INDEX candidate ON public.child (a,b);", "child_key"],
      ["CREATE UNIQUE INDEX candidate ON public.child (a,b) NULLS NOT DISTINCT;", "child_key"],
      ["CREATE INDEX candidate ON public.child (c);", "child_pk"],
    ]) {
      assert.throws(() => check(table, statement), new RegExp(
        `Index public\\.candidate repeats the key \\([abc, ]+\\) of constraint public\\.child\\.${constraint}`, "u"), statement);
    }
    for (const definition of [
      "(a, b DESC)", "(a DESC, b)", "(a NULLS FIRST, b)", "(b,a)", "(b)", "(a,b,c)", "(a,b) INCLUDE (c)",
      "(a,b) WHERE a IS NOT NULL", "USING hash (c)", "((a+0),b)", "(a int4_ops, b)", '(a, b COLLATE "C")',
    ]) {
      assert.doesNotThrow(() => check(table, `CREATE INDEX candidate ON public.child ${definition};`), definition);
    }
    const repeat = "CREATE INDEX candidate ON public.child (a,b);";
    // Only the catalog at its head is judged, as for coverage.
    assert.doesNotThrow(() => check(table, repeat, "DROP INDEX public.candidate;"));
    assert.doesNotThrow(() => check(table, repeat, "ALTER TABLE public.child DROP CONSTRAINT child_key;"));
    assert.doesNotThrow(() => check(table, "CREATE TABLE public.other (a int, b int);", "CREATE INDEX candidate ON public.other (a,b);"));
    assert.throws(() => check("CREATE TABLE public.late (a int, b int);", "CREATE INDEX candidate ON public.late (a,b);",
      "ALTER TABLE public.late ADD CONSTRAINT late_key UNIQUE (a,b);"), /public\.candidate repeats the key \(a, b\) of constraint public\.late\.late_key/u);
    assert.throws(() => check(table, "ALTER TABLE public.child RENAME COLUMN a TO renamed;",
      "CREATE INDEX candidate ON public.child (renamed, b);"), /repeats the key \(renamed, b\)/u);
    // Every repeat is named, in name order, so one run shows the whole list.
    assert.throws(() => check(table, "CREATE INDEX second ON public.child (c);", "CREATE INDEX first ON public.child (a,b);"),
      /Index public\.first repeats the key \(a, b\) of constraint public\.child\.child_key; Index public\.second repeats the key \(c\) of constraint public\.child\.child_pk/u);
  });
  test("migration_index_leading_part: an index that another index begins with is rejected", () => {
    const table = `CREATE TABLE public.child (a int, b int, c int, d int,
      CONSTRAINT child_key UNIQUE (a, b));`;
    const index = (name, definition, unique = "") => `CREATE ${unique}INDEX ${name} ON public.child ${definition};`;
    const check = (...sources) => requireNoRedundantIndex(sources.map((source, i) => ({ filename: `${i}.sql`, source })));
    const served = (keys, by) => new RegExp(`Index public\\.short is served by ${by}, which begins with the same keys \\(${keys}\\)`, "u");
    assert.throws(() => check(table, index("short", "(a)")), served("a", "constraint public\\.child\\.child_key"));
    for (const [short, long, unique] of [
      ["(c)", "(c, d)"],
      ["USING btree (c ASC NULLS LAST)", "(c, d)"],
      ["(c, d)", "(c, d, a)"],
      ["(c)", "(c, d DESC)"],
      ["(c)", "(c, (d + 1))"],
      ["(c)", "(c) INCLUDE (d)"],
      ["(c)", "(c)"],
      ["(c)", "(c)", "UNIQUE "],
      ["(c)", "(c, d)", "UNIQUE "],
    ]) {
      const keys = short.startsWith("(c, d)") ? "c, d" : "c";
      assert.throws(() => check(table, index("short", short), index("long", long, unique)), served(keys, "index public\\.long"), `${short} beside ${long}`);
    }
    for (const [short, long] of [
      ["(c, d)", "(c, d DESC, a)"],
      ["(c)", "(c DESC, d)"],
      ["(c)", "(c NULLS FIRST, d)"],
      ["(c DESC)", "(c, d)"],
      ["(d)", "(c, d)"],
      ["(c)", "(c, d) WHERE d IS NOT NULL"],
      ["(c) WHERE d IS NOT NULL", "(c, d)"],
      ["(c) INCLUDE (a)", "(c, d)"],
      ["USING hash (c)", "(c, d)"],
      ["(c)", "USING gist (c, d)"],
      ["(c int4_ops)", "(c, d)"],
      ["(c)", '(c COLLATE "C", d)'],
      ["(c)", "((c + 0), d)"],
    ]) {
      assert.doesNotThrow(() => check(table, index("short", short), index("long", long)), `${short} beside ${long}`);
    }
    // A unique index enforces what the longer one does not.
    assert.doesNotThrow(() => check(table, index("short", "(c)", "UNIQUE "), index("long", "(c, d)")));
    const other = "CREATE TABLE public.other (c int, d int);";
    assert.doesNotThrow(() => check(table, other, index("short", "(c)"), "CREATE INDEX long ON public.other (c, d);"));
    // Only the catalog at its head is judged, and a renamed key is still the same key.
    assert.doesNotThrow(() => check(table, index("short", "(c)"), index("long", "(c, d)"), "DROP INDEX public.short;"));
    assert.throws(() => check(table, index("short", "(c)"), index("long", "(c, d)"), "ALTER TABLE public.child RENAME COLUMN c TO renamed;"),
      served("renamed", "index public\\.long"));
    // Of two equal indexes either one may go, so both are named.
    assert.throws(() => check(table, index("first", "(c)"), index("second", "(c)")),
      /Index public\.first is served by index public\.second, [^;]+; Index public\.second is served by index public\.first,/u);
  });
  test("migration_ownership_schema: full schema and canonical allocation agree", () => {
    const manifest = readJSON("tools/schema_object_ownership_manifest.json");
    validateSchemaSync(manifest.schema_id, manifest);
    validateSchemaObjectOwnershipManifestShape(path.join(root, "tools/schema_object_ownership_manifest.json"));
    const scratch = mkdtempSync(path.join(os.tmpdir(), "cartulary-ownership-schema-"));
    try {
      writeFileSync(path.join(scratch, "migration_history_manifest.json"), readFileSync(path.join(root, "tools/migration_history_manifest.json")));
      const file = path.join(scratch, "schema_object_ownership_manifest.json");
      for (const mutate of [
        (value) => { value.unrecognized = true; },
        (value) => { value.entries.find((entry) => entry.migration_version !== null).migration_version = 99999; },
        (value) => { value.entries.find((entry) => entry.migration_version !== null).migration_file = "00001_wrong.sql"; },
        (value) => { value.entries.find((entry) => entry.migration_version !== null).migration_version = 0; },
      ]) {
        const candidate = structuredClone(manifest);
        mutate(candidate);
        writeFileSync(file, JSON.stringify(candidate));
        assert.throws(() => validateSchemaObjectOwnershipManifestShape(file));
      }
    } finally { rmSync(scratch, { recursive: true, force: true }); }
    // Shape alone cannot see a wrong owner or a lost profile; the check against the sources can.
    assert.equal(validateSchemaObjectOwnership(root).entryCount, manifest.entries.length);
    const association = manifest.entries.find((entry) => entry.object_id === "table.public.import-committed-source-records");
    assert.equal(association.runtime_access_class, "table_append_only");
    assert.equal(association.recovery_access_class, "table_restore");
  });
  test("migration_catalog_ddl_lexing: only top-level declarations enter the catalog", () => {
    const before = "CREATE TABLE public.real (id int CONSTRAINT real_pk PRIMARY KEY);\n";
    const after = "ALTER TABLE public.real ADD CONSTRAINT real_ck CHECK (id > 0);";
    const ignored = [
      "-- bulk import constraint path\n",
      "/* CREATE TABLE public.fake; /* CONSTRAINT nested */ DROP TABLE public.real; */\n",
      "'CREATE TABLE public.fake; '' CONSTRAINT literal'\n",
      String.raw`E'escaped \' CONSTRAINT escaped'` + "\n",
      '"CONSTRAINT quoted""identifier"\n',
      "$$ BEGIN -- CONSTRAINT body\n DROP TABLE public.real; END $$\n",
      "$routine$ BEGIN '$$'; CONSTRAINT tagged; END $routine$\n",
      "-- Unicode comment 😀 CONSTRAINT astral\r\n",
    ];
    for (const token of ignored) {
      const source = before + token + after;
      const projected = catalogDDLSource(source);
      assert.equal(projected, before + token.replace(/[^\r\n]/g, " ") + after);
      assert.equal(projected.indexOf(after), source.indexOf(after));
      assert.deepEqual([...projected.matchAll(/CONSTRAINT\s+(\w+)/gu)].map((match) => match[1]), ["real_pk", "real_ck"]);
    }
    for (const malformed of ["/* open", "/* /* nested */", "'open", '"open', "$$open", "$tag$open$$"]) {
      assert.throws(() => catalogDDLSource(malformed), /Unterminated SQL/u);
    }
    assert.equal(catalogDDLSource("-- end of file"), "              ");
    assert.equal(catalogDDLSource("SELECT $1, name$tag$ FROM public.real"), "SELECT $1, name$tag$ FROM public.real");
  });
  // TestSharedMigrationCases runs the same file against the Go source.
  test("migration_shared_cases: the tools judge a migration as the runner does", () => {
    const cases = JSON.parse(readFileSync(path.join(root, "tools/database-migrations/shared-cases.json"), "utf8"));
    for (const filename of cases.accepted_filenames) assert.doesNotThrow(() => migrationVersion(filename));
    for (const filename of cases.refused_filenames) assert.throws(() => migrationVersion(filename), /must be named/u, filename);
    for (const source of Object.values(cases.accepted_sources)) assert.doesNotThrow(() => requireMigrationDirectives("1.sql", source));
    for (const [name, source] of Object.entries(cases.refused_sources)) assert.throws(() => requireMigrationDirectives("1.sql", source), /1\.sql (?:has an unsupported|must contain)/u, name);
    const { library_version: version, filename, source, sha256 } = cases.schema_digest;
    assert.equal(schemaDigest(version, [{ filename, source }]), sha256);
  });
  test("migration_catalog_policy: each rule rejects its own violation", () => {
    const table = `-- +goose Up
CREATE TABLE public.sample (
    id bigint CONSTRAINT sample_pkey PRIMARY KEY
);
-- +goose Down
DROP TABLE public.sample;
`;
    const routine = `-- +goose Up
CREATE FUNCTION public.sample_routine() RETURNS bigint
LANGUAGE plpgsql
SET search_path = pg_catalog, public
AS $$
BEGIN
    RETURN 1;
END;
$$;
REVOKE ALL ON FUNCTION public.sample_routine() FROM PUBLIC;
-- +goose Down
DROP FUNCTION public.sample_routine();
`;
    const standardRoutine = `-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION public.sample_routine() RETURNS bigint
LANGUAGE sql IMMUTABLE SET search_path = pg_catalog, public
RETURN 1;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION public.sample_routine() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION public.sample_routine() TO cartulary_runtime;
-- +goose Down
DROP FUNCTION public.sample_routine();
`;
    const change = (source, from, to) => {
      assert.ok(source.includes(from), from);
      return source.replace(from, () => to);
    };
    const before = (statement) => change(table, "-- +goose Down", `${statement}\n-- +goose Down`);
    const column = (definition) => change(table, "PRIMARY KEY", `PRIMARY KEY,\n    ${definition}`);
    for (const accepted of [
      table, routine, standardRoutine,
      change(routine, "RETURN 1;", "IF NOT EXISTS (SELECT 1 WHERE false) THEN RETURN 1; END IF; RETURN 1;"),
      change(table, "DROP TABLE public.sample;", "-- +goose StatementBegin\nDO $$ BEGIN RAISE EXCEPTION 'refused'; END $$;\n-- +goose StatementEnd"),
      column("parent_id bigint CONSTRAINT sample_parent_fkey REFERENCES public.parent(id) ON UPDATE NO ACTION ON DELETE NO ACTION"),
    ]) assert.deepEqual(catalogPolicyViolations(accepted), [], accepted);
    for (const [code, source] of [
      ["permissive_create", before("CREATE UNIQUE INDEX IF NOT EXISTS sample_idx ON public.sample(id);")],
      ["permissive_create", before("ALTER TABLE public.sample ADD COLUMN IF NOT EXISTS extra text;")],
      ["permissive_create", change(table, "CREATE TABLE", "CREATE TABLE IF NOT EXISTS")],
      ["extension_install", before("CREATE EXTENSION citext;")],
      ["replacement_ddl", before("CREATE OR REPLACE VIEW public.other AS SELECT 1;")],
      ["unvalidated_constraint", change(table, ");", ") NOT VALID;")],
      ["unenforced_constraint", change(table, ");", ") NOT ENFORCED;")],
      ["concurrent_index", before("CREATE INDEX CONCURRENTLY sample_idx ON public.sample (id);")],
      ["cascade_drop", change(table, "DROP TABLE public.sample;", "DROP TABLE public.sample CASCADE;")],
      ["routine_alteration", before("ALTER FUNCTION public.sample_routine() SECURITY DEFINER;")],
      ["routine_alteration", before("ALTER ROUTINE public.sample_routine() RESET search_path;")],
      ["anonymous_ddl", before("DO $$ BEGIN CREATE TABLE public.hidden (id bigint); END $$;")],
      ["anonymous_ddl", before("DO LANGUAGE plpgsql $body$ BEGIN EXECUTE 'SELECT 1'; END $body$;")],
      ["unqualified_object", change(table, "public.sample", "sample")],
      ["unqualified_reference", column("parent_id bigint CONSTRAINT sample_parent_fkey REFERENCES parent(id) ON UPDATE NO ACTION ON DELETE NO ACTION")],
      ["foreign_key_actions", column("parent_id bigint CONSTRAINT sample_parent_fkey REFERENCES public.parent(id)")],
      ["unnamed_constraint", column("owner bigint,\n    code text UNIQUE")],
      ["unnamed_constraint", change(table, "CONSTRAINT sample_pkey ", "")],
      ["routine_search_path", change(routine, "SET search_path = pg_catalog, public\n", "")],
      ["routine_public_execute", change(routine, "REVOKE ALL ON FUNCTION public.sample_routine() FROM PUBLIC;\n", "")],
      ["routine_security_class", change(routine, "LANGUAGE plpgsql", "LANGUAGE plpgsql SECURITY DEFINER")],
      ["routine_dynamic_sql", change(routine, "RETURN 1;", "EXECUTE 'SELECT 1'; RETURN 1;")],
    ]) assert.ok(catalogPolicyViolations(source).includes(code), `${code}: ${catalogPolicyViolations(source)}`);
    const seeded = (...lineages) => lineages.map((lineage, i) => ({ filename: `${i + 1}.sql`, source: before(`INSERT INTO public.sample SELECT '${lineage}';`) }));
    assert.doesNotThrow(() => requireCatalogPolicy(seeded("cartulary.prod_ddl_rebaseline.v7", "cartulary.prod_ddl_rebaseline.v7")));
    assert.throws(() => requireCatalogPolicy(seeded("cartulary.prod_ddl_rebaseline.v7", "cartulary.prod_ddl_rebaseline.v10")), /more than one lineage: .*v10, .*v7/u);
    assert.throws(() => requireCatalogPolicy([{ filename: "1.sql", source: before("CREATE EXTENSION citext;") }]), /1\.sql violates the migration catalog policy: extension_install/u);
  });
  test("migration_catalog_objects: each statement is attributed to the table it names", () => {
    const collect = (...sources) => collectCatalogObjects(sources.map((source, i) => ({ version: i + 1, filename: `${i + 1}.sql`, source })));
    const table = "CREATE TABLE public.a (id int CONSTRAINT a_pk PRIMARY KEY, b int);";
    const guard = "CREATE FUNCTION public.guard() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN CREATE TABLE public.fake (); END $$;";
    const objects = collect(`-- CREATE TABLE public.comment ();
      ${table} CREATE TABLE public.b (id int); ${guard}
      -- A function body and other tables may stand between a table and its late constraint.
      ALTER TABLE ONLY public.a ADD CONSTRAINT a_fk FOREIGN KEY (b) REFERENCES public.b (id), ADD CONSTRAINT a_ck CHECK (b > 0);
      CREATE UNIQUE INDEX a_partial ON public.a ((b + 1)) WHERE b IS NOT NULL;
      CREATE CONSTRAINT TRIGGER a_guard AFTER INSERT OR UPDATE ON public.a DEFERRABLE FOR EACH ROW EXECUTE FUNCTION public.guard();`);
    assert.deepEqual([...objects].map(([key, object]) => [key, object.table ?? null, object.dependencies]), [
      ["table:public.a", null, []],
      ["constraint:public.a.a_pk", "table:public.a", ["table:public.a"]],
      ["index:public.a_pk", "table:public.a", ["table:public.a", "constraint:public.a.a_pk"]],
      ["table:public.b", null, []],
      ["routine:public.guard", null, []],
      ["constraint:public.a.a_fk", "table:public.a", ["table:public.a", "table:public.b"]],
      ["constraint:public.a.a_ck", "table:public.a", ["table:public.a"]],
      ["index:public.a_partial", "table:public.a", ["table:public.a"]],
      ["trigger:public.a.a_guard", "table:public.a", ["table:public.a"]],
      ["constraint:public.a.a_guard", "table:public.a", ["table:public.a"]],
    ]);
    assert.equal(objects.get("trigger:public.a.a_guard").executes, "routine:public.guard");
    assert.deepEqual([...collect(table, "DROP TABLE public.a;").keys()], []);
    assert.deepEqual([...collect(table, "ALTER TABLE public.a DROP CONSTRAINT a_pk;").keys()], ["table:public.a"]);
    // Names that are also keywords, and lists inside a default or an expression, are read as what they are.
    assert.deepEqual([...collect(table, `ALTER TABLE public.a ADD COLUMN serial text, ADD COLUMN identity text DEFAULT concat('CHECK', ','),
      ADD COLUMN c int GENERATED ALWAYS AS (b + 1) STORED CONSTRAINT a_c_ck CHECK (c > 0), ALTER COLUMN b SET NOT NULL;`).keys()].slice(3), ["constraint:public.a.a_c_ck"]);
    // A later increment owns what it recreates.
    assert.equal(collect(table, "DROP TABLE public.a; CREATE TABLE public.a (id int);").get("table:public.a").version, 2);
    for (const [invalid, reason] of [
      [table, /2\.sql: table:public\.a is declared twice/u],
      [`${guard} CREATE FUNCTION public.guard(value int) RETURNS int LANGUAGE sql AS $$ SELECT 1 $$;`, /routine:public\.guard is declared twice/u],
      ["DROP INDEX public.absent;", /index:public\.absent is dropped but does not exist/u],
      ["DROP TABLE public.a, public.b;", /unsupported declaration/u],
      ["CREATE TYPE public.kind AS ENUM ();", /unsupported declaration/u],
      ["CREATE TABLE IF NOT EXISTS public.c (id int);", /unsupported declaration/u],
      ["CREATE TABLE unqualified (id int);", /unsupported declaration/u],
      ["CREATE TRIGGER t BEFORE INSERT ON a FOR EACH ROW EXECUTE FUNCTION public.guard();", /unsupported declaration/u],
      ["ALTER TABLE a ADD CONSTRAINT a_ck CHECK (b > 0);", /unsupported declaration/u],
      ["ALTER TABLE public.a ADD CONSTRAINT a_fk FOREIGN KEY (b) REFERENCES a (id);", /unsupported reference in constraint:public\.a\.a_fk/u],
      ["ALTER TABLE public.a RENAME CONSTRAINT a_pk TO other;", /unsupported rename/u],
      ["ALTER INDEX public.a_pk RENAME TO other;", /unsupported rename/u],
      // PostgreSQL would name these objects, so the catalog text cannot.
      ["CREATE TABLE public.c (id int, UNIQUE (id));", /without an authored name: UNIQUE/u],
      ["CREATE TABLE public.c (LIKE public.a INCLUDING ALL);", /without an authored name: LIKE/u],
      ["CREATE TABLE public.c (id bigserial CONSTRAINT c_pk PRIMARY KEY);", /without an authored name: id bigserial/u],
      ["ALTER TABLE public.a ADD COLUMN c int DEFAULT 1 CHECK (c > 0);", /without an authored name: ADD COLUMN c/u],
      ["ALTER TABLE public.a ADD COLUMN c int, ADD COLUMN d int REFERENCES public.a (id);", /without an authored name: ADD COLUMN d/u],
      ["ALTER TABLE public.a ADD COLUMN c bigint GENERATED BY DEFAULT AS IDENTITY;", /without an authored name: ADD COLUMN c/u],
      ["ALTER TABLE public.a ALTER COLUMN b ADD GENERATED ALWAYS AS IDENTITY;", /unsupported table change: ALTER COLUMN b/u],
      ["ALTER TABLE public.a ADD c int;", /unsupported table change: ADD c int/u],
      ["ALTER TABLE public.a INHERIT public.b;", /unsupported table change: INHERIT/u],
      ["CREATE TABLE public.c (id int) PARTITION BY RANGE (id);", /unsupported declaration/u],
      ["CREATE TABLE public.c AS SELECT 1 AS id;", /unsupported declaration/u],
    ]) assert.throws(() => collect(table, invalid), reason, invalid);
  });
  test("migration_object_ownership: owners and profiles do not follow migration files", () => {
    const statements = [
      "CREATE TABLE public.plain (id int CONSTRAINT plain_pk PRIMARY KEY);",
      "CREATE TABLE public.extended (id int CONSTRAINT extended_pk PRIMARY KEY, plain_id int);",
      "CREATE FUNCTION public.extended_guard() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;",
      "CREATE FUNCTION public.plain_guard() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;",
      "CREATE VIEW public.plain_view AS SELECT id FROM public.plain;",
      "ALTER TABLE public.extended ADD CONSTRAINT extended_fk FOREIGN KEY (plain_id) REFERENCES public.plain (id);",
      "CREATE INDEX extended_plain ON public.extended (plain_id);",
      "CREATE TRIGGER plain_extended BEFORE INSERT ON public.plain FOR EACH ROW EXECUTE FUNCTION public.extended_guard();",
      "CREATE TRIGGER plain_own BEFORE INSERT ON public.plain FOR EACH ROW EXECUTE FUNCTION public.plain_guard();",
    ];
    const recovery = { tables: [{ table_name: "plain", owner_id: "module.base" }, { table_name: "extended", owner_id: "module.extra" }] };
    const authored = (change = () => {}) => {
      const value = {
        standaloneObjects: { base: ["routine:public.plain_guard", "view:public.plain_view"], extra: ["routine:public.extended_guard"] },
        profileByOwner: new Map([["base", null], ["extra", "import"]]),
      };
      change(value);
      return value;
    };
    const collect = (groups) => collectCatalogObjects(groups.map((group, i) => ({ version: i + 1, filename: `${i + 1}.sql`, source: group.join("\n") })));
    const logical = (groups, value = authored()) => Object.fromEntries(
      [...allocateOwnership(collect(groups), recovery, value)].sort(([left], [right]) => left < right ? -1 : 1));
    const expected = logical([statements]);
    assert.deepEqual(expected["constraint:public.extended.extended_fk"], { owner: "extra", profile: "import" });
    assert.deepEqual(expected["table:public.plain"], { owner: "base", profile: null });
    // The trigger belongs to its table and carries the profile of the behavior it runs.
    assert.deepEqual(expected["trigger:public.plain.plain_extended"], { owner: "base", profile: "import" });
    assert.deepEqual(expected["trigger:public.plain.plain_own"], { owner: "base", profile: null });
    // The same statements in other files and another valid order are the same catalog.
    const reordered = [1, 0, 3, 2, 4, 6, 5, 8, 7].map((index) => statements[index]);
    for (const groups of [statements.map((statement) => [statement]), [statements.slice(0, 4), statements.slice(4)], [reordered]]) {
      assert.deepEqual(logical(groups), expected);
    }
    assert.notDeepEqual([...collect([statements])], [...collect(statements.map((statement) => [statement]))]);
    // A missing owner is an error, and a changed or removed profile shows.
    for (const [change, reason] of [
      [(value) => { value.standaloneObjects.base.pop(); }, /view:public\.plain_view has no owner/u],
      [(value) => { value.standaloneObjects.extra.pop(); }, /plain_extended executes routine:public\.extended_guard, which has no owner/u],
      [(value) => { value.standaloneObjects.extra.push("view:public.plain_view"); }, /view:public\.plain_view has two owners, base and extra/u],
      [(value) => { value.standaloneObjects.extra.push("table:public.plain"); }, /table:public\.plain has two owners/u],
      [(value) => { value.standaloneObjects.base.push("routine:public.gone"); }, /routine:public\.gone has an owner but is not in the catalog/u],
      [(value) => { value.profileByOwner.set("nobody", "import"); }, /profile owner nobody owns no object/u],
      [(value) => { value.profileByOwner.delete("base"); }, /owner base has no profile entry/u],
    ]) assert.throws(() => logical([statements], authored(change)), reason);
    assert.notDeepEqual(logical([statements], authored((value) => { value.profileByOwner.set("base", "import"); })), expected);
    assert.notDeepEqual(logical([statements], authored((value) => { value.profileByOwner.set("extra", null); })), expected);
  });
  test("schema_attachment_uniqueness: active schema attachments are unique", async () => {
    {
      const attachments = readJSON("tools/harness_schema_attachments.json");
      const ids = attachments.attachments.map((entry) => entry.schema_id);
      assert.equal(new Set(ids).size, ids.length);
      return;
    }
  });
  test("current_schema_presence: current harness schemas are present", async () => {
    for (const schema of [
      `${validateHarnessWorkGraph.schemaID}.schema.json`,
      `${validateHarnessRuntimePlan.schemaID}.schema.json`,
      `${validateHarnessRunManifest.schemaID}.schema.json`,
      `${validateHarnessUnitEvent.schemaID}.schema.json`,
      `${validateHarnessRunSummary.schemaID}.schema.json`,
    ])
      assert.ok(existsSync(path.join(root, "tools/schemas", schema)));
  });
  test("retired_schema_absence: retired harness schemas remain absent", async () => {
    for (const oldSchema of [
      "cartulary.harness_execution_context.v1.schema.json",
      "cartulary.harness_execution_context.v2.schema.json",
      "cartulary.harness_execution_context.v3.schema.json",
      "cartulary.harness_work_graph.v8.schema.json",
      "cartulary.harness_work_graph.v10.schema.json",
      "cartulary.harness_runtime_plan.v10.schema.json",
      "cartulary.harness_runtime_plan.v7.schema.json",
      "cartulary.harness_runtime_plan.v8.schema.json",
      "cartulary.harness_preparation_diagnostic.v1.schema.json",
      "cartulary.harness_runtime_plan.v3.schema.json",
      "cartulary.harness_work_graph.v5.schema.json",
      "cartulary.harness_invocation_start.v1.schema.json",
      "cartulary.harness_observability_index.v1.schema.json",
      "cartulary.harness_sequence_event.v1.schema.json",
      "cartulary.task_surface_owner.v1.schema.json",
      "cartulary.test_family_manifest.v2.schema.json",
      "cartulary.test_family_manifest.v4.schema.json",
      "cartulary.scheduler_manifest.v2.schema.json",
    ])
      assert.equal(existsSync(path.join(root, "tools/schemas", oldSchema)), false);
  });
}
