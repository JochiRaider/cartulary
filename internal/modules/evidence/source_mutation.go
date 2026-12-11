package evidence

import (
	"errors"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	evidenceprojection "github.com/JochiRaider/cartulary/internal/modules/evidence/projectionports"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type sourceMutationService struct {
	source    evidenceSourceKernel
	mutations evidenceSourceMutationKernel
}

func newSourceMutationService(
	pool dbport.DB,
	projectionRows evidenceprojection.MutationRows,
	appender *revisions.Appender,
	intents collaboration.RecordChangedAppender,
	incidentState evidenceIncidentAdmissionPort,
	recordEnvelopes evidenceRecordEnvelopePort,
	conflictFields conflicttokens.FieldResolver,
) (*sourceMutationService, error) {
	if isNilCapability(pool) {
		return nil, errors.New("compose Evidence source mutations: Postgres is required")
	}
	if isNilCapability(projectionRows) {
		return nil, errors.New("compose Evidence source mutations: Projections is required")
	}
	if appender == nil {
		return nil, errors.New("compose Evidence source mutations: Revisions is required")
	}
	if isNilCapability(intents) {
		return nil, errors.New("compose Evidence source mutations: Collaboration is required")
	}
	if isNilCapability(incidentState) {
		return nil, errors.New("compose Evidence source mutations: incident state is required")
	}
	if isNilCapability(recordEnvelopes) {
		return nil, errors.New("compose Evidence source mutations: record envelopes are required")
	}
	if isNilCapability(conflictFields) {
		return nil, errors.New("compose Evidence source mutations: conflict fields are required")
	}
	service := &sourceMutationService{}
	service.source = evidenceSourceKernel{
		records:     recordEnvelopes,
		rows:        service,
		projections: projectionRows,
	}
	service.mutations = evidenceSourceMutationKernel{
		incidents:      incidentState,
		source:         service.source,
		revisions:      newRevisionAppendAdapter(appender),
		collaboration:  intents,
		conflictFields: conflictFields,
	}
	return service, nil
}
