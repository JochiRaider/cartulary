package workbook

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/projections/providercontract"
	"github.com/JochiRaider/cartulary/internal/platform/querypage"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

func TestWorkbookContributionCatalogValidatesEveryActiveQuerySurface_Unit(t *testing.T) {
	if _, err := NewQueryProvider(nil, nil); err == nil {
		t.Fatal("query provider accepted a nil query function")
	}
	descriptors, queryContributions, createContributions, patchContributions, conflictContributions := validCatalogInputs(t)
	actions := validActionContributions()
	catalog, err := NewWorkbookContributionCatalog(catalogInput(
		mustDescriptorSet(t, descriptors),
		queryContributions,
		createContributions,
		patchContributions,
		conflictContributions,
		validActionRequirements(),
		actions,
	))
	if err != nil {
		t.Fatalf("construct valid contribution catalog: %v", err)
	}

	resources := viewschema.ListPublicResources()
	for _, resource := range resources {
		if provider, ok := catalog.QueryFor(resource.ViewSchemaID); !ok || provider == nil {
			t.Fatalf("active surface %s did not resolve exactly once", resource.ViewSchemaID)
		}
	}
	if provider, ok := catalog.QueryFor("cartulary.view.unknown.v1"); ok || provider != nil {
		t.Fatalf("unknown surface unexpectedly resolved: %#v", provider)
	}

	tests := []struct {
		name string
		edit func([]providercontract.ProviderDescriptor, []QueryContribution) ([]providercontract.ProviderDescriptor, []QueryContribution)
		want string
	}{
		{
			name: "duplicate contribution",
			edit: func(descriptors []providercontract.ProviderDescriptor, contributions []QueryContribution) ([]providercontract.ProviderDescriptor, []QueryContribution) {
				return descriptors, append(contributions, contributions[0])
			},
			want: "duplicate workbook query contribution",
		},
		{
			name: "missing contribution",
			edit: func(descriptors []providercontract.ProviderDescriptor, contributions []QueryContribution) ([]providercontract.ProviderDescriptor, []QueryContribution) {
				return descriptors, contributions[1:]
			},
			want: "missing active surface",
		},
		{
			name: "unknown contribution",
			edit: func(descriptors []providercontract.ProviderDescriptor, contributions []QueryContribution) ([]providercontract.ProviderDescriptor, []QueryContribution) {
				contributions[0].ViewSchemaID = "cartulary.view.unknown.v1"
				return descriptors, contributions
			},
			want: "unknown active surface",
		},
		{
			name: "owner mismatch",
			edit: func(descriptors []providercontract.ProviderDescriptor, contributions []QueryContribution) ([]providercontract.ProviderDescriptor, []QueryContribution) {
				contributions[0].SourceOwnerKey = "wrong-owner"
				return descriptors, contributions
			},
			want: "does not match descriptor owner",
		},
		{
			name: "record type mismatch",
			edit: func(descriptors []providercontract.ProviderDescriptor, contributions []QueryContribution) ([]providercontract.ProviderDescriptor, []QueryContribution) {
				contributions[0].SourceRecordTypes = []string{"wrong_record"}
				return descriptors, contributions
			},
			want: "do not match active schema",
		},
		{
			name: "backend capability mismatch",
			edit: func(descriptors []providercontract.ProviderDescriptor, contributions []QueryContribution) ([]providercontract.ProviderDescriptor, []QueryContribution) {
				contributions[0].BackendKind = QueryBackendSourceOwner
				return descriptors, contributions
			},
			want: "does not match descriptor capability backend",
		},
		{
			name: "nil provider",
			edit: func(descriptors []providercontract.ProviderDescriptor, contributions []QueryContribution) ([]providercontract.ProviderDescriptor, []QueryContribution) {
				contributions[0].Provider = nil
				return descriptors, contributions
			},
			want: "has nil provider",
		},
		{
			name: "typed nil provider",
			edit: func(descriptors []providercontract.ProviderDescriptor, contributions []QueryContribution) ([]providercontract.ProviderDescriptor, []QueryContribution) {
				var provider *queryProvider
				contributions[0].Provider = provider
				return descriptors, contributions
			},
			want: "has nil provider",
		},
		{
			name: "descriptor record type mismatch",
			edit: func(descriptors []providercontract.ProviderDescriptor, contributions []QueryContribution) ([]providercontract.ProviderDescriptor, []QueryContribution) {
				descriptors[0].SourceRecordTypes = []string{"wrong_record"}
				return descriptors, contributions
			},
			want: "do not match projection descriptor",
		},
		{
			name: "missing descriptor",
			edit: func(descriptors []providercontract.ProviderDescriptor, contributions []QueryContribution) ([]providercontract.ProviderDescriptor, []QueryContribution) {
				return descriptors[1:], contributions
			},
			want: "has no active projection descriptor",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			testDescriptors := cloneProviderDescriptors(descriptors)
			testContributions := cloneQueryContributions(queryContributions)
			testDescriptors, testContributions = test.edit(testDescriptors, testContributions)
			_, err := NewWorkbookContributionCatalog(catalogInput(
				mustDescriptorSet(t, testDescriptors),
				testContributions,
				createContributions,
				patchContributions,
				conflictContributions,
				validActionRequirements(),
				actions,
			))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("expected error containing %q, got %v", test.want, err)
			}
		})
	}
}

