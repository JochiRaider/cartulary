package workbook

import (
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
	"github.com/google/uuid"
)

const noteAssociationRoute = "workbook.note-associations"

type noteAssociationListRequest struct {
	query   NoteAssociationQuery
	binding pagination.Binding
}

// noteAssociationKinds are the exact public wire tokens of `kind`, not
// relationship policy.
var noteAssociationKinds = keysetListFilter{member: "kind", values: []string{"source", "evidence", "related_note"}}

// decodeNoteAssociationListRequest admits only the public read contract. The
// caller must establish current visibility first; source eligibility and link
// semantics remain behind NoteAssociationProvider.
func decodeNoteAssociationListRequest(raw string, actorID uuid.UUID, target RecordTarget, codec *pagination.Codec) (noteAssociationListRequest, *httpapi.APIError) {
	request, apiErr := decodeKeysetListQuery(raw, noteAssociationKinds, noteAssociationRoute, actorID, func(kind string) map[string]string {
		return map[string]string{"incident": target.IncidentID.String(), "note": target.RecordID.String(), "kind": kind, "order": keysetLinkOrder}
	}, codec)
	if apiErr != nil {
		return noteAssociationListRequest{}, apiErr
	}
	return noteAssociationListRequest{
		query:   NoteAssociationQuery{ActorID: actorID, Target: target, Kind: request.filter, Limit: request.limit, BeforeTime: request.beforeTime, BeforeID: request.beforeID},
		binding: request.binding,
	}, nil
}
