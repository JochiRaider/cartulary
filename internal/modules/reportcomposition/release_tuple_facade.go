package reportcomposition

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ReleaseTuple struct {
	CompositionID      uuid.UUID
	CompositionVersion string
	CompositionSHA256  string
}

// ReleaseTupleError reports why a release tuple names no usable version: the
// tuple member at fault and its Table 12-E code. A composition version outside
// the vN grammar fails with CodeSchemaInvalid, which Reporting reports under
// its own field reason; a grammatical one that names no stored version fails
// with CodeVersionNotFound, as on every Composition route.
type ReleaseTupleError struct {
	Field string
	Code  ValidationCode
}

func (e *ReleaseTupleError) Error() string {
	return "reportcomposition: invalid release tuple: " + e.Field + ": " + e.Code.String()
}

// ResolveReleaseTupleTx returns the retained canonical bytes of the exact
// version a release tuple names. The resource must belong to the release's
// incident and template, and the version's row must carry the tuple's digest;
// otherwise it returns a *ReleaseTupleError. The bytes are then read as every
// stored version is (Table 6-A2): a version its reader refuses fails with the
// reader's *RenderSourceError, whose Code is the first finding, as freeze and
// preview answer it.
func ResolveReleaseTupleTx(ctx context.Context, tx pgx.Tx, expectedIncidentID uuid.UUID, expectedTemplateID string, expectedTemplateVersion string, tuple ReleaseTuple) ([]byte, error) {
	versionNumber, ok := selectedCompositionVersion(tuple.CompositionVersion)
	if !ok {
		return nil, &ReleaseTupleError{Field: "composition_version", Code: CodeSchemaInvalid}
	}

	row := tx.QueryRow(ctx, `
SELECT template_id, template_version
  FROM report_compositions
 WHERE composition_id = $1
   AND incident_id = $2
`, tuple.CompositionID, expectedIncidentID)
	var templateID string
	var templateVersion string
	if err := row.Scan(&templateID, &templateVersion); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &ReleaseTupleError{Field: "composition_id", Code: CodeNotFound}
		}
		return nil, err
	}
	if templateID != expectedTemplateID || templateVersion != expectedTemplateVersion {
		return nil, &ReleaseTupleError{Field: "composition_id", Code: CodeTemplateMismatch}
	}

	row = tx.QueryRow(ctx, `
SELECT composition_sha256, canonical_composition_bytes
  FROM report_composition_versions
 WHERE composition_id = $1
   AND composition_version = $2
`, tuple.CompositionID, versionNumber)
	var compositionSHA string
	var canonicalComposition []byte
	if err := row.Scan(&compositionSHA, &canonicalComposition); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &ReleaseTupleError{Field: "composition_version", Code: CodeVersionNotFound}
		}
		return nil, err
	}
	if compositionSHA != tuple.CompositionSHA256 {
		return nil, &ReleaseTupleError{Field: "composition_sha256", Code: CodeDigestMismatch}
	}
	resource := resourceRecord{CompositionID: tuple.CompositionID, IncidentID: expectedIncidentID, TemplateID: templateID, TemplateVersion: templateVersion}
	if _, err := decodeVersionSource(canonicalComposition, versionSourceBinding(resource, versionNumber, compositionSHA)); err != nil {
		return nil, err
	}
	return canonicalComposition, nil
}

// BindReleaseTupleTx records the version a release Reporting is creating in
// tx binds. The release is the binding's key, so the database refuses a
// second binding of one release.
func BindReleaseTupleTx(ctx context.Context, tx pgx.Tx, releaseID uuid.UUID, tuple ReleaseTuple, releaseScope string, now time.Time) error {
	// Reporting binds only a tuple ResolveReleaseTupleTx resolved, so the
	// version is a stored one; one that names none is a server fault.
	versionNumber, ok := selectedCompositionVersion(tuple.CompositionVersion)
	if !ok || versionNumber < 1 {
		return fmt.Errorf("reportcomposition: composition version %q names no stored version", tuple.CompositionVersion)
	}
	_, err := tx.Exec(ctx, `
INSERT INTO report_composition_release_bindings (
    composition_id, composition_version, composition_sha256, release_id, release_scope, created_at
)
VALUES ($1, $2, $3, $4, $5, $6)
`, tuple.CompositionID, versionNumber, tuple.CompositionSHA256, releaseID, releaseScope, now.UTC())
	return err
}

// ValidateRetainedReleaseBindingTx checks the companion's own retained pin.
// A nil tuple means that this release must have no Composition binding. It
// never inserts a missing binding or replaces a historical version.
func ValidateRetainedReleaseBindingTx(ctx context.Context, tx pgx.Tx, releaseID uuid.UUID, scope string, tuple *ReleaseTuple) error {
	invalid := errors.New("reportcomposition: inconsistent retained release binding")
	var version int64
	if tuple != nil {
		var ok bool
		if version, ok = selectedCompositionVersion(tuple.CompositionVersion); !ok {
			return invalid
		}
	}
	var id uuid.UUID
	var retainedVersion int64
	var digest, retainedScope string
	err := tx.QueryRow(ctx, `SELECT composition_id,composition_version,composition_sha256,release_scope FROM report_composition_release_bindings WHERE release_id=$1`, releaseID).Scan(&id, &retainedVersion, &digest, &retainedScope)
	if errors.Is(err, pgx.ErrNoRows) {
		if tuple != nil {
			return invalid
		}
		return nil
	}
	if err != nil {
		return err
	}
	if tuple == nil || id != tuple.CompositionID || retainedVersion != version || digest != tuple.CompositionSHA256 || retainedScope != scope {
		return invalid
	}
	return nil
}
