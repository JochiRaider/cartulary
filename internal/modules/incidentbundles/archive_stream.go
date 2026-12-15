package incidentbundles

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"math"
	"strings"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
)

// stageBundleArchive accepts one current container without guessing another
// decoder after a recognized container fails. Logical bundle-version admission
// follows catalog verification and never enables a legacy format reader. An
// empty upload reads as a TAR stream with no members.

// copyBufferBytes is the buffer each archive copy and digest loop reads into.
const copyBufferBytes = 32 * 1024

func stageBundleArchive(ctx context.Context, source io.ReaderAt, size int64, limits Limits, members *memberStore) error {
	source = stagedArchive{source: source}
	var magic [4]byte
	n, err := source.ReadAt(magic[:], 0)
	if err != nil && err != io.EOF {
		return err
	}
	switch {
	case n >= 4 && bytes.Equal(magic[:2], []byte("PK")):
		return stageZIP(ctx, source, size, limits, members)
	case n >= 2 && magic[0] == 0x1f && magic[1] == 0x8b:
		input := bufio.NewReader(io.NewSectionReader(source, 0, size))
		gz, err := gzip.NewReader(input)
		if err != nil {
			return archiveVerdict(err, "unsupported_member_type")
		}
		defer gz.Close()
		gz.Multistream(false)
		return stageTAR(ctx, gz, size, limits, members, func() error {
			if _, err := input.Peek(1); err != io.EOF {
				return archiveVerdict(err, "unsupported_member_type")
			}
			return nil
		})
	default:
		return stageTAR(ctx, io.NewSectionReader(source, 0, size), size, limits, members, nil)
	}
}

// stageZIP judges a ZIP on its central directory before reading any entry:
// the directory's layout and the member count, then the declared extracted
// total, then the entry defects. Only a container with none of them is staged,
// where a faulty member encoding is checksum_mismatch.
func stageZIP(ctx context.Context, source io.ReaderAt, size int64, limits Limits, members *memberStore) error {
	count, err := admitZIPDirectory(source, size, limits)
	if err != nil {
		return err
	}
	archive, err := zip.NewReader(source, size)
	if err != nil {
		return archiveVerdict(err, "unsupported_member_type")
	}
	// Admission's layout makes the two walks agree. A reader that walked
	// other headers would be reading another archive.
	if len(archive.File) != count {
		return &verificationError{ReasonCode: "malformed_manifest"}
	}
	entries := newContainerEntries(limits, size)
	for _, file := range archive.File {
		if err := entries.addEntry(file.UncompressedSize64); err != nil {
			return err
		}
	}
	directories := make([]bool, len(archive.File))
	for index, file := range archive.File {
		kind, defect := classifyZipMember(file)
		directories[index] = kind == archiveMemberDirectory
		entries.noteEntry(file.Name, defect, directories[index] && file.UncompressedSize64 != 0)
	}
	if err := entries.verdict(); err != nil {
		return err
	}
	for index, file := range archive.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		if directories[index] {
			continue
		}
		input, err := file.Open()
		if err != nil {
			return archiveVerdict(err, "checksum_mismatch")
		}
		sealed, writeErr := members.WriteMember(ctx, file.Name, archiveContentReader{source: input})
		closeErr := input.Close()
		if writeErr != nil {
			return memberContentVerdict(writeErr)
		}
		if closeErr != nil {
			return closeErr
		}
		if sealed.ByteSize != int64(file.UncompressedSize64) {
			return &verificationError{ReasonCode: "checksum_mismatch"}
		}
	}
	return nil
}

