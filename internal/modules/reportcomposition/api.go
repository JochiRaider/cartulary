package reportcomposition

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// requestBody is a route body admitted once by admitBody: each top-level
// member decoded by the platform's strict decoder, which keeps every number
// token as written for the member's own grammar.
type requestBody struct {
	values map[string]any
}

// admitBody admits the members platform admission split (Core 01
// REQ-01-715) with one walk over each member's decoded value. U+0000 in a
// member name or string at any depth refuses the body before any other
// member validation (REQ-RC-019d), naming the first top-level member in name
// order that holds it; a top-level name that holds it is not attributable.
// Only then is a member the strict decoder refuses refused, naming the first
// in name order.
func admitBody(raw map[string]json.RawMessage) (requestBody, *rejection) {
	body := requestBody{values: make(map[string]any, len(raw))}
	var inadmissible *rejection
	for _, name := range slices.Sorted(maps.Keys(raw)) {
		if strings.IndexByte(name, 0) >= 0 {
			return requestBody{}, schemaRejection("")
		}
		value, err := canonicaljson.DecodeStrict(raw[name])
		if holdsNUL(value) {
			return requestBody{}, schemaRejection(name)
		}
		// Platform admission of these routes (strict Unicode, no duplicate
		// member at any depth) refuses every body the strict decoder would;
		// a member it refuses is inadmissible all the same.
		if err != nil && inadmissible == nil {
			inadmissible = schemaRejection(name)
		}
		body.values[name] = value
	}
	if inadmissible != nil {
		return requestBody{}, inadmissible
	}
	return body, nil
}

// holdsNUL reports U+0000 in a decoded value's strings or member names.
func holdsNUL(value any) bool {
	switch value := value.(type) {
	case string:
		return strings.IndexByte(value, 0) >= 0
	case []any:
		return slices.ContainsFunc(value, holdsNUL)
	case map[string]any:
		for name, item := range value {
			if strings.IndexByte(name, 0) >= 0 || holdsNUL(item) {
				return true
			}
		}
	}
	return false
}

// rejectUnknown names the first member not in allowed, in byte order, so a
// request with several reports the same one every time.
func (body requestBody) rejectUnknown(allowed ...string) *rejection {
	for _, name := range slices.Sorted(maps.Keys(body.values)) {
		if !slices.Contains(allowed, name) {
			return schemaRejection(name)
		}
	}
	return nil
}

// clientTxnID is Table 4-C client_txn_id, the Core 01 idempotency key:
// Auth's one grammar, kept exactly as sent.
func (body requestBody) clientTxnID() (string, *rejection) {
	value, present := body.values["client_txn_id"]
	parsed, isString := value.(string)
	if !present || !isString || !authn.ValidClientTxnID(parsed) {
		return "", schemaRejection("client_txn_id")
	}
	return parsed, nil
}

// baseDraftVersion is Table 4-C positive_integer.
func (body requestBody) baseDraftVersion() (int64, *rejection) {
	version, ok := finiteInteger(body.values["base_draft_version"])
	if !ok || version < 1 {
		return 0, schemaRejection("base_draft_version")
	}
	return version, nil
}

// title is an optional title member: a line_text of at most 200 scalar
// values (REQ-RC-022a). It is never null.
func (body requestBody) title() (*string, *rejection) {
	value, present := body.values["title"]
	if !present {
		return nil, nil
	}
	parsed, isString := value.(string)
	if !isString || !validLineText(parsed) || scalarCount(parsed) > maxDeckTitle {
		return nil, schemaRejection("title")
	}
	return &parsed, nil
}

// document is an optional document member, admitted whole (REQ-RC-170). It
// is never null.
func (body requestBody) document() (*storedDocument, error) {
	value, present := body.values["document"]
	if !present {
		return nil, nil
	}
	if value == nil {
		return nil, schemaRejection("document")
	}
	document, err := admitDocument(value, "document")
	if err != nil {
		return nil, err
	}
	return &document, nil
}

