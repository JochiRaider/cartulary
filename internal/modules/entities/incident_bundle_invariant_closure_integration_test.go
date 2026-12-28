package entities

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	"github.com/JochiRaider/cartulary/internal/testutil/portabilitysupport"
)

func TestEntityIncidentBundleInvariantClosure_Integration(t *testing.T) {
	ctx := context.Background()
	db := pgtest.Start(t).BeginRollbackDBT(t, "entities-incident-bundle-invariants")
	actorID, incidentID := seedEntityPortableOwner(t, ctx, db)
	hostRecordID := uuid.MustParse("00000000-0000-4000-8000-000000000101")
	mismatchedRecordID := uuid.MustParse("00000000-0000-4000-8000-000000000102")
	timestamp := time.Date(2026, time.August, 22, 20, 0, 0, 123000, time.UTC)
	seedEntityPortableEnvelope(t, ctx, db, incidentID, hostRecordID, "host", actorID, timestamp)
	seedEntityPortableEnvelope(t, ctx, db, incidentID, mismatchedRecordID, "identity", actorID, timestamp)
	importContext := entityPortableTestContext(t, incidentID, actorID, "entities-portable")
	base := entityPortableTestBundle(t, entityPortableHostMap(hostRecordID, incidentID, actorID, timestamp))
	t.Run("portable envelope port preserves scope metadata and retained deletion", func(t *testing.T) {
		tx, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer rollbackEntityPortableProbe(t, tx)
		for _, fixture := range []struct {
			id   uuid.UUID
			kind string
		}{{hostRecordID, "host"}, {mismatchedRecordID, "identity"}} {
			want := entityPortableEnvelope{recordID: fixture.id, incidentID: incidentID, recordType: fixture.kind, rowVersion: 1, createdAt: timestamp, updatedAt: timestamp, createdByUserID: actorID, updatedByUserID: actorID}
			got, present, err := loadEntityPortableEnvelope(ctx, tx, incidentID, fixture.id)
			got.createdAt, got.updatedAt = got.createdAt.UTC(), got.updatedAt.UTC()
			if err != nil || !present || !reflect.DeepEqual(got, want) {
				t.Fatalf("%s envelope=%#v present=%v error=%v", fixture.kind, got, present, err)
			}
		}
		for _, probe := range []struct{ incident, record uuid.UUID }{{uuid.New(), hostRecordID}, {incidentID, uuid.New()}} {
			got, present, err := loadEntityPortableEnvelope(ctx, tx, probe.incident, probe.record)
			if err != nil || present || !reflect.DeepEqual(got, entityPortableEnvelope{}) {
				t.Fatalf("absent/foreign envelope=%#v present=%v error=%v", got, present, err)
			}
		}
		deletedAt := timestamp.Add(time.Minute)
		envelopetest.SoftDeleteRecord(t, tx, envelopetest.Tombstone{RecordID: hostRecordID, DeletedBy: actorID, At: deletedAt})
		got, present, err := loadEntityPortableEnvelope(ctx, tx, incidentID, hostRecordID)
		if err != nil || !present || got.recordID != hostRecordID || got.recordType != "host" || got.deletedAt == nil || !got.deletedAt.Equal(deletedAt) || got.rowVersion != 1 {
			t.Fatalf("retained deleted envelope=%#v present=%v error=%v", got, present, err)
		}
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		if _, _, err := loadEntityPortableEnvelope(canceled, tx, incidentID, hostRecordID); !errors.Is(err, context.Canceled) {
			t.Fatalf("lookup cancellation cause=%v", err)
		}
	})

	t.Run("valid v2 rows import export byte exactly and reconstruct claims", func(t *testing.T) {
		validContext := importContext
		validContext.OperationID = "entities-portable-valid"
		validContext.Preparation = portabilitysupport.NewPreparationStore()
		bundle := &portabilitysupport.CountingBundle{MemberReader: base}
		prepared, err := prepareEntityImport(ctx, bundle, validContext)
		if err != nil {
			t.Fatalf("prepare valid entity source: %v", err)
		}
		bundle.Freeze()
		tx, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatalf("begin valid entity source transaction: %v", err)
		}
		defer rollbackEntityPortableProbe(t, tx)
		if err := applyPreparedEntityImportTx(ctx, tx, prepared, validContext); err != nil {
			t.Fatalf("apply valid entity source: %v", err)
		}
		if err := validatePreparedEntityImportTx(ctx, tx, prepared, validContext); err != nil {
			t.Fatalf("validate valid entity source: %v", err)
		}
		// Core 01 REQ-01-641: once preparation returns, no bundle member reopens.
		if late := bundle.Late(); late != 0 {
			t.Fatalf("Entities Apply and Validate opened %d bundle members after preparation", late)
		}
		files, err := portabilitysupport.Export(NewIncidentBundleSourcePort(), ctx, sourceport.ExportContext{Query: tx, IncidentID: incidentID})
		if err != nil {
			t.Fatalf("export imported entity source: %v", err)
		}
		wantPaths := map[string]bool{
			"data/entity_mentions.ndjson":              true,
			"data/hosts.ndjson":                        true,
			"data/identities.ndjson":                   true,
			"data/entity_preserved_identifiers.ndjson": true,
			"data/entity_aliases.ndjson":               true,
		}
		if len(files) != len(wantPaths) {
			t.Fatalf("export member count = %d, want %d", len(files), len(wantPaths))
		}
		for _, file := range files {
			if !wantPaths[file.Path] {
				t.Fatalf("unexpected or duplicate export member %q", file.Path)
			}
			delete(wantPaths, file.Path)
			want, ok := base.File(file.Path)
			if !ok {
				t.Fatalf("missing fixture member %q", file.Path)
			}
			if !bytes.Equal(file.Payload, want) {
				t.Fatalf("portable member %s changed across import/export", file.Path)
			}
		}
		// Core 01 REQ-01-443: attribution a bundle import preserved is what
		// export writes for that column; the rest of the row is unchanged.
		imported := uuid.New()
		attributed, err := portabilitysupport.Export(NewIncidentBundleSourcePort(), ctx, sourceport.ExportContext{
			Query: tx, IncidentID: incidentID,
			PortableAttributions: portabilitysupport.ImportedActors{{Table: "hosts", Column: "created_by_user_id"}: imported},
		})
		if err != nil {
			t.Fatalf("export imported host attribution: %v", err)
		}
		for _, file := range attributed {
			want, _ := base.File(file.Path)
			if file.Path != "data/hosts.ndjson" {
				if !bytes.Equal(file.Payload, want) {
					t.Fatalf("host attribution changed portable member %s", file.Path)
				}
				continue
			}
			got, err := incidentportability.DecodeNDJSON(file.Payload)
			if err != nil || len(got) != 1 {
				t.Fatalf("decode attributed hosts: rows=%d err=%v", len(got), err)
			}
			expected, err := incidentportability.DecodeNDJSON(want)
			if err != nil || len(expected) != 1 {
				t.Fatalf("decode fixture hosts: rows=%d err=%v", len(expected), err)
			}
			expected[0]["created_by_user_id"] = imported.String()
			if !reflect.DeepEqual(got[0], expected[0]) {
				t.Fatalf("attributed host row = %#v; want %#v", got[0], expected[0])
			}
		}
		var claimCount int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM entity_active_identifier_claims WHERE incident_id = $1 AND record_id = $2", incidentID, hostRecordID).Scan(&claimCount); err != nil {
			t.Fatalf("count reconstructed entity claims: %v", err)
		}
		if claimCount != 1 {
			t.Fatalf("reconstructed entity claims = %d, want 1", claimCount)
		}
	})

	t.Run("text members at the bounds of their fields are admitted unchanged", func(t *testing.T) {
		host := entityPortableHostMap(hostRecordID, incidentID, actorID, timestamp)
		for member, scalars := range map[string]int{"display_name": 256, "hostname": 256, "aad_device_id": 256, "fqdn": 256,
			"location": 512, "os_platform": 512, "business_owner": 512, "criticality": 512, "containment_status": 512} {
			host[member] = strings.Repeat("é", scalars)
		}
		// A decoded row holds its version as a JSON number.
		host["row_version"] = json.Number("1")
		parsedHost, failures := preparePortableHost(host, importContext)
		if len(failures) != 0 || parsedHost.DisplayName != host["display_name"] || *parsedHost.ContainmentStatus != host["containment_status"] {
			t.Fatalf("host at its bounds changed or rejected: failures=%v", failures)
		}
		identity := entityPortableIdentityMap(uuid.New(), incidentID, actorID, timestamp)
		identity["row_version"] = json.Number("1")
		parsedIdentity, failures := preparePortableIdentity(identity, importContext)
		if len(failures) != 0 || *parsedIdentity.Email != identity["email"] || *parsedIdentity.ResetStatus != identity["reset_status"] {
			t.Fatalf("identity at its bounds changed or rejected: failures=%v", failures)
		}
	})
	t.Run("preserved deletion may equal creation", func(t *testing.T) {
		row := entityPortablePreservedMap(uuid.New(), incidentID, hostRecordID, actorID, timestamp)
		row["deleted_at"] = entityFormatTimestamp(timestamp)
		parsed, failures := preparePortablePreserved(row, importContext)
		if len(failures) != 0 || parsed.DeletedAt == nil || !parsed.DeletedAt.Equal(timestamp) || !parsed.CreatedAt.Equal(timestamp) {
			t.Fatalf("equal deletion/creation changed or rejected: failures=%v", failures)
		}
	})

	prepareFailures := []struct {
		name, invariant string
		mutate          func(portabilitysupport.MapBundle)
	}{
		{"source identity admitted", entitySourceIdentity, func(bundle portabilitysupport.MapBundle) {
			row := entityPortableHostMap(hostRecordID, incidentID, actorID, timestamp)
			row["undeclared"] = true
			bundle[hostsBundlePath] = entityMarshalPortableRows(t, row)
		}},
		{"host display name over its bound", entitySourceIdentity, func(bundle portabilitysupport.MapBundle) {
			row := entityPortableHostMap(hostRecordID, incidentID, actorID, timestamp)
			row["display_name"] = strings.Repeat("é", 257)
			bundle[hostsBundlePath] = entityMarshalPortableRows(t, row)
		}},
		{"host identifier that import would have to trim", entitySourceIdentity, func(bundle portabilitysupport.MapBundle) {
			row := entityPortableHostMap(hostRecordID, incidentID, actorID, timestamp)
			row["hostname"] = " portable.example.test"
			bundle[hostsBundlePath] = entityMarshalPortableRows(t, row)
		}},
		{"host cleared field held as empty text", entitySourceIdentity, func(bundle portabilitysupport.MapBundle) {
			row := entityPortableHostMap(hostRecordID, incidentID, actorID, timestamp)
			row["location"] = ""
			bundle[hostsBundlePath] = entityMarshalPortableRows(t, row)
		}},
		{"host field over its bound", entitySourceIdentity, func(bundle portabilitysupport.MapBundle) {
			row := entityPortableHostMap(hostRecordID, incidentID, actorID, timestamp)
			row["containment_status"] = strings.Repeat("é", 513)
			bundle[hostsBundlePath] = entityMarshalPortableRows(t, row)
		}},
		{"merged host identifier that forms no claim", entitySourceIdentity, func(bundle portabilitysupport.MapBundle) {
			row := entityPortableHostMap(hostRecordID, incidentID, actorID, timestamp)
			row["host_state"], row["merged_into_record_id"] = "merged", uuid.NewString()
			row["fqdn"] = "ws\u200d01.example.test"
			bundle[hostsBundlePath] = entityMarshalPortableRows(t, row)
		}},
		{"identity display name that import would have to trim", entitySourceIdentity, func(bundle portabilitysupport.MapBundle) {
			row := entityPortableIdentityMap(uuid.New(), incidentID, actorID, timestamp)
			row["display_name"] = "Operator "
			bundle[identitiesBundlePath] = entityMarshalPortableRows(t, row)
		}},
		{"identity email that is no email", entitySourceIdentity, func(bundle portabilitysupport.MapBundle) {
			row := entityPortableIdentityMap(uuid.New(), incidentID, actorID, timestamp)
			row["email"] = "alex.analyst"
			bundle[identitiesBundlePath] = entityMarshalPortableRows(t, row)
		}},
		{"identity text that import would have to compose", entitySourceIdentity, func(bundle portabilitysupport.MapBundle) {
			row := entityPortableIdentityMap(uuid.New(), incidentID, actorID, timestamp)
			row["privilege_level"] = "e\u0301lev\u00e9"
			bundle[identitiesBundlePath] = entityMarshalPortableRows(t, row)
		}},
		{"preserved deletion before creation", entitySourceIdentity, func(bundle portabilitysupport.MapBundle) {
			row := entityPortablePreservedMap(uuid.New(), incidentID, hostRecordID, actorID, timestamp)
			row["deleted_at"] = entityFormatTimestamp(timestamp.Add(-time.Microsecond))
			bundle[preservedIDsBundlePath] = entityMarshalPortableRows(t, row)
		}},
		{"mentions observational", entityMentionsObserved, func(bundle portabilitysupport.MapBundle) {
			row := entityPortableMentionMap(uuid.New(), hostRecordID, actorID, timestamp)
			row["origin_kind"] = "legacy"
			bundle[entityMentionsBundlePath] = entityMarshalPortableRows(t, row)
		}},
		{"resolution merge coherent", entityResolutionMerge, func(bundle portabilitysupport.MapBundle) {
			row := entityPortableHostMap(hostRecordID, incidentID, actorID, timestamp)
			row["host_state"], row["merged_into_record_id"] = "merged", hostRecordID.String()
			bundle[hostsBundlePath] = entityMarshalPortableRows(t, row)
		}},
		{"alias identifier normalized", entityNormalized, func(bundle portabilitysupport.MapBundle) {
			row := entityPortableAliasMap(uuid.New(), incidentID, hostRecordID, actorID, timestamp)
			row["raw_text"], row["normalized_text"] = " padded ", "wrong"
			bundle[entityAliasesBundlePath] = entityMarshalPortableRows(t, row)
		}},
		{"alias identifier classified", entityClassified, func(bundle portabilitysupport.MapBundle) {
			row := entityPortablePreservedMap(uuid.New(), incidentID, hostRecordID, actorID, timestamp)
			row["identifier_type"], row["raw_value"], row["normalized_value"] = "sid", "S-1-5-21", "S-1-5-21"
			bundle[preservedIDsBundlePath] = entityMarshalPortableRows(t, row)
		}},
	}
	for _, test := range prepareFailures {
		t.Run(test.name, func(t *testing.T) {
			bundle := cloneEntityPortableBundle(base)
			test.mutate(bundle)
			input := importContext
			input.Preparation = portabilitysupport.NewPreparationStore()
			_, err := prepareEntityImport(ctx, bundle, input)
			requireEntityPortableFailure(t, err, test.invariant)
			assertNoEntityPortableRows(t, ctx, db, incidentID)
		})
	}

	t.Run("alias identifier unique", func(t *testing.T) {
		bundle := cloneEntityPortableBundle(base)
		first := entityPortableAliasMap(uuid.MustParse("00000000-0000-4000-8000-000000000201"), incidentID, hostRecordID, actorID, timestamp)
		second := entityPortableAliasMap(uuid.MustParse("00000000-0000-4000-8000-000000000202"), incidentID, hostRecordID, actorID, timestamp)
		bundle[entityAliasesBundlePath] = entityMarshalPortableRows(t, first, second)
		requireEntityPortableApplyFailure(t, ctx, db, bundle, importContext, entityUnique)
	})
	t.Run("envelope type scope", func(t *testing.T) {
		bundle := entityPortableTestBundle(t, entityPortableHostMap(mismatchedRecordID, incidentID, actorID, timestamp))
		requireEntityPortableApplyFailure(t, ctx, db, bundle, importContext, entityEnvelopeTypeScope)
	})
	t.Run("alias identifier same incident", func(t *testing.T) {
		bundle := cloneEntityPortableBundle(base)
		bundle[entityAliasesBundlePath] = entityMarshalPortableRows(t, entityPortableAliasMap(uuid.New(), incidentID, uuid.New(), actorID, timestamp))
		requireEntityPortableApplyFailure(t, ctx, db, bundle, importContext, entitySameIncident)
	})
	t.Run("multiple defects use declared invariant precedence", func(t *testing.T) {
		bundle := cloneEntityPortableBundle(base)
		host := entityPortableHostMap(hostRecordID, incidentID, actorID, timestamp)
		host["undeclared"] = true
		bundle[hostsBundlePath] = entityMarshalPortableRows(t, host)
		alias := entityPortableAliasMap(uuid.New(), incidentID, hostRecordID, actorID, timestamp)
		alias["normalized_text"] = "wrong"
		bundle[entityAliasesBundlePath] = entityMarshalPortableRows(t, alias)
		input := importContext
		input.Preparation = portabilitysupport.NewPreparationStore()
		_, err := prepareEntityImport(ctx, bundle, input)
		requireEntityPortableFailure(t, err, entitySourceIdentity)
	})
	// A constraint's refusal is the bundle's defect; a conflict or a fault
	// keeps its cause, so the coordinator can retry a conflict (EXT-REQ-219).
	t.Run("apply errors outside a constraint keep their cause", func(t *testing.T) {
		var failure *sourceport.Failure
		if err := classifyEntityApplyError(fmt.Errorf("copy aliases: %w", &pgconn.PgError{Code: "23505"}), entityUnique); !errors.As(err, &failure) || failure.InvariantID() != entityUnique {
			t.Fatalf("unique violation = %v, want %s", err, entityUnique)
		}
		for name, cause := range map[string]error{
			"serialization failure": &pgconn.PgError{Code: "40001"},
			"deadlock":              &pgconn.PgError{Code: "40P01"},
			"lost connection":       errors.New("connection reset by peer"),
		} {
			if err := classifyEntityApplyError(fmt.Errorf("copy hosts: %w", cause), entityEnvelopeTypeScope); !errors.Is(err, cause) {
				t.Errorf("%s: %v lost its cause", name, err)
			}
		}
	})
}

