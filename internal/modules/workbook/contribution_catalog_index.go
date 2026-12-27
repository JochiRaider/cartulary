package workbook

type contributionCatalogIndexes struct {
	queries     map[string]QueryProvider
	creates     map[string]CreateProvider
	patches     map[string]PatchProvider
	conflicts   map[string]ConflictProvider
	clipboards  map[string]ClipboardProvider
	bulk        map[string]BulkProvider
	linkedNotes map[string]LinkedNoteProvider
	supersedes  map[string]SupersedeProvider
}

// newWorkbookContributionCatalog indexes the validated contributions. The
// read-only patch surfaces come from the schema registry and need none.

func newWorkbookContributionCatalog(indexes contributionCatalogIndexes) *WorkbookContributionCatalog {
	return &WorkbookContributionCatalog{
		queries:     indexes.queries,
		creates:     indexes.creates,
		patches:     indexes.patches,
		readOnly:    readOnlyPatchSurfaces(),
		conflicts:   indexes.conflicts,
		clipboards:  indexes.clipboards,
		bulk:        indexes.bulk,
		linkedNotes: indexes.linkedNotes,
		supersedes:  indexes.supersedes,
	}
}
