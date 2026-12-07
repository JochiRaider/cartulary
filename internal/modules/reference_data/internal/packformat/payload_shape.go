package packformat

import (
	"github.com/JochiRaider/cartulary/referencepacks/format/dataset"
)

// A profile's payload shape decides how its content is summarized, read and
// served. payloadShapes is the one declaration of what follows from a shape:
// no other site names one. A new shape is one entry here, plus the rule
// functions of the profiles that use it.
type payloadShape struct {
	// summary is the content_summary.kind that a manifest of the shape
	// declares.
	summary string
	// item is the kind of row that a consumer entry read returns.
	item string
	// streams are the payload members that this package reads row by row, in
	// the order every pass reads them. The generic shape has none: the format
	// library's dataset model reads its content.
	streams []contentStream
}

// contentStream is one payload member of a content shape. findingID names the
// row field that findings report as the entry ID; relationship findings carry
// none.
type contentStream struct {
	kind, file, path, idName, findingID string
}

// genericShape is the shape of the generic dataset model.
const genericShape = "dataset"

var payloadShapes = map[string]payloadShape{
	"entries": {summary: "entries", item: "entry", streams: []contentStream{
		{kind: "entry", file: "payload/entries.ndjson", path: "$.entries", idName: "entry_id", findingID: "entry_id"},
	}},
	"objects_relationships": {summary: "objects_relationships", item: "object", streams: []contentStream{
		{kind: "object", file: "payload/objects.ndjson", path: "$.objects", idName: "object_id", findingID: "object_id"},
		{kind: "relationship", file: "payload/relationships.ndjson", path: "$.relationships", idName: "relationship_id"},
	}},
	genericShape: {summary: "objects_relationships", item: "object"},
}

// genericModel is the content model of the generic shape. The standardized
// dataset profiles use it, and so does every advisory key that no profile
// reserves. Its content rules are the format library's; this declaration
// holds what Reference Data adds.
var genericModel = struct {
	// profile is the profile of a key that no standardized profile reserves,
	// without the key.
	profile Profile
	// authority gives the authority class of each pack kind that the model
	// admits. A pack of another kind cannot use the model.
	authority map[string]string
	// maxEntryID bounds an entry identifier that a consumer request names.
	maxEntryID int
}{
	profile: Profile{
		ID: dataset.ProfileID, Version: "1", Shape: genericShape, MaxLineBytes: 4194304,
		Schemas: map[string]string{
			"descriptor":   "profiles/dataset.descriptor.v1.schema.json",
			"object":       "profiles/dataset.object.v1.schema.json",
			"relationship": "profiles/dataset.relationship.v1.schema.json",
		},
	},
	authority:  map[string]string{"framework": "framework_reference", "enrichment": "advisory_enrichment"},
	maxEntryID: 512,
}

// IsGenericProfile reports whether a content profile identifier is the
// generic dataset model's. The profile catalog check below makes it the same
// question as whether a profile has the generic shape.
func IsGenericProfile(id string) bool { return id == genericModel.profile.ID }

// checkedProfiles binds the profile catalog to the shape table: every profile
// has a declared shape, and a profile has the generic shape exactly when it
// has the generic model's identifier, version, kind and authority.
func checkedProfiles(catalog map[string]Profile) map[string]Profile {
	for key, p := range catalog {
		_, declared := payloadShapes[p.Shape]
		generic := p.Shape == genericShape
		if !declared || generic != IsGenericProfile(p.ID) || generic && (p.Version != genericModel.profile.Version || p.Authority == "" || genericModel.authority[p.Kind] != p.Authority) {
			panic("reference pack profile catalog does not match the shape table: " + key)
		}
	}
	return catalog
}
