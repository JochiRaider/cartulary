const validInputBindings = new Set(["make_variable"]);
const validInputSources = new Set([
  "make_command_line",
  "environment",
  "makefile_default",
  "internal_default",
  "manifest",
]);
// Input types are owner data (G119): each is a kind with its parameters.
// The kinds are what the JavaScript contract and the Go planner interpret.
const inputTypeKinds = new Map([
  ["build_output_path", []],
  ["enum", []],
  ["integer", ["minimum", "maximum"]],
  ["list", ["pattern", "separator", "max_length"]],
  ["literal", ["value"]],
  ["path", []],
  ["pattern", ["pattern"]],
  ["target", []],
  ["text", ["max_length"]],
  ["url", []],
]);

/** Check the owner's input type table: unique types, known kinds, their parameters and patterns. */
export function validateInputTypes(errors, manifest) {
  const types = manifest.input_types;
  if (!Array.isArray(types) || types.length === 0) {
    errors.push("input_types must be a non-empty array");
    return new Set();
  }
  const declared = new Set();
  for (const [index, type] of types.entries()) {
    const label = `input_types[${index}]`;
    if (typeof type?.type !== "string" || declared.has(type.type)) {
      errors.push(`${label}.type must be a unique type name`);
      continue;
    }
    declared.add(type.type);
    if (!inputTypeKinds.has(type.kind)) {
      errors.push(`${label}.kind ${JSON.stringify(type.kind)} is not a kind the interpreters know`);
      continue;
    }
    for (const parameter of inputTypeKinds.get(type.kind)) {
      if (!Object.hasOwn(type, parameter)) errors.push(`${label} of kind ${type.kind} must declare ${parameter}`);
    }
    for (const field of ["pattern", "forbidden_pattern"]) {
      if (Object.hasOwn(type, field)) {
        try {
          new RegExp(type[field], "u");
        } catch {
          errors.push(`${label}.${field} is not a valid pattern`);
        }
        // Both interpreters compile the pattern: it may use no construct
        // that RE2 lacks.
        if (/\(\?[=!<]/u.test(type[field])) errors.push(`${label}.${field} uses a lookaround, which the Go interpreter cannot compile`);
      }
    }
  }
  return declared;
}
const validEmptyStringRules = new Set(["invalid", "omitted", "false"]);
const validInputNormalizations = new Set([
  "none",
  "trim",
  "trim_lowercase",
  "path_token",
]);
const validInputInvalidReasons = new Set(["usage_error", "configuration_error"]);
const validInputSummaryEmission = new Set([
  "none",
  "value",
  "redacted_value",
  "source_and_value",
]);
const validInputChildForwarding = new Set([
  "none",
  "argv",
  "runtime_env",
  "argv_and_runtime_env",
]);
const makeVariablePattern = /^[A-Z][A-Z0-9_]*$/;
const validGlobalInputTypes = new Set([
  "machine_cache_root",
  "machine_cache_path",
]);
const expectedGlobalInputs = Object.freeze([
  ["CARTULARY_MACHINE_CACHE_DIR", "machine_cache_root", "xdg_cache_home_then_home"],
  ["GO_CACHE_DIR", "machine_cache_path", "CARTULARY_MACHINE_CACHE_DIR/go/build"],
  ["GO_MOD_CACHE_DIR", "machine_cache_path", "CARTULARY_MACHINE_CACHE_DIR/go/mod"],
  ["GO_TMP_DIR", "machine_cache_path", "CARTULARY_MACHINE_CACHE_DIR/go/tmp"],
  ["CARTULARY_HARNESS_SCRATCH_ROOT", "machine_cache_path", "CARTULARY_MACHINE_CACHE_DIR/harness-scratch"],
]);

export function validateGlobalInputContract(errors, manifest) {
  const inputs = manifest.global_inputs;
  if (!Array.isArray(inputs)) {
    errors.push("global_inputs must be an array");
    return;
  }
  const actualNames = inputs.map((input) => input?.name);
  const expectedNames = expectedGlobalInputs.map(([name]) => name);
  if (JSON.stringify(actualNames) !== JSON.stringify(expectedNames)) {
    errors.push(`global_inputs must be the exact ordered set ${expectedNames.join(", ")}`);
  }
  const allowedKeys = new Set([
    "name",
    "type",
    "allowed_sources",
    "default",
    "empty_string",
    "normalization",
    "invalid_reason",
    "summary_emission",
  ]);
  for (const [index, input] of inputs.entries()) {
    const label = `global_inputs[${index + 1}]`;
    if (!input || typeof input !== "object" || Array.isArray(input)) {
      errors.push(`${label} must be an object`);
      continue;
    }
    for (const key of Object.keys(input)) {
      if (!allowedKeys.has(key)) errors.push(`${label} has unknown key ${key}`);
    }
    const expected = expectedGlobalInputs[index];
    if (!validGlobalInputTypes.has(input.type)) {
      errors.push(`${label}.type has invalid value ${JSON.stringify(input.type)}`);
    }
    if (expected && (input.type !== expected[1] || input.default !== expected[2])) {
      errors.push(`${label} must declare type=${expected[1]} default=${expected[2]}`);
    }
    const sources = input.allowed_sources;
    if (
      !Array.isArray(sources) ||
      JSON.stringify(sources) !==
        JSON.stringify(["make_command_line", "environment", "makefile_default"])
    ) {
      errors.push(`${label}.allowed_sources must declare command line, environment, and Make default precedence`);
    }
    if (input.empty_string !== "invalid") errors.push(`${label}.empty_string must be invalid`);
    if (input.normalization !== "absolute_external_path") {
      errors.push(`${label}.normalization must be absolute_external_path`);
    }
    if (input.invalid_reason !== "configuration_error") {
      errors.push(`${label}.invalid_reason must be configuration_error`);
    }
    if (input.summary_emission !== "source_and_value") {
      errors.push(`${label}.summary_emission must be source_and_value`);
    }
  }
}

export function validatePublicInputContract(errors, entry, inputTypes) {
  const contract = entry.input_contract;
  if (!contract || typeof contract !== "object" || Array.isArray(contract)) {
    errors.push(`${entry.name}.input_contract must be declared for public targets`);
    return;
  }
  const allowedKeys = new Set([
    "undeclared_make_command_line",
    "undeclared_inherited_env",
    "inputs",
    "constraints",
  ]);
  for (const key of Object.keys(contract)) {
    if (!allowedKeys.has(key)) {
      errors.push(`${entry.name}.input_contract has unknown key ${key}`);
    }
  }
  if (contract.undeclared_make_command_line !== "usage_error") {
    errors.push(`${entry.name}.input_contract.undeclared_make_command_line must be usage_error`);
  }
  if (contract.undeclared_inherited_env !== "ignore") {
    errors.push(`${entry.name}.input_contract.undeclared_inherited_env must be ignore`);
  }
  if (!Array.isArray(contract.inputs)) {
    errors.push(`${entry.name}.input_contract.inputs must be an array`);
    return;
  }
  const declaredNames = new Set(contract.inputs.map((input) => input?.name));
  if (contract.constraints !== undefined && !Array.isArray(contract.constraints)) errors.push(`${entry.name}.input_contract.constraints must be an array`);
  for (const constraint of Array.isArray(contract.constraints) ? contract.constraints : []) {
    const keys = constraint?.kind === "exactly_one" ? ["kind", "inputs"] : ["kind", "input", "required_input"];
    const names = constraint?.kind === "exactly_one" ? constraint.inputs : [constraint?.input, constraint?.required_input];
    if (!constraint || !["exactly_one", "requires"].includes(constraint.kind) ||
        Object.keys(constraint).some((key) => !keys.includes(key)) ||
        !Array.isArray(names) || names.length < 2 || new Set(names).size !== names.length ||
        names.some((name) => !declaredNames.has(name))) {
      errors.push(`${entry.name}.input_contract has an invalid constraint`);
    }
  }
  const seen = new Set();
  for (const [index, input] of contract.inputs.entries()) {
    const label = `${entry.name}.input_contract.inputs[${index + 1}]`;
    if (!input || typeof input !== "object" || Array.isArray(input)) {
      errors.push(`${label} must be an object`);
      continue;
    }
    const allowedInputKeys = new Set([
      "name",
      "binding",
      "allowed_sources",
      "required",
      "type",
      "values",
      "min",
      "max",
      "default",
      "empty_string",
      "normalization",
      "invalid_reason",
      "summary_emission",
      "child_forwarding",
    ]);
    for (const key of Object.keys(input)) {
      if (!allowedInputKeys.has(key)) {
        errors.push(`${label} has unknown key ${key}`);
      }
    }
    if (typeof input.name !== "string" || !makeVariablePattern.test(input.name)) {
      errors.push(`${label}.name must be a safe Make variable name`);
    } else if (seen.has(input.name)) {
      errors.push(`${entry.name}.input_contract.inputs contains duplicate ${input.name}`);
    } else {
      seen.add(input.name);
    }
    if (!validInputBindings.has(input.binding)) {
      errors.push(`${label}.binding must be make_variable`);
    }
    if (!Array.isArray(input.allowed_sources) || input.allowed_sources.length === 0) {
      errors.push(`${label}.allowed_sources must be a non-empty array`);
    } else {
      for (const source of input.allowed_sources) {
        if (!validInputSources.has(source)) {
          errors.push(`${label}.allowed_sources contains invalid source ${JSON.stringify(source)}`);
        }
      }
    }
    if (typeof input.required !== "boolean") {
      errors.push(`${label}.required must be a boolean`);
    }
    if (!inputTypes.has(input.type)) {
      errors.push(`${label}.type has invalid value ${JSON.stringify(input.type)}`);
    }
    if (input.type === "enum") {
      if (!Array.isArray(input.values) || input.values.length === 0) {
        errors.push(`${label}.values must be a non-empty array for enum inputs`);
      } else {
        for (const value of input.values) {
          if (typeof value !== "string" || value.trim() === "") {
            errors.push(`${label}.values contains an invalid enum token`);
          }
        }
      }
    }
    if (
      Object.hasOwn(input, "min") &&
      (!Number.isFinite(input.min) || input.min < 0)
    ) {
      errors.push(`${label}.min must be a non-negative finite number`);
    }
    if (
      Object.hasOwn(input, "max") &&
      (!Number.isFinite(input.max) || input.max < 0)
    ) {
      errors.push(`${label}.max must be a non-negative finite number`);
    }
    if (!Object.hasOwn(input, "default")) {
      errors.push(`${label}.default must be declared, using null when omitted`);
    }
    if (!validEmptyStringRules.has(input.empty_string)) {
      errors.push(`${label}.empty_string has invalid value ${JSON.stringify(input.empty_string)}`);
    }
    if (!validInputNormalizations.has(input.normalization)) {
      errors.push(`${label}.normalization has invalid value ${JSON.stringify(input.normalization)}`);
    }
    if (!validInputInvalidReasons.has(input.invalid_reason)) {
      errors.push(`${label}.invalid_reason must be usage_error or configuration_error`);
    }
    if (!validInputSummaryEmission.has(input.summary_emission)) {
      errors.push(`${label}.summary_emission has invalid value ${JSON.stringify(input.summary_emission)}`);
    }
    if (!validInputChildForwarding.has(input.child_forwarding)) {
      errors.push(`${label}.child_forwarding has invalid value ${JSON.stringify(input.child_forwarding)}`);
    }
  }
}

export function validateCommandSelectionBinding(errors, entry) {
  const binding = entry.selection_binding;
  if (binding === undefined) return;
  const identity = (value) => typeof value === "string" && /^harness\.[a-z][a-z0-9_]*$/u.test(value);
  if (!binding || typeof binding !== "object" || Array.isArray(binding) || !["fixed", "selector", "owner_or_suite"].includes(binding.kind)) {
    errors.push(`${entry.name}.selection_binding has an unknown kind`);
    return;
  }
  const keys = binding.kind === "fixed" ? ["kind", "selection", "browser_mode"] : ["kind", "input", "variants", "default_selection"];
  if (Object.keys(binding).some((key) => !keys.includes(key))) errors.push(`${entry.name}.selection_binding has unknown fields`);
  if (binding.browser_mode !== undefined && binding.browser_mode !== "snapshot_update") errors.push(`${entry.name}.selection_binding has invalid browser mode`);
  if (binding.kind === "fixed") {
    if (!identity(binding.selection)) errors.push(`${entry.name}.selection_binding requires a canonical selection`);
    return;
  }
  const input = entry.input_contract?.inputs.find((candidate) => candidate.name === binding.input);
  if (!input || input.type !== "enum") errors.push(`${entry.name}.selection_binding requires a declared enum selector`);
  if (!binding.variants || typeof binding.variants !== "object" || Array.isArray(binding.variants) ||
      !Object.values(binding.variants).every(identity) ||
      JSON.stringify(Object.keys(binding.variants).sort()) !== JSON.stringify([...(input?.values ?? [])].sort())) {
    errors.push(`${entry.name}.selection_binding must bind every selector value exactly once`);
  }
  if (binding.default_selection !== undefined && (!identity(binding.default_selection) || input?.required || input?.default !== null)) {
    errors.push(`${entry.name}.selection_binding default requires an optional selector without a value default`);
  }
}
