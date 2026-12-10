package extensioncodec

import (
	"bufio"
	"bytes"
	"container/heap"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"hash"
	"io"
	"sort"
	"strconv"
)

const (
	proofChunkEntries = 4096
	proofChunkBytes   = 4 << 20
	proofMergeFanIn   = 32
)

type Proof struct {
	ItemCount     int64
	ContentBytes  int64
	BindingDigest string
}

type Entries func(yield func(Entry) error) error

// Staging creates the private files that hold a proof's sorted parts. Every
// file it creates must be unnamed, so a proof leaves nothing in a directory
// however its process ends. Stage runs write against a file of at most maxBytes
// and returns the file's reader only after write succeeds. Closing the reader
// discards the file.
type Staging interface {
	Stage(ctx context.Context, maxBytes int64, write func(io.Writer) error) (io.ReadCloser, error)
}

// ComputeProof consumes one entry at a time and sorts only bounded chunks of
// identity/hash/length records. Each sorted chunk becomes one part, a staged
// file that holds no content bytes. Parts merge 32 at a time as they
// accumulate, level by level, so no level holds more than 31 waiting parts.
//
// Limits allow at most 1048576 items. A chunk closes at 4096 records or at
// 4 MiB of records of at most 4144 bytes each, so every chunk but the last
// holds at least 1013 records and a proof has at most 1036 chunks. Level 2
// therefore receives at most one part, and only once levels 0 and 1 have
// emptied into it. At most 64 staged files are open at once: a level-0
// merge's 32 inputs, the 31 parts waiting on level 1 and the merge's output.
// The item and identity bounds cap disk use, and a merge holds its inputs and
// its output together, so a proof uses at most twice its complete metadata.
//
// staging is borrowed. ComputeProof closes every part it staged before it
// returns, whatever its result.
func ComputeProof(ctx context.Context, bindingID, storageKind string, limits Limits, staging Staging, entries Entries) (proof Proof, resultErr error) {
	if ctx == nil || staging == nil || entries == nil || !validLogicalID(bindingID) || !limits.valid() ||
		(storageKind != "postgres" && storageKind != "object_store" && storageKind != "filesystem") {
		return Proof{}, ErrInvalidContract
	}
	if err := ctx.Err(); err != nil {
		return Proof{}, err
	}
	spool := &proofSpool{ctx: ctx, staging: staging}
	defer func() {
		if err := spool.close(); err != nil {
			proof = Proof{}
			resultErr = errors.Join(resultErr, err)
		}
	}()
	chunk := make([]proofRecord, 0, min(int(limits.MaxItems), proofChunkEntries))
	var chunkBytes, itemCount, contentBytes int64
	flush := func() error {
		if len(chunk) == 0 {
			return nil
		}
		sort.Slice(chunk, func(i, j int) bool { return bytes.Compare(chunk[i].identity, chunk[j].identity) < 0 })
		part, err := spool.stage(chunkBytes, func(yield func(proofRecord) error) error {
			for i, record := range chunk {
				if err := ctx.Err(); err != nil {
					return err
				}
				if i > 0 && bytes.Equal(chunk[i-1].identity, record.identity) {
					return ErrDuplicateIdentity
				}
				if err := yield(record); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
		clear(chunk)
		chunk = chunk[:0]
		chunkBytes = 0
		return spool.add(part)
	}
	admit := func(entry Entry) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if len(entry.Identity) == 0 {
			return ErrInvalidEntry
		}
		length := int64(len(entry.Content))
		if itemCount >= limits.MaxItems || len(entry.Identity) > 4096 || length > limits.MaxEntryBytes || length > limits.MaxBindingBytes-contentBytes {
			return ErrLimitExceeded
		}
		itemCount++
		contentBytes += length
		chunk = append(chunk, proofRecord{identity: append([]byte(nil), entry.Identity...), digest: sha256.Sum256(entry.Content), length: length})
		chunkBytes += proofRecordBytes(len(entry.Identity))
		if len(chunk) >= proofChunkEntries || chunkBytes >= proofChunkBytes {
			return flush()
		}
		return nil
	}
	var admissionErr error
	streamErr := entries(func(entry Entry) error {
		if admissionErr == nil {
			admissionErr = admit(entry)
		}
		return admissionErr
	})
	if err := errors.Join(streamErr, admissionErr); err != nil {
		return Proof{}, err
	}
	if err := flush(); err != nil {
		return Proof{}, err
	}
	parts, err := spool.finish()
	if err != nil {
		return Proof{}, err
	}
	digest := sha256.New()
	_, _ = digest.Write([]byte("cartulary.extension.binding.v1\x00"))
	hashProofFrame(digest, []byte(bindingID))
	hashProofFrame(digest, []byte(storageKind))
	hashProofFrame(digest, []byte(strconv.FormatInt(itemCount, 10)))
	var checkedItems, checkedBytes int64
	if err := mergeProofRecords(ctx, parts, func(record proofRecord) error {
		if record.length > limits.MaxEntryBytes || record.length > limits.MaxBindingBytes-checkedBytes {
			return ErrLimitExceeded
		}
		checkedItems++
		checkedBytes += record.length
		hashProofFrame(digest, record.identity)
		hashProofFrame(digest, record.digest[:])
		hashProofFrame(digest, []byte(strconv.FormatInt(record.length, 10)))
		return nil
	}); err != nil {
		return Proof{}, err
	}
	if err := ctx.Err(); err != nil {
		return Proof{}, err
	}
	if checkedItems != itemCount || checkedBytes != contentBytes {
		return Proof{}, ErrInvalidEntry
	}
	return Proof{ItemCount: itemCount, ContentBytes: contentBytes, BindingDigest: hex.EncodeToString(digest.Sum(nil))}, nil
}

// proofPart is one sorted run of records in a staged file.
type proofPart struct {
	file  io.ReadCloser
	bytes int64
}

// proofSpool owns every part of one proof that is still open. While entries
// arrive, levels[i] holds parts that each merge 32^i chunks; finish files its
// own merges on the top level.
type proofSpool struct {
	ctx     context.Context
	staging Staging
	levels  [][]proofPart
}

// stage writes one sorted part of at most size bytes. The caller owns the
// returned part.
func (spool *proofSpool) stage(size int64, emit func(yield func(proofRecord) error) error) (proofPart, error) {
	file, err := spool.staging.Stage(spool.ctx, size, func(w io.Writer) error {
		writer := bufio.NewWriterSize(w, 65536)
		if err := emit(func(record proofRecord) error { return writeProofRecord(writer, record) }); err != nil {
			return err
		}
		return writer.Flush()
	})
	if err != nil {
		return proofPart{}, err
	}
	return proofPart{file: file, bytes: size}, nil
}

// add files a new chunk's part on level 0. A level that reaches 32 parts
// merges them into one part on the next level, and so on upward.
func (spool *proofSpool) add(part proofPart) error {
	for level := 0; ; level++ {
		if level == len(spool.levels) {
			spool.levels = append(spool.levels, nil)
		}
		spool.levels[level] = append(spool.levels[level], part)
		if len(spool.levels[level]) < proofMergeFanIn {
			return nil
		}
		group := spool.levels[level]
		spool.levels[level] = nil
		merged, err := spool.merge(group)
		if err != nil {
			return err
		}
		part = merged
	}
}

// finish merges the smallest parts, which are on the lowest levels, until at
// most 32 remain, and returns those. The spool still owns them.
func (spool *proofSpool) finish() ([]proofPart, error) {
	for {
		parts := spool.open()
		if len(parts) <= proofMergeFanIn {
			return parts, nil
		}
		group := spool.takeLowest(min(proofMergeFanIn, len(parts)-proofMergeFanIn+1))
		merged, err := spool.merge(group)
		if err != nil {
			return nil, err
		}
		spool.levels[len(spool.levels)-1] = append(spool.levels[len(spool.levels)-1], merged)
	}
}

// merge writes one part holding every record of group, then closes group
// whatever the outcome. The caller owns the merged part.
func (spool *proofSpool) merge(group []proofPart) (proofPart, error) {
	var size int64
	for _, part := range group {
		size += part.bytes
	}
	merged, err := spool.stage(size, func(yield func(proofRecord) error) error {
		return mergeProofRecords(spool.ctx, group, yield)
	})
	if err := errors.Join(err, closeProofParts(group)); err != nil {
		if merged.file != nil {
			err = errors.Join(err, merged.file.Close())
		}
		return proofPart{}, err
	}
	return merged, nil
}

// open lists the parts the spool owns, lowest level first.
func (spool *proofSpool) open() []proofPart {
	parts := []proofPart{}
	for _, level := range spool.levels {
		parts = append(parts, level...)
	}
	return parts
}

// takeLowest removes count parts from the lowest levels and gives the caller
// ownership of them.
func (spool *proofSpool) takeLowest(count int) []proofPart {
	group := make([]proofPart, 0, count)
	for level := range spool.levels {
		take := min(count-len(group), len(spool.levels[level]))
		group = append(group, spool.levels[level][:take]...)
		spool.levels[level] = spool.levels[level][take:]
	}
	return group
}

// close discards every part the spool still owns.
func (spool *proofSpool) close() error {
	var err error
	for level, parts := range spool.levels {
		err = errors.Join(err, closeProofParts(parts))
		spool.levels[level] = nil
	}
	return err
}

func closeProofParts(parts []proofPart) error {
	var err error
	for _, part := range parts {
		err = errors.Join(err, part.file.Close())
	}
	return err
}

// proofRecordBytes is the encoded size of one record: the identity length,
// the identity, the content digest and the content length.
func proofRecordBytes(identityBytes int) int64 {
	return int64(identityBytes) + 48
}

func hashProofFrame(digest hash.Hash, value []byte) {
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(value)))
	_, _ = digest.Write(length[:])
	_, _ = digest.Write(value)
}

