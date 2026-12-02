import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import path from "node:path";

import { executableRepositoryPaths } from "../test-catalog/index.mjs";

// A schema's version is one fact (G118, TH-HARNESS-REQ-807 schema registry).
// Generation names each registered schema's current ID: a Go package of its
// own under internal/testutil/schemaids, and the `schemaID` of the generated
// JavaScript validator, whose module is named for the schema's family. Harness
// code refers to those names, never to the ID as a string, so a version bump
// edits the schema and its registry entry and no code. This check refuses a
// registered schema ID inside a string token of harness Go, JavaScript or
// TypeScript code, where comments and regular expressions are not strings,
// and anywhere in a harness shell script: shell has no tokens to tell apart,
// and it asks cartulary_schema_id (contract/schema-id.sh) for an ID. Data
// files keep their IDs: a JSON document names its own schema. The files are
// the checkout's executable source, tracked or not, as the source snapshot
// holds them, so a verdict never depends on what Git has staged (G122).

// Harness code: the harness tools, its binaries and release evidence, and
// test support. Product generators (contract, protocol and catalog
// generation, OpenAPI tooling, reference-pack modules) own product contracts
// and run in hermetic copies that hold none of the harness's generated names.
const scope = [
  "tools/harness", "tools/harnessruntime", "tools/harnessbuild", "tools/testservices", "tools/objectstoreprobe", "tools/sourcecheck",
  "tools/otel", "tools/release-evidence", "internal/testutil",
];
const goFiles = /\.go$/u;
const scriptFiles = /\.(?:[cm]?js|[cm]?ts|tsx)$/u;
const shellFiles = /\.(?:sh|bash)$/u;

/**
 * The roots of the Go modules nested in the checkout: their code cannot
 * import the root module's packages, so their Go files are outside the rule.
 */
function nestedGoModules(candidates) {
  return candidates.filter((file) => file !== "go.mod" && file.endsWith("/go.mod")).map((file) => file.slice(0, -"/go.mod".length));
}

/** The generated paths policy's roots and files, which generation owns. */
function generatedPaths(root) {
  const policy = JSON.parse(readFileSync(path.join(root, "tools/generated_artifact_policy.json"), "utf8"));
  const roots = policy.generated_roots.map((entry) => entry.path);
  const files = new Set(policy.generated_files.map((entry) => (typeof entry === "string" ? entry : entry.path)));
  return (file) => files.has(file) || roots.some((directory) => file.startsWith(`${directory}/`));
}

/** Go string tokens: interpreted, raw and rune literals, outside comments. */
export function goStrings(source) {
  const strings = [];
  for (let index = 0; index < source.length;) {
    const character = source[index];
    if (character === "/" && source[index + 1] === "/") {
      index = source.indexOf("\n", index);
      if (index < 0) break;
    } else if (character === "/" && source[index + 1] === "*") {
      const end = source.indexOf("*/", index + 2);
      index = end < 0 ? source.length : end + 2;
    } else if (character === "`") {
      const end = source.indexOf("`", index + 1);
      const stop = end < 0 ? source.length : end + 1;
      strings.push({ offset: index, text: source.slice(index, stop) });
      index = stop;
    } else if (character === "\"" || character === "'") {
      let end = index + 1;
      while (end < source.length && source[end] !== character && source[end] !== "\n") end += source[end] === "\\" ? 2 : 1;
      strings.push({ offset: index, text: source.slice(index, end + 1) });
      index = end + 1;
    } else {
      index += 1;
    }
  }
  return strings;
}

/** JavaScript and TypeScript string and template tokens, from the parsed source. */
export function scriptStrings(ts, file, source) {
  return scanScript(ts, file, source).strings;
}

// One validation style (G117). A module validates with the generated
// validators it imports, through assertSchema. The registry by schema ID is
// for a schema the module receives as data, such as a document's own
// schema_id; a registry call whose schema is an imported validator's
// schemaID, directly or through a constant, names a validator the module
// already holds. The contract facade that re-exported the registry is gone.
//
// A helper that takes a schema ID and validates through the registry hides
// the same thing one call away: its caller holds the validator and hands over
// only the ID. So a call that passes an imported validator's schemaID to a
// function that validates by ID with that parameter is refused as well,
// whether the function calls the registry itself or passes the parameter on
// to one that does. Such a helper takes the validator; a helper whose callers
// read the ID from data keeps its ID parameter.
const registryCalls = new Set(["validateSchemaSync", "validateSchema"]);
const facadePath = "tools/harness/contract/index.mjs";

