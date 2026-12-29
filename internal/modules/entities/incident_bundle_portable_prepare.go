package entities

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
)

func prepareEntityImport(ctx context.Context, bundle incidentportability.MemberReader, importContext sourceport.ImportContext) (preparedEntityImport, error) {
	prepared := preparedEntityImport{binding: entityPortableBinding{operationID: importContext.OperationID, incidentID: importContext.IncidentID, bundleVersion: importContext.BundleVersion}}
	if bundle == nil || importContext.OperationID == "" || importContext.IncidentID == uuid.Nil || importContext.ActorUserID == uuid.Nil || importContext.BundleVersion != 8 {
		return preparedEntityImport{}, sourceport.ErrPreparedBinding
	}
	members, err := sourceport.PrepareMembers(ctx, entitySourceDescriptor(), bundle, importContext.BundleVersion)
	if err != nil {
		return preparedEntityImport{}, entityMemberFailure(ctx, bundle, err)
	}
	prepared.members = members
	var failures entityFailureAccumulator
	for _, path := range []string{hostsBundlePath, identitiesBundlePath, entityMentionsBundlePath, preservedIDsBundlePath, entityAliasesBundlePath} {
		err := incidentportability.WalkPath(ctx, members, path, func(raw map[string]any) error {
			var rowFailures []entityFailureCandidate
			switch path {
			case hostsBundlePath:
				_, rowFailures = preparePortableHost(raw, importContext)
			case identitiesBundlePath:
				_, rowFailures = preparePortableIdentity(raw, importContext)
			case entityMentionsBundlePath:
				_, rowFailures = preparePortableMention(raw, importContext)
			case preservedIDsBundlePath:
				_, rowFailures = preparePortablePreserved(raw, importContext)
			case entityAliasesBundlePath:
				_, rowFailures = preparePortableAlias(raw, importContext)
			}
			failures.candidates(rowFailures)
			return nil
		})
		if err != nil {
			return preparedEntityImport{}, entityStreamFailure(err)
		}
	}
	if err := failures.err(); err != nil {
		return preparedEntityImport{}, err
	}
	if err := prepared.stage(ctx, importContext); err != nil {
		return preparedEntityImport{}, err
	}
	// The transaction receives no bundle reader.
	prepared.members = nil
	return prepared, nil
}

// entityMemberFailure decides what a refusal of the shared member pass means.
// That pass stops at the first identity defect, and Core 01 REQ-01-666 has
// Prepare decode all five files before the precedence order applies, so an
// identity defect stands only when every file decodes. A pass that succeeds
// has decoded every row, and an admitted bundle is read no further for this.
func entityMemberFailure(ctx context.Context, bundle incidentportability.MemberReader, cause error) error {
	var declared *sourceport.Failure
	if !errors.As(cause, &declared) {
		return entityStreamFailure(cause)
	}
	for _, path := range entitySourceDescriptor().Paths {
		if err := incidentportability.WalkPath(ctx, bundle, path.LogicalPath, func(map[string]any) error { return nil }); err != nil {
			return entityStreamFailure(err)
		}
	}
	return cause
}

// entityStreamFailure names the invariant of a row that strict decoding
// refuses. Any other error of a read keeps its cause.
func entityStreamFailure(err error) error {
	var malformed *incidentportability.StrictNDJSONDecodeError
	if errors.As(err, &malformed) {
		return entitySourceFailure(entityRowShape)
	}
	return err
}

func walkEntitySource[T any](ctx context.Context, prepared preparedEntityImport, input sourceport.ImportContext, path string, parse func(map[string]any, sourceport.ImportContext) (T, []entityFailureCandidate), visit func(T) error) error {
	if !prepared.binding.matches(input) || prepared.members == nil {
		return sourceport.ErrPreparedBinding
	}
	return incidentportability.WalkPath(ctx, prepared.members, path, func(raw map[string]any) error {
		row, failures := parse(raw, input)
		if err := selectedEntityFailure(failures); err != nil {
			return err
		}
		return visit(row)
	})
}

