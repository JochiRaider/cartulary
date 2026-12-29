// packagerecovery creates an expired-source fixture in the current encrypted
// format for Make-owned qualification. It supplies no restore implementation.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/configassembly"
	"github.com/JochiRaider/cartulary/internal/app/extensionassembly"
	"github.com/JochiRaider/cartulary/internal/app/incidentportabilityassembly"
	"github.com/JochiRaider/cartulary/internal/app/recoveryassembly"
	"github.com/JochiRaider/cartulary/internal/app/referenceassembly"
	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/google/uuid"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "expired-source package fixture failed:", err)
		os.Exit(1)
	}
}
func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	loaded, err := configassembly.Load(configassembly.LoadOptions{Path: "/etc/cartulary/config.toml"})
	if err != nil {
		return err
	}
	cfg := loaded.Deployment()
	settings, err := postgres.ResolveSettings(configassembly.PostgresBinding(cfg), postgres.PurposeRecovery, nil)
	if err != nil {
		return err
	}
	pool, err := postgres.Setup(ctx, settings)
	if err != nil {
		return err
	}
	defer pool.Close()
	objectsSettings, err := objectstore.ResolveSettings(configassembly.ObjectStoreBinding(cfg), nil)
	if err != nil {
		return err
	}
	objects, err := objectstore.Setup(ctx, objectsSettings, configassembly.ObjectStoreInstrumentation(cfg))
	if err != nil {
		return err
	}
	defer objects.Close()
	packs, err := referenceassembly.NewRecoverySource(cfg.Roots.ReferencePackStorage.Path)
	if err != nil {
		return err
	}
	defer packs.Close()
	exports, err := incidentportabilityassembly.NewRecoveryStorage(cfg.Roots.ExportOutputs.Path)
	if err != nil {
		return err
	}
	defer exports.Close()
	backupBinding := recovery.RootBinding{BindingKind: cfg.Roots.BackupStorage.BindingKind, Path: cfg.Roots.BackupStorage.Path, ServiceRef: cfg.Roots.BackupStorage.ServiceRef}
	backupSettings, err := recoveryassembly.ResolveBackupSettings(backupBinding, objectsSettings, nil)
	if err != nil {
		return err
	}
	storage, err := recoveryassembly.NewBackupStorage(ctx, backupBinding, backupSettings, cfg.Roots.TemporaryWork.Path, nil)
	if err != nil {
		return err
	}
	defer recovery.CloseBackupStorage(storage)
	state, err := recoveryassembly.CurrentRecoveryStateCatalog()
	if err != nil {
		return err
	}
	inventories, err := recoveryassembly.CurrentObjectInventoryCatalog(recoveryassembly.NewObjectSource(objects), packs, exports)
	if err != nil {
		return err
	}
	streaming, err := recovery.RequireStreamingBackupStorage(storage)
	if err != nil {
		return err
	}
	extension, err := extensionassembly.GeneratedRecoveryCatalog()
	if err != nil {
		return err
	}
	proofScratch, err := recoveryassembly.OpenTemporaryWork(cfg.Roots.TemporaryWork.Path)
	if err != nil {
		return err
	}
	defer proofScratch.Close()
	position, err := recoveryassembly.CurrentMigrationPosition()
	if err != nil {
		return err
	}
	capture, err := recovery.NewCaptureService(recoveryassembly.NewSnapshotRepository(pool), streaming, state, inventories, extension, proofScratch, position)
	if err != nil {
		return err
	}
	point := time.Now().UTC().Add(-40 * 24 * time.Hour)
	captured, err := capture.Capture(ctx, recovery.CaptureParams{BackupSetID: uuid.New(), ConsistencyPointAt: point, CreatedAt: point.Add(-time.Minute), RetainedUntil: point.Add(31 * 24 * time.Hour)})
	if err != nil {
		return err
	}
	// Backup create registers each candidate at admission; a set is
	// published only under a registered backup_set_id.
	if err := recovery.RecordBackupCandidate(ctx, pool, captured.BackupSetID, uuid.New(), point); err != nil {
		return err
	}
	backup, err := recovery.NewStore(pool).PublishCapturedBackup(ctx, captured)
	if err != nil {
		return err
	}
	manifest, err := os.ReadFile("/etc/cartulary/release-manifest.json")
	if err != nil {
		return err
	}
	digest := sha256.Sum256(manifest)
	destination, err := recoveryassembly.NewTransferDirectory(ctx, "/transfer-output/stale", uuid.New(), func(context.Context, uuid.UUID) (bool, error) { return false, nil })
	if err != nil {
		return err
	}
	defer destination.Close()
	catalog := recovery.NewBackupCatalog(recovery.NewStore(pool), storage, extension, state, position)
	verified, err := catalog.VerifyBackupSet(ctx, backup)
	if err != nil {
		return err
	}
	if err = catalog.ExportTransfer(ctx, verified, hex.EncodeToString(digest[:]), point.Add(time.Second), destination); err != nil {
		return err
	}
	if err = destination.Publish(ctx); err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"backup_set_id": backup.BackupSetID, "consistency_point_at": point, "fixture": "completed_export_after_source_retention_expiry"})
}