func TestWorkbookContributionCatalogValidatesCreateAndPatchRequirements_Unit(t *testing.T) {
	descriptors, queries, creates, patches, conflicts := validCatalogInputs(t)
	actions := validActionContributions()
	catalog, err := NewWorkbookContributionCatalog(catalogInput(
		mustDescriptorSet(t, descriptors),
		queries,
		creates,
		patches,
		conflicts,
		validActionRequirements(),
		actions,
	))
	if err != nil {
		t.Fatalf("construct valid contribution catalog: %v", err)
	}
	for _, resource := range viewschema.ListPublicResources() {
		schema, _ := viewschema.Lookup(resource.ViewSchemaID)
		provider, registered := catalog.CreateFor(resource.ViewSchemaID)
		if registered != schema.CreateCapable || registered && provider == nil {
			t.Fatalf(
				"create lookup %s: registered=%t provider_nil=%t create_capable=%t",
				resource.ViewSchemaID,
				registered,
				provider == nil,
				schema.CreateCapable,
			)
		}
	}
	for recordType := range expectedPatchSurfaces() {
		if provider, registered := catalog.PatchFor(recordType); !registered || provider == nil {
			t.Fatalf("writable record type %s has no patch provider", recordType)
		}
	}
	for recordType := range expectedConflictSurfaces() {
		if provider, registered := catalog.ConflictFor(recordType); !registered || provider == nil {
			t.Fatalf("conflict-capable record type %s has no conflict provider", recordType)
		}
	}
	requireReadOnlyPatchSurfaces(t, catalog)
	for _, viewSchemaID := range []string{
		"cartulary.view.hosts.v1",
		"cartulary.view.identities.v1",
		"cartulary.view.timeline.v2",
	} {
		if provider, registered := catalog.ClipboardFor(viewSchemaID); !registered || provider == nil {
			t.Fatalf("clipboard surface %s has no provider", viewSchemaID)
		}
	}
	if provider, registered := catalog.BulkFor("cartulary.view.timeline.v2"); !registered || provider == nil {
		t.Fatal("Timeline bulk surface has no provider")
	}
	for _, recordType := range []string{"evidence", "host", "identity", "timeline_event"} {
		if provider, registered := catalog.LinkedNoteFor(recordType); !registered || provider == nil {
			t.Fatalf("linked-note record type %s has no provider", recordType)
		}
	}
	for _, recordType := range []string{"decision", "timeline_event"} {
		if provider, registered := catalog.SupersedeFor(recordType); !registered || provider == nil {
			t.Fatalf("supersede record type %s has no provider", recordType)
		}
	}

	createTests := []struct {
		name string
		edit func([]CreateContribution) []CreateContribution
		want string
	}{
		{
			name: "duplicate",
			edit: func(input []CreateContribution) []CreateContribution {
				return append(input, input[0])
			},
			want: "duplicate workbook create contribution",
		},
		{
			name: "missing",
			edit: func(input []CreateContribution) []CreateContribution {
				return input[1:]
			},
			want: "missing create-capable surface",
		},
		{
			name: "unknown",
			edit: func(input []CreateContribution) []CreateContribution {
				input[0].ViewSchemaID = "cartulary.view.unknown.v1"
				return input
			},
			want: "unknown active surface",
		},
		{
			name: "owner mismatch",
			edit: func(input []CreateContribution) []CreateContribution {
				input[0].SourceOwnerKey = "wrong-owner"
				return input
			},
			want: "does not match descriptor owner",
		},
		{
			name: "record type mismatch",
			edit: func(input []CreateContribution) []CreateContribution {
				input[0].SourceRecordTypes = []string{"wrong_record"}
				return input
			},
			want: "do not match active schema",
		},
		{
			name: "nil provider",
			edit: func(input []CreateContribution) []CreateContribution {
				input[0].Provider = nil
				return input
			},
			want: "has nil provider",
		},
		{
			name: "typed nil provider",
			edit: func(input []CreateContribution) []CreateContribution {
				var provider *neutralCreateProvider[catalogMutationValue]
				input[0].Provider = provider
				return input
			},
			want: "has nil provider",
		},
	}
	for _, test := range createTests {
		t.Run("create/"+test.name, func(t *testing.T) {
			_, err := NewWorkbookContributionCatalog(catalogInput(
				mustDescriptorSet(t, descriptors),
				queries,
				test.edit(cloneCreateContributions(creates)),
				patches,
				conflicts,
				validActionRequirements(),
				actions,
			))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("expected error containing %q, got %v", test.want, err)
			}
		})
	}

	patchTests := []struct {
		name string
		edit func([]PatchContribution) []PatchContribution
		want string
	}{
		{
			name: "duplicate",
			edit: func(input []PatchContribution) []PatchContribution {
				return append(input, input[0])
			},
			want: "duplicate workbook patch contribution",
		},
		{
			name: "missing",
			edit: func(input []PatchContribution) []PatchContribution {
				return input[1:]
			},
			want: "missing writable record type",
		},
		{
			name: "unknown",
			edit: func(input []PatchContribution) []PatchContribution {
				input[0].RecordType = "unknown_record"
				return input
			},
			want: "non-writable record type",
		},
		{
			// A served type whose view declares no writable field takes no
			// provider: its patches are rejected from the schema alone.
			name: "read-only record type",
			edit: func(input []PatchContribution) []PatchContribution {
				return append(input, PatchContribution{
					RecordType: "assessment", ViewSchemaIDs: []string{"cartulary.view.assessments.v1"}, Provider: input[0].Provider,
				})
			},
			want: `non-writable record type "assessment"`,
		},
		{
			name: "surface mismatch",
			edit: func(input []PatchContribution) []PatchContribution {
				input[0].ViewSchemaIDs = []string{"cartulary.view.unknown.v1"}
				return input
			},
			want: "do not match active writable surfaces",
		},
		{
			name: "nil provider",
			edit: func(input []PatchContribution) []PatchContribution {
				input[0].Provider = nil
				return input
			},
			want: "has nil provider",
		},
		{
			name: "typed nil provider",
			edit: func(input []PatchContribution) []PatchContribution {
				var provider *neutralPatchProvider[catalogMutationValue]
				input[0].Provider = provider
				return input
			},
			want: "has nil provider",
		},
	}
	for _, test := range patchTests {
		t.Run("patch/"+test.name, func(t *testing.T) {
			_, err := NewWorkbookContributionCatalog(catalogInput(
				mustDescriptorSet(t, descriptors),
				queries,
				creates,
				test.edit(clonePatchContributions(patches)),
				conflicts,
				validActionRequirements(),
				actions,
			))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("expected error containing %q, got %v", test.want, err)
			}
		})
	}

	conflictTests := []struct {
		name string
		edit func([]ConflictContribution) []ConflictContribution
		want string
	}{
		{
			name: "duplicate",
			edit: func(input []ConflictContribution) []ConflictContribution {
				return append(input, input[0])
			},
			want: "duplicate workbook conflict contribution",
		},
		{
			name: "missing",
			edit: func(input []ConflictContribution) []ConflictContribution {
				return input[1:]
			},
			want: "missing conflict-capable record type",
		},
		{
			name: "unknown",
			edit: func(input []ConflictContribution) []ConflictContribution {
				input[0].RecordType = "unknown_record"
				return input
			},
			want: "non-conflict-capable record type",
		},
		{
			name: "surface mismatch",
			edit: func(input []ConflictContribution) []ConflictContribution {
				input[0].ViewSchemaIDs = []string{"cartulary.view.unknown.v1"}
				return input
			},
			want: "do not match active conflict-capable surfaces",
		},
		{
			name: "nil provider",
			edit: func(input []ConflictContribution) []ConflictContribution {
				input[0].Provider = nil
				return input
			},
			want: "has nil provider",
		},
		{
			name: "typed nil provider",
			edit: func(input []ConflictContribution) []ConflictContribution {
				var provider *neutralConflictProvider[struct{}, catalogMutationValue]
				input[0].Provider = provider
				return input
			},
			want: "has nil provider",
		},
	}
	for _, test := range conflictTests {
		t.Run("conflict/"+test.name, func(t *testing.T) {
			_, err := NewWorkbookContributionCatalog(catalogInput(
				mustDescriptorSet(t, descriptors),
				queries,
				creates,
				patches,
				test.edit(cloneConflictContributions(conflicts)),
				validActionRequirements(),
				actions,
			))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("expected error containing %q, got %v", test.want, err)
			}
		})
	}

	constructActions := func(actionContributions MutationActionContributions) error {
		_, err := NewWorkbookContributionCatalog(catalogInput(
			mustDescriptorSet(t, descriptors),
			queries,
			creates,
			patches,
			conflicts,
			validActionRequirements(),
			actionContributions,
		))
		return err
	}
	actionTests := []struct {
		name string
		edit func(*MutationActionContributions)
		want string
	}{
		{
			name: "clipboard missing",
			edit: func(input *MutationActionContributions) { input.Clipboard = input.Clipboard[1:] },
			want: "clipboard contribution missing required surface",
		},
		{
			name: "clipboard duplicate",
			edit: func(input *MutationActionContributions) {
				input.Clipboard = append(input.Clipboard, input.Clipboard[0])
			},
			want: "duplicate workbook clipboard contribution",
		},
		{
			name: "clipboard cross-surface",
			edit: func(input *MutationActionContributions) {
				input.Clipboard[0].ViewSchemaID = "cartulary.view.evidence.v1"
			},
			want: "clipboard contribution references unsupported surface",
		},
		{
			name: "clipboard typed nil",
			edit: func(input *MutationActionContributions) {
				var provider *clipboardProvider[catalogMutationValue]
				input.Clipboard[0].Provider = provider
			},
			want: "clipboard contribution \"cartulary.view.hosts.v1\" has nil provider",
		},
		{
			name: "bulk missing",
			edit: func(input *MutationActionContributions) { input.Bulk = nil },
			want: "bulk contribution missing required surface",
		},
		{
			name: "bulk typed nil",
			edit: func(input *MutationActionContributions) {
				var provider *bulkProvider[catalogMutationValue]
				input.Bulk[0].Provider = provider
			},
			want: "bulk contribution \"cartulary.view.timeline.v2\" has nil provider",
		},
		{
			name: "linked-note missing",
			edit: func(input *MutationActionContributions) { input.LinkedNote = input.LinkedNote[1:] },
			want: "linked-note contribution missing required record type",
		},
		{
			name: "linked-note unknown record type",
			edit: func(input *MutationActionContributions) { input.LinkedNote[0].RecordType = "assessment" },
			want: "linked-note contribution references unsupported record type",
		},
		{
			name: "supersede missing",
			edit: func(input *MutationActionContributions) { input.Supersede = input.Supersede[1:] },
			want: "supersede contribution missing required record type",
		},
		{
			name: "supersede unknown record type",
			edit: func(input *MutationActionContributions) { input.Supersede[0].RecordType = "task_request" },
			want: "supersede contribution references unsupported record type",
		},
	}
	for _, test := range actionTests {
		t.Run("action/"+test.name, func(t *testing.T) {
			actions := validActionContributions()
			test.edit(&actions)
			err := constructActions(actions)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("expected error containing %q, got %v", test.want, err)
			}
		})
	}

	requirementTests := []struct {
		name string
		edit func(*ActionCapabilityRequirements)
		want string
	}{
		{
			name: "duplicate clipboard requirement",
			edit: func(input *ActionCapabilityRequirements) {
				input.ClipboardViewSchemaIDs = append(input.ClipboardViewSchemaIDs, input.ClipboardViewSchemaIDs[0])
			},
			want: "duplicate workbook clipboard capability requirement",
		},
		{
			name: "unknown bulk surface",
			edit: func(input *ActionCapabilityRequirements) {
				input.BulkViewSchemaIDs = []string{"cartulary.view.unknown.v1"}
			},
			want: "bulk capability requirement references unknown surface",
		},
		{
			name: "empty linked-note key",
			edit: func(input *ActionCapabilityRequirements) {
				input.LinkedNoteRecordTypes = append(input.LinkedNoteRecordTypes, "")
			},
			want: "linked-note capability requirement has empty key",
		},
	}
	for _, test := range requirementTests {
		t.Run("requirements/"+test.name, func(t *testing.T) {
			requirements := validActionRequirements()
			test.edit(&requirements)
			_, err := NewWorkbookContributionCatalog(catalogInput(
				mustDescriptorSet(t, descriptors), queries, creates, patches, conflicts,
				requirements, validActionContributions(),
			))
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("expected error containing %q, got %v", test.want, err)
			}
		})
	}

	t.Run("catalog input collections are copied", func(t *testing.T) {
		requirements := validActionRequirements()
		actions := validActionContributions()
		input := catalogInput(
			mustDescriptorSet(t, descriptors),
			cloneQueryContributions(queries),
			cloneCreateContributions(creates),
			clonePatchContributions(patches),
			cloneConflictContributions(conflicts),
			requirements, actions,
		)
		queryID := input.Queries[0].ViewSchemaID
		createID := input.Creates[0].ViewSchemaID
		patchType := input.Patches[0].RecordType
		conflictType := input.Conflicts[0].RecordType
		clipboardID := input.Actions.Clipboard[0].ViewSchemaID
		catalog, err := NewWorkbookContributionCatalog(input)
		if err != nil {
			t.Fatalf("construct catalog: %v", err)
		}
		input.Queries[0].ViewSchemaID = "cartulary.view.unknown.v1"
		input.Queries[0].SourceRecordTypes[0] = "unknown_record"
		input.Creates[0].ViewSchemaID = "cartulary.view.unknown.v1"
		input.Creates[0].SourceRecordTypes[0] = "unknown_record"
		input.Patches[0].RecordType = "unknown_record"
		input.Patches[0].ViewSchemaIDs[0] = "cartulary.view.unknown.v1"
		input.Conflicts[0].RecordType = "unknown_record"
		input.Conflicts[0].ViewSchemaIDs[0] = "cartulary.view.unknown.v1"
		input.ActionRequirements.ClipboardViewSchemaIDs[0] = "cartulary.view.unknown.v1"
		input.Actions.Clipboard[0].ViewSchemaID = "cartulary.view.unknown.v1"
		if _, ok := catalog.QueryFor(queryID); !ok {
			t.Fatal("catalog retained caller-owned query input")
		}
		if _, ok := catalog.CreateFor(createID); !ok {
			t.Fatal("catalog retained caller-owned create input")
		}
		if _, ok := catalog.PatchFor(patchType); !ok {
			t.Fatal("catalog retained caller-owned patch input")
		}
		if _, ok := catalog.ConflictFor(conflictType); !ok {
			t.Fatal("catalog retained caller-owned conflict input")
		}
		if _, ok := catalog.ClipboardFor(clipboardID); !ok {
			t.Fatal("catalog retained caller-owned action input")
		}
	})

	t.Run("typed mutation providers reject incomplete construction", func(t *testing.T) {
		assertMutationProviderConstructorsRejectNil(t)
	})

	t.Run("typed mutation decoders enforce exclusive states", func(t *testing.T) {
		assertMutationDecoderStates(t)
	})

	t.Run("zero mutation operations fail without effects", func(t *testing.T) {
		assertZeroMutationOperations(t)
	})

	t.Run("mutation outcome is exclusive and details are copied", func(t *testing.T) {
		if err := (MutationOutcome{}).Validate(); err == nil {
			t.Fatal("empty mutation outcome was accepted")
		}
		if err := (MutationOutcome{result: &MutationResult{}, failure: IncidentClosedFailure()}).Validate(); err == nil {
			t.Fatal("mutation outcome containing both result and failure was accepted")
		}
		if err := SuccessfulRowMutation(MutationResult{StatusCode: 200, Payload: map[string]any{"row": map[string]any{}}}).Validate(); err != nil {
			t.Fatalf("successful mutation outcome: %v", err)
		}
		if err := SuccessfulRowMutation(MutationResult{
			StatusCode: 200,
			Payload:    map[string]any{"row": map[string]any{}, "unsafe_owner_payload": "secret"},
		}).Validate(); err == nil {
			t.Fatal("mutation outcome accepted an arbitrary outer response field")
		}
		linked := MutationResult{StatusCode: 201, Payload: map[string]any{
			"view_schema_id": "cartulary.view.lesson.v1", "change_set_id": "change",
			"row": map[string]any{}, "source_record_id": "source", "link_type": "references_artifact",
		}}
		if err := SuccessfulSourceLinkedRowMutation(linked).Validate(); err != nil {
			t.Fatalf("complete source-linked row receipt rejected: %v", err)
		}
		if err := SuccessfulRowMutation(linked).Validate(); err == nil {
			t.Fatal("ordinary row outcome accepted undeclared association fields")
		}
		for key := range linked.Payload {
			value := linked.Payload[key]
			delete(linked.Payload, key)
			if err := SuccessfulSourceLinkedRowMutation(linked).Validate(); err == nil {
				t.Fatalf("source-linked receipt accepted without %s", key)
			}
			linked.Payload[key] = value
		}
		guards := []string{"first"}
		failure := IllegalTransitionFailure("open", "closed", "guard_failed", guards)
		guards[0] = "mutated"
		apiErr := mutationFailureAPIError(failure)
		if got := apiErr.Details["violated_guards"]; !reflect.DeepEqual(got, []string{"first"}) {
			t.Fatalf("failure retained caller-owned guards: %v", got)
		}
		// REQ-01-231: matrix-only rejections keep a present, empty guard array.
		unguarded := mutationFailureAPIError(IllegalTransitionFailure("superseded", "enriched", "transition_not_allowed", nil))
		encoded, err := json.Marshal(unguarded.Details)
		if guards, ok := unguarded.Details["violated_guards"].([]string); !ok || guards == nil || len(guards) != 0 || err != nil || !strings.Contains(string(encoded), `"violated_guards":[]`) {
			t.Fatalf("unguarded illegal transition details = %s (%v)", encoded, err)
		}
		apiErr = internalAPIError(errors.New("secret upstream detail"))
		if apiErr.Code != "internal_error" || apiErr.Message != "internal_error" || strings.Contains(apiErr.Message, "secret") {
			t.Fatalf("unexpected failure was not content-safe: %#v", apiErr)
		}
	})

	t.Run("safe failure vocabulary has stable public mappings", func(t *testing.T) {
		recordID := mustUUIDForCatalogTest(t, "00000000-0000-0000-0000-000000000123")
		sameFieldFailure, err := SameFieldConflictFailure(SameFieldConflictInput{
			ConflictToken: "opaque-token", RecordID: recordID, FieldKey: "timeline.summary",
			ConflictResolutionClass: SameFieldConflictTextCompareMerge,
			BaseRowVersion:          1, CurrentRowVersion: 2,
			ClientValue: "client", ServerValue: "server",
			BaseValue:       OptionalConflictValue{Present: true, Value: "base"},
			ServerUpdatedBy: recordID, ServerUpdatedAt: time.Date(2026, 8, 20, 12, 0, 0, 0, time.UTC),
		})
		if err != nil {
			t.Fatalf("same-field failure: %v", err)
		}
		conflictAPIError := mutationFailureAPIError(sameFieldFailure)
		conflictObject, ok := conflictAPIError.Conflict.(map[string]any)
		if !ok {
			t.Fatalf("same-field conflict has unexpected type: %#v", conflictAPIError.Conflict)
		}
		for _, key := range []string{
			"conflict_token", "record_id", "field_key", "conflict_resolution_class",
			"base_row_version", "current_row_version", "client_value", "server_value",
			"base_value", "server_updated_by", "server_updated_at",
		} {
			if _, ok := conflictObject[key]; !ok {
				t.Fatalf("same-field conflict omitted %q: %#v", key, conflictAPIError.Conflict)
			}
		}
		if _, ok := conflictObject["view_schema_id"]; ok {
			t.Fatalf("same-field conflict exposed non-contractual view_schema_id: %#v", conflictAPIError.Conflict)
		}
		tests := []struct {
			name      string
			failure   *MutationFailure
			status    int
			code      string
			retryable bool
		}{
			{name: "invalid payload", failure: InvalidPayloadFailure("field", mutationreason.InvalidValue), status: 400, code: "invalid_mutation_payload"},
			{name: "client transaction", failure: ClientTxnConflictFailure("txn"), status: 409, code: "client_txn_conflict"},
			{name: "incident closed", failure: IncidentClosedFailure(), status: 409, code: "incident_closed"},
			{name: "concealed target", failure: TargetNotFoundFailure(), status: 404, code: "incident_not_found"},
			{name: "deleted", failure: RecordDeletedFailure(), status: 409, code: "record_deleted_use_restore"},
			{name: "row version", failure: RowVersionConflictFailure(recordID, 1, 2), status: 409, code: "row_version_conflict"},
			{name: "same field", failure: sameFieldFailure, status: 409, code: "same_field_conflict"},
			{name: "no change", failure: NoEffectiveChangeFailure("changes"), status: 400, code: "invalid_mutation_payload"},
			{name: "transition", failure: IllegalTransitionFailure("open", "closed", "guard", []string{"required"}), status: 409, code: "illegal_transition"},
			{name: "entity match", failure: EntityMatchConflictFailure("host", "hostname", []uuid.UUID{recordID}), status: 409, code: "entity_match_conflict"},
			{name: "Evidence attach", failure: EvidenceAttachFailure("blob_not_visible"), status: 409, code: "evidence_attach_rejected"},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				apiErr := mutationFailureAPIError(test.failure)
				if apiErr.Status != test.status || apiErr.Code != test.code || apiErr.Retryable != test.retryable {
					t.Fatalf("mapping = %#v, want status=%d code=%s retryable=%t", apiErr, test.status, test.code, test.retryable)
				}
			})
		}
	})

	t.Run("same-field conflict details are closed immutable and class-aware", func(t *testing.T) {
		recordID := mustUUIDForCatalogTest(t, "00000000-0000-0000-0000-000000000123")
		actorID := mustUUIDForCatalogTest(t, "00000000-0000-0000-0000-000000000456")
		updatedAt := time.Date(2026, 8, 20, 12, 0, 0, 123, time.FixedZone("source", -4*60*60))
		item := map[string]any{"item_ref": "tag:one", "item_kind": "tag", "display_text": "one"}
		collection := map[string]any{
			"kind": "collection_value_v1", "ordered": false, "items": []any{item},
		}
		failure, err := SameFieldConflictFailure(SameFieldConflictInput{
			ConflictToken: "opaque-token", RecordID: recordID, FieldKey: "timeline.tags",
			ConflictResolutionClass: SameFieldConflictCollectionReview,
			BaseRowVersion:          1, CurrentRowVersion: 2,
			ClientValue: collection, ServerValue: collection,
			BaseValue:       OptionalConflictValue{Present: true, Value: collection},
			ServerUpdatedBy: actorID, ServerUpdatedAt: updatedAt,
		})
		if err != nil {
			t.Fatalf("collection same-field failure: %v", err)
		}
		item["display_text"] = "mutated"
		collection["ordered"] = true
		apiErr := mutationFailureAPIError(failure)
		conflictObject := apiErr.Conflict.(map[string]any)
		clientValue := conflictObject["client_value"].(map[string]any)
		clientItems := clientValue["items"].([]any)
		if clientValue["ordered"] != false || clientItems[0].(map[string]any)["display_text"] != "one" {
			t.Fatalf("same-field failure retained caller-owned values: %#v", clientValue)
		}
		if conflictObject["server_updated_at"] != updatedAt.UTC().Format(time.RFC3339Nano) {
			t.Fatalf("same-field timestamp was not canonical UTC: %#v", apiErr.Conflict)
		}

		atomic, err := SameFieldConflictFailure(SameFieldConflictInput{
			ConflictToken: "opaque-token", RecordID: recordID, FieldKey: "artifact.status",
			ConflictResolutionClass: SameFieldConflictAtomicReplace,
			BaseRowVersion:          2, CurrentRowVersion: 3,
			ClientValue: "client", ServerValue: "server",
			ServerUpdatedBy: actorID, ServerUpdatedAt: updatedAt,
		})
		if err != nil {
			t.Fatalf("atomic same-field failure: %v", err)
		}
		atomicConflict := mutationFailureAPIError(atomic).Conflict.(map[string]any)
		if _, ok := atomicConflict["base_value"]; ok {
			t.Fatal("atomic same-field conflict invented an omitted base value")
		}

		validText := SameFieldConflictInput{
			ConflictToken: "opaque-token", RecordID: recordID, FieldKey: "timeline.summary",
			ConflictResolutionClass: SameFieldConflictTextCompareMerge,
			BaseRowVersion:          1, CurrentRowVersion: 2,
			ClientValue: "client", ServerValue: "server",
			BaseValue:       OptionalConflictValue{Present: true, Value: "base"},
			ServerUpdatedBy: actorID, ServerUpdatedAt: updatedAt,
			SuggestedMergedValue: OptionalConflictValue{Present: true, Value: nil},
		}
		withNullSuggestion, err := SameFieldConflictFailure(validText)
		if err != nil {
			t.Fatalf("text same-field failure: %v", err)
		}
		textConflict := mutationFailureAPIError(withNullSuggestion).Conflict.(map[string]any)
		if suggestion, ok := textConflict["suggested_merged_value"]; !ok || suggestion != nil {
			t.Fatalf("explicit null suggestion was not preserved: %#v", suggestion)
		}

		invalidInputs := []struct {
			name  string
			input SameFieldConflictInput
		}{
			{name: "empty token", input: func() SameFieldConflictInput { value := validText; value.ConflictToken = ""; return value }()},
			{name: "nil record", input: func() SameFieldConflictInput { value := validText; value.RecordID = uuid.Nil; return value }()},
			{name: "invalid window", input: func() SameFieldConflictInput { value := validText; value.CurrentRowVersion = 1; return value }()},
			{name: "nil actor", input: func() SameFieldConflictInput { value := validText; value.ServerUpdatedBy = uuid.Nil; return value }()},
			{name: "zero time", input: func() SameFieldConflictInput { value := validText; value.ServerUpdatedAt = time.Time{}; return value }()},
			{name: "unknown class", input: func() SameFieldConflictInput {
				value := validText
				value.ConflictResolutionClass = "future"
				return value
			}()},
			{name: "missing merge base", input: func() SameFieldConflictInput {
				value := validText
				value.BaseValue = OptionalConflictValue{}
				return value
			}()},
			{name: "non-text value", input: func() SameFieldConflictInput { value := validText; value.ClientValue = 7; return value }()},
			{name: "invalid JSON value", input: func() SameFieldConflictInput { value := validText; value.ClientValue = make(chan int); return value }()},
			{name: "suggestion on atomic", input: func() SameFieldConflictInput {
				value := validText
				value.ConflictResolutionClass = SameFieldConflictAtomicReplace
				return value
			}()},
			{name: "invalid collection", input: func() SameFieldConflictInput {
				value := validText
				value.ConflictResolutionClass = SameFieldConflictCollectionReview
				value.ClientValue = map[string]any{"kind": "collection_value_v1"}
				value.ServerValue = value.ClientValue
				value.BaseValue = OptionalConflictValue{Present: true, Value: value.ClientValue}
				value.SuggestedMergedValue = OptionalConflictValue{}
				return value
			}()},
		}
		for _, test := range invalidInputs {
			t.Run(test.name, func(t *testing.T) {
				if failure, err := SameFieldConflictFailure(test.input); err == nil || failure != nil {
					t.Fatalf("invalid same-field input accepted: failure=%#v err=%v", failure, err)
				}
			})
		}

		_, internalErr := resolveMutationOutcome(MutationOutcome{}, errors.New("secret malformed owner conflict"))
		if internalErr == nil || internalErr.Code != "internal_error" || internalErr.Message != "internal_error" {
			t.Fatalf("malformed owner conflict was not content-safe: %#v", internalErr)
		}
	})

	t.Run("decoder operations and outcomes fail closed", func(t *testing.T) {
		if apiErr := decodeMutationAPIError(false, nil, nil); apiErr == nil || apiErr.Code != "internal_error" {
			t.Fatalf("missing operation was not rejected: %#v", apiErr)
		}
		if apiErr := decodeMutationAPIError(true, InvalidPayloadFailure("field", mutationreason.InvalidValue), nil); apiErr == nil || apiErr.Code != "internal_error" {
			t.Fatalf("operation plus failure was not rejected: %#v", apiErr)
		}
		if _, apiErr := resolveMutationOutcome(MutationOutcome{}, errors.New("secret provider failure")); apiErr == nil || apiErr.Message != "internal_error" {
			t.Fatalf("unexpected provider error was not content-safe: %#v", apiErr)
		}
	})
}

