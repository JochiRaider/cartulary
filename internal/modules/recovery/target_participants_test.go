package recovery

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/recovery/restorecontract"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// The untouched fakes embed a nil interface, so any method call panics. Each
// entry point must reject an incomplete target before it reads or changes the
// target, its capability or any participant.
type (
	untouchedDB             struct{ dbport.DB }
	untouchedObjectStore    struct{ objectstore.Store }
	untouchedReferencePacks struct{ ReferencePackStorage }
	untouchedExportOutputs  struct{ RootObjectStorage }
	untouchedEvidence       struct{ EvidenceRecoveryProvider }
	untouchedProjections    struct {
		restorecontract.ProjectionRebuilder
	}
	untouchedRepository struct{ backupRepository }
	untouchedStorage    struct{ BackupStorage }
)

// untouchedCapability answers only the nil checks every entry point makes
// first; asserting the lease or opening a transaction panics.
type untouchedCapability struct {
	TargetControlCapability
	db dbport.DB
}

func (capability untouchedCapability) TargetDatabase() dbport.DB { return capability.db }

// TestRestoreTargetEntryPointsRequireEveryParticipant_Unit removes each
// participant in turn from an otherwise complete target. Pristine inspection,
// verification-generation admission and reset need the storage participants;
// restore admission and restore need every participant. Each rejects the
// target with ErrTargetIncomplete before touching anything.
func TestRestoreTargetEntryPointsRequireEveryParticipant_Unit(t *testing.T) {
	scratch, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = scratch.Close() })
	extensions, err := NewExtensionBackupCatalog(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	db := untouchedDB{}
	capability := untouchedCapability{db: db}
	bindings := TargetBindingDigestsFor(TargetBindingInputs{})
	complete := func() RestoreTarget {
		return RestoreTarget{
			ProofScratch:    scratch,
			Postgres:        db,
			ObjectStore:     untouchedObjectStore{},
			ReferencePacks:  untouchedReferencePacks{},
			ExportOutputs:   untouchedExportOutputs{},
			EvidenceObjects: untouchedEvidence{},
			Projections:     untouchedProjections{},
		}
	}
	storage := []struct {
		name   string
		remove func(*RestoreTarget)
	}{
		{"object store", func(target *RestoreTarget) { target.ObjectStore = nil }},
		{"Reference Pack storage", func(target *RestoreTarget) { target.ReferencePacks = nil }},
		{"export-output storage", func(target *RestoreTarget) { target.ExportOutputs = nil }},
	}
	restore := append(storage[:len(storage):len(storage)], []struct {
		name   string
		remove func(*RestoreTarget)
	}{
		{"Evidence recovery provider", func(target *RestoreTarget) { target.EvidenceObjects = nil }},
		{"projection rebuilder", func(target *RestoreTarget) { target.Projections = nil }},
		{"proof scratch", func(target *RestoreTarget) { target.ProofScratch = nil }},
	}...)
	ctx := context.Background()
	runner := &RestoreRunner{store: untouchedRepository{}, storage: untouchedStorage{}, extensionBackups: extensions, now: time.Now}
	entryPoints := []struct {
		name         string
		participants int
		run          func(RestoreTarget) error
	}{
		{"pristine inspection", len(storage), func(target RestoreTarget) error {
			return InspectPristineRestoreTarget(ctx, target, extensions, nil)
		}},
		{"verification generation admission", len(storage), func(target RestoreTarget) error {
			return AdmitVerificationTargetGeneration(ctx, capability, target, uuid.New(), bindings, extensions, nil)
		}},
		{"verification target reset", len(storage), func(target RestoreTarget) error {
			return ResetRestoreVerificationTarget(ctx, capability, target, uuid.New(), bindings, extensions, nil)
		}},
		{"restore admission", len(restore), func(target RestoreTarget) error {
			_, err := runner.AdmitRestore(ctx, capability, target, BackupSet{}, RestoreTargetIdentity{}, func(context.Context) error {
				t.Fatal("restore admission journal written for an incomplete target")
				return nil
			})
			return err
		}},
		{"restore", len(restore), func(target RestoreTarget) error {
			_, err := runner.RestoreLatestSuccessfulRetained(ctx, target, time.Time{})
			return err
		}},
	}
	for _, entry := range entryPoints {
		for _, missing := range restore[:entry.participants] {
			target := complete()
			missing.remove(&target)
			if err := entry.run(target); !errors.Is(err, ErrTargetIncomplete) {
				t.Fatalf("%s without %s: error = %v; want ErrTargetIncomplete", entry.name, missing.name, err)
			}
		}
	}
}
