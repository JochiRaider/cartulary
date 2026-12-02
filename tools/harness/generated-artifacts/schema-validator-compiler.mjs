import { readFileSync } from "node:fs";
import path from "node:path";
import { createRequire } from "node:module";
import Ajv2020 from "ajv/dist/2020.js";
import standaloneCode from "ajv/dist/standalone/index.js";
import equalRuntime from "ajv/dist/runtime/equal.js";
import { _ } from "ajv/dist/compile/codegen/index.js";

/**
 * A schema's family: its ID without the version. The registry holds one
 * version of each family, so a family names its schema across versions.
 */
export function schemaFamily(schemaID) {
  return schemaID.replace(/\.v[0-9]+$/u, "");
}

/**
 * The generated validator's file name. It names the schema's family, not its
 * version, so a schema bump changes the validator's bytes and not its name,
 * and no module that imports it changes (G118).
 */
export function validatorFilename(reference) {
  const name = schemaFamily(reference).split(/[^A-Za-z0-9]+/u).filter(Boolean)
    .map((part) => `${part[0].toUpperCase()}${part.slice(1)}`).join("");
  return `validate${name}.cjs`;
}

/**
 * The registry's schemas by family and by Go package name. The registry
 * holds one version of each family, and no two families share a package
 * name; either would give two schemas one generated name.
 */
export function registeredFamilies(attachments) {
  const families = new Map(), packages = new Map();
  for (const { schema_id: schemaID } of attachments) {
    const family = schemaFamily(schemaID), name = schemaIDPackage(schemaID);
    if (families.has(family)) throw new Error(`schema family ${family} is registered as ${families.get(family)} and ${schemaID}`);
    if (packages.has(name)) throw new Error(`schemas ${packages.get(name)} and ${schemaID} share the Go package ${name}`);
    families.set(family, schemaID);
    packages.set(name, schemaID);
  }
  return { families, packages };
}

/**
 * The registered attachment of a schema family: its current ID and the path
 * of its schema. Generation reads it by family, so a bump edits the registry
 * and the schema alone.
 */
export function registeredSchema(registry, family) {
  const entry = registry.attachments.find((candidate) => schemaFamily(candidate.schema_id) === family);
  if (!entry) throw new Error(`schema family ${family} is not registered`);
  return entry;
}

/**
 * A validator file name that carries the schema's version, for generated
 * validator sets outside the harness registry whose loaders name the version
 * they read (the reference-pack source audits).
 */
export function versionedValidatorFilename(reference) {
  const name = reference.split(/[^A-Za-z0-9]+/u).filter(Boolean)
    .map((part) => `${part[0].toUpperCase()}${part.slice(1)}`).join("");
  return `validate${name}.cjs`;
}

/**
 * The Go package that holds a schema's current ID: its family without the
 * `cartulary.` prefix, the separators removed.
 */
export function schemaIDPackage(schemaID) {
  return schemaFamily(schemaID).replace(/^cartulary\./u, "").replace(/[^a-z0-9]/gu, "");
}

