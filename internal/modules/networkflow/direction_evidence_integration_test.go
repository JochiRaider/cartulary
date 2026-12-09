package networkflow_test

import (
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/revisionsupport"
)

// A table's evidence inputs are the closed part of its rows' direction
// evidence (NF-REQ-080g); the table CHECK and the claim and restore predicate
// admit exactly the NF-REQ-080f inputs of the table's derivation.
func TestNetworkFlowDirectionEvidenceStorage_Integration(t *testing.T) {
	h, actor, incident := startNetworkFlowStoreTest(t, "direction-evidence")
	store := newTestNetworkFlowStore(t, h.DB, revisionsupport.MustAppender(t))
	table := createTestTable(t, h.DB, store, actor.ID, incident, "evidence.csv", nil, 1)
	for _, tc := range []struct {
		name, expression, profile string
		valid                     bool
	}{
		{"current inputs", "direction_evidence_inputs", "source_profile_id", true},
		{"SQL null", "NULL::jsonb", "source_profile_id", false},
		{"JSON null", "'null'::jsonb", "source_profile_id", false},
		{"object root", "'{}'::jsonb", "source_profile_id", false},
		{"other derivation", "direction_evidence_inputs", "'cisco_sna_flow_search_csv_v2'", false},
		{"unknown profile", "direction_evidence_inputs", "'unknown'", false},
		{"null profile", "direction_evidence_inputs", "NULL", false},
		{"scalar input", `jsonb_set(direction_evidence_inputs,'{0}','0')`, "source_profile_id", false},
		{"extra input member", `jsonb_set(direction_evidence_inputs,'{0}',(direction_evidence_inputs->0) || '{"extra":true}')`, "source_profile_id", false},
		{"row value digest", `jsonb_set(direction_evidence_inputs,'{0}',(direction_evidence_inputs->0) || jsonb_build_object('raw_value_sha256', repeat('b', 64)))`, "source_profile_id", false},
		{"missing input member", `jsonb_set(direction_evidence_inputs,'{0}',(direction_evidence_inputs->0) - 'raw_header_sha256')`, "source_profile_id", false},
		{"missing input", "direction_evidence_inputs - 0", "source_profile_id", false},
		{"extra input", "direction_evidence_inputs || jsonb_build_array(direction_evidence_inputs->0)", "source_profile_id", false},
		{"duplicate ordinal", `jsonb_set(direction_evidence_inputs,'{1,source_column_ordinal}',direction_evidence_inputs#>'{0,source_column_ordinal}')`, "source_profile_id", false},
		{"mistyped ordinal", `jsonb_set(direction_evidence_inputs,'{0,source_column_ordinal}','true')`, "source_profile_id", false},
		{"zero ordinal", `jsonb_set(direction_evidence_inputs,'{0,source_column_ordinal}','0')`, "source_profile_id", false},
		{"ordinal outside int64", `jsonb_set(direction_evidence_inputs,'{0,source_column_ordinal}','9223372036854775808')`, "source_profile_id", false},
		{"wrong input key", `jsonb_set(direction_evidence_inputs,'{0,input_key}','"network_flow.input_second_ip"')`, "source_profile_id", false},
		{"invalid hash", `jsonb_set(direction_evidence_inputs,'{0,raw_header_sha256}','"invalid"')`, "source_profile_id", false},
		{"uppercase hash", `jsonb_set(direction_evidence_inputs,'{0,raw_header_sha256}',to_jsonb(upper(direction_evidence_inputs#>>'{0,raw_header_sha256}')))`, "source_profile_id", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var valid *bool
			// Expressions are fixed test cases; the retained table binding remains a parameter.
			err := h.DB.QueryRow(t.Context(), `SELECT public.network_flow_direction_evidence_inputs_are_valid_v1(`+tc.expression+`,`+tc.profile+`) FROM network_flow_tables WHERE network_flow_table_id=$1`, table.TableID).Scan(&valid)
			if err != nil || valid == nil || *valid != tc.valid {
				t.Fatalf("closed evidence inputs admission=%v want=%v: %v", valid, tc.valid, err)
			}
		})
	}
}
