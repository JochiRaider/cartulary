package queryengine

import (
	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

// recordBaseSurfaceSQL renders the view_schema_id of the canonical base
// surface (Core 01 Table 7.4-A) of the record identified by recordID and
// recordType. It reads the artifact projection only for an Artifact, whose
// surface depends on its subtype. A type without a base surface yields NULL,
// which relatedItemSQL leaves out of the item.
func recordBaseSurfaceSQL(recordID, recordType sqlshape.Fragment) sqlshape.Fragment {
	direct := []sqlshape.Fragment{}
	artifact := []sqlshape.Fragment{}
	for _, surface := range viewschema.BaseSurfaces() {
		if surface.ArtifactType != "" {
			artifact = append(artifact, sqlshape.Format("WHEN %s THEN %s", sqlshape.Quote(surface.ArtifactType), sqlshape.Quote(surface.ViewSchemaID)))
			continue
		}
		direct = append(direct, sqlshape.Format("WHEN %s THEN %s", sqlshape.Quote(surface.RecordType), sqlshape.Quote(surface.ViewSchemaID)))
	}
	space := sqlshape.Literal("\n    ")
	return sqlshape.Format(`CASE %s
    %s
    WHEN 'artifact' THEN (
        SELECT CASE l.artifact_type
            %s
        END
          FROM artifact_grid_projection l
         WHERE l.record_id = %s)
END`, recordType, sqlshape.Join(direct, space), sqlshape.Join(artifact, sqlshape.Literal("\n            ")), recordID)
}

// relatedItemSQL builds one related-record collection item. The item carries
// the base surface of its record under REQ-01-615a, and omits the member when
// the record has none.
func relatedItemSQL(itemRef sqlshape.Fragment, itemKind string, displayText sqlshape.Fragment, idMember string, recordID, recordType sqlshape.Fragment) sqlshape.Fragment {
	return sqlshape.Format(`jsonb_strip_nulls(jsonb_build_object(
        'item_ref', %s,
        'item_kind', %s,
        'display_text', %s,
        %s, %s::text,
        'view_schema_id', %s
    ))`, itemRef, sqlshape.Quote(itemKind), displayText, sqlshape.Quote(idMember), recordID, recordBaseSurfaceSQL(recordID, recordType))
}
