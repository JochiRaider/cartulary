import { readdirSync, readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import * as ts from "typescript";
import { describe, expect, it } from "vitest";

// The boundary scans every production web source.
//cartulary:reads apps/web/src
const webSourceDirectory = path.resolve(
  path.dirname(fileURLToPath(import.meta.url)),
  "../..",
);

/** Registry-owned feature-key families a client never names in code. */
const registryKeyPrefixes = ["create_related.", "surface_pivot."] as const;

function productionSources(directory: string): string[] {
  return readdirSync(directory, { withFileTypes: true }).flatMap((entry) => {
    const target = path.join(directory, entry.name);
    if (entry.isDirectory())
      return entry.name === "generated" ? [] : productionSources(target);
    return /\.(?:ts|tsx)$/u.test(entry.name) && !entry.name.includes(".test.")
      ? [target]
      : [];
  });
}

function parse(source: string, fileName: string): ts.SourceFile {
  return ts.createSourceFile(
    fileName,
    source,
    ts.ScriptTarget.Latest,
    false,
    fileName.endsWith(".tsx") ? ts.ScriptKind.TSX : ts.ScriptKind.TS,
  );
}

/**
 * String and template literals that begin with a registry key prefix. A
 * template head counts, so `create_related.${name}` is caught; comments and
 * JSX text are not literals.
 */
function registryKeyLiterals(
  source: string,
  fileName = "source.tsx",
): string[] {
  const file = parse(source, fileName);
  const found: string[] = [];
  const visit = (node: ts.Node): void => {
    if (
      ts.isStringLiteral(node) ||
      ts.isNoSubstitutionTemplateLiteral(node) ||
      ts.isTemplateHead(node)
    ) {
      if (registryKeyPrefixes.some((prefix) => node.text.startsWith(prefix)))
        found.push(node.text);
    }
    ts.forEachChild(node, visit);
  };
  visit(file);
  return found;
}

/** Reference contract members whose values the registry owns. */
const contractIdMembers = new Set([
  "directReferenceContractId",
  "direct_reference_contract_id",
]);
const equalityOperators = new Set([
  ts.SyntaxKind.EqualsEqualsEqualsToken,
  ts.SyntaxKind.ExclamationEqualsEqualsToken,
  ts.SyntaxKind.EqualsEqualsToken,
  ts.SyntaxKind.ExclamationEqualsToken,
]);
function isContractIdAccess(node: ts.Expression): boolean {
  let target = node;
  while (ts.isParenthesizedExpression(target) || ts.isNonNullExpression(target))
    target = target.expression;
  if (ts.isPropertyAccessExpression(target))
    return contractIdMembers.has(target.name.text);
  return (
    ts.isElementAccessExpression(target) &&
    ts.isStringLiteralLike(target.argumentExpression) &&
    contractIdMembers.has(target.argumentExpression.text)
  );
}

/**
 * Picker targets come from the reference registry (`getReferencePickerTarget`):
 * no member-list sentinel surface, no hand-written picker surface table, and no
 * choice made by comparing a field's reference contract with a literal.
 * `isRecordReferenceField` in `@cartulary/view-contracts` is the one place that
 * reads contract identifiers.
 */
function referenceTargetViolations(
  source: string,
  fileName = "source.tsx",
): string[] {
  const file = parse(source, fileName);
  const found: string[] = [];
  const visit = (node: ts.Node): void => {
    if (ts.isStringLiteralLike(node) && node.text === "incident_members")
      found.push("sentinel incident_members");
    else if (ts.isIdentifier(node) && node.text === "referenceViews")
      found.push("surface table referenceViews");
    else if (
      ts.isBinaryExpression(node) &&
      equalityOperators.has(node.operatorToken.kind)
    ) {
      for (const [access, literal] of [
        [node.left, node.right],
        [node.right, node.left],
      ] as const)
        if (isContractIdAccess(access) && ts.isStringLiteralLike(literal))
          found.push(`contract comparison ${literal.text}`);
    } else if (
      ts.isSwitchStatement(node) &&
      isContractIdAccess(node.expression)
    ) {
      for (const clause of node.caseBlock.clauses)
        if (
          ts.isCaseClause(clause) &&
          ts.isStringLiteralLike(clause.expression)
        )
          found.push(`contract comparison ${clause.expression.text}`);
    }
    ts.forEachChild(node, visit);
  };
  visit(file);
  return found;
}

describe("Inspector feature-key boundary", () => {
  it("selects client behavior from typed registry facts, never from a create_related or surface_pivot key literal", () => {
    const files = productionSources(webSourceDirectory);
    expect(files.length).toBeGreaterThan(0);
    for (const file of files)
      expect(
        registryKeyLiterals(readFileSync(file, "utf8"), file),
        path.relative(webSourceDirectory, file),
      ).toEqual([]);
    expect(
      registryKeyLiterals(
        [
          'const a = "create_related.note";',
          "const b = `surface_pivot.hosts`;",
          // biome-ignore lint/suspicious/noTemplateCurlyInString: source text under test
          "const c = `create_related.${variant}`;",
          'const d = <Row feature="create_related.lesson" />;',
        ].join("\n"),
      ),
    ).toEqual([
      "create_related.note",
      "surface_pivot.hosts",
      "create_related.",
      "create_related.lesson",
    ]);
    expect(
      registryKeyLiterals(
        '// create_related.note\nconst e = "details.update";\nconst f = <p>create_related.note</p>;',
      ),
    ).toEqual([]);
  });
  it("derives picker targets from the reference registry, never from a sentinel, a surface table or a contract literal", () => {
    for (const file of productionSources(webSourceDirectory))
      expect(
        referenceTargetViolations(readFileSync(file, "utf8"), file),
        path.relative(webSourceDirectory, file),
      ).toEqual([]);
    expect(
      referenceTargetViolations(
        [
          'const a = { viewSchemaId: "incident_members" };',
          "const b = `incident_members`;",
          "const referenceViews = {};",
          "const c = { referenceViews: [] };",
          'const d = field.directReferenceContractId === "same_incident_party_ref_v1";',
          'const e = "incident_member_user_ref_v1" !== (field!).directReferenceContractId;',
          'const f = field["direct_reference_contract_id"] == "same_incident_record_ref_v1";',
          'switch (field.directReferenceContractId) { case "same_incident_decision_ref_v1": break; }',
          'const g = <Picker views={["incident_members"]} />;',
        ].join("\n"),
      ),
    ).toEqual([
      "sentinel incident_members",
      "sentinel incident_members",
      "surface table referenceViews",
      "surface table referenceViews",
      "contract comparison same_incident_party_ref_v1",
      "contract comparison incident_member_user_ref_v1",
      "contract comparison same_incident_record_ref_v1",
      "contract comparison same_incident_decision_ref_v1",
      "sentinel incident_members",
    ]);
    expect(
      referenceTargetViolations(
        [
          "// incident_members referenceViews",
          'const a = "incident_member";',
          "const b = field.directReferenceContractId !== null;",
          "const c = remote.direct_reference_contract_id === local.directReferenceContractId;",
          'const d = field.stringContractId === "same_incident_party_ref_v1";',
          "const e = <p>incident_members</p>;",
        ].join("\n"),
      ),
    ).toEqual([]);
  });
});
