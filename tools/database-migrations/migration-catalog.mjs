import { createHash } from "node:crypto";
import { readFileSync, readdirSync } from "node:fs";
import path from "node:path";

export const migrationRoot = "db/migrations";
// source.go in internal/modules/database_migrations holds this rule and the
// directive rule too. The tests of both languages run shared-cases.json.
const filenamePattern = /^(\d{5})_[a-z0-9]+(?:_[a-z0-9]+)*\.sql$/u;

/**
 * The authored migrations in version order. The generator, the history check
 * and the ownership check all read them here, so none of them can pass over a
 * file that another one counts.
 */
export function readMigrationCatalog(root) {
  const directory = path.join(root, migrationRoot);
  const filenames = readdirSync(directory).filter((name) => name.endsWith(".sql")).sort();
  if (filenames.length === 0) throw new Error(`${migrationRoot} holds no migration`);
  return filenames.map((filename, index) => {
    const version = index + 1;
    if (migrationVersion(filename) !== version) {
      throw new Error(`${migrationRoot} versions must count up from 1 without a gap: expected ${String(version).padStart(5, "0")}, found ${filename}`);
    }
    const body = readFileSync(path.join(directory, filename));
    const source = body.toString("utf8");
    requireMigrationDirectives(filename, source);
    return { version, filename, sha256: createHash("sha256").update(body).digest("hex"), source };
  });
}

/**
 * One Up and one Down section with balanced statement blocks. Every line that
 * holds "+goose" must be one of the four directives, letter for letter, because
 * Goose obeys other spellings that a looser rule would pass over.
 */
export function requireMigrationDirectives(filename, source) {
  let up = false;
  let down = false;
  let block = false;
  for (const line of source.split("\n")) {
    if (!line.includes("+goose")) continue;
    let valid = false;
    if (line === "-- +goose Up") {
      valid = !up && !down && !block;
      up = true;
    } else if (line === "-- +goose Down") {
      valid = up && !down && !block;
      down = true;
    } else if (line === "-- +goose StatementBegin") {
      valid = up && !block;
      block = true;
    } else if (line === "-- +goose StatementEnd") {
      valid = block;
      block = false;
    }
    if (!valid) throw new Error(`${filename} has an unsupported or misplaced directive: ${JSON.stringify(line)}`);
  }
  if (!up || !down || block) throw new Error(`${filename} must contain one Up and one Down section with balanced statement blocks`);
}

export function migrationVersion(filename) {
  const match = filenamePattern.exec(filename);
  if (!match) throw new Error(`${filename} must be named with five digits and a lower_snake_case name, as in 00002_durable_change.sql`);
  return Number.parseInt(match[1], 10);
}
