import path from "node:path";
import ts from "typescript";
import { admitsFrontendSource } from "./frontend-module-resolution.mjs";

// The selector contract is the set of test IDs that production renders and
// tests read. A name is a member of a string-literal union that types a
// parameter of a function the contract modules export; a test-ID function is
// an exported function whose name ends in the configured suffix. Every name
// and every test-ID function must be used by production source and by test
// source, and production source must not read the test attribute. A use is
// counted where the compiler expects the contract's type, so the same word in
// unrelated text counts for nothing.

const ruleIDs = Object.freeze({
  nameUnrendered: "frontend-selector-name-unrendered",
  nameUnread: "frontend-selector-name-unread",
  functionUnrendered: "frontend-selector-function-unrendered",
  functionUnread: "frontend-selector-function-unread",
  attributeRead: "frontend-selector-attribute-read",
});

const attributeReaders = new Set(["getAttribute", "hasAttribute"]);

function normalizePath(value) {
  return value.split(path.sep).join("/");
}

function requireString(value, label) {
  if (typeof value !== "string" || value.trim() === "") {
    throw new Error(`${label} must be a non-empty string`);
  }
  return value;
}

function requirePatterns(value, label) {
  if (!Array.isArray(value) || value.length === 0) {
    throw new Error(`${label} must be a non-empty array`);
  }
  return value.map((entry, index) => requireString(entry, `${label}[${index + 1}]`));
}

export function normalizeSelectorContract(raw) {
  if (raw === undefined) return null;
  const label = "selector_contract";
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) {
    throw new Error(`${label} must be an object`);
  }
  const attribute = requireString(raw.test_attribute, `${label}.test_attribute`);
  if (!/^data-[a-z]+$/u.test(attribute)) {
    throw new Error(`${label}.test_attribute must be a one-word data attribute`);
  }
  return {
    compilerOptions: normalizePath(requireString(raw.compiler_options, `${label}.compiler_options`)),
    contractModules: requirePatterns(raw.contract_modules, `${label}.contract_modules`),
    contractSources: requirePatterns(raw.contract_sources, `${label}.contract_sources`),
    testSources: requirePatterns(raw.test_sources, `${label}.test_sources`),
    testIDFunctionSuffix: requireString(raw.test_id_function_suffix, `${label}.test_id_function_suffix`),
    testAttribute: attribute,
  };
}

function compilerOptions(root, file) {
  const host = {
    fileExists: (candidate) => admitsFrontendSource(root, candidate) && ts.sys.fileExists(candidate),
    readFile: (candidate) => (admitsFrontendSource(root, candidate) ? ts.sys.readFile(candidate) : undefined),
    readDirectory: () => [],
    useCaseSensitiveFileNames: true,
  };
  if (!host.fileExists(file)) {
    throw new Error(`selector_contract.compiler_options does not exist: ${normalizePath(path.relative(root, file))}`);
  }
  const loaded = ts.readConfigFile(file, host.readFile);
  if (loaded.error) throw new Error(ts.flattenDiagnosticMessageText(loaded.error.messageText, "\n"));
  const parsed = ts.parseJsonConfigFileContent(loaded.config, host, path.dirname(file), undefined, file);
  // No program files are discovered from the configuration: the caller names them.
  const errors = parsed.errors.filter((error) => error.code !== 18003);
  if (errors.length) {
    throw new Error(errors.map((error) => ts.flattenDiagnosticMessageText(error.messageText, "\n")).join("\n"));
  }
  return {
    ...parsed.options,
    composite: false,
    declaration: false,
    incremental: false,
    noEmit: true,
    skipLibCheck: true,
    tsBuildInfoFile: undefined,
  };
}

function createProgram(root, options, files) {
  const host = ts.createCompilerHost(options, true);
  const libraries = path.dirname(ts.getDefaultLibFilePath(options));
  const admitted = (file) => {
    const resolved = path.resolve(file);
    return resolved.startsWith(`${libraries}${path.sep}`) || admitsFrontendSource(root, resolved);
  };
  const { directoryExists, fileExists, getSourceFile, readFile } = host;
  host.getCurrentDirectory = () => root;
  host.fileExists = (file) => admitted(file) && fileExists(file);
  host.readFile = (file) => (admitted(file) ? readFile(file) : undefined);
  host.directoryExists = (directory) => admitted(directory) && directoryExists(directory);
  host.getSourceFile = (file, ...rest) => (admitted(file) ? getSourceFile(file, ...rest) : undefined);
  return ts.createProgram({ rootNames: files, options, host });
}

