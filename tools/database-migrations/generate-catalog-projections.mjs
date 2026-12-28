import { createHash } from "node:crypto";
import { readFileSync, readdirSync, writeFileSync } from "node:fs";
import path from "node:path";
import { ownersByVersion } from "./owner-allocation.mjs";
import { catalogDDLSource } from "./catalog-ddl-source.mjs";
import { collectForeignKeyCoverage, requireForeignKeyCoverage, requireNoIndexRepeatsConstraint } from "./foreign-key-coverage.mjs";
import { validateSchemaSync } from "../harness/contract/schema-registry.mjs";

const root = process.cwd();
const migrationRoot = path.join(root, "db/migrations");
const migrationFiles = readdirSync(migrationRoot)
  .filter((name) => /^\d{5}_.+\.sql$/u.test(name))
  .sort((left, right) => left.localeCompare(right));

const allocatedVersionCount = ownersByVersion.size;
if (migrationFiles.length !== allocatedVersionCount) {
  throw new Error(
    `The authored migration owner allocation requires exactly ${allocatedVersionCount} migrations; found ${migrationFiles.length}`,
  );
}
for (const [index, filename] of migrationFiles.entries()) {
  const version = Number.parseInt(filename.slice(0, 5), 10);
  if (version !== index + 1) {
    throw new Error(`migration catalog must be contiguous at version ${index + 1}; found ${filename}`);
  }
  validateCatalogPolicy(filename, readFileSync(path.join(migrationRoot, filename), "utf8"));
}

const history = {
  schema_id: "cartulary.migration_history_manifest.v1",
  migration_root: "db/migrations",
  immutable_through_version: 0,
  entries: migrationFiles.map((filename, index) => {
    const body = readFileSync(path.join(migrationRoot, filename));
    return {
      version: index + 1,
      filename,
      sha256: createHash("sha256").update(body).digest("hex"),
      historical_phase_shaped: false,
    };
  }),
};

for (const [index, filename] of migrationFiles.entries()) {
  const version = index + 1;
  if (!ownersByVersion.has(version)) {
    throw new Error(`migration ${filename} has no source-owner assignment`);
  }
}
const profileByVersion = new Map([
  [2, "enterprise_authentication"],
  [19, "import"],
  [20, "network_flow_activity"],
  [23, "snapshot_reporting"],
  [24, "snapshot_reporting"],
  [25, "incident_portability"],
  [26, "reference_pack"],
  [32, "reference_pack"],
  [33, "reference_pack"],
  [34, "reference_pack"],
  [36, "import"],
  [37, "import"],
  [38, "network_flow_activity"],
  [47, "incident_portability"],
  [48, "incident_portability"],
  [49, "incident_portability"],
  [50, "snapshot_reporting"],
  [51, "snapshot_reporting"],
  [52, "snapshot_reporting"],
]);
const recoveryCatalog = JSON.parse(
  readFileSync(path.join(root, "contracts/recovery/fixtures/recovery-state-catalog.v3.json"), "utf8"),
);
const recoveryByTable = new Map(
  recoveryCatalog.tables.map((entry) => [entry.table_name, entry]),
);
const queryText = readdirSync(path.join(root, "db/queries"), { recursive: true })
  .filter((entry) => typeof entry === "string" && entry.endsWith(".sql"))
  .map((entry) => readFileSync(path.join(root, "db/queries", entry), "utf8"))
  .join("\n");

const objects = new Map();
let objectEvents = [];
for (const [index, filename] of migrationFiles.entries()) {
  const version = index + 1;
  const source = catalogDDLSource(readFileSync(path.join(migrationRoot, filename), "utf8").split(/^-- \+goose Down\s*$/mu, 1)[0]);
  objectEvents = [];
  collectRelationEvents(source, version, filename);
  collectIndexEvents(source, version, filename);
  collectRoutineEvents(source, version, filename);
  collectTriggerEvents(source, version, filename);
  collectConstraintEvents(source, version, filename);
  // Definitions and drops form one ordered DDL stream. Grouping by object
  // kind would recreate dependents after a table was dropped in the same file.
  for (const event of objectEvents.sort((left, right) => left.position - right.position)) {
    event.apply();
  }
}

