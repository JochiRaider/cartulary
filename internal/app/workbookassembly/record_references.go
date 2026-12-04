package workbookassembly

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/workbook"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// recordReferenceAccess re-derives REQ-04-172 read authorization: current
// membership in any role, in any lifecycle state. Every denial conceals.
type recordReferenceAccess struct{ checker *admission.Checker }

func (a recordReferenceAccess) CanReadIncidentTx(ctx context.Context, tx pgx.Tx, incidentID, actorUserID uuid.UUID) (bool, error) {
	_, err := a.checker.CheckTx(ctx, tx, incidentID, actorUserID, admission.Requirement{AllowedRoles: admission.RolesMember, Lifecycle: admission.LifecycleAny})
	if admission.IsDenied(err, admission.DenialNotVisible) || admission.IsDenied(err, admission.DenialInsufficientRole) {
		return false, nil
	}
	return err == nil, err
}

type recordReferenceProvider struct{ owner *links.RecordReferences }

// NewRecordReferenceProvider composes the Links-owned record-reference read
// (Core 01 REQ-01-712): the entity owner answers merged state, the Artifacts
// owner withholds what a Note's association read presents, and the projection
// owner supplies counterpart labels and base surfaces.
func NewRecordReferenceProvider(pool dbport.DB, counterparts links.RecordReferenceCounterparts) (workbook.RecordReferenceProvider, error) {
	if isNilDependency(pool) || isNilDependency(counterparts) {
		return nil, errors.New("record reference dependencies are required")
	}
	owner, err := links.NewRecordReferences(pool, links.RecordReferenceDependencies{
		Access:        recordReferenceAccess{checker: admission.NewChecker(pool)},
		Merged:        hostidentity.NewSourceFacts(),
		Presentations: artifacts.NoteReferencePresentations{},
		Counterparts:  counterparts,
	})
	if err != nil {
		return nil, err
	}
	return &recordReferenceProvider{owner: owner}, nil
}

func (p *recordReferenceProvider) List(ctx context.Context, q workbook.RecordReferenceQuery) (workbook.RecordReferencePage, error) {
	read := links.RecordReferenceRead{ActorUserID: q.ActorID, IncidentID: q.Target.IncidentID, RecordID: q.Target.RecordID, Limit: q.Limit, BeforeTime: q.BeforeTime, BeforeID: q.BeforeID}
	switch q.Direction {
	case "":
		read.Incoming, read.Outgoing = true, true
	case string(links.RecordReferenceIncoming):
		read.Incoming = true
	case string(links.RecordReferenceOutgoing):
		read.Outgoing = true
	default:
		// The Workbook decoder admits only the two public tokens.
		return workbook.RecordReferencePage{}, fmt.Errorf("record reference read admitted unknown direction %q", q.Direction)
	}
	result, err := p.owner.List(ctx, read)
	if errors.Is(err, links.ErrRecordReferenceSubjectNotFound) {
		return workbook.RecordReferencePage{}, workbook.ErrRecordReferenceNotFound
	}
	if err != nil {
		return workbook.RecordReferencePage{}, err
	}
	items := make([]workbook.RecordReferenceItem, 0, len(result.Items))
	for _, item := range result.Items {
		items = append(items, workbook.RecordReferenceItem{ItemRef: item.ItemRef, Direction: string(item.Direction), LinkType: item.LinkType.String(), FieldKey: item.FieldKey, RecordID: item.RecordID, ViewSchemaID: item.ViewSchemaID, DisplayText: item.DisplayText})
	}
	return workbook.RecordReferencePage{Items: items, HasMore: result.HasMore, LastTime: result.LastTime, LastID: result.LastID}, nil
}
