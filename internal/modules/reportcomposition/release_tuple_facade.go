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

// ReleaseTupleError reports the tuple member that failed resolution and its
// Table 12-E code. A composition version that is not of the form vN fails
// with CodeSchemaInvalid; Reporting reports it under its own field reason.
type ReleaseTupleError struct {
	Field string
	Code  ValidationCode
}

func (e *ReleaseTupleError) Error() string {
	return "reportcomposition: invalid release tuple: " + e.Field + ": " + e.Code.String()
}

// ResolveReleaseTupleTx returns the retained canonical bytes of the exact
// version a release tuple names, after checking that the version belongs to
// the release's incident and template and that its bytes are the ones its
// digest pins.
func ResolveReleaseTupleTx(ctx context.Context, tx pgx.Tx, expectedIncidentID uuid.UUID, expectedTemplateID string, expectedTemplateVersion string, tuple ReleaseTuple) ([]byte, error) {
	versionNumber, ok := parseCompositionVersion(tuple.CompositionVersion)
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
	source, decodeErr := DecodeRenderSource(canonicalComposition)
	if decodeErr != nil || source.SchemaID != CompositionSchemaID || source.IncidentID != expectedIncidentID.String() || source.CompositionID != tuple.CompositionID.String() || source.CompositionVersion == nil || *source.CompositionVersion != tuple.CompositionVersion || source.CompositionSHA256 == nil || *source.CompositionSHA256 != compositionSHA {
		return nil, &ReleaseTupleError{Field: "composition_sha256", Code: CodeDigestMismatch}
	}
	if source.TemplateID != expectedTemplateID || source.TemplateVersion != expectedTemplateVersion {
		return nil, &ReleaseTupleError{Field: "composition_id", Code: CodeTemplateMismatch}
	}

	return canonicalComposition, nil
}

func BindReleaseTupleTx(ctx context.Context, tx pgx.Tx, releaseID uuid.UUID, tuple ReleaseTuple, releaseScope string, now time.Time) error {
	versionNumber, ok := parseCompositionVersion(tuple.CompositionVersion)
	if !ok {
		return fmt.Errorf("reportcomposition: invalid composition version %q", tuple.CompositionVersion)
	}
	_, err := tx.Exec(ctx, `
INSERT INTO report_composition_release_bindings (
    composition_id, composition_version, composition_sha256, release_id, release_scope, created_at
)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (composition_id, composition_version, release_id) DO NOTHING
`, tuple.CompositionID, versionNumber, tuple.CompositionSHA256, releaseID, releaseScope, now.UTC())
	if err != nil {
		return err
	}
	return ValidateRetainedReleaseBindingTx(ctx, tx, releaseID, releaseScope, &tuple)
}

// ValidateRetainedReleaseBindingTx checks the companion's own retained pin.
// A nil tuple means that this release must have no Composition binding. It
// never inserts a missing binding or replaces a historical version.
func ValidateRetainedReleaseBindingTx(ctx context.Context, tx pgx.Tx, releaseID uuid.UUID, scope string, tuple *ReleaseTuple) error {
	invalid := errors.New("reportcomposition: inconsistent retained release binding")
	var version int64
	if tuple != nil {
		var ok bool
		if version, ok = parseCompositionVersion(tuple.CompositionVersion); !ok {
			return invalid
		}
	}
	rows, err := tx.Query(ctx, `SELECT composition_id,composition_version,composition_sha256,release_scope FROM report_composition_release_bindings WHERE release_id=$1 ORDER BY composition_id,composition_version LIMIT 2`, releaseID)
	if err != nil {
		return err
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		count++
		var id uuid.UUID
		var retainedVersion int64
		var digest, retainedScope string
		if err := rows.Scan(&id, &retainedVersion, &digest, &retainedScope); err != nil {
			return err
		}
		if tuple == nil || count != 1 || id != tuple.CompositionID || retainedVersion != version || digest != tuple.CompositionSHA256 || retainedScope != scope {
			return invalid
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if (tuple != nil) != (count == 1) {
		return invalid
	}
	return nil
}
