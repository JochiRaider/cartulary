import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { builtinModules } from "node:module";
import path from "node:path";
import ts from "typescript";
import { createFrontendModuleResolver } from "./frontend-module-resolution.mjs";
import { evaluateSelectorContract, normalizeSelectorContract } from "./frontend-selector-contract.mjs";
import { loadDesignTokenDocument } from "./contracts/frontend-design.mjs";
import validateProtocolTsFrontendEntrypoints from "../contract/generated/schema-validators/validateCartularyProtocolTsFrontendEntrypoints.cjs";

const schemaID = "cartulary.frontend_import_boundaries.v2";
const sourceExtensions = new Set([".ts", ".tsx", ".mts", ".cts"]);
const knownNodeBuiltins = new Set(
  builtinModules.flatMap((moduleName) => {
    const withoutProtocol = moduleName.startsWith("node:")
      ? moduleName.slice("node:".length)
      : moduleName;
    return [moduleName, withoutProtocol, withoutProtocol.split("/")[0]];
  }),
);
const ignoredDirectoryNames = new Set([
  ".cache",
  ".git",
  ".pnpm-store",
  "coverage",
  "dist",
  "node_modules",
  "playwright-report",
  "test-results",
  "tmp",
]);

function resolvePath(root, value) {
  return path.isAbsolute(value) ? value : path.join(root, value);
}

function repoRelative(root, value) {
  return normalizePath(path.relative(root, value));
}

function normalizePath(value) {
  return value.split(path.sep).join("/");
}

function requireString(value, label) {
  if (typeof value !== "string" || value.trim() === "") {
    throw new Error(`${label} must be a non-empty string`);
  }
  return value.trim();
}

function requireStringArray(value, label) {
  if (!Array.isArray(value)) {
    throw new Error(`${label} must be an array`);
  }
  return value.map((entry, index) => requireString(entry, `${label}[${index + 1}]`));
}

function requirePositiveInteger(value, label) {
  if (!Number.isInteger(value) || value < 1) {
    throw new Error(`${label} must be a positive integer`);
  }
  return value;
}

function requireOptionalStringArray(value, label) {
  if (value === undefined) {
    return [];
  }
  return requireStringArray(value, label);
}

function normalizeConfig(raw) {
  if (!raw || typeof raw !== "object" || Array.isArray(raw)) {
    throw new Error("config must be an object");
  }
  if (raw.schema_id !== schemaID) {
    throw new Error(`config must declare schema_id=${schemaID}`);
  }
  const rules = [];
  for (const [ruleIndex, rule] of requireArray(raw.rules, "rules").entries()) {
    const label = `rules[${ruleIndex + 1}]`;
    const appliesTo = normalizeAppliesTo(rule?.applies_to, `${label}.applies_to`);
    const normalized = {
      id: requireString(rule?.id, `${label}.id`),
      level: requireString(rule.level, `${label}.level`),
      message: requireString(rule.message, `${label}.message`),
      appliesTo,
      allowedImporters: (rule.allowed_importers ?? []).map((entry, index) =>
        requireString(entry, `${label}.allowed_importers[${index + 1}]`),
      ),
      restrictedImports: [],
    };
    if (!["error", "warning"].includes(normalized.level)) {
      throw new Error(`${label}.level must be error or warning`);
    }
    for (const [restrictionIndex, restriction] of requireArray(
      rule.restricted_imports,
      `${label}.restricted_imports`,
    ).entries()) {
      const restrictionLabel = `${label}.restricted_imports[${restrictionIndex + 1}]`;
      const kind = requireString(restriction?.kind, `${restrictionLabel}.kind`);
      if (kind === "package") {
        normalized.restrictedImports.push({
          kind,
          includeSubpaths: restriction.include_subpaths === true,
          name: requireString(restriction.name, `${restrictionLabel}.name`),
        });
        continue;
      }
      if (kind === "path_prefix") {
        normalized.restrictedImports.push({
          kind,
          path: normalizePath(requireString(restriction.path, `${restrictionLabel}.path`)),
        });
        continue;
      }
      if (kind === "node_builtin") {
        normalized.restrictedImports.push({
          kind,
          names: requireOptionalStringArray(restriction.names, `${restrictionLabel}.names`),
        });
        continue;
      }
      if (kind === "workspace_package_facade") {
        normalized.restrictedImports.push({
          kind,
          packageRoots: requireStringArray(
            restriction.package_roots,
            `${restrictionLabel}.package_roots`,
          ).map(normalizePath),
          workspacePackages: [],
        });
        continue;
      }
      throw new Error(
        `${restrictionLabel}.kind must be package, path_prefix, node_builtin, or workspace_package_facade`,
      );
    }
    rules.push(normalized);
  }
  const singletonImports = [];
  for (const [index, entry] of requireArray(
    raw.singleton_imports ?? [],
    "singleton_imports",
  ).entries()) {
    const label = `singleton_imports[${index + 1}]`;
    const normalized = {
      allowedImporters: (entry.allowed_importers ?? []).map((importer, importerIndex) =>
        requireString(importer, `${label}.allowed_importers[${importerIndex + 1}]`),
      ),
      id: requireString(entry?.id, `${label}.id`),
      level: requireString(entry.level, `${label}.level`),
      message: requireString(entry.message, `${label}.message`),
      requiredCount: requirePositiveInteger(
        entry.required_count,
        `${label}.required_count`,
      ),
      specifier: requireString(entry.specifier, `${label}.specifier`),
    };
    if (!["error", "warning"].includes(normalized.level)) {
      throw new Error(`${label}.level must be error or warning`);
    }
    singletonImports.push(normalized);
  }
  return {
    scanRoots: requireStringArray(raw.scan_roots, "scan_roots"),
    scanExcludes: (raw.scan_excludes ?? []).map((entry, index) =>
      requireString(entry, `scan_excludes[${index + 1}]`),
    ),
    acyclicImportGraphs: normalizeAcyclicImportGraphs(
      raw.acyclic_import_graphs ?? [],
    ),
    rules,
    singletonImports,
    rawDesignTokenLiteralChecks: normalizeRawDesignTokenLiteralChecks(
      raw.raw_design_token_literal_checks ?? [],
    ),
    selectorContract: normalizeSelectorContract(raw.selector_contract),
    storedTimestampTextChecks: normalizeStoredTimestampTextChecks(
      raw.stored_timestamp_text_checks ?? [],
    ),
    interfaceTextTermChecks: normalizeInterfaceTextTermChecks(
      raw.interface_text_term_checks ?? [],
    ),
  };
}