// Preparation-time walks read the bound bundle members.
func (p preparedEntityImport) walkHosts(ctx context.Context, input sourceport.ImportContext, visit func(portableHostRow) error) error {
	return walkEntitySource(ctx, p, input, hostsBundlePath, preparePortableHost, visit)
}
func (p preparedEntityImport) walkIdentities(ctx context.Context, input sourceport.ImportContext, visit func(portableIdentityRow) error) error {
	return walkEntitySource(ctx, p, input, identitiesBundlePath, preparePortableIdentity, visit)
}
func (p preparedEntityImport) walkMentions(ctx context.Context, input sourceport.ImportContext, visit func(portableMentionRow) error) error {
	return walkEntitySource(ctx, p, input, entityMentionsBundlePath, preparePortableMention, visit)
}
func (p preparedEntityImport) walkPreserved(ctx context.Context, input sourceport.ImportContext, visit func(portablePreservedIdentifierRow) error) error {
	return walkEntitySource(ctx, p, input, preservedIDsBundlePath, preparePortablePreserved, visit)
}
func (p preparedEntityImport) walkAliases(ctx context.Context, input sourceport.ImportContext, visit func(portableAliasRow) error) error {
	return walkEntitySource(ctx, p, input, entityAliasesBundlePath, preparePortableAlias, visit)
}

// Transaction-time readers visit the staged rows only.
func (p preparedEntityImport) hosts(ctx context.Context, input sourceport.ImportContext, visit func(portableHostRow) error) error {
	return readEntityRows(ctx, p, input, p.hostRows, hostCodec{}, func(row stagedEntityHost) error { return visit(row.Row) })
}
func (p preparedEntityImport) identities(ctx context.Context, input sourceport.ImportContext, visit func(portableIdentityRow) error) error {
	return readEntityRows(ctx, p, input, p.identityRows, identityCodec{}, func(row stagedEntityIdentity) error { return visit(row.Row) })
}
func (p preparedEntityImport) mentions(ctx context.Context, input sourceport.ImportContext, visit func(portableMentionRow) error) error {
	return readEntityRows(ctx, p, input, p.mentionRows, mentionCodec{}, visit)
}
func (p preparedEntityImport) preserved(ctx context.Context, input sourceport.ImportContext, visit func(portablePreservedIdentifierRow) error) error {
	return readEntityRows(ctx, p, input, p.preservedRows, preservedCodec{}, func(row stagedEntityPreserved) error { return visit(row.Row) })
}
func (p preparedEntityImport) aliases(ctx context.Context, input sourceport.ImportContext, visit func(portableAliasRow) error) error {
	return readEntityRows(ctx, p, input, p.aliasRows, aliasCodec{}, visit)
}

// Each row parser reports the first defect of its row in the precedence order
// of Core 01 REQ-01-666, so a row with several defects answers the lowest
// precedence number. The shape pass comes first and types every member; the
// checks after it read typed values and concern their meaning only.

// portableEntityRecord holds the members a Host row and an Identity row share.
type portableEntityRecord struct {
	recordID, incidentID              uuid.UUID
	displayName, origin, state        string
	seedMentionID, mergedIntoRecordID *uuid.UUID
	rowVersion                        int64
	createdAt, updatedAt              time.Time
	createdByID, updatedByID          uuid.UUID
}

// preparePortableRecord admits the members a Host row and an Identity row
// share and stores the record type's nullable text members through texts. It
// returns the row's identity and the invariant of its defect, empty for none.
func preparePortableRecord(path entityPortablePath, recordType string, raw map[string]any, importContext sourceport.ImportContext, texts map[string]**string) (portableEntityRecord, string, string) {
	shaped, identity, defect := path.shape(raw)
	if defect != "" {
		return portableEntityRecord{}, identity, defect
	}
	record := portableEntityRecord{
		recordID: entityMember[uuid.UUID](shaped, "record_id"), incidentID: entityMember[uuid.UUID](shaped, "incident_id"),
		origin: entityMember[string](shaped, "entity_origin"), state: entityMember[string](shaped, recordType+"_state"),
		seedMentionID:      entityOptionalMember[uuid.UUID](shaped, "seed_entity_mention_id"),
		mergedIntoRecordID: entityOptionalMember[uuid.UUID](shaped, "merged_into_record_id"),
		rowVersion:         entityMember[int64](shaped, "row_version"),
		createdAt:          entityMember[time.Time](shaped, "created_at"), updatedAt: entityMember[time.Time](shaped, "updated_at"),
		createdByID: entityMember[uuid.UUID](shaped, "created_by_user_id"), updatedByID: entityMember[uuid.UUID](shaped, "updated_by_user_id"),
	}
	if !entityOriginAllowed(record.origin) {
		return record, identity, entityRowShape
	}
	// A text member is admitted only as the text its field's string contract
	// stores; import repairs nothing.
	displayName := entityOptionalMember[string](shaped, "display_name")
	if !entityFieldTextStored(recordType, "display_name", displayName, false) {
		return record, identity, entityTextStored
	}
	record.displayName = *displayName
	for member, destination := range texts {
		text := entityOptionalMember[string](shaped, member)
		if !entityFieldTextStored(recordType, member, text, true) {
			return record, identity, entityTextStored
		}
		*destination = text
	}
	switch {
	case record.incidentID != importContext.IncidentID || record.rowVersion < 1 || record.updatedAt.Before(record.createdAt):
		return record, identity, entityEnvelopeTypeScope
	case !entityStateAllowed(record.state) || (record.state == "merged") != (record.mergedIntoRecordID != nil) ||
		(record.mergedIntoRecordID != nil && *record.mergedIntoRecordID == record.recordID):
		return record, identity, entityResolutionMerge
	case !entityActorsAdmitted(importContext, record.createdByID, record.updatedByID):
		return record, identity, entityAttribution
	}
	return record, identity, ""
}