type proofRecord struct {
	identity []byte
	digest   [32]byte
	length   int64
}

func writeProofRecord(writer io.Writer, record proofRecord) error {
	var scalar [8]byte
	binary.BigEndian.PutUint64(scalar[:], uint64(len(record.identity)))
	for _, part := range [][]byte{scalar[:], record.identity, record.digest[:]} {
		if _, err := writer.Write(part); err != nil {
			return err
		}
	}
	binary.BigEndian.PutUint64(scalar[:], uint64(record.length))
	_, err := writer.Write(scalar[:])
	return err
}

func readProofRecord(reader io.Reader) (proofRecord, error) {
	var record proofRecord
	var scalar [8]byte
	if _, err := io.ReadFull(reader, scalar[:]); err != nil {
		return record, err
	}
	length := binary.BigEndian.Uint64(scalar[:])
	if length == 0 || length > 4096 {
		return record, ErrInvalidEntry
	}
	record.identity = make([]byte, int(length))
	for _, part := range [][]byte{record.identity, record.digest[:], scalar[:]} {
		if _, err := io.ReadFull(reader, part); err != nil {
			return proofRecord{}, err
		}
	}
	contentLength := binary.BigEndian.Uint64(scalar[:])
	if contentLength > 1<<63-1 {
		return proofRecord{}, ErrInvalidEntry
	}
	record.length = int64(contentLength)
	return record, nil
}