func seedEntityPortableOwner(t testing.TB, ctx context.Context, db *pgtest.RollbackDB) (uuid.UUID, uuid.UUID) {
	t.Helper()
	actorID, incidentID := uuid.New(), uuid.New()
	if _, err := db.Exec(ctx, `
INSERT INTO users (id, email, display_name, password_hash, mfa_required, is_active, is_deployment_admin)
VALUES ($1, $2, 'Entity portable actor', 'test-only', false, true, true)
`, actorID, "entity-portable-"+actorID.String()+"@example.test"); err != nil {
		t.Fatalf("seed entity portable actor: %v", err)
	}
	if _, err := db.Exec(ctx, `
INSERT INTO incidents (id, incident_key, incident_key_canonical, title, status, created_by_user_id, updated_by_user_id)
VALUES ($1, $2, $2, 'Entity portable incident', 'active', $3, $3)
`, incidentID, "ENTITY-PORTABLE-"+incidentID.String(), actorID); err != nil {
		t.Fatalf("seed entity portable incident: %v", err)
	}
	return actorID, incidentID
}

func seedEntityPortableEnvelope(t testing.TB, ctx context.Context, db *pgtest.RollbackDB, incidentID, recordID uuid.UUID, recordType string, actorID uuid.UUID, timestamp time.Time) {
	t.Helper()
	if _, err := db.Exec(ctx, `
INSERT INTO records (
    record_id, incident_id, record_type, row_version, created_at, updated_at,
    created_by_user_id, updated_by_user_id
)
VALUES ($1, $2, $3, 1, $4, $4, $5, $5)
`, recordID, incidentID, recordType, timestamp, actorID); err != nil {
		t.Fatalf("seed entity portable envelope: %v", err)
	}
}