func preparePortableHost(raw map[string]any, importContext sourceport.ImportContext) (portableHostRow, []entityFailureCandidate) {
	row := portableHostRow{}
	record, identity, defect := preparePortableRecord(hostPortablePath, "host", raw, importContext, map[string]**string{
		"hostname": &row.Hostname, "aad_device_id": &row.AADDeviceID, "fqdn": &row.FQDN,
		"location": &row.Location, "os_platform": &row.OSPlatform, "business_owner": &row.BusinessOwner,
		"criticality": &row.Criticality, "containment_status": &row.ContainmentStatus,
	})
	if defect != "" {
		return portableHostRow{}, []entityFailureCandidate{entityFailure(defect, hostsBundlePath, identity, raw)}
	}
	row.RecordID, row.IncidentID, row.DisplayName, row.EntityOrigin = record.recordID, record.incidentID, record.displayName, record.origin
	row.SeedMentionID, row.State, row.MergedIntoRecordID = record.seedMentionID, record.state, record.mergedIntoRecordID
	row.RowVersion, row.CreatedAt, row.UpdatedAt = record.rowVersion, record.createdAt, record.updatedAt
	row.PortableCreatedByID, row.PortableUpdatedByID = record.createdByID, record.updatedByID
	row.RuntimeCreatedByID, row.RuntimeUpdatedByID = importContext.ActorUserID, importContext.ActorUserID
	return row, nil
}

func preparePortableIdentity(raw map[string]any, importContext sourceport.ImportContext) (portableIdentityRow, []entityFailureCandidate) {
	row := portableIdentityRow{}
	record, identity, defect := preparePortableRecord(identityPortablePath, "identity", raw, importContext, map[string]**string{
		"upn": &row.UPN, "email": &row.Email, "sam_account_name": &row.SAMAccountName,
		"aad_object_id": &row.AADObjectID, "sid": &row.SID, "privilege_level": &row.PrivilegeLevel,
		"mfa_state": &row.MFAState, "reset_status": &row.ResetStatus,
	})
	if defect != "" {
		return portableIdentityRow{}, []entityFailureCandidate{entityFailure(defect, identitiesBundlePath, identity, raw)}
	}
	row.RecordID, row.IncidentID, row.DisplayName, row.EntityOrigin = record.recordID, record.incidentID, record.displayName, record.origin
	row.SeedMentionID, row.State, row.MergedIntoRecordID = record.seedMentionID, record.state, record.mergedIntoRecordID
	row.RowVersion, row.CreatedAt, row.UpdatedAt = record.rowVersion, record.createdAt, record.updatedAt
	row.PortableCreatedByID, row.PortableUpdatedByID = record.createdByID, record.updatedByID
	row.RuntimeCreatedByID, row.RuntimeUpdatedByID = importContext.ActorUserID, importContext.ActorUserID
	return row, nil
}

