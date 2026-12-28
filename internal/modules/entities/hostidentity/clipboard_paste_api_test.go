package hostidentity

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/modules/tabularingest"
)

func TestClipboardPasteRequestDecodePlanAndHash(t *testing.T) {
	body := strings.NewReader(`{
		"view_schema_id":"cartulary.view.hosts.v1",
		"client_txn_id":"txn-host-paste",
		"clipboard_text":"Gateway One\tgateway-one\nGateway Two\tgateway-two",
		"format":"tsv",
		"start_field_key":"host.display_name",
		"columns":["host.display_name","host.hostname"],
		"targets":[{"kind":"create"},{"kind":"create"}]
	}`)

	request, apiErr := DecodeClipboardPasteRequest(testReaderMembers(body), entitycontract.HostsViewSchemaID)
	if apiErr != nil {
		t.Fatalf("decode clipboard paste request: %#v", apiErr)
	}
	plan, err := BuildClipboardPastePlan(request)
	if err != nil {
		t.Fatalf("build clipboard paste plan: %v", err)
	}
	if plan.ViewSchemaID != entitycontract.HostsViewSchemaID || plan.ClientTxnID != "txn-host-paste" || len(plan.Rows) != 2 {
		t.Fatalf("unexpected plan identity: %#v", plan)
	}
	if len(plan.Rows[0].Cells) != 2 || plan.Rows[0].Cells[0].FieldKey != "host.display_name" || plan.Rows[0].Cells[1].FieldKey != "host.hostname" {
		t.Fatalf("unexpected row cells: %#v", plan.Rows[0].Cells)
	}
	expectedHash := entityClipboardPasteRequestHash(entitycontract.HostsViewSchemaID, "txn-host-paste", "Gateway One\tgateway-one\nGateway Two\tgateway-two", "tsv", "host.display_name", []string{"host.display_name", "host.hostname"})
	if !bytes.Equal(request.RequestHash(), expectedHash) {
		t.Fatalf("request hash changed")
	}
	const hostRequestHashGolden = "ad66b01d86e8daa70fc8a032ff28498e37e6f83f54245acfaa2adb714e19bcfb"
	if got := hex.EncodeToString(request.RequestHash()); got != hostRequestHashGolden {
		t.Fatalf("Host clipboard request hash changed: %s", got)
	}

	request.HeaderMode = "none"
	if bytes.Equal(request.RequestHash(), expectedHash) {
		t.Fatal("non-default interpretation must affect identity")
	}
	request.HeaderMode = "auto"
	if !bytes.Equal(request.RequestHash(), expectedHash) {
		t.Fatal("default interpretation must preserve stored hashes")
	}

	identityRequest, failure := DecodeClipboardPasteRequest(testMembers(`{
		"view_schema_id":"cartulary.view.identities.v1",
		"client_txn_id":"txn-identity-paste",
		"clipboard_text":"Analyst One\tanalyst@example.test",
		"format":"tsv",
		"start_field_key":"identity.display_name",
		"columns":["identity.display_name","identity.email"],
		"targets":[{"kind":"create"}]
	}`), entitycontract.IdentitiesViewSchemaID)
	if failure != nil {
		t.Fatalf("decode Identity clipboard paste: %#v", failure)
	}
	identityPlan, err := BuildClipboardPastePlan(identityRequest)
	if err != nil || len(identityPlan.Rows) != 1 ||
		identityPlan.Rows[0].Cells[0].EntityBindingMode == nil ||
		*identityPlan.Rows[0].Cells[0].EntityBindingMode != "entity_origin" {
		t.Fatalf("Identity clipboard plan changed: plan=%#v error=%v", identityPlan, err)
	}
	const identityRequestHashGolden = "e3670f89347776b7aafa179b8dcda94afa499bca62a75654729191ff96d6a7a0"
	if got := hex.EncodeToString(identityRequest.RequestHash()); got != identityRequestHashGolden {
		t.Fatalf("Identity clipboard request hash changed: %s", got)
	}

	// An explicit empty cell reaches the field's clear/required-value contract
	// (REQ-03-147). On create, empty alias and party cells add nothing and an
	// empty clearable scalar stays unset (REQ-01-310). Invalid alias text, empty
	// non-clearable scalars and any party text reject the paste: party
	// assignments take identifiers that clipboard text does not carry
	// (REQ-01-327a).
	for _, cellCase := range []struct{ view, display, aliases, clearable, fixed, party string }{
		{entitycontract.HostsViewSchemaID, "host.display_name", "host.aliases", "host.location", "host.hostname", "host.subject_party_ids"},
		{entitycontract.IdentitiesViewSchemaID, "identity.display_name", "identity.aliases", "identity.privilege_level", "identity.upn", "identity.observer_party_ids"},
	} {
		cellPlan, err := BuildClipboardPastePlan(ClipboardPasteRequest{
			ViewSchemaID: cellCase.view,
			ClientTxnID:  "txn-empty-cells",
			ClipboardText: "Quoted empty\t\"\"\t\"\"\tquoted\t\"\"\n" +
				"Blank\t \u2003\t \u2003\tblank\t \u2003\n" +
				"Filled\tws023\tLab 3\tfilled\t\n" +
				"Overlong\t" + strings.Repeat("x", 257) + "\t\toverlong\t\n" +
				"Empty fixed\t\t\t\"\"\t\n" +
				"Party label\t\t\tparty-label\tAcme Corp\n" +
				"Party ID\t\t\tparty-id\t00000000-0000-4000-8000-000000000777",
			Format:         "tsv",
			StartFieldKey:  cellCase.display,
			Columns:        []string{cellCase.display, cellCase.aliases, cellCase.clearable, cellCase.fixed, cellCase.party},
			CreateOnlyRows: 7,
		})
		if err != nil || len(cellPlan.Rows) != 7 {
			t.Fatalf("%s empty-cell paste plan: plan=%#v error=%v", cellCase.view, cellPlan, err)
		}
		for _, rowPlan := range cellPlan.Rows[:2] {
			create, err := entityCreateRequestFromRowPlan(cellCase.view, cellPlan.ClientTxnID, rowPlan)
			_, clearablePresent := create.Values[cellCase.clearable]
			_, partyPresent := create.Values[cellCase.party]
			if err != nil || create.Values[cellCase.display] == "" || create.Values[cellCase.fixed] == "" || clearablePresent || partyPresent || len(create.AliasAdds) != 0 || len(create.PartyAdds) != 0 {
				t.Fatalf("empty %s, %s and %s cells must leave the row's fields unset: request=%#v error=%v", cellCase.aliases, cellCase.clearable, cellCase.party, create, err)
			}
		}
		filled, err := entityCreateRequestFromRowPlan(cellCase.view, cellPlan.ClientTxnID, cellPlan.Rows[2])
		if adds := filled.AliasAdds[cellCase.aliases]; err != nil || len(adds) != 1 || adds[0].NormalizedText != "ws023" || filled.Values[cellCase.clearable] != "Lab 3" {
			t.Fatalf("filled %s and %s cells must be kept: request=%#v error=%v", cellCase.aliases, cellCase.clearable, filled, err)
		}
		for _, rowPlan := range cellPlan.Rows[3:] {
			if _, err := entityCreateRequestFromRowPlan(cellCase.view, cellPlan.ClientTxnID, rowPlan); !errors.Is(err, tabularingest.ErrInvalidClipboard) {
				t.Fatalf("row %d of %s must reject the clipboard: %v", rowPlan.RowOrdinal, cellCase.view, err)
			}
		}
	}

	// Every optional clearable column treats a cell that normalizes to empty
	// as a clear to null (REQ-01-310), so on create the cell leaves the field
	// unset and the row still creates. Non-empty invalid text stays invalid,
	// and columns that are not clearable still reject an empty cell.
	for _, clearCase := range clearableEntityFieldCases {
		blanks := []string{`""`, " ", "\u2003", "\u00a0 \u3000"}
		rows := []string{"Quoted empty", "Blank", "Filled"}
		for index := range clearCase.clearable {
			rows[0] += "\t\"\""
			rows[1] += "\t" + blanks[index%len(blanks)]
			rows[2] += fmt.Sprintf("\t value %d ", index)
		}
		for invalid := range clearCase.clearable {
			row := fmt.Sprintf("Invalid %d", invalid)
			for index := range clearCase.clearable {
				if index == invalid {
					row += "\tbad\u0007value"
				} else {
					row += "\tvalue"
				}
			}
			rows = append(rows, row)
		}
		clearPlan, err := BuildClipboardPastePlan(ClipboardPasteRequest{
			ViewSchemaID:   clearCase.viewSchemaID,
			ClientTxnID:    "txn-clearable-cells",
			ClipboardText:  strings.Join(rows, "\n"),
			Format:         "tsv",
			StartFieldKey:  clearCase.display,
			Columns:        append([]string{clearCase.display}, clearCase.clearable...),
			CreateOnlyRows: len(rows),
		})
		if err != nil || len(clearPlan.Rows) != len(rows) {
			t.Fatalf("%s clearable paste plan: plan=%#v error=%v", clearCase.viewSchemaID, clearPlan, err)
		}
		for _, rowPlan := range clearPlan.Rows[:2] {
			if len(rowPlan.Cells) != len(clearCase.clearable)+1 {
				t.Fatalf("empty %s cells must reach the create request in row %d: %#v", clearCase.viewSchemaID, rowPlan.RowOrdinal, rowPlan.Cells)
			}
			create, err := entityCreateRequestFromRowPlan(clearCase.viewSchemaID, clearPlan.ClientTxnID, rowPlan)
			if err != nil || len(create.Values) != 1 || create.Values[clearCase.display] == "" {
				t.Fatalf("empty %s clearable cells must leave the fields unset and keep row %d: request=%#v error=%v", clearCase.viewSchemaID, rowPlan.RowOrdinal, create, err)
			}
		}
		filled, err := entityCreateRequestFromRowPlan(clearCase.viewSchemaID, clearPlan.ClientTxnID, clearPlan.Rows[2])
		if err != nil {
			t.Fatalf("filled %s clearable cells: %v", clearCase.viewSchemaID, err)
		}
		for index, fieldKey := range clearCase.clearable {
			if got, want := filled.Values[fieldKey], fmt.Sprintf("value %d", index); got != want {
				t.Fatalf("%s must keep its normalized value: got %q want %q", fieldKey, got, want)
			}
		}
		for index, rowPlan := range clearPlan.Rows[3:] {
			if _, err := entityCreateRequestFromRowPlan(clearCase.viewSchemaID, clearPlan.ClientTxnID, rowPlan); !errors.Is(err, tabularingest.ErrInvalidClipboard) {
				t.Fatalf("control text in %s must reject the clipboard: %v", clearCase.clearable[index], err)
			}
		}
		// A cell follows its field's string contract: text at the bound is
		// kept whole, and text the contract rejects refuses the clipboard.
		for _, fieldKey := range clearCase.textFields() {
			atBound := entityTextOfLength(fieldKey, entityTextContracts[fieldKey].maxScalars)
			cells := append([]string{atBound}, invalidEntityTexts(fieldKey)...)
			boundPlan, err := BuildClipboardPastePlan(ClipboardPasteRequest{
				ViewSchemaID:   clearCase.viewSchemaID,
				ClientTxnID:    "txn-contract-cells",
				ClipboardText:  strings.Join(cells, "\n"),
				Format:         "tsv",
				StartFieldKey:  fieldKey,
				Columns:        []string{fieldKey},
				CreateOnlyRows: len(cells),
			})
			if err != nil || len(boundPlan.Rows) != len(cells) {
				t.Fatalf("%s contract paste plan: rows=%d error=%v", fieldKey, len(boundPlan.Rows), err)
			}
			kept, err := entityCreateRequestFromRowPlan(clearCase.viewSchemaID, boundPlan.ClientTxnID, boundPlan.Rows[0])
			if err != nil || kept.Values[fieldKey] != atBound {
				t.Fatalf("a %s cell at its bound must be kept whole: %v", fieldKey, err)
			}
			for index, rowPlan := range boundPlan.Rows[1:] {
				if _, err := entityCreateRequestFromRowPlan(clearCase.viewSchemaID, boundPlan.ClientTxnID, rowPlan); !errors.Is(err, tabularingest.ErrInvalidClipboard) {
					t.Fatalf("a %s cell holding %q must reject the clipboard: %v", fieldKey, truncatedForLog(cells[index+1]), err)
				}
			}
		}
		for _, fieldKey := range append([]string{clearCase.display}, clearCase.notClearable...) {
			// The filled clearable cell keeps the row non-empty, so only the
			// empty not-clearable cell can reject it.
			notClearablePlan, err := BuildClipboardPastePlan(ClipboardPasteRequest{
				ViewSchemaID:   clearCase.viewSchemaID,
				ClientTxnID:    "txn-not-clearable-cells",
				ClipboardText:  "value\t\"\"\nvalue\t \u2003",
				Format:         "tsv",
				StartFieldKey:  clearCase.clearable[0],
				Columns:        []string{clearCase.clearable[0], fieldKey},
				CreateOnlyRows: 2,
			})
			if err != nil || len(notClearablePlan.Rows) != 2 {
				t.Fatalf("%s paste plan: plan=%#v error=%v", fieldKey, notClearablePlan, err)
			}
			for _, rowPlan := range notClearablePlan.Rows {
				if _, err := entityCreateRequestFromRowPlan(clearCase.viewSchemaID, notClearablePlan.ClientTxnID, rowPlan); !errors.Is(err, tabularingest.ErrInvalidClipboard) {
					t.Fatalf("empty %s cell must reject the clipboard in row %d: %v", fieldKey, rowPlan.RowOrdinal, err)
				}
			}
		}
	}
}

