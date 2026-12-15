package portabilitysupport

import (
	"archive/zip"
	"bytes"
	"io"
	"io/fs"
	"maps"
	"slices"
	"testing"
)

// ZipMember is one member of a test archive, in archive order. Mode is zero
// for a regular file; any other mode is written as it stands, so a case can
// build a symlink or directory member. Names may repeat.
type ZipMember struct {
	Name string
	Data []byte
	Mode fs.FileMode
}

// ReadZip returns an archive's members in archive order.
func ReadZip(t testing.TB, archive []byte) []ZipMember {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatalf("open zip: %v", err)
	}
	members := make([]ZipMember, 0, len(reader.File))
	for _, file := range reader.File {
		opened, err := file.Open()
		if err != nil {
			t.Fatalf("open zip member %s: %v", file.Name, err)
		}
		data, err := io.ReadAll(opened)
		_ = opened.Close()
		if err != nil {
			t.Fatalf("read zip member %s: %v", file.Name, err)
		}
		member := ZipMember{Name: file.Name, Data: data}
		if mode := file.Mode(); mode.Type() != 0 {
			member.Mode = mode
		}
		members = append(members, member)
	}
	return members
}

// WriteZip writes members in the given order: a regular file deflated, any
// other mode stored with its mode bits.
func WriteZip(t testing.TB, members []ZipMember) []byte {
	t.Helper()
	var output bytes.Buffer
	writer := zip.NewWriter(&output)
	for _, member := range members {
		var destination io.Writer
		var err error
		if member.Mode == 0 {
			destination, err = writer.Create(member.Name)
		} else {
			header := &zip.FileHeader{Name: member.Name}
			header.SetMode(member.Mode)
			destination, err = writer.CreateHeader(header)
		}
		if err != nil {
			t.Fatalf("create zip member %s: %v", member.Name, err)
		}
		if _, err := destination.Write(member.Data); err != nil {
			t.Fatalf("write zip member %s: %v", member.Name, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	return output.Bytes()
}

// ZipFiles returns an archive's members by name. It fails on a repeated name,
// which a map cannot hold.
func ZipFiles(t testing.TB, archive []byte) map[string][]byte {
	t.Helper()
	members := ReadZip(t, archive)
	files := make(map[string][]byte, len(members))
	for _, member := range members {
		if _, repeated := files[member.Name]; repeated {
			t.Fatalf("zip member %s repeats", member.Name)
		}
		files[member.Name] = member.Data
	}
	return files
}

// FilesZip writes regular files in path order, so equal maps give equal bytes.
func FilesZip(t testing.TB, files map[string][]byte) []byte {
	t.Helper()
	members := make([]ZipMember, 0, len(files))
	for _, name := range slices.Sorted(maps.Keys(files)) {
		members = append(members, ZipMember{Name: name, Data: files[name]})
	}
	return WriteZip(t, members)
}

// RewriteZip rewrites an archive member by member. transform returns a
// member's replacement bytes, or false to drop it.
func RewriteZip(t testing.TB, archive []byte, transform func(name string, data []byte) ([]byte, bool)) []byte {
	t.Helper()
	members := ReadZip(t, archive)
	kept := members[:0]
	for _, member := range members {
		data, keep := transform(member.Name, member.Data)
		if !keep {
			continue
		}
		member.Data = data
		kept = append(kept, member)
	}
	return WriteZip(t, kept)
}

// AppendZip rewrites an archive with members appended after its own.
func AppendZip(t testing.TB, archive []byte, members ...ZipMember) []byte {
	t.Helper()
	return WriteZip(t, append(ReadZip(t, archive), members...))
}

// ZipFile returns the bytes of the archive's one member named name.
func ZipFile(t testing.TB, archive []byte, name string) []byte {
	t.Helper()
	var found []ZipMember
	for _, member := range ReadZip(t, archive) {
		if member.Name == name {
			found = append(found, member)
		}
	}
	if len(found) != 1 {
		t.Fatalf("zip holds %d members named %s, want 1", len(found), name)
	}
	return found[0].Data
}

// AppendZipFile rewrites an archive with one regular file appended.
func AppendZipFile(t testing.TB, archive []byte, name string, data []byte) []byte {
	t.Helper()
	return AppendZip(t, archive, ZipMember{Name: name, Data: data})
}