// A request's Normalized member is its canonical idempotency form (Table
// 6-A2): its admitted values after default materialization, with a document
// standing for its digest, encoded canonically. Encoding admitted values
// fails only on a server fault.
type createRequest struct {
	ClientTxnID string
	Title       string
	Document    storedDocument
	Normalized  []byte
}

type saveRequest struct {
	ClientTxnID      string
	BaseDraftVersion int64
	// Title and Document are nil when the save leaves them unchanged.
	Title      *string
	Document   *storedDocument
	Normalized []byte
}

// titleOnly reports a save that changes only the title, which REQ-RC-140
// announces as renamed.
func (request saveRequest) titleOnly() bool {
	return request.Document == nil
}

type retireRequest struct {
	ClientTxnID      string
	BaseDraftVersion int64
	Normalized       []byte
}

// decodeCreateRequest reads a Table 6-B body. An omitted title or document
// materializes to its default before validation (REQ-RC-019b).
func decodeCreateRequest(body requestBody) (createRequest, error) {
	if rejected := body.rejectUnknown("client_txn_id", "title", "document"); rejected != nil {
		return createRequest{}, rejected
	}
	var request createRequest
	var rejected *rejection
	if request.ClientTxnID, rejected = body.clientTxnID(); rejected != nil {
		return createRequest{}, rejected
	}
	title, rejected := body.title()
	if rejected != nil {
		return createRequest{}, rejected
	}
	if title != nil {
		request.Title = *title
	}
	document, err := body.document()
	if err != nil {
		return createRequest{}, err
	}
	if document == nil {
		if request.Document, err = storeDeck(emptyDeck()); err != nil {
			return createRequest{}, err
		}
	} else {
		request.Document = *document
	}
	request.Normalized, err = canonicaljson.MarshalExtension(map[string]any{
		"client_txn_id":   request.ClientTxnID,
		"document_sha256": request.Document.sha256,
		"title":           request.Title,
	})
	return request, err
}

// decodeSaveRequest reads a Table 6-C body, which carries a title, a
// document or both.
func decodeSaveRequest(body requestBody) (saveRequest, error) {
	if rejected := body.rejectUnknown("client_txn_id", "base_draft_version", "title", "document"); rejected != nil {
		return saveRequest{}, rejected
	}
	var request saveRequest
	var rejected *rejection
	if request.ClientTxnID, rejected = body.clientTxnID(); rejected != nil {
		return saveRequest{}, rejected
	}
	if request.BaseDraftVersion, rejected = body.baseDraftVersion(); rejected != nil {
		return saveRequest{}, rejected
	}
	if request.Title, rejected = body.title(); rejected != nil {
		return saveRequest{}, rejected
	}
	var err error
	if request.Document, err = body.document(); err != nil {
		return saveRequest{}, err
	}
	if request.Title == nil && request.Document == nil {
		return saveRequest{}, schemaRejection("")
	}
	// A member the save leaves unchanged is null in the normalized form.
	normalized := map[string]any{
		"base_draft_version": request.BaseDraftVersion,
		"client_txn_id":      request.ClientTxnID,
		"document_sha256":    nil,
		"title":              request.Title,
	}
	if request.Document != nil {
		normalized["document_sha256"] = request.Document.sha256
	}
	request.Normalized, err = canonicaljson.MarshalExtension(normalized)
	return request, err
}

// decodeRetireRequest reads a Table 6-D body.
func decodeRetireRequest(body requestBody) (retireRequest, error) {
	if rejected := body.rejectUnknown("client_txn_id", "base_draft_version"); rejected != nil {
		return retireRequest{}, rejected
	}
	var request retireRequest
	var rejected *rejection
	if request.ClientTxnID, rejected = body.clientTxnID(); rejected != nil {
		return retireRequest{}, rejected
	}
	if request.BaseDraftVersion, rejected = body.baseDraftVersion(); rejected != nil {
		return retireRequest{}, rejected
	}
	var err error
	request.Normalized, err = canonicaljson.MarshalExtension(map[string]any{
		"base_draft_version": request.BaseDraftVersion,
		"client_txn_id":      request.ClientTxnID,
	})
	return request, err
}
