import { readFileSync, readdirSync, rmSync } from "node:fs";
import path from "node:path";

// The installation holds no ELK. elkjs is published under EPL-2.0, which is
// not a permissive license, and every diagram is arranged by the slide kit's
// own layout instead. The lockfile leaves the package out, and Cartulary's
// patch takes the layouts that load it out of Mermaid. Mermaid's published
// files still hold copies of it, which nothing loads: they are removed here
// before the package is installed.

// Under Mermaid's dist directory: the chunks that hold or load ELK, and the
// builds that are one file each or that no renderer page uses.
export const mermaidFilesWithElk = [
  "chunks/mermaid.core/elk-QONTBCTQ.mjs",
  "chunks/mermaid.core/elk-QONTBCTQ.mjs.map",
  "chunks/mermaid.esm/elk-V4PLJRSU.mjs",
  "chunks/mermaid.esm/elk-V4PLJRSU.mjs.map",
  "chunks/mermaid.esm.min",
  "mermaid.esm.min.mjs",
  "mermaid.esm.min.mjs.map",
  "mermaid.js",
  "mermaid.js.map",
  "mermaid.min.js",
  "mermaid.min.js.map",
];

/**
 * Removes Mermaid's copies of ELK from a node_modules directory. A file that
 * is not there is an error, so a Mermaid upgrade that renames one stops here.
 */
export function removeElk(modules) {
  for (const name of mermaidFilesWithElk) rmSync(path.join(modules, "mermaid/dist", name), { recursive: true });
}

// The name every build of ELK gives its algorithms and options.
const mark = Buffer.from("org.eclipse.elk");

/** The files under a directory that hold ELK's code, in path order. */
export function filesWithElk(directory) {
  return readdirSync(directory, { recursive: true, withFileTypes: true })
    .filter((entry) => entry.isFile())
    .map((entry) => path.join(entry.parentPath, entry.name))
    .filter((file) => readFileSync(file).includes(mark))
    .map((file) => path.relative(directory, file))
    .sort();
}