/**
 * A script's string tokens, and its findings against the validation style:
 * an import of the deleted facade, and a registry call on a validator's own
 * schemaID. For the forwarding rule, which crosses scripts, it also reports
 * the functions the script declares (`functions`), the parameters they hand
 * to the registry (`validates`) or to another function (`forwards`), and the
 * calls that pass a validator's schemaID (`passes`). A parameter or argument
 * is named by its slot: its position, or position and property where an
 * object is destructured or written out, as in "2" and "0.schemaID".
 */
export function scanScript(ts, file, source) {
  const kind = /\.(?:[cm]?ts|tsx)$/u.test(file) ? ts.ScriptKind.TS : ts.ScriptKind.JS;
  const parsed = ts.createSourceFile(file, source, ts.ScriptTarget.Latest, true, kind);
  const strings = [], style = [];
  const functions = new Set(), validates = [], forwards = [], passes = [];
  const line = (node) => parsed.getLineAndCharacterOfPosition(node.getStart(parsed)).line + 1;
  const validators = new Set(), constants = new Map();
  for (const statement of parsed.statements) {
    if (!ts.isImportDeclaration(statement)) continue;
    const specifier = statement.moduleSpecifier.text;
    if (specifier.startsWith(".") && path.posix.join(path.posix.dirname(file), specifier) === facadePath) {
      style.push({ line: line(statement), finding: "imports the deleted contract facade; import the module that defines the name" });
    }
    if (specifier.includes("schema-validators/") && statement.importClause?.name) validators.add(statement.importClause.name.text);
  }
  const validatorID = (node) => ts.isPropertyAccessExpression(node) && node.name.text === "schemaID" && ts.isIdentifier(node.expression) &&
    validators.has(node.expression.text) ? node.expression.text : null;
  const declare = (node) => {
    if (ts.isVariableDeclaration(node) && ts.isIdentifier(node.name) && node.initializer && validatorID(node.initializer)) {
      constants.set(node.name.text, validatorID(node.initializer));
    }
    ts.forEachChild(node, declare);
  };
  declare(parsed);
  const validatorOf = (node) => validatorID(node) ?? (ts.isIdentifier(node) ? constants.get(node.text) ?? null : null);
  // The name a function is called by: its own, or the variable it is bound to.
  const calledAs = (node) => {
    if (ts.isFunctionDeclaration(node)) return node.name?.text ?? null;
    const named = (ts.isArrowFunction(node) || ts.isFunctionExpression(node)) && ts.isVariableDeclaration(node.parent);
    return named && ts.isIdentifier(node.parent.name) ? node.parent.name.text : null;
  };
  const boundNames = (name) => ts.isIdentifier(name) ? [name.text]
    : (name.elements ?? []).flatMap((element) => ts.isOmittedExpression(element) ? [] : boundNames(element.name));
  const parameterSlots = (node) => node.parameters.flatMap((parameter, index) => {
    if (parameter.dotDotDotToken) return [];
    if (ts.isIdentifier(parameter.name)) return [[parameter.name.text, String(index)]];
    if (!ts.isObjectBindingPattern(parameter.name)) return [];
    return parameter.name.elements.flatMap((element) => {
      const property = element.propertyName ?? element.name;
      return !element.dotDotDotToken && ts.isIdentifier(element.name) && ts.isIdentifier(property) ? [[element.name.text, `${index}.${property.text}`]] : [];
    });
  });
  const argumentSlots = (call) => call.arguments.flatMap((argument, index) => {
    if (!ts.isObjectLiteralExpression(argument)) return [[String(index), argument]];
    return argument.properties.flatMap((property) => {
      if (ts.isShorthandPropertyAssignment(property)) return [[`${index}.${property.name.text}`, property.name]];
      return ts.isPropertyAssignment(property) && ts.isIdentifier(property.name) ? [[`${index}.${property.name.text}`, property.initializer]] : [];
    });
  });
  // `parameters` holds the parameters in scope by name: the function and slot
  // of one a named function declares, null for any other.
  const visit = (node, parameters) => {
    if (ts.isStringLiteral(node) || ts.isNoSubstitutionTemplateLiteral(node) || ts.isTemplateHead(node) ||
      ts.isTemplateMiddle(node) || ts.isTemplateTail(node)) {
      strings.push({ offset: node.getStart(parsed), text: node.getText(parsed) });
    }
    let inner = parameters;
    if (ts.isFunctionLike(node) && node.parameters) {
      const name = calledAs(node);
      if (name) functions.add(name);
      inner = new Map(parameters);
      for (const parameter of node.parameters) for (const local of boundNames(parameter.name)) inner.set(local, null);
      if (name) for (const [local, slot] of parameterSlots(node)) inner.set(local, { name, slot });
    }
    if (ts.isCallExpression(node) && ts.isIdentifier(node.expression) && node.arguments.length) {
      const callee = node.expression.text;
      if (registryCalls.has(callee)) {
        const [id] = node.arguments;
        const validator = validatorOf(id);
        if (validator) style.push({ line: line(node), finding: `validates by ID with ${validator}'s own schemaID; call assertSchema(${validator}, value)` });
        else if (ts.isIdentifier(id) && parameters.get(id.text)) validates.push(parameters.get(id.text));
      } else {
        for (const [slot, value] of argumentSlots(node)) {
          if (ts.isIdentifier(value) && parameters.has(value.text)) {
            if (parameters.get(value.text)) forwards.push({ ...parameters.get(value.text), to: callee, toSlot: slot });
          } else if (validatorOf(value)) {
            passes.push({ line: line(node), to: callee, slot, validator: validatorOf(value) });
          }
        }
      }
    }
    ts.forEachChild(node, (child) => visit(child, inner));
  };
  visit(parsed, new Map());
  return { strings, style, functions, validates, forwards, passes };
}

