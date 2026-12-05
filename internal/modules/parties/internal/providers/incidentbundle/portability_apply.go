package incidentbundle

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	partysource "github.com/JochiRaider/cartulary/internal/modules/parties/internal/source"
)

func applyPreparedPartyImportTx(
	ctx context.Context,
	tx pgx.Tx,
	prepared preparedPartyImport,
	importContext sourceport.ImportContext,
	descriptor sourceport.Descriptor,
) error {
	if !prepared.matches(importContext) || tx == nil {
		return sourceport.ErrPreparedBinding
	}
	return prepared.walk(ctx, importContext, func(row partyPortableRow) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		affected, err := partysource.InsertSourceRowTx(ctx, tx, row.RecordID, row.IncidentID, row.Values)
		if err != nil {
			return classifyPartyPortableApplyError(descriptor, err)
		}
		if affected != 1 {
			return descriptor.DeclaredFailure(invariantSourceIdentity)
		}
		return nil
	})
}

// The parties table constraints and the SQLSTATEs a bundle row insert maps to
// a declared failure. A claim conflict is classified by the source package.
const (
	partiesKeyConstraint      = "parties_pkey"
	partiesEnvelopeConstraint = "parties_record_envelope_fkey"
	partiesIncidentConstraint = "parties_incident_id_fkey"
	sqlstateCheckViolation    = "23514"
	sqlstateNotNullViolation  = "23502"
)

func classifyPartyPortableApplyError(descriptor sourceport.Descriptor, err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	var postgresError *pgconn.PgError
	if !errors.As(err, &postgresError) {
		return fmt.Errorf("insert Party bundle row: %w", err)
	}
	switch {
	case postgresError.ConstraintName == partiesKeyConstraint:
		return descriptor.DeclaredFailure(invariantSourceIdentity)
	case partysource.IsActiveKeyClaimConflict(err):
		return descriptor.DeclaredFailure(invariantIdentityLifecycle)
	case postgresError.ConstraintName == partiesEnvelopeConstraint || postgresError.ConstraintName == partiesIncidentConstraint:
		return descriptor.DeclaredFailure(invariantEnvelopeTypeScope)
	case postgresError.Code == sqlstateCheckViolation || postgresError.Code == sqlstateNotNullViolation:
		return descriptor.DeclaredFailure(invariantIdentityLifecycle)
	default:
		return fmt.Errorf("insert Party bundle row: %w", err)
	}
}