func entityPortableTestContext(t testing.TB, incidentID, actorID uuid.UUID, operationID string) sourceport.ImportContext {
	t.Helper()
	actors, err := sourceport.NewActorCatalog([]sourceport.ActorDescriptor{{SourceActorID: actorID.String()}})
	if err != nil {
		t.Fatalf("construct entity portable actor catalog: %v", err)
	}
	return sourceport.ImportContext{
		IncidentID: incidentID, ActorUserID: actorID, BundleVersion: 8,
		OperationID: operationID, Actors: actors,
		Preparation: portabilitysupport.NewPreparationStore(),
	}
}

func entityPortableTestBundle(t testing.TB, host map[string]any) portabilitysupport.MapBundle {
	t.Helper()
	return portabilitysupport.MapBundle{
		entityMentionsBundlePath: {},
		hostsBundlePath:          entityMarshalPortableRows(t, host),
		identitiesBundlePath:     {},
		preservedIDsBundlePath:   {},
		entityAliasesBundlePath:  {},
	}
}

func entityPortableHostMap(recordID, incidentID, actorID uuid.UUID, timestamp time.Time) map[string]any {
	return map[string]any{
		"record_id": recordID.String(), "incident_id": incidentID.String(), "display_name": "Portable Host",
		"hostname": "portable.example.test", "aad_device_id": nil, "fqdn": nil, "entity_origin": "entity_import",
		"seed_entity_mention_id": nil, "host_state": "canonical", "merged_into_record_id": nil, "row_version": 1,
		"created_at": entityFormatTimestamp(timestamp), "updated_at": entityFormatTimestamp(timestamp),
		"created_by_user_id": actorID.String(), "updated_by_user_id": actorID.String(), "location": nil,
		"os_platform": nil, "business_owner": nil, "criticality": nil, "containment_status": nil,
	}
}

