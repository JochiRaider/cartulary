package sourcevalue

import "errors"

// AdmitSnapshot admits the source member of a retained Assessment snapshot
// and returns it as the typed stored value. The member is the complete stored
// value, it belongs to the record and the incident of its envelope, and it is
// a legal assessment. Nothing is changed or normalized.
func AdmitSnapshot(record, source map[string]any) (Row, error) {
	row, ok := Parse(source)
	if !ok {
		return Row{}, errors.New("assessment snapshot source is not the complete stored value")
	}
	recordID, recordOK := CanonicalUUID(record["record_id"])
	incidentID, incidentOK := CanonicalUUID(record["incident_id"])
	if !recordOK || !incidentOK || row.RecordID != recordID || row.IncidentID != incidentID {
		return Row{}, errors.New("assessment snapshot source does not belong to its record envelope")
	}
	switch {
	case !row.SubjectLegal(incidentID):
		return Row{}, errors.New("invalid assessment snapshot subject")
	case !row.JudgmentLegal():
		return Row{}, errors.New("invalid assessment snapshot judgment")
	case !row.LifecycleLegal():
		return Row{}, errors.New("invalid assessment snapshot lifecycle")
	}
	return row, nil
}

// ValidateSnapshotSource reports whether AdmitSnapshot admits the source.
func ValidateSnapshotSource(record, source map[string]any) error {
	_, err := AdmitSnapshot(record, source)
	return err
}
