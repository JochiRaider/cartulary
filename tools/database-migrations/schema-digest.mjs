import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import path from "node:path";

import { readMigrationCatalog } from "./migration-catalog.mjs";

/**
 * The digest that names the schema of this checkout in measurement evidence.
 * The harness computes it in Go from the migrations and the library version it
 * was built with. The benchmark check repeats it here from the files alone.
 */
export function currentSchemaDigest(root) {
  //cartulary:reads go.mod
  const version = /^\s*github\.com\/pressly\/goose\/v3\s+(\S+)/mu.exec(readFileSync(path.join(root, "go.mod"), "utf8"))?.[1];
  if (!version) throw new Error("go.mod requires no released version of the migration library");
  return schemaDigest(version, readMigrationCatalog(root));
}

/** SchemaHash in internal/modules/database_migrations/source.go is the same function. */
export function schemaDigest(libraryVersion, migrations) {
  const hash = createHash("sha256");
  for (const part of [`cartulary-postgres-migrate/goose/${libraryVersion}`, ...migrations.flatMap(({ filename, source }) => [filename, source])]) {
    hash.update(part).update("\0");
  }
  return hash.digest("hex");
}
