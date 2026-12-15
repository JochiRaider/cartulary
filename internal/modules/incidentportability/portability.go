package incidentportability

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
)

type Queryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// AttributionRecorder is the final transaction's historical-attribution
// capability (Core 01 REQ-01-641 step 9). Source ports stage attribution while
// preparing and require only the capability's presence; the attribution owner
// flushes every staged stream once, after ValidateImportTx.
type AttributionRecorder interface {
	FlushImportedAttributions(ctx context.Context, source MemberReader, streams ...AttributionStream) error
}

type VerificationFailure struct {
	ReasonCode string
}

func (e *VerificationFailure) Error() string {
	return "incident portability verification failed: " + e.ReasonCode
}

type fixedImportFailure struct {
	logicalPath string
}

func (e *fixedImportFailure) Error() string {
	return "incident portability fixed import failed"
}

func FixedImportFailure(logicalPath string) error {
	return &fixedImportFailure{logicalPath: logicalPath}
}

func FixedImportFailurePath(err error) (string, bool) {
	var failure *fixedImportFailure
	if !errors.As(err, &failure) || strings.TrimSpace(failure.logicalPath) == "" {
		return "", false
	}
	return failure.logicalPath, true
}

// DecodeNDJSON decodes a whole strict NDJSON payload into its objects. Each
// owner reports a payload it refuses under its own declared invariant.
func DecodeNDJSON(payload []byte) ([]map[string]any, error) {
	return decodeStrictNDJSONObjects(payload)
}

func CanonicalRawJSON(raw []byte) ([]byte, error) {
	var value any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	return CanonicalJSONString(value)
}

func CanonicalJSONString(value any) ([]byte, error) {
	payload, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return append(payload, '\n'), nil
}

func StringFromAny(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case json.Number:
		return typed.String()
	default:
		return fmt.Sprint(typed)
	}
}