type catalogMutationValue struct {
	viewSchemaID string
}

func assertMutationProviderConstructorsRejectNil(t testing.TB) {
	t.Helper()
	decode := func(map[string]json.RawMessage) (*catalogMutationValue, bool, *MutationFailure, error) {
		return &catalogMutationValue{viewSchemaID: "cartulary.view.timeline.v2"}, true, nil, nil
	}
	admitToken := func(string, ConflictClaims) (struct{}, *MutationFailure) { return struct{}{}, nil }
	conflictDecode := func(map[string]json.RawMessage, struct{}) (*catalogMutationValue, bool, *MutationFailure, error) {
		return &catalogMutationValue{}, true, nil, nil
	}
	rowOutcome := func() MutationOutcome {
		return SuccessfulRowMutation(MutationResult{StatusCode: 200, Payload: map[string]any{"row": map[string]any{}}})
	}
	createExecute := func(context.Context, CreateCommand, *catalogMutationValue) (MutationOutcome, error) {
		return rowOutcome(), nil
	}
	patchExecute := func(context.Context, PatchCommand, *catalogMutationValue) (MutationOutcome, error) {
		return rowOutcome(), nil
	}
	conflictExecute := func(context.Context, ConflictCommand, *catalogMutationValue) (MutationOutcome, error) {
		return rowOutcome(), nil
	}
	clipboardExecute := func(context.Context, ClipboardCommand, *catalogMutationValue) (MutationOutcome, error) {
		return rowOutcome(), nil
	}
	bulkExecute := func(context.Context, BulkCommand, *catalogMutationValue) (MutationOutcome, error) {
		return rowOutcome(), nil
	}
	linkedNoteExecute := func(context.Context, LinkedNoteCommand, *catalogMutationValue) (MutationOutcome, error) {
		return rowOutcome(), nil
	}
	supersedeExecute := func(context.Context, SupersedeCommand, *catalogMutationValue) (MutationOutcome, error) {
		return rowOutcome(), nil
	}

	checks := []struct {
		name string
		err  error
	}{
		{name: "create decoder", err: constructorError(NewCreateProvider[*catalogMutationValue](nil, createExecute))},
		{name: "create executor", err: constructorError(NewCreateProvider[*catalogMutationValue](decode, nil))},
		{name: "patch decoder", err: constructorError(NewPatchProvider[*catalogMutationValue](nil, func(value *catalogMutationValue) string { return value.viewSchemaID }, patchExecute))},
		{name: "patch metadata", err: constructorError(NewPatchProvider[*catalogMutationValue](decode, nil, patchExecute))},
		{name: "patch executor", err: constructorError(NewPatchProvider[*catalogMutationValue](decode, func(value *catalogMutationValue) string { return value.viewSchemaID }, nil))},
		{name: "conflict token admission", err: constructorError(NewConflictProvider[struct{}, *catalogMutationValue](nil, conflictDecode, conflictExecute))},
		{name: "conflict decoder", err: constructorError(NewConflictProvider[struct{}, *catalogMutationValue](admitToken, nil, conflictExecute))},
		{name: "conflict executor", err: constructorError(NewConflictProvider[struct{}, *catalogMutationValue](admitToken, conflictDecode, nil))},
		{name: "clipboard decoder", err: constructorError(NewClipboardProvider[*catalogMutationValue](nil, clipboardExecute))},
		{name: "clipboard executor", err: constructorError(NewClipboardProvider[*catalogMutationValue](decode, nil))},
		{name: "bulk decoder", err: constructorError(NewBulkProvider[*catalogMutationValue](nil, bulkExecute))},
		{name: "bulk executor", err: constructorError(NewBulkProvider[*catalogMutationValue](decode, nil))},
		{name: "linked-note decoder", err: constructorError(NewLinkedNoteProvider[*catalogMutationValue](nil, linkedNoteExecute))},
		{name: "linked-note executor", err: constructorError(NewLinkedNoteProvider[*catalogMutationValue](decode, nil))},
		{name: "supersede decoder", err: constructorError(NewSupersedeProvider[*catalogMutationValue](nil, supersedeExecute))},
		{name: "supersede executor", err: constructorError(NewSupersedeProvider[*catalogMutationValue](decode, nil))},
	}
	for _, check := range checks {
		if check.err == nil {
			t.Errorf("%s was accepted", check.name)
		}
	}
}

