package workbook

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
	"github.com/google/uuid"
)

const recordReferenceRoute = "workbook.record-references"

// recordReferenceDirections are the exact public wire tokens of the optional
// `direction`; omission means both directions.
var recordReferenceDirections = keysetListFilter{member: "direction", values: []string{"incoming", "outgoing"}, optional: true}

// RecordReferenceQuery is one admitted page request of the record-reference
// read (Core 01 REQ-01-712). Direction is empty for both directions.
type RecordReferenceQuery struct {
	ActorID    uuid.UUID
	Target     RecordTarget
	Direction  string
	Limit      int
	BeforeTime *time.Time
	BeforeID   uuid.UUID
}

type RecordReferencePage struct {
	Items    []RecordReferenceItem
	HasMore  bool
	LastTime time.Time
	LastID   uuid.UUID
}

// RecordReferenceItem carries exactly the REQ-01-712 item members.
type RecordReferenceItem struct {
	ItemRef      string    `json:"item_ref"`
	Direction    string    `json:"direction"`
	LinkType     string    `json:"link_type"`
	FieldKey     *string   `json:"field_key"`
	RecordID     uuid.UUID `json:"record_id"`
	ViewSchemaID string    `json:"view_schema_id,omitempty"`
	DisplayText  string    `json:"display_text"`
}

// ErrRecordReferenceNotFound is the provider's concealed not-found outcome.
var ErrRecordReferenceNotFound = errors.New("workbook: record reference subject not found")

// RecordReferenceProvider is the Links-owned read that Workbook composes.
type RecordReferenceProvider interface {
	List(context.Context, RecordReferenceQuery) (RecordReferencePage, error)
}

type recordReferenceListRequest struct {
	query   RecordReferenceQuery
	binding pagination.Binding
}

// decodeRecordReferenceListRequest admits the public read contract in the
// REQ-01-675 validation order with `direction` in the place of `kind`.
func decodeRecordReferenceListRequest(raw string, actorID uuid.UUID, target RecordTarget, codec *pagination.Codec) (recordReferenceListRequest, *httpapi.APIError) {
	request, apiErr := decodeKeysetListQuery(raw, recordReferenceDirections, recordReferenceRoute, actorID, func(direction string) map[string]string {
		if direction == "" {
			direction = "both"
		}
		return map[string]string{"incident": target.IncidentID.String(), "record": target.RecordID.String(), "direction": direction, "order": keysetLinkOrder}
	}, codec)
	if apiErr != nil {
		return recordReferenceListRequest{}, apiErr
	}
	return recordReferenceListRequest{
		query:   RecordReferenceQuery{ActorID: actorID, Target: target, Direction: request.filter, Limit: request.limit, BeforeTime: request.beforeTime, BeforeID: request.beforeID},
		binding: request.binding,
	}, nil
}

// handleListRecordReferences serves REQ-01-712. An absent, soft-deleted,
// merged-away or foreign record, and an incident the caller cannot read, all
// take the one concealed not-found path (REQ-04-172). Visibility is
// established before the query is read.
func (s *service) handleListRecordReferences(w http.ResponseWriter, r *http.Request) {
	principal, apiErr := admittedPrincipal(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	recordID, apiErr := admittedPathUUID(r, "record_id")
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	target, err := s.recordTargets.ResolveRecordTarget(r.Context(), recordID)
	if isRecordTargetNotFound(err) || (err == nil && target.LifecycleState != RecordLifecycleActive) {
		writeAPIError(w, r, httpapi.NotFound("incident_not_found"))
		return
	}
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	if _, apiErr := s.requireIncidentRole(r.Context(), target.IncidentID, principal.User.ID, admission.RolesMember, ""); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	request, apiErr := decodeRecordReferenceListRequest(r.URL.RawQuery, principal.User.ID, target, s.cursorCodec)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	page, err := s.recordReferences.List(r.Context(), request.query)
	if errors.Is(err, ErrRecordReferenceNotFound) {
		writeAPIError(w, r, httpapi.NotFound("incident_not_found"))
		return
	}
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	var next *string
	if page.HasMore {
		token, err := encodeKeysetCursor(s.cursorCodec, request.binding, page.LastTime, page.LastID)
		if err != nil {
			writeAPIError(w, r, internalAPIError(err))
			return
		}
		next = &token
	}
	if err := s.slideSessionIfNeeded(r.Context(), &principal); err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	items := page.Items
	if items == nil {
		items = []RecordReferenceItem{}
	}
	_ = httpapi.WriteSuccessWithMeta(w, r, http.StatusOK, map[string]any{"record_id": target.RecordID.String(), "items": items}, httpapi.EnvelopeMeta{RequestID: httpapi.RequestIDFromContext(r.Context()), Paging: &httpapi.PagingMeta{Limit: request.binding.Limit, HasMore: next != nil, NextCursor: next}})
}
