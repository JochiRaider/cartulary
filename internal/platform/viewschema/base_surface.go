package viewschema

import (
	"fmt"
	"slices"
	"strings"
)

// artifactRecordType is the record type whose base surface depends on its
// artifact subtype.
const artifactRecordType = "artifact"

// BaseSurface maps one record type, and for an artifact one artifact subtype,
// to the view schema that is its canonical base surface (Core 01 Table 7.4-A).
type BaseSurface struct {
	RecordType   string
	ArtifactType string
	ViewSchemaID string
}

var baseSurfaces []BaseSurface

// BaseSurfaces returns every base-surface mapping in a stable order: record
// type, then artifact subtype.
func BaseSurfaces() []BaseSurface {
	loadRegistry()
	return slices.Clone(baseSurfaces)
}

// BaseSurfaceFor returns the base surface of a record. artifactType is read
// only for artifact records.
func BaseSurfaceFor(recordType, artifactType string) (string, bool) {
	loadRegistry()
	if recordType != artifactRecordType {
		artifactType = ""
	}
	for _, surface := range baseSurfaces {
		if surface.RecordType == recordType && surface.ArtifactType == artifactType {
			return surface.ViewSchemaID, true
		}
	}
	return "", false
}

// buildBaseSurfaces derives the mapping from each schema's source record types
// and canonical source filter, so that no second table can drift from the
// view-schema contracts.
func buildBaseSurfaces(documents []schemaDocument) []BaseSurface {
	surfaces := []BaseSurface{}
	owners := map[BaseSurface]string{}
	for _, document := range documents {
		artifactType := ""
		if filter := document.CanonicalSourceFilter; filter != nil && filter.Kind == "artifact_type" {
			artifactType = filter.Value
		}
		for _, recordType := range document.SourceRecordTypes {
			if (recordType == artifactRecordType) != (artifactType != "") {
				panic(fmt.Sprintf("viewschema: %s must name an artifact subtype exactly when its source record type is artifact", document.ViewSchemaID))
			}
			key := BaseSurface{RecordType: recordType, ArtifactType: artifactType}
			if other, exists := owners[key]; exists {
				panic(fmt.Sprintf("viewschema: %s and %s both claim record type %q subtype %q", other, document.ViewSchemaID, recordType, artifactType))
			}
			owners[key] = document.ViewSchemaID
			key.ViewSchemaID = document.ViewSchemaID
			surfaces = append(surfaces, key)
		}
	}
	slices.SortFunc(surfaces, func(left, right BaseSurface) int {
		if order := strings.Compare(left.RecordType, right.RecordType); order != 0 {
			return order
		}
		return strings.Compare(left.ArtifactType, right.ArtifactType)
	})
	return surfaces
}