func constructorError(_ any, err error) error { return err }

type catalogDecoderState struct {
	value   *catalogMutationValue
	present bool
	failure *MutationFailure
	err     error
}

func assertMutationDecoderStates(t *testing.T) {
	t.Helper()
	safeFailure := InvalidPayloadFailure("field", mutationreason.InvalidValue)
	internalErr := errors.New("secret decoder detail")
	tests := []struct {
		name        string
		state       catalogDecoderState
		wantPresent bool
		wantFailure bool
		wantError   bool
	}{
		{name: "value", state: catalogDecoderState{value: &catalogMutationValue{viewSchemaID: "cartulary.view.timeline.v2"}, present: true}, wantPresent: true},
		{name: "safe failure", state: catalogDecoderState{failure: safeFailure}, wantFailure: true},
		{name: "missing", state: catalogDecoderState{}, wantError: true},
		{name: "typed nil", state: catalogDecoderState{present: true}, wantError: true},
		{name: "value and failure", state: catalogDecoderState{value: &catalogMutationValue{}, present: true, failure: safeFailure}, wantError: true},
		{name: "value and error", state: catalogDecoderState{value: &catalogMutationValue{}, present: true, err: internalErr}, wantError: true},
		{name: "failure and error", state: catalogDecoderState{failure: safeFailure, err: internalErr}, wantError: true},
	}
	for _, family := range []string{"create", "patch", "conflict", "clipboard", "bulk", "linked-note", "supersede"} {
		for _, test := range tests {
			t.Run(family+"/"+test.name, func(t *testing.T) {
				present, failure, err := decodeCatalogMutationFamily(t, family, test.state)
				if present != test.wantPresent || (failure != nil) != test.wantFailure || (err != nil) != test.wantError {
					t.Fatalf("state mismatch: present=%t failure=%#v err=%v", present, failure, err)
				}
				if test.wantFailure && failure != safeFailure {
					t.Fatalf("safe failure identity changed: got %#v want %#v", failure, safeFailure)
				}
			})
		}
	}
}