function normalizeAcyclicImportGraphs(graphs) {
  return requireArray(graphs, "acyclic_import_graphs").map((graph, index) => {
    const label = `acyclic_import_graphs[${index + 1}]`;
    const normalized = {
      appliesTo: normalizeAppliesTo(graph?.applies_to, `${label}.applies_to`),
      id: requireString(graph?.id, `${label}.id`),
      level: requireString(graph?.level, `${label}.level`),
      message: requireString(graph?.message, `${label}.message`),
    };
    if (!["error", "warning"].includes(normalized.level)) {
      throw new Error(`${label}.level must be error or warning`);
    }
    return normalized;
  });
}

function normalizeRawDesignTokenLiteralChecks(checks) {
  return requireArray(checks, "raw_design_token_literal_checks").map((check, index) => {
    const label = `raw_design_token_literal_checks[${index + 1}]`;
    const normalized = {
      appliesTo: normalizeAppliesTo(check?.applies_to, `${label}.applies_to`),
      designDocument: requireString(check?.design_document, `${label}.design_document`),
      id: requireString(check?.id, `${label}.id`),
      level: requireString(check?.level, `${label}.level`),
      message: requireString(check?.message, `${label}.message`),
      tokenNamespaces: new Set(
        requireStringArray(check?.token_namespaces, `${label}.token_namespaces`),
      ),
    };
    if (!["error", "warning"].includes(normalized.level)) {
      throw new Error(`${label}.level must be error or warning`);
    }
    return normalized;
  });
}

function normalizeStoredTimestampTextChecks(checks) {
  return requireArray(checks, "stored_timestamp_text_checks").map((check, index) => {
    const label = `stored_timestamp_text_checks[${index + 1}]`;
    const normalized = {
      appliesTo: normalizeAppliesTo(check?.applies_to, `${label}.applies_to`),
      fieldSuffix: requireString(check?.field_suffix, `${label}.field_suffix`),
      id: requireString(check?.id, `${label}.id`),
      level: requireString(check?.level, `${label}.level`),
      message: requireString(check?.message, `${label}.message`),
    };
    if (!["error", "warning"].includes(normalized.level)) {
      throw new Error(`${label}.level must be error or warning`);
    }
    return normalized;
  });
}

function normalizeInterfaceTextTermChecks(checks) {
  return requireArray(checks, "interface_text_term_checks").map((check, index) => {
    const label = `interface_text_term_checks[${index + 1}]`;
    const normalized = {
      appliesTo: normalizeAppliesTo(check?.applies_to, `${label}.applies_to`),
      id: requireString(check?.id, `${label}.id`),
      level: requireString(check?.level, `${label}.level`),
      message: requireString(check?.message, `${label}.message`),
      terms: requireStringArray(check?.terms, `${label}.terms`).map((term) =>
        term.toLowerCase(),
      ),
    };
    if (!["error", "warning"].includes(normalized.level)) {
      throw new Error(`${label}.level must be error or warning`);
    }
    if (normalized.terms.length === 0) {
      throw new Error(`${label}.terms must not be empty`);
    }
    return normalized;
  });
}

function normalizeAppliesTo(value, label) {
  if (!value || typeof value !== "object" || Array.isArray(value)) {
    throw new Error(`${label} must be an object`);
  }
  const include = requireStringArray(value.include, `${label}.include`);
  if (include.length === 0) {
    throw new Error(`${label}.include must not be empty`);
  }
  return {
    exclude: requireOptionalStringArray(value.exclude, `${label}.exclude`),
    include,
  };
}

function requireArray(value, label) {
  if (!Array.isArray(value)) {
    throw new Error(`${label} must be an array`);
  }
  return value;
}

function matchesGlob(pattern, value) {
  const normalizedPattern = normalizePath(pattern);
  if (normalizedPattern.endsWith("/**")) {
    const prefix = normalizedPattern.slice(0, -3);
    return value === prefix || value.startsWith(`${prefix}/`);
  }
  let source = "^";
  for (let index = 0; index < normalizedPattern.length; index += 1) {
    const char = normalizedPattern[index];
    if (char === "*" && normalizedPattern[index + 1] === "*") {
      source += ".*";
      index += 1;
      continue;
    }
    if (char === "*") {
      source += "[^/]*";
      continue;
    }
    source += char.replace(/[.+^${}()|[\]\\]/g, "\\$&");
  }
  source += "$";
  const regex = new RegExp(source);
  return regex.test(value);
}

function isAllowedImporter(rule, importerPath) {
  return rule.allowedImporters.some((pattern) => matchesGlob(pattern, importerPath));
}

function isRuleApplicable(rule, importerPath) {
  return (
    rule.appliesTo.include.some((pattern) => matchesGlob(pattern, importerPath)) &&
    !rule.appliesTo.exclude.some((pattern) => matchesGlob(pattern, importerPath))
  );
}

function shouldExclude(config, relativePath) {
  return config.scanExcludes.some((pattern) => matchesGlob(pattern, relativePath));
}

function collectSourceFiles(root, config) {
  const files = [];
  const visit = (absolutePath) => {
    if (!existsSync(absolutePath)) {
      throw new Error(`scan root does not exist: ${repoRelative(root, absolutePath)}`);
    }
    const relativePath = repoRelative(root, absolutePath);
    if (relativePath && shouldExclude(config, relativePath)) {
      return;
    }
    const stats = statSync(absolutePath);
    if (stats.isDirectory()) {
      if (ignoredDirectoryNames.has(path.basename(absolutePath))) {
        return;
      }
      for (const entry of readdirSync(absolutePath).sort()) {
        visit(path.join(absolutePath, entry));
      }
      return;
    }
    if (!stats.isFile()) {
      return;
    }
    if (sourceExtensions.has(path.extname(absolutePath))) {
      files.push(absolutePath);
    }
  };
  for (const scanRoot of config.scanRoots) {
    visit(resolvePath(root, scanRoot));
  }
  return [...new Set(files)].sort();
}

function scriptKindFor(file) {
  if (file.endsWith(".tsx")) {
    return ts.ScriptKind.TSX;
  }
  return ts.ScriptKind.TS;
}

