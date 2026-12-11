package recovery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"sort"
	"strings"

	recoverystate "github.com/JochiRaider/cartulary/internal/platform/recoverystate"
)

// ObjectMember is one object an inventory lists. Exactly one of Open and
// OpenInSnapshot is set, and it says where the member's bytes live. Open reads
// a member held in a store; capture calls it after the snapshot has closed.
// OpenInSnapshot reads a member held in the database; capture calls it with
// the snapshot that listed the member, while that snapshot is open.
type ObjectMember struct {
	LogicalObjectID string
	StorageKey      string
	ContentType     string
	PlaintextBytes  int64
	PlaintextSHA256 string
	Open            func(context.Context) (io.ReadCloser, error)
	OpenInSnapshot  func(context.Context, Snapshot) (io.ReadCloser, error)
}

type ObjectInventoryProvider interface {
	OwnerID() string
	ObjectFamilyID() string
	InventoryAlgorithmID() string
	Inventory(context.Context, Snapshot) ([]ObjectMember, error)
}

type objectInventoryProvider struct {
	ownerID     string
	familyID    string
	algorithmID string
	inventory   func(context.Context, Snapshot) ([]ObjectMember, error)
}

func NewObjectInventoryProvider(
	ownerID string,
	familyID string,
	algorithmID string,
	inventory func(context.Context, Snapshot) ([]ObjectMember, error),
) ObjectInventoryProvider {
	return objectInventoryProvider{
		ownerID: ownerID, familyID: familyID, algorithmID: algorithmID, inventory: inventory,
	}
}

func (provider objectInventoryProvider) OwnerID() string {
	return provider.ownerID
}

func (provider objectInventoryProvider) ObjectFamilyID() string {
	return provider.familyID
}

func (provider objectInventoryProvider) InventoryAlgorithmID() string {
	return provider.algorithmID
}

func (provider objectInventoryProvider) Inventory(
	ctx context.Context,
	snapshot Snapshot,
) ([]ObjectMember, error) {
	if provider.inventory == nil {
		return nil, fmt.Errorf("%w: inventory function is missing", ErrInvalidBackup)
	}
	return provider.inventory(ctx, snapshot)
}

type ObjectSource interface {
	OpenRecoveryObject(context.Context, string) (io.ReadCloser, error)
	StatRecoveryObject(context.Context, string) (ObjectSourceInfo, error)
}

type ObjectSourceInfo struct {
	PlaintextBytes int64
}

func StoredObjectMember(
	source ObjectSource,
	logicalObjectID string,
	storageKey string,
	contentType string,
	plaintextBytes int64,
	plaintextSHA256 string,
) ObjectMember {
	return ObjectMember{
		LogicalObjectID: logicalObjectID,
		StorageKey:      storageKey,
		ContentType:     contentType,
		PlaintextBytes:  plaintextBytes,
		PlaintextSHA256: plaintextSHA256,
		Open: func(ctx context.Context) (io.ReadCloser, error) {
			if source == nil {
				return nil, fmt.Errorf("%w: object source is unavailable", ErrInvalidBackup)
			}
			return source.OpenRecoveryObject(ctx, storageKey)
		},
	}
}

func LogicalObjectID(prefix string, values ...string) string {
	sum := sha256.Sum256([]byte(strings.Join(values, "\x00")))
	return prefix + ":" + hex.EncodeToString(sum[:])
}

type ObjectInventoryCatalog struct {
	providers map[string]ObjectInventoryProvider
}

func NewObjectInventoryCatalog(
	stateCatalog *recoverystate.Catalog,
	providers ...ObjectInventoryProvider,
) (*ObjectInventoryCatalog, error) {
	if stateCatalog == nil {
		return nil, fmt.Errorf("%w: recovery-state catalog is required", ErrInvalidBackup)
	}
	if err := stateCatalog.ValidateFrozen(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidBackup, err)
	}
	expected := make(map[string]recoverystate.CatalogObjectFamily)
	for _, family := range stateCatalog.Document().ObjectFamilies {
		if family.BackupInclusion == recoverystate.InclusionRequired {
			expected[family.ObjectFamilyID] = family
		}
	}
	registered := make(map[string]ObjectInventoryProvider, len(providers))
	for _, provider := range providers {
		if provider == nil {
			return nil, fmt.Errorf("%w: nil object inventory provider", ErrInvalidBackup)
		}
		familyID := strings.TrimSpace(provider.ObjectFamilyID())
		family, admitted := expected[familyID]
		if !admitted {
			return nil, fmt.Errorf("%w: unclassified object family %q", ErrInvalidBackup, familyID)
		}
		if _, duplicate := registered[familyID]; duplicate {
			return nil, fmt.Errorf("%w: duplicate inventory provider for %q", ErrInvalidBackup, familyID)
		}
		if provider.OwnerID() != family.OwnerID ||
			family.InventoryAlgorithmID == nil ||
			provider.InventoryAlgorithmID() != *family.InventoryAlgorithmID {
			return nil, fmt.Errorf("%w: inventory provider does not match owner facts for %q", ErrInvalidBackup, familyID)
		}
		registered[familyID] = provider
	}
	if len(registered) != len(expected) {
		missing := make([]string, 0)
		for familyID := range expected {
			if registered[familyID] == nil {
				missing = append(missing, familyID)
			}
		}
		sort.Strings(missing)
		return nil, fmt.Errorf("%w: missing object inventory providers: %s", ErrInvalidBackup, strings.Join(missing, ", "))
	}
	return &ObjectInventoryCatalog{providers: registered}, nil
}

func validateObjectMember(member ObjectMember) error {
	if strings.TrimSpace(member.LogicalObjectID) == "" ||
		strings.TrimSpace(member.StorageKey) == "" ||
		strings.ContainsAny(member.StorageKey, "\x00\r\n") ||
		member.PlaintextBytes < 0 ||
		!validSHA256Hex(member.PlaintextSHA256) ||
		(member.Open == nil) == (member.OpenInSnapshot == nil) {
		return fmt.Errorf("%w: invalid object inventory member", ErrInvalidBackup)
	}
	if _, err := validateBackupContentType(member.ContentType); err != nil {
		return err
	}
	return nil
}
