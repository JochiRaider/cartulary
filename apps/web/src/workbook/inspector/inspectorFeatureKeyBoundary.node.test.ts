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

/**
 * String and template literals that begin with a registry key prefix. A
 * template head counts, so `create_related.${name}` is caught; comments and
 * JSX text are not literals.
 */
function registryKeyLiterals(
  source: string,
  fileName = "source.tsx",
): string[] {
  const file = ts.createSourceFile(
    fileName,
    source,
    ts.ScriptTarget.Latest,
    false,
    fileName.endsWith(".tsx") ? ts.ScriptKind.TSX : ts.ScriptKind.TS,
  );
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
});
