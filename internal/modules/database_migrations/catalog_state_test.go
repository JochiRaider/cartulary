package database_migrations_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
)

// catalogStateFormat names the captured facts. Two captures are comparable only
// when their formats are equal.
const catalogStateFormat = "cartulary.test.postgres_catalog_state.v2"

// catalogState holds what PostgreSQL reports about one database, by dimension,
// then by object identity, then by field. A name stands for every object
// identifier. Grant lists are sorted, because the order of grants has no
// meaning. An order that has meaning, such as index keys, stays as it is.
// Values are PostgreSQL's own JSON text, so 64-bit integers stay exact.
type catalogState map[string]map[string]map[string]json.RawMessage

// catalogQuerier admits a transaction, so that one snapshot can be captured.
type catalogQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Each query names one dimension. Its id column identifies the object, and
// every other column is a compared field.
var catalogStateQueries = map[string]string{
	"database": `SELECT 'database' AS id, current_setting('server_version_num') AS version, current_setting('data_checksums') AS checksums, current_user AS effective_role, pg_encoding_to_char(d.encoding) AS encoding, d.datlocprovider, d.datcollate, d.datctype, d.datlocale, d.daticurules, d.datcollversion, pg_get_userbyid(d.datdba) AS owner, (SELECT array_agg(item::text ORDER BY item::text) FROM unnest(d.datacl) item) AS acl, (SELECT array_agg(COALESCE(r.rolname,'') || ' ' || setting ORDER BY r.rolname, setting) FROM pg_db_role_setting s LEFT JOIN pg_roles r ON r.oid=s.setrole CROSS JOIN unnest(s.setconfig) setting WHERE s.setdatabase IN (0,d.oid)) AS settings FROM pg_database d WHERE d.datname=current_database()`,
	"schemas":  `SELECT n.nspname AS id, pg_get_userbyid(n.nspowner) AS owner, (SELECT array_agg(item::text ORDER BY item::text) FROM unnest(n.nspacl) item) AS acl FROM pg_namespace n WHERE n.nspname NOT LIKE 'pg\_%' AND n.nspname<>'information_schema'`,
	"roles":    `SELECT rolname AS id, rolsuper, rolinherit, rolcreaterole, rolcreatedb, rolcanlogin, rolreplication, rolbypassrls, rolconnlimit, rolconfig FROM pg_roles WHERE rolname LIKE 'cartulary\_%'`,
	// One role can hold another through more than one grantor.
	"memberships":          `SELECT pg_get_userbyid(m.member) || ' in ' || pg_get_userbyid(m.roleid) || ' by ' || pg_get_userbyid(m.grantor) AS id, m.admin_option, m.inherit_option, m.set_option FROM pg_auth_members m WHERE pg_get_userbyid(m.roleid) LIKE 'cartulary\_%' OR pg_get_userbyid(m.member) LIKE 'cartulary\_%'`,
	"default_privileges":   `SELECT pg_get_userbyid(d.defaclrole) || ' ' || COALESCE(n.nspname,'*') || ' ' || d.defaclobjtype::text AS id, (SELECT array_agg(item::text ORDER BY item::text) FROM unnest(d.defaclacl) item) AS acl FROM pg_default_acl d LEFT JOIN pg_namespace n ON n.oid=d.defaclnamespace`,
	"extensions":           `SELECT e.extname AS id, e.extversion, n.nspname AS schema, pg_get_userbyid(e.extowner) AS owner FROM pg_extension e JOIN pg_namespace n ON n.oid=e.extnamespace`,
	"extension_routines":   `SELECT p.oid::regprocedure::text AS id, e.extname AS extension, pg_get_userbyid(p.proowner) AS owner, (SELECT array_agg(item::text ORDER BY item::text) FROM unnest(p.proacl) item) AS acl FROM pg_proc p JOIN pg_depend d ON d.classid='pg_proc'::regclass AND d.objid=p.oid AND d.deptype='e' JOIN pg_extension e ON e.oid=d.refobjid WHERE p.pronamespace='public'::regnamespace`,
	"relations":            `SELECT c.relname AS id, c.relkind, pg_get_userbyid(c.relowner) AS owner, (SELECT array_agg(item::text ORDER BY item::text) FROM unnest(c.relacl) item) AS acl, c.reloptions, t.reloptions AS toast_options, a.amname AS access_method, s.spcname AS tablespace, c.relrowsecurity, c.relforcerowsecurity, c.relpersistence, c.relreplident, c.relispartition, (SELECT array_agg(i.inhparent::regclass::text ORDER BY i.inhseqno) FROM pg_inherits i WHERE i.inhrelid=c.oid) AS parents FROM pg_class c LEFT JOIN pg_class t ON t.oid=c.reltoastrelid LEFT JOIN pg_am a ON a.oid=c.relam LEFT JOIN pg_tablespace s ON s.oid=c.reltablespace WHERE c.relnamespace='public'::regnamespace AND c.relkind NOT IN ('i','I','c')`,
	"columns":              `SELECT c.relname || '.' || a.attname AS id, row_number() OVER (PARTITION BY c.oid ORDER BY a.attnum) AS position, format_type(a.atttypid,a.atttypmod) AS type, a.attnotnull, a.attidentity, a.attgenerated, pg_get_expr(d.adbin,d.adrelid) AS expression, l.collname AS collation, (SELECT array_agg(item::text ORDER BY item::text) FROM unnest(a.attacl) item) AS acl, a.attstorage, a.attcompression, a.attstattarget, a.attoptions FROM pg_attribute a JOIN pg_class c ON c.oid=a.attrelid LEFT JOIN pg_attrdef d ON d.adrelid=a.attrelid AND d.adnum=a.attnum LEFT JOIN pg_collation l ON l.oid=a.attcollation WHERE c.relnamespace='public'::regnamespace AND c.relkind NOT IN ('i','I','c','S') AND a.attnum>0 AND NOT a.attisdropped`,
	"altered_columns":      `SELECT c.relname AS id, array_agg(a.attnum ORDER BY a.attnum) FILTER (WHERE a.attisdropped) AS dropped_positions, array_agg(a.attname ORDER BY a.attnum) FILTER (WHERE a.atthasmissing) AS stored_defaults FROM pg_attribute a JOIN pg_class c ON c.oid=a.attrelid WHERE c.relnamespace='public'::regnamespace AND c.relkind NOT IN ('i','I') AND a.attnum>0 AND (a.attisdropped OR a.atthasmissing) GROUP BY c.relname`,
	"constraints":          `SELECT c.relname || '.' || k.conname AS id, k.contype, pg_get_constraintdef(k.oid) AS definition, k.convalidated, k.conenforced, k.condeferrable, k.condeferred, k.connoinherit, i.relname AS index, (SELECT array_agg(a.attname ORDER BY key.position) FROM unnest(k.conkey) WITH ORDINALITY key(number, position) JOIN pg_attribute a ON a.attrelid=k.conrelid AND a.attnum=key.number) AS columns, (SELECT array_agg(g.tgenabled ORDER BY g.tgtype, g.tgfoid::regproc::text, g.tgrelid::regclass::text) FROM pg_trigger g WHERE g.tgconstraint=k.oid AND g.tgisinternal) AS enforcing_triggers FROM pg_constraint k JOIN pg_class c ON c.oid=k.conrelid LEFT JOIN pg_class i ON i.oid=k.conindid WHERE k.connamespace='public'::regnamespace`,
	"indexes":              `SELECT i.relname AS id, c.relname AS relation, pg_get_indexdef(x.indexrelid) AS definition, x.indisunique, x.indisprimary, x.indisexclusion, x.indimmediate, x.indisclustered, x.indisvalid, x.indisready, x.indislive, x.indisreplident, x.indnullsnotdistinct, x.indnkeyatts, x.indoption::text AS key_options, i.reloptions, (SELECT array_agg(n.nspname || '.' || o.opcname ORDER BY key.position) FROM unnest(x.indclass::oid[]) WITH ORDINALITY key(class, position) JOIN pg_opclass o ON o.oid=key.class JOIN pg_namespace n ON n.oid=o.opcnamespace) AS operator_classes, (SELECT array_agg(COALESCE(l.collname,'') ORDER BY key.position) FROM unnest(x.indcollation::oid[]) WITH ORDINALITY key(collation_id, position) LEFT JOIN pg_collation l ON l.oid=key.collation_id) AS collations FROM pg_index x JOIN pg_class c ON c.oid=x.indrelid JOIN pg_class i ON i.oid=x.indexrelid WHERE c.relnamespace='public'::regnamespace`,
	"routines":             `SELECT p.oid::regprocedure::text AS id, pg_get_functiondef(p.oid) AS definition, pg_get_function_result(p.oid) AS result, pg_get_userbyid(p.proowner) AS owner, (SELECT array_agg(item::text ORDER BY item::text) FROM unnest(p.proacl) item) AS acl, p.proconfig, p.prosecdef, p.provolatile, p.proisstrict, p.proparallel, p.proleakproof FROM pg_proc p WHERE p.pronamespace='public'::regnamespace AND p.prokind IN ('f','p') AND NOT EXISTS (SELECT 1 FROM pg_depend d WHERE d.classid='pg_proc'::regclass AND d.objid=p.oid AND d.deptype='e')`,
	"triggers":             `SELECT c.relname || '.' || g.tgname AS id, pg_get_triggerdef(g.oid) AS definition, g.tgfoid::regprocedure::text AS routine, g.tgenabled, g.tgdeferrable, g.tginitdeferred FROM pg_trigger g JOIN pg_class c ON c.oid=g.tgrelid WHERE c.relnamespace='public'::regnamespace AND NOT g.tgisinternal`,
	"rules":                `SELECT c.relname || '.' || r.rulename AS id, pg_get_ruledef(r.oid) AS definition, r.ev_enabled FROM pg_rewrite r JOIN pg_class c ON c.oid=r.ev_class WHERE c.relnamespace='public'::regnamespace`,
	"policies":             `SELECT tablename || '.' || policyname AS id, permissive, roles, cmd, qual, with_check FROM pg_policies WHERE schemaname='public'`,
	"sequences":            `SELECT c.relname AS id, format_type(s.seqtypid,NULL) AS type, s.seqstart, s.seqincrement, s.seqmax, s.seqmin, s.seqcache, s.seqcycle, CASE WHEN c.relname<>'goose_db_version_id_seq' THEN v.last_value END AS last_value, v.is_called, (SELECT array_agg(d.deptype::text || ' ' || t.relname || '.' || a.attname) FROM pg_depend d JOIN pg_class t ON t.oid=d.refobjid JOIN pg_attribute a ON a.attrelid=t.oid AND a.attnum=d.refobjsubid WHERE d.classid='pg_class'::regclass AND d.objid=c.oid AND d.deptype IN ('a','i')) AS owned_by FROM pg_sequence s JOIN pg_class c ON c.oid=s.seqrelid CROSS JOIN LATERAL pg_get_sequence_data(c.oid) v WHERE c.relnamespace='public'::regnamespace`,
	"types":                `SELECT t.typname AS id, t.typtype, t.typcategory, pg_get_userbyid(t.typowner) AS owner, (SELECT array_agg(item::text ORDER BY item::text) FROM unnest(t.typacl) item) AS acl, (SELECT array_agg(e.enumlabel ORDER BY e.enumsortorder) FROM pg_enum e WHERE e.enumtypid=t.oid) AS labels FROM pg_type t WHERE t.typnamespace='public'::regnamespace`,
	"comments":             `SELECT o.type || ' ' || o.identity AS id, d.description FROM pg_description d CROSS JOIN LATERAL pg_identify_object(d.classoid,d.objoid,d.objsubid) o WHERE o.schema='public' OR o.identity LIKE 'public.%' OR o.identity LIKE '% on public.%'`,
	"unexpected_kinds":     `SELECT o.type || ' ' || o.identity AS id, o.type AS kind FROM (SELECT 'pg_operator'::regclass AS class, oid FROM pg_operator WHERE oprnamespace='public'::regnamespace UNION ALL SELECT 'pg_opclass'::regclass, oid FROM pg_opclass WHERE opcnamespace='public'::regnamespace UNION ALL SELECT 'pg_opfamily'::regclass, oid FROM pg_opfamily WHERE opfnamespace='public'::regnamespace UNION ALL SELECT 'pg_collation'::regclass, oid FROM pg_collation WHERE collnamespace='public'::regnamespace UNION ALL SELECT 'pg_statistic_ext'::regclass, oid FROM pg_statistic_ext WHERE stxnamespace='public'::regnamespace UNION ALL SELECT 'pg_event_trigger'::regclass, oid FROM pg_event_trigger UNION ALL SELECT 'pg_publication'::regclass, oid FROM pg_publication UNION ALL SELECT 'pg_foreign_server'::regclass, oid FROM pg_foreign_server UNION ALL SELECT 'pg_proc'::regclass, oid FROM pg_proc WHERE pronamespace='public'::regnamespace AND prokind NOT IN ('f','p')) found CROSS JOIN LATERAL pg_identify_object(found.class,found.oid,0) o WHERE NOT EXISTS (SELECT 1 FROM pg_depend d WHERE d.classid=found.class AND d.objid=found.oid AND d.deptype='e')`,
	"dependencies":         `SELECT o.type || ' ' || o.identity AS id, array_agg(d.deptype::text || ' ' || r.type || ' ' || r.identity ORDER BY d.deptype, r.type, r.identity) AS uses FROM (SELECT 'pg_class'::regclass AS class, oid FROM pg_class WHERE relnamespace='public'::regnamespace UNION ALL SELECT 'pg_constraint'::regclass, oid FROM pg_constraint WHERE connamespace='public'::regnamespace UNION ALL SELECT 'pg_proc'::regclass, oid FROM pg_proc WHERE pronamespace='public'::regnamespace UNION ALL SELECT 'pg_trigger'::regclass, g.oid FROM pg_trigger g JOIN pg_class c ON c.oid=g.tgrelid WHERE c.relnamespace='public'::regnamespace AND NOT g.tgisinternal UNION ALL SELECT 'pg_attrdef'::regclass, a.oid FROM pg_attrdef a JOIN pg_class c ON c.oid=a.adrelid WHERE c.relnamespace='public'::regnamespace UNION ALL SELECT 'pg_rewrite'::regclass, w.oid FROM pg_rewrite w JOIN pg_class c ON c.oid=w.ev_class WHERE c.relnamespace='public'::regnamespace) owned JOIN pg_depend d ON d.classid=owned.class AND d.objid=owned.oid CROSS JOIN LATERAL pg_identify_object(d.classid,d.objid,d.objsubid) o CROSS JOIN LATERAL pg_identify_object(d.refclassid,d.refobjid,d.refobjsubid) r WHERE NOT EXISTS (SELECT 1 FROM pg_depend e WHERE e.classid=owned.class AND e.objid=owned.oid AND e.deptype='e') GROUP BY o.type, o.identity`,
	"effective_privileges": `SELECT r.rolname || ' on ' || o.kind || ' ' || o.name AS id, (SELECT array_agg(p.name ORDER BY p.name) FROM unnest(o.names) p(name) WHERE CASE o.kind WHEN 'table' THEN has_table_privilege(r.oid,o.oid,p.name) WHEN 'sequence' THEN has_sequence_privilege(r.oid,o.oid,p.name) WHEN 'routine' THEN has_function_privilege(r.oid,o.oid,p.name) WHEN 'schema' THEN has_schema_privilege(r.oid,o.oid,p.name) ELSE has_database_privilege(r.oid,o.oid,p.name) END) AS privileges FROM pg_roles r CROSS JOIN (SELECT CASE relkind WHEN 'S' THEN 'sequence' ELSE 'table' END AS kind, relname::text AS name, oid, CASE relkind WHEN 'S' THEN ARRAY['SELECT','UPDATE','USAGE'] ELSE ARRAY['DELETE','INSERT','MAINTAIN','REFERENCES','SELECT','TRIGGER','TRUNCATE','UPDATE'] END AS names FROM pg_class WHERE relnamespace='public'::regnamespace AND relkind IN ('r','p','v','m','S') UNION ALL SELECT 'routine', oid::regprocedure::text, oid, ARRAY['EXECUTE'] FROM pg_proc WHERE pronamespace='public'::regnamespace UNION ALL SELECT 'schema', nspname, oid, ARRAY['CREATE','USAGE'] FROM pg_namespace WHERE nspname='public' UNION ALL SELECT 'database', 'current', oid, ARRAY['CONNECT','CREATE','TEMPORARY'] FROM pg_database WHERE datname=current_database()) o WHERE r.rolname LIKE 'cartulary\_%'`,
}

