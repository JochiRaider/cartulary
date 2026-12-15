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

func stageBundleArchive(ctx context.Context, source io.ReaderAt, size int64, members *memberStore) error {
	source = stagedArchive{source: source}
	var magic [4]byte
	n, err := source.ReadAt(magic[:], 0)
	if err != nil && err != io.EOF {
		return err
	}
	switch {
	case n >= 4 && bytes.Equal(magic[:2], []byte("PK")):
		return stageZIP(ctx, source, size, members)
	case n >= 2 && magic[0] == 0x1f && magic[1] == 0x8b:
		input := bufio.NewReader(io.NewSectionReader(source, 0, size))
		gz, err := gzip.NewReader(input)
		if err != nil {
			return archiveVerdict(err, "unsupported_member_type")
		}
		defer gz.Close()
		gz.Multistream(false)
		if err := stageTAR(ctx, gz, size, members); err != nil {
			return err
		}
		if _, err := input.Peek(1); err != io.EOF {
			return archiveVerdict(err, "unsupported_member_type")
		}
		return nil
	default:
		return stageTAR(ctx, io.NewSectionReader(source, 0, size), size, members)
	}
}

func stageZIP(ctx context.Context, source io.ReaderAt, size int64, members *memberStore) error {
	if err := admitZIPDirectory(source, size, members.limits); err != nil {
		return err
	}
	archive, err := zip.NewReader(source, size)
	if err != nil {
		return archiveVerdict(err, "unsupported_member_type")
	}
	if err := checkMemberCount(len(archive.File), members.limits); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, file := range archive.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		kind, err := classifyZipMember(file)
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(file.Name, "/")
		if seen[name] {
			return &verificationError{ReasonCode: "malformed_manifest"}
		}
		seen[name] = true
		if kind == archiveMemberDirectory {
			if file.UncompressedSize64 != 0 {
				return &verificationError{ReasonCode: "unsupported_member_type"}
			}
			continue
		}
		if file.UncompressedSize64 > uint64(members.limits.IncidentBundles.MaxExtractedBytes-members.total) {
			return &verificationError{ReasonCode: "archive_extracted_bytes_exceeded"}
		}
		if err := checkCompressionRatio(members.total+int64(file.UncompressedSize64), size, members.limits); err != nil {
			return err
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

func stageTAR(ctx context.Context, source io.Reader, containerSize int64, members *memberStore) error {
	// Bound expanded framing too, including hidden PAX headers and trailing zero
	// blocks. Those bytes do not evade the normal extracted-member ceiling.
	maxMembers := members.limits.Archives.MaxMembers
	framing := &io.LimitedReader{R: source, N: members.limits.IncidentBundles.MaxExtractedBytes + maxMembers*1024 + incidentportability.MaxControlMemberBytes + 1}
	archive := tar.NewReader(framing)
	seen := map[string]bool{}
	count := 0
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		header, err := archive.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return archiveVerdict(err, "unsupported_member_type")
		}
		count++
		if err := checkMemberCount(count, members.limits); err != nil {
			return err
		}
		kind, err := classifyTarMember(header)
		if err != nil {
			return err
		}
		name := strings.TrimSuffix(header.Name, "/")
		if seen[name] {
			return &verificationError{ReasonCode: "malformed_manifest"}
		}
		seen[name] = true
		if kind == archiveMemberDirectory {
			if header.Size != 0 {
				return &verificationError{ReasonCode: "unsupported_member_type"}
			}
			continue
		}
		if header.Size < 0 || header.Size > members.limits.IncidentBundles.MaxExtractedBytes-members.total {
			return &verificationError{ReasonCode: "archive_extracted_bytes_exceeded"}
		}
		if err := checkCompressionRatio(members.total+header.Size, containerSize, members.limits); err != nil {
			return err
		}
		sealed, err := members.WriteMember(ctx, header.Name, archiveContentReader{source: archive})
		if err != nil {
			return memberContentVerdict(err)
		}
		if sealed.ByteSize != header.Size {
			return &verificationError{ReasonCode: "checksum_mismatch"}
		}
	}
	if count == 0 {
		return &verificationError{ReasonCode: "missing_required_file"}
	}
	var buf [copyBufferBytes]byte
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := framing.Read(buf[:])
		for _, b := range buf[:n] {
			if b != 0 {
				return &verificationError{ReasonCode: "unsupported_member_type"}
			}
		}
		if framing.N == 0 {
			return &verificationError{ReasonCode: "archive_extracted_bytes_exceeded"}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return archiveVerdict(err, "checksum_mismatch")
		}
	}
}

