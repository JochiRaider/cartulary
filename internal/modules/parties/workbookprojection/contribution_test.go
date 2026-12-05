package workbookprojection

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
)

type partyProjectionSourceStub struct{}

func TestNewContributionRequiresSource(t *testing.T) {
	t.Parallel()
	if _, err := NewContribution(nil); err == nil || err.Error() != "parties projection source is required" {
		t.Fatal("source-less Party projection contribution unexpectedly constructed")
	}
}

func (*partyProjectionSourceStub) LoadProjectionInputTx(context.Context, pgx.Tx, uuid.UUID) (ProjectionInput, bool, error) {
	return ProjectionInput{}, false, nil
}

func (*partyProjectionSourceStub) ListProjectionInputsTx(context.Context, pgx.Tx, uuid.UUID, *uuid.UUID, int) (ProjectionInputPage, error) {
	return ProjectionInputPage{}, nil
}

func TestPartyProjectionContractOwnsSemanticSurface(t *testing.T) {
	provider := descriptor()
	if provider.ProviderID != "party" ||
		provider.SourceOwnerModule != "parties" ||
		provider.ProjectionStorageOwnerModule != "projections" ||
		len(provider.ViewSchemaIDs) != 1 ||
		provider.ViewSchemaIDs[0] != policy.ViewSchemaID ||
		len(provider.FacadePackages) != 1 ||
		provider.FacadePackages[0] != "internal/modules/parties/workbookprojection" {
		t.Fatalf("unexpected Party descriptor: %#v", provider)
	}
	intent, err := surfaceIntent(policy.ViewSchemaID)
	if err != nil {
		t.Fatalf("Party semantic intent: %v", err)
	}
	if intent.ViewSchemaID != policy.ViewSchemaID || len(intent.FieldKeys) == 0 {
		t.Fatalf("incomplete Party semantic intent: %#v", intent)
	}
}

func TestPartyProjectionIntentRejectsUnknownViewSchema(t *testing.T) {
	t.Parallel()
	if _, err := surfaceIntent("cartulary.view.unknown.v1"); err == nil || err.Error() != `parties projection surface "cartulary.view.unknown.v1" has no view-schema contract` {
		t.Fatal("unknown Party view schema produced a semantic intent")
	}
}

func TestPartyProjectionContributionDefensivelyCopiesFactsAndRetainsTypedSource(t *testing.T) {
	source := &partyProjectionSourceStub{}
	contribution, err := NewContribution(source)
	if err != nil {
		t.Fatalf("construct Party projection contribution: %v", err)
	}
	descriptors := contribution.ProjectionContribution().Descriptors()
	descriptors[0].FacadePackages[0] = "mutated"
	intents := contribution.ProjectionContribution().SurfaceIntents()
	intents[0].FieldKeys[0] = "mutated"

	again := contribution.ProjectionContribution()
	if got := again.Descriptors()[0].FacadePackages[0]; got != "internal/modules/parties/workbookprojection" {
		t.Fatalf("descriptor mutation escaped contribution: %q", got)
	}
	if got := again.SurfaceIntents()[0].FieldKeys[0]; got == "mutated" {
		t.Fatal("semantic intent mutation escaped contribution")
	}
	if contribution.Source() != source {
		t.Fatal("typed source was not retained")
	}
}