type proofCursor struct {
	reader *bufio.Reader
	record proofRecord
}

type proofHeap []*proofCursor

func (h proofHeap) Len() int { return len(h) }
func (h proofHeap) Less(i, j int) bool {
	return bytes.Compare(h[i].record.identity, h[j].record.identity) < 0
}
func (h proofHeap) Swap(i, j int)   { h[i], h[j] = h[j], h[i] }
func (h *proofHeap) Push(value any) { *h = append(*h, value.(*proofCursor)) }
func (h *proofHeap) Pop() any {
	old := *h
	value := old[len(old)-1]
	*h = old[:len(old)-1]
	return value
}

// mergeProofRecords yields the records of sorted parts in identity order. It
// reads each part once from its start and leaves closing the parts to their
// owner.
func mergeProofRecords(ctx context.Context, parts []proofPart, yield func(proofRecord) error) error {
	queue := proofHeap{}
	for _, part := range parts {
		if err := ctx.Err(); err != nil {
			return err
		}
		cursor := &proofCursor{reader: bufio.NewReaderSize(part.file, 65536)}
		record, err := readProofRecord(cursor.reader)
		if errors.Is(err, io.EOF) {
			continue
		}
		if err != nil {
			return err
		}
		cursor.record = record
		heap.Push(&queue, cursor)
	}
	var previous []byte
	for queue.Len() > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		cursor := heap.Pop(&queue).(*proofCursor)
		if bytes.Equal(previous, cursor.record.identity) {
			return ErrDuplicateIdentity
		}
		previous = append(previous[:0], cursor.record.identity...)
		if err := yield(cursor.record); err != nil {
			return err
		}
		record, err := readProofRecord(cursor.reader)
		if errors.Is(err, io.EOF) {
			continue
		}
		if err != nil {
			return err
		}
		cursor.record = record
		heap.Push(&queue, cursor)
	}
	return nil
}
