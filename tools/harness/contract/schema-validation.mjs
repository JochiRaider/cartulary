// Validation against one generated validator.
//
// A module that validates what it reads or writes imports the validators it
// uses from ./generated/schema-validators/ and passes them here. Its imports
// then say which schemas it depends on, and a cache key that holds the module
// holds those validators and no others (TH-HARNESS-REQ-807). The registry by
// schema ID (./schema-registry.mjs) names every validator; it is for code
// that validates documents whose schema it is handed.

/** A validator's errors as indented lines. */
export function validationErrorText(errors) {
  return (errors ?? [])
    .map((error) => `${error.instancePath || "/"} ${error.message || "is invalid"}`)
    .join("\n  ");
}

/** Throw unless `value` satisfies the generated validator `validate`. */
export function assertSchema(validate, value) {
  if (!validate(value)) {
    throw new Error(`${validate.schemaID} validation failed:\n  ${validationErrorText(validate.errors)}`);
  }
}

/**
 * Throw unless `value` satisfies the one of `validators` its `schema_id`
 * names. The list is the closed set of schemas the caller admits; a value
 * that claims any other schema is rejected like an unregistered one.
 */
export function assertSchemaOf(validators, schemaID, value) {
  const validate = validators.find((candidate) => candidate.schemaID === schemaID);
  if (!validate) throw new Error(`unregistered schema attachment ${schemaID}`);
  assertSchema(validate, value);
}