/**
 * The functions that validate by ID, as name → script → slots, from the
 * scanned scripts: those that hand a parameter to the registry, and those
 * that pass a parameter on to one of them.
 */
function functionsValidatingByID(scans) {
  const helpers = new Map();
  const add = (file, name, slot) => {
    if (!helpers.has(name)) helpers.set(name, new Map());
    if (!helpers.get(name).has(file)) helpers.get(name).set(file, new Set());
    const slots = helpers.get(name).get(file);
    if (slots.has(slot)) return false;
    slots.add(slot);
    return true;
  };
  for (const [file, scan] of scans) for (const { name, slot } of scan.validates) add(file, name, slot);
  for (let grown = true; grown;) {
    grown = false;
    for (const [file, scan] of scans) {
      for (const { name, slot, to, toSlot } of scan.forwards) {
        if (slotsValidatingByID(helpers, scan, file, to).has(toSlot) && add(file, name, slot)) grown = true;
      }
    }
  }
  return helpers;
}

/**
 * The slots at which `name`, as the scanned script `file` calls it, validates
 * by ID. A script's own function of that name is the one it calls; any other
 * name is matched against every scanned function of that name.
 */
function slotsValidatingByID(helpers, scan, file, name) {
  const scripts = helpers.get(name) ?? new Map();
  if (scan.functions.has(name)) return scripts.get(file) ?? new Set();
  return new Set([...scripts.values()].flatMap((slots) => [...slots]));
}

/**
 * The registered schema IDs written as strings in harness code, as
 * `<file>:<line> <schema ID>` findings in file order.
 */
