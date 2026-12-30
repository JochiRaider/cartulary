package artifacts

import (
	"github.com/JochiRaider/cartulary/internal/gen/contractartifacts"
	"github.com/JochiRaider/cartulary/internal/modules/artifacts/internal/sourcecatalog"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

const (
	CommLogViewSchemaID              = contractartifacts.CommLogViewSchemaID
	FindingsViewSchemaID             = contractartifacts.FindingViewSchemaID
	ForensicKeywordsViewSchemaID     = contractartifacts.ForensicKeywordViewSchemaID
	HandoffViewSchemaID              = contractartifacts.HandoffViewSchemaID
	InvestigativeQueriesViewSchemaID = contractartifacts.InvestigativeQueryViewSchemaID
	LessonViewSchemaID               = contractartifacts.LessonViewSchemaID
	NotesViewSchemaID                = contractartifacts.NoteViewSchemaID
	StatusReviewViewSchemaID         = contractartifacts.StatusReviewViewSchemaID
)

// Surface is one view whose rows this module creates, with its resolved view
// schema. Composition binds a surface to a route, so an entry point that takes
// one has no view identifier to look up.
type Surface struct {
	schema viewschema.Schema
}

// ViewSchemaID returns the identifier of the surface's view schema.
func (s Surface) ViewSchemaID() string {
	return s.schema.ViewSchemaID
}

// Surfaces lists every Artifact surface in source-catalog order.
func Surfaces() ([]Surface, error) {
	catalog, err := sourcecatalog.Load()
	if err != nil {
		return nil, err
	}
	entries := catalog.Surfaces()
	surfaces := make([]Surface, 0, len(entries))
	for _, entry := range entries {
		surfaces = append(surfaces, surfaceFor(entry.ViewSchemaID))
	}
	return surfaces, nil
}

func surfaceFor(viewSchemaID string) Surface {
	return Surface{schema: viewschema.MustLookup(viewSchemaID)}
}

func artifactTypeForView(viewSchemaID string) string {
	catalog, err := sourcecatalog.Load()
	if err != nil {
		return ""
	}
	surface, ok := catalog.SurfaceByViewID(viewSchemaID)
	if !ok {
		return ""
	}
	return surface.ArtifactType
}

func isArtifactBackedView(viewSchemaID string) bool {
	return artifactTypeForView(viewSchemaID) != ""
}
