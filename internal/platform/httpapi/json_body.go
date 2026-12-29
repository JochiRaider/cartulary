package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/JochiRaider/cartulary/internal/gen/openapioperations"
	"github.com/JochiRaider/cartulary/internal/platform/strictjson"
)

// JSONBodyDeclaration is an operation's JSON request-body declaration (Core 01
// REQ-01-715 and REQ-01-716): the error code it declares at 400 for a
// malformed body; its reason code, which ClassReasonCodes overrides for a
// failure class whose reason an adopted subsystem NLSpec fixes; static Details
// that every malformed-body failure carries, and NullDetails, members it
// carries as JSON null because its owner's error contract requires them and a
// malformed body cannot know them; whether malformed UTF-8 and unpaired
// surrogate escapes are rejected rather than replaced; MaxBytes, the encoded
// byte bound of the operation's Core 01 Table 3.3.6-C size class, which every
// declaration carries and whose excess every operation answers the same way;
// and, for a view query, that an empty or whitespace-only body is admitted as
// {}.
type JSONBodyDeclaration struct {
	ErrorCode        string
	ReasonCode       string
	ClassReasonCodes map[JSONBodyFailureClass]string
	Details          map[string]string
	NullDetails      []string
	StrictUnicode    bool
	MaxBytes         int64
	EmptyBodyObject  bool
}

// JSONBodyFailureClass is one of REQ-01-715's malformed-body failure classes.
// A body that fails more than one class fails with the class met first when
// it is read from its start; rejected Unicode is met before any other.
type JSONBodyFailureClass string

const (
	// JSONBodyNotObject: the body is empty, or its first JSON token does not
	// open an object.
	JSONBodyNotObject JSONBodyFailureClass = "not_object"
	// JSONBodyMalformed: the body is not valid JSON, including rejected
	// malformed UTF-8 or unpaired surrogate escapes.
	JSONBodyMalformed JSONBodyFailureClass = "malformed"
	// JSONBodyDuplicateMember: a member name repeats within one object at any
	// depth.
	JSONBodyDuplicateMember JSONBodyFailureClass = "duplicate_member"
	// JSONBodyTrailingData: a JSON value or token follows the object.
	JSONBodyTrailingData JSONBodyFailureClass = "trailing_data"
)

func validJSONBodyFailureClass(class JSONBodyFailureClass) bool {
	switch class {
	case JSONBodyNotObject, JSONBodyMalformed, JSONBodyDuplicateMember, JSONBodyTrailingData:
		return true
	}
	return false
}

// malformedJSONBodyMessage is the human-readable summary of every
// malformed-body response; error.code and reason_code carry its meaning.
const malformedJSONBodyMessage = "request body must be one JSON object"

// A request without the JSON media type is answered with this status, code and
// message, and with empty details (Core 01 REQ-01-724).
const (
	unsupportedMediaTypeCode    = "unsupported_media_type"
	unsupportedMediaTypeMessage = "request body must be sent as application/json"
)

// A body over its operation's byte bound is answered with this status, code
// and message, and with the bound as the only detail (Core 01 REQ-01-716).
const (
	overBoundJSONBodyCode    = "request_body_too_large"
	overBoundJSONBodyDetail  = "limit_bytes"
	overBoundJSONBodyMessage = "request body exceeds the encoded byte limit"
)

// heldJSONBodyContextKey holds the request body of an operation that declares
// a JSON body. Route resolution moves the body there and hands the handler
// http.NoBody, so AdmitJSONBody is the only reader of a JSON body: an owner
// cannot decode one itself, whatever it names the request.
type heldJSONBodyContextKey struct{}

// holdJSONBody moves the body of a request for an operation that declares a
// JSON body into the request's context, leaving the request it returns with
// http.NoBody. Any other request is returned with its body in place.
func holdJSONBody(r *http.Request, metadata OperationMetadata) *http.Request {
	ctx := context.WithValue(r.Context(), operationMetadataContextKey{}, metadata)
	if metadata.JSONBody == nil {
		return r.WithContext(ctx)
	}
	body := r.Body
	if body == nil {
		body = http.NoBody
	}
	held := r.WithContext(context.WithValue(ctx, heldJSONBodyContextKey{}, body))
	held.Body = http.NoBody
	return held
}