func decodeCatalogMutationFamily(t testing.TB, family string, state catalogDecoderState) (bool, *MutationFailure, error) {
	t.Helper()
	decode := func(map[string]json.RawMessage) (*catalogMutationValue, bool, *MutationFailure, error) {
		return state.value, state.present, state.failure, state.err
	}
	admitToken := func(string, ConflictClaims) (struct{}, *MutationFailure) { return struct{}{}, nil }
	conflictDecode := func(map[string]json.RawMessage, struct{}) (*catalogMutationValue, bool, *MutationFailure, error) {
		return state.value, state.present, state.failure, state.err
	}
	rowExecute := func(context.Context, CreateCommand, *catalogMutationValue) (MutationOutcome, error) {
		return MutationOutcome{}, nil
	}
	switch family {
	case "create":
		provider, _ := NewCreateProvider(decode, rowExecute)
		operation, failure, err := provider.DecodeCreate(map[string]json.RawMessage{})
		return operation.execute != nil, failure, err
	case "patch":
		provider, _ := NewPatchProvider(decode, func(value *catalogMutationValue) string { return value.viewSchemaID }, func(context.Context, PatchCommand, *catalogMutationValue) (MutationOutcome, error) {
			return MutationOutcome{}, nil
		})
		operation, failure, err := provider.DecodePatch(map[string]json.RawMessage{})
		if operation.execute != nil && operation.AdmittedViewSchemaID() != state.value.viewSchemaID {
			t.Fatalf("patch admitted schema mismatch: %q", operation.AdmittedViewSchemaID())
		}
		return operation.execute != nil, failure, err
	case "conflict":
		provider, _ := NewConflictProvider(admitToken, conflictDecode, func(context.Context, ConflictCommand, *catalogMutationValue) (MutationOutcome, error) {
			return MutationOutcome{}, nil
		})
		decoder, failure := provider.AdmitConflictToken("token", ConflictClaims{})
		if failure != nil {
			t.Fatalf("conflict token admission failed: %#v", failure)
		}
		operation, failure, err := decoder.DecodeConflict(map[string]json.RawMessage{})
		return operation.execute != nil, failure, err
	case "clipboard":
		provider, _ := NewClipboardProvider(decode, func(context.Context, ClipboardCommand, *catalogMutationValue) (MutationOutcome, error) {
			return MutationOutcome{}, nil
		})
		operation, failure, err := provider.DecodeClipboard(map[string]json.RawMessage{})
		return operation.execute != nil, failure, err
	case "bulk":
		provider, _ := NewBulkProvider(decode, func(context.Context, BulkCommand, *catalogMutationValue) (MutationOutcome, error) {
			return MutationOutcome{}, nil
		})
		operation, failure, err := provider.DecodeBulk(map[string]json.RawMessage{})
		return operation.execute != nil, failure, err
	case "linked-note":
		provider, _ := NewLinkedNoteProvider(decode, func(context.Context, LinkedNoteCommand, *catalogMutationValue) (MutationOutcome, error) {
			return MutationOutcome{}, nil
		})
		operation, failure, err := provider.DecodeLinkedNote(map[string]json.RawMessage{})
		return operation.execute != nil, failure, err
	case "supersede":
		provider, _ := NewSupersedeProvider(decode, func(context.Context, SupersedeCommand, *catalogMutationValue) (MutationOutcome, error) {
			return MutationOutcome{}, nil
		})
		operation, failure, err := provider.DecodeSupersede(map[string]json.RawMessage{})
		return operation.execute != nil, failure, err
	default:
		t.Fatalf("unknown mutation family %q", family)
		return false, nil, nil
	}
}

