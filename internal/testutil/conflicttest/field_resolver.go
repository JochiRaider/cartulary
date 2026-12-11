package conflicttest

import (
	"fmt"

	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

// NewViewFieldResolver builds the conflict-field resolver for the named views
// from their registered view schemas, as the Revisions runtime does, for
// in-package owner tests that cannot import that runtime.
func NewViewFieldResolver(viewSchemaIDs ...string) conflicttokens.FieldResolver {
	contributions := make([]conflicttokens.FieldResolverContribution, 0, len(viewSchemaIDs))
	for _, viewSchemaID := range viewSchemaIDs {
		schema, ok := viewschema.Lookup(viewSchemaID)
		if !ok {
			panic(fmt.Sprintf("conflicttest: view schema %q is not registered", viewSchemaID))
		}
		fields := schema.Fields()
		descriptors := make([]conflicttokens.FieldDescriptor, 0, len(fields))
		for _, field := range fields {
			descriptors = append(descriptors, conflicttokens.FieldDescriptor{
				FieldKey:                field.FieldKey,
				ValueKind:               field.WriteKind,
				Writable:                field.Writable,
				ConflictResolutionClass: field.ConflictResolutionClass,
			})
		}
		contributions = append(contributions, conflicttokens.FieldResolverContribution{
			ProviderID:    "conflicttest#" + viewSchemaID,
			SourceOwnerID: "conflicttest",
			ViewSchemaID:  viewSchemaID,
			Fields:        descriptors,
		})
	}
	catalog, err := conflicttokens.NewFieldResolverCatalog(viewSchemaIDs, contributions...)
	if err != nil {
		panic(err)
	}
	return catalog
}