function collectImports(sourceFile) {
  const imports = [];
  const record = (specifier, node, kind, ambiguous = false) => {
    const { line, character } = sourceFile.getLineAndCharacterOfPosition(node.getStart(sourceFile));
    imports.push({
      ambiguous,
      column: character + 1,
      kind,
      line: line + 1,
      specifier,
    });
  };
  const visit = (node) => {
    if (
      (ts.isImportDeclaration(node) || ts.isExportDeclaration(node)) &&
      node.moduleSpecifier &&
      ts.isStringLiteralLike(node.moduleSpecifier)
    ) {
      const kind = ts.isImportDeclaration(node)
        ? node.importClause?.isTypeOnly === true
          ? "import type"
          : "import"
        : node.isTypeOnly === true
          ? "export type"
          : node.exportClause === undefined
            ? "wildcard export"
            : "export";
      record(node.moduleSpecifier.text, node.moduleSpecifier, kind);
    }
    if (
      ts.isCallExpression(node) &&
      node.expression.kind === ts.SyntaxKind.ImportKeyword
    ) {
      const argument = node.arguments[0] ?? node;
      if (
        node.arguments.length === 1 &&
        ts.isStringLiteralLike(node.arguments[0])
      ) {
        record(node.arguments[0].text, node.arguments[0], "dynamic import");
      } else {
        record("<computed>", argument, "computed dynamic import", true);
      }
    }
    if (
      ts.isCallExpression(node) &&
      ts.isIdentifier(node.expression) &&
      node.expression.text === "require" &&
      node.arguments.length === 1 &&
      ts.isStringLiteralLike(node.arguments[0])
    ) {
      record(node.arguments[0].text, node.arguments[0], "require");
    }
    if (
      ts.isImportTypeNode(node) &&
      ts.isLiteralTypeNode(node.argument) &&
      ts.isStringLiteralLike(node.argument.literal)
    ) {
      record(node.argument.literal.text, node.argument.literal, "import type");
    }
    ts.forEachChild(node, visit);
  };
  visit(sourceFile);
  return imports;
}

function resolveInternalSourceFile(importerFile, specifier, graphFiles, resolvedPath) {
  if (resolvedPath && graphFiles.has(resolvedPath)) return resolvedPath;
  if (!specifier.startsWith(".") && !path.isAbsolute(specifier)) {
    return null;
  }
  const unresolved = path.isAbsolute(specifier)
    ? path.normalize(specifier)
    : path.resolve(path.dirname(importerFile), specifier);
  const candidates = [unresolved];
  const extension = path.extname(unresolved);
  if (extension === "") {
    for (const sourceExtension of sourceExtensions) {
      candidates.push(`${unresolved}${sourceExtension}`);
      candidates.push(path.join(unresolved, `index${sourceExtension}`));
    }
  } else if ([".js", ".jsx", ".mjs", ".cjs"].includes(extension)) {
    const withoutExtension = unresolved.slice(0, -extension.length);
    for (const sourceExtension of sourceExtensions) {
      candidates.push(`${withoutExtension}${sourceExtension}`);
    }
  }
  return candidates.find((candidate) => graphFiles.has(candidate)) ?? null;
}

function stronglyConnectedComponents(adjacency) {
  const components = [];
  const indexByNode = new Map();
  const lowLinkByNode = new Map();
  const onStack = new Set();
  const stack = [];
  let nextIndex = 0;

  const visit = (node) => {
    indexByNode.set(node, nextIndex);
    lowLinkByNode.set(node, nextIndex);
    nextIndex += 1;
    stack.push(node);
    onStack.add(node);

    for (const dependency of adjacency.get(node) ?? []) {
      if (!indexByNode.has(dependency)) {
        visit(dependency);
        lowLinkByNode.set(
          node,
          Math.min(lowLinkByNode.get(node), lowLinkByNode.get(dependency)),
        );
      } else if (onStack.has(dependency)) {
        lowLinkByNode.set(
          node,
          Math.min(lowLinkByNode.get(node), indexByNode.get(dependency)),
        );
      }
    }

    if (lowLinkByNode.get(node) !== indexByNode.get(node)) {
      return;
    }
    const component = [];
    while (stack.length > 0) {
      const member = stack.pop();
      onStack.delete(member);
      component.push(member);
      if (member === node) {
        break;
      }
    }
    components.push(component.sort());
  };

  for (const node of [...adjacency.keys()].sort()) {
    if (!indexByNode.has(node)) {
      visit(node);
    }
  }
  return components;
}

function evaluateAcyclicImportGraphs(root, config, fileImportEntries) {
  const diagnostics = [];
  for (const graph of config.acyclicImportGraphs) {
    const graphEntries = fileImportEntries.filter(({ file }) =>
      isRuleApplicable(graph, repoRelative(root, file)),
    );
    const graphFiles = new Set(graphEntries.map(({ file }) => file));
    const adjacency = new Map(
      graphEntries.map(({ file }) => [file, new Set()]),
    );

    for (const { file, imports } of graphEntries) {
      for (const imported of imports) {
        if (imported.ambiguous) {
          diagnostics.push({
            column: imported.column,
            file: repoRelative(root, file),
            importKind: imported.kind,
            level: graph.level,
            line: imported.line,
            message: `${graph.message} Production dynamic imports must use one static string literal.`,
            ruleID: graph.id,
            specifier: imported.specifier,
          });
          continue;
        }
        const dependency = resolveInternalSourceFile(
          file,
          imported.specifier,
          graphFiles,
          imported.resolvedPath,
        );
        if (dependency !== null) {
          adjacency.get(file).add(dependency);
        }
      }
    }

    for (const component of stronglyConnectedComponents(adjacency)) {
      if (component.length < 2) {
        continue;
      }
      const paths = component.map((file) => repoRelative(root, file));
      diagnostics.push({
        column: 1,
        file: paths[0],
        importKind: "production import graph",
        level: graph.level,
        line: 1,
        message: `${graph.message} Strongly connected component: ${paths.join(" -> ")}.`,
        ruleID: graph.id,
        specifier: paths.join(","),
      });
    }
  }
  return diagnostics;
}

function isPackageRestricted(restriction, specifier) {
  if (restriction.includeSubpaths) {
    return specifier === restriction.name || specifier.startsWith(`${restriction.name}/`);
  }
  return specifier === restriction.name;
}

function resolvedRelativeImport(root, importerFile, specifier, resolvedPath) {
  if (resolvedPath) return repoRelative(root,resolvedPath);
  if (specifier.startsWith(".")) {
    return repoRelative(root, path.resolve(path.dirname(importerFile), specifier));
  }
  if (path.isAbsolute(specifier)) {
    return repoRelative(root, specifier);
  }
  return "";
}

function parsePackageSpecifier(specifier) {
  if (
    specifier.startsWith(".") ||
    specifier.startsWith("/") ||
    specifier.startsWith("node:")
  ) {
    return null;
  }
  const parts = specifier.split("/");
  if (specifier.startsWith("@")) {
    if (parts.length < 2) {
      return null;
    }
    return {
      name: `${parts[0]}/${parts[1]}`,
      subpath: parts.slice(2).join("/"),
    };
  }
  return {
    name: parts[0],
    subpath: parts.slice(1).join("/"),
  };
}

function normalizeExportKeys(exportsValue) {
  if (exportsValue === undefined) {
    return new Set(["."]);
  }
  if (typeof exportsValue === "string" || Array.isArray(exportsValue)) {
    return new Set(["."]);
  }
  if (!exportsValue || typeof exportsValue !== "object") {
    return new Set();
  }
  const keys = Object.keys(exportsValue);
  if (keys.some((key) => key === "." || key.startsWith("./"))) {
    return new Set(keys.filter((key) => key === "." || key.startsWith("./")));
  }
  return new Set(["."]);
}

