package jobtest

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/sqlshape"
)

// The functions of this file give a stored job a value that no admission or
// transition of the job manager writes. A test uses them to see its owner
// refuse such a job.

// SetPayloadMember adds or replaces one member of the handler payload.
func SetPayloadMember(t testing.TB, db any, jobID uuid.UUID, member string, value any) {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode job payload member %s: %v", member, err)
	}
	changeJob(t, db, "set job payload member", sqlshape.Command(`
UPDATE jobs
   SET handler_payload_json = handler_payload_json || jsonb_build_object($2::text, $3::jsonb)
 WHERE job_id = $1
`), jobID, member, string(encoded))
}

// RemovePayloadMember removes one member of the handler payload.
func RemovePayloadMember(t testing.TB, db any, jobID uuid.UUID, member string) {
	t.Helper()
	changeJob(t, db, "remove job payload member", sqlshape.Command(`
UPDATE jobs
   SET handler_payload_json = handler_payload_json - $2::text
 WHERE job_id = $1
   AND handler_payload_json ? $2::text
`), jobID, member)
}

// EmptyPayload removes every member of the handler payload.
func EmptyPayload(t testing.TB, db any, jobID uuid.UUID) {
	t.Helper()
	changeJob(t, db, "empty job payload", sqlshape.Command(`
UPDATE jobs SET handler_payload_json = '{}'::jsonb WHERE job_id = $1
`), jobID)
}

// SetHandlerName names another handler for the job.
func SetHandlerName(t testing.TB, db any, jobID uuid.UUID, name string) {
	t.Helper()
	changeJob(t, db, "set job handler name", sqlshape.Command(`
UPDATE jobs SET handler_name = $2 WHERE job_id = $1
`), jobID, name)
}

// SetOwnerProfile hands the job to another extension profile.
func SetOwnerProfile(t testing.TB, db any, jobID uuid.UUID, profileID string) {
	t.Helper()
	changeJob(t, db, "set job owner profile", sqlshape.Command(`
UPDATE jobs SET extension_owner_profile_id = $2 WHERE job_id = $1
`), jobID, profileID)
}

// ReplaceJobKind gives a job of one kind another kind.
func ReplaceJobKind(t testing.TB, db any, jobID uuid.UUID, from, to string) {
	t.Helper()
	changeJob(t, db, "replace job kind", sqlshape.Command(`
UPDATE jobs SET job_kind = $3 WHERE job_id = $1 AND job_kind = $2
`), jobID, from, to)
}

// SetResultResourceID names another resource in the first resource reference
// of a stored result summary.
func SetResultResourceID(t testing.TB, db any, jobID uuid.UUID, resourceID string) {
	t.Helper()
	changeJob(t, db, "set job result resource", sqlshape.Command(`
UPDATE jobs
   SET result_summary_json = jsonb_set(result_summary_json, '{resource_refs,0,id}', to_jsonb($2::text), false)
 WHERE job_id = $1
`), jobID, resourceID)
}

// SetResultSummary replaces a stored result summary.
func SetResultSummary(t testing.TB, db any, jobID uuid.UUID, summary []byte) {
	t.Helper()
	changeJob(t, db, "set job result summary", sqlshape.Command(`
UPDATE jobs SET result_summary_json = $2::jsonb WHERE job_id = $1
`), jobID, string(summary))
}
