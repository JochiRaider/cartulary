// A Playwright title is its title path in Playwright's display form: suite
// components and the test title joined by " › ". No component may contain
// the separator, so the path is exact and needs no source parsing. This
// module reads nothing: the catalog's selector resolution and the browser
// group runner, which takes its rows from the plan, share it.
const playwrightSeparator = " › ";

export function playwrightTitlePath(title, label = "Playwright title") {
  const parts = String(title).split(playwrightSeparator);
  if (parts.some((part) => !part || part.trim() !== part || /[\r\n›]/u.test(part))) {
    throw new Error(`${label} ${JSON.stringify(title)} is not an exact Playwright title path`);
  }
  return parts;
}

// The test's own title, as Playwright reports it for a spec.
export function playwrightLeafTitle(title) {
  return playwrightTitlePath(title).at(-1);
}

// The exact test-list selection of Playwright rows, from their titles.
export function playwrightSelection(rows) {
  return rows.flatMap((row) => {
    if (row.runner !== "playwright") throw new Error("browser selection requires Playwright rows");
    return row.selector.titles.map((title) => ({
      row_id: row.row_id, project_id: row.selector.project_id, file: row.selector.file,
      title_path: playwrightTitlePath(title, row.row_id),
    }));
  });
}