function exportKeyForSubpath(subpath) {
  return subpath === "" ? "." : `./${subpath}`;
}

function matchesExportPattern(pattern, exportKey) {
  if (!pattern.includes("*")) {
    return pattern === exportKey;
  }
  const source = `^${pattern
    .split("*")
    .map((part) => part.replace(/[.+^${}()|[\]\\]/g, "\\$&"))
    .join(".*")}$`;
  return new RegExp(source).test(exportKey);
}

function isDeclaredPackageExport(workspacePackage, subpath) {
  const exportKey = exportKeyForSubpath(subpath);
  return [...workspacePackage.exportKeys].some((key) =>
    matchesExportPattern(key, exportKey),
  );
}

function hydrateWorkspacePackageRestrictions(root, config) {
  const cache = new Map();
  const readWorkspacePackages = (packageRoots) =>
    packageRoots.map((packageRoot) => {
      if (cache.has(packageRoot)) {
        return cache.get(packageRoot);
      }
      const packageJSONPath = path.join(root, packageRoot, "package.json");
      if (!existsSync(packageJSONPath)) {
        throw new Error(`${packageRoot}/package.json is missing`);
      }
      const manifest = JSON.parse(readFileSync(packageJSONPath, "utf8"));
      const workspacePackage = {
        exportKeys: normalizeExportKeys(manifest.exports),
        name: requireString(manifest.name, `${packageRoot}/package.json.name`),
        root: packageRoot,
        sourceRoot: `${packageRoot}/src`,
      };
      cache.set(packageRoot, workspacePackage);
      return workspacePackage;
    });

  for (const rule of config.rules) {
    for (const restriction of rule.restrictedImports) {
      if (restriction.kind === "workspace_package_facade") {
        restriction.workspacePackages = readWorkspacePackages(restriction.packageRoots);
      }
    }
  }
  return config;
}

function isPathPrefixRestricted(root, importerFile, restriction, specifier, resolvedPath) {
  const stripModuleExtension = (value) =>
    value.replace(/\.(?:cjs|cts|js|jsx|mjs|mts|ts|tsx)$/u, "");
  const resolved = stripModuleExtension(
    resolvedRelativeImport(root, importerFile, specifier, resolvedPath),
  );
  const restrictedPath = stripModuleExtension(restriction.path);
  return (
    resolved === restrictedPath || resolved.startsWith(`${restrictedPath}/`)
  );
}

function isNodeBuiltinRestricted(restriction, specifier) {
  const withoutProtocol = specifier.startsWith("node:")
    ? specifier.slice("node:".length)
    : specifier;
  const rootName = withoutProtocol.split("/")[0];
  if (
    !knownNodeBuiltins.has(specifier) &&
    !knownNodeBuiltins.has(withoutProtocol) &&
    !knownNodeBuiltins.has(rootName)
  ) {
    return false;
  }
  if (restriction.names.length === 0 || restriction.names.includes("*")) {
    return true;
  }
  return restriction.names.some((name) => {
    const normalizedName = name.startsWith("node:")
      ? name.slice("node:".length)
      : name;
    return normalizedName === withoutProtocol || normalizedName === rootName;
  });
}

function workspacePackageForPath(workspacePackages, relativePath) {
  return workspacePackages.find(
    (workspacePackage) =>
      relativePath === workspacePackage.root ||
      relativePath.startsWith(`${workspacePackage.root}/`),
  );
}

function isWorkspacePackageFacadeRestricted(root, importerFile, restriction, specifier, resolvedPath) {
  const parsedPackage = parsePackageSpecifier(specifier);
  if (parsedPackage !== null) {
    const workspacePackage = restriction.workspacePackages.find(
      (candidate) => candidate.name === parsedPackage.name,
    );
    if (workspacePackage !== undefined) return !isDeclaredPackageExport(workspacePackage, parsedPackage.subpath);
  }

  const resolved = resolvedRelativeImport(root, importerFile, specifier, resolvedPath);
  if (!resolved) {
    return false;
  }
  const importerPath = repoRelative(root, importerFile);
  const importerPackage = workspacePackageForPath(
    restriction.workspacePackages,
    importerPath,
  );
  const targetPackage = workspacePackageForPath(
    restriction.workspacePackages,
    resolved,
  );
  return (
    targetPackage !== undefined &&
    targetPackage !== importerPackage &&
    (resolved === targetPackage.sourceRoot ||
      resolved.startsWith(`${targetPackage.sourceRoot}/`))
  );
}

function matchesRestriction(root, importerFile, restriction, imported) {
  const {specifier,resolvedPath,resolvedPackageName,resolvedPackageSpecifiers} = imported;
  if (restriction.kind === "package") {
    return isPackageRestricted(restriction, specifier) ||
      (restriction.includeSubpaths && resolvedPackageName === restriction.name) ||
      resolvedPackageSpecifiers.has(restriction.name);
  }
  if (restriction.kind === "path_prefix") {
    return isPathPrefixRestricted(root, importerFile, restriction, specifier, resolvedPath);
  }
  if (restriction.kind === "node_builtin") {
    return isNodeBuiltinRestricted(restriction, specifier);
  }
  if (restriction.kind === "workspace_package_facade") {
    return isWorkspacePackageFacadeRestricted(root, importerFile, restriction, specifier, resolvedPath);
  }
  return false;
}

function sourceRecord(file) {
  const content = readFileSync(file, "utf8");
  const sourceFile = ts.createSourceFile(
    file,
    content,
    ts.ScriptTarget.Latest,
    true,
    scriptKindFor(file),
  );
  return { file, content, sourceFile, imports: collectImports(sourceFile) };
}

// Locator state reads that answer for one instant. Branching on one races the
// rendering it samples, so browser code waits for a settled state instead.
const presenceQueries = new Set([
  "count", "isChecked", "isDisabled", "isEditable", "isEnabled", "isHidden", "isVisible",
]);
// The one module that may branch on presence: it waits until the product has
// settled on one of two presentations and names the rule that chooses it.
const presenceAlternativeModule = "apps/web/e2e/support/runtime/settledAlternative.ts";

function presenceQueryCalls(expression) {
  const calls = [];
  const visit = (node) => {
    if (ts.isFunctionLike(node)) return;
    if (ts.isCallExpression(node) && ts.isPropertyAccessExpression(node.expression) &&
      presenceQueries.has(node.expression.name.text)) calls.push(node);
    ts.forEachChild(node, visit);
  };
  visit(expression);
  return calls;
}

function branchCondition(node) {
  if (ts.isIfStatement(node) || ts.isWhileStatement(node) || ts.isDoStatement(node)) return node.expression;
  if (ts.isForStatement(node)) return node.condition;
  if (ts.isConditionalExpression(node)) return node.condition;
  if (ts.isBinaryExpression(node) && [
    ts.SyntaxKind.AmpersandAmpersandToken, ts.SyntaxKind.BarBarToken, ts.SyntaxKind.QuestionQuestionToken,
  ].includes(node.operatorToken.kind)) return node.left;
  return undefined;
}