func TestClipboardPasteRequestDecodeRejectsWorkbookInvalidPayloads(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		field      string
		reasonCode string
	}{
		{
			name:       "missing targets",
			body:       `{"view_schema_id":"cartulary.view.hosts.v1","client_txn_id":"missing-targets","clipboard_text":"Gateway","start_field_key":"host.display_name","columns":["host.display_name"]}`,
			field:      "targets",
			reasonCode: "missing_required_field",
		},
		{
			name: "unknown field",
			body: `{
				"view_schema_id":"cartulary.view.hosts.v1",
				"client_txn_id":"txn-host-paste",
				"clipboard_text":"Gateway One",
				"start_field_key":"host.display_name",
				"columns":["host.display_name"],
				"unexpected":true
			}`,
			field:      "unexpected",
			reasonCode: "unknown_field",
		},
		{
			name: "unsupported target",
			body: `{
				"view_schema_id":"cartulary.view.hosts.v1",
				"client_txn_id":"txn-host-paste",
				"clipboard_text":"Gateway One",
				"start_field_key":"host.display_name",
				"columns":["host.display_name"],
				"targets":[{"kind":"update"}]
			}`,
			field:      "targets",
			reasonCode: "invalid_value",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, failure := DecodeClipboardPasteRequest(testMembers(tc.body), entitycontract.HostsViewSchemaID)
			if failure == nil {
				t.Fatalf("expected admission failure")
			}
			failureField, _ := failure.Field()
			if failureField != tc.field || failure.ReasonCode().String() != tc.reasonCode {
				t.Fatalf("unexpected failure: %#v", failure)
			}
		})
	}
}