export function findSchemaIdentifierLiterals(root, { files = null } = {}) {
  const registry = JSON.parse(readFileSync(path.join(root, "tools/harness_schema_attachments.json"), "utf8"));
  const ids = registry.attachments.map((entry) => entry.schema_id).sort((a, b) => b.length - a.length);
  const generated = generatedPaths(root);
  const ts = createRequire(import.meta.url)("typescript");
  const candidates = files ?? executableRepositoryPaths(root, { includes: scope, untracked: true });
  const nested = nestedGoModules(candidates);
  const findings = [];
  for (const file of candidates) {
    if (generated(file) || file.includes("/testdata/") || !(goFiles.test(file) || scriptFiles.test(file) || shellFiles.test(file))) continue;
    if (goFiles.test(file) && nested.some((module) => file.startsWith(`${module}/`))) continue;
    const source = readFileSync(path.join(root, file), "utf8");
    if (!ids.some((id) => source.includes(id))) continue;
    if (shellFiles.test(file)) {
      source.split("\n").forEach((text, index) => {
        const id = ids.find((candidate) => text.includes(candidate));
        if (id) findings.push(`${file}:${index + 1} ${id}`);
      });
      continue;
    }
    const strings = goFiles.test(file) ? goStrings(source) : scriptStrings(ts, file, source);
    for (const { offset, text } of strings) {
      const id = ids.find((candidate) => text.includes(candidate));
      if (id) findings.push(`${file}:${source.slice(0, offset).split("\n").length} ${id}`);
    }
  }
  return findings;
}

/**
 * Harness scripts that break the validation style, as `<file>:<line>
 * <finding>` in file order.
 */
export function findValidationStyleViolations(root, { files = null } = {}) {
  const generated = generatedPaths(root);
  const ts = createRequire(import.meta.url)("typescript");
  const sources = new Map();
  for (const file of files ?? executableRepositoryPaths(root, { includes: scope, untracked: true })) {
    if (generated(file) || file.includes("/testdata/") || !scriptFiles.test(file)) continue;
    sources.set(file, readFileSync(path.join(root, file), "utf8"));
  }
  // A script can break the style only where it names the registry, the
  // facade, or a function that validates by ID. Those functions are found as
  // scripts are scanned, so scanning repeats until no unscanned script names
  // one that is new.
  const scans = new Map();
  let helpers = new Map();
  for (let names = ["validateSchema", "index.mjs"]; names.length > 0;) {
    for (const [file, source] of sources) {
      if (!scans.has(file) && names.some((name) => source.includes(name))) scans.set(file, scanScript(ts, file, source));
    }
    const known = helpers;
    helpers = functionsValidatingByID(scans);
    names = [...helpers.keys()].filter((name) => !known.has(name));
  }
  const findings = [];
  for (const file of sources.keys()) {
    const scan = scans.get(file);
    if (!scan) continue;
    const forwarded = scan.passes.filter(({ to, slot }) => slotsValidatingByID(helpers, scan, file, to).has(slot)).map(({ line, to, validator }) => ({
      line, finding: `passes ${validator}'s own schemaID to ${to}, which validates by ID; pass ${validator} and call assertSchema(${validator}, value)`,
    }));
    for (const { line, finding } of [...scan.style, ...forwarded].sort((a, b) => a.line - b.line)) findings.push(`${file}:${line} ${finding}`);
  }
  return findings;
}

// Vitest is reached through one adapter (G128): only modules under
// adapterDirectory name Vitest's Node API or worker interface, so a Vitest
// release is adopted there and nowhere else.
const adapterDirectory = "tools/harness/execution/vitest/";
// Built from parts, so this rule does not find its own definition.
const vitestEntries = new Set(["node", "worker"].map((entry) => `vitest/${entry}`));

/**
 * Harness scripts outside the Vitest adapter that name Vitest's Node API or
 * worker interface, as `<file>:<line> <entry>` in file order.
 */
export function findVitestBoundaryViolations(root, { files = null } = {}) {
  const generated = generatedPaths(root);
  const ts = createRequire(import.meta.url)("typescript");
  const findings = [];
  for (const file of files ?? executableRepositoryPaths(root, { includes: scope, untracked: true })) {
    if (generated(file) || file.startsWith(adapterDirectory) || !scriptFiles.test(file)) continue;
    const source = readFileSync(path.join(root, file), "utf8");
    if (![...vitestEntries].some((entry) => source.includes(entry))) continue;
    for (const { offset, text } of scriptStrings(ts, file, source)) {
      const entry = text.slice(1, -1);
      if (vitestEntries.has(entry)) findings.push(`${file}:${source.slice(0, offset).split("\n").length} ${entry}`);
    }
  }
  return findings;
}