// The string literals of a type, or null when it admits any other string.
function literalNames(type) {
  const names = new Set();
  for (const part of type.isUnion() ? type.types : [type]) {
    if (part.isStringLiteral()) names.add(part.value);
    else if (part.flags & (ts.TypeFlags.String | ts.TypeFlags.Any | ts.TypeFlags.Unknown | ts.TypeFlags.TemplateLiteral)) return null;
  }
  return names;
}

function isSubset(part, whole) {
  for (const entry of part) if (!whole.has(entry)) return false;
  return true;
}

function resolveAlias(checker, symbol) {
  return symbol !== undefined && symbol.flags & ts.SymbolFlags.Alias ? checker.getAliasedSymbol(symbol) : symbol;
}

// A string literal that is a value: not a type, a module name or a property name.
function isValueLiteral(node) {
  const parent = node.parent;
  if (ts.isLiteralTypeNode(parent) || ts.isImportDeclaration(parent) || ts.isExportDeclaration(parent)) return false;
  if (ts.isExternalModuleReference(parent) || ts.isImportTypeNode(parent)) return false;
  if (ts.isImportSpecifier(parent) || ts.isExportSpecifier(parent)) return false;
  if ("name" in parent && parent.name === node) return false;
  return true;
}

function position(root, sourceFile, node) {
  const { character, line } = sourceFile.getLineAndCharacterOfPosition(node.getStart(sourceFile));
  return { column: character + 1, file: normalizePath(path.relative(root, sourceFile.fileName)), line: line + 1 };
}