func assertZeroMutationOperations(t testing.TB) {
	t.Helper()
	checks := []struct {
		name string
		err  error
	}{
		{name: "create", err: operationError((CreateOperation{}).Execute(context.Background(), CreateCommand{}))},
		{name: "patch", err: operationError((PatchOperation{}).Execute(context.Background(), PatchCommand{}))},
		{name: "conflict", err: operationError((ConflictOperation{}).Execute(context.Background(), ConflictCommand{}))},
		{name: "clipboard", err: operationError((ClipboardOperation{}).Execute(context.Background(), ClipboardCommand{}))},
		{name: "bulk", err: operationError((BulkOperation{}).Execute(context.Background(), BulkCommand{}))},
		{name: "linked-note", err: operationError((LinkedNoteOperation{}).Execute(context.Background(), LinkedNoteCommand{}))},
		{name: "supersede", err: operationError((SupersedeOperation{}).Execute(context.Background(), SupersedeCommand{}))},
	}
	for _, check := range checks {
		if check.err == nil || !strings.Contains(check.err.Error(), "not initialized") {
			t.Errorf("zero %s operation returned %v", check.name, check.err)
		}
	}
}

func operationError(_ MutationOutcome, err error) error {
	return err
}

func mustUUIDForCatalogTest(t testing.TB, raw string) uuid.UUID {
	t.Helper()
	value, err := uuid.Parse(raw)
	if err != nil {
		t.Fatalf("parse UUID: %v", err)
	}
	return value
}

func catalogInput(
	descriptors providercontract.DescriptorSet,
	queries []QueryContribution,
	creates []CreateContribution,
	patches []PatchContribution,
	conflicts []ConflictContribution,
	actionRequirements ActionCapabilityRequirements,
	actions MutationActionContributions,
) ContributionCatalogInput {
	return ContributionCatalogInput{
		ProjectionDescriptors: descriptors,
		Queries:               queries,
		Creates:               creates,
		Patches:               patches,
		Conflicts:             conflicts,
		ActionRequirements:    actionRequirements,
		Actions:               actions,
	}
}