// stageTAR reads a TAR stream once, to its end. A declared extracted total
// past the container's byte ceiling, or a stream that expands past its read
// bound, reports the ceiling at once; a header or stream that cannot be read
// reports its structure or encoding reason; end, when given, checks the
// enclosing stream's end. Only then are the member count, the member
// catalog's bound and the entry defects judged. Entries are staged as they are
// read until the first defect, the member limit or the catalog's bound, after
// which the stream is read on without staging. A header's name may share the
// memory of its whole PAX block, so the catalog keeps a copy of it.
func stageTAR(ctx context.Context, source io.Reader, containerSize int64, limits Limits, members *memberStore, end func() error) error {
	entries := newContainerEntries(limits, containerSize)
	stream := &io.LimitedReader{R: source, N: entries.readBound()}
	// streamFault is the reason for a failed read: the ceiling once the read
	// bound is spent, the given reason otherwise.
	streamFault := func(err error, reason string) error {
		if stream.N == 0 {
			return entries.ceilingVerdict()
		}
		return archiveVerdict(err, reason)
	}
	archive := tar.NewReader(stream)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		header, err := archive.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return streamFault(err, "unsupported_member_type")
		}
		if header.Size < 0 {
			return &verificationError{ReasonCode: "unsupported_member_type"}
		}
		if err := entries.addEntry(uint64(header.Size)); err != nil {
			return err
		}
		if entries.countExceeded() {
			continue
		}
		kind, defect := classifyTarMember(header)
		directory := kind == archiveMemberDirectory
		name := strings.Clone(header.Name)
		if !entries.noteEntry(name, defect, directory && header.Size != 0) || directory {
			continue
		}
		sealed, err := members.WriteMember(ctx, name, archiveContentReader{source: archive})
		if err != nil {
			if stream.N == 0 {
				return entries.ceilingVerdict()
			}
			return memberContentVerdict(err)
		}
		if sealed.ByteSize != header.Size {
			return &verificationError{ReasonCode: "checksum_mismatch"}
		}
	}
	var buf [copyBufferBytes]byte
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := stream.Read(buf[:])
		for _, b := range buf[:n] {
			if b != 0 {
				return &verificationError{ReasonCode: "unsupported_member_type"}
			}
		}
		if stream.N == 0 {
			return entries.ceilingVerdict()
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return archiveVerdict(err, "checksum_mismatch")
		}
	}
	if end != nil {
		if err := end(); err != nil {
			return err
		}
	}
	return entries.verdict()
}

// containerEntries chooses a container's reason independently of its entry
// order (Core 01 REQ-01-642, Core 04 AC-503). The extracted total is a sum,
// so it passes the ceiling whatever the order; the member count is a count;
// the member catalog's name bytes are a sum; and of the entry defects the one
// at the smallest path is reported, at one path an unsafe path before a type
// defect before a repeat.
type containerEntries struct {
	limits Limits
	// ceiling is the lower of the extracted-byte ceiling and the compression
	// ratio ceiling for the container's size, and ceilingReason its reason;
	// the extracted-byte reason on a tie.
	ceiling       int64
	ceilingReason string
	count         int64
	extracted     int64
	paths         map[string]struct{}
	// nameBytes counts the bytes of the distinct paths in paths. The member
	// catalog holds them for the whole attempt, so they share one control
	// bound, the one a ZIP central directory has (Core 01 REQ-01-686).
	nameBytes       int64
	catalogExceeded bool
	defect          *verificationError
	defectPath      string
}

func newContainerEntries(limits Limits, containerSize int64) *containerEntries {
	entries := &containerEntries{
		limits:        limits,
		ceiling:       limits.IncidentBundles.MaxExtractedBytes,
		ceilingReason: "archive_extracted_bytes_exceeded",
		paths:         map[string]struct{}{},
	}
	if ratio := compressionRatioCeiling(containerSize, limits); ratio < entries.ceiling {
		entries.ceiling, entries.ceilingReason = ratio, "archive_compression_ratio_exceeded"
	}
	return entries
}

// compressionRatioCeiling is the most a container of containerSize bytes may
// extract to under the ratio limit. An empty container counts as one byte.
func compressionRatioCeiling(containerSize int64, limits Limits) int64 {
	compressed := max(containerSize, 1)
	if compressed > math.MaxInt64/limits.Archives.MaxCompressionRatio {
		return math.MaxInt64
	}
	return compressed * limits.Archives.MaxCompressionRatio
}

// readBound is the most a TAR stream of the container may expand to: the
// ceiling, each admissible member's framing, one control member's worth of
// trailing blocks and the byte that tells an exact end from an overrun.
// Limits.validate keeps it within int64. A stream that reaches it expands
// past any admissible container of its size, so it reports the ceiling.
func (c *containerEntries) readBound() int64 {
	return c.ceiling + c.limits.Archives.MaxMembers*tarMemberFramingBytes + incidentportability.MaxControlMemberBytes + 1
}

func (c *containerEntries) ceilingVerdict() error {
	return &verificationError{ReasonCode: c.ceilingReason}
}

// addEntry counts one entry and its declared extracted size, and reports the
// ceiling once the extracted total passes it.
func (c *containerEntries) addEntry(size uint64) error {
	c.count++
	if size > uint64(c.ceiling-c.extracted) {
		return c.ceilingVerdict()
	}
	c.extracted += int64(size)
	return nil
}

// countExceeded reports whether the entries outnumber the member limit. No
// later entry is noted or staged: the count is reported before any defect.
func (c *containerEntries) countExceeded() bool {
	return c.count > c.limits.Archives.MaxMembers
}

