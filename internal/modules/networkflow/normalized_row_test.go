package networkflow

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func assertCanonicalRowConstruction(t *testing.T) {
	t.Helper()
	params := createTableParams{
		SourceRawCellScalarLimit: defaultLimits().MaxRawCellScalarLength,
		IncidentID:               uuid.MustParse("11111111-1111-4111-8111-111111111111"),
		ActorUserID:              uuid.MustParse("22222222-2222-4222-8222-222222222222"),
		ImportSessionID:          uuid.MustParse("33333333-3333-4333-8333-333333333333"),
		ImportUnitID:             uuid.MustParse("44444444-4444-4444-8444-444444444444"),
		CommittedSourceID:        uuid.MustParse("55555555-5555-4555-8555-555555555555"),
		SourceContentSHA256:      strings.Repeat("2", 64), MappingFingerprint: strings.Repeat("3", 64),
		SourceFilenameDigest: strings.Repeat("5", 64), SourceFilenameDigestKeyID: "constructor-test",
		SourceProfileID: sourceProfileCiscoSNANetFlowCSV, ParserProfileID: parserProfileRFC4180HeaderedCSV,
		DirectionEvidenceInputs: declaredEvidenceInputsFixture(),
		Now:                     time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC),
		ImportRows: func(rowSourceGate, func(normalizedRow) error) (importSummary, error) {
			t.Fatal("invalid context invoked the import pass")
			return importSummary{}, nil
		},
	}
	t.Run("invalid context rejected before transaction access", func(t *testing.T) {
		cases := map[string]func(*createTableParams){
			"incident":         func(p *createTableParams) { p.IncidentID = uuid.Nil },
			"actor":            func(p *createTableParams) { p.ActorUserID = uuid.Nil },
			"session":          func(p *createTableParams) { p.ImportSessionID = uuid.Nil },
			"unit":             func(p *createTableParams) { p.ImportUnitID = uuid.Nil },
			"committed source": func(p *createTableParams) { p.CommittedSourceID = uuid.Nil },
			"import pass":      func(p *createTableParams) { p.ImportRows = nil },
			"source digest":    func(p *createTableParams) { p.SourceContentSHA256 = "invalid" },
			"mapping digest":   func(p *createTableParams) { p.MappingFingerprint = strings.Repeat("A", 64) },
			"filename digest":  func(p *createTableParams) { p.SourceFilenameDigest = "" },
			"digest key":       func(p *createTableParams) { p.SourceFilenameDigestKeyID = "invalid key" },
			"source profile":   func(p *createTableParams) { p.SourceProfileID = "unknown" },
			"missing parser":   func(p *createTableParams) { p.ParserProfileID = "" },
			"wrong parser":     func(p *createTableParams) { p.ParserProfileID = "unknown" },
			"evidence inputs":  func(p *createTableParams) { p.DirectionEvidenceInputs = p.DirectionEvidenceInputs[:3] },
			"missing time":     func(p *createTableParams) { p.Now = time.Time{} },
			"invalid time":     func(p *createTableParams) { p.Now = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC) },
		}
		for name, mutate := range cases {
			t.Run(name, func(t *testing.T) {
				invalid := params
				mutate(&invalid)
				// A nil transaction makes any accidental database access fail immediately.
				if _, err := (&store{}).CreateTableTx(context.Background(), nil, invalid); !errors.Is(err, errInvalidImportContext) {
					t.Fatalf("invalid import context: %v", err)
				}
			})
		}
	})
	rowContext, err := validatedRowImportContext(params)
	if err != nil {
		t.Fatal(err)
	}
	const tableID = "nft_0123456789abcdef0123456789abcdef"
	source := normalizedRow{Direction: flowDirection{Kind: directionSourceDestination, FromEndpoint: "a"}, Evidence: declaredStoredEvidenceFixture(),
		SourceRowNumber: 2, SourceRowDigestSHA256: strings.Repeat("1", 64), NormalizedRowDigestSHA256: strings.Repeat("4", 64),
		FlowStartUTC: time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC), FlowEndUTC: time.Date(1, 1, 1, 0, 0, 1, 0, time.UTC),
		EndpointAIP: "192.0.2.1", EndpointBIP: "2001:db8::1", IPProtocol: 6, BytesCount: "0", PacketsCount: "0", UnmappedValues: json.RawMessage(`{}`),
	}
	t.Run("identity provenance and nullable values", func(t *testing.T) {
		row, err := rowContext.persistedRow(tableID, source)
		if err != nil {
			t.Fatal(err)
		}
		// Independent fixed NF-040 vectors, including identical semantic values at
		// distinct source locators. These are not outputs captured from the factory.
		const expectedID = "nfr_b0a929aaa57af30fe2daa1df6b186dca6d07e3210f15b6d203089e6cbed94522"
		if row.RowID != expectedID || row.IncidentID != params.IncidentID || row.NetworkFlowTableID != tableID ||
			row.MappingFingerprint != params.MappingFingerprint || row.CreatedByUserID != params.ActorUserID || !row.CreatedAt.Equal(params.Now) {
			t.Fatalf("storage-owned identity or attribution changed: %#v", row)
		}
		expectedSource := source
		actualSource := normalizedRow{Direction: row.Direction, Evidence: row.Evidence,
			SourceRowNumber: row.SourceRowNumber, SourceRowDigestSHA256: row.SourceRowDigestSHA256, NormalizedRowDigestSHA256: row.NormalizedRowDigestSHA256,
			FlowStartUTC: row.FlowStartUTC, FlowEndUTC: row.FlowEndUTC, EndpointAIP: row.EndpointAIP, EndpointBIP: row.EndpointBIP, EndpointAPort: row.EndpointAPort, EndpointBPort: row.EndpointBPort,
			IPProtocol: row.IPProtocol, BytesCount: row.BytesCount, PacketsCount: row.PacketsCount, ExporterID: row.ExporterID,
			InputInterface: row.InputInterface, OutputInterface: row.OutputInterface, TCPFlags: row.TCPFlags, ApplicationLabel: row.ApplicationLabel, UnmappedValues: row.UnmappedValues,
		}
		if !reflect.DeepEqual(actualSource, expectedSource) {
			t.Fatalf("normalized values changed: %#v", actualSource)
		}
		// Rows store no source reference; their table rebuilds it (NF-REQ-109a).
		if row.ObservationSourceRef != nil || row.DirectionEvidence != nil {
			t.Fatalf("stored row carries public objects: %#v", row)
		}
		table := tableRecord{TableID: tableID, CommittedSourceID: params.CommittedSourceID, SourceContentSHA256: params.SourceContentSHA256,
			SourceProfileID: params.SourceProfileID, ParserProfileID: params.ParserProfileID, MappingFingerprint: params.MappingFingerprint,
			UnmappedColumns: newUnmappedColumns(nil), DirectionEvidenceInputs: params.DirectionEvidenceInputs}
		if err := table.presentRow(&row); err != nil {
			t.Fatal(err)
		}
		if !canonicalEqual(row.DirectionEvidence, declaredEvidenceFixture()) {
			t.Fatalf("direction evidence: %s", row.DirectionEvidence)
		}
		var provenance map[string]any
		if err := json.Unmarshal(row.ObservationSourceRef, &provenance); err != nil {
			t.Fatal(err)
		}
		want := map[string]any{
			"committed_source_id":   params.CommittedSourceID.String(),
			"source_content_sha256": params.SourceContentSHA256, "source_profile_id": params.SourceProfileID, "parser_profile_id": params.ParserProfileID,
			"mapping_fingerprint": params.MappingFingerprint, "source_row_number": float64(2), "source_row_digest_sha256": source.SourceRowDigestSHA256,
		}
		if !reflect.DeepEqual(provenance, want) {
			t.Fatalf("provenance: %#v", provenance)
		}
		duplicate := source
		duplicate.SourceRowNumber = 3
		next, err := rowContext.persistedRow(tableID, duplicate)
		if err != nil || next.RowID != "nfr_73d2e35a23ef9f0ff34f0041fc50591d69b7c1a8a13f75e8cc2abdaebdbf0fc9" {
			t.Fatalf("distinct source locator lost: %#v %v", next, err)
		}
	})
	t.Run("malformed construction fails", func(t *testing.T) {
		for _, id := range []string{"", "nft_bad", "nft_" + strings.Repeat("G", 32), "nft_" + strings.Repeat("A", 32)} {
			if _, err := rowContext.persistedRow(id, source); !errors.Is(err, errInvalidImportContext) {
				t.Fatalf("invalid table identity %q: %v", id, err)
			}
		}
		cases := map[string]func(*normalizedRow){
			"locator":           func(r *normalizedRow) { r.SourceRowNumber = 0 },
			"source digest":     func(r *normalizedRow) { r.SourceRowDigestSHA256 = "" },
			"normalized digest": func(r *normalizedRow) { r.NormalizedRowDigestSHA256 = "invalid" },
			"missing values":    func(r *normalizedRow) { r.UnmappedValues = nil },
			"null values":       func(r *normalizedRow) { r.UnmappedValues = json.RawMessage(`null`) },
			"array values":      func(r *normalizedRow) { r.UnmappedValues = json.RawMessage(`[]`) },
			"scalar values":     func(r *normalizedRow) { r.UnmappedValues = json.RawMessage(`"1"`) },
			"unretained column": func(r *normalizedRow) { r.UnmappedValues = json.RawMessage(`{"999":"x"}`) },
			"evidence digests":  func(r *normalizedRow) { r.Evidence.InputValueDigests += strings.Repeat("b", 64) },
			"evidence slot":     func(r *normalizedRow) { r.Evidence.FirstEndpoint = "b" },
		}
		for name, mutate := range cases {
			t.Run(name, func(t *testing.T) {
				invalid := source
				mutate(&invalid)
				if _, err := rowContext.persistedRow(tableID, invalid); !errors.Is(err, errInvalidNormalizedRow) {
					t.Fatalf("invalid normalized input: %v", err)
				}
			})
		}
	})
}