func preparePortableMention(raw map[string]any, importContext sourceport.ImportContext) (portableMentionRow, []entityFailureCandidate) {
	shaped, identity, defect := mentionPortablePath.shape(raw)
	fail := func(invariant string) (portableMentionRow, []entityFailureCandidate) {
		return portableMentionRow{}, []entityFailureCandidate{entityFailure(invariant, entityMentionsBundlePath, identity, raw)}
	}
	if defect != "" {
		return fail(defect)
	}
	row := portableMentionRow{
		MentionID: entityMember[uuid.UUID](shaped, "entity_mention_id"), SourceRecordID: entityMember[uuid.UUID](shaped, "source_record_id"),
		EntityType: entityMember[string](shaped, "entity_type"), SourceFieldKey: entityMember[string](shaped, "source_field_key"),
		OriginKind: entityMember[string](shaped, "origin_kind"), OriginLocator: entityMember[string](shaped, "origin_locator"),
		RawText: entityMember[string](shaped, "raw_text"), NormalizedText: entityMember[string](shaped, "normalized_text"),
		ResolutionStatus: entityMember[string](shaped, "resolution_status"), RowVersion: entityMember[int64](shaped, "row_version"),
		PortableCreatedByID: entityMember[uuid.UUID](shaped, "created_by_user_id"), RuntimeCreatedByID: importContext.ActorUserID,
		CreatedAt:            entityMember[time.Time](shaped, "created_at"),
		ResolvedRecordID:     entityOptionalMember[uuid.UUID](shaped, "resolved_record_id"),
		PortableResolvedByID: entityOptionalMember[uuid.UUID](shaped, "resolved_by_user_id"),
		ResolvedAt:           entityOptionalMember[time.Time](shaped, "resolved_at"),
		ResolutionMethod:     entityOptionalMember[string](shaped, "resolution_method"),
	}
	ordinal := entityMember[int64](shaped, "ordinal")
	if !entityTypeAllowed(row.EntityType) || !mentionOriginAllowed(row.OriginKind) || !resolutionStatusAllowed(row.ResolutionStatus) ||
		!entityObservedText(row.SourceFieldKey) || !entityObservedText(row.OriginLocator) ||
		!entityObservedText(row.RawText) || !entityObservedText(row.NormalizedText) ||
		row.RowVersion < 1 || ordinal < 1 || ordinal > math.MaxInt32 {
		return fail(entityMentionsObserved)
	}
	row.Ordinal = int32(ordinal)
	if (row.ResolutionMethod != nil && !entityStorableText(*row.ResolutionMethod)) || !mentionResolutionTupleValid(row) {
		return fail(entityResolutionMerge)
	}
	if !entityActorsAdmitted(importContext, row.PortableCreatedByID) ||
		(row.PortableResolvedByID != nil && !entityActorsAdmitted(importContext, *row.PortableResolvedByID)) {
		return fail(entityAttribution)
	}
	row.RuntimeResolvedByID = entityRuntimeActorPointer(row.PortableResolvedByID, importContext.ActorUserID)
	return row, nil
}

func preparePortablePreserved(raw map[string]any, importContext sourceport.ImportContext) (portablePreservedIdentifierRow, []entityFailureCandidate) {
	shaped, identity, defect := preservedPortablePath.shape(raw)
	fail := func(invariant string) (portablePreservedIdentifierRow, []entityFailureCandidate) {
		return portablePreservedIdentifierRow{}, []entityFailureCandidate{entityFailure(invariant, preservedIDsBundlePath, identity, raw)}
	}
	if defect != "" {
		return fail(defect)
	}
	row := portablePreservedIdentifierRow{
		PreservedID: entityMember[uuid.UUID](shaped, "entity_preserved_identifier_id"),
		IncidentID:  entityMember[uuid.UUID](shaped, "incident_id"), RecordID: entityMember[uuid.UUID](shaped, "record_id"),
		EntityType: entityMember[string](shaped, "entity_type"), IdentifierType: entityMember[string](shaped, "identifier_type"),
		RawValue: entityMember[string](shaped, "raw_value"), NormalizedValue: entityMember[string](shaped, "normalized_value"),
		Classification:      entityMember[string](shaped, "classification"),
		PortableCreatedByID: entityMember[uuid.UUID](shaped, "created_by_user_id"), RuntimeCreatedByID: importContext.ActorUserID,
		CreatedAt: entityMember[time.Time](shaped, "created_at"), DeletedAt: entityOptionalMember[time.Time](shaped, "deleted_at"),
	}
	if row.DeletedAt != nil && row.DeletedAt.Before(row.CreatedAt) {
		return fail(entityOrdered)
	}
	// An identifier of no known type has no normalizer to be compared with;
	// its defect is one of classification.
	if entityIdentifierTypeAllowed("host", row.IdentifierType) || entityIdentifierTypeAllowed("identity", row.IdentifierType) {
		if want, normalized := fieldnorm.NormalizeIdentifier(row.IdentifierType, row.RawValue); !normalized || want != row.NormalizedValue {
			return fail(entityNormalized)
		}
	}
	if !preservedClassAllowed(row.EntityType, row.IdentifierType, row.Classification) {
		return fail(entityClassified)
	}
	if row.IncidentID != importContext.IncidentID {
		return fail(entitySameIncident)
	}
	if !entityActorsAdmitted(importContext, row.PortableCreatedByID) {
		return fail(entityAttribution)
	}
	return row, nil
}

