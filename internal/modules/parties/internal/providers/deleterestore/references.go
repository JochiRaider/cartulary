package deleterestore

// directPartyReference ties a direct field to the column predicate that
// activeIncomingPartyReferenceSQL evaluates for it.
type directPartyReference struct {
	fieldKey string
	column   string
}

// directPartyReferences and collectionPartyReferences are the delete guard's
// complete membership (REQ-02-231). A direct reference is a column on the
// referencing source row; a collection reference is a references_record link
// carrying its field key. Together they must equal the Party-domain fields of
// the view-references registry, kinds included. A unit test holds that
// equality, so a new reference field fails a test instead of letting a
// referenced Party be deleted.
var directPartyReferences = []directPartyReference{
	{fieldKey: "evidence.collector_party_id", column: "e.collector_party_id"},
	{fieldKey: "evidence.source_party_id", column: "e.source_party_id"},
	{fieldKey: "task.requester_party_id", column: "t.requester_party_id"},
}

var collectionPartyReferences = []string{
	"comm_log.attendee_party_ids",
	"comm_log.audience_party_ids",
	"host.observer_party_ids",
	"host.responsible_party_ids",
	"host.subject_party_ids",
	"identity.observer_party_ids",
	"identity.responsible_party_ids",
	"identity.subject_party_ids",
}

// activeIncomingPartyReferenceSQL runs once, after the envelope lock, with
// $1 the incident, $2 the Party and $3 the collection field keys. Only
// references held by active source records block deletion.
const activeIncomingPartyReferenceSQL = `
SELECT EXISTS (
    SELECT 1
      FROM evidence e
      JOIN records r
        ON r.incident_id = e.incident_id
       AND r.record_id = e.record_id
       AND r.deleted_at IS NULL
     WHERE e.incident_id = $1
       AND (e.collector_party_id = $2 OR e.source_party_id = $2)
    UNION ALL
    SELECT 1
      FROM task_requests t
      JOIN records r
        ON r.incident_id = t.incident_id
       AND r.record_id = t.record_id
       AND r.deleted_at IS NULL
     WHERE t.incident_id = $1
       AND t.requester_party_id = $2
    UNION ALL
    SELECT 1
      FROM active_record_links_v1 rl
      JOIN records src
        ON src.incident_id = rl.incident_id
       AND src.record_id = rl.src_record_id
       AND src.deleted_at IS NULL
     WHERE rl.incident_id = $1
       AND rl.dst_record_id = $2
       AND rl.link_type = 'references_record'
       AND rl.field_key = ANY($3::text[])
)
`

func collectionPartyReferenceFieldKeys() []string {
	return append([]string(nil), collectionPartyReferences...)
}