const migrationSources = migrationFiles.map((filename) => ({
  filename, source: readFileSync(path.join(migrationRoot, filename), "utf8"),
}));
const coverage = collectForeignKeyCoverage(migrationSources);
requireForeignKeyCoverage(coverage);
requireNoIndexRepeatsConstraint(migrationSources);
const coveredNames = new Set(coverage.map((fk) => fk.name));
const entries = [
  externalObject("schema.public", "schema", "public", "administrator_managed", "schema_usage", "schema_usage"),
  externalObject("extension.pgcrypto", "extension", "public.pgcrypto", "administrator_managed", "type_use", "type_use"),
  externalObject("extension.citext", "extension", "public.citext", "administrator_managed", "type_use", "type_use"),
  {
    object_id: "migration-metadata.public.goose-db-version",
    object_kind: "migration_metadata",
    qualified_name: "public.goose_db_version",
    management_class: "goose_managed",
    source_owner: "database_migrations",
    migration_version: null,
    migration_file: null,
    dependency_object_ids: ["schema.public"],
    runtime_access_class: "migration_ledger_read",
    recovery_access_class: "migration_ledger_read",
    extension_profile_id: null,
    recovery_classification: "excluded_recovery_metadata",
    sqlc_input: false,
    foreign_key_index_status: "not_applicable",
    approval: null,
  },
  ...[...objects.values()]
    .sort((left, right) => left.object_id.localeCompare(right.object_id))
    .map(toManifestEntry),
];

const manifest = {
  schema_id: "cartulary.schema_object_ownership_manifest.v2",
  migration_root: "db/migrations",
  supported_postgres_major: 18,
  application_schemas: ["public"],
  goose_ledger: "public.goose_db_version",
  lineage_relation: "public.schema_migration_lineage",
  allowed_owners: [...new Set([
    ...ownersByVersion.values(),
    ...entries.map((entry) => entry.source_owner),
  ])].sort(),
  entries,
};
requireForeignKeyCoverage(coverage, entries);
validateSchemaSync(history.schema_id, history);
validateSchemaSync(manifest.schema_id, manifest);
// Validate the complete projection before replacing either generated document.
writeJSON("tools/migration_history_manifest.json", history);
writeJSON("tools/schema_object_ownership_manifest.json", manifest);

function collectRelationEvents(source, version, filename) {
  const patterns = [
    ["table", /\b(CREATE|DROP)\s+TABLE\s+(?:IF\s+(?:NOT\s+)?EXISTS\s+)?(?:ONLY\s+)?([A-Za-z_][A-Za-z0-9_.]*)/giu],
    ["view", /\b(CREATE(?:\s+OR\s+REPLACE)?|DROP)\s+(?:MATERIALIZED\s+)?VIEW\s+(?:IF\s+EXISTS\s+)?([A-Za-z_][A-Za-z0-9_.]*)/giu],
    ["sequence", /\b(CREATE|DROP)\s+SEQUENCE\s+(?:IF\s+(?:NOT\s+)?EXISTS\s+)?([A-Za-z_][A-Za-z0-9_.]*)/giu],
  ];
  for (const [kind, regex] of patterns) {
    for (const match of source.matchAll(regex)) {
      const operation = match[1].toUpperCase();
      const name = qualify(match[2]);
      const key = `${kind}:${name}`;
      if (operation === "DROP") dropObject(key, match.index ?? 0);
      else setObject(key, kind, name, version, filename, match.index ?? 0, source);
    }
  }
}

function dropObject(key, position) {
  objectEvents.push({ position, apply: () => removeObjectAndDependents(key) });
}

function removeObjectAndDependents(key) {
  const removed = new Set([key]);
  let changed = true;
  while (changed) {
    changed = false;
    for (const [candidateKey, candidate] of objects) {
      if (!removed.has(candidateKey) && candidate.dependencies.some((dependency) => removed.has(dependency))) {
        removed.add(candidateKey);
        changed = true;
      }
    }
  }
  for (const removedKey of removed) objects.delete(removedKey);
}