function isPolledObservation(node) {
  const call = node.parent;
  return ts.isFunctionLike(node) && call !== undefined && ts.isCallExpression(call) &&
    call.arguments[0] === node && ts.isPropertyAccessExpression(call.expression) &&
    call.expression.name.text === "poll" && ts.isIdentifier(call.expression.expression) &&
    call.expression.expression.text === "expect";
}

/**
 * A branch whose condition reads a presence query, directly or through a
 * variable it initialized, acts on a snapshot of a transition (G-6). A loop
 * condition decides on every pass, so it is a branch too; iterating the
 * elements a locator resolves is not.
 */
function presenceConditionalNodes(sourceFile) {
  const sampled = new Set();
  const collect = (node) => {
    if (ts.isVariableDeclaration(node) && ts.isIdentifier(node.name) && node.initializer &&
      presenceQueryCalls(node.initializer).length > 0) sampled.add(node.name.text);
    ts.forEachChild(node, collect);
  };
  collect(sourceFile);
  const found = new Map();
  const visit = (node) => {
    // A polled observation may branch: expect.poll retries it until it holds.
    if (isPolledObservation(node)) return;
    const condition = branchCondition(node);
    if (condition) {
      for (const call of presenceQueryCalls(condition)) found.set(call.getStart(sourceFile), call);
      const reads = (candidate) => {
        if (ts.isFunctionLike(candidate)) return;
        if (ts.isIdentifier(candidate) && sampled.has(candidate.text) &&
          !(ts.isPropertyAccessExpression(candidate.parent) && candidate.parent.name === candidate))
          found.set(candidate.getStart(sourceFile), candidate);
        ts.forEachChild(candidate, reads);
      };
      reads(condition);
    }
    ts.forEachChild(node, visit);
  };
  visit(sourceFile);
  return [...found.values()];
}

// Locator reads of what an element says: an attribute, its text, a field's
// value. Like a presence query, each answers for one instant (H-13).
const snapshotReads = new Set([
  "allInnerTexts", "allTextContents", "getAttribute", "innerHTML", "innerText", "inputValue", "textContent",
]);

// A read the test awaits crosses to the browser and samples the page at one
// instant. A DOM read inside an evaluated function runs synchronously in the
// page, so it answers for one consistent state.
function isAwaitedCall(call) {
  let node = call;
  while (node.parent && (
    (ts.isPropertyAccessExpression(node.parent) && node.parent.expression === node) ||
    (ts.isCallExpression(node.parent) && node.parent.expression === node) ||
    ts.isParenthesizedExpression(node.parent) || ts.isNonNullExpression(node.parent) || ts.isAsExpression(node.parent)
  )) node = node.parent;
  return node.parent !== undefined && ts.isAwaitExpression(node.parent);
}

// An evaluation that compares with the document's active element reads focus.
function isFocusEvaluation(call) {
  const [evaluated] = call.arguments;
  if (call.expression.name.text !== "evaluate" || evaluated === undefined || !ts.isFunctionLike(evaluated)) return false;
  let reads = false;
  const visit = (node) => {
    if (ts.isPropertyAccessExpression(node) && node.name.text === "activeElement") reads = true;
    else ts.forEachChild(node, visit);
  };
  visit(evaluated);
  return reads;
}

function snapshotReadCalls(expression) {
  const calls = [];
  const visit = (node) => {
    if (ts.isFunctionLike(node)) return;
    if (ts.isCallExpression(node) && ts.isPropertyAccessExpression(node.expression) && isAwaitedCall(node) &&
      (snapshotReads.has(node.expression.name.text) || isFocusEvaluation(node))) calls.push(node);
    ts.forEachChild(node, visit);
  };
  visit(expression);
  return calls;
}

function bindsName(binding, name) {
  if (ts.isIdentifier(binding)) return binding.text === name;
  return binding.elements.some((element) => !ts.isOmittedExpression(element) && bindsName(element.name, name));
}

// The declaration a scope makes of a name: a parameter, a catch or loop
// variable, or a declaration among the scope's own statements.
function scopeDeclaration(scope, name) {
  if (ts.isFunctionLike(scope)) return scope.parameters.find((parameter) => bindsName(parameter.name, name));
  if (ts.isCatchClause(scope)) return scope.variableDeclaration && bindsName(scope.variableDeclaration.name, name) ? scope.variableDeclaration : undefined;
  if ((ts.isForStatement(scope) || ts.isForOfStatement(scope) || ts.isForInStatement(scope)) &&
    scope.initializer && ts.isVariableDeclarationList(scope.initializer))
    return scope.initializer.declarations.find((declaration) => bindsName(declaration.name, name));
  if (!(ts.isSourceFile(scope) || ts.isBlock(scope) || ts.isModuleBlock(scope) || ts.isCaseClause(scope) || ts.isDefaultClause(scope))) return undefined;
  for (const statement of scope.statements) {
    if (ts.isVariableStatement(statement)) {
      const declaration = statement.declarationList.declarations.find((candidate) => bindsName(candidate.name, name));
      if (declaration) return declaration;
    } else if ((ts.isFunctionDeclaration(statement) || ts.isClassDeclaration(statement)) && statement.name?.text === name) return statement;
  }
  return undefined;
}

// The declaration an identifier refers to: the nearest enclosing scope's.
function declarationOf(identifier) {
  for (let scope = identifier.parent; scope; scope = scope.parent) {
    const declaration = scopeDeclaration(scope, identifier.text);
    if (declaration) return declaration;
  }
  return undefined;
}

// A guard that only throws asserts a read instead of choosing a path, and a
// value that only shapes a thrown error decides nothing.
function decidesNothing(node) {
  if (ts.isThrowStatement(node)) return true;
  if (!ts.isIfStatement(node) || node.elseStatement) return false;
  const branch = node.thenStatement;
  return ts.isThrowStatement(branch) || (ts.isBlock(branch) && branch.statements.length === 1 && ts.isThrowStatement(branch.statements[0]));
}

/**
 * A branch whose condition reads an attribute, text, value or focus snapshot,
 * directly or through the variable it initialized, acts on one instant of a
 * transition, as a presence branch does (G-6). A variable is the one its name
 * resolves to in scope. Guards that only throw, and polled observations, are
 * settled; geometry and element-kind reads are outside the rule.
 */
