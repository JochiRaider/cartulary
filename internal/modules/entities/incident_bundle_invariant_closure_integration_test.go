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

	// The four identifiers Core 01 REQ-01-666 ranks 2, 3, 4 and 12, spelled
	// out here so that the fixtures do not follow the package's constants.
	const (
		rowShape      = "entities.row_shape_exact"
		textStored    = "entities.normalization_exact"
		ordered       = "entities.alias_identifier_ordered"
		attributed    = "entities.attribution_exact"
		identityFirst = "entities.source_identity_admitted"
	)
	outsider := uuid.NewString()
	// Each helper replaces one file of the bundle by one changed row.
	oneRow := func(path string, fixture func() map[string]any) func(func(map[string]any)) func(portabilitysupport.MapBundle) {
		return func(change func(map[string]any)) func(portabilitysupport.MapBundle) {
			return func(bundle portabilitysupport.MapBundle) {
				row := fixture()
				change(row)
				bundle[path] = entityMarshalPortableRows(t, row)
			}
		}
	}
	hostFixture := func() map[string]any { return entityPortableHostMap(hostRecordID, incidentID, actorID, timestamp) }
	identityFixture := func() map[string]any {
		return entityPortableIdentityMap(uuid.MustParse("00000000-0000-4000-8000-000000000401"), incidentID, actorID, timestamp)
	}
	mentionFixture := func() map[string]any {
		return entityPortableMentionMap(uuid.MustParse("00000000-0000-4000-8000-000000000301"), hostRecordID, actorID, timestamp)
	}
	preservedFixture := func() map[string]any {
		return entityPortablePreservedMap(uuid.MustParse("00000000-0000-4000-8000-000000000501"), incidentID, hostRecordID, actorID, timestamp)
	}
	aliasFixture := func() map[string]any {
		return entityPortableAliasMap(uuid.MustParse("00000000-0000-4000-8000-000000000601"), incidentID, hostRecordID, actorID, timestamp)
	}
	host, identity := oneRow(hostsBundlePath, hostFixture), oneRow(identitiesBundlePath, identityFixture)
	mention, preserved := oneRow(entityMentionsBundlePath, mentionFixture), oneRow(preservedIDsBundlePath, preservedFixture)
	alias := oneRow(entityAliasesBundlePath, aliasFixture)
	resolve := func(row map[string]any, resolver any) {
		row["resolution_status"], row["resolved_record_id"], row["resolved_by_user_id"] = "resolved", hostRecordID.String(), resolver
		row["resolved_at"], row["resolution_method"] = entityFormatTimestamp(timestamp), "manual_link"
	}

	prepareFailures := []struct {
		name, invariant string
		mutate          func(portabilitysupport.MapBundle)
	}{
		// Precedence 1: the stable identity of a row, and nothing else.
		{"stable identity outside its canonical form", identityFirst, host(func(row map[string]any) { row["record_id"] = "00000000-0000-4000-8000-0000000000AB" })},
		{"stable identity of another JSON type", identityFirst, alias(func(row map[string]any) { row["entity_alias_id"] = 7 })},
		{"missing stable identity", identityFirst, preserved(func(row map[string]any) { delete(row, "entity_preserved_identifier_id") })},
		{"repeated stable identity", identityFirst, func(bundle portabilitysupport.MapBundle) {
			bundle[hostsBundlePath] = entityMarshalPortableRows(t, hostFixture(), hostFixture())
		}},
		{"stable identities out of order", identityFirst, func(bundle portabilitysupport.MapBundle) {
			later, earlier := aliasFixture(), aliasFixture()
			later["entity_alias_id"], earlier["entity_alias_id"] = "00000000-0000-4000-8000-000000000602", "00000000-0000-4000-8000-000000000601"
			bundle[entityAliasesBundlePath] = entityMarshalPortableRows(t, later, earlier)
		}},
		{"stable identity defect beside an undeclared member", identityFirst, mention(func(row map[string]any) {
			row["entity_mention_id"], row["undeclared"] = "not-a-uuid", true
		})},
		// Precedence 2: the member set, the JSON type and the scalar form of
		// every member that is not a stable identity.
		{"undeclared member", rowShape, host(func(row map[string]any) { row["undeclared"] = true })},
		{"missing member", rowShape, identity(func(row map[string]any) { delete(row, "sid") })},
		{"undeclared member in place of one that may be null", rowShape, host(func(row map[string]any) {
			delete(row, "fqdn")
			row["undeclared"] = nil
		})},
		{"text member of another JSON type", rowShape, host(func(row map[string]any) { row["hostname"] = 5 })},
		{"null where the member admits none", rowShape, host(func(row map[string]any) { row["host_state"] = nil })},
		{"timestamp outside its canonical form", rowShape, host(func(row map[string]any) { row["created_at"] = "2026-08-22T20:00:00Z" })},
		{"nullable timestamp outside its canonical form", rowShape, alias(func(row map[string]any) { row["deleted_at"] = "2026-08-22" })},
		{"integer outside its canonical form", rowShape, mention(func(row map[string]any) { row["ordinal"] = "1" })},
		{"reference that is no canonical UUID", rowShape, alias(func(row map[string]any) { row["record_id"] = "not-a-uuid" })},
		{"actor that is no canonical UUID", rowShape, preserved(func(row map[string]any) { row["created_by_user_id"] = "not-a-uuid" })},
		{"resolver that is no canonical UUID", rowShape, mention(func(row map[string]any) { resolve(row, "not-a-uuid") })},
		{"origin outside its vocabulary", rowShape, identity(func(row map[string]any) { row["entity_origin"] = "legacy" })},
		{"row that is no JSON object", rowShape, func(bundle portabilitysupport.MapBundle) { bundle[entityAliasesBundlePath] = []byte("[]\n") }},
		{"row that repeats a member", rowShape, func(bundle portabilitysupport.MapBundle) {
			bundle[entityMentionsBundlePath] = []byte(`{"entity_mention_id":"a","entity_mention_id":"b"}` + "\n")
		}},
		{"blank row", rowShape, func(bundle portabilitysupport.MapBundle) { bundle[preservedIDsBundlePath] = []byte("\n") }},
		// Core 01 REQ-01-666: Prepare decodes all five files before the order
		// applies, so a refused row outranks an identity defect of an earlier file.
		{"undecodable row beside a repeated stable identity", rowShape, func(bundle portabilitysupport.MapBundle) {
			bundle[hostsBundlePath] = entityMarshalPortableRows(t, hostFixture(), hostFixture())
			bundle[entityAliasesBundlePath] = []byte("{\n")
		}},
		// Precedence 3: the text members of Host and Identity rows.
		{"host display name over its bound", textStored, host(func(row map[string]any) { row["display_name"] = strings.Repeat("é", 257) })},
		{"host display name that is null", textStored, host(func(row map[string]any) { row["display_name"] = nil })},
		{"host identifier that import would have to trim", textStored, host(func(row map[string]any) { row["hostname"] = " portable.example.test" })},
		{"host cleared field held as empty text", textStored, host(func(row map[string]any) { row["location"] = "" })},
		{"host field over its bound", textStored, host(func(row map[string]any) { row["containment_status"] = strings.Repeat("é", 513) })},
		{"merged host identifier that forms no claim", textStored, host(func(row map[string]any) {
			row["host_state"], row["merged_into_record_id"] = "merged", uuid.NewString()
			row["fqdn"] = "ws\u200d01.example.test"
		})},
		{"identity display name that import would have to trim", textStored, identity(func(row map[string]any) { row["display_name"] = "Operator " })},
		{"identity email that is no email", textStored, identity(func(row map[string]any) { row["email"] = "alex.analyst" })},
		{"identity text that import would have to compose", textStored, identity(func(row map[string]any) { row["privilege_level"] = "e\u0301lev\u00e9" })},
		// Precedence 4: deletion before creation.
		{"preserved deletion before creation", ordered, preserved(func(row map[string]any) {
			row["deleted_at"] = entityFormatTimestamp(timestamp.Add(-time.Microsecond))
		})},
		{"alias deletion before creation", ordered, alias(func(row map[string]any) {
			row["deleted_at"] = entityFormatTimestamp(timestamp.Add(-time.Microsecond))
		})},
		{"mentions observational", entityMentionsObserved, mention(func(row map[string]any) { row["origin_kind"] = "legacy" })},
		{"mention text that is blank", entityMentionsObserved, mention(func(row map[string]any) { row["raw_text"] = " " })},
		{"mention ordinal below one", entityMentionsObserved, mention(func(row map[string]any) { row["ordinal"] = 0 })},
		{"host of another incident", entityEnvelopeTypeScope, host(func(row map[string]any) { row["incident_id"] = uuid.NewString() })},
		{"identity version below one", entityEnvelopeTypeScope, identity(func(row map[string]any) { row["row_version"] = 0 })},
		{"resolution merge coherent", entityResolutionMerge, host(func(row map[string]any) {
			row["host_state"], row["merged_into_record_id"] = "merged", hostRecordID.String()
		})},
		{"host state outside its vocabulary", entityResolutionMerge, host(func(row map[string]any) { row["host_state"] = "" })},
		{"resolved mention without its resolver", entityResolutionMerge, mention(func(row map[string]any) { resolve(row, nil) })},
		{"alias identifier normalized", entityNormalized, alias(func(row map[string]any) { row["raw_text"], row["normalized_text"] = " padded ", "wrong" })},
		{"preserved identifier value that is empty", entityNormalized, preserved(func(row map[string]any) { row["raw_value"] = "" })},
		{"alias identifier classified", entityClassified, preserved(func(row map[string]any) {
			row["identifier_type"], row["raw_value"], row["normalized_value"] = "sid", "S-1-5-21", "S-1-5-21"
		})},
		{"preserved identifier of no known type", entityClassified, preserved(func(row map[string]any) { row["identifier_type"] = "serial" })},
		{"alias of another incident", entitySameIncident, alias(func(row map[string]any) { row["incident_id"] = uuid.NewString() })},
		// Precedence 12: every non-null actor member names an actor of the roster.
		{"host creator outside the roster", attributed, host(func(row map[string]any) { row["created_by_user_id"] = outsider })},
		{"host updater outside the roster", attributed, host(func(row map[string]any) { row["updated_by_user_id"] = outsider })},
		{"identity creator outside the roster", attributed, identity(func(row map[string]any) { row["created_by_user_id"] = outsider })},
		{"identity updater outside the roster", attributed, identity(func(row map[string]any) { row["updated_by_user_id"] = outsider })},
		{"mention creator outside the roster", attributed, mention(func(row map[string]any) { row["created_by_user_id"] = outsider })},
		{"mention resolver outside the roster", attributed, mention(func(row map[string]any) { resolve(row, outsider) })},
		{"preserved identifier creator outside the roster", attributed, preserved(func(row map[string]any) { row["created_by_user_id"] = outsider })},
		{"alias creator outside the roster", attributed, alias(func(row map[string]any) { row["created_by_user_id"] = outsider })},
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
	t.Run("a resolved mention whose resolver is in the roster is admitted", func(t *testing.T) {
		row := mentionFixture()
		resolve(row, actorID.String())
		row["row_version"], row["ordinal"] = json.Number("1"), json.Number("1")
		parsed, failures := preparePortableMention(row, importContext)
		if len(failures) != 0 || parsed.PortableResolvedByID == nil || *parsed.PortableResolvedByID != actorID || *parsed.RuntimeResolvedByID != actorID {
			t.Fatalf("resolved mention changed or rejected: failures=%v", failures)
		}
	})

	t.Run("alias identifier unique", func(t *testing.T) {
		bundle := cloneEntityPortableBundle(base)
		first := entityPortableAliasMap(uuid.MustParse("00000000-0000-4000-8000-000000000201"), incidentID, hostRecordID, actorID, timestamp)
		second := entityPortableAliasMap(uuid.MustParse("00000000-0000-4000-8000-000000000202"), incidentID, hostRecordID, actorID, timestamp)
		bundle[entityAliasesBundlePath] = entityMarshalPortableRows(t, first, second)
		requireEntityPortableApplyFailure(t, ctx, db, bundle, importContext, entityUnique)
		// Two spellings with one full case fold are one alias.
		first["raw_text"], first["normalized_text"] = "Straße", "Straße"
		second["raw_text"], second["normalized_text"] = "STRASSE", "STRASSE"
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
	// Core 01 REQ-01-666: a seed mention reference names a mention row of the bundle.
	t.Run("seed mention outside the bundle", func(t *testing.T) {
		bundle := cloneEntityPortableBundle(base)
		host(func(row map[string]any) { row["seed_entity_mention_id"] = uuid.NewString() })(bundle)
		requireEntityPortableApplyFailure(t, ctx, db, bundle, importContext, entityResolutionMerge)
	})
	// The cross-row check refuses such a seed before a row is written, so only
	// a direct call meets the refusal of the reference itself.
	t.Run("seed link refused by its reference", func(t *testing.T) {
		applyContext := importContext
		applyContext.OperationID = "entities-portable-seed-reference"
		applyContext.Preparation = portabilitysupport.NewPreparationStore()
		prepared, err := prepareEntityImport(ctx, base, applyContext)
		if err != nil {
			t.Fatalf("prepare entity source: %v", err)
		}
		tx, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatalf("begin entity source transaction: %v", err)
		}
		defer rollbackEntityPortableProbe(t, tx)
		if err := applyPreparedEntityImportTx(ctx, tx, prepared, applyContext); err != nil {
			t.Fatalf("apply entity source: %v", err)
		}
		err = linkEntitySeeds(ctx, tx, "host", []uuid.UUID{hostRecordID}, []uuid.UUID{uuid.New()})
		requireEntityPortableFailure(t, err, "entities.resolution_merge_coherent")
	})

	// Core 01 REQ-01-666: a statement that writes another number of source rows
	// than it was given fails the identity invariant, and the import leaves no
	// row of any path. No admitted bundle causes it, so a trigger that drops
	// the rows of one table stands in for the fault.
	for _, table := range []string{"hosts", "identities", "entity_mentions", "entity_preserved_identifiers", "entity_aliases"} {
		t.Run("rows of "+table+" that the copy did not write", func(t *testing.T) {
			input := importContext
			input.OperationID = "entities-portable-count-" + table
			input.Preparation = portabilitysupport.NewPreparationStore()
			bundle := cloneEntityPortableBundle(base)
			bundle[identitiesBundlePath] = entityMarshalPortableRows(t, entityPortableIdentityMap(mismatchedRecordID, incidentID, actorID, timestamp))
			bundle[entityMentionsBundlePath] = entityMarshalPortableRows(t, mentionFixture())
			bundle[preservedIDsBundlePath] = entityMarshalPortableRows(t, preservedFixture())
			bundle[entityAliasesBundlePath] = entityMarshalPortableRows(t, aliasFixture())
			prepared, err := prepareEntityImport(ctx, bundle, input)
			if err != nil {
				t.Fatalf("prepare entity source: %v", err)
			}
			tx, err := db.BeginTx(ctx, pgx.TxOptions{})
			if err != nil {
				t.Fatalf("begin entity source transaction: %v", err)
			}
			defer rollbackEntityPortableProbe(t, tx)
			for _, statement := range []string{
				`CREATE FUNCTION public.entities_test_drop_row() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NULL; END'`,
				`CREATE TRIGGER entities_test_drop_row BEFORE INSERT ON ` + pgx.Identifier{"public", table}.Sanitize() + ` FOR EACH ROW EXECUTE FUNCTION public.entities_test_drop_row()`,
			} {
				if _, err := tx.Exec(ctx, statement); err != nil {
					t.Fatalf("plant the dropped rows: %v", err)
				}
			}
			requireEntityPortableFailure(t, applyPreparedEntityImportTx(ctx, tx, prepared, input), "entities.source_identity_admitted")
			if err := tx.Rollback(ctx); err != nil {
				t.Fatalf("roll back the failed import: %v", err)
			}
			assertNoEntityPortableRows(t, ctx, db, incidentID)
		})
	}
	t.Run("a seed link that names no written row", func(t *testing.T) {
		tx, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatalf("begin entity source transaction: %v", err)
		}
		defer rollbackEntityPortableProbe(t, tx)
		for _, kind := range []string{"host", "identity"} {
			requireEntityPortableFailure(t, linkEntitySeeds(ctx, tx, kind, []uuid.UUID{uuid.New()}, []uuid.UUID{uuid.New()}), "entities.source_identity_admitted")
		}
	})

	// Core 01 REQ-01-666: multiple defects select the lowest precedence number.
	// Each rung plants one defect of its precedence on a row of its own; the
	// bundle that holds rungs k and above answers the invariant of rung k.
	// Precedence 10 needs the database and is the subtest above.
	ladderID := func(n int) uuid.UUID { return uuid.MustParse(fmt.Sprintf("00000000-0000-4000-8000-%012d", n)) }
	ladderOrder := []struct {
		precedence int
		invariant  string
	}{
		{1, "entities.source_identity_admitted"}, {2, "entities.row_shape_exact"}, {3, "entities.normalization_exact"},
		{4, "entities.alias_identifier_ordered"}, {5, "entities.mentions_observational"}, {6, "entities.envelope_type_scope"},
		{7, "entities.resolution_merge_coherent"}, {8, "entities.alias_identifier_normalized"},
		{9, "entities.alias_identifier_classified"}, {11, "entities.alias_identifier_same_incident"},
		{12, "entities.attribution_exact"},
	}
	ladderBundle := func(from int) portabilitysupport.MapBundle {
		rows := map[string][]map[string]any{}
		add := func(precedence int, path string, row map[string]any, change func(map[string]any)) {
			if precedence >= from {
				change(row)
				rows[path] = append(rows[path], row)
			}
		}
		// Rows of one file are listed in ascending identity order.
		add(5, entityMentionsBundlePath, entityPortableMentionMap(ladderID(302), hostRecordID, actorID, timestamp), func(row map[string]any) { row["origin_kind"] = "legacy" })
		add(1, entityMentionsBundlePath, entityPortableMentionMap(ladderID(303), hostRecordID, actorID, timestamp), func(row map[string]any) { row["entity_mention_id"] = "00000000-0000-4000-8000-0000000003AA" })
		hostRow := hostFixture()
		if from <= 6 {
			hostRow["row_version"] = 0
		}
		rows[hostsBundlePath] = []map[string]any{hostRow}
		add(3, identitiesBundlePath, entityPortableIdentityMap(ladderID(401), incidentID, actorID, timestamp), func(row map[string]any) { row["display_name"] = "Operator " })
		add(7, identitiesBundlePath, entityPortableIdentityMap(ladderID(402), incidentID, actorID, timestamp), func(row map[string]any) {
			row["identity_state"], row["merged_into_record_id"] = "merged", ladderID(402).String()
		})
		add(4, preservedIDsBundlePath, entityPortablePreservedMap(ladderID(501), incidentID, hostRecordID, actorID, timestamp), func(row map[string]any) {
			row["deleted_at"] = entityFormatTimestamp(timestamp.Add(-time.Second))
		})
		add(9, preservedIDsBundlePath, entityPortablePreservedMap(ladderID(502), incidentID, hostRecordID, actorID, timestamp), func(row map[string]any) {
			row["identifier_type"], row["raw_value"], row["normalized_value"] = "sid", "S-1-5-21", "S-1-5-21"
		})
		add(12, preservedIDsBundlePath, entityPortablePreservedMap(ladderID(503), incidentID, hostRecordID, actorID, timestamp), func(row map[string]any) { row["created_by_user_id"] = outsider })
		add(2, entityAliasesBundlePath, entityPortableAliasMap(ladderID(601), incidentID, hostRecordID, actorID, timestamp), func(row map[string]any) { row["undeclared"] = true })
		add(8, entityAliasesBundlePath, entityPortableAliasMap(ladderID(602), incidentID, hostRecordID, actorID, timestamp), func(row map[string]any) { row["normalized_text"] = "wrong" })
		add(11, entityAliasesBundlePath, entityPortableAliasMap(ladderID(603), incidentID, hostRecordID, actorID, timestamp), func(row map[string]any) { row["incident_id"] = uuid.NewString() })
		bundle := portabilitysupport.MapBundle{}
		for _, path := range []string{entityMentionsBundlePath, hostsBundlePath, identitiesBundlePath, preservedIDsBundlePath, entityAliasesBundlePath} {
			bundle[path] = entityMarshalPortableRows(t, rows[path]...)
		}
		return bundle
	}
	for _, rung := range ladderOrder {
		t.Run(fmt.Sprintf("defects of precedence %d and above answer precedence %d", rung.precedence, rung.precedence), func(t *testing.T) {
			input := importContext
			input.Preparation = portabilitysupport.NewPreparationStore()
			_, err := prepareEntityImport(ctx, ladderBundle(rung.precedence), input)
			requireEntityPortableFailure(t, err, rung.invariant)
		})
	}
	// The same order holds among the defects of one row. A row's rungs are
	// planted from the highest precedence number down, so that a lower one
	// keeps the last word on a member two rungs share.
	type rowRung struct {
		invariant string
		change    func(map[string]any)
	}
	rowLadders := []struct {
		name   string
		path   string
		row    func() map[string]any
		ladder []rowRung
	}{
		{"host", hostsBundlePath, hostFixture, []rowRung{
			{"entities.source_identity_admitted", func(row map[string]any) { row["record_id"] = "not-a-uuid" }},
			{"entities.row_shape_exact", func(row map[string]any) { row["updated_at"] = "yesterday" }},
			{"entities.normalization_exact", func(row map[string]any) { row["os_platform"] = "Windows " }},
			{"entities.envelope_type_scope", func(row map[string]any) { row["incident_id"] = uuid.NewString() }},
			{"entities.resolution_merge_coherent", func(row map[string]any) { row["merged_into_record_id"] = uuid.NewString() }},
			{"entities.attribution_exact", func(row map[string]any) { row["updated_by_user_id"] = outsider }},
		}},
		{"identity", identitiesBundlePath, identityFixture, []rowRung{
			{"entities.row_shape_exact", func(row map[string]any) { row["row_version"] = 1.5 }},
			{"entities.normalization_exact", func(row map[string]any) { row["mfa_state"] = "" }},
			{"entities.envelope_type_scope", func(row map[string]any) {
				row["updated_at"] = entityFormatTimestamp(timestamp.Add(-time.Second))
			}},
			{"entities.resolution_merge_coherent", func(row map[string]any) { row["identity_state"] = "merged" }},
			{"entities.attribution_exact", func(row map[string]any) { row["created_by_user_id"] = outsider }},
		}},
		{"mention", entityMentionsBundlePath, mentionFixture, []rowRung{
			{"entities.row_shape_exact", func(row map[string]any) { row["source_record_id"] = nil }},
			{"entities.mentions_observational", func(row map[string]any) { row["row_version"] = 0 }},
			{"entities.resolution_merge_coherent", func(row map[string]any) { row["resolved_at"] = entityFormatTimestamp(timestamp) }},
			{"entities.attribution_exact", func(row map[string]any) { row["created_by_user_id"] = outsider }},
		}},
		{"preserved identifier", preservedIDsBundlePath, preservedFixture, []rowRung{
			{"entities.row_shape_exact", func(row map[string]any) { row["classification"] = false }},
			{"entities.alias_identifier_ordered", func(row map[string]any) {
				row["deleted_at"] = entityFormatTimestamp(timestamp.Add(-time.Second))
			}},
			{"entities.alias_identifier_normalized", func(row map[string]any) { row["normalized_value"] = "wrong" }},
			{"entities.alias_identifier_classified", func(row map[string]any) {
				row["identifier_type"], row["raw_value"], row["normalized_value"] = "sid", "S-1-5-21", "S-1-5-21"
			}},
			{"entities.alias_identifier_same_incident", func(row map[string]any) { row["incident_id"] = uuid.NewString() }},
			{"entities.attribution_exact", func(row map[string]any) { row["created_by_user_id"] = outsider }},
		}},
		{"alias", entityAliasesBundlePath, aliasFixture, []rowRung{
			{"entities.row_shape_exact", func(row map[string]any) { row["created_at"] = 20260822 }},
			{"entities.alias_identifier_ordered", func(row map[string]any) {
				row["deleted_at"] = entityFormatTimestamp(timestamp.Add(-time.Second))
			}},
			{"entities.alias_identifier_normalized", func(row map[string]any) { row["normalized_text"] = "wrong" }},
			{"entities.alias_identifier_classified", func(row map[string]any) { row["classification"] = "exact_match_reuse" }},
			{"entities.alias_identifier_same_incident", func(row map[string]any) { row["incident_id"] = uuid.NewString() }},
			{"entities.attribution_exact", func(row map[string]any) { row["created_by_user_id"] = outsider }},
		}},
	}
	for _, fixture := range rowLadders {
		for from, rung := range fixture.ladder {
			t.Run(fmt.Sprintf("one %s row: defect %d of %d answers %s", fixture.name, from+1, len(fixture.ladder), rung.invariant), func(t *testing.T) {
				row := fixture.row()
				for index := len(fixture.ladder) - 1; index >= from; index-- {
					fixture.ladder[index].change(row)
				}
				bundle := cloneEntityPortableBundle(base)
				bundle[fixture.path] = entityMarshalPortableRows(t, row)
				input := importContext
				input.Preparation = portabilitysupport.NewPreparationStore()
				_, err := prepareEntityImport(ctx, bundle, input)
				requireEntityPortableFailure(t, err, rung.invariant)
			})
		}
	}
	// What is no defect of a row names no invariant: a prepared value used
	// under another operation, and a file the bundle does not hold.
	t.Run("a binding mismatch and a missing file name no invariant", func(t *testing.T) {
		input := importContext
		input.OperationID = "entities-portable-binding"
		input.Preparation = portabilitysupport.NewPreparationStore()
		prepared, err := prepareEntityImport(ctx, base, input)
		if err != nil {
			t.Fatalf("prepare valid entity source: %v", err)
		}
		other := input
		other.OperationID = "entities-portable-other"
		tx, err := db.BeginTx(ctx, pgx.TxOptions{})
		if err != nil {
			t.Fatal(err)
		}
		defer rollbackEntityPortableProbe(t, tx)
		if err := applyPreparedEntityImportTx(ctx, tx, prepared, other); !errors.Is(err, sourceport.ErrPreparedBinding) {
			t.Errorf("apply under another operation = %v, want the binding error", err)
		}
		if err := validatePreparedEntityImportTx(ctx, tx, prepared, other); !errors.Is(err, sourceport.ErrPreparedBinding) {
			t.Errorf("validate under another operation = %v, want the binding error", err)
		}
		if _, err := prepareEntityImport(ctx, nil, input); !errors.Is(err, sourceport.ErrPreparedBinding) {
			t.Errorf("prepare without a bundle = %v, want the binding error", err)
		}
		incomplete := cloneEntityPortableBundle(base)
		delete(incomplete, entityAliasesBundlePath)
		var verification *incidentportability.VerificationFailure
		if _, err := prepareEntityImport(ctx, incomplete, input); !errors.As(err, &verification) || verification.ReasonCode != "missing_required_file" {
			t.Errorf("prepare without the alias file = %v, want missing_required_file", err)
		}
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
			"staged stream":         incidentportability.ErrPreparedStream,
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
	envelopetest.InsertEnvelope(t, db, envelopetest.Envelope{
		RecordID: recordID, IncidentID: incidentID, RecordType: recordType, CreatedBy: actorID,
		CreatedAt: timestamp,
	})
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