function collectIndexEvents(source, version, filename) {
  const regex = /\b(CREATE(?:\s+UNIQUE)?|DROP)\s+INDEX\s+(?:CONCURRENTLY\s+)?(?:IF\s+(?:NOT\s+)?EXISTS\s+)?([A-Za-z_][A-Za-z0-9_.]*)(?:\s+ON\s+(?:ONLY\s+)?([A-Za-z_][A-Za-z0-9_.]*))?/giu;
  for (const match of source.matchAll(regex)) {
    const name = qualify(match[2]);
    const key = `index:${name}`;
    if (match[1].toUpperCase() === "DROP") {
      dropObject(key, match.index ?? 0);
      continue;
    }
    const dependency = match[3] ? `table:${qualify(match[3])}` : null;
    setObject(key, "index", name, version, filename, match.index ?? 0, source, dependency ? [dependency] : []);
  }
}

function collectRoutineEvents(source, version, filename) {
  const regex = /\b(CREATE(?:\s+OR\s+REPLACE)?|DROP)\s+FUNCTION\s+(?:IF\s+EXISTS\s+)?([A-Za-z_][A-Za-z0-9_.]*)\s*\(/giu;
  for (const match of source.matchAll(regex)) {
    const name = qualify(match[2]);
    const key = `routine:${name}`;
    if (match[1].toUpperCase() === "DROP") dropObject(key, match.index ?? 0);
    else setObject(key, "routine", name, version, filename, match.index ?? 0, source);
  }
}

function collectTriggerEvents(source, version, filename) {
  const regex = /\b(CREATE|DROP)\s+(CONSTRAINT\s+)?TRIGGER\s+(?:IF\s+EXISTS\s+)?([A-Za-z_][A-Za-z0-9_]*)[\s\S]{0,500}?\s+ON\s+([A-Za-z_][A-Za-z0-9_.]*)/giu;
  for (const match of source.matchAll(regex)) {
    const table = match[4] ? qualify(match[4]) : "public.unknown";
    const name = `${table}.${match[3]}`;
    const key = `trigger:${name}`;
    const constraintKey = `constraint:${name}`;
    if (match[1].toUpperCase() === "DROP") {
      dropObject(key, match.index ?? 0);
      if (match[2]) dropObject(constraintKey, match.index ?? 0);
    } else {
      setObject(key, "trigger", name, version, filename, match.index ?? 0, source, [`table:${table}`]);
      if (match[2]) {
        setObject(constraintKey, "constraint", name, version, filename, match.index ?? 0, source, [`table:${table}`]);
      }
    }
  }
}

function collectConstraintEvents(source, version, filename) {
  const regex = /\b(ADD|DROP)?\s*CONSTRAINT\s+(?:IF\s+EXISTS\s+)?([A-Za-z_][A-Za-z0-9_]*)/giu;
  for (const match of source.matchAll(regex)) {
    const definition = source.slice((match.index ?? 0) + match[0].length, (match.index ?? 0) + match[0].length + 1200);
    if (!match[1] && match[2].toUpperCase() === "TRIGGER") continue;
    const prefix = source.slice(0, match.index ?? 0);
    const tableMatches = [...prefix.matchAll(/\b(?:ALTER\s+TABLE(?:\s+ONLY)?|CREATE\s+TABLE)\s+([A-Za-z_][A-Za-z0-9_.]*)/giu)];
    const table = tableMatches.length > 0 ? qualify(tableMatches.at(-1)[1]) : "public.unknown";
    const name = `${table}.${match[2]}`;
    const key = `constraint:${name}`;
    if ((match[1] ?? "").toUpperCase() === "DROP") {
      dropObject(key, match.index ?? 0);
      continue;
    }
    const tableForeignKey = /^\s+FOREIGN\s+KEY\s*\(([^)]+)\)\s+REFERENCES\s+([A-Za-z_][A-Za-z0-9_.]*)/iu.exec(definition);
    const columnForeignKey = /^\s+REFERENCES\s+([A-Za-z_][A-Za-z0-9_.]*)/iu.exec(definition);
    const referencedTable = tableForeignKey?.[2] ?? columnForeignKey?.[1];
    const foreignKey = Boolean(referencedTable);
    const dependencies = [`table:${table}`];
    if (referencedTable) dependencies.push(`table:${qualify(referencedTable)}`);
    setObject(key, "constraint", name, version, filename, match.index ?? 0, source, dependencies, foreignKey);
    if (/^\s+(?:PRIMARY\s+KEY|UNIQUE)\b/iu.test(definition)) {
      setObject(
        `index:${qualify(match[2])}`,
        "index",
        qualify(match[2]),
        version,
        filename,
        match.index ?? 0,
        source,
        [`table:${table}`, key],
      );
    }
  }
}