function snapshotConditionalNodes(sourceFile) {
  const sampled = new Set();
  const collect = (node) => {
    if (ts.isVariableDeclaration(node) && ts.isIdentifier(node.name) && node.initializer &&
      snapshotReadCalls(node.initializer).length > 0) sampled.add(node);
    ts.forEachChild(node, collect);
  };
  collect(sourceFile);
  const found = new Map();
  const visit = (node) => {
    if (isPolledObservation(node) || decidesNothing(node)) return;
    const condition = branchCondition(node);
    if (condition) {
      for (const call of snapshotReadCalls(condition)) found.set(call.getStart(sourceFile), call);
      const reads = (candidate) => {
        if (ts.isFunctionLike(candidate)) return;
        if (ts.isIdentifier(candidate) && sampled.size > 0 &&
          !(ts.isPropertyAccessExpression(candidate.parent) && candidate.parent.name === candidate) &&
          !(ts.isPropertyAssignment(candidate.parent) && candidate.parent.name === candidate) &&
          sampled.has(declarationOf(candidate)))
          found.set(candidate.getStart(sourceFile), candidate);
        ts.forEachChild(candidate, reads);
      };
      reads(condition);
    }
    ts.forEachChild(node, visit);
  };
  visit(sourceFile);
  return [...found.values()];
}

// The one module that may change the window's size: it returns once the page
// has laid out for the size, which Playwright's own call does not wait for.
const viewportLayoutModule = "apps/web/e2e/support/runtime/viewportLayout.ts";

// A read of the page's own size change: called, taken by name or taken apart.
// A member an object literal defines is a test's own double, not such a read.
function readsViewportSizeChange(node) {
  if (!(ts.isIdentifier(node) || ts.isStringLiteralLike(node)) || node.text !== "setViewportSize") return false;
  const { parent } = node;
  if (ts.isPropertyAccessExpression(parent)) return parent.name === node;
  if (ts.isElementAccessExpression(parent)) return parent.argumentExpression === node;
  return ts.isBindingElement(parent) && (parent.propertyName ?? parent.name) === node;
}

function evaluateSupportBoundaries(root, records) {
  const diagnostics = [];
  for (const { file, sourceFile } of records) {
    const relativeFile = repoRelative(root, file);
    const e2e = relativeFile.startsWith("apps/web/e2e/");
    const testUtils = relativeFile.startsWith("packages/test-utils/src/");
    if (!e2e && !testUtils) continue;
    if (e2e && relativeFile !== presenceAlternativeModule)
      for (const node of presenceConditionalNodes(sourceFile)) {
        const { line, character } = sourceFile.getLineAndCharacterOfPosition(node.getStart(sourceFile));
        diagnostics.push({
          column: character + 1, file: relativeFile, importKind: "support dependency",
          level: "error", line: line + 1,
          message: "E2E code must not branch on a presence snapshot. Wait for the settled state, or choose between two presentations with settledAlternative() and its reason.",
          ruleID: "web-e2e-presence-conditional-boundary",
          specifier: "web-e2e-presence-conditional-boundary",
        });
      }
    if (e2e)
      for (const node of snapshotConditionalNodes(sourceFile)) {
        const { line, character } = sourceFile.getLineAndCharacterOfPosition(node.getStart(sourceFile));
        diagnostics.push({
          column: character + 1, file: relativeFile, importKind: "support dependency",
          level: "error", line: line + 1,
          message: "E2E code must not branch on an attribute, text, value or focus snapshot. Wait for the settled state with a web-first assertion, read a value once it has settled, or check it with a guard that only throws.",
          ruleID: "web-e2e-snapshot-conditional-boundary",
          specifier: "web-e2e-snapshot-conditional-boundary",
        });
      }
    const visit = (node) => {
      const literal = ts.isStringLiteralLike(node) ||
        ts.isTemplateHead(node) || ts.isTemplateMiddle(node) || ts.isTemplateTail(node);
      const text = literal || ts.isIdentifier(node) ? node.text : "";
      let ruleID;
      let message;
      if (e2e && literal && /\.rdg-[A-Za-z0-9_-]+/u.test(text)) {
        ruleID = "web-e2e-grid-vendor-selector-boundary";
        message = "E2E consumers must use the grid adapter's semantic selectors.";
      } else if (e2e && relativeFile !== viewportLayoutModule && readsViewportSizeChange(node)) {
        ruleID = "web-e2e-viewport-size-boundary";
        message = "E2E code must change the window's size through viewportSettlesAt(), which returns once the page has laid out for it.";
      } else if (testUtils && (
        (literal && /\/api\/v1\/|X-Cartulary-Test-Route-Token/u.test(text)) ||
        ((literal || ts.isIdentifier(node)) && text.includes("CARTULARY_TEST_ROUTE_TOKEN"))
      )) {
        ruleID = "frontend-test-utils-route-control-boundary";
        message = "Shared test-utils must remain application-route and control-token neutral.";
      }
      if (ruleID) {
        const { line, character } = sourceFile.getLineAndCharacterOfPosition(node.getStart(sourceFile));
        diagnostics.push({
          column: character + 1, file: relativeFile, importKind: "support dependency",
          level: "error", line: line + 1, message, ruleID,
          specifier: ruleID,
        });
      }
      ts.forEachChild(node, visit);
    };
    visit(sourceFile);
  }
  return diagnostics;
}

function evaluateFile(root, config, file, imports) {
  const relativeFile = repoRelative(root, file);
  const diagnostics = [];
  for (const imported of imports) {
    for (const rule of config.rules) {
      if (!isRuleApplicable(rule, relativeFile) || isAllowedImporter(rule, relativeFile)) {
        continue;
      }
      const restricted = rule.restrictedImports.some((restriction) =>
        matchesRestriction(root, file, restriction, imported),
      );
      if (!restricted) {
        continue;
      }
      diagnostics.push({
        column: imported.column,
        file: relativeFile,
        importKind: imported.kind,
        level: rule.level,
        line: imported.line,
        message: rule.message,
        ruleID: rule.id,
        specifier: imported.specifier,
      });
    }
  }
  return diagnostics;
}

function withoutModuleExtension(value) {
  return normalizePath(value).replace(/\.(?:cjs|cts|js|jsx|mjs|mts|ts|tsx)$/u, "");
}