func preparePortableAlias(raw map[string]any, importContext sourceport.ImportContext) (portableAliasRow, []entityFailureCandidate) {
	shaped, identity, defect := aliasPortablePath.shape(raw)
	fail := func(invariant string) (portableAliasRow, []entityFailureCandidate) {
		return portableAliasRow{}, []entityFailureCandidate{entityFailure(invariant, entityAliasesBundlePath, identity, raw)}
	}
	if defect != "" {
		return fail(defect)
	}
	row := portableAliasRow{
		AliasID: entityMember[uuid.UUID](shaped, "entity_alias_id"), IncidentID: entityMember[uuid.UUID](shaped, "incident_id"),
		RecordID: entityMember[uuid.UUID](shaped, "record_id"), EntityType: entityMember[string](shaped, "entity_type"),
		RawText: entityMember[string](shaped, "raw_text"), NormalizedText: entityMember[string](shaped, "normalized_text"),
		Classification:      entityMember[string](shaped, "classification"),
		PortableCreatedByID: entityMember[uuid.UUID](shaped, "created_by_user_id"), RuntimeCreatedByID: importContext.ActorUserID,
		CreatedAt: entityMember[time.Time](shaped, "created_at"), DeletedAt: entityOptionalMember[time.Time](shaped, "deleted_at"),
	}
	if row.DeletedAt != nil && row.DeletedAt.Before(row.CreatedAt) {
		return fail(entityOrdered)
	}
	if want, normalized := fieldnorm.NormalizeEntityAliasText(row.RawText); !normalized || want != row.RawText || want != row.NormalizedText {
		return fail(entityNormalized)
	}
	if !entityTypeAllowed(row.EntityType) || row.Classification != "suggestion_only" {
		return fail(entityClassified)
	}
	if row.IncidentID != importContext.IncidentID {
		return fail(entitySameIncident)
	}
	if !entityActorsAdmitted(importContext, row.PortableCreatedByID) {
		return fail(entityAttribution)
	}
	return row, nil
}

// entityStorableText reports whether text is non-empty and holds no NUL.
func entityStorableText(text string) bool {
	return text != "" && !strings.ContainsRune(text, '\x00')
}

// entityObservedText reports whether a mention's text is storable and not blank.
func entityObservedText(text string) bool {
	return entityStorableText(text) && strings.TrimSpace(text) != ""
}

func entityOriginAllowed(value string) bool {
	switch value {
	case "entity_sheet", "entity_import", "created_from_mention", "system_upsert":
		return true
	default:
		return false
	}
}

func entityStateAllowed(value string) bool {
	return value == "stub" || value == "canonical" || value == "merged"
}

func entityTypeAllowed(value string) bool { return value == "host" || value == "identity" }

func mentionOriginAllowed(value string) bool {
	switch value {
	case "manual_entry", "clipboard_paste", "csv_import", "xlsx_import", "api_import", "extraction", "system":
		return true
	default:
		return false
	}
}

func resolutionStatusAllowed(value string) bool {
	return value == "unresolved" || value == "resolved" || value == "dismissed"
}

func mentionResolutionTupleValid(row portableMentionRow) bool {
	if row.ResolutionStatus == "resolved" {
		return row.ResolvedRecordID != nil && row.PortableResolvedByID != nil && row.ResolvedAt != nil && row.ResolutionMethod != nil
	}
	return row.ResolvedRecordID == nil && row.PortableResolvedByID == nil && row.ResolvedAt == nil && row.ResolutionMethod == nil
}

// entityIdentifierTypeAllowed reports whether an entity type owns an
// identifier type.
func entityIdentifierTypeAllowed(entityType, identifierType string) bool {
	switch entityType {
	case "host":
		return identifierType == "aad_device_id" || identifierType == "fqdn" || identifierType == "hostname"
	case "identity":
		return identifierType == "aad_object_id" || identifierType == "sid" || identifierType == "upn" || identifierType == "email" || identifierType == "sam_account_name"
	default:
		return false
	}
}

func preservedClassAllowed(entityType, identifierType, classification string) bool {
	if classification != "exact_match_reuse" && classification != "suggestion_only" && classification != "provenance_only" {
		return false
	}
	return entityIdentifierTypeAllowed(entityType, identifierType)
}