// entryDefectRanks orders the defects of entries at one path.
var entryDefectRanks = map[string]int{"invalid_member_path": 0, "unsupported_member_type": 1, "malformed_manifest": 2}

// noteEntry records an entry's own defect, a directory's content or a repeat
// of its path, ignoring a directory's final slash, and reports whether the
// entry may be staged: it has no defect and no entry before it had one. Once
// the catalog's names pass their bound, no entry is noted or staged: the
// bound is reported before any defect.
func (c *containerEntries) noteEntry(name string, defect error, directoryContent bool) bool {
	if c.catalogExceeded {
		return false
	}
	path := strings.TrimSuffix(name, "/")
	_, repeated := c.paths[path]
	if !repeated {
		c.nameBytes += int64(len(path))
		if c.nameBytes > incidentportability.MaxControlMemberBytes {
			c.catalogExceeded = true
			return false
		}
		c.paths[path] = struct{}{}
	}
	var verdict *verificationError
	switch {
	case defect != nil:
		if !errors.As(defect, &verdict) {
			verdict = &verificationError{ReasonCode: "unsupported_member_type"}
		}
	case directoryContent:
		verdict = &verificationError{ReasonCode: "unsupported_member_type"}
	case repeated:
		verdict = &verificationError{ReasonCode: "malformed_manifest"}
	default:
		return c.defect == nil
	}
	if c.defect == nil || path < c.defectPath ||
		(path == c.defectPath && entryDefectRanks[verdict.ReasonCode] < entryDefectRanks[c.defect.ReasonCode]) {
		c.defect, c.defectPath = verdict, path
	}
	return false
}

// verdict reports, once every entry has been read, the member count, then the
// member catalog's bound, then the defect at the smallest path, then a
// container with no entry.
func (c *containerEntries) verdict() error {
	if c.countExceeded() {
		return &verificationError{ReasonCode: "archive_member_count_exceeded"}
	}
	if c.catalogExceeded {
		return &verificationError{ReasonCode: "malformed_manifest"}
	}
	if c.defect != nil {
		return c.defect
	}
	if c.count == 0 {
		return &verificationError{ReasonCode: "missing_required_file"}
	}
	return nil
}

