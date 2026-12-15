package sourcestate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/JochiRaider/cartulary/internal/testutil/portabilitysupport"
	"maps"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
)

type decodedFiles struct{ links, tagCatalog, recordTags []map[string]any }

var (
	testIncidentID = uuid.MustParse("41000000-0000-0000-0000-000000000001")
	testActorID    = uuid.MustParse("41000000-0000-0000-0000-000000000002")
	testSourceID   = uuid.MustParse("41000000-0000-0000-0000-000000000003")
	testTargetID   = uuid.MustParse("41000000-0000-0000-0000-000000000004")
)

func TestPrepareImportEnforcesStrictNDJSONAndExactMembers(t *testing.T) {
	t.Run("tag format characters and exact normalization", func(t *testing.T) {
		stateManifest, err := loadManifest()
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			name, label, folded string
			valid               bool
		}{
			{"canonical format character", "Café\u200d  TAG", "café\u200d  tag", true},
			{"wrong normalized form", "Café\u200d  TAG", "café  tag", false},
			{"boundary control", "Tag\u0085", "tag", false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				files := validDecodedFiles()
				for _, rows := range [][]map[string]any{files.tagCatalog, files.recordTags} {
					rows[0]["tag_name"], rows[0]["normalized_tag_name"] = tc.label, tc.folded
				}
				importContext := testImportContext(tc.name)
				prepared, err := prepareImport(t.Context(), stateManifest.descriptor(), stateManifest, bundleFromDecoded(t, files), importContext)
				if !tc.valid {
					if failureInvariant(err) != "links_tags.tag_normalized" {
						t.Fatalf("tag rejection=%v; want tag_normalized", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				for _, kind := range []pathKind{pathTagCatalog, pathRecordTags} {
					count := 0
					if err := prepared.walk(t.Context(), importContext, kind, func(row map[string]any) error {
						count++
						if row["tag_name"] != "Café\u200d  TAG" || row["normalized_tag_name"] != "café\u200d  tag" {
							t.Errorf("prepared tag changed: %#v", row)
						}
						return nil
					}); err != nil || count != 1 {
						t.Fatalf("prepared tag rows=%d error=%v", count, err)
					}
				}
			})
		}
	})
	t.Run("attribution reads each declared actor column and no other", func(t *testing.T) {
		stateManifest, err := loadManifest()
		if err != nil {
			t.Fatal(err)
		}
		prepare := func(t *testing.T, files decodedFiles) preparedImport {
			t.Helper()
			prepared, err := prepareImport(t.Context(), stateManifest.descriptor(), stateManifest, bundleFromDecoded(t, files), testImportContext(t.Name()))
			if err != nil {
				t.Fatal(err)
			}
			return prepared
		}
		files := validDecodedFiles()
		files.links[0]["deleted_at"], files.links[0]["deleted_by_user_id"] = testTimestamp(), testActorID.String()
		prepared := prepare(t, files)
		if prepared.unadmittedActor || !maps.Equal(prepared.attribution.Tables, map[string]int64{"record_links": 3, "record_tags": 1}) {
			t.Fatalf("attribution tables = %v, unadmitted %v; want every declared column of every row", prepared.attribution.Tables, prepared.unadmittedActor)
		}
		for _, actor := range []struct{ path, column string }{
			{"record_links", "owner_user_id"}, {"record_links", "created_by_user_id"}, {"record_links", "deleted_by_user_id"},
			{"record_tags", "created_by_user_id"}, {"record_tags", "deleted_by_user_id"},
		} {
			t.Run(actor.path+"."+actor.column, func(t *testing.T) {
				files := validDecodedFiles()
				row := files.links[0]
				if actor.path == "record_tags" {
					row = files.recordTags[0]
				}
				row["deleted_at"], row["deleted_by_user_id"] = testTimestamp(), testActorID.String()
				row[actor.column] = uuid.NewString()
				if !prepare(t, files).unadmittedActor {
					t.Fatal("an actor the roster lacks was admitted")
				}
			})
		}
	})
	port, err := NewSourcePort()
	if err != nil {
		t.Fatalf("construct source port: %v", err)
	}
	valid := validDecodedFiles()
	validBundle := bundleFromDecoded(t, valid)
	if _, err := port.PrepareImport(context.Background(), validBundle, testImportContext("valid")); err != nil {
		t.Fatalf("prepare valid import: %v", err)
	}

	tests := []struct {
		name   string
		bundle portabilitysupport.MapBundle
		check  func(error) bool
	}{
		{
			name: "blank line",
			bundle: func() portabilitysupport.MapBundle {
				bundle := bundleFromDecoded(t, validDecodedFiles())
				bundle["data/record_links.ndjson"] = append([]byte{'\n'}, bundle["data/record_links.ndjson"]...)
				return bundle
			}(),
			check: func(err error) bool {
				return failureInvariant(err) == "links_tags.source_identity_admitted"
			},
		},
		{
			name: "multiple values",
			bundle: portabilitysupport.MapBundle{
				"data/record_links.ndjson": []byte("{} {}\n"),
				"data/tags.ndjson":         {},
				"data/record_tags.ndjson":  {},
			},
			check: func(err error) bool {
				return failureInvariant(err) == "links_tags.source_identity_admitted"
			},
		},
		{
			name: "unknown member",
			bundle: func() portabilitysupport.MapBundle {
				files := validDecodedFiles()
				files.links[0]["future"] = true
				return bundleFromDecoded(t, files)
			}(),
			check: func(err error) bool {
				return failureInvariant(err) == "links_tags.source_identity_admitted"
			},
		},
		{
			name: "missing required file",
			bundle: func() portabilitysupport.MapBundle {
				bundle := bundleFromDecoded(t, validDecodedFiles())
				delete(bundle, "data/tags.ndjson")
				return bundle
			}(),
			check: func(err error) bool {
				var failure *incidentportability.VerificationFailure
				return errors.As(err, &failure)
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := port.PrepareImport(context.Background(), test.bundle, testImportContext(test.name))
			if err == nil || !test.check(err) {
				t.Fatalf("PrepareImport error = %T %[1]v", err)
			}
		})
	}
}

func TestValidationPriorityIsFixedAcrossMultipleDefects(t *testing.T) {
	foreignIncident := uuid.MustParse("41000000-0000-0000-0000-000000000099")
	tests := []struct {
		name       string
		mutate     func(*decodedFiles)
		incidentID uuid.UUID
		want       string
	}{
		{
			name: "source identity precedes every later defect", want: "links_tags.source_identity_admitted", incidentID: foreignIncident,
			mutate: func(files *decodedFiles) {
				files.links[0]["unknown"] = true
				files.links[0]["link_type"] = "unknown"
				files.links[0]["deleted_at"] = testTimestamp()
				files.tagCatalog = nil
			},
		},
		{
			name: "link tuple precedes deletion and tags", want: "links_tags.link_tuple_legal", incidentID: testIncidentID,
			mutate: func(files *decodedFiles) {
				files.links[0]["link_type"] = "unknown"
				files.links[0]["deleted_at"] = testTimestamp()
				files.recordTags[0]["tag_name"] = " bad "
			},
		},
		{
			name: "deletion precedes tag normalization", want: "links_tags.deletion_tuple_legal", incidentID: testIncidentID,
			mutate: func(files *decodedFiles) {
				files.links[0]["deleted_at"] = testTimestamp()
				files.recordTags[0]["tag_name"] = " bad "
			},
		},
		{
			name: "tag normalization precedes catalog", want: "links_tags.tag_normalized", incidentID: testIncidentID,
			mutate: func(files *decodedFiles) {
				files.recordTags[0]["tag_name"] = " bad "
				files.tagCatalog = nil
			},
		},
	}
	stateManifest, err := loadManifest()
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			files := validDecodedFiles()
			test.mutate(&files)
			importContext := testImportContext(test.name)
			importContext.IncidentID = test.incidentID
			_, err := prepareImport(context.Background(), stateManifest.descriptor(), stateManifest, bundleFromDecoded(t, files), importContext)
			got := failureInvariant(err)
			if got != test.want {
				t.Fatalf("selected invariant = %q, want %q", got, test.want)
			}
		})
	}
	// Writing staged rows reports a row the bundle shaped wrongly, or one a
	// constraint refuses, as the tuple invariant; any other error keeps its
	// cause for the coordinator (EXT-REQ-219).
	t.Run("apply reports only the bundle's defects", func(t *testing.T) {
		descriptor := stateManifest.descriptor()
		var links pathSpec
		for _, path := range stateManifest.pathSpecs() {
			if path.kind == pathRecordLinks {
				links = path
			}
		}
		valid := validDecodedFiles().links[0]
		if err := validateRowShape(valid, links); err != nil {
			t.Fatalf("valid link row refused: %v", err)
		}
		for name, mutate := range map[string]func(map[string]any){
			"missing column":    func(row map[string]any) { delete(row, "incident_id") },
			"blank identity":    func(row map[string]any) { row["record_link_id"] = " " },
			"undeclared column": func(row map[string]any) { row["unexpected"] = true },
		} {
			row := map[string]any{}
			for column, value := range valid {
				row[column] = value
			}
			mutate(row)
			var shape *rowShapeError
			if err := validateRowShape(row, links); !errors.As(err, &shape) {
				t.Errorf("%s: row shape error = %v, want rowShapeError", name, err)
			}
		}
		for name, err := range map[string]error{
			"missing column":   &rowShapeError{cause: errors.New("missing")},
			"unique violation": fmt.Errorf("insert: %w", &pgconn.PgError{Code: "23505"}),
		} {
			if got := failureInvariant(classifyApplyError(descriptor, err)); got != "links_tags.link_tuple_legal" {
				t.Errorf("%s: invariant %q, want links_tags.link_tuple_legal", name, got)
			}
		}
		for name, cause := range map[string]error{
			"serialization failure": &pgconn.PgError{Code: "40001"},
			"deadlock":              &pgconn.PgError{Code: "40P01"},
			"fixed import failure":  incidentportability.FixedImportFailure("data/links/record_links.ndjson"),
			"lost connection":       errors.New("connection reset by peer"),
		} {
			if err := classifyApplyError(descriptor, fmt.Errorf("insert: %w", cause)); !errors.Is(err, cause) {
				t.Errorf("%s: %v lost its cause", name, err)
			}
		}
	})
}

