package reference_data

import (
	"errors"

	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/google/uuid"
)

func referenceCatalogJobKind(kind string) string {
	switch kind {
	case "import":
		return ImportJobKind
	case "reverify":
		return reverifyJobKind
	case "refresh":
		return refreshJobKind
	default:
		return ""
	}
}

var errNotFound = errors.New("reference_data: not found")

type JobAcceptedResult struct {
	Job      jobs.Resource
	Replayed bool
}

type ActionParams struct {
	ActorUserID uuid.UUID
	PackKey     string
	PackVersion string
	Request     ActionRequest
}

type ActionResult struct {
	Version  AdministrativeVersion
	Replayed bool
}

func intPtr(value int) *int { return &value }