func validCatalogInputs(t testing.TB) (
	[]providercontract.ProviderDescriptor,
	[]QueryContribution,
	[]CreateContribution,
	[]PatchContribution,
	[]ConflictContribution,
) {
	t.Helper()
	resources := viewschema.ListPublicResources()
	descriptors := make([]providercontract.ProviderDescriptor, 0, len(resources))
	contributions := make([]QueryContribution, 0, len(resources))
	creates := make([]CreateContribution, 0, len(resources))
	createProvider, err := NewCreateProvider(
		func(map[string]json.RawMessage) (catalogMutationValue, bool, *MutationFailure, error) {
			return catalogMutationValue{}, true, nil, nil
		},
		func(context.Context, CreateCommand, catalogMutationValue) (MutationOutcome, error) {
			return SuccessfulRowMutation(MutationResult{StatusCode: 200, Payload: map[string]any{"row": map[string]any{}}}), nil
		},
	)
	if err != nil {
		t.Fatalf("construct catalog create provider: %v", err)
	}
	for _, resource := range resources {
		ownerKey := "owner:" + resource.ViewSchemaID
		descriptors = append(descriptors, providercontract.ProviderDescriptor{
			SchemaVersion:                providercontract.DescriptorSchemaVersion,
			Status:                       providercontract.ProviderStatusActive,
			ProviderID:                   "provider:" + resource.ViewSchemaID,
			SourceOwnerModule:            ownerKey,
			ViewSchemaIDs:                []string{resource.ViewSchemaID},
			SourceRecordTypes:            append([]string(nil), resource.SourceRecordTypes...),
			SourceAuthorityModules:       []string{ownerKey},
			ProjectionTableIDs:           []string{"test:" + resource.ViewSchemaID},
			ProjectionStorageOwnerModule: "projections",
			Capabilities:                 providercontract.ProviderCapabilities{Query: true},
			RestoreRebuild:               providercontract.RestoreRebuildNonparticipating,
			FacadePackages:               []string{"internal/modules/workbook"},
		})
		queryProvider, err := NewQueryProvider(
			func(context.Context, QueryCommand) (querypage.Result, error) {
				return querypage.Result{}, nil
			},
			func(context.Context, LocateCommand) (querypage.Location, error) {
				return querypage.Location{Outcome: "unavailable"}, nil
			},
		)
		if err != nil {
			t.Fatalf("construct query provider for %s: %v", resource.ViewSchemaID, err)
		}
		contributions = append(contributions, QueryContribution{
			ViewSchemaID:      resource.ViewSchemaID,
			SourceOwnerKey:    ownerKey,
			SourceRecordTypes: append([]string(nil), resource.SourceRecordTypes...),
			BackendKind:       QueryBackendProjection,
			Provider:          queryProvider,
		})
		schema, _ := viewschema.Lookup(resource.ViewSchemaID)
		if schema.CreateCapable {
			creates = append(creates, CreateContribution{
				ViewSchemaID:      resource.ViewSchemaID,
				SourceOwnerKey:    ownerKey,
				SourceRecordTypes: append([]string(nil), resource.SourceRecordTypes...),
				Provider:          createProvider,
			})
		}
	}
	patchProvider, err := NewPatchProvider(
		func(map[string]json.RawMessage) (catalogMutationValue, bool, *MutationFailure, error) {
			return catalogMutationValue{viewSchemaID: "cartulary.view.timeline.v2"}, true, nil, nil
		},
		func(value catalogMutationValue) string { return value.viewSchemaID },
		func(context.Context, PatchCommand, catalogMutationValue) (MutationOutcome, error) {
			return SuccessfulRowMutation(MutationResult{StatusCode: 200, Payload: map[string]any{"row": map[string]any{}}}), nil
		},
	)
	if err != nil {
		t.Fatalf("construct catalog patch provider: %v", err)
	}
	conflictProvider, err := NewConflictProvider(
		func(string, ConflictClaims) (struct{}, *MutationFailure) { return struct{}{}, nil },
		func(map[string]json.RawMessage, struct{}) (catalogMutationValue, bool, *MutationFailure, error) {
			return catalogMutationValue{}, true, nil, nil
		},
		func(context.Context, ConflictCommand, catalogMutationValue) (MutationOutcome, error) {
			return SuccessfulRowMutation(MutationResult{StatusCode: 200, Payload: map[string]any{"row": map[string]any{}}}), nil
		},
	)
	if err != nil {
		t.Fatalf("construct catalog conflict provider: %v", err)
	}
	patches := make([]PatchContribution, 0, len(expectedPatchSurfaces()))
	for recordType, viewSchemaIDs := range expectedPatchSurfaces() {
		patches = append(patches, PatchContribution{
			RecordType:    recordType,
			ViewSchemaIDs: append([]string(nil), viewSchemaIDs...),
			Provider:      patchProvider,
		})
	}
	conflicts := make([]ConflictContribution, 0, len(expectedConflictSurfaces()))
	for recordType, viewSchemaIDs := range expectedConflictSurfaces() {
		conflicts = append(conflicts, ConflictContribution{
			RecordType:    recordType,
			ViewSchemaIDs: append([]string(nil), viewSchemaIDs...),
			Provider:      conflictProvider,
		})
	}
	return descriptors, contributions, creates, patches, conflicts
}

func validActionContributions() MutationActionContributions {
	batchResult := MutationResult{StatusCode: 200, Payload: map[string]any{
		"view_schema_id": "cartulary.view.timeline.v2", "rows": []any{},
	}}
	linkedNoteResult := MutationResult{StatusCode: 201, Payload: map[string]any{
		"row": map[string]any{}, "source_record_id": "00000000-0000-0000-0000-000000000001", "link_type": "contextual_note",
	}}
	supersedeResult := MutationResult{StatusCode: 200, Payload: map[string]any{"row": map[string]any{}}}
	clipboardProvider, err := NewClipboardProvider(
		func(map[string]json.RawMessage) (catalogMutationValue, bool, *MutationFailure, error) {
			return catalogMutationValue{}, true, nil, nil
		},
		func(context.Context, ClipboardCommand, catalogMutationValue) (MutationOutcome, error) {
			return SuccessfulBatchMutation(batchResult), nil
		},
	)
	if err != nil {
		panic(err)
	}
	bulkProvider, err := NewBulkProvider(
		func(map[string]json.RawMessage) (catalogMutationValue, bool, *MutationFailure, error) {
			return catalogMutationValue{}, true, nil, nil
		},
		func(context.Context, BulkCommand, catalogMutationValue) (MutationOutcome, error) {
			return SuccessfulBatchMutation(batchResult), nil
		},
	)
	if err != nil {
		panic(err)
	}
	linkedNoteProvider, err := NewLinkedNoteProvider(
		func(map[string]json.RawMessage) (catalogMutationValue, bool, *MutationFailure, error) {
			return catalogMutationValue{}, true, nil, nil
		},
		func(context.Context, LinkedNoteCommand, catalogMutationValue) (MutationOutcome, error) {
			return SuccessfulLinkedNoteMutation(linkedNoteResult), nil
		},
	)
	if err != nil {
		panic(err)
	}
	supersedeProvider, err := NewSupersedeProvider(
		func(map[string]json.RawMessage) (catalogMutationValue, bool, *MutationFailure, error) {
			return catalogMutationValue{}, true, nil, nil
		},
		func(context.Context, SupersedeCommand, catalogMutationValue) (MutationOutcome, error) {
			return SuccessfulSupersedeMutation(supersedeResult), nil
		},
	)
	if err != nil {
		panic(err)
	}
	return MutationActionContributions{
		Clipboard: []ClipboardContribution{
			{ViewSchemaID: "cartulary.view.hosts.v1", Provider: clipboardProvider},
			{ViewSchemaID: "cartulary.view.identities.v1", Provider: clipboardProvider},
			{ViewSchemaID: "cartulary.view.timeline.v2", Provider: clipboardProvider},
		},
		Bulk: []BulkContribution{
			{ViewSchemaID: "cartulary.view.timeline.v2", Provider: bulkProvider},
		},
		LinkedNote: []LinkedNoteContribution{
			{RecordType: "evidence", Provider: linkedNoteProvider},
			{RecordType: "host", Provider: linkedNoteProvider},
			{RecordType: "identity", Provider: linkedNoteProvider},
			{RecordType: "timeline_event", Provider: linkedNoteProvider},
		},
		Supersede: []SupersedeContribution{
			{RecordType: "decision", Provider: supersedeProvider},
			{RecordType: "timeline_event", Provider: supersedeProvider},
		},
	}
}

func validActionRequirements() ActionCapabilityRequirements {
	return ActionCapabilityRequirements{
		ClipboardViewSchemaIDs: []string{
			"cartulary.view.hosts.v1",
			"cartulary.view.identities.v1",
			"cartulary.view.timeline.v2",
		},
		BulkViewSchemaIDs:     []string{"cartulary.view.timeline.v2"},
		LinkedNoteRecordTypes: []string{"evidence", "host", "identity", "timeline_event"},
		SupersedeRecordTypes:  []string{"decision", "timeline_event"},
	}
}

func cloneProviderDescriptors(input []providercontract.ProviderDescriptor) []providercontract.ProviderDescriptor {
	cloned := append([]providercontract.ProviderDescriptor(nil), input...)
	for index := range cloned {
		cloned[index].ViewSchemaIDs = append([]string(nil), cloned[index].ViewSchemaIDs...)
		cloned[index].SourceRecordTypes = append([]string(nil), cloned[index].SourceRecordTypes...)
	}
	return cloned
}