func TestPreparedValueIsOpaqueCopiedAndWrongTypesDoNotPanic(t *testing.T) {
	stateManifest, err := loadManifest()
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}
	descriptor := stateManifest.descriptor()
	importContext := testImportContext("opaque")
	prepared, err := prepareImport(
		context.Background(), descriptor, stateManifest, bundleFromDecoded(t, validDecodedFiles()), importContext,
	)
	if err != nil {
		t.Fatalf("prepare import: %v", err)
	}
	var retained map[string]any
	if err := prepared.walk(context.Background(), importContext, pathRecordLinks, func(row map[string]any) error { retained = row; return nil }); err != nil {
		t.Fatal(err)
	}
	retained["link_type"] = "corrupted"
	if err := prepared.walk(context.Background(), importContext, pathRecordLinks, func(row map[string]any) error {
		if row["link_type"] != "references_record" {
			t.Fatal("prepared member exposed retained mutable rows")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("wrong prepared type panicked: %v", recovered)
		}
	}()
	err = applyPreparedTx(
		context.Background(), nil, struct{}{}, testImportContext("wrong"), stateManifest, descriptor,
	)
	var stateError *sourceStateError
	if !errors.As(err, &stateError) || err.Error() != "links: invalid prepared source state" {
		t.Fatalf("wrong prepared type error = %T %[1]v, want private safe error", err)
	}
}

