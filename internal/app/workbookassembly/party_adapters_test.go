package workbookassembly

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/modules/workbook"
)

// TestPartyMutationFailureConcealsOnlyPartyNotFound_Unit holds the Party
// error table to the Party error contract: ErrPartyNotFound, wrapped or not,
// is the concealed not-found response, and a driver no-rows error is an
// internal failure, never a missing record.
func TestPartyMutationFailureConcealsOnlyPartyNotFound_Unit(t *testing.T) {
	t.Parallel()
	for _, err := range []error{parties.ErrPartyNotFound, fmt.Errorf("load conflict target: %w", parties.ErrPartyNotFound)} {
		failure, safe := partyMutationFailure(err, "txn-not-found")
		if !safe || failure == nil || failure.Kind() != workbook.TargetNotFoundFailure().Kind() {
			t.Fatalf("%v maps to %#v (safe %t), want the target-not-found failure", err, failure, safe)
		}
	}
	for _, err := range []error{pgx.ErrNoRows, fmt.Errorf("load Party source row: %w", pgx.ErrNoRows)} {
		if failure, safe := partyMutationFailure(err, "txn-no-rows"); safe || failure != nil {
			t.Fatalf("%v maps to %#v, want an internal failure", err, failure)
		}
	}
}