function evaluateProtocolTSEntrypointAllowlists(root, fileImportEntries) {
  const ownerPath = path.join(
    root,
    "contracts/protocol-ts/frontend-entrypoints.v2.json",
  );
  if (!existsSync(ownerPath)) {
    return [];
  }
  const owner = JSON.parse(readFileSync(ownerPath, "utf8"));
  if (owner.schema_id !== validateProtocolTsFrontendEntrypoints.schemaID) {
    throw new Error(
      `contracts/protocol-ts/frontend-entrypoints.v2.json must declare schema_id=${validateProtocolTsFrontendEntrypoints.schemaID}`,
    );
  }
  const entrypoints = requireArray(
    owner.entrypoints,
    "protocol TypeScript entrypoint owner entrypoints",
  );
  const importsByFile = new Map(
    fileImportEntries.map(({ file, imports }) => [repoRelative(root, file), imports]),
  );
  const diagnostics = [];
  const protocolPackagePath = path.join(root, "packages/protocol-ts/package.json");
  const protocolPackage = JSON.parse(
    readFileSync(protocolPackagePath, "utf8"),
  );
  const expectedExports = Object.fromEntries(
    entrypoints.map((entrypoint, index) => {
      const label = `protocol TypeScript entrypoint owner entrypoints[${index + 1}]`;
      const specifier = requireString(entrypoint.specifier, `${label}.specifier`);
      const authoredPath = normalizePath(
        requireString(entrypoint.authored_path, `${label}.authored_path`),
      );
      return [
        `./${specifier.slice("@cartulary/protocol-ts/".length)}`,
        `./${authoredPath.slice("packages/protocol-ts/".length)}`,
      ];
    }),
  );
  const actualExports = protocolPackage.exports;
  if (
    !actualExports ||
    typeof actualExports !== "object" ||
    Array.isArray(actualExports) ||
    JSON.stringify(Object.entries(actualExports).sort()) !==
      JSON.stringify(Object.entries(expectedExports).sort())
  ) {
    diagnostics.push({
      column: 1,
      file: "packages/protocol-ts/package.json",
      importKind: "package export map",
      level: "error",
      line: 1,
      message: "The Protocol-TS package export map must exactly match the owner-declared family entrypoints.",
      ruleID: "frontend-protocol-ts-entrypoint-export-map",
      specifier: "@cartulary/protocol-ts",
    });
  }

  for (const [index, entrypoint] of entrypoints.entries()) {
    const label = `protocol TypeScript entrypoint owner entrypoints[${index + 1}]`;
    const authoredPath = normalizePath(
      requireString(entrypoint.authored_path, `${label}.authored_path`),
    );
    const imports = importsByFile.get(authoredPath);
    if (!imports) {
      diagnostics.push({
        column: 1,
        file: authoredPath,
        importKind: "owner-declared entrypoint",
        level: "error",
        line: 1,
        message: "Every owner-declared Protocol-TS entrypoint must exist in the frontend source graph.",
        ruleID: "frontend-protocol-ts-entrypoint-generated-allowlist",
        specifier: requireString(entrypoint.specifier, `${label}.specifier`),
      });
      continue;
    }
    const allowedGeneratedModules = new Set(
      requireStringArray(
        entrypoint.generated_module_allowlist,
        `${label}.generated_module_allowlist`,
      ).map(withoutModuleExtension),
    );
    const absoluteAuthoredPath = path.join(root, authoredPath);
    for (const imported of imports) {
      const resolved = resolvedRelativeImport(
        root,
        absoluteAuthoredPath,
        imported.specifier,
        imported.resolvedPath,
      );
      const generatedModule = withoutModuleExtension(resolved);
      if (
        !generatedModule.startsWith("packages/protocol-ts/src/generated/") ||
        allowedGeneratedModules.has(generatedModule)
      ) {
        continue;
      }
      diagnostics.push({
        column: imported.column,
        file: authoredPath,
        importKind: imported.kind,
        level: "error",
        line: imported.line,
        message: "A Protocol-TS family entrypoint may import only its owner-declared generated modules.",
        ruleID: "frontend-protocol-ts-entrypoint-generated-allowlist",
        specifier: imported.specifier,
      });
    }
  }
  return diagnostics;
}

function evaluateSingletonImports(root, config, fileImportEntries) {
  const diagnostics = [];
  for (const singletonImport of config.singletonImports) {
    const matches = fileImportEntries.flatMap(({ file, imports }) => {
      const relativeFile = repoRelative(root, file);
      return imports
        .filter((imported) => imported.specifier === singletonImport.specifier)
        .map((imported) => ({
          ...imported,
          file: relativeFile,
        }));
    });

    for (const imported of matches) {
      const allowed = singletonImport.allowedImporters.some((pattern) =>
        matchesGlob(pattern, imported.file),
      );
      if (!allowed) {
        diagnostics.push({
          column: imported.column,
          file: imported.file,
          importKind: imported.kind,
          level: singletonImport.level,
          line: imported.line,
          message: singletonImport.message,
          ruleID: singletonImport.id,
          specifier: imported.specifier,
        });
      }
    }

    if (matches.length !== singletonImport.requiredCount) {
      diagnostics.push({
        column: 1,
        file: "tools/frontend_import_boundaries.json",
        importKind: "singleton import",
        level: singletonImport.level,
        line: 1,
        message: `${singletonImport.message}; expected exactly ${singletonImport.requiredCount}, found ${matches.length}`,
        ruleID: singletonImport.id,
        specifier: singletonImport.specifier,
      });
    }
  }
  return diagnostics;
}

function evaluateRawDesignTokenLiterals(root, config, records) {
  const diagnostics = [];
  const documentCache = new Map();
  const tokenValuesForCheck = (check) => {
    const designPath = resolvePath(root, check.designDocument);
    if (!documentCache.has(designPath)) {
      documentCache.set(designPath, loadDesignTokenDocument(designPath));
    }
    const document = documentCache.get(designPath);
    return new Set(
      [...document.tokenMap.values()]
        .filter(
          (entry) =>
            check.tokenNamespaces.has(entry.namespace) &&
            typeof entry.raw === "string" &&
            entry.raw !== "transparent",
        )
        .map((entry) => entry.raw),
    );
  };

  for (const check of config.rawDesignTokenLiteralChecks) {
    const forbiddenValues = tokenValuesForCheck(check);
    for (const { file, content } of records) {
      const relativeFile = repoRelative(root, file);
      if (!isRuleApplicable(check, relativeFile)) {
        continue;
      }
      for (const value of forbiddenValues) {
        const index = content.indexOf(value);
        if (index < 0) {
          continue;
        }
        const { column, line } = lineColumnForIndex(content, index);
        diagnostics.push({
          column,
          file: relativeFile,
          importKind: "raw design token literal",
          level: check.level,
          line,
          message: `${check.message} Found ${value}.`,
          ruleID: check.id,
          specifier: value,
        });
      }
    }
  }
  return diagnostics;
}