// entityPortableIdentityMap is a valid Identity row with every text member
// populated at the bound of its field's contract.
func entityPortableIdentityMap(recordID, incidentID, actorID uuid.UUID, timestamp time.Time) map[string]any {
	return map[string]any{
		"record_id": recordID.String(), "incident_id": incidentID.String(), "display_name": strings.Repeat("é", 256),
		"upn": strings.Repeat("é", 256), "email": strings.Repeat("é", 313) + "@b.test", "sam_account_name": strings.Repeat("é", 256),
		"aad_object_id": strings.Repeat("é", 256), "sid": strings.Repeat("é", 256), "entity_origin": "entity_import",
		"seed_entity_mention_id": nil, "identity_state": "canonical", "merged_into_record_id": nil, "row_version": 1,
		"created_at": entityFormatTimestamp(timestamp), "updated_at": entityFormatTimestamp(timestamp),
		"created_by_user_id": actorID.String(), "updated_by_user_id": actorID.String(),
		"privilege_level": strings.Repeat("é", 512), "mfa_state": strings.Repeat("é", 512), "reset_status": strings.Repeat("é", 512),
	}
}

func entityPortableMentionMap(mentionID, sourceRecordID, actorID uuid.UUID, timestamp time.Time) map[string]any {
	return map[string]any{
		"entity_mention_id": mentionID.String(), "source_record_id": sourceRecordID.String(), "entity_type": "host",
		"source_field_key": "timeline.activity_synopsis_text", "origin_kind": "manual_entry", "origin_locator": "fixture",
		"raw_text": "Portable Host", "normalized_text": "Portable Host", "resolution_status": "unresolved",
		"row_version": 1, "ordinal": 1, "created_by_user_id": actorID.String(), "created_at": entityFormatTimestamp(timestamp),
		"resolved_record_id": nil, "resolved_by_user_id": nil, "resolved_at": nil, "resolution_method": nil,
	}
}

