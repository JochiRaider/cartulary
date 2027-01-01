package database_migrations

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	canonicalLineageID       = "cartulary.prod_ddl_rebaseline.v6"
	canonicalLineageBoundary = "prod_ddl_rebaseline_v6"
)

// The filename rule, the directive rule and SchemaHash below each have a
// counterpart for authors in tools/database-migrations. The tests of both
// languages run the same cases, tools/database-migrations/shared-cases.json.
var migrationFilenamePattern = regexp.MustCompile(`^([0-9]{5})_[a-z0-9]+(?:_[a-z0-9]+)*\.sql$`)

// Source is a validated migration catalog of one lineage. It holds its own copy
// of every migration, so the bytes that were validated are the bytes that run.
// Callers see neither the SQL nor where it came from.
type Source struct {
	migrations      []sourceMigration
	lineageID       string
	lineageBoundary string
}

type sourceMigration struct {
	version  int64
	filename string
	body     []byte
}

// BuildCanonicalEmbedded copies and validates the canonical embedded catalog.
// Lineage identity is fixed inside the owner and cannot be selected by callers.
func BuildCanonicalEmbedded(fsys fs.FS, root string) (*Source, error) {
	return buildSource(fsys, root, canonicalLineageID, canonicalLineageBoundary)
}

func buildSource(fsys fs.FS, root string, lineageID string, lineageBoundary string) (*Source, error) {
	if nilMigrationCapability(fsys) {
		return nil, errors.New("migration source filesystem is nil")
	}
	if root == "" || !fs.ValidPath(root) || path.Clean(root) != root {
		return nil, errors.New("migration source root is invalid")
	}
	if lineageID == "" || lineageBoundary == "" {
		return nil, errors.New("migration source lineage metadata is required")
	}
	entries, err := fs.ReadDir(fsys, root)
	if err != nil {
		return nil, fmt.Errorf("read migration source root: %w", err)
	}
	if len(entries) == 0 {
		return nil, errors.New("migration source catalog is empty")
	}

	migrations := make([]sourceMigration, 0, len(entries))
	for _, entry := range entries {
		migration, err := readSourceMigration(fsys, root, entry)
		if err != nil {
			return nil, err
		}
		migrations = append(migrations, migration)
	}
	sort.Slice(migrations, func(left, right int) bool { return migrations[left].version < migrations[right].version })
	for index, migration := range migrations {
		if want := int64(index + 1); migration.version != want {
			return nil, fmt.Errorf("migration source versions are not contiguous: got %05d want %05d", migration.version, want)
		}
	}
	return &Source{migrations: migrations, lineageID: lineageID, lineageBoundary: lineageBoundary}, nil
}

func readSourceMigration(fsys fs.FS, root string, entry fs.DirEntry) (sourceMigration, error) {
	if !entry.Type().IsRegular() {
		return sourceMigration{}, fmt.Errorf("migration source contains unexpected entry %q", entry.Name())
	}
	match := migrationFilenamePattern.FindStringSubmatch(entry.Name())
	if match == nil {
		return sourceMigration{}, fmt.Errorf("migration source filename %q is invalid", entry.Name())
	}
	version, err := strconv.ParseInt(match[1], 10, 64)
	if err != nil {
		return sourceMigration{}, fmt.Errorf("migration source version in %q is invalid", entry.Name())
	}
	body, err := fs.ReadFile(fsys, path.Join(root, entry.Name()))
	if err != nil {
		return sourceMigration{}, fmt.Errorf("read migration source file %q: %w", entry.Name(), err)
	}
	if err := validateMigrationMarkers(entry.Name(), body); err != nil {
		return sourceMigration{}, err
	}
	return sourceMigration{version: version, filename: entry.Name(), body: body}, nil
}

// validateMigrationMarkers admits one Up and one Down section with balanced
// statement blocks. A line that holds "+goose" must be one of the four directives
// below, letter for letter. Goose accepts other spellings, so a looser rule could
// pass over a directive that Goose then obeys: NO TRANSACTION, above all, lets a
// migration stop half way.
func validateMigrationMarkers(name string, body []byte) error {
	upSeen, downSeen, inStatement := false, false, false
	for _, line := range strings.Split(string(body), "\n") {
		if !strings.Contains(line, "+goose") {
			continue
		}
		valid := false
		switch line {
		case "-- +goose Up":
			valid = !upSeen && !downSeen && !inStatement
			upSeen = true
		case "-- +goose Down":
			valid = upSeen && !downSeen && !inStatement
			downSeen = true
		case "-- +goose StatementBegin":
			valid = upSeen && !inStatement
			inStatement = true
		case "-- +goose StatementEnd":
			valid = inStatement
			inStatement = false
		}
		if !valid {
			return fmt.Errorf("migration source file %q has an unsupported or misplaced directive %q", name, line)
		}
	}
	if !upSeen || !downSeen || inStatement {
		return fmt.Errorf("migration source file %q must contain one Up and one Down section with balanced statement blocks", name)
	}
	return nil
}

// validateSource refuses a Source that buildSource did not make.
func validateSource(source *Source) error {
	if source == nil || len(source.migrations) == 0 {
		return errors.New("migration source is invalid")
	}
	return nil
}

func (source *Source) headVersion() int64 {
	return source.migrations[len(source.migrations)-1].version
}

// SchemaHash identifies the schema that Goose, at libraryVersion, makes from
// source. The test harness keys its prepared databases with it.
func SchemaHash(source *Source, libraryVersion string) (string, error) {
	if err := validateSource(source); err != nil {
		return "", err
	}
	if strings.TrimSpace(libraryVersion) == "" {
		return "", errors.New("migration schema hash library version is required")
	}
	hash := sha256.New()
	write := func(part []byte) {
		_, _ = hash.Write(part)
		_, _ = hash.Write([]byte{0})
	}
	write([]byte("cartulary-postgres-migrate/goose/" + libraryVersion))
	for _, migration := range source.migrations {
		write([]byte(migration.filename))
		write(migration.body)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// sourceFiles serves the validated bytes to Goose, which lists files by pattern
// and reads them.
type sourceFiles []sourceMigration

func (files sourceFiles) Glob(pattern string) ([]string, error) {
	var names []string
	for _, migration := range files {
		matched, err := path.Match(pattern, migration.filename)
		if err != nil {
			return nil, err
		}
		if matched {
			names = append(names, migration.filename)
		}
	}
	return names, nil
}

func (files sourceFiles) Open(name string) (fs.File, error) {
	for _, migration := range files {
		if migration.filename == name {
			return sourceFile{bytes.NewReader(migration.body)}, nil
		}
	}
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

type sourceFile struct{ *bytes.Reader }

func (sourceFile) Stat() (fs.FileInfo, error) { return nil, errors.ErrUnsupported }
func (sourceFile) Close() error               { return nil }