// The ledger exists only after the first migration run. Its timestamps say when
// a step ran and are not part of the state. Its row numbers show the position
// of its sequence, so the sequence is captured without one.
const catalogLedgerQuery = `SELECT g.id::text AS id, g.version_id, g.is_applied FROM public.goose_db_version g`

// These dimensions tell how a database reached its schema: the steps that ran,
// and what PostgreSQL keeps of a dropped or late column. A step and its Down
// change them and still restore the schema.
var catalogHistoryDimensions = []string{"ledger", "altered_columns"}

func captureCatalog(ctx context.Context, db catalogQuerier) (catalogState, error) {
	state := make(catalogState, len(catalogStateQueries)+2)
	for dimension, query := range catalogStateQueries {
		if err := captureDimension(ctx, db, state, dimension, query); err != nil {
			return nil, err
		}
	}
	state["seeds"] = map[string]map[string]json.RawMessage{}
	for _, relation := range slices.Sorted(maps.Keys(state["relations"])) {
		if string(state["relations"][relation]["relkind"]) != `"r"` {
			continue
		}
		if relation == "goose_db_version" {
			if err := captureDimension(ctx, db, state, "ledger", catalogLedgerQuery); err != nil {
				return nil, err
			}
			continue
		}
		// Names come only from the authored catalog and are quoted by PostgreSQL.
		var qualified string
		if err := db.QueryRowContext(ctx, `SELECT format('%I.%I', 'public', $1::text)`, relation).Scan(&qualified); err != nil {
			return nil, fmt.Errorf("quote %s: %w", relation, err)
		}
		var rows []byte
		if err := db.QueryRowContext(ctx, "SELECT jsonb_agg(row ORDER BY row::text) FROM (SELECT to_jsonb(t) AS row FROM "+qualified+" t) q").Scan(&rows); err != nil {
			return nil, fmt.Errorf("capture rows of %s: %w", relation, err)
		}
		if rows != nil {
			state["seeds"][relation] = map[string]json.RawMessage{"rows": rows}
		}
	}
	return state, nil
}