// Go's ZIP reader builds central-directory metadata before exposing members.
// Bound the declared directory count and bytes first, including ZIP64 archives.
func admitZIPDirectory(source io.ReaderAt, size int64, limits Limits) error {
	if size < 22 {
		return &verificationError{ReasonCode: "unsupported_member_type"}
	}
	tail := make([]byte, min(size, 65535+22))
	if _, err := source.ReadAt(tail, size-int64(len(tail))); err != nil {
		return err
	}
	index := -1
	for i := len(tail) - 22; i >= 0; i-- {
		if binary.LittleEndian.Uint32(tail[i:]) == 0x06054b50 && i+22+int(binary.LittleEndian.Uint16(tail[i+20:])) == len(tail) {
			index = i
			break
		}
	}
	if index < 0 {
		return &verificationError{ReasonCode: "unsupported_member_type"}
	}
	end := tail[index:]
	offset := size - int64(len(tail)) + int64(index)
	if binary.LittleEndian.Uint16(end[4:]) != 0 || binary.LittleEndian.Uint16(end[6:]) != 0 {
		return &verificationError{ReasonCode: "unsupported_member_type"}
	}
	count := uint64(binary.LittleEndian.Uint16(end[10:]))
	directoryBytes := uint64(binary.LittleEndian.Uint32(end[12:]))
	directoryOffset := uint64(binary.LittleEndian.Uint32(end[16:]))
	if count == 65535 || directoryBytes == 0xffffffff || directoryOffset == 0xffffffff {
		var locator [20]byte
		if offset < 20 {
			return &verificationError{ReasonCode: "unsupported_member_type"}
		}
		if _, err := source.ReadAt(locator[:], offset-20); err != nil {
			return err
		}
		if binary.LittleEndian.Uint32(locator[:]) != 0x07064b50 || binary.LittleEndian.Uint32(locator[4:]) != 0 || binary.LittleEndian.Uint32(locator[16:]) != 1 {
			return &verificationError{ReasonCode: "unsupported_member_type"}
		}
		position := binary.LittleEndian.Uint64(locator[8:])
		if position > uint64(offset-20) || uint64(offset-20)-position < 56 {
			return &verificationError{ReasonCode: "unsupported_member_type"}
		}
		var record [56]byte
		if _, err := source.ReadAt(record[:], int64(position)); err != nil {
			return err
		}
		if binary.LittleEndian.Uint32(record[:]) != 0x06064b50 || binary.LittleEndian.Uint64(record[4:]) < 44 || binary.LittleEndian.Uint32(record[16:]) != 0 || binary.LittleEndian.Uint32(record[20:]) != 0 {
			return &verificationError{ReasonCode: "unsupported_member_type"}
		}
		count = binary.LittleEndian.Uint64(record[32:])
		directoryBytes = binary.LittleEndian.Uint64(record[40:])
		directoryOffset = binary.LittleEndian.Uint64(record[48:])
		if binary.LittleEndian.Uint64(record[24:]) != count {
			return &verificationError{ReasonCode: "unsupported_member_type"}
		}
	} else if uint64(binary.LittleEndian.Uint16(end[8:])) != count {
		return &verificationError{ReasonCode: "unsupported_member_type"}
	}
	maximum := uint64(limits.Archives.MaxMembers)
	if count > maximum {
		return &verificationError{ReasonCode: "archive_member_count_exceeded"}
	}
	if directoryBytes > uint64(incidentportability.MaxControlMemberBytes) || directoryOffset > uint64(size) || directoryBytes > uint64(size)-directoryOffset {
		return &verificationError{ReasonCode: "malformed_manifest"}
	}
	// Do not trust the EOCD count to bound allocation: count the actual records
	// with fixed scratch storage before archive/zip constructs its file slice.
	directory := io.NewSectionReader(source, int64(directoryOffset), int64(directoryBytes))
	var actual uint64
	for {
		var header [46]byte
		n, err := io.ReadFull(directory, header[:])
		if err == io.EOF && n == 0 {
			break
		}
		if err != nil {
			return archiveVerdict(err, "malformed_manifest")
		}
		if binary.LittleEndian.Uint32(header[:]) != 0x02014b50 {
			return &verificationError{ReasonCode: "malformed_manifest"}
		}
		actual++
		if actual > maximum {
			return &verificationError{ReasonCode: "archive_member_count_exceeded"}
		}
		skip := int64(binary.LittleEndian.Uint16(header[28:])) + int64(binary.LittleEndian.Uint16(header[30:])) + int64(binary.LittleEndian.Uint16(header[32:]))
		if _, err := io.CopyN(io.Discard, directory, skip); err != nil {
			return archiveVerdict(err, "malformed_manifest")
		}
	}
	if actual != count {
		return &verificationError{ReasonCode: "malformed_manifest"}
	}
	return nil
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
		return &verificationError{ReasonCode: "checksum_mismatch"}
	}
	return nil
}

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
	switch header.Typeflag {
	case tar.TypeDir:
		return archiveMemberDirectory, nil
	case tar.TypeReg:
		return archiveMemberFile, nil
	default:
		return archiveMemberFile, &verificationError{ReasonCode: "unsupported_member_type"}
	}
}

func checkCompressionRatio(extracted int64, compressed int64, limits Limits) error {
	max := limits.Archives.MaxCompressionRatio
	if compressed <= 0 {
		compressed = 1
	}
	const maxInt64 = int64(^uint64(0) >> 1)
	if compressed <= maxInt64/max && extracted > compressed*max {
		return &verificationError{ReasonCode: "archive_compression_ratio_exceeded"}
	}
	return nil
}

func safeArchiveMemberPath(pathName string, isDirectory bool) bool {
	if !isDirectory {
		return safeBundlePath(pathName)
	}
	return safeBundlePath(strings.TrimSuffix(pathName, "/"))
}
