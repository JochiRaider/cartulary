import { readdirSync, readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

// The check reads the sources of the client.
//cartulary:reads apps/web/src
const source = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");

describe("text roles", () => {
  it("take the compact metadata role whole, never one of its members", () => {
    const files = readdirSync(source, { recursive: true, encoding: "utf8" })
      .filter((file) => /\.(?:css|tsx?)$/u.test(file))
      .filter((file) => !file.includes(".test."));
    expect(files.length).toBeGreaterThan(500);
    expect(
      files.flatMap((file) =>
        readFileSync(path.join(source, file), "utf8")
          .split("\n")
          .flatMap((line, index) =>
            line.includes("--ct-typography-compact-metadata-")
              ? [`${file}:${index + 1}`]
              : [],
          ),
      ),
    ).toEqual([]);
  });
});
