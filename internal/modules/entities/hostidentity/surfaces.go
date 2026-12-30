package hostidentity

import (
	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

// Surface is one view whose rows this package creates, Hosts or Identities,
// with its resolved view schema. Composition binds a surface to a route, so an
// entry point that takes one has no view identifier to look up.
type Surface struct {
	schema viewschema.Schema
}

// HostSurface returns the Hosts surface.
func HostSurface() Surface {
	return Surface{schema: viewschema.MustLookup(entitycontract.HostsViewSchemaID)}
}

// IdentitySurface returns the Identities surface.
func IdentitySurface() Surface {
	return Surface{schema: viewschema.MustLookup(entitycontract.IdentitiesViewSchemaID)}
}

// ViewSchemaID returns the identifier of the surface's view schema.
func (s Surface) ViewSchemaID() string {
	return s.schema.ViewSchemaID
}