func validDecodedFiles() decodedFiles {
	now := testTimestamp()
	linkID := uuid.MustParse("41000000-0000-0000-0000-000000000010")
	tagID := uuid.MustParse("41000000-0000-0000-0000-000000000011")
	return decodedFiles{
		links: []map[string]any{{
			"record_link_id": linkID.String(), "incident_id": testIncidentID.String(),
			"src_record_id": testSourceID.String(), "dst_record_id": testTargetID.String(),
			"link_type": "references_record", "field_key": nil, "provenance": "manual", "confidence": nil,
			"owner_user_id": testActorID.String(), "created_by_user_id": testActorID.String(),
			"decided_at": now, "created_at": now, "deleted_at": nil, "deleted_by_user_id": nil,
		}},
		tagCatalog: []map[string]any{{"tag_name": "Urgent", "normalized_tag_name": "urgent"}},
		recordTags: []map[string]any{{
			"record_tag_id": tagID.String(), "incident_id": testIncidentID.String(), "record_id": testSourceID.String(),
			"tag_name": "Urgent", "normalized_tag_name": "urgent", "created_by_user_id": testActorID.String(),
			"created_at": now, "updated_at": now, "deleted_at": nil, "deleted_by_user_id": nil,
		}},
	}
}

func testTimestamp() string {
	return time.Date(2026, time.August, 27, 14, 30, 0, 123000000, time.UTC).Format("2006-01-02T15:04:05.999999") + "+00:00"
}

func bundleFromDecoded(t *testing.T, files decodedFiles) portabilitysupport.MapBundle {
	t.Helper()
	return portabilitysupport.MapBundle{
		"data/record_links.ndjson": encodeTestRows(t, files.links),
		"data/tags.ndjson":         encodeTestRows(t, files.tagCatalog),
		"data/record_tags.ndjson":  encodeTestRows(t, files.recordTags),
	}
}

func encodeTestRows(t *testing.T, rows []map[string]any) []byte {
	t.Helper()
	var result []byte
	for _, row := range rows {
		encoded, err := json.Marshal(row)
		if err != nil {
			t.Fatalf("encode test row: %v", err)
		}
		result = append(result, encoded...)
		result = append(result, '\n')
	}
	return result
}

func testImportContext(operationID string) sourceport.ImportContext {
	actors, err := sourceport.NewActorCatalog([]sourceport.ActorDescriptor{{SourceActorID: testActorID.String(), DisplayName: "Links actor"}})
	if err != nil {
		panic(err)
	}
	return sourceport.ImportContext{
		IncidentID: testIncidentID, ActorUserID: testActorID, BundleVersion: 8,
		OperationID: operationID, Actors: actors, Preparation: portabilitysupport.NewPreparationStore(),
	}
}

func failureInvariant(err error) string {
	var failure *sourceport.Failure
	if !errors.As(err, &failure) {
		return ""
	}
	return failure.InvariantID()
}