func mustDescriptorSet(t testing.TB, descriptors []providercontract.ProviderDescriptor) providercontract.DescriptorSet {
	t.Helper()
	set, err := providercontract.NewDescriptorSet(descriptors)
	if err != nil {
		t.Fatalf("construct projection descriptor set: %v", err)
	}
	return set
}

func cloneQueryContributions(input []QueryContribution) []QueryContribution {
	cloned := append([]QueryContribution(nil), input...)
	for index := range cloned {
		cloned[index].SourceRecordTypes = append([]string(nil), cloned[index].SourceRecordTypes...)
	}
	return cloned
}

func cloneCreateContributions(input []CreateContribution) []CreateContribution {
	cloned := append([]CreateContribution(nil), input...)
	for index := range cloned {
		cloned[index].SourceRecordTypes = append([]string(nil), cloned[index].SourceRecordTypes...)
	}
	return cloned
}

func clonePatchContributions(input []PatchContribution) []PatchContribution {
	cloned := append([]PatchContribution(nil), input...)
	for index := range cloned {
		cloned[index].ViewSchemaIDs = append([]string(nil), cloned[index].ViewSchemaIDs...)
	}
	return cloned
}

func cloneConflictContributions(input []ConflictContribution) []ConflictContribution {
	cloned := append([]ConflictContribution(nil), input...)
	for index := range cloned {
		cloned[index].ViewSchemaIDs = append([]string(nil), cloned[index].ViewSchemaIDs...)
	}
	return cloned
}

// requireReadOnlyPatchSurfaces verifies the patch route's handling of record
// types that views serve without a patch-writable field (Core 01 REQ-01-310,
// REQ-01-335, AC-518). Every served record type has a patch provider or a
// read-only surface, never both, and a patch to a read-only surface is
// rejected from the schema alone.
func requireReadOnlyPatchSurfaces(t *testing.T, catalog *WorkbookContributionCatalog) {
	t.Helper()
	const assessmentsView, indicatorsView = "cartulary.view.assessments.v1", "cartulary.view.indicators.v1"
	for _, resource := range viewschema.ListPublicResources() {
		for _, recordType := range resource.SourceRecordTypes {
			_, owned := catalog.PatchFor(recordType)
			views, readOnly := catalog.ReadOnlyViewsFor(recordType)
			if owned == readOnly {
				t.Fatalf("record type %s: patch provider=%t read-only surface=%t, want exactly one", recordType, owned, readOnly)
			}
			if readOnly != slices.Contains(views, resource.ViewSchemaID) {
				t.Fatalf("record type %s: read-only views %v and served view %s disagree", recordType, views, resource.ViewSchemaID)
			}
		}
	}
	for recordType, want := range map[string][]string{"assessment": {assessmentsView}, "indicator": {indicatorsView}} {
		if views, readOnly := catalog.ReadOnlyViewsFor(recordType); !readOnly || !slices.Equal(views, want) {
			t.Fatalf("read-only views for %s = %v, %t, want %v", recordType, views, readOnly, want)
		}
	}
	if views, readOnly := catalog.ReadOnlyViewsFor("unserved_record_type"); readOnly || views != nil {
		t.Fatalf("a record type no view serves has read-only views %v", views)
	}
	if views, readOnly := (*WorkbookContributionCatalog)(nil).ReadOnlyViewsFor("assessment"); readOnly || views != nil {
		t.Fatalf("a nil catalog has read-only views %v", views)
	}

	type details = map[string]any
	invalid := func(field, reason string) details { return details{"field": field, "reason_code": reason} }
	manyChanges := strings.Repeat(`{"field_key":"assessment.rationale","value":"x"},`, 32) + `{"field_key":"assessment.rationale","value":"x"}`
	for _, test := range []struct {
		name string
		body string
		want details
	}{
		{"declared field", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"t","changes":[{"field_key":"assessment.rationale","value":"x"}]}`, invalid("assessment.rationale", "unsupported_field_key")},
		{"declared action field", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"t","changes":[{"field_key":"assessment.support_refs","action_payload":{}}]}`, invalid("assessment.support_refs", "unsupported_field_key")},
		{"declared computed field", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"t","changes":[{"field_key":"assessment.confidence_band","value":"low"}]}`, invalid("assessment.confidence_band", "unsupported_field_key")},
		{"undeclared name", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"t","changes":[{"field_key":"assessment.unknown","value":"x"}]}`, invalid("field_key", "unsupported_field_key")},
		{"field of another view", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"t","changes":[{"field_key":"indicator.display_value","value":"x"}]}`, invalid("field_key", "unsupported_field_key")},
		{"first change decides", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"t","changes":[{"field_key":"assessment.unknown","value":"x"},{"field_key":"assessment.rationale","value":"x"}]}`, invalid("field_key", "unsupported_field_key")},
		{"unknown member", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"t","changes":[],"zeta":1,"alpha":1}`, invalid("alpha", "unknown_field")},
		{"missing view", `{"base_row_version":1,"client_txn_id":"t","changes":[]}`, invalid("view_schema_id", "missing_required_field")},
		{"view of another record type", `{"view_schema_id":"cartulary.view.indicators.v1","base_row_version":1,"client_txn_id":"t","changes":[]}`, invalid("view_schema_id", "invalid_view_schema_id")},
		{"view of the wrong JSON type", `{"view_schema_id":7,"base_row_version":1,"client_txn_id":"t","changes":[]}`, invalid("view_schema_id", "invalid_view_schema_id")},
		{"missing base version", `{"view_schema_id":"cartulary.view.assessments.v1","client_txn_id":"t","changes":[]}`, invalid("base_row_version", "missing_required_field")},
		{"zero base version", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":0,"client_txn_id":"t","changes":[]}`, invalid("base_row_version", "invalid_base_row_version")},
		{"textual base version", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":"1","client_txn_id":"t","changes":[]}`, invalid("base_row_version", "invalid_base_row_version")},
		{"missing client transaction", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"changes":[]}`, invalid("client_txn_id", "missing_required_field")},
		{"blank client transaction", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"  ","changes":[]}`, invalid("client_txn_id", "missing_required_field")},
		{"missing changes", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"t"}`, invalid("changes", "missing_required_field")},
		{"changes of the wrong JSON type", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"t","changes":{}}`, invalid("changes", "invalid_value")},
		{"empty changes", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"t","changes":[]}`, invalid("changes", "empty_changes")},
		{"too many changes", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"t","changes":[` + manyChanges + `]}`, details{"field": "changes", "reason_code": "change_count_exceeded", "requested_count": 33, "max_count": 32}},
		{"change of the wrong JSON type", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"t","changes":["assessment.rationale"]}`, invalid("changes", "invalid_change")},
		{"change with an unknown member", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"t","changes":[{"field_key":"assessment.rationale","value":"x","note":"y"}]}`, invalid("changes", "unknown_field")},
		{"change without a field key", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"t","changes":[{"value":"x"}]}`, invalid("changes", "missing_field_key")},
		{"field key of the wrong JSON type", `{"view_schema_id":"cartulary.view.assessments.v1","base_row_version":1,"client_txn_id":"t","changes":[{"field_key":7,"value":"x"}]}`, invalid("field_key", "invalid_value")},
	} {
		t.Run("read-only patch/"+test.name, func(t *testing.T) {
			var members map[string]json.RawMessage
			if err := json.Unmarshal([]byte(test.body), &members); err != nil {
				t.Fatal(err)
			}
			apiErr := rejectReadOnlyPatch([]string{assessmentsView}, members)
			if apiErr == nil || apiErr.Status != 400 || apiErr.Code != "invalid_mutation_payload" || !reflect.DeepEqual(details(apiErr.Details), test.want) {
				t.Fatalf("rejection = %+v, want 400 invalid_mutation_payload %v", apiErr, test.want)
			}
		})
	}
}
