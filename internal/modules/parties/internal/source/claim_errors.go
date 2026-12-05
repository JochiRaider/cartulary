package source

import (
	"errors"
	"slices"

	"github.com/jackc/pgx/v5/pgconn"
)

const (
	MatchCrossKeyExactMatch = "cross_key_exact_match"
	MatchExactKeyClaimed    = "exact_match_key_claimed"
)

// The Postgres unique_violation and deadlock_detected SQLSTATEs.
const (
	sqlstateUniqueViolation  = "23505"
	sqlstateDeadlockDetected = "40P01"
)

// The active-key claim table's uniqueness constraints: one claim per key, and
// one claim per record and key kind.
const (
	claimKeyConstraint       = "party_active_key_claims_pkey"
	claimRecordKeyConstraint = "party_active_key_claims_record_key_unique"
)

// IsActiveKeyClaimConflict reports whether err is a unique violation of an
// active-key claim: another active Party, or another claim of the same record,
// already holds the key.
func IsActiveKeyClaimConflict(err error) bool {
	var postgresError *pgconn.PgError
	return errors.As(err, &postgresError) && postgresError.Code == sqlstateUniqueViolation &&
		(postgresError.ConstraintName == claimKeyConstraint || postgresError.ConstraintName == claimRecordKeyConstraint)
}

// IsDeadlock reports whether PostgreSQL aborted the transaction to break a
// deadlock. Claim tuples and Party records are not always locked in the same
// order (see CompareRecordIDs), so a Party write can be chosen as the victim.
func IsDeadlock(err error) bool {
	var postgresError *pgconn.PgError
	return errors.As(err, &postgresError) && postgresError.Code == sqlstateDeadlockDetected
}

// MatchConflictError is deliberately value-free. The Parties root re-exports
// this closed semantic error; boundary adapters may expose only its reason and
// sorted field keys.
type MatchConflictError struct {
	ReasonCode           string
	ConflictingFieldKeys []string
}

func (e *MatchConflictError) Error() string { return "parties: exact-match conflict" }

func newMatchConflict(reason string, fields []string) *MatchConflictError {
	fields = append([]string(nil), fields...)
	slices.Sort(fields)
	fields = slices.Compact(fields)
	return &MatchConflictError{ReasonCode: reason, ConflictingFieldKeys: fields}
}

func adaptActiveKeyClaimError(err error, fields []string) error {
	if err == nil {
		return nil
	}
	if IsActiveKeyClaimConflict(err) {
		return newMatchConflict(MatchExactKeyClaimed, fields)
	}
	return err
}