// admitZIPDirectory accepts only the layout the exporter writes: no archive
// comment, the end record in the last 22 bytes, the ZIP64 end record and its
// locator directly before it when present, and the central directory ending
// where those records begin. archive/zip takes the last end record whose
// comment fits, may rebase the directory, and reads directory headers from
// the directory's offset until the first non-header, comparing their number
// with the declared count only modulo 65,536. In this layout it walks exactly
// the headers counted here, so the count bounds what it allocates. It returns
// that count.
func admitZIPDirectory(source io.ReaderAt, size int64, limits Limits) (int, error) {
	const endBytes, locatorBytes, end64Bytes = 22, 20, 56
	unsupported := &verificationError{ReasonCode: "unsupported_member_type"}
	if size < endBytes {
		return 0, unsupported
	}
	endOffset := size - endBytes
	var end [endBytes]byte
	if _, err := source.ReadAt(end[:], endOffset); err != nil {
		return 0, err
	}
	if binary.LittleEndian.Uint32(end[:]) != 0x06054b50 || binary.LittleEndian.Uint16(end[20:]) != 0 {
		return 0, unsupported
	}
	if binary.LittleEndian.Uint16(end[4:]) != 0 || binary.LittleEndian.Uint16(end[6:]) != 0 {
		return 0, unsupported
	}
	count := uint64(binary.LittleEndian.Uint16(end[10:]))
	directoryBytes := uint64(binary.LittleEndian.Uint32(end[12:]))
	directoryOffset := uint64(binary.LittleEndian.Uint32(end[16:]))
	directoryEnd := uint64(endOffset)
	// archive/zip looks for ZIP64 records under exactly this condition.
	if count == 0xffff || directoryBytes == 0xffffffff || directoryOffset == 0xffffffff {
		if endOffset < end64Bytes+locatorBytes {
			return 0, unsupported
		}
		directoryEnd = uint64(endOffset - end64Bytes - locatorBytes)
		var trailer [end64Bytes + locatorBytes]byte
		if _, err := source.ReadAt(trailer[:], int64(directoryEnd)); err != nil {
			return 0, err
		}
		record, locator := trailer[:end64Bytes], trailer[end64Bytes:]
		if binary.LittleEndian.Uint32(locator) != 0x07064b50 || binary.LittleEndian.Uint32(locator[4:]) != 0 ||
			binary.LittleEndian.Uint64(locator[8:]) != directoryEnd || binary.LittleEndian.Uint32(locator[16:]) != 1 {
			return 0, unsupported
		}
		if binary.LittleEndian.Uint32(record) != 0x06064b50 || binary.LittleEndian.Uint64(record[4:]) != end64Bytes-12 ||
			binary.LittleEndian.Uint32(record[16:]) != 0 || binary.LittleEndian.Uint32(record[20:]) != 0 {
			return 0, unsupported
		}
		count = binary.LittleEndian.Uint64(record[32:])
		directoryBytes = binary.LittleEndian.Uint64(record[40:])
		directoryOffset = binary.LittleEndian.Uint64(record[48:])
		if binary.LittleEndian.Uint64(record[24:]) != count {
			return 0, unsupported
		}
	} else if uint64(binary.LittleEndian.Uint16(end[8:])) != count {
		return 0, unsupported
	}
	maximum := uint64(limits.Archives.MaxMembers)
	if count > maximum {
		return 0, &verificationError{ReasonCode: "archive_member_count_exceeded"}
	}
	if directoryBytes > uint64(incidentportability.MaxControlMemberBytes) {
		return 0, &verificationError{ReasonCode: "malformed_manifest"}
	}
	if directoryOffset > directoryEnd || directoryEnd-directoryOffset != directoryBytes {
		return 0, unsupported
	}
	// Count the records with fixed scratch storage before archive/zip builds
	// its file slice: the declared count alone does not bound the walk.
	directory := io.NewSectionReader(source, int64(directoryOffset), int64(directoryBytes))
	var actual uint64
	for {
		var header [46]byte
		n, err := io.ReadFull(directory, header[:])
		if err == io.EOF && n == 0 {
			break
		}
		if err != nil {
			return 0, archiveVerdict(err, "malformed_manifest")
		}
		if binary.LittleEndian.Uint32(header[:]) != 0x02014b50 {
			return 0, &verificationError{ReasonCode: "malformed_manifest"}
		}
		actual++
		if actual > maximum {
			return 0, &verificationError{ReasonCode: "archive_member_count_exceeded"}
		}
		skip := int64(binary.LittleEndian.Uint16(header[28:])) + int64(binary.LittleEndian.Uint16(header[30:])) + int64(binary.LittleEndian.Uint16(header[32:]))
		if _, err := io.CopyN(io.Discard, directory, skip); err != nil {
			return 0, archiveVerdict(err, "malformed_manifest")
		}
	}
	if actual != count {
		return 0, &verificationError{ReasonCode: "malformed_manifest"}
	}
	return int(count), nil
}

func writeZIPMembers(ctx context.Context, output io.Writer, members incidentportability.MemberReader) error {
	archive := zip.NewWriter(output)
	for _, member := range members.Members() {
		if err := ctx.Err(); err != nil {
			return err
		}
		header := &zip.FileHeader{Name: member.Path, Method: zip.Store}
		header.SetMode(0600)
		header.Modified = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)
		destination, err := archive.CreateHeader(header)
		if err != nil {
			return err
		}
		source, _, err := members.OpenMember(ctx, member.Path)
		if err != nil {
			return err
		}
		n, writeErr := io.CopyBuffer(destination, source, make([]byte, copyBufferBytes))
		closeErr := source.Close()
		if writeErr != nil {
			return writeErr
		}
		if closeErr != nil {
			return closeErr
		}
		if n != member.ByteSize {
			return &verificationError{ReasonCode: "checksum_mismatch"}
		}
	}
	return archive.Close()
}

// Verify the exact admitted upload before container decoding. Archive member
// checksums do not bind an otherwise valid replacement archive to its receipt.
func verifyStagedArchiveDigest(ctx context.Context, source io.ReaderAt, size int64, expected string) error {
	input := io.NewSectionReader(source, 0, size)
	digest := sha256.New()
	var buffer [copyBufferBytes]byte
	var read int64
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := input.Read(buffer[:])
		if n > 0 {
			_, _ = digest.Write(buffer[:n])
			read += int64(n)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return &stagedReadError{err: err}
		}
	}
	if read != size || hex.EncodeToString(digest.Sum(nil)) != expected {
		return errStagedDigestMismatch
	}
	return nil
}

// errStagedDigestMismatch reports a staged upload unlike the digest the server
// computed at its receipt. The server's storage changed the bytes, so it is a
// fault of the server, never a verdict on the bundle (Core 01 REQ-01-486).
var errStagedDigestMismatch = errors.New("incident bundle: staged upload differs from the digest computed at its receipt")