func entityPortableAliasMap(aliasID, incidentID, recordID, actorID uuid.UUID, timestamp time.Time) map[string]any {
	return map[string]any{
		"entity_alias_id": aliasID.String(), "incident_id": incidentID.String(), "record_id": recordID.String(),
		"entity_type": "host", "raw_text": "Portable Alias", "normalized_text": "Portable Alias",
		"classification": "suggestion_only", "created_by_user_id": actorID.String(),
		"created_at": entityFormatTimestamp(timestamp), "deleted_at": nil,
	}
}

func entityPortablePreservedMap(preservedID, incidentID, recordID, actorID uuid.UUID, timestamp time.Time) map[string]any {
	return map[string]any{
		"entity_preserved_identifier_id": preservedID.String(), "incident_id": incidentID.String(), "record_id": recordID.String(),
		"entity_type": "host", "identifier_type": "hostname", "raw_value": "Portable.Example.Test",
		"normalized_value": "portable.example.test", "classification": "exact_match_reuse",
		"created_by_user_id": actorID.String(), "created_at": entityFormatTimestamp(timestamp), "deleted_at": nil,
	}
}

func entityMarshalPortableRows(t testing.TB, rows ...map[string]any) []byte {
	t.Helper()
	var payload []byte
	for _, row := range rows {
		encoded, err := json.Marshal(row)
		if err != nil {
			t.Fatalf("marshal entity portable row: %v", err)
		}
		payload = append(payload, encoded...)
		payload = append(payload, '\n')
	}
	return payload
}

