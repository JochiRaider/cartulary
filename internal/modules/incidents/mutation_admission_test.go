package incidents

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/stringcontracts"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

func TestOpaqueMutationAdmissionZeroValuesFailBeforeDependencies_Unit(t *testing.T) {
	t.Parallel()
	application := &Application{}
	ctx := context.Background()
	actor := authn.UserRecord{}
	incidentID := uuid.New()
	userID := uuid.New()

	if _, err := application.CreateIncident(ctx, actor, IncidentCreateAdmission{}, "request"); !errors.Is(err, errInvalidMutationAdmission) {
		t.Fatalf("zero incident create admission error = %v", err)
	}
	if _, _, err := application.UpdateIncident(ctx, actor, incidentID, IncidentPatchAdmission{}, "request"); !errors.Is(err, errInvalidMutationAdmission) {
		t.Fatalf("zero incident patch admission error = %v", err)
	}
	if _, err := application.TransitionIncidentLifecycle(ctx, actor, incidentID, IncidentLifecycleAdmission{}, "request"); !errors.Is(err, errInvalidMutationAdmission) {
		t.Fatalf("zero incident lifecycle admission error = %v", err)
	}
	if _, err := application.CreateMembership(ctx, actor, incidentID, MembershipCreateAdmission{}, "request"); !errors.Is(err, errInvalidMutationAdmission) {
		t.Fatalf("zero membership create admission error = %v", err)
	}
	if _, _, err := application.UpdateMembership(ctx, actor, incidentID, userID, MembershipPatchAdmission{}, "request"); !errors.Is(err, errInvalidMutationAdmission) {
		t.Fatalf("zero membership patch admission error = %v", err)
	}
	if _, err := application.DeleteMembership(ctx, actor, incidentID, userID, MembershipDeleteAdmission{}, "request"); !errors.Is(err, errInvalidMutationAdmission) {
		t.Fatalf("zero membership delete admission error = %v", err)
	}
}

func TestMutationAdmissionNormalizesAtTheOwnerBoundary_Unit(t *testing.T) {
	t.Run("bounded and exact Unicode contracts", testBoundedUnicodeContracts)

	create, admissionErr := AdmitIncidentCreateJSON(testMembers(`{
		"client_txn_id":"txn-u-2-01",
		"incident_key":"  IR-E\u0301-2026-001  ",
		"title":"  Incident E\u0301xample  ",
		"description":"  First line\r\nSecond line  ",
		"severity":"  high  ",
		"tlp":"TLP:AMBER",
		"current_phase":"  triage  ",
		"primary_external_case_ref":"  CASE-42  "
	}`))
	if admissionErr != nil {
		t.Fatalf("admit normalized incident create: %v", admissionErr)
	}
	if create.incidentKey != "IR-É-2026-001" || create.title != "Incident Éxample" ||
		create.description == nil || *create.description != "First line\nSecond line" ||
		create.severity == nil || *create.severity != "high" ||
		create.tlp == nil || *create.tlp != "TLP:AMBER" ||
		create.currentPhase == nil || *create.currentPhase != "triage" ||
		create.primaryExternalCaseRef == nil || *create.primaryExternalCaseRef != "CASE-42" {
		t.Fatalf("unexpected normalized incident create admission: %#v", create)
	}
	// REQ-01-491: description controls are rejected before trimming.
	for _, description := range []string{"\u000BFirst line", "First line\u0085", " \u000C "} {
		body, _ := json.Marshal(map[string]any{"client_txn_id": "txn-description", "incident_key": "KEY", "title": "Title", "description": description})
		_, admissionErr := AdmitIncidentCreateJSON(testMembers(string(body)))
		if field, _ := admissionErr.Field(); admissionErr == nil || field != "description" || admissionErr.ReasonCode() != "invalid_value" {
			t.Fatalf("description %q: field=%q err=%v", description, field, admissionErr)
		}
	}

	patch := mustIncidentPatchAdmission(t, `{
		"base_incident_version":7,
		"tlp":null,
		"current_phase":"  containment  ",
		"severity":" \u2003 "
	}`)
	if !patch.tlp.present || patch.tlp.value != nil ||
		!patch.currentPhase.present || patch.currentPhase.value == nil || *patch.currentPhase.value != "containment" ||
		!patch.severity.present || patch.severity.value != nil || patch.primaryExternalCaseRef.present {
		t.Fatalf("unexpected normalized incident patch admission: %#v", patch)
	}

	lifecycle, admissionErr := AdmitIncidentLifecycleJSON(LifecycleActionClose, testMembers(
		`{"base_incident_version":7,"client_txn_id":"txn-lifecycle","reason":"  cafe\u0301\r\nline\t "}`,
	))
	if admissionErr != nil {
		t.Fatalf("admit normalized lifecycle: %v", admissionErr)
	}
	if lifecycle.baseIncidentVersion != 7 || lifecycle.reason != "café\nline" {
		t.Fatalf("unexpected normalized lifecycle admission: %#v", lifecycle)
	}

	emailMembership := mustMembershipCreateAdmission(t, `{
		"client_txn_id":"txn-membership","email":"  Analyst@Example.Test  ","role":"reviewer"
	}`)
	if emailMembership.email == nil || *emailMembership.email != "Analyst@Example.Test" || emailMembership.userID != nil {
		t.Fatalf("unexpected normalized membership admission: %#v", emailMembership)
	}
	userID := uuid.MustParse("00000000-0000-0000-0000-000000000601")
	userMembership := mustMembershipCreateAdmission(t, `{
		"client_txn_id":"txn-membership-user","user_id":"00000000-0000-0000-0000-000000000601","role":"viewer"
	}`)
	if userMembership.userID == nil || *userMembership.userID != userID || userMembership.email != nil {
		t.Fatalf("unexpected user-only membership admission: %#v", userMembership)
	}

}

