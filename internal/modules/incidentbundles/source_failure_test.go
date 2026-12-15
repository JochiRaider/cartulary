package incidentbundles

import (
	"errors"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
)

func TestSourcePortFailuresRequireDeclaredFamilyAndInvariant_Unit(t *testing.T) {
	t.Parallel()
	descriptor := sourceport.Descriptor{
		FamilyID: "fixture", ContractMajor: sourceport.ContractMajor,
		OwnerID: "module.fixture",
		Paths: []sourceport.Path{{
			LogicalPath: "data/fixture.ndjson", ContentRole: "source_rows",
			Versions: []int{8}, StableIdentity: []string{"id"},
			StableIdentityInvariantID: "fixture.declared",
		}},
		InvariantIDs: []string{"fixture.declared"},
	}
	port := sourceport.NewAdapter(sourceport.AdapterOptions{Descriptor: descriptor})
	attackerDescriptor := sourceport.Descriptor{
		FamilyID: "attacker", InvariantIDs: []string{"attacker.declared"},
	}
	undeclaredDescriptor := descriptor
	undeclaredDescriptor.InvariantIDs = append(undeclaredDescriptor.InvariantIDs, "fixture.attacker_selected")
	crossFamily := attackerDescriptor.DeclaredFailure("attacker.declared")
	undeclared := undeclaredDescriptor.DeclaredFailure("fixture.attacker_selected")

	for _, failure := range []error{
		crossFamily,
		undeclared,
	} {
		err := verificationErrorFromDeclaredPort(port, failure)
		var public *verificationError
		if errors.As(err, &public) {
			t.Fatalf("undeclared source failure became public: %#v", public)
		}
	}

	err := verificationErrorFromDeclaredPort(port, descriptor.DeclaredFailure("fixture.declared"))
	var public *verificationError
	if !errors.As(err, &public) || public.ReasonCode != "source_family_invalid" ||
		public.SourceFamilyID != "fixture" || public.InvariantID != "fixture.declared" {
		t.Fatalf("declared source failure = %#v, %v", public, err)
	}

	// A port reports only a constraint's refusal as a declared invariant; a
	// conflict or a fault keeps its cause for the coordinator (EXT-REQ-219).
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"unique violation", &pgconn.PgError{Code: "23505"}, true},
		{"wrapped check violation", fmt.Errorf("copy: %w", &pgconn.PgError{Code: "23514"}), true},
		{"joined foreign key violation", errors.Join(&pgconn.PgError{Code: "23503"}, errors.New("close")), true},
		{"serialization failure", &pgconn.PgError{Code: "40001"}, false},
		{"deadlock", fmt.Errorf("copy: %w", &pgconn.PgError{Code: "40P01"}), false},
		{"administrator shutdown", &pgconn.PgError{Code: "57P01"}, false},
		{"lost connection", errors.New("connection reset by peer"), false},
		{"no error", nil, false},
	} {
		if got := sourceport.IntegrityViolation(tc.err); got != tc.want {
			t.Errorf("%s: IntegrityViolation = %t, want %t", tc.name, got, tc.want)
		}
	}
}