// stagedReadError is a failure to read the staged upload itself: a fault of
// the server's storage, never a verdict on the submitted bundle.
type stagedReadError struct{ err error }

func (e *stagedReadError) Error() string {
	return "incident bundle: read staged upload: " + e.err.Error()
}
func (e *stagedReadError) Unwrap() error { return e.err }

// stagedArchive reads the staged upload and marks every read failure other
// than its end as a stagedReadError. Container decoders turn their source's
// errors into format verdicts, so the mark is what keeps a storage fault
// from being reported as a malformed bundle.
type stagedArchive struct{ source io.ReaderAt }

func (a stagedArchive) ReadAt(p []byte, offset int64) (int, error) {
	n, err := a.source.ReadAt(p, offset)
	if err != nil && err != io.EOF {
		err = &stagedReadError{err: err}
	}
	return n, err
}

// archiveVerdict is the rejection with reason, unless err is or wraps a
// failure to read the staged upload, which it returns unchanged.
func archiveVerdict(err error, reason string) error {
	var read *stagedReadError
	if errors.As(err, &read) {
		return err
	}
	return &verificationError{ReasonCode: reason}
}

// archiveContentReader reads one member's bytes out of its container. Every
// read failure other than a staged-upload read failure is a fault in the
// member's encoding (a corrupt stream, a checksum, a truncated entry), which
// it marks as an archiveContentError.
type archiveContentReader struct{ source io.Reader }

func (r archiveContentReader) Read(p []byte) (int, error) {
	n, err := r.source.Read(p)
	if err != nil && err != io.EOF {
		var read *stagedReadError
		if !errors.As(err, &read) {
			err = &archiveContentError{err: err}
		}
	}
	return n, err
}

type archiveContentError struct{ err error }

func (e *archiveContentError) Error() string {
	return "incident bundle: member encoding: " + e.err.Error()
}
func (e *archiveContentError) Unwrap() error { return e.err }

// memberContentVerdict classifies a member write failure: a fault in the
// member's encoding is checksum_mismatch, and anything else, a storage fault
// or a staging limit verdict, is returned unchanged.
func memberContentVerdict(err error) error {
	var content *archiveContentError
	if errors.As(err, &content) {
		return &verificationError{ReasonCode: "checksum_mismatch"}
	}
	return err
}

type archiveMemberKind int

const (
	archiveMemberFile archiveMemberKind = iota
	archiveMemberDirectory
)

func classifyZipMember(member *zip.File) (archiveMemberKind, error) {
	isDirectory := member.FileInfo().IsDir() || strings.HasSuffix(member.Name, "/")
	if !safeArchiveMemberPath(member.Name, isDirectory) {
		return archiveMemberFile, &verificationError{ReasonCode: "invalid_member_path"}
	}
	modeType := member.FileInfo().Mode().Type()
	if isDirectory {
		if modeType != 0 && !member.FileInfo().IsDir() {
			return archiveMemberFile, &verificationError{ReasonCode: "unsupported_member_type"}
		}
		return archiveMemberDirectory, nil
	}
	if modeType != 0 {
		return archiveMemberFile, &verificationError{ReasonCode: "unsupported_member_type"}
	}
	return archiveMemberFile, nil
}

func classifyTarMember(header *tar.Header) (archiveMemberKind, error) {
	isDirectory := header.Typeflag == tar.TypeDir
	if !safeArchiveMemberPath(header.Name, isDirectory) {
		return archiveMemberFile, &verificationError{ReasonCode: "invalid_member_path"}
	}
	switch {
	case header.Typeflag == tar.TypeDir:
		return archiveMemberDirectory, nil
	case header.Typeflag == tar.TypeReg && !gnuSparseMember(header):
		return archiveMemberFile, nil
	default:
		return archiveMemberFile, &verificationError{ReasonCode: "unsupported_member_type"}
	}
}

// gnuSparseMember reports a PAX GNU sparse member. archive/tar keeps its type
// regular, takes its name and size from its sparse records and raises its
// data faults only when it is read, so it is refused by its records, as an
// old GNU sparse member is by its type.
func gnuSparseMember(header *tar.Header) bool {
	for key := range header.PAXRecords {
		if strings.HasPrefix(key, "GNU.sparse.") {
			return true
		}
	}
	return false
}

func safeArchiveMemberPath(pathName string, isDirectory bool) bool {
	if !isDirectory {
		return safeBundlePath(pathName)
	}
	return safeBundlePath(strings.TrimSuffix(pathName, "/"))
}