function inlineRuntimeHelpers(source, modules) {
  const helper = `
function cartularyUcs2Length(value) {
  let length = 0;
  for (let index = 0; index < value.length; index += 1) {
    length += 1;
    const code = value.charCodeAt(index);
    if (code >= 0xd800 && code <= 0xdbff && index + 1 < value.length) {
      const next = value.charCodeAt(index + 1);
      if (next >= 0xdc00 && next <= 0xdfff) index += 1;
    }
  }
  return length;
}
`;
  let rewritten = source.replace(
    /const (func\d+) = require\("ajv\/dist\/runtime\/ucs2length"\)\.default;/gu,
    "const $1 = cartularyUcs2Length;",
  );
  if (rewritten.includes('require("ajv/dist/runtime/equal").default')) {
    const runtimeRequire = createRequire(import.meta.resolve("ajv/dist/runtime/equal.js"));
    const license = readFileSync(path.join(path.dirname(runtimeRequire.resolve("fast-deep-equal")), "LICENSE"), "utf8");
    // Embed the pinned validator's own equality function, preserving its exact
    // semantics and license without imposing an installed-package dependency.
    rewritten = `/* ${license.replaceAll("*/", "* /")} */\nconst cartularyEqual = (${equalRuntime.default.toString()});\n${rewritten.replaceAll('require("ajv/dist/runtime/equal").default', "cartularyEqual")}`;
  }
  // Only the generated sibling closure may remain. Bootstrap does not need AJV
  // or installed packages, and arbitrary compiler runtime imports fail closed.
  const checked = rewritten.replace(/\brequire\(("(?:[^"\\]|\\.)*")\)/gu, (call, argument) =>
    modules.has(JSON.parse(argument)) ? "generatedValidator" : call);
  if (/\brequire\s*\(/u.test(checked) || /^\s*import\s/mu.test(checked)) {
    throw new Error(`foundation validator generation produced a runtime dependency: ${checked.match(/require\([^)]*\)/u)?.[0] ?? "import"}`);
  }
  return `${helper}\n${rewritten}`;
}

// This adapter is deliberately confined to the pinned generation-time compiler.
// AJV's standalone emitter accepts code for its external scope values. Link only
// exact compiled-function identities; never infer equivalence from schema text
// or rewrite validation bodies. Anonymous/local references retain AJV's closure.
function linkCompiledReferences(validators) {
  const modules = new Map([...validators].map(([reference, validate]) => [validate, validatorFilename(reference)]));
  const seen = new Set(), linked = new Set();
  function visit(validate) {
    if (seen.has(validate)) return;
    seen.add(validate);
    if (!validate?.source?.scopeValues) throw new Error("unsupported standalone validator source");
    for (const names of Object.values(validate.source.scopeValues)) for (const name of names) {
      const ref = name.value?.ref;
      const wrapper = name.prefix === "root" || name.prefix === "wrapper";
      const dependency = name.prefix === "validate" ? ref : wrapper ? ref?.validate : null;
      if (typeof dependency !== "function") continue;
      const file = modules.get(dependency);
      if (file && !linked.has(name)) {
        if (name.value.code) throw new Error("unexpected compiled reference code");
        const requireCode = _`require(${`./${file}`})`;
        name.value.code = wrapper ? _`{validate: ${requireCode}}` : requireCode;
        linked.add(name);
      }
      visit(dependency);
    }
  }
  validators.forEach(visit);
}

/** The schema IDs a schema refers to outside itself. */
export function externalReferences(value, references = new Set()) {
  if (Array.isArray(value)) {
    value.forEach((entry) => { externalReferences(entry, references); });
    return references;
  }
  if (!value || typeof value !== "object") return references;
  for (const [key, child] of Object.entries(value)) {
    if (key === "$ref" && typeof child === "string" && !child.startsWith("#")) {
      references.add(child.split("#", 1)[0]);
    } else {
      externalReferences(child, references);
    }
  }
  return references;
}

// Registered roots form a lazy generated module graph. Small definition
// fragments stay in their compiled closure: separate modules for those cost
// more than their duplicated code. The ordinary module loader owns sharing.
//
// Each root is compiled by a compiler of its own that holds only the schemas
// the root refers to, transitively. The compiler numbers the functions and
// constants it emits in the order it meets them, so one compiler for every
// schema made each module's bytes depend on every other schema: adding or
// renaming one schema rewrote most validator files, and with them every cache
// key that held one (G111). A root's module now changes only when its own
// schema, or one it refers to, does.
export function compileStandaloneValidators(schemas) {
  const byID = new Map(schemas.map((schema) => [schema.$id, schema]));
  const filenames = new Set();
  for (const reference of byID.keys()) {
    const file = validatorFilename(reference);
    if (filenames.has(file)) throw new Error(`colliding generated validator filename: ${file}`);
    filenames.add(file);
  }
  const modules = new Set([...filenames].map((file) => `./${file}`));
  const compiled = new Map();
  for (const reference of byID.keys()) {
    // The root first, then what it refers to, each level in name order.
    const closure = [reference];
    for (let index = 0; index < closure.length; index += 1) {
      for (const referenced of [...externalReferences(byID.get(closure[index]))].sort()) {
        if (!byID.has(referenced)) throw new Error(`unresolved generated validator: ${referenced}`);
        if (!closure.includes(referenced)) closure.push(referenced);
      }
    }
    const ajv = new Ajv2020({
      // Runtime validation needs a rejection witness, not every possible error.
      // Stop once rejection is established, including within failed union arms.
      allErrors: false,
      code: { esm: false, source: true },
      inlineRefs: false,
      strict: false,
      validateFormats: false,
      validateSchema: true,
    });
    for (const member of closure) ajv.addSchema(byID.get(member), member);
    const validators = new Map(closure.map((member) => {
      const validate = ajv.getSchema(member);
      if (!validate) throw new Error(`unresolved generated validator: ${member}`);
      return [member, validate];
    }));
    linkCompiledReferences(validators);
    // A module names its schema, so a caller that imports it reports which
    // schema a value failed without a registry by ID.
    compiled.set(reference, `${inlineRuntimeHelpers(standaloneCode(ajv, validators.get(reference)), modules)}\nmodule.exports.schemaID = ${JSON.stringify(reference)};`);
  }
  return compiled;
}
