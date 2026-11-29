import { createRequire } from "node:module";
import path from "node:path";
import { fileURLToPath } from "node:url";

import { validationErrorText } from "./schema-validation.mjs";

// The registry of generated validators by schema ID.
//
// It names every registered schema's validator, so whatever imports this
// module depends on all of them: a cache key that holds this module holds
// every validator file, and changes whenever any schema does. Use it only
// where the schema is not known until run time, in tools that validate
// documents they are handed. The row runners and the modules a frontend
// workspace reaches validate with the validators they import
// (./schema-validation.mjs); no Vitest unit's key holds this module
// (TH-HARNESS-REQ-807).

const requireGenerated = createRequire(import.meta.url);
let validatorRegistry = null;

// Generated validators can change inside an explicit maintenance transaction.
// Consumers discard all validated facts before crossing this generation boundary.
export function reloadSchemaValidators() {
  const generatedRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "generated");
  for (const file of Object.keys(requireGenerated.cache)) {
    if (file.startsWith(`${generatedRoot}${path.sep}`)) delete requireGenerated.cache[file];
  }
  validatorRegistry = null;
}

function compiledValidator(schemaID) {
  if (validatorRegistry === null) {
    const generated = requireGenerated("./generated/foundation-schema-validators.cjs");
    validatorRegistry = generated.foundationSchemaValidators ?? {};
  }
  return Object.hasOwn(validatorRegistry, schemaID) ? validatorRegistry[schemaID] : null;
}

// Schema compilation is a generation responsibility. Both public validation
// forms use the same lazy registry and reject unregistered schema identities.
export async function validateSchema(schemaID, value) {
  validateSchemaSync(schemaID, value);
}

export function validateSchemaSync(schemaID, value) {
  const validate = compiledValidator(schemaID);
  if (!validate) throw new Error(`unregistered schema attachment ${schemaID}`);
  if (!validate(value)) {
    throw new Error(`${schemaID} validation failed:\n  ${validationErrorText(validate.errors)}`);
  }
}