export function evaluateSelectorContract({ root, check, files, matchesGlob }) {
  if (check === null) return [];
  const relative = (file) => normalizePath(path.relative(root, file));
  const matchesAny = (patterns, file) => patterns.some((pattern) => matchesGlob(pattern, relative(file)));
  const scanned = new Set(files.map((file) => path.resolve(file)));
  const program = createProgram(root, compilerOptions(root, path.resolve(root, check.compilerOptions)), files);
  const checker = program.getTypeChecker();
  const sources = program.getSourceFiles().filter((sourceFile) => scanned.has(path.resolve(sourceFile.fileName)));
  const contractModules = sources.filter((sourceFile) => matchesAny(check.contractModules, sourceFile.fileName));
  if (contractModules.length === 0) {
    throw new Error("selector_contract.contract_modules matches no scanned source");
  }
  // The contract's own sources are on neither side: its tests pin every name.
  const sideOf = (sourceFile) => {
    if (matchesAny(check.contractSources, sourceFile.fileName)) return null;
    return matchesAny(check.testSources, sourceFile.fileName) ? "test" : "production";
  };
  const contractSources = sources.filter(
    (sourceFile) =>
      matchesAny(check.contractSources, sourceFile.fileName) && !matchesAny(check.testSources, sourceFile.fileName),
  );

  // Contract unions and test-ID functions, with where each is declared.
  const unions = [];
  const unionsByName = new Map();
  const functions = new Map();
  const unionParameters = new Map();
  const declaredAt = (parameter, sourceFile) => {
    const found = new Map();
    const seen = new Set();
    const visit = (node) => {
      if (node === undefined || seen.has(node)) return;
      seen.add(node);
      if (ts.isLiteralTypeNode(node) && ts.isStringLiteralLike(node.literal)) {
        if (!found.has(node.literal.text)) found.set(node.literal.text, position(root, node.getSourceFile(), node));
        return;
      }
      if (ts.isTypeReferenceNode(node)) {
        const target = resolveAlias(checker, checker.getSymbolAtLocation(node.typeName));
        for (const declaration of target?.declarations ?? []) {
          if (ts.isTypeAliasDeclaration(declaration)) visit(declaration.type);
        }
      }
      ts.forEachChild(node, visit);
    };
    const declaration = parameter.valueDeclaration;
    if (declaration !== undefined && ts.isParameter(declaration)) visit(declaration.type);
    return { found, fallback: position(root, sourceFile, declaration ?? sourceFile) };
  };
  for (const sourceFile of contractModules) {
    const moduleSymbol = checker.getSymbolAtLocation(sourceFile);
    if (moduleSymbol === undefined) continue;
    for (const exported of checker.getExportsOfModule(moduleSymbol)) {
      const target = resolveAlias(checker, exported);
      const declaration = target.valueDeclaration;
      if (!(target.flags & ts.SymbolFlags.Value) || declaration === undefined) continue;
      const signatures = checker.getTypeOfSymbolAtLocation(target, declaration).getCallSignatures();
      if (signatures.length === 0) continue;
      if (exported.getName().endsWith(check.testIDFunctionSuffix)) {
        functions.set(target, {
          name: exported.getName(),
          at: position(root, declaration.getSourceFile(), ts.getNameOfDeclaration(declaration) ?? declaration),
          production: false,
          test: false,
        });
      }
      for (const signature of signatures) {
        signature.getParameters().forEach((parameter, index) => {
          const names = literalNames(checker.getNonNullableType(checker.getTypeOfSymbolAtLocation(parameter, declaration)));
          if (names === null || names.size < 2) return;
          const key = [...names].sort().join("\u0000");
          let union = unions.find((entry) => entry.key === key);
          if (union === undefined) {
            const places = declaredAt(parameter, declaration.getSourceFile());
            union = { key, names, places, owner: exported.getName(), production: new Set(), test: new Set() };
            unions.push(union);
            for (const name of names) unionsByName.set(name, [...(unionsByName.get(name) ?? []), union]);
          }
          unionParameters.set(target, [...(unionParameters.get(target) ?? []), { index, union }]);
        });
      }
    }
  }

  // Uses inside one node: names passed, and contract declarations referred to.
  const contractDeclarations = new Map();
  const contractIdentifiers = new Set();
  const collect = (node, onName, onReference) => {
    const visit = (child) => {
      if (ts.isStringLiteralLike(child) && unionsByName.has(child.text) && isValueLiteral(child)) {
        const contextual = checker.getContextualType(child);
        const expected = contextual === undefined ? null : literalNames(checker.getNonNullableType(contextual));
        if (expected?.has(child.text)) {
          for (const union of unionsByName.get(child.text)) if (isSubset(union.names, expected)) onName(union, child.text);
        }
      } else if (
        ts.isIdentifier(child) && contractIdentifiers.has(child.text) &&
        !ts.isImportSpecifier(child.parent) && !ts.isExportSpecifier(child.parent) && !ts.isImportClause(child.parent)
      ) {
        const symbol = resolveAlias(checker, checker.getSymbolAtLocation(child));
        if (symbol !== undefined && contractDeclarations.has(symbol)) {
          onReference(symbol, child);
          const call = ts.isPropertyAccessExpression(child.parent) && child.parent.name === child ? child.parent.parent : child.parent;
          const callee = ts.isPropertyAccessExpression(child.parent) && child.parent.name === child ? child.parent : child;
          if (ts.isCallExpression(call) && call.expression === callee) {
            for (const { index, union } of unionParameters.get(symbol) ?? []) {
              const argument = call.arguments[index];
              if (argument === undefined || ts.isStringLiteralLike(argument) || ts.isSpreadElement(argument)) continue;
              // A narrower set of names is a statement of which names pass here.
              const passed = literalNames(checker.getNonNullableType(checker.getTypeAtLocation(argument)));
              if (passed === null || passed.size === 0 || passed.size >= union.names.size || !isSubset(passed, union.names)) continue;
              for (const name of passed) onName(union, name);
            }
          }
        }
      }
      ts.forEachChild(child, visit);
    };
    visit(node);
  };

  // What each top-level contract declaration supplies on its own, followed
  // through the contract's own calls. One that writes a selector for the test
  // attribute is a way to read it.
  const selector = `[${check.testAttribute}`;
  const holdsSelector = (node) =>
    (ts.isStringLiteralLike(node) || ts.isTemplateHead(node) || ts.isTemplateMiddle(node) || ts.isTemplateTail(node)) &&
    node.text.includes(selector);
  const buildsSelector = (node) => holdsSelector(node) || ts.forEachChild(node, buildsSelector) === true;
  for (const sourceFile of contractSources) {
    for (const statement of sourceFile.statements) {
      const named = ts.isVariableStatement(statement) ? statement.declarationList.declarations : [statement];
      for (const declaration of named) {
        const name = ts.getNameOfDeclaration(declaration);
        if (name === undefined || !ts.isIdentifier(name)) continue;
        const symbol = checker.getSymbolAtLocation(name);
        if (symbol === undefined || !(symbol.flags & ts.SymbolFlags.Value)) continue;
        contractDeclarations.set(symbol, {
          declaration,
          names: [],
          references: new Set(),
          buildsSelector: buildsSelector(declaration),
        });
        contractIdentifiers.add(name.text);
      }
    }
  }
  for (const [symbol, entry] of contractDeclarations) {
    collect(
      entry.declaration,
      (union, name) => entry.names.push([union, name]),
      (reference) => {
        if (reference !== symbol) entry.references.add(reference);
      },
    );
  }
  const closure = (symbol) => {
    const seen = new Set([symbol]);
    const queue = [symbol];
    while (queue.length > 0) {
      for (const next of contractDeclarations.get(queue.pop()).references) {
        if (!seen.has(next)) { seen.add(next); queue.push(next); }
      }
    }
    return seen;
  };

  // Uses on each side, and production reads of the test attribute.
  const diagnostics = [];
  const datasetKey = check.testAttribute.slice("data-".length);
  const attributeRead = (sourceFile, node) => {
    diagnostics.push({
      ...position(root, sourceFile, node),
      importKind: "selector contract",
      level: "error",
      message: `Production source must not read ${check.testAttribute}. Reach the element with a ref, or give it an attribute of its own.`,
      ruleID: ruleIDs.attributeRead,
      specifier: check.testAttribute,
    });
  };
  for (const sourceFile of sources) {
    const side = sideOf(sourceFile);
    if (side === null) continue;
    collect(
      sourceFile,
      (union, name) => union[side].add(name),
      (symbol, node) => {
        for (const reached of closure(symbol)) {
          const entry = contractDeclarations.get(reached);
          for (const [union, name] of entry.names) union[side].add(name);
          const reachedFunction = functions.get(reached);
          if (reachedFunction !== undefined) reachedFunction[side] = true;
          if (side === "production" && entry.buildsSelector) attributeRead(sourceFile, node);
        }
      },
    );
    if (side !== "production") continue;
    const visit = (node) => {
      if (ts.isPropertyAccessExpression(node) && node.name.text === datasetKey &&
        ts.isPropertyAccessExpression(node.expression) && node.expression.name.text === "dataset") {
        const assigned = ts.isBinaryExpression(node.parent) && node.parent.left === node &&
          node.parent.operatorToken.kind === ts.SyntaxKind.EqualsToken;
        if (!assigned) attributeRead(sourceFile, node);
      } else if (holdsSelector(node)) {
        attributeRead(sourceFile, node);
      } else if (ts.isCallExpression(node) && ts.isPropertyAccessExpression(node.expression) &&
        attributeReaders.has(node.expression.name.text) && node.arguments.length > 0 &&
        ts.isStringLiteralLike(node.arguments[0]) && node.arguments[0].text === check.testAttribute) {
        attributeRead(sourceFile, node);
      }
      ts.forEachChild(node, visit);
    };
    visit(sourceFile);
  }

  const report = (at, ruleID, specifier, message) => {
    diagnostics.push({ ...at, importKind: "selector contract", level: "error", message, ruleID, specifier });
  };
  for (const union of unions) {
    for (const name of [...union.names].sort()) {
      const at = union.places.found.get(name) ?? union.places.fallback;
      if (!union.production.has(name)) {
        report(at, ruleIDs.nameUnrendered, name,
          `No production source passes the name "${name}" of ${union.owner}. Delete the name, or render it.`);
      }
      if (!union.test.has(name)) {
        report(at, ruleIDs.nameUnread, name,
          `No test passes the name "${name}" of ${union.owner}. Delete the name and its attribute, or read it in a test.`);
      }
    }
  }
  for (const entry of functions.values()) {
    if (!entry.production) {
      report(entry.at, ruleIDs.functionUnrendered, entry.name,
        `No production source uses ${entry.name}. Delete it, or render its test ID.`);
    }
    if (!entry.test) {
      report(entry.at, ruleIDs.functionUnread, entry.name,
        `No test uses ${entry.name}. Delete it and its attribute, or read its test ID in a test.`);
    }
  }
  return diagnostics.sort((left, right) =>
    left.file.localeCompare(right.file) || left.line - right.line || left.column - right.column ||
    left.ruleID.localeCompare(right.ruleID) || left.specifier.localeCompare(right.specifier));
}
