package assessmentassembly

import (
	"github.com/JochiRaider/cartulary/internal/modules/assessments"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
)

// NewMergedSubjectReader returns the Entities owner's source facts as the
// Assessments port that says which subjects are merged entities.
func NewMergedSubjectReader() assessments.MergedSubjectReader {
	return hostidentity.NewSourceFacts()
}