// A stored timestamp is a property whose name ends in the check's suffix. It
// reaches the page as text where a JSX child is the property itself, or a
// branch, a fallback, a concatenation or a template span of that child. A
// call and an element take the value as an argument or an attribute and
// decide its form, so neither is entered. A value that reaches the page
// through a variable or a data structure is not seen.
function storedTimestampTextNodes(sourceFile, suffix) {
  const found = [];
  const stored = (node) =>
    (ts.isPropertyAccessExpression(node) && node.name.text.endsWith(suffix)) ||
    (ts.isElementAccessExpression(node) &&
      ts.isStringLiteralLike(node.argumentExpression) &&
      node.argumentExpression.text.endsWith(suffix));
  const text = (node) => {
    if (stored(node)) {
      found.push(node);
    } else if (
      ts.isParenthesizedExpression(node) ||
      ts.isNonNullExpression(node) ||
      ts.isAsExpression(node) ||
      ts.isSatisfiesExpression(node)
    ) {
      text(node.expression);
    } else if (ts.isConditionalExpression(node)) {
      text(node.whenTrue);
      text(node.whenFalse);
    } else if (ts.isBinaryExpression(node)) {
      const operator = node.operatorToken.kind;
      if (operator === ts.SyntaxKind.AmpersandAmpersandToken) {
        text(node.right);
      } else if (
        operator === ts.SyntaxKind.QuestionQuestionToken ||
        operator === ts.SyntaxKind.BarBarToken ||
        operator === ts.SyntaxKind.PlusToken
      ) {
        text(node.left);
        text(node.right);
      }
    } else if (ts.isTemplateExpression(node)) {
      for (const span of node.templateSpans) text(span.expression);
    }
  };
  const visit = (node) => {
    if (
      ts.isJsxExpression(node) &&
      node.expression &&
      (ts.isJsxElement(node.parent) || ts.isJsxFragment(node.parent))
    ) {
      text(node.expression);
    }
    ts.forEachChild(node, visit);
  };
  visit(sourceFile);
  return found;
}

function evaluateStoredTimestampText(root, config, records) {
  const diagnostics = [];
  for (const check of config.storedTimestampTextChecks) {
    for (const { file, content } of records) {
      const relativeFile = repoRelative(root, file);
      if (!file.endsWith(".tsx") || !isRuleApplicable(check, relativeFile)) {
        continue;
      }
      const sourceFile = ts.createSourceFile(
        file,
        content,
        ts.ScriptTarget.Latest,
        true,
        ts.ScriptKind.TSX,
      );
      for (const node of storedTimestampTextNodes(sourceFile, check.fieldSuffix)) {
        const start = sourceFile.getLineAndCharacterOfPosition(node.getStart(sourceFile));
        const value = node.getText(sourceFile);
        diagnostics.push({
          column: start.character + 1,
          file: relativeFile,
          importKind: "stored timestamp text",
          level: check.level,
          line: start.line + 1,
          message: `${check.message} Found ${value}.`,
          ruleID: check.id,
          specifier: value,
        });
      }
    }
  }
  return diagnostics;
}

// Interface text is JSX text, or a string literal or a template chunk that
// reads as text: it holds white space, begins with a capital letter or ends
// a sentence. A lower-case token is a code's own word, wherever it stands.
// Text assembled from several strings is read one string at a time.
function interfaceTextNodes(sourceFile) {
  const found = [];
  const readsAsText = (value) =>
    /\s/u.test(value) || /^\p{Lu}/u.test(value) || /[.…?!]$/u.test(value);
  const visit = (node) => {
    if (ts.isJsxText(node)) {
      const value = node.text.replace(/\s+/gu, " ").trim();
      if (value) found.push({ node, value });
    } else if (
      ts.isStringLiteralLike(node) ||
      ts.isTemplateHead(node) ||
      ts.isTemplateMiddle(node) ||
      ts.isTemplateTail(node)
    ) {
      const value = node.text.replace(/\s+/gu, " ").trim();
      if (readsAsText(value)) found.push({ node, value });
    }
    ts.forEachChild(node, visit);
  };
  visit(sourceFile);
  return found;
}

function evaluateInterfaceTextTerms(root, config, records) {
  const diagnostics = [];
  for (const check of config.interfaceTextTermChecks) {
    for (const { file, content } of records) {
      const relativeFile = repoRelative(root, file);
      const tsx = file.endsWith(".tsx");
      if ((!tsx && !file.endsWith(".ts")) || !isRuleApplicable(check, relativeFile)) {
        continue;
      }
      const sourceFile = ts.createSourceFile(
        file,
        content,
        ts.ScriptTarget.Latest,
        true,
        tsx ? ts.ScriptKind.TSX : ts.ScriptKind.TS,
      );
      for (const { node, value } of interfaceTextNodes(sourceFile)) {
        const text = value.toLowerCase();
        const start = sourceFile.getLineAndCharacterOfPosition(node.getStart(sourceFile));
        for (const term of check.terms) {
          if (!text.includes(term)) continue;
          diagnostics.push({
            column: start.character + 1,
            file: relativeFile,
            importKind: "interface text",
            level: check.level,
            line: start.line + 1,
            message: `${check.message} Found "${term}" in ${JSON.stringify(value.length > 80 ? `${value.slice(0, 80)}…` : value)}.`,
            ruleID: check.id,
            specifier: term,
          });
        }
      }
    }
  }
  return diagnostics;
}

function lineColumnForIndex(content, index) {
  const prefix = content.slice(0, index);
  const lines = prefix.split(/\r?\n/);
  return {
    column: lines[lines.length - 1].length + 1,
    line: lines.length,
  };
}

export function checkFrontendImportBoundaries({ root, config: rawConfig }) {
  root = path.resolve(root);
  const config = hydrateWorkspacePackageRestrictions(root, normalizeConfig(rawConfig));
  const files = collectSourceFiles(root, config);
  const resolution = createFrontendModuleResolver(root);
  const packageRestrictions = [...new Set(config.rules.flatMap(rule=>rule.restrictedImports.filter(entry=>entry.kind === "package").map(entry=>entry.name)))];
  const fileImportEntries = files.map(file=>{
    const record = sourceRecord(file);
    return {...record,imports:record.imports.map(imported=>{
      const resolvedPath = imported.ambiguous ? null : resolution.resolve(file,imported.specifier);
      return {...imported,resolvedPath,resolvedPackageName:resolution.packageName(resolvedPath),
        resolvedPackageSpecifiers:new Set(resolvedPath ? packageRestrictions.filter(name=>resolution.resolve(file,name)===resolvedPath) : [])};
    })};
  });
  const diagnostics = [
    ...fileImportEntries.flatMap(({ file, imports }) =>
      evaluateFile(root, config, file, imports),
    ),
    ...evaluateSingletonImports(root, config, fileImportEntries),
    ...evaluateAcyclicImportGraphs(root, config, fileImportEntries),
    ...evaluateProtocolTSEntrypointAllowlists(root, fileImportEntries),
    ...evaluateRawDesignTokenLiterals(root, config, fileImportEntries),
    ...evaluateStoredTimestampText(root, config, fileImportEntries),
    ...evaluateInterfaceTextTerms(root, config, fileImportEntries),
    ...evaluateSupportBoundaries(root, fileImportEntries),
    ...evaluateSelectorContract({ root, check: config.selectorContract, files, matchesGlob }),
  ];
  const errorCount = diagnostics.filter((diagnostic) => diagnostic.level === "error").length;
  const warningCount = diagnostics.filter((diagnostic) => diagnostic.level === "warning").length;
  return { diagnostics, fileCount: files.length, errorCount, warningCount };
}
