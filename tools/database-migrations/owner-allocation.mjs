// The one authority for the product owner and extension profile of a schema
// object. It names objects and owners only. A migration's version, file and
// statement order say when an object is created, never whose it is.

// A table's owner comes from the Recovery state catalog, which lists every
// table. An index, constraint or trigger has the owner of its table. The other
// kinds have no table to follow and are named here.
const standaloneObjects = {
  artifacts: [
    "routine:public.cartulary_confidence_band",
  ],
  audit: [
    "routine:public.reject_administrative_audit_mutation",
  ],
  database_migrations: [
    "routine:public.cartulary_text_fold_key_v1",
  ],
  entities: [
    "routine:public.entities_active_identifier_claims_are_valid_v1",
    "routine:public.entities_assert_entity_child_v1",
    "routine:public.entities_assert_entity_envelope_update_v1",
    "routine:public.entities_assert_entity_source_v1",
    "routine:public.entities_expected_active_identifier_claims_v2",
    "routine:public.entities_normalize_identifier_v1",
    "routine:public.entities_rebuild_active_identifier_claims_v1",
    "routine:public.entities_refresh_active_identifier_claims_v1",
    "routine:public.entities_refresh_active_identifier_claims_v2",
    "routine:public.entities_reject_entity_source_delete_v1",
    "routine:public.entities_reject_retained_bundle_validation",
    "routine:public.entities_release_active_identifier_claims_v2",
    "routine:public.entities_source_codepoints_admitted_v1",
    "routine:public.entities_sync_active_identifier_claims_v1",
    "routine:public.entities_trim_unicode_space_v1",
  ],
  evidence: [
    "routine:public.evidence_reject_cleanup_claimed_association",
    "routine:public.evidence_reject_cleanup_claimed_blob_update",
  ],
  graphprojection: [
    "routine:public.graph_projection_reject_immutable_result_update",
  ],
  imports: [
    "routine:public.import_reject_committed_source_update",
  ],
  incidentbundles: [
    "routine:public.incident_bundle_retire_mutated_attribution",
  ],
  indicators: [
    "routine:public.enforce_indicator_support_ref_incident",
    "routine:public.indicator_active_identities_are_valid",
    "routine:public.indicator_support_refs_are_valid",
    "routine:public.indicators_reject_retained_bundle_validation",
    "routine:public.rebuild_indicator_active_identities",
    "routine:public.sync_indicator_active_identity_from_indicator",
    "routine:public.sync_indicator_active_identity_from_record",
  ],
  links: [
    "routine:public.links_reject_retained_bundle_validation",
    "view:public.active_record_links_v1",
    "view:public.active_record_tags_v1",
    "view:public.links_timeline_tag_labels_v1",
  ],
  networkflow: [
    "routine:public.network_flow_direction_evidence_inputs_are_valid_v1",
    "routine:public.network_flow_endpoints_are_valid_v1",
    "routine:public.network_flow_ip_literal_is_canonical_v1",
    "routine:public.network_flow_orientation_state_is_valid_v2",
    "routine:public.network_flow_reject_immutable_update",
    "routine:public.network_flow_rows_belong_to_tables_v1",
    "routine:public.network_flow_rows_require_table",
    "routine:public.network_flow_tables_delete_rows",
    "routine:public.network_flow_tables_keep_row_key",
  ],
  parties: [
    "routine:public.parties_active_key_claims_are_valid_v1",
    "routine:public.parties_expected_active_key_claims_v2",
    "routine:public.parties_normalize_active_key_v1",
    "routine:public.parties_rebuild_active_key_claims_v1",
    "routine:public.parties_refresh_active_key_claims_v1",
    "routine:public.parties_refresh_active_key_claims_v2",
    "routine:public.parties_release_active_key_claims_v2",
    "routine:public.parties_sync_active_key_claims_v1",
    "routine:public.parties_trim_unicode_space_v1",
  ],
  reference_data: [
    "routine:public.reference_pack_attempt_guard",
    "routine:public.reference_pack_attempt_member_guard",
    "routine:public.reference_pack_immutable_row",
    "routine:public.reference_pack_operation_guard",
  ],
  reporting: [
    "routine:public.reporting_reject_imported_artifact_update",
  ],
  revisions: [
    "routine:public.change_set_mutations_history_ids_are_canonical",
    "routine:public.revisions_allocate_history_order_v2",
    "routine:public.revisions_history_order_is_valid_v1",
    "routine:public.revisions_incident_bundle_sequence_begin_v1",
    "routine:public.revisions_incident_bundle_sequence_finish_v1",
    "sequence:public.record_revisions_revision_id_seq",
  ],
};

