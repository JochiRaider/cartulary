package application

import (
	"context"
	"errors"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// A restore target is held to the migration position the selected backup
// records, which is the release's (Core 04 REQ-04-113 item 3). The position
// is read first, from the target itself, and a target at another position, or
// one whose position cannot be read, fails with its own reason before any
// other part of the target is opened.
func TestRestoreTargetIsHeldToTheReleaseMigrationPosition_Unit(t *testing.T) {
	release := recovery.MigrationPosition{LineageID: "cartulary.test_lineage.v1", Version: 7}
	unreadable := errors.New("injected ledger read failure")
	afterPosition := errors.New("target stores opened")
	type targetDB struct{ dbport.DB }
	target := &targetDB{}

	for _, test := range []struct {
		name     string
		position recovery.MigrationPosition
		readErr  error
		release  recovery.MigrationPosition
		noReader bool
		admitted bool
	}{
		{name: "at the release's position", position: release, release: release, admitted: true},
		{name: "earlier version", position: recovery.MigrationPosition{LineageID: release.LineageID, Version: 6}, release: release},
		{name: "later version", position: recovery.MigrationPosition{LineageID: release.LineageID, Version: 8}, release: release},
		{name: "another lineage", position: recovery.MigrationPosition{LineageID: "cartulary.other_lineage.v1", Version: 7}, release: release},
		{name: "position unreadable", readErr: unreadable, release: release},
		{name: "no position reader composed", position: release, release: release, noReader: true},
		{name: "no release position composed", position: recovery.MigrationPosition{}},
	} {
		t.Run(test.name, func(t *testing.T) {
			reads, opened := 0, 0
			service := Service{MigrationPosition: test.release}
			if !test.noReader {
				service.ReadMigrationPosition = func(_ context.Context, db dbport.DB) (recovery.MigrationPosition, error) {
					reads++
					if db != dbport.DB(target) {
						t.Fatalf("position read from %v, not from the restore target", db)
					}
					return test.position, test.readErr
				}
			}
			deployment := Deployment{OpenReferencePacks: func() (recovery.ReferencePackStorage, error) {
				opened++
				return nil, afterPosition
			}}
			err := service.inspectPristineTarget(context.Background(), deployment, target, nil)
			kind, ok := FailureKindOf(err)
			if test.admitted {
				// The inspection went on to the target's stores, where this
				// fixture ends it.
				if !errors.Is(err, afterPosition) || kind != FailureTargetDatabaseNotFresh || reads != 1 || opened != 1 {
					t.Fatalf("target at the release's position: got %v (%q), %d reads, %d opens", err, kind, reads, opened)
				}
				return
			}
			if !ok || kind != FailureTargetMigrationPosition {
				t.Fatalf("got %v (%q) want %q", err, kind, FailureTargetMigrationPosition)
			}
			if opened != 0 {
				t.Fatalf("target stores were opened %d times after the position was refused", opened)
			}
			if test.readErr != nil && !errors.Is(err, test.readErr) {
				t.Fatalf("unreadable position lost its cause: %v", err)
			}
		})
	}
}
