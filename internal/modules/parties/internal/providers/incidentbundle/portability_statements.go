package incidentbundle

// The statements name the Party source columns in registry order; the
// validation scan binds them by position. The row insert is the source
// package's statement (source.InsertSourceRowTx).
const (
	partyPortableExportSQL = `
SELECT jsonb_build_object(
           'record_id', record_id,
           'incident_id', incident_id,
           'display_name', display_name,
           'party_kind', party_kind,
           'organization_name', organization_name,
           'role_title', role_title,
           'primary_email', primary_email,
           'timezone_name', timezone_name,
           'external_ref', external_ref,
           'notes', notes
       )
  FROM parties
 WHERE incident_id = $1
 ORDER BY record_id`

	// The required-field and enum checks bind each enum field's registry values
	// as one text array, from $2 in registry order.
	partyPortableLifecycleSQL = `
SELECT EXISTS (
    SELECT 1
      FROM parties
     WHERE incident_id = $1
       AND (
           display_name IS NULL OR display_name = '' OR
           party_kind IS NULL OR party_kind = '' OR
           NOT (party_kind = ANY ($2::text[]))
       )
)`

	partyPortableValidationSQL = `
SELECT party.record_id, party.incident_id,
       party.display_name, party.party_kind, party.organization_name, party.role_title,
       party.primary_email, party.timezone_name, party.external_ref, party.notes,
       record.deleted_at IS NULL
  FROM parties party
  JOIN records record ON record.record_id = party.record_id
 WHERE party.incident_id = $1
 ORDER BY party.record_id`
)