// One builder per document family (G131): a test that needs a harness
// document builds it through its family's builder, so a field a schema adds is
// given in one place. A family's documents are written by hand, as an object
// literal whose schema_id is a generated validator's schemaID, in one test or
// test-support module at most.
const testModules = /\/tests\/|\/test-support\/|\/test-[^/]*$|\.test\.|fixture/u;

/** The families each module builds by hand: the validator modules its literals name. */
export function handBuiltFamilies(ts, file, source) {
  const kind = /\.(?:[cm]?ts|tsx)$/u.test(file) ? ts.ScriptKind.TS : ts.ScriptKind.JS;
  const parsed = ts.createSourceFile(file, source, ts.ScriptTarget.Latest, true, kind);
  const validators = new Map();
  for (const statement of parsed.statements) {
    if (ts.isImportDeclaration(statement) && statement.moduleSpecifier.text.includes("schema-validators/") && statement.importClause?.name) {
      validators.set(statement.importClause.name.text, path.posix.basename(statement.moduleSpecifier.text).replace(/^validateCartulary|\.cjs$/gu, ""));
    }
  }
  const families = new Set();
  const visit = (node) => {
    // A builder module's `document(validateX)` builds family X.
    if (ts.isCallExpression(node) && ts.isIdentifier(node.expression) && node.expression.text === "document" && node.arguments.length === 1 &&
      ts.isIdentifier(node.arguments[0]) && validators.has(node.arguments[0].text)) {
      families.add(validators.get(node.arguments[0].text));
    }
    if (ts.isPropertyAssignment(node) && node.name.getText(parsed) === "schema_id" && ts.isObjectLiteralExpression(node.parent) &&
      ts.isPropertyAccessExpression(node.initializer) && node.initializer.name.text === "schemaID" &&
      ts.isIdentifier(node.initializer.expression) && validators.has(node.initializer.expression.text)) {
      families.add(validators.get(node.initializer.expression.text));
    }
    ts.forEachChild(node, visit);
  };
  visit(parsed);
  return families;
}

/**
 * The document families harness test code builds by hand in more than one
 * module, as `<family>: <module>, <module>` findings.
 */
export function findHandBuiltDocuments(root, { files = null } = {}) {
  const generated = generatedPaths(root);
  const ts = createRequire(import.meta.url)("typescript");
  const builders = new Map();
  for (const file of files ?? executableRepositoryPaths(root, { includes: scope, untracked: true })) {
    if (generated(file) || !scriptFiles.test(file) || !testModules.test(file)) continue;
    const source = readFileSync(path.join(root, file), "utf8");
    if (!source.includes(".schemaID")) continue;
    for (const family of handBuiltFamilies(ts, file, source)) {
      if (!builders.has(family)) builders.set(family, new Set());
      builders.get(family).add(file);
    }
  }
  return [...builders].filter(([, modules]) => modules.size > 1).sort(([a], [b]) => a.localeCompare(b))
    .map(([family, modules]) => `${family}: ${[...modules].sort().join(", ")}`);
}

/**
 * Throw when harness code writes a registered schema ID as a string, breaks
 * the validation style, reaches Vitest outside its adapter, or builds one
 * document family by hand in more than one test module.
 */
export function validateSchemaIdentifierLiterals(root) {
  const findings = findSchemaIdentifierLiterals(root);
  if (findings.length > 0) {
    throw new Error(`schema IDs written as strings in harness code (use the generated schemaids package or the validator's schemaID): ${findings.join("; ")}`);
  }
  const style = findValidationStyleViolations(root);
  if (style.length > 0) throw new Error(`harness validation style: ${style.join("; ")}`);
  const vitest = findVitestBoundaryViolations(root);
  if (vitest.length > 0) throw new Error(`Vitest reached outside ${adapterDirectory}; take it from the adapter: ${vitest.join("; ")}`);
  const documents = findHandBuiltDocuments(root);
  if (documents.length > 0) throw new Error(`harness documents built by hand in more than one test module (give the family one builder and call it): ${documents.join("; ")}`);
}
