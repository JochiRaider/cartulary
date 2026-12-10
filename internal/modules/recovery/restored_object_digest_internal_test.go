package recovery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
)

// TestRestoredEvidenceDigestReadIsBounded_Unit checks that the restored Evidence
// digest streams each object and reads at most one byte past its recorded
// size. An object far longer than its record fails after that one byte.
func TestRestoredEvidenceDigestReadIsBounded_Unit(t *testing.T) {
	body := []byte("restored evidence body")
	sum := sha256.Sum256(body)
	sha := hex.EncodeToString(sum[:])
	for _, test := range []struct {
		name     string
		length   int64
		byteSize int64
		hash     string
		wantRead int64
		wantErr  error
	}{
		{name: "recorded size", length: int64(len(body)), byteSize: int64(len(body)), hash: sha, wantRead: int64(len(body))},
		{name: "longer than its record", length: 64 << 20, byteSize: 16, wantRead: 17, wantErr: ErrInvalidBackupArtifact},
		{name: "shorter than its record", length: 8, byteSize: int64(len(body)), wantRead: 8, wantErr: ErrInvalidBackupArtifact},
		{name: "negative record", length: int64(len(body)), byteSize: -1, wantRead: 0, wantErr: ErrInvalidBackupArtifact},
		{name: "digest mismatch", length: int64(len(body)), byteSize: int64(len(body)), hash: sha256Hex([]byte("other")), wantRead: int64(len(body)), wantErr: ErrInvalidBackupArtifact},
	} {
		t.Run(test.name, func(t *testing.T) {
			reader := &countingObjectReader{body: body, length: test.length}
			object := EvidenceObjectState{StorageKey: "evidence/blob", ByteSize: test.byteSize}
			if test.hash != "" {
				object.ExpectedSHA256Hex = &test.hash
			}
			digest, count, err := verifyRestoredBlobRowsDetailed(
				context.Background(),
				restoredObjectsProvider{objects: []EvidenceObjectState{object}},
				restoredObjectStore{reader: reader},
			)
			if reader.read != test.wantRead {
				t.Fatalf("bytes read got %d want %d", reader.read, test.wantRead)
			}
			if !reader.closed {
				t.Fatal("restored object reader was not closed")
			}
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Fatalf("restored object check got %v want %v", err, test.wantErr)
				}
				return
			}
			want := sha256.Sum256([]byte(object.StorageKey + ":" + sha + "\n"))
			if err != nil || count != 1 || digest != hex.EncodeToString(want[:]) {
				t.Fatalf("restored object digest got (%q, %d, %v) want (%q, 1, nil)", digest, count, err, hex.EncodeToString(want[:]))
			}
		})
	}
	t.Run("object manifest size bound", func(t *testing.T) {
		// Capture and restore apply the same bound: a manifest of exactly
		// maxObjectManifestBytes is written and read, and one byte more is not.
		if err := requireObjectManifestSize(maxObjectManifestBytes); err != nil {
			t.Fatalf("manifest at the bound rejected: %v", err)
		}
		if err := requireObjectManifestSize(maxObjectManifestBytes + 1); !errors.Is(err, ErrInvalidBackup) {
			t.Fatalf("manifest over the bound: %v", err)
		}
		// The reader rejects an oversized manifest from its proof, before it
		// touches storage; this service has none.
		service := &RestoreService{}
		_, err := service.readObjectManifest(context.Background(), BackupIntegrityManifest{}, nil, ArtifactProof{PlaintextBytes: maxObjectManifestBytes + 1})
		if !errors.Is(err, ErrInvalidBackup) {
			t.Fatalf("oversized manifest read: %v", err)
		}
	})
}

// countingObjectReader serves length bytes, repeating body, and counts the
// bytes handed out.
type countingObjectReader struct {
	body   []byte
	length int64
	read   int64
	closed bool
}

func (reader *countingObjectReader) Read(buffer []byte) (int, error) {
	if reader.read >= reader.length {
		return 0, io.EOF
	}
	if remaining := reader.length - reader.read; int64(len(buffer)) > remaining {
		buffer = buffer[:remaining]
	}
	for index := range buffer {
		buffer[index] = reader.body[(reader.read+int64(index))%int64(len(reader.body))]
	}
	reader.read += int64(len(buffer))
	return len(buffer), nil
}

func (reader *countingObjectReader) Close() error {
	reader.closed = true
	return nil
}

type restoredObjectsProvider struct {
	objects []EvidenceObjectState
}

func (provider restoredObjectsProvider) ListRequiredRecoveryObjects(context.Context) ([]EvidenceObjectState, error) {
	return provider.objects, nil
}

// restoredObjectStore serves its one reader. Other Store methods are not used.
type restoredObjectStore struct {
	objectstore.Store
	reader io.ReadCloser
}

func (store restoredObjectStore) ReadObject(context.Context, string, objectstore.ReadOptions) (io.ReadCloser, objectstore.ObjectInfo, error) {
	return store.reader, objectstore.ObjectInfo{}, nil
}
