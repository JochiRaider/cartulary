package networkflow

import (
	"context"
	"errors"
	"github.com/JochiRaider/cartulary/internal/modules/imports"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	"github.com/JochiRaider/cartulary/internal/modules/indicators"
	"github.com/google/uuid"
	"io"
)

// errPortabilityWiring is a Network Flow portability capability reached
// without the dependency, writer or scope that assembly and the orchestrator
// supply. It is the server's fault, never a verdict on the incident or the
// bundle.
var errPortabilityWiring = errors.New("network flow portability capability is not wired")

type committedPortabilitySources interface {
	ReadSource(context.Context, uuid.UUID) (imports.CommittedSource, error)
	OpenSource(context.Context, uuid.UUID) (imports.CommittedSource, io.ReadCloser, error)
}
type portableIndicatorReferences interface {
	FindIndicator(context.Context, uuid.UUID) (indicators.IndicatorReference, error)
}

type portabilityDependencies struct {
	incidentID uuid.UUID
	sources    committedPortabilitySources
	indicators portableIndicatorReferences
}

func (r *portabilityDependencies) ProfileScope() string     { return ProfileID }
func (r *portabilityDependencies) IncidentScope() uuid.UUID { return r.incidentID }

// Assembly supplies owner capabilities after shared admission. No owner receives
// another owner's physical storage, archive paths or transaction lifecycle.
func NewPortabilityDependencies(incidentID uuid.UUID, sources committedPortabilitySources, indicatorReferences portableIndicatorReferences) (incidentbundles.ImportDependencyAccess, error) {
	if incidentID == uuid.Nil || sources == nil || indicatorReferences == nil {
		return nil, errPortabilityWiring
	}
	return &portabilityDependencies{incidentID: incidentID, sources: sources, indicators: indicatorReferences}, nil
}
func (r *portabilityDependencies) CommittedSources() committedPortabilitySources { return r.sources }
func (r *portabilityDependencies) IndicatorReferences() portableIndicatorReferences {
	return r.indicators
}