func TestAdmissionErrorsExposeOnlyStableQueries_Unit(t *testing.T) {
	_, admissionErr := AdmitMembershipDeleteJSON(testMembers(`{}`))
	if admissionErr == nil {
		t.Fatal("expected membership delete admission error")
	}
	field, present := admissionErr.Field()
	if !present || field != "base_membership_version" || admissionErr.ReasonCode() != "missing_required_field" {
		t.Fatalf("unexpected admission error queries: field=%q present=%t reason=%q", field, present, admissionErr.ReasonCode())
	}
	errorType := reflect.TypeOf(*admissionErr)
	for index := range errorType.NumField() {
		if field := errorType.Field(index); field.IsExported() {
			t.Fatalf("admission error exposes writable state: %s", field.Name)
		}
	}
	for _, empty := range []*AdmissionError{nil, {}} {
		if field, present := empty.Field(); present || field != "" || empty.ReasonCode() != "" {
			t.Fatalf("empty error queries = field %q, present %t, reason %q", field, present, empty.ReasonCode())
		}
	}
}

func mustIncidentPatchAdmission(t testing.TB, body string) IncidentPatchAdmission {
	t.Helper()
	request, admissionErr := AdmitIncidentPatchJSON(testMembers(body))
	if admissionErr != nil {
		field, _ := admissionErr.Field()
		t.Fatalf("admit incident patch: field=%q reason=%q", field, admissionErr.ReasonCode())
	}
	return request
}

func mustMembershipCreateAdmission(t testing.TB, body string) MembershipCreateAdmission {
	t.Helper()
	request, admissionErr := AdmitMembershipCreateJSON(testMembers(body))
	if admissionErr != nil {
		field, _ := admissionErr.Field()
		t.Fatalf("admit membership create: field=%q reason=%q", field, admissionErr.ReasonCode())
	}
	return request
}

