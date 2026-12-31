// The text rules for authored migrations. They cover what an author must write
// out and what an installed catalog can no longer show. PostgreSQL's own report
// of search paths, grants and security modes is checked on a migrated database.

// A definer routine runs with the schema owner's rights, so each one is a
// decision. The installed-catalog test holds its own list on purpose: neither
// list may be derived from the other.
const securityDefinerRoutines = new Set([
  "entities_active_identifier_claims_are_valid_v1",
  "entities_rebuild_active_identifier_claims_v1",
  "entities_refresh_active_identifier_claims_v1",
  "entities_refresh_active_identifier_claims_v2",
  "entities_release_active_identifier_claims_v2",
  "entities_sync_active_identifier_claims_v1",
  "parties_active_key_claims_are_valid_v1",
  "parties_rebuild_active_key_claims_v1",
  "parties_refresh_active_key_claims_v1",
  "parties_refresh_active_key_claims_v2",
  "parties_release_active_key_claims_v2",
  "parties_sync_active_key_claims_v1",
  "revisions_incident_bundle_sequence_begin_v1",
  "revisions_incident_bundle_sequence_finish_v1",
]);

const forbiddenText = [
  ["no_transaction", /--\s*\+GOOSE\s+NO\s+TRANSACTION/u],
  ["permissive_create", /\b(?:CREATE|ADD)\s+(?:[A-Z_]+\s+){0,3}IF\s+NOT\s+EXISTS\b/u],
  ["extension_install", /\bCREATE\s+EXTENSION\b/u],
  ["replacement_ddl", /\bCREATE\s+OR\s+REPLACE\b/u],
  ["unvalidated_constraint", /\bNOT\s+VALID\b/u],
  ["unenforced_constraint", /\bNOT\s+ENFORCED\b/u],
  ["concurrent_index", /\bCREATE\s+(?:UNIQUE\s+)?INDEX\s+CONCURRENTLY\b/u],
  ["cascade_drop", /\bDROP\b[^;]*\bCASCADE\b/u],
  // A routine is created with its final search path and security mode, which the
  // rules below read. An alteration would change them unseen.
  ["routine_alteration", /\bALTER\s+(?:FUNCTION|ROUTINE|PROCEDURE)\b/u],
];

export function requireCatalogPolicy(migrations) {
  for (const { filename, source } of migrations) {
    const violations = catalogPolicyViolations(source);
    if (violations.length > 0) throw new Error(`${filename} violates the migration catalog policy: ${violations.join(", ")}`);
  }
  // Every lineage has its own name, so a second one is left over from an older
  // catalog. The runner refuses a catalog whose one name is not the current one.
  const lineages = new Set(migrations.flatMap(({ source }) => source.match(/\bcartulary\.prod_ddl_rebaseline\.v\d+\b/giu) ?? []));
  if (lineages.size > 1) throw new Error(`migration catalog names more than one lineage: ${[...lineages].sort().join(", ")}`);
}

export function catalogPolicyViolations(body) {
  const violations = [];
  const upMarkers = body.match(/^-- \+goose Up\s*$/gmu) ?? [];
  const downMarkers = body.match(/^-- \+goose Down\s*$/gmu) ?? [];
  if (upMarkers.length !== 1 || downMarkers.length !== 1 || body.indexOf("-- +goose Up") > body.indexOf("-- +goose Down")) {
    violations.push("marker_pair");
  }
  const upper = body.toUpperCase();
  for (const [code, pattern] of forbiddenText) {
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
  // No rule and no projection reads into an anonymous block.
  for (const block of up.matchAll(/\bDO\s+(?:LANGUAGE\s+\w+\s+)?(\$\w*\$)([\s\S]*?)\1/giu)) {
    if (/\b(?:CREATE|ALTER|DROP|GRANT|REVOKE|EXECUTE)\b/iu.test(block[2])) violations.push("anonymous_ddl");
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
    if (/\bSECURITY\s+DEFINER\b/iu.test(definition) && !securityDefinerRoutines.has(routineName)) {
      violations.push("routine_security_class");
    }
    if (/\bEXECUTE\b/iu.test(definition) && (!/\bSECURITY\s+DEFINER\b/iu.test(definition) || !/EXECUTE\s+pg_catalog\.format\s*\(/iu.test(definition))) {
      violations.push("routine_dynamic_sql");
    }
  }
  return [...new Set(violations)].sort();
}

function escapeRegExp(value) {
  return value.replace(/[.*+?^${}()|[\]\\]/gu, "\\$&");
}
