package timeline

import (
	"errors"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/tabularingest"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/mutationpolicy"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/sourcerepository"
	"github.com/google/uuid"
)

func TestClipboardPasteParsingMappingProvenanceAndBinding(t *testing.T) {
	tsv, err := tabularingest.ParseTable("alpha\tbravo\ncharlie\tdelta\n", "tsv")
	if err != nil {
		t.Fatalf("parse tsv clipboard: %v", err)
	}
	if len(tsv) != 2 || tsv[0][0] != "alpha" || tsv[1][1] != "delta" {
		t.Fatalf("unexpected tsv parse: %#v", tsv)
	}
	csvRows, err := tabularingest.ParseTable("\"alpha, one\",bravo\ncharlie,delta", "csv")
	if err != nil {
		t.Fatalf("parse csv clipboard: %v", err)
	}
	if csvRows[0][0] != "alpha, one" || csvRows[1][1] != "delta" {
		t.Fatalf("unexpected csv parse: %#v", csvRows)
	}

	clientTxnID := "txn-u-9-02-clipboard"
	plan, err := tabularingest.BuildTabularRowPlanV1(tabularingest.MappingRequest{
		ViewSchemaID:  TimelineViewSchemaID,
		ClientTxnID:   clientTxnID,
		SourceKind:    "clipboard_paste",
		Text:          "Gateway host\tanalyst@example.test\tWorkbook inspector summary\tunmapped value",
		Format:        "tsv",
		StartFieldKey: "timeline.host_refs",
		Columns: []string{
			"timeline.host_refs",
			"timeline.identity_refs",
			"timeline.activity_synopsis_text",
		},
		RequireTargets: 1,
	})
	if err != nil {
		t.Fatalf("build clipboard paste plan: %v", err)
	}
	const clipboardFingerprintGolden = "8fa416b5e811bd27905d89565aa2b24e941655f3fce9cbe8b0702ef694084c48"
	if plan.MappingFingerprint != clipboardFingerprintGolden {
		t.Fatalf("Timeline clipboard mapping fingerprint changed: %s", plan.MappingFingerprint)
	}
	rows, err := buildClipboardOwnerRows(plan)
	if err != nil {
		t.Fatalf("build Timeline owner rows: %v", err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected one planned row, got %#v", rows)
	}
	row := rows[0]
	if len(row.Cells) != 3 {
		t.Fatalf("expected three known field cells, got %#v", row.Cells)
	}
	if row.Cells[0].FieldKey != "timeline.host_refs" || row.Cells[0].Change.ActionPayload == nil {
		t.Fatalf("host cell did not map to stable field key/action payload: %#v", row.Cells[0])
	}
	hostAction := row.Cells[0].Change.ActionPayload.Actions[0]
	if hostAction.Op != "add_token" || hostAction.RawText != "Gateway host" || strings.TrimSpace(hostAction.NormalizedText) == "" {
		t.Fatalf("host paste did not use mention-origin binding action: %#v", hostAction)
	}
	if row.Cells[1].FieldKey != "timeline.identity_refs" || row.Cells[1].Change.ActionPayload.Actions[0].Op != "add_token" {
		t.Fatalf("identity paste did not use declared entity binding mode: %#v", row.Cells[1])
	}
	if row.Cells[2].FieldKey != "timeline.activity_synopsis_text" || row.Cells[2].Change.TextValue == nil || *row.Cells[2].Change.TextValue != "Workbook inspector summary" {
		t.Fatalf("summary did not normalize as stable field-key value: %#v", row.Cells[2])
	}
	if len(row.Unmapped) != 1 {
		t.Fatalf("expected one raw-capture unmapped column, got %#v", row.Unmapped)
	}
	unknown := row.Unmapped[0]
	if unknown.SourceKind != "clipboard_paste" ||
		unknown.PasteClientTxnID != clientTxnID ||
		unknown.MappingFingerprint != plan.MappingFingerprint ||
		unknown.SourceRowOrdinal != 1 ||
		unknown.SourceColumnOrdinal != 4 ||
		unknown.RawValue != "unmapped value" {
		t.Fatalf("unexpected raw import column: %#v", unknown)
	}

	metadata := provenanceSourceMetadata(unknown)
	if metadata["source_kind"] != "clipboard_paste" ||
		metadata["paste_client_txn_id"] != clientTxnID ||
		metadata["mapping_fingerprint"] != plan.MappingFingerprint {
		t.Fatalf("unexpected normalized provenance metadata: %#v", metadata)
	}
	plan.Rows[0].Cells[0].RawValue = "\x01"
	if _, err := buildClipboardOwnerRows(plan); !errors.Is(err, tabularingest.ErrInvalidClipboard) {
		t.Fatalf("invalid mapped relationship value must reject, not become unmapped data: %v", err)
	}
	for _, field := range []string{"timeline.tags", "timeline.attached_evidence_ids", "timeline.unknown"} {
		// Neither pass may consult Entities, even with an incorrectly prepared candidate.
		s := &store{}
		key := autoResolutionKey{field, "gateway"}
		initial := preparedAutoResolution{}
		if err := s.freezeAutoResolutionTx(t.Context(), nil, uuid.Nil, []autoResolutionKey{key}, initial); err != nil || initial[key] != nil {
			t.Fatalf("%s initial match = %v, err = %v", field, initial[key], err)
		}
		prepared := preparedAutoResolution{key: {RecordID: uuid.New()}}
		if confirmed, err := s.confirmAutoResolutionTx(t.Context(), nil, uuid.Nil, []autoResolutionKey{key}, prepared, nil); err != nil || confirmed[key] != nil {
			t.Fatalf("%s confirmed match = %v, err = %v", field, confirmed[key], err)
		}
		if match, err := preparedAutoResolutionMatch(field, "gateway", prepared); err != nil || match != nil {
			t.Fatalf("%s prepared match = %v, err = %v", field, match, err)
		}
	}
}

func TestClipboardPasteRejectsCrossIncidentRecordTarget(t *testing.T) {
	authorizedIncidentID := uuid.New()
	otherIncidentID := uuid.New()
	current := sourcerepository.Snapshot{
		RecordID:   uuid.New(),
		IncidentID: otherIncidentID,
	}

	if err := ensureOwnerBatchRecordIncident(current, authorizedIncidentID); !errors.Is(err, ErrRecordNotFound) {
		t.Fatalf("cross-incident paste target must be hidden as not found, got %v", err)
	}
	if err := ensureOwnerBatchRecordIncident(current, otherIncidentID); err != nil {
		t.Fatalf("same-incident paste target should be accepted: %v", err)
	}

	assertOwnerBatchShapeTargetLimit(t)
}

func assertOwnerBatchShapeTargetLimit(t *testing.T) {
	t.Helper()
	valid := ownerBatchApplyV1{
		ClientTxnID: "txn-owner-batch-boundary",
		Operation:   OwnerBatchOperationClipboardPasteV1,
		Targets:     make([]OwnerBatchTargetV1, mutationpolicy.MaxOwnerBatchTargets),
		Rows:        make([]ownerBatchRowPlanV1, mutationpolicy.MaxOwnerBatchTargets),
		RequestHash: []byte("hash"),
	}
	if err := validateOwnerBatchShape(valid); err != nil {
		t.Fatalf("500 aligned owner-batch targets must be admitted: %v", err)
	}

	oversized := ownerBatchApplyV1{
		Targets: make([]OwnerBatchTargetV1, mutationpolicy.MaxOwnerBatchTargets+1),
	}
	if err := validateOwnerBatchShape(oversized); err == nil || !strings.Contains(err.Error(), "target count exceeds") {
		t.Fatalf("501 owner-batch targets must fail the first shape check, got %v", err)
	}
}
