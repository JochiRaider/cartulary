// Package imageport is Evidence's image reader contract for deck exports
// (Core 01 REQ-01-465a). Evidence implements it; application assembly supplies
// it only to Report Composition's export Job.
package imageport

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// Reader reads the whole file of one evidence record of one incident, or
// nothing. It authorizes no user and writes nothing: the caller checks the
// requester's access first (Report Composition REQ-RC-131).
type Reader interface {
	Read(ctx context.Context, incidentID, recordID uuid.UUID) (File, error)
}

// File is a complete evidence file whose bytes matched the blob's recorded
// SHA-256.
type File struct {
	Bytes     []byte
	SizeBytes int64
	SHA256    string
}

// ErrNotFound reports a record that does not exist, is deleted, or belongs to
// another incident, without saying which.
var ErrNotFound = errors.New("evidence image: record not found")

// Unavailable reports a refusal with the Core 01 §3.3.6.2
// evidence_access_unavailable reason code that preview-handle issuance would
// return, unsupported_preview for media other than image_inline, or
// blob_missing when the bytes cannot be read or do not match their digest.
type Unavailable struct {
	ReasonCode string
}

func (unavailable *Unavailable) Error() string {
	return "evidence image unavailable: " + unavailable.ReasonCode
}