// AdmitJSONBody admits the request body of the bound operation that declares a
// JSON body (Core 01 REQ-01-715, REQ-01-716 and REQ-01-724): exactly one
// duplicate-free JSON object with no trailing data, sent as application/json,
// within the declared byte bound; an operation that declares EmptyBodyObject
// admits an empty or whitespace-only body as {}. It returns the object's
// members as raw JSON for the owner's own member admission, or the answer for
// the failure, which the handler writes without any further effect.
//
// The media type is decided first and from the header alone. An operation that
// declares EmptyBodyObject needs none when the request sends no body byte,
// which takes at most one byte to tell.
//
// A body over the bound is refused before any of it is parsed: from the
// request's declared length alone when that exceeds the bound, and otherwise
// after reading at most one byte more than the bound.
//
// The handler calls it where its route's admission order places body
// decoding: after the route's own authentication, visibility and role
// admission, unless the body addresses the resource being admitted, and
// before any target-specific work or idempotency lookup. It reads the body
// that route resolution held back from the handler. Calling it for an
// operation that declares no JSON body is an internal error.
func AdmitJSONBody(r *http.Request) (map[string]json.RawMessage, *APIError) {
	metadata, ok := OperationMetadataFromContext(r.Context())
	body, held := r.Context().Value(heldJSONBodyContextKey{}).(io.Reader)
	if !ok || metadata.JSONBody == nil || !held {
		return nil, InternalAPIError(nil)
	}
	declaration := *metadata.JSONBody
	if !sentAsJSON(r.Header) {
		if declaration.EmptyBodyObject && r.ContentLength <= 0 && holdsNoByte(body) {
			return map[string]json.RawMessage{}, nil
		}
		return nil, unsupportedMediaType()
	}
	if r.ContentLength > declaration.MaxBytes {
		return nil, overBoundJSONBody(declaration.MaxBytes)
	}
	data, err := io.ReadAll(io.LimitReader(body, declaration.MaxBytes+1))
	if int64(len(data)) > declaration.MaxBytes {
		return nil, overBoundJSONBody(declaration.MaxBytes)
	}
	if err != nil {
		return nil, malformedJSONBody(declaration, JSONBodyMalformed)
	}
	if declaration.EmptyBodyObject && len(bytes.TrimLeft(data, " \t\r\n")) == 0 {
		return map[string]json.RawMessage{}, nil
	}
	decode := strictjson.DecodeObject
	if declaration.StrictUnicode {
		decode = strictjson.DecodeUnicodeObject
	}
	members, err := decode(bytes.NewReader(data))
	if err != nil {
		return nil, malformedJSONBody(declaration, jsonBodyFailureClass(err))
	}
	return members, nil
}

// sentAsJSON reports whether header holds exactly one Content-Type line and it
// names the JSON media type.
func sentAsJSON(header http.Header) bool {
	lines := header.Values("Content-Type")
	return len(lines) == 1 && isJSONMediaType(lines[0])
}

// isJSONMediaType reports whether a Content-Type value is application/json, in
// any letter case, with no parameter or with charset=utf-8 alone. It is the one
// rule for a JSON request body (Core 01 REQ-01-724) and for the metadata part
// of a multipart one (REQ-01-550).
func isJSONMediaType(value string) bool {
	mediaType, params, err := mime.ParseMediaType(value)
	if err != nil || mediaType != "application/json" {
		return false
	}
	return len(params) == 0 || len(params) == 1 && strings.EqualFold(params["charset"], "utf-8")
}

// holdsNoByte reports whether body ends before its first byte.
func holdsNoByte(body io.Reader) bool {
	_, err := io.ReadFull(body, make([]byte, 1))
	return errors.Is(err, io.EOF)
}

// unsupportedMediaType is every operation's answer to a request without the
// JSON media type.
func unsupportedMediaType() *APIError {
	return &APIError{
		Status:  http.StatusUnsupportedMediaType,
		Code:    unsupportedMediaTypeCode,
		Message: unsupportedMediaTypeMessage,
		Details: map[string]any{},
	}
}

// jsonBodyFailureClass classifies a strictjson failure. strictjson reads the
// body from its start and stops at the first failure it meets, after the
// Unicode check when that runs, which is REQ-01-715's class precedence.
func jsonBodyFailureClass(err error) JSONBodyFailureClass {
	switch {
	case errors.Is(err, strictjson.ErrNotObject):
		return JSONBodyNotObject
	case errors.Is(err, strictjson.ErrDuplicateMember):
		return JSONBodyDuplicateMember
	case errors.Is(err, strictjson.ErrTrailingData):
		return JSONBodyTrailingData
	default:
		return JSONBodyMalformed
	}
}

func malformedJSONBody(declaration JSONBodyDeclaration, class JSONBodyFailureClass) *APIError {
	reason := declaration.ReasonCode
	if classReason, ok := declaration.ClassReasonCodes[class]; ok {
		reason = classReason
	}
	return &APIError{
		Status:  http.StatusBadRequest,
		Code:    declaration.ErrorCode,
		Message: malformedJSONBodyMessage,
		Details: jsonBodyDetails(declaration.Details, declaration.NullDetails, reason),
	}
}