func captureDimension(ctx context.Context, db catalogQuerier, state catalogState, dimension, query string) error {
	var value []byte
	var count int
	if err := db.QueryRowContext(ctx, "SELECT COALESCE(jsonb_object_agg(q.id, to_jsonb(q) - 'id'), '{}'::jsonb), count(*) FROM ("+query+") q").Scan(&value, &count); err != nil {
		return fmt.Errorf("capture %s: %w", dimension, err)
	}
	objects := map[string]map[string]json.RawMessage{}
	if err := json.Unmarshal(value, &objects); err != nil {
		return fmt.Errorf("decode %s: %w", dimension, err)
	}
	if len(objects) != count {
		return fmt.Errorf("capture %s: %d objects share %d identities", dimension, count, len(objects))
	}
	state[dimension] = objects
	return nil
}

// catalogDifference is one field of one object. An empty Field means that the
// whole object exists on one side only, and the other side is null.
type catalogDifference struct {
	Dimension string          `json:"dimension"`
	Object    string          `json:"object"`
	Field     string          `json:"field"`
	Reference json.RawMessage `json:"reference"`
	Candidate json.RawMessage `json:"candidate"`
}

func (d catalogDifference) String() string {
	return fmt.Sprintf("%s %s %s: %s -> %s", d.Dimension, d.Object, d.Field, d.Reference, d.Candidate)
}

func compareCatalogs(reference, candidate catalogState) []catalogDifference {
	var differences []catalogDifference
	for _, dimension := range unionKeys(reference, candidate) {
		for _, object := range unionKeys(reference[dimension], candidate[dimension]) {
			want, inReference := reference[dimension][object]
			got, inCandidate := candidate[dimension][object]
			if !inReference || !inCandidate {
				differences = append(differences, catalogDifference{Dimension: dimension, Object: object, Reference: encodeObject(want), Candidate: encodeObject(got)})
				continue
			}
			for _, field := range unionKeys(want, got) {
				if !bytes.Equal(want[field], got[field]) {
					differences = append(differences, catalogDifference{dimension, object, field, want[field], got[field]})
				}
			}
		}
	}
	return differences
}

func unionKeys[V any](left, right map[string]V) []string {
	keys := slices.AppendSeq(slices.Collect(maps.Keys(left)), maps.Keys(right))
	slices.Sort(keys)
	return slices.Compact(keys)
}

func encodeObject(object map[string]json.RawMessage) json.RawMessage {
	encoded, err := json.Marshal(object)
	if err != nil {
		return json.RawMessage(fmt.Sprintf("%q", err.Error()))
	}
	return encoded
}
