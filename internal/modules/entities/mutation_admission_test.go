package entities

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	"github.com/JochiRaider/cartulary/internal/modules/entities/mentions"
	"github.com/JochiRaider/cartulary/internal/modules/entities/merge"
	"github.com/JochiRaider/cartulary/internal/modules/entities/mutationadmission"
)

// REQ-01-488 and REQ-01-496: merge and mention reasons that normalize to empty
// are absent, while a reason holding a rejected control (also at a trimmed
// boundary) or exceeding 4096 scalars fails the request instead of being
// dropped.
func TestMergeAndMentionReasonsFollowReasonNoteV1(t *testing.T) {
	decoders := map[string]func(reason string) (*string, *mutationadmission.Failure){
		"merge": func(reason string) (*string, *mutationadmission.Failure) {
			body, _ := json.Marshal(map[string]any{"loser_record_id": uuid.NewString(), "survivor_base_row_version": 1, "loser_base_row_version": 1, "client_txn_id": "txn-merge", "reason": reason})
			request, failure := merge.DecodeMergeRequest(bytes.NewReader(body))
			return request.Reason, failure
		},
		"mention": func(reason string) (*string, *mutationadmission.Failure) {
			body, _ := json.Marshal(map[string]any{"base_mention_row_version": 1, "client_txn_id": "txn-mention", "action": "dismiss_item", "reason": reason})
			request, failure := mentions.DecodeMentionActionRequest(bytes.NewReader(body))
			return request.Reason, failure
		},
	}
	for name, decode := range decoders {
		t.Run(name, func(t *testing.T) {
			reason, failure := decode(" \u2003Cafe\u0301\r\nZoe\u200Cy\tline\u2003 ")
			if failure != nil || reason == nil || *reason != "Café\nZoe\u200Cy\tline" {
				t.Fatalf("valid reason: reason=%v failure=%v", reason, failure)
			}
			if reason, failure := decode(" \r\n\t "); failure != nil || reason != nil {
				t.Fatalf("blank reason must be absent: reason=%v failure=%v", reason, failure)
			}
			for _, invalid := range []string{"Ana\u0007Lyst", "Ana\u0085Lyst", "\u000BReason", "Reason\u0085", strings.Repeat("a", 4097)} {
				_, failure := decode(invalid)
				if field, _ := failure.Field(); failure.ReasonCode() != mutationadmission.ReasonInvalidValue || field != "reason" {
					t.Fatalf("invalid reason %q: failure=%#v", invalid, failure)
				}
			}
		})
	}
}

func TestMutationAdmissionContractAndHTTPTranslation(t *testing.T) {
	t.Parallel()

	for index := range reflect.TypeOf(mutationadmission.Failure{}).NumField() {
		field := reflect.TypeOf(mutationadmission.Failure{}).Field(index)
		if field.PkgPath == "" {
			t.Fatalf("mutation admission state field %q is exported", field.Name)
		}
	}

	limit := mutationadmission.NewLimit(
		"changes",
		mutationadmission.ReasonChangeCountExceeded,
		33,
		32,
		"host.aliases",
	)
	apiErr := mutationAdmissionAPIError(limit)
	if apiErr.Status != 400 || apiErr.Code != "invalid_mutation_payload" ||
		apiErr.Message != "invalid mutation payload" ||
		apiErr.Details["field"] != "changes" ||
		apiErr.Details["reason_code"] != "change_count_exceeded" ||
		apiErr.Details["requested_count"] != 33 ||
		apiErr.Details["max_count"] != 32 ||
		apiErr.Details["field_key"] != "host.aliases" {
		t.Fatalf("translated admission failure = %#v", apiErr)
	}

	validConflictClaims := hostidentity.WorkbookConflictClaims{
		RecordID:          uuid.MustParse("00000000-0000-4000-8000-000000000001"),
		ViewSchemaID:      entitycontract.HostsViewSchemaID,
		FieldKey:          "host.display_name",
		CurrentRowVersion: 1,
	}
	decoders := []struct {
		name   string
		decode func(string) *mutationadmission.Failure
	}{
		{name: "create", decode: func(body string) *mutationadmission.Failure {
			_, failure := hostidentity.DecodeCreateRequest(entitycontract.HostsViewSchemaID, strings.NewReader(body))
			return failure
		}},
		{name: "patch", decode: func(body string) *mutationadmission.Failure {
			_, failure := hostidentity.DecodePatchRequest(strings.NewReader(body))
			return failure
		}},
		{name: "clipboard", decode: func(body string) *mutationadmission.Failure {
			_, failure := hostidentity.DecodeClipboardPasteRequest(strings.NewReader(body), entitycontract.HostsViewSchemaID)
			return failure
		}},
		{name: "conflict", decode: func(body string) *mutationadmission.Failure {
			_, failure := hostidentity.DecodeWorkbookConflictResolveRequest(
				strings.NewReader(body),
				"opaque",
				validConflictClaims,
			)
			return failure
		}},
		{name: "merge", decode: func(body string) *mutationadmission.Failure {
			_, failure := merge.DecodeMergeRequest(strings.NewReader(body))
			return failure
		}},
		{name: "mention", decode: func(body string) *mutationadmission.Failure {
			_, failure := mentions.DecodeMentionActionRequest(strings.NewReader(body))
			return failure
		}},
	}
	ambiguousBodies := map[string]string{
		"malformed":        `{`,
		"scalar":           `7`,
		"null":             `null`,
		"duplicate member": `{"member":1,"member":2}`,
		"nested duplicate": `{"member":{"nested":1,"nested":2}}`,
		"trailing value":   `{} {}`,
	}
	for _, decoder := range decoders {
		decoder := decoder
		t.Run(decoder.name, func(t *testing.T) {
			t.Parallel()
			for name, body := range ambiguousBodies {
				failure := decoder.decode(body)
				if failure == nil || failure.ReasonCode() != mutationadmission.ReasonRequestNotObject {
					t.Fatalf("%s body failure = %#v", name, failure)
				}
				if _, ok := failure.Field(); ok {
					t.Fatalf("%s body unexpectedly attributed a field", name)
				}
			}
		})
	}

	defer func() {
		if recover() == nil {
			t.Fatal("unregistered reason did not fail closed")
		}
	}()
	mutationadmission.New("payload", mutationadmission.ReasonCode("unregistered_reason"))
}
