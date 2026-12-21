package links

import (
	"slices"

	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
)

// RecordReferenceLinkTypesForTest returns the record-reference membership, so
// that the plan test reads the plan of the window the read runs.
func RecordReferenceLinkTypesForTest() []vocabulary.LinkType {
	return slices.Clone(recordReferenceLinkTypes)
}
