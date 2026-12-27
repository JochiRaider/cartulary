package revisions

import (
	"errors"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/historycontract"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

var (
	errDuplicateTargetSemantics  = errors.New("revisions: duplicate target semantics")
	errMissingTargetSemantics    = errors.New("revisions: missing target semantics")
	errUnexpectedTargetSemantics = errors.New("revisions: unexpected target semantics")
	ErrInvalidTargetSemantics    = errors.New("revisions: invalid target semantics")
)

type compiledTargetSemantics struct {
	sourceOwnerID       string
	dispatchClass       rollbackcontract.DispatchClass
	admittedRecordTypes []string
	history             HistoryFacet
	historyValidator    HistoryValidator
	historyReferences   HistoryReferenceProjector
	rowProviders        map[string]rollbackcontract.RowSourceProvider
	nonRowProvider      rollbackcontract.NonRowTargetProvider
	rowHistory          map[string]rowHistoryProjection
	historyProjector    historycontract.Projector
}

type rowHistoryProjection struct {
	schemaID string
	project  historycontract.Projector
}

type TargetSemanticsCatalog struct {
	byTargetKind                 map[string]compiledTargetSemantics
	defaultRowTargetByRecordType map[string]string
	wholeRowRestoreByRecordType  map[string]WholeRowRestore
}

// NewTargetSemanticsCatalog compiles exact source-owner closure against the
// current generated registry. Callers cannot select or synthesize production
// requirements.
func NewTargetSemanticsCatalog(contributions []ProviderContribution) (*TargetSemanticsCatalog, error) {
	requirements, err := currentTargetSemanticsRequirements()
	if err != nil {
		return nil, err
	}
	return compileTargetSemanticsCatalog(requirements, contributions)
}
