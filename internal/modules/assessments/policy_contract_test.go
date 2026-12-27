package assessments_test

import (
	"encoding/json"
	"maps"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/app/assessmentassembly"
	"github.com/JochiRaider/cartulary/internal/modules/assessments"

	assessmentpolicy "github.com/JochiRaider/cartulary/internal/modules/assessments/internal/policy"
)

func TestAssessmentPolicyCanonicalVocabulary_Unit(t *testing.T) {
	t.Parallel()
	t.Run("historical source admission", func(t *testing.T) {
		contribution, err := assessments.RevisionProviderContribution(assessmentassembly.NewRecordScopeReader())
		if err != nil {
			t.Fatalf("compose assessment revision contribution: %v", err)
		}
		validate := contribution.Records[0].ValidateSnapshotSource
		record := map[string]any{"record_id": "11111111-1111-4111-8111-111111111111", "incident_id": "22222222-2222-4222-8222-222222222222"}
		base := maps.Clone(record)
		base["subject_record_id"], base["subject_type"] = "33333333-3333-4333-8333-333333333333", "host"
		base["assessment_state"], base["confidence_score"], base["rationale"] = "suspected", nil, "Evidence\n\tReason"
		base["assessor_user_id"] = "44444444-4444-4444-8444-444444444444"
		base["assessed_at"], base["created_at"], base["updated_at"] = "2000-01-01T00:00:00Z", "2026-01-01T00:00:00Z", "2026-01-03T00:00:00+00:00"
		base["deleted_at"], base["deleted_by_user_id"] = nil, nil
		if validate == nil {
			t.Fatal("snapshot validator absent")
		}
		for _, subject := range []string{"host", "identity"} {
			for _, state := range []string{"unknown", "suspected", "confirmed", "disproven", "cleared"} {
				for _, score := range []any{nil, json.Number("0"), json.Number("55"), json.Number("100")} {
					value := maps.Clone(base)
					value["subject_type"], value["assessment_state"], value["confidence_score"] = subject, state, score
					before, err := json.Marshal(value)
					if err != nil {
						t.Fatal(err)
					}
					if err := validate(record, value); err != nil {
						t.Fatalf("valid %s/%s/%v rejected: %v", subject, state, score, err)
					}
					after, err := json.Marshal(value)
					if err != nil || string(after) != string(before) {
						t.Fatal("valid retained source changed")
					}
				}
			}
		}
		deleted := maps.Clone(base)
		deleted["deleted_at"], deleted["deleted_by_user_id"] = "2026-01-02T00:00:00Z", base["assessor_user_id"]
		if err := validate(record, deleted); err != nil {
			t.Fatalf("valid deletion tuple rejected: %v", err)
		}
		future := maps.Clone(base)
		future["assessed_at"] = "2030-01-01T00:00:00Z"
		if err := validate(record, future); err != nil {
			t.Fatalf("explicit assessment instant rejected: %v", err)
		}
		precise := maps.Clone(base)
		precise["created_at"], precise["updated_at"] = "2026-01-01T00:00:00.000001Z", "2026-01-03T00:00:00.5+00:00"
		if err := validate(record, precise); err != nil {
			t.Fatalf("microsecond instants rejected: %v", err)
		}
		for name, rationale := range map[string]string{
			"format characters": "Reason\u200B and \U0001F469\u200D\U0001F4BB",
			"at the bound":      strings.Repeat("\u00e9", assessmentpolicy.RationaleMaxScalars),
		} {
			value := maps.Clone(base)
			value["rationale"] = rationale
			if err := validate(record, value); err != nil {
				t.Fatalf("valid rationale (%s) rejected: %v", name, err)
			}
		}
		for _, test := range []struct {
			name   string
			mutate func(map[string]any)
		}{
			{"subject type", func(v map[string]any) { v["subject_type"] = "artifact" }},
			{"self subject", func(v map[string]any) { v["subject_record_id"] = v["record_id"] }},
			{"state", func(v map[string]any) { v["assessment_state"] = "contained" }},
			{"negative confidence", func(v map[string]any) { v["confidence_score"] = json.Number("-1") }},
			{"large confidence", func(v map[string]any) { v["confidence_score"] = json.Number("9223372036854775807") }},
			{"fractional confidence", func(v map[string]any) { v["confidence_score"] = json.Number("0.5") }},
			{"empty rationale", func(v map[string]any) { v["rationale"] = "" }},
			{"rationale trim", func(v map[string]any) { v["rationale"] = " Evidence " }},
			{"rationale NFC", func(v map[string]any) { v["rationale"] = "Cafe\u0301" }},
			{"rationale newline", func(v map[string]any) { v["rationale"] = "Evidence\r\nReason" }},
			{"rationale NUL", func(v map[string]any) { v["rationale"] = "bad\x00" }},
			{"rationale bare CR", func(v map[string]any) { v["rationale"] = "Evidence\rReason" }},
			{"rationale C1", func(v map[string]any) { v["rationale"] = "Evidence\u0085Reason" }},
			{"rationale over the bound", func(v map[string]any) {
				v["rationale"] = strings.Repeat("x", assessmentpolicy.RationaleMaxScalars+1)
			}},
			{"reversed clocks", func(v map[string]any) { v["updated_at"] = "2000-01-01T00:00:00Z" }},
			{"deletion without actor", func(v map[string]any) { v["deleted_at"] = "2026-01-02T00:00:00Z" }},
			{"actor without deletion", func(v map[string]any) { v["deleted_by_user_id"] = v["assessor_user_id"] }},
			{"deletion before creation", func(v map[string]any) {
				v["deleted_at"] = "2000-01-01T00:00:00Z"
				v["deleted_by_user_id"] = v["assessor_user_id"]
			}},
			{"deletion after update", func(v map[string]any) {
				v["deleted_at"] = "2030-01-01T00:00:00Z"
				v["deleted_by_user_id"] = v["assessor_user_id"]
			}},
			// The source is the complete stored value: exactly its thirteen
			// members, each in the one spelling that storage produces.
			{"missing member", func(v map[string]any) { delete(v, "rationale") }},
			{"missing nullable member", func(v map[string]any) { delete(v, "deleted_at") }},
			{"extra member", func(v map[string]any) { v["confidence_band"] = "unset" }},
			{"null identifier", func(v map[string]any) { v["assessor_user_id"] = nil }},
			{"identifier not text", func(v map[string]any) { v["assessor_user_id"] = json.Number("7") }},
			{"upper-case identifier", func(v map[string]any) { v["subject_record_id"] = "33333333-3333-4333-8333-33333333AAAA" }},
			{"nil identifier", func(v map[string]any) { v["subject_record_id"] = "00000000-0000-0000-0000-000000000000" }},
			{"upper-case deletion actor", func(v map[string]any) {
				v["deleted_at"] = "2026-01-02T00:00:00Z"
				v["deleted_by_user_id"] = "44444444-4444-4444-8444-44444444AAAA"
			}},
			{"null text", func(v map[string]any) { v["rationale"] = nil }},
			{"text not text", func(v map[string]any) { v["assessment_state"] = json.Number("1") }},
			{"confidence as text", func(v map[string]any) { v["confidence_score"] = "55" }},
			{"confidence as binary float", func(v map[string]any) { v["confidence_score"] = float64(55) }},
			{"confidence with an exponent", func(v map[string]any) { v["confidence_score"] = json.Number("1e1") }},
			{"confidence with a sign on zero", func(v map[string]any) { v["confidence_score"] = json.Number("-0") }},
			{"null instant", func(v map[string]any) { v["created_at"] = nil }},
			{"instant not text", func(v map[string]any) { v["assessed_at"] = json.Number("946684800") }},
			{"instant with an offset", func(v map[string]any) { v["assessed_at"] = "2000-01-01T01:00:00+01:00" }},
			{"instant with nanoseconds", func(v map[string]any) { v["assessed_at"] = "2000-01-01T00:00:00.000000001Z" }},
			{"instant with trailing zeros", func(v map[string]any) { v["assessed_at"] = "2000-01-01T00:00:00.100000Z" }},
			{"deletion instant with an offset", func(v map[string]any) {
				v["deleted_at"] = "2026-01-02T01:00:00+01:00"
				v["deleted_by_user_id"] = v["assessor_user_id"]
			}},
			{"record of another envelope", func(v map[string]any) { v["record_id"] = "55555555-5555-4555-8555-555555555555" }},
			{"incident of another envelope", func(v map[string]any) { v["incident_id"] = "55555555-5555-4555-8555-555555555555" }},
		} {
			t.Run(test.name, func(t *testing.T) {
				value := maps.Clone(base)
				test.mutate(value)
				before, err := json.Marshal(value)
				if err != nil {
					t.Fatal(err)
				}
				if err := validate(record, value); err == nil {
					t.Fatal("invalid historical assessment accepted")
				}
				after, err := json.Marshal(value)
				if err != nil || string(after) != string(before) {
					t.Fatal("invalid history repaired")
				}
			})
		}
		// The source belongs to the record and the incident of its envelope.
		for name, envelope := range map[string]map[string]any{
			"another record":   {"record_id": "55555555-5555-4555-8555-555555555555", "incident_id": record["incident_id"]},
			"another incident": {"record_id": record["record_id"], "incident_id": "55555555-5555-4555-8555-555555555555"},
			"no incident":      {"record_id": record["record_id"]},
		} {
			if err := validate(envelope, maps.Clone(base)); err == nil {
				t.Fatalf("source accepted under an envelope of %s", name)
			}
		}
	})
	// One predicate decides a stored rationale (Core 01 REQ-01-491).
	if assessmentpolicy.RationaleMaxScalars != 16384 {
		t.Fatalf("rationale bound = %d, want 16384", assessmentpolicy.RationaleMaxScalars)
	}
	atBound := strings.Repeat("\u00e9", 16384)
	for _, test := range []struct {
		name, raw, normalized string
		canonical             bool
	}{
		{"plain", "Evidence\n\tReason", "Evidence\n\tReason", true},
		{"zero width space", "Reason\u200B", "Reason\u200B", true},
		{"zero width joiner", "\U0001F469\u200D\U0001F4BB", "\U0001F469\u200D\U0001F4BB", true},
		{"at the bound", atBound, atBound, true},
		{"padded", " Reason ", "Reason", false},
		{"decomposed", "Cafe\u0301", "Caf\u00e9", false},
		{"carriage return", "First\r\nSecond\rThird", "First\nSecond\nThird", false},
		{"at the bound after normalization", strings.Repeat("e\u0301", 16384) + " ", atBound, false},
		{"empty", "", "", false},
		{"blank", " \n ", "", false},
		{"C0 control", "Reason\x1f", "", false},
		{"C1 control", "Reason\u0085", "", false},
		{"over the bound", atBound + "x", "", false},
	} {
		normalized, valid := assessmentpolicy.NormalizeRationale(test.raw)
		if normalized != test.normalized || valid != (test.normalized != "") {
			t.Fatalf("NormalizeRationale(%s) valid=%t, matches the stored form=%t", test.name, valid, normalized == test.normalized)
		}
		if got := assessmentpolicy.CanonicalRationale(test.raw); got != test.canonical {
			t.Fatalf("CanonicalRationale(%s) = %t, want %t", test.name, got, test.canonical)
		}
		if valid && !assessmentpolicy.CanonicalRationale(normalized) {
			t.Fatalf("normalized rationale (%s) is not canonical", test.name)
		}
	}
	for _, subjectType := range []string{"host", "identity"} {
		if !assessmentpolicy.ValidSubjectType(subjectType) {
			t.Fatalf("canonical subject type %q rejected", subjectType)
		}
	}
	for _, subjectType := range []string{"", "artifact", "Host"} {
		if assessmentpolicy.ValidSubjectType(subjectType) {
			t.Fatalf("invalid subject type %q accepted", subjectType)
		}
	}
	for _, state := range []string{"unknown", "suspected", "confirmed", "disproven", "cleared"} {
		if !assessmentpolicy.ValidState(state) {
			t.Fatalf("canonical state %q rejected", state)
		}
	}
	for _, state := range []string{"", "contained", "Confirmed"} {
		if assessmentpolicy.ValidState(state) {
			t.Fatalf("invalid state %q accepted", state)
		}
	}
	for _, test := range []struct {
		score *int
		band  string
		valid bool
	}{
		{score: nil, band: "unset", valid: true},
		{score: policyInt(-1), valid: false},
		{score: policyInt(0), band: "low", valid: true},
		{score: policyInt(39), band: "low", valid: true},
		{score: policyInt(40), band: "medium", valid: true},
		{score: policyInt(69), band: "medium", valid: true},
		{score: policyInt(70), band: "high", valid: true},
		{score: policyInt(100), band: "high", valid: true},
		{score: policyInt(101), valid: false},
	} {
		band, valid := assessmentpolicy.ConfidenceBand(test.score)
		if band != test.band || valid != test.valid {
			t.Fatalf("ConfidenceBand(%v) = %q, %v; want %q, %v", test.score, band, valid, test.band, test.valid)
		}
	}
}

func policyInt(value int) *int { return &value }