func testBoundedUnicodeContracts(t *testing.T) {
	valid := `{"client_txn_id":"txn","incident_key":"KEY","title":"Title"}`
	// The longest legal description fits the declared body bound of the two
	// operations that carry one, and the longest legal reason fits the
	// lifecycle operations' bound, when every supplementary scalar is escaped.
	escaped := `{"client_txn_id":"txn","incident_key":"KEY","title":"Title","description":"` + strings.Repeat(`\ud83d\ude00`, stringcontracts.MultilineBodyV1.MaxScalars()) + `"}`
	if _, err := AdmitIncidentCreateJSON(testMembers(escaped)); err != nil {
		t.Fatalf("escaped maximum description rejected: %v", err)
	}
	escapedReason := `{"base_incident_version":1,"client_txn_id":"txn","reason":"` + strings.Repeat(`\ud83d\ude00`, stringcontracts.ReasonNoteV1.MaxScalars()) + `"}`
	if _, err := AdmitIncidentLifecycleJSON(LifecycleActionClose, testMembers(escapedReason)); err != nil {
		t.Fatalf("escaped maximum reason rejected: %v", err)
	}
	largest := map[string]int{
		"createIncident": len(escaped), "patchIncident": len(escaped),
		"closeIncident": len(escapedReason), "reopenIncident": len(escapedReason),
	}
	declared := 0
	for _, operation := range httpapi.ContractOperationsForOwner("module.incidents") {
		if body := operation.JSONBody; body != nil {
			declared++
			if size, sized := largest[operation.OperationID]; sized && body.MaxBytes < int64(size) {
				t.Fatalf("%s body bound %d is below its escaped maximum body (%d bytes)", operation.OperationID, body.MaxBytes, size)
			}
			delete(largest, operation.OperationID)
		}
	}
	if len(largest) != 0 {
		t.Fatalf("incident operations without a declared JSON body: %v", largest)
	}
	if declared != 7 {
		t.Fatalf("incident operations declaring a JSON body = %d, want 7", declared)
	}
	for _, value := range []string{strings.Repeat("é", 64), " e\u0301 ", "literal�", "literal\\ud800"} {
		token, _ := json.Marshal(value)
		got, err := AdmitIncidentCreateJSON(testMembers(strings.Replace(valid, `"txn"`, string(token), 1)))
		if err != nil || got.ClientTxnID() != value {
			t.Fatalf("opaque token %q changed: %q %v", value, got.ClientTxnID(), err)
		}
	}
	for _, value := range []string{"", "  ", strings.Repeat("é", 65), "a\x00b", "a\u0085b", "a\nb"} {
		token, _ := json.Marshal(value)
		bodies := []string{strings.Replace(valid, `"txn"`, string(token), 1), `{"client_txn_id":` + string(token) + `,"base_incident_version":1,"reason":"reason"}`, `{"client_txn_id":` + string(token) + `,"email":"member@example.test","role":"viewer"}`}
		_, e1 := AdmitIncidentCreateJSON(testMembers(bodies[0]))
		_, e2 := AdmitIncidentLifecycleJSON(LifecycleActionClose, testMembers(bodies[1]))
		_, e3 := AdmitMembershipCreateJSON(testMembers(bodies[2]))
		for _, err := range []*AdmissionError{e1, e2, e3} {
			if err == nil || err.ReasonCode() != "invalid_client_txn_id" {
				t.Fatalf("invalid opaque token %q accepted: %v", value, err)
			}
		}
	}
	reason := "  cafe\u0301\r\nline\t\u200d\u2028\u2029end  "
	want := "café\nline\t\u200d\u2028\u2029end"
	got, code := normalizeLifecycleReason(reason)
	if got != want || code != "" {
		t.Fatalf("reason profile=%q code=%s", got, code)
	}
	reasonBound := stringcontracts.ReasonNoteV1.MaxScalars()
	for _, limit := range []int{reasonBound - 1, reasonBound, reasonBound + 1} {
		_, code := normalizeLifecycleReason(strings.Repeat("😀", limit))
		if (code == "") != (limit <= reasonBound) {
			t.Fatalf("reason bound %d code=%s", limit, code)
		}
	}
	// REQ-01-496: controls are rejected before trimming, so a boundary
	// control cannot be hidden; whitespace alone is empty after normalization.
	for raw, wantCode := range map[string]string{
		"\u000Breason": "control_character_not_allowed",
		"reason\u0085": "control_character_not_allowed",
		" \u000C ":     "control_character_not_allowed",
		"a\x7fb":       "control_character_not_allowed",
		" \r\n\t ":     "reason_empty_after_normalization",
	} {
		if _, code := normalizeLifecycleReason(raw); code != wantCode {
			t.Fatalf("reason %q code=%s, want %s", raw, code, wantCode)
		}
	}
}
