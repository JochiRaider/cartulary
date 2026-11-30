package performancefixture

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/JochiRaider/cartulary/internal/gen/performancefixtureprofile"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/performancefixtureruntime"
)

type testContribution struct {
	descriptor Descriptor
	calls      *int
	receipt    Receipt
	err        error
}

func (c testContribution) Descriptor() Descriptor { return c.descriptor }

func (c testContribution) Apply(context.Context, *BuildState) (Receipt, error) {
	*c.calls++
	return c.receipt, c.err
}

type testValidator struct {
	result SemanticValidation
}

func (v testValidator) Validate(context.Context, *BuildState) (SemanticValidation, error) {
	return v.result, nil
}

func TestAssemblerRejectsInvalidClosureBeforeMutation(t *testing.T) {
	t.Parallel()
	cases := map[string][]Descriptor{
		"duplicate": {
			testDescriptor("one.v1", nil),
			testDescriptor("one.v1", nil),
		},
		"unknown": {
			testDescriptor("one.v1", []string{"missing.v1"}),
		},
		"cycle": {
			testDescriptor("one.v1", []string{"two.v1"}),
			testDescriptor("two.v1", []string{"one.v1"}),
		},
		"reordered": {
			testDescriptor("two.v1", []string{"one.v1"}),
			testDescriptor("one.v1", nil),
		},
	}
	for name, descriptors := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			calls := 0
			contributions := make([]Contribution, len(descriptors))
			for index, descriptor := range descriptors {
				contributions[index] = testContribution{descriptor: descriptor, calls: &calls}
			}
			_, err := NewAssembler(testProfile(descriptors, map[string]int{"rows": 1}), testValidator{}, contributions...)
			if err == nil {
				t.Fatal("expected invalid closure to fail")
			}
			if calls != 0 {
				t.Fatalf("invalid closure mutated state %d times", calls)
			}
		})
	}
	t.Run("valid_order", func(t *testing.T) {
		t.Parallel()
		descriptors := []Descriptor{testDescriptor("one.v1", nil), testDescriptor("two.v1", []string{"one.v1"})}
		calls := 0
		contributions := make([]Contribution, len(descriptors))
		for index, descriptor := range descriptors {
			contributions[index] = testContribution{
				descriptor: descriptor,
				calls:      &calls,
				receipt: Receipt{
					ContributionID: descriptor.ContributionID, Version: descriptor.Version,
					OwnerID: descriptor.OwnerID, Counts: map[string]int{"rows": 1},
				},
			}
		}
		assembler, err := NewAssembler(testProfile(descriptors, map[string]int{"rows": 1}), testValidator{result: passingValidation(map[string]int{"rows": 1})}, contributions...)
		if err != nil || calls != 0 {
			t.Fatalf("valid closure admission: err=%v calls=%d", err, calls)
		}
		result, err := assembler.Assemble(context.Background(), testState())
		if err != nil || calls != 2 || len(result.Receipts) != 2 {
			t.Fatalf("valid closure execution: err=%v calls=%d receipts=%d", err, calls, len(result.Receipts))
		}
		if result.Receipts[0].ContributionID != "one.v1" || result.Receipts[1].ContributionID != "two.v1" {
			t.Fatal("valid closure lost dependency order")
		}
	})
}

func TestAssemblerRejectsReceiptAndSemanticMutation(t *testing.T) {
	t.Parallel()
	descriptor := testDescriptor("one.v1", nil)
	calls := 0
	contribution := testContribution{
		descriptor: descriptor,
		calls:      &calls,
		receipt: Receipt{
			ContributionID: descriptor.ContributionID,
			Version:        descriptor.Version,
			OwnerID:        descriptor.OwnerID,
			Counts:         map[string]int{"rows": 2},
		},
	}
	assembler, err := NewAssembler(
		testProfile([]Descriptor{descriptor}, map[string]int{"rows": 1}),
		testValidator{result: passingValidation(map[string]int{"rows": 1})},
		contribution,
	)
	if err != nil {
		t.Fatal(err)
	}
	_, err = assembler.Assemble(context.Background(), testState())
	if err == nil {
		t.Fatal("expected receipt mutation to fail")
	}
	contribution.receipt.Counts["rows"] = 1
	assembler, err = NewAssembler(
		testProfile([]Descriptor{descriptor}, map[string]int{"rows": 1}),
		testValidator{result: passingValidation(map[string]int{"rows": 2})},
		contribution,
	)
	if err != nil {
		t.Fatal(err)
	}
	_, err = assembler.Assemble(context.Background(), testState())
	if err == nil {
		t.Fatal("expected semantic mutation to fail")
	}
}