// overBoundJSONBody is every operation's answer to a body over its bound.
func overBoundJSONBody(limit int64) *APIError {
	return &APIError{
		Status:  http.StatusRequestEntityTooLarge,
		Code:    overBoundJSONBodyCode,
		Message: overBoundJSONBodyMessage,
		Details: map[string]any{overBoundJSONBodyDetail: limit},
	}
}

func jsonBodyDetails(static map[string]string, nulls []string, reason string) map[string]any {
	details := make(map[string]any, len(static)+len(nulls)+1)
	for key, value := range static {
		details[key] = value
	}
	for _, key := range nulls {
		details[key] = nil
	}
	if reason != "" {
		details["reason_code"] = reason
	}
	return details
}

// validateJSONBody checks a declaration against its operation's declared error
// codes and its own shape: it has a byte bound, and an operation whose codes
// Core 01 REQ-01-702 governs declares the malformed-body code at 400, the
// over-bound code at 413 and the media type code at 415. An operation whose
// owner registry governs its codes had its malformed-body code checked against
// that registry when its catalog was generated; the other two codes are the
// platform's, not that registry's.
func validateJSONBody(operationID string, declared OperationMetadata, body *JSONBodyDeclaration) error {
	governed := declared.GovernedByDeclaredErrorCodes()
	if body.ErrorCode == "" || governed && !declared.DeclaresErrorCode(http.StatusBadRequest, body.ErrorCode) {
		return fmt.Errorf("generated operation %q declares malformed-body code %q it does not declare at 400", operationID, body.ErrorCode)
	}
	if body.MaxBytes <= 0 {
		return fmt.Errorf("generated operation %q declares a JSON body without a byte bound", operationID)
	}
	if governed && !declared.DeclaresErrorCode(http.StatusRequestEntityTooLarge, overBoundJSONBodyCode) {
		return fmt.Errorf("generated operation %q declares a JSON body without %s at 413", operationID, overBoundJSONBodyCode)
	}
	if governed && !declared.DeclaresErrorCode(http.StatusUnsupportedMediaType, unsupportedMediaTypeCode) {
		return fmt.Errorf("generated operation %q declares a JSON body without %s at 415", operationID, unsupportedMediaTypeCode)
	}
	for index, member := range body.NullDetails {
		_, static := body.Details[member]
		if member == "" || member == "reason_code" || static || index > 0 && body.NullDetails[index-1] >= member {
			return fmt.Errorf("generated operation %q declares invalid null detail %q", operationID, member)
		}
	}
	for class := range body.ClassReasonCodes {
		if !validJSONBodyFailureClass(class) {
			return fmt.Errorf("generated operation %q declares unknown malformed-body failure class %q", operationID, class)
		}
	}
	return nil
}

func generatedJSONBody(generated *openapioperations.RequestBody) *JSONBodyDeclaration {
	if generated == nil {
		return nil
	}
	declaration := &JSONBodyDeclaration{
		ErrorCode:       generated.ErrorCode,
		ReasonCode:      generated.ReasonCode,
		Details:         cloneStringMap(generated.Details),
		NullDetails:     append([]string(nil), generated.NullDetails...),
		StrictUnicode:   generated.StrictUnicode,
		MaxBytes:        generated.MaxBytes,
		EmptyBodyObject: generated.EmptyBodyObject,
	}
	if len(generated.ClassReasonCodes) > 0 {
		declaration.ClassReasonCodes = make(map[JSONBodyFailureClass]string, len(generated.ClassReasonCodes))
		for class, reason := range generated.ClassReasonCodes {
			declaration.ClassReasonCodes[JSONBodyFailureClass(class)] = reason
		}
	}
	return declaration
}

func cloneJSONBody(declaration *JSONBodyDeclaration) *JSONBodyDeclaration {
	if declaration == nil {
		return nil
	}
	copied := *declaration
	copied.Details = cloneStringMap(declaration.Details)
	copied.NullDetails = append([]string(nil), declaration.NullDetails...)
	if declaration.ClassReasonCodes != nil {
		copied.ClassReasonCodes = make(map[JSONBodyFailureClass]string, len(declaration.ClassReasonCodes))
		for class, reason := range declaration.ClassReasonCodes {
			copied.ClassReasonCodes[class] = reason
		}
	}
	return &copied
}

func cloneStringMap(values map[string]string) map[string]string {
	if values == nil {
		return nil
	}
	cloned := make(map[string]string, len(values))
	for key, value := range values {
		cloned[key] = value
	}
	return cloned
}
