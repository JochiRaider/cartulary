import path from "node:path";

// The one documentation classifier (TH-HARNESS-REQ-606, REQ-607). A path is
// classified from its repository-relative form alone. The executable-input
// policy names the roots; the documentation file types are fixed here: a
// README segment or a Markdown extension at any depth. The directories that
// contain a checkout or a run root are never classified.
const markdownExtensions = ["markdown", "md", "mdown", "mdwn", "mkd", "mkdn", "mkdown"];
const documentationSegment = new RegExp(`(?:\\.(?:${markdownExtensions.join("|")})$|^readme(?:\\.|$))`, "iu");

export function isDocumentationFileSegment(segment) {
  return documentationSegment.test(segment);
}

function hasDocumentationFileSegment(relative) {
  return relative.split("/").some(isDocumentationFileSegment);
}

function within(relative, roots) {
  return roots.some((root) => relative === root || relative.startsWith(`${root}/`));
}

// Returns restricted, documentation_maintenance, documentation_file or admitted.
export function classifyRepositoryPath(relative, policy) {
  if (within(relative, policy.restricted_roots)) return "restricted";
  if (within(relative, policy.documentation_maintenance_roots)) return "documentation_maintenance";
  if (hasDocumentationFileSegment(relative)) return "documentation_file";
  return "admitted";
}

// Git prunes these before it inspects untracked directories, which a filter
// on Git's output would reach too late. The classifier still judges every
// path Git returns.
export function documentationPathspecExcludes(policy) {
  return [
    ...[...policy.restricted_roots, ...policy.documentation_maintenance_roots]
      .map((root) => `:(top,exclude,literal)${root}`),
    ...[...markdownExtensions.map((extension) => `*.${extension}`), "README", "README.*", "**/README", "**/README.*"]
      .map((pattern) => `:(exclude,icase)${pattern}`),
  ];
}

// A retained-artifact reader classifies only the path below its run root, by
// documentation file type. A run root's own location is the caller's choice.
export function assertEvidenceRelativePath(relative) {
  if (hasDocumentationFileSegment(relative)) throw new Error("documentation is not an executable evidence input");
}

// A caller that holds one file, not a root and a path below it, classifies
// the file's own name.
export function assertEvidenceFileName(file) {
  assertEvidenceRelativePath(path.basename(path.resolve(file)));
}