func cloneEntityPortableBundle(bundle portabilitysupport.MapBundle) portabilitysupport.MapBundle {
	result := portabilitysupport.MapBundle{}
	for path, payload := range bundle {
		result[path] = append([]byte(nil), payload...)
	}
	return result
}

func requireEntityPortableFailure(t testing.TB, err error, invariant string) {
	t.Helper()
	var failure *sourceport.Failure
	if !errors.As(err, &failure) || failure.FamilyID() != "entities" || failure.InvariantID() != invariant {
		t.Fatalf("entity portable failure = %v, want entities/%s", err, invariant)
	}
}

func requireEntityPortableApplyFailure(t testing.TB, ctx context.Context, db *pgtest.RollbackDB, bundle portabilitysupport.MapBundle, baseContext sourceport.ImportContext, invariant string) {
	t.Helper()
	importContext := baseContext
	importContext.OperationID = "entities-portable-" + invariant
	importContext.Preparation = portabilitysupport.NewPreparationStore()
	prepared, err := prepareEntityImport(ctx, bundle, importContext)
	if err != nil {
		t.Fatalf("prepare cross-row entity failure: %v", err)
	}
	tx, err := db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin cross-row entity failure: %v", err)
	}
	defer rollbackEntityPortableProbe(t, tx)
	err = applyPreparedEntityImportTx(ctx, tx, prepared, importContext)
	requireEntityPortableFailure(t, err, invariant)
	if err := tx.Rollback(ctx); err != nil {
		t.Fatalf("roll back cross-row entity failure: %v", err)
	}
	assertNoEntityPortableRows(t, ctx, db, baseContext.IncidentID)
}

func assertNoEntityPortableRows(t testing.TB, ctx context.Context, db *pgtest.RollbackDB, incidentID uuid.UUID) {
	t.Helper()
	queries := []string{
		"SELECT count(*) FROM hosts WHERE incident_id = $1",
		"SELECT count(*) FROM identities WHERE incident_id = $1",
		"SELECT count(*) FROM entity_aliases WHERE incident_id = $1",
		"SELECT count(*) FROM entity_preserved_identifiers WHERE incident_id = $1",
		"SELECT count(*) FROM entity_mentions AS mention JOIN records AS source ON source.record_id = mention.source_record_id WHERE source.incident_id = $1",
	}
	for _, query := range queries {
		var count int
		if err := db.QueryRow(ctx, query, incidentID).Scan(&count); err != nil {
			t.Fatalf("count entity portable rows: %v", err)
		}
		if count != 0 {
			t.Fatalf("failed entity import left %d source rows", count)
		}
	}
}

func rollbackEntityPortableProbe(t testing.TB, tx pgx.Tx) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		t.Errorf("roll back entity portable probe: %v", err)
	}
}