// The extension profile of an owner's objects, or null for an owner that belongs
// to no extension. Every owner has an entry, so a new one is a decision.
const profileByOwner = new Map([
  ["artifacts", null],
  ["assessments", null],
  ["audit", null],
  ["auth", "enterprise_authentication"],
  ["collaboration", null],
  ["database_migrations", null],
  ["deployment_admin", null],
  ["entities", null],
  ["evidence", null],
  ["extensions", null],
  ["graphprojection", null],
  ["imports", "import"],
  ["incidentbundles", "incident_portability"],
  ["incidents", null],
  ["indicators", null],
  ["links", null],
  ["networkflow", "network_flow_activity"],
  ["parties", null],
  ["platform_jobs", null],
  ["projections", null],
  ["records", null],
  ["recovery", null],
  ["reference_data", "reference_pack"],
  ["reportcomposition", "snapshot_reporting"],
  ["reporting", "snapshot_reporting"],
  ["revisions", null],
  ["savedviews", null],
  ["tasksdecisions", null],
  ["timeline", null],
  ["workbook", null],
]);

// Resolves the owner and profile of every object of a catalog head, keyed as
// collectCatalogObjects keys them. An object without an owner, an owner
// without an object and a name with two owners all fail; none has a default.
export function allocateOwnership(objects, recoveryCatalog, authored = { standaloneObjects, profileByOwner }) {
  const failures = [];
  const ownerByKey = new Map();
  const declare = (key, owner) => {
    if (ownerByKey.has(key)) failures.push(`${key} has two owners, ${ownerByKey.get(key)} and ${owner}`);
    else ownerByKey.set(key, owner);
  };
  for (const table of recoveryCatalog.tables) {
    declare(`table:public.${table.table_name}`, table.owner_id.replace(/^module\./u, ""));
  }
  for (const [owner, keys] of Object.entries(authored.standaloneObjects)) {
    for (const key of keys) declare(key, owner);
  }
  for (const key of ownerByKey.keys()) {
    if (!objects.has(key)) failures.push(`${key} has an owner but is not in the catalog`);
  }

  const allocation = new Map();
  for (const [key, object] of objects) {
    const owner = ownerByKey.get(object.table ?? key);
    if (!owner) {
      failures.push(`${key} has no owner`);
      continue;
    }
    // A trigger runs its function's behavior on another owner's table, so its
    // profile is the function's while its owner stays the table's.
    const behavior = object.executes ? ownerByKey.get(object.executes) : owner;
    if (!behavior) failures.push(`${key} executes ${object.executes}, which has no owner`);
    allocation.set(key, { owner, profile: authored.profileByOwner.get(behavior) });
  }
  const owners = new Set(ownerByKey.values());
  for (const owner of authored.profileByOwner.keys()) {
    if (!owners.has(owner)) failures.push(`profile owner ${owner} owns no object`);
  }
  for (const owner of owners) {
    if (!authored.profileByOwner.has(owner)) failures.push(`owner ${owner} has no profile entry`);
  }
  if (failures.length > 0) throw new Error(`Schema object ownership is incomplete: ${failures.sort().join("; ")}`);
  return allocation;
}
