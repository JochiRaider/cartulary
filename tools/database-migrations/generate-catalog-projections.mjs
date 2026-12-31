import { createHash } from "node:crypto";
import { readFileSync, readdirSync, writeFileSync } from "node:fs";
import path from "node:path";
import { collectCatalogObjects } from "./catalog-objects.mjs";
import { requireCatalogPolicy } from "./catalog-policy.mjs";
import { allocateOwnership } from "./owner-allocation.mjs";
import { collectForeignKeyCoverage, requireForeignKeyCoverage, requireNoRedundantIndex } from "./foreign-key-coverage.mjs";
import { validateSchemaSync } from "../harness/contract/schema-registry.mjs";

const root = process.cwd();
const migrationRoot = path.join(root, "db/migrations");
const migrationFiles = readdirSync(migrationRoot)
  .filter((name) => /^\d{5}_.+\.sql$/u.test(name))
  .sort((left, right) => left.localeCompare(right));

for (const [index, filename] of migrationFiles.entries()) {
  const version = Number.parseInt(filename.slice(0, 5), 10);
  if (version !== index + 1) {
    throw new Error(`migration catalog must be contiguous at version ${index + 1}; found ${filename}`);
  }
}
if (migrationFiles.length === 0) throw new Error("migration catalog is empty");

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

const migrationSources = migrationFiles.map((filename, index) => ({
  version: index + 1, filename, source: readFileSync(path.join(migrationRoot, filename), "utf8"),
}));
requireCatalogPolicy(migrationSources);
const objects = collectCatalogObjects(migrationSources);
const ownership = allocateOwnership(objects, recoveryCatalog);
const coverage = collectForeignKeyCoverage(migrationSources);
requireForeignKeyCoverage(coverage);
requireNoRedundantIndex(migrationSources);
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
  ...[...objects]
    .map(([key, object]) => toManifestEntry(object, ownership.get(key)))
    .sort((left, right) => left.object_id.localeCompare(right.object_id)),
];

const manifest = {
  schema_id: "cartulary.schema_object_ownership_manifest.v2",
  migration_root: "db/migrations",
  supported_postgres_major: 18,
  application_schemas: ["public"],
  goose_ledger: "public.goose_db_version",
  lineage_relation: "public.schema_migration_lineage",
  allowed_owners: [...new Set(entries.map((entry) => entry.source_owner))].sort(),
  entries,
};
requireForeignKeyCoverage(coverage, entries);
validateSchemaSync(history.schema_id, history);
validateSchemaSync(manifest.schema_id, manifest);
// Validate the complete projection before replacing either generated document.
writeJSON("tools/migration_history_manifest.json", history);
writeJSON("tools/schema_object_ownership_manifest.json", manifest);

function toManifestEntry(object, { owner, profile }) {
  const bareName = object.name.split(".").at(-1);
  const recoveryClass = (object.kind === "table" ? recoveryByTable.get(bareName) : null)?.backup_inclusion ?? "not_applicable";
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
    "cartulary_text_fold_key_v1",
    "change_set_mutations_history_ids_are_canonical",
    "enforce_indicator_support_ref_incident",
    "entities_source_codepoints_admitted_v1",
    "entities_trim_unicode_space_v1",
    "indicator_support_refs_are_valid",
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
  }[object.kind] ?? "not_applicable";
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
  }[object.kind] ?? "not_applicable";
  const dependencyIDs = [...new Set(object.dependencies.map((key) => {
    const dependency = objects.get(key);
    if (!dependency) throw new Error(`${object.filename}: ${object.name} depends on ${key}, which no migration declares`);
    return objectID(dependency.kind, dependency.name);
  }))].sort();
  return {
    object_id: objectID(object.kind, object.name),
    object_kind: object.kind,
    qualified_name: object.name,
    management_class: "cartulary_authored",
    source_owner: owner,
    migration_version: object.version,
    migration_file: object.filename,
    dependency_object_ids: dependencyIDs,
    runtime_access_class: runtimeClass,
    recovery_access_class: recoveryAccessClass,
    extension_profile_id: profile,
    recovery_classification: normalizeRecoveryClass(recoveryClass),
    sqlc_input: new RegExp(`\\b${escapeRegExp(bareName)}\\b`, "u").test(queryText),
    foreign_key_index_status: object.kind === "constraint" && coveredNames.has(object.name) ? "covered" : "not_applicable",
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

function objectID(kind, name) {
  return `${kind}.${name}`.toLowerCase().replaceAll("_", "-").replace(/[^a-z0-9.-]+/gu, "-");
}

function escapeRegExp(value) {
  return value.replace(/[.*+?^${}()|[\]\\]/gu, "\\$&");
}

function writeJSON(relativePath, value) {
  writeFileSync(path.join(root, relativePath), `${JSON.stringify(value, null, 2)}\n`);
}
