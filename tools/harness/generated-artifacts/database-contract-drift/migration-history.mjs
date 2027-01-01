import path from "node:path";

import { migrationRoot, migrationVersion, readMigrationCatalog } from "../../../database-migrations/migration-catalog.mjs";
import { readJsonObject } from "../../contract/json-shape.mjs";
import { assertSchema } from "../../contract/schema-validation.mjs";
import validateMigrationHistoryManifest from "../../contract/generated/schema-validators/validateCartularyMigrationHistoryManifest.cjs";

const historyPath = "tools/migration_history_manifest.json";

export function validateMigrationHistoryManifestShape(file) {
  const manifest = readJsonObject(file, file);
  assertSchema(validateMigrationHistoryManifest, manifest);
  for (const [index, { version, filename }] of manifest.entries.entries()) {
    if (version !== index + 1) throw new Error(`${file} entries must count up from version 1 without a gap: expected ${index + 1}, found ${version}`);
    if (migrationVersion(filename) !== version) throw new Error(`${file} version ${version} names a file of another version: ${filename}`);
  }
  return manifest;
}

/**
 * Compare the authored migrations with their record. The record is written by
 * hand and no generator touches it. A database keeps only the version of a
 * migration, so nothing else would notice that an applied file was edited.
 */
export function validateMigrationHistory(root) {
  const { entries } = validateMigrationHistoryManifestShape(path.join(root, historyPath));
  const migrations = readMigrationCatalog(root);
  for (const { version, filename, sha256 } of migrations) {
    const entry = entries[version - 1];
    if (!entry) {
      throw new Error(`${filename} has no entry in ${historyPath}. Add ${JSON.stringify({ version, filename, sha256 })}`);
    }
    if (entry.filename !== filename) {
      throw new Error(`${historyPath} records version ${version} as ${entry.filename}, but ${migrationRoot} holds ${filename}. An accepted migration keeps its name`);
    }
    if (entry.sha256 !== sha256) {
      throw new Error(
        `${filename} differs from its entry in ${historyPath}: its SHA-256 is ${sha256}, the entry holds ${entry.sha256}. An accepted migration never changes, so append a new one. Update the entry only for a migration that has not landed yet`,
      );
    }
  }
  if (entries.length > migrations.length) {
    throw new Error(`${historyPath} records ${entries[migrations.length].filename}, which ${migrationRoot} does not hold. An accepted migration is never removed`);
  }
  return migrations;
}