func TestAssemblerDigestIsDeterministicAndRedacted(t *testing.T) {
	t.Parallel()
	descriptor := testDescriptor("one.v1", nil)
	assemble := func(state *BuildState) Result {
		t.Helper()
		calls := 0
		assembler, err := NewAssembler(
			testProfile([]Descriptor{descriptor}, map[string]int{"rows": 1}),
			testValidator{result: passingValidation(map[string]int{"rows": 1})},
			testContribution{
				descriptor: descriptor,
				calls:      &calls,
				receipt: Receipt{
					ContributionID: descriptor.ContributionID,
					Version:        descriptor.Version,
					OwnerID:        descriptor.OwnerID,
					Counts:         map[string]int{"rows": 1},
				},
			},
		)
		if err != nil {
			t.Fatal(err)
		}
		result, err := assembler.Assemble(context.Background(), state)
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	firstState := testState()
	secondState := testState()
	secondState.RuntimeBundle.CredentialSets[0].Credentials[0].Principal = "other@example.test"
	secondState.RuntimeBundle.CredentialSets[0].Credentials[0].Secret = "different-password-material-1234"
	first := assemble(firstState)
	second := assemble(secondState)
	if first.SemanticValidationDigest != second.SemanticValidationDigest {
		t.Fatalf("runtime entropy changed semantic digest: %s != %s", first.SemanticValidationDigest, second.SemanticValidationDigest)
	}
	if !reflect.DeepEqual(first.Receipts, second.Receipts) {
		t.Fatal("runtime entropy changed safe receipts")
	}
	if err := ValidateReceiptRedaction(first, firstState); err != nil {
		t.Fatal(err)
	}
}

func TestAssemblerPropagatesContributionFailure(t *testing.T) {
	t.Parallel()
	descriptor := testDescriptor("one.v1", nil)
	calls := 0
	injected := errors.New("injected mutation failure")
	assembler, err := NewAssembler(
		testProfile([]Descriptor{descriptor}, map[string]int{"rows": 1}),
		testValidator{result: passingValidation(map[string]int{"rows": 1})},
		testContribution{descriptor: descriptor, calls: &calls, err: injected},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := assembler.Assemble(context.Background(), testState()); !errors.Is(err, injected) || calls != 1 {
		t.Fatalf("injected mutation cause or call lost: err=%v calls=%d", err, calls)
	} else if diagnostic, ok := FailureDiagnostics(err); !ok {
		t.Fatal("expected bounded failure diagnostics")
	} else if diagnostic.Stage != "contribution" || len(diagnostic.Contributions) != 1 ||
		diagnostic.Contributions[0].ContributionID != descriptor.ContributionID ||
		diagnostic.Contributions[0].OwnerID != descriptor.OwnerID ||
		diagnostic.Contributions[0].State != "failed" {
		t.Fatalf("unexpected bounded failure diagnostics: %#v", diagnostic)
	}
}

func testDescriptor(id string, dependencies []string) Descriptor {
	return Descriptor{
		ContributionID: id,
		Version:        id,
		OwnerID:        "module.test",
		Dependencies:   dependencies,
		ExpectedCounts: map[string]int{"rows": 1},
	}
}

func testState() *BuildState {
	return &BuildState{
		FixtureProfileID: "synthetic_profile_v1",
		SnapshotKey:      "a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6",
		Seed:             7,
		RuntimeBundle: RuntimeBundle{
			SchemaID:         performancefixtureruntime.ID,
			FixtureProfileID: "synthetic_profile_v1",
			SnapshotKey:      "a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6a6",
			CredentialSets: []RuntimeCredentialSet{{
				SetID:          "analysts",
				CredentialKind: "email_password",
				Credentials: []RuntimeCredential{{
					Principal: "secret@example.test",
					Secret:    "secret-password-material-1234",
				}},
			}},
		},
		PrincipalUserIDs: []string{"secret-user-id"},
		IncidentID:       "secret-incident-id",
	}
}

func passingValidation(counts map[string]int) SemanticValidation {
	return SemanticValidation{
		Counts:     counts,
		Conditions: map[string]bool{"ready": true},
	}
}

func testProfile(descriptors []Descriptor, semanticCounts map[string]int) performancefixtureprofile.Profile {
	contributions := make([]performancefixtureprofile.Contribution, len(descriptors))
	for index, descriptor := range descriptors {
		counts := make([]performancefixtureprofile.CountExpectation, 0, len(descriptor.ExpectedCounts))
		for countID, exact := range descriptor.ExpectedCounts {
			counts = append(counts, performancefixtureprofile.CountExpectation{CountID: countID, Exact: exact})
		}
		contributions[index] = performancefixtureprofile.Contribution{
			ContributionID:        descriptor.ContributionID,
			Version:               descriptor.Version,
			OwnerID:               descriptor.OwnerID,
			Dependencies:          descriptor.Dependencies,
			ExpectedReceiptCounts: counts,
		}
	}
	counts := make([]performancefixtureprofile.SemanticCountExpectation, 0, len(semanticCounts))
	for expectationID, exact := range semanticCounts {
		counts = append(counts, performancefixtureprofile.SemanticCountExpectation{ExpectationID: expectationID, Exact: exact})
	}
	return performancefixtureprofile.Profile{
		FixtureProfileID: "synthetic_profile_v1",
		Status:           "active",
		FixtureVersion:   "cartulary.perf.synthetic.v1",
		Seed:             7,
		Contributions:    contributions,
		SemanticExpectations: performancefixtureprofile.SemanticExpectations{
			Counts:     counts,
			Conditions: []performancefixtureprofile.SemanticConditionExpectation{{ExpectationID: "ready", Required: true}},
		},
		ArtifactPolicy: performancefixtureprofile.ArtifactPolicy{RuntimeSchemaID: performancefixtureruntime.ID},
	}
}
