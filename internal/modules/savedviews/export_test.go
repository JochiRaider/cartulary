package savedviews

import (
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type CreateRequest = createRequest
type PatchRequest = patchRequest
type SavedViewVersionConflictError = savedViewVersionConflictError

const ScopeShared = scopeShared

func ParseScope(value string) (scope, bool) {
	return parseScope(value)
}

// DecodeCreateRequest and DecodePatchRequest stand in for platform body
// admission (REQ-01-715) before the member decoders; fixture bodies are valid
// JSON objects.
func DecodeCreateRequest(reader io.Reader) (createRequest, *httpapi.APIError) {
	members, apiErr := fixtureMembers(reader)
	if apiErr != nil {
		return createRequest{}, apiErr
	}
	return decodeCreateRequest(members)
}

func DecodePatchRequest(reader io.Reader, viewSchemaID string) (patchRequest, *httpapi.APIError) {
	members, apiErr := fixtureMembers(reader)
	if apiErr != nil {
		return patchRequest{}, apiErr
	}
	return decodePatchRequest(members, viewSchemaID)
}

func fixtureMembers(reader io.Reader) (map[string]json.RawMessage, *httpapi.APIError) {
	members, err := httpapi.DecodeStrictJSONObject(reader)
	if err != nil {
		return nil, httpapi.InternalAPIError(err)
	}
	return members, nil
}

type Store struct {
	application *savedViewApplication
}

func NewStore(pool dbport.DB) *Store {
	return &Store{application: newSavedViewApplication(newPostgresSavedViewRepository(pool))}
}

func (s *Store) Create(
	ctx context.Context,
	actor authn.UserRecord,
	incidentID uuid.UUID,
	request createRequest,
	now time.Time,
) (savedViewRecord, error) {
	return s.application.create(ctx, incidentID, actor.ID, request, now)
}

func (s *Store) Patch(
	ctx context.Context,
	actor authn.UserRecord,
	membershipRole string,
	incidentID uuid.UUID,
	savedViewID uuid.UUID,
	request patchRequest,
	now time.Time,
) (savedViewRecord, error) {
	return s.application.patch(ctx, incidentID, savedViewID, actor.ID, membershipRole, request, now)
}
