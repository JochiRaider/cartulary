import { readdirSync } from "node:fs";

import { inspectExecutableRepositoryPath, readExecutableRepositoryJSON } from "./restricted-input-boundary.mjs";
import validateTestCatalogRoutes from "../contract/generated/schema-validators/validateCartularyTestCatalogRoutes.cjs";
import { assertSchema } from "../contract/schema-validation.mjs";

// The directive names the routes and every route claim directory they name.
//cartulary:reads tools/test_catalog_routes.json contracts/reference-pack-fixtures/fixtures
export const catalogRoutesPath = "tools/test_catalog_routes.json";

const compare = (left, right) => (left < right ? -1 : left > right ? 1 : 0);

export function readCatalogRoutes(root) {
  const routes = readExecutableRepositoryJSON(root, catalogRoutesPath);
  assertSchema(validateTestCatalogRoutes, routes);
  return routes;
}

// What the routed row must select: each test named, and the file and stage
// given. A route pins what its subject depends on, so the row may select more.
function routeHolds(row, route) {
  const { tests, ...exact } = route.selector;
  const selected = new Set(row.selector.tests ?? []);
  const missing = (tests ?? []).filter((test) => !selected.has(test));
  const differing = Object.entries(exact).filter(([field, value]) => row.selector[field] !== value).map(([field]) => field);
  return [...missing.map((test) => `test ${test}`), ...differing.map((field) => `selector.${field}`)];
}

// The JSON documents directly in a claim directory that carry its schema.
function claimDocuments(root, claim) {
  const directory = inspectExecutableRepositoryPath(root, claim.directory);
  if (!directory?.stat.isDirectory()) throw new Error(`${catalogRoutesPath}: route claim directory ${claim.directory} is not a directory`);
  const documents = readdirSync(directory.absolute)
    .filter((name) => name.endsWith(".json"))
    .sort(compare)
    .map((name) => ({ path: `${claim.directory}/${name}`, document: readExecutableRepositoryJSON(root, `${claim.directory}/${name}`) }))
    .filter(({ document }) => document.schema_id === claim.schema_id);
  if (documents.length === 0) throw new Error(`${catalogRoutesPath}: route claim directory ${claim.directory} holds no ${claim.schema_id} document`);
  return documents;
}

// TH-HARNESS-REQ-807: the routes the catalog keeps for what depends on them.
// A route names its subject's row, the verification that row carries for it
// and what it selects; a route claim is a document elsewhere that names the
// owner, row and test that execute it. A routed row is implementation
// evidence. Product tests read no catalog file: these checks are theirs.
export function validateCatalogRoutes(root, catalog, routes = readCatalogRoutes(root)) {
  const failures = [];
  const keys = routes.routes.map((route) => `${route.subject}\u0000${route.row_id}`);
  if (JSON.stringify(keys) !== JSON.stringify([...keys].sort(compare)) || new Set(keys).size !== keys.length) {
    throw new Error(`${catalogRoutesPath}.routes must be sorted by subject and row and unique`);
  }
  const rowOf = (label, rowID) => {
    const row = catalog.rowByID.get(rowID);
    if (!row) failures.push(`${label} names no active row ${rowID}`);
    else if (row.claim_posture !== "implementation") failures.push(`${label} routes to ${rowID}, which is not implementation evidence`);
    return row?.claim_posture === "implementation" ? row : undefined;
  };
  for (const route of routes.routes) {
    const label = `route ${route.subject}`;
    const row = rowOf(label, route.row_id);
    if (!row) continue;
    if (!row.verification_ids.includes(route.verification_id)) failures.push(`${label}: ${route.row_id} does not carry ${route.verification_id}`);
    for (const missing of routeHolds(row, route)) failures.push(`${label}: ${route.row_id} does not select its ${missing}`);
  }
  const directories = routes.route_claims.map((claim) => claim.directory);
  if (JSON.stringify(directories) !== JSON.stringify([...directories].sort(compare)) || new Set(directories).size !== directories.length) {
    throw new Error(`${catalogRoutesPath}.route_claims must be sorted by directory and unique`);
  }
  for (const claim of routes.route_claims) {
    for (const { path, document } of claimDocuments(root, claim)) {
      const label = `route claim ${path}`;
      const fields = ["owner_id", "row_id", "test_name"];
      if (fields.some((field) => typeof document[field] !== "string")) {
        failures.push(`${label} does not name its owner, row and test`);
        continue;
      }
      const row = rowOf(label, document.row_id);
      if (!row) continue;
      if (row.owner_id !== document.owner_id) failures.push(`${label}: ${document.row_id} is owned by ${row.owner_id}, not ${document.owner_id}`);
      if (!(row.selector.tests ?? []).includes(document.test_name)) failures.push(`${label}: ${document.row_id} does not select ${document.test_name}`);
    }
  }
  if (failures.length > 0) throw new Error(`${failures.length} catalog route failures: ${failures.join("; ")}`);
  return { routes: routes.routes.length, claims: routes.route_claims.length };
}