function validateCatalogPolicy(filename, body) {
  const violations = [];
  const upMarkers = body.match(/^-- \+goose Up\s*$/gmu) ?? [];
  const downMarkers = body.match(/^-- \+goose Down\s*$/gmu) ?? [];
  if (upMarkers.length !== 1 || downMarkers.length !== 1 || body.indexOf("-- +goose Up") > body.indexOf("-- +goose Down")) {
    violations.push("marker_pair");
  }
  const upper = body.toUpperCase();
  for (const [code, pattern] of [
    ["no_transaction", /--\s*\+GOOSE\s+NO\s+TRANSACTION/u],
    ["permissive_create", /\b(?:CREATE|ADD)\s+(?:[A-Z_]+\s+){0,3}IF\s+NOT\s+EXISTS\b/u],
    ["extension_install", /\bCREATE\s+EXTENSION\b/u],
    ["replacement_ddl", /\bCREATE\s+OR\s+REPLACE\b/u],
    ["unvalidated_constraint", /\bNOT\s+VALID\b/u],
    ["unenforced_constraint", /\bNOT\s+ENFORCED\b/u],
    ["concurrent_index", /\bCREATE\s+(?:UNIQUE\s+)?INDEX\s+CONCURRENTLY\b/u],
    ["cascade_drop", /\bDROP\b[^;]*\bCASCADE\b/u],
    ["historical_lineage", /CARTULARY\.PROD_DDL_REBASELINE\.V[1-4]\b/u],
  ]) {
    if (pattern.test(upper)) violations.push(code);
  }

  const up = body.split(/^-- \+goose Down\s*$/mu, 1)[0];
  for (const match of up.matchAll(/\b(?:CREATE|ALTER|DROP)\s+(?:MATERIALIZED\s+)?(?:TABLE|VIEW|SEQUENCE|FUNCTION)\s+(?:ONLY\s+)?(?:IF\s+EXISTS\s+)?([A-Za-z_][A-Za-z0-9_.]*)/giu)) {
    if (!match[1].includes(".")) violations.push("unqualified_object");
  }
  for (const match of up.matchAll(/\bREFERENCES\s+([A-Za-z_][A-Za-z0-9_.]*)\s*\([^)]*\)([\s\S]{0,160})/giu)) {
    if (!match[1].includes(".")) violations.push("unqualified_reference");
    const actionText = match[2].split(/[,;]/u, 1)[0].toUpperCase();
    if (!actionText.includes("ON UPDATE ") || !actionText.includes("ON DELETE ")) violations.push("foreign_key_actions");
  }
  const lines = up.split(/\r?\n/u);
  for (const [index, line] of lines.entries()) {
    if (line.trimStart().startsWith("--")) continue;
    if (!/\b(?:PRIMARY\s+KEY|UNIQUE)\b/iu.test(line) || /CREATE\s+UNIQUE\s+INDEX/iu.test(line)) continue;
    const previous = index > 0 ? lines[index - 1] : "";
    if (!/\bCONSTRAINT\s+[A-Za-z_][A-Za-z0-9_]*\b/iu.test(`${previous}\n${line}`)) violations.push("unnamed_constraint");
  }

  const routinePattern = /CREATE\s+FUNCTION\s+(public\.([A-Za-z_][A-Za-z0-9_]*))\s*\((?:(?!-- \+goose StatementEnd)[\s\S])*?(?:\$\$;|;\n-- \+goose StatementEnd)/giu;
  for (const routine of up.matchAll(routinePattern)) {
    const definition = routine[0];
    const routineName = routine[2];
    if (!/SET\s+search_path\s*=\s*pg_catalog\s*,\s*public/iu.test(definition)) violations.push("routine_search_path");
    if (!new RegExp(`REVOKE\\s+(?:ALL|EXECUTE)\\s+ON\\s+FUNCTION\\s+public\\.${escapeRegExp(routineName)}\\s*\\(`, "iu").test(up)) {
      violations.push("routine_public_execute");
    }
    if (/\bSECURITY\s+DEFINER\b/iu.test(definition) && !new Set([
      "revisions_incident_bundle_sequence_begin_v1",
      "revisions_incident_bundle_sequence_finish_v1",
      "entities_refresh_active_identifier_claims_v1",
      "entities_refresh_active_identifier_claims_v2",
      "entities_release_active_identifier_claims_v1",
      "entities_release_active_identifier_claims_v2",
      "entities_sync_active_identifier_claims_v1",
      "entities_rebuild_active_identifier_claims_v1",
      "entities_active_identifier_claims_are_valid_v1",
      "parties_refresh_active_key_claims_v1",
      "parties_refresh_active_key_claims_v2",
      "parties_release_active_key_claims_v1",
      "parties_release_active_key_claims_v2",
      "parties_sync_active_key_claims_v1",
      "parties_rebuild_active_key_claims_v1",
      "parties_active_key_claims_are_valid_v1",
    ]).has(routineName)) {
      violations.push("routine_security_class");
    }
    if (/\bEXECUTE\b/iu.test(definition) && (!/\bSECURITY\s+DEFINER\b/iu.test(definition) || !/EXECUTE\s+pg_catalog\.format\s*\(/iu.test(definition))) {
      violations.push("routine_dynamic_sql");
    }
  }
  if (violations.length > 0) {
    throw new Error(`${filename} violates Production DDL Rebaseline v5 policy: ${[...new Set(violations)].sort().join(", ")}`);
  }
}

function setObject(key, kind, name, version, filename, position, source, dependencies = [], foreignKey = false) {
  const owner = ownersByVersion.get(version);
  objectEvents.push({ position, apply: () => objects.set(key, {
    object_id: objectID(kind, name),
    object_kind: kind,
    qualified_name: name,
    version,
    filename,
    owner,
    profile: profileByVersion.get(version) ?? null,
    dependencies,
    foreignKey,
    sourceFragment: source.slice(position, position + 1500),
  }) });
}

function toManifestEntry(object) {
  const bareName = object.qualified_name.split(".").at(-1);
  const tableRecovery = object.object_kind === "table" ? recoveryByTable.get(bareName) : null;
  const recoveryClass = tableRecovery?.backup_inclusion ?? "not_applicable";
  const dependencyTable = object.dependencies.find((dependency) => dependency.startsWith("table:"));
  const dependencyRecovery = dependencyTable ? recoveryByTable.get(dependencyTable.slice("table:public.".length)) : null;
  const logicalOwner = (tableRecovery ?? dependencyRecovery)?.owner_id?.replace(/^module\./u, "") ?? object.owner;
  const runtimeNoAccessTables = new Set([
    "backup_sets",
    "operator_recovery_journal",
    "recovery_backup_candidates",
    "recovery_portable_journal",
    "recovery_target_marker",
    "restore_verification_runs",
  ]);
  // Recovery's control tables. Capture, restore and reset never touch them;
  // Recovery updates the two seeded singletons and appends the portable
  // journal, the backup candidate register and the operator recovery journal.
  const recoveryReadUpdateTables = new Set(["recovery_target_marker", "recovery_target_state"]);
  const recoveryAppendOnlyTables = new Set(["operator_recovery_journal", "recovery_backup_candidates", "recovery_portable_journal"]);
  const runtimeImmutableTables = new Set([
    "incident_bundle_exports",
    "incident_bundle_imported_attributions",
    "import_committed_source_blobs",
    "import_committed_source_chunks",
    "import_committed_sources",
    "reference_pack_indexes",
    "report_composition_export_jobs",
    "report_composition_exports",
  ]);
  const runtimeAppendOnlyTables = new Set([
    "incident_bundle_imported_actors",
    "import_committed_source_records",
    "import_session_source_chunks",
    "import_session_sources",
    "administrative_audit_projections",
    "deployment_admin_audit_events",
    "reference_pack_attempt_members",
    "reference_pack_envelopes",
    "reference_pack_events",
    "reference_pack_lookup_keys",
    "reference_pack_operation_dependency_keys",
    "reference_pack_operation_keys",
    "reference_pack_operation_members",
    "reference_pack_operation_repositories",
    "reference_pack_pins",
    "reference_pack_portable_catalogs",
    "reference_pack_portable_preparations",
    "reference_pack_portable_selections",
    "reference_pack_release_bindings",
    "reference_pack_roots",
    "reference_pack_set_members",
    "reference_pack_sets",
    "reference_pack_version_pins",
    "reference_pack_versions",
    "reporting_imported_artifact_files",
    "reporting_imported_artifact_chunks",
    "reporting_release_reveal_maps",
    "reporting_render_bundle_file_chunks",
    "report_composition_export_chunks",
  ]);
  const runtimeReadInsertUpdateTables = new Set([
    "assessments",
    "record_links",
    "record_tags",
    "reference_pack_attempts",
    "reference_pack_candidates",
    "reference_pack_current_set",
    "reference_pack_key_state",
    "reference_pack_metadata_versions",
    "reference_pack_objects",
    "reference_pack_operations",
    "reference_pack_registry_usage",
    "reference_pack_repositories",
    "report_compositions",
  ]);
  const derivedReadOnlyTables = new Set([
    "entity_active_identifier_claims",
    "party_active_key_claims",
  ]);
  const sharedApplicationRoutines = new Set([
    "cartulary_confidence_band",
    "change_set_mutations_history_ids_are_canonical",
    "enforce_indicator_support_ref_incident",
    "entities_source_codepoints_admitted_v1",
    "entities_trim_unicode_space_v1",
    "indicator_support_refs_are_valid",
    "links_tag_label_key_v1",
    "network_flow_direction_evidence_inputs_are_valid_v1",
    "network_flow_endpoints_are_valid_v1",
    "network_flow_ip_literal_is_canonical_v1",
    "network_flow_orientation_state_is_valid_v2",
    "network_flow_reject_immutable_update",
    "network_flow_rows_require_table",
    "network_flow_tables_delete_rows",
    "network_flow_tables_keep_row_key",
    "reject_administrative_audit_mutation",
    "revisions_incident_bundle_sequence_begin_v1",
    "revisions_incident_bundle_sequence_finish_v1",
    "sync_indicator_active_identity_from_indicator",
    "sync_indicator_active_identity_from_record",
  ]);
  const runtimeApplicationRoutines = new Set([
    ...sharedApplicationRoutines,
    "entities_refresh_active_identifier_claims_v1",
    "entities_refresh_active_identifier_claims_v2",
    "entities_release_active_identifier_claims_v2",
    "parties_normalize_active_key_v1",
    "parties_refresh_active_key_claims_v1",
    "parties_refresh_active_key_claims_v2",
    "parties_release_active_key_claims_v2",
    "parties_trim_unicode_space_v1",
  ]);
  const recoveryRoutines = new Set([
    ...sharedApplicationRoutines,
    "entities_active_identifier_claims_are_valid_v1",
    "entities_rebuild_active_identifier_claims_v1",
    "indicator_active_identities_are_valid",
    "network_flow_rows_belong_to_tables_v1",
    "parties_active_key_claims_are_valid_v1",
    "parties_normalize_active_key_v1",
    "parties_rebuild_active_key_claims_v1",
    "parties_trim_unicode_space_v1",
    "rebuild_indicator_active_identities",
    "revisions_history_order_is_valid_v1",
  ]);
  const runtimeClass = {
    table: ["schema_migration_lineage", "application_crypto_format"].includes(bareName)
      ? "migration_ledger_read"
      : runtimeNoAccessTables.has(bareName)
        ? "table_no_access"
        : runtimeImmutableTables.has(bareName)
          ? "table_immutable"
          : runtimeAppendOnlyTables.has(bareName)
          ? "table_append_only"
          : runtimeReadInsertUpdateTables.has(bareName)
          ? "table_read_insert_update"
          : derivedReadOnlyTables.has(bareName) || bareName === "recovery_target_state"
            ? "table_read_only"
          : "table_read_write",
    view: "view_read_only",
    sequence: "sequence_use",
    routine: runtimeApplicationRoutines.has(bareName) ? "routine_application" : "routine_private",
  }[object.object_kind] ?? "not_applicable";
  const recoveryAccessClass = {
    table: ["schema_migration_lineage", "application_crypto_format"].includes(bareName)
      ? "migration_ledger_read"
      : recoveryReadUpdateTables.has(bareName)
        ? "table_read_update"
        : recoveryAppendOnlyTables.has(bareName)
        ? "table_append_only"
        : derivedReadOnlyTables.has(bareName)
        ? "table_rebuild"
        : "table_restore",
    view: "view_read_only",
    sequence: "sequence_restore",
    routine: recoveryRoutines.has(bareName) ? "routine_recovery" : "routine_private",
  }[object.object_kind] ?? "not_applicable";
  const dependencyIDs = [...new Set(
    object.dependencies
      .map((dependency) => objects.get(dependency)?.object_id)
      .filter((dependency) => dependency && dependency !== object.object_id),
  )].sort();
  return {
    object_id: object.object_id,
    object_kind: object.object_kind,
    qualified_name: object.qualified_name,
    management_class: "cartulary_authored",
    source_owner: logicalOwner,
    migration_version: object.version,
    migration_file: object.filename,
    dependency_object_ids: dependencyIDs,
    runtime_access_class: runtimeClass,
    recovery_access_class: recoveryAccessClass,
    extension_profile_id: object.profile,
    recovery_classification: normalizeRecoveryClass(recoveryClass),
    sqlc_input: new RegExp(`\\b${escapeRegExp(bareName)}\\b`, "u").test(queryText),
    foreign_key_index_status: object.object_kind === "constraint" && coveredNames.has(object.qualified_name) ? "covered" : "not_applicable",
    approval: null,
  };
}

function externalObject(id, kind, name, management, runtimeClass, recoveryClass) {
  return {
    object_id: id,
    object_kind: kind,
    qualified_name: name,
    management_class: management,
    source_owner: "database_migrations",
    migration_version: null,
    migration_file: null,
    dependency_object_ids: [],
    runtime_access_class: runtimeClass,
    recovery_access_class: recoveryClass,
    extension_profile_id: null,
    recovery_classification: "not_applicable",
    sqlc_input: false,
    foreign_key_index_status: "not_applicable",
    approval: null,
  };
}

function normalizeRecoveryClass(value) {
  if (["authoritative_required", "excluded_rebuildable", "excluded_security_state", "excluded_recovery_metadata"].includes(value)) return value;
  return "not_applicable";
}

function qualify(value) {
  const normalized = value.replaceAll('"', "").trim();
  return normalized.includes(".") ? normalized : `public.${normalized}`;
}

function objectID(kind, name) {
  return `${kind}.${name}`.toLowerCase().replaceAll("_", "-").replace(/[^a-z0-9.-]+/gu, "-");
}

function escapeRegExp(value) {
  return value.replace(/[.*+?^${}()|[\]\\]/gu, "\\$&");
}

function writeJSON(relativePath, value) {
  writeFileSync(path.join(root, relativePath), `${JSON.stringify(value, null, 2)}\n`);
}
