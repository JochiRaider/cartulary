package importassembly

import (
	"fmt"

	"github.com/JochiRaider/cartulary/internal/app/assessmentassembly"
	"github.com/JochiRaider/cartulary/internal/modules/assessments"
	assessmentprojection "github.com/JochiRaider/cartulary/internal/modules/assessments/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	"github.com/JochiRaider/cartulary/internal/modules/imports/ownerfacade"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

func newAssessmentImportCreateFacade(
	targetViewSchemaID string,
	facadeID string,
	pool dbport.DB,
	projectionRows assessmentprojection.Rows,
	appender *revisions.Appender,
	publications collaboration.RecordChangedAppender,
	conflictFields conflicts.FieldResolver,
) (ownerfacade.ImportOwnerCreateFacade, error) {
	history, err := assessmentassembly.NewRevisionHistory(appender, conflictFields)
	if err != nil {
		return nil, fmt.Errorf("compose assessment import facade: %w", err)
	}
	create, err := assessmentassembly.NewCreateDependencies(pool, hostidentity.NewSourceFacts(), projectionRows, history, publications)
	if err != nil {
		return nil, fmt.Errorf("compose assessment import facade: %w", err)
	}
	return assessments.NewImportCreateFacade(targetViewSchemaID, facadeID, create)
}
