package packformat

import (
	"strings"

	"github.com/JochiRaider/cartulary/internal/gen/contractreferencepacks"
	formatschema "github.com/JochiRaider/cartulary/referencepacks/format/schema"
)

func projection(name string) []byte {
	for _, artifact := range contractreferencepacks.Artifacts {
		if artifact.Path == "contracts/reference-packs/"+name {
			return []byte(artifact.JSON)
		}
	}
	panic("reference pack build is missing a required typed projection: " + name)
}

// Application projections resolve only within compiled owner artifacts. The
// neutral format library owns schema evaluation and bounded diagnostics.
type shape struct{ compiled *formatschema.Shape }

func projectionResources() map[string][]byte {
	resources := map[string][]byte{}
	for _, a := range contractreferencepacks.Artifacts {
		resources[strings.TrimPrefix(a.Path, "contracts/reference-packs/")] = []byte(a.JSON)
	}
	return resources
}
func compileProjection(name string) *shape {
	return &shape{formatschema.Compile(projectionResources(), fixedShapeLimits, name)}
}

func (s *shape) matches(value any) bool { return s.compiled.Matches(value) }
func (s *shape) walk(value any, path string, emit FindingSink) error {
	return s.compiled.Walk(value, path, emit)
}
func (s *shape) property(name string) *shape {
	child := s.compiled.Property(name)
	if child == nil {
		return nil
	}
	return &shape{child}
}
