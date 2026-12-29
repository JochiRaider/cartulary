package storetest

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/text/unicode/norm"

	"github.com/JochiRaider/cartulary/internal/modules/incidents"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/admissiontest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/mutationtest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type IncidentCreateSelector struct {
	ActorUserID uuid.UUID
	ClientTxnID string
	IncidentID  uuid.UUID
}

type IncidentCreateSideEffectCounts struct {
	BootstrapMembershipRows        int
	IncidentRows                   int
	IncidentWorkbookPreferenceRows int
	OwnerMutationRows              int
	RouteIdempotencyRows           int
	UserWorkbookPreferenceRows     int
}

type rowScanner interface {
	Scan(dest ...any) error
}

type ReplayDatabase struct {
	queryRow  func(context.Context, string, ...any) rowScanner
	mutations mutationtest.Database
}

func SQLReplayDatabase(db *sql.DB) ReplayDatabase {
	return ReplayDatabase{
		queryRow: func(ctx context.Context, query string, args ...any) rowScanner {
			return db.QueryRowContext(ctx, query, args...)
		},
		mutations: mutationtest.SQLDatabase(db),
	}
}

func PostgresReplayDatabase(db dbport.DB) ReplayDatabase {
	return ReplayDatabase{
		queryRow: func(ctx context.Context, query string, args ...any) rowScanner {
			return db.QueryRow(ctx, query, args...)
		},
		mutations: mutationtest.PostgresDatabase(db),
	}
}

func CreateIncidentInStore(
	t testing.TB,
	store *incidents.Application,
	actor authn.UserRecord,
	clientTxnID string,
	incidentKey string,
	title string,
) incidents.CreateIncidentResult {
	t.Helper()
	request := admissiontest.IncidentCreate(t, admissiontest.IncidentCreateInput{
		ClientTxnID: clientTxnID,
		IncidentKey: incidentKey,
		Title:       title,
	})

	result, err := store.CreateIncident(
		context.Background(),
		actor,
		request,
		"req-"+clientTxnID,
	)
	if err != nil {
		t.Fatalf("create incident in store: %v", err)
	}
	return result
}

func LookupUserByID(t testing.TB, pool dbport.DB, userID uuid.UUID) authn.UserRecord {
	t.Helper()

	store := authn.NewStore(pool)
	record, err := store.GetUserByID(context.Background(), userID)
	if err != nil {
		t.Fatalf("lookup user by id %s: %v", userID, err)
	}
	return record
}

func GetMembership(
	t testing.TB,
	db dbport.DB,
	incidentID uuid.UUID,
	userID uuid.UUID,
) incidents.MembershipRecord {
	t.Helper()

	var (
		rowIncidentID   pgtype.UUID
		rowUserID       pgtype.UUID
		displayName     string
		role            string
		joinedAt        pgtype.Timestamptz
		addedByUserID   pgtype.UUID
		updatedAt       pgtype.Timestamptz
		updatedByUserID pgtype.UUID
		version         int64
	)
	err := db.QueryRow(context.Background(), `
SELECT
    m.incident_id,
    m.user_id,
    u.display_name,
    m.role,
    m.joined_at,
    m.added_by_user_id,
    m.updated_at,
    m.updated_by_user_id,
    m.membership_version
FROM incident_memberships m
JOIN users u ON u.id = m.user_id
WHERE m.incident_id = $1 AND m.user_id = $2`, incidentID, userID).Scan(
		&rowIncidentID,
		&rowUserID,
		&displayName,
		&role,
		&joinedAt,
		&addedByUserID,
		&updatedAt,
		&updatedByUserID,
		&version,
	)
	if err != nil {
		t.Fatalf("get incident membership: %v", err)
	}
	if !rowIncidentID.Valid || !rowUserID.Valid || !joinedAt.Valid || !addedByUserID.Valid || !updatedAt.Valid {
		t.Fatal("get incident membership returned invalid required values")
	}

	record := incidents.MembershipRecord{
		IncidentID:        uuid.UUID(rowIncidentID.Bytes),
		UserID:            uuid.UUID(rowUserID.Bytes),
		DisplayName:       displayName,
		Role:              role,
		JoinedAt:          joinedAt.Time,
		AddedByUserID:     uuid.UUID(addedByUserID.Bytes),
		UpdatedAt:         updatedAt.Time,
		MembershipVersion: version,
	}
	if updatedByUserID.Valid {
		value := uuid.UUID(updatedByUserID.Bytes)
		record.UpdatedByUserID = &value
	}
	return record
}

// SnapshotIncidentCreateContent observes the complete bootstrap state in an
// isolated scenario database. Ordering makes equality independent of scan order;
// hashing keeps source and receipt payloads out of failure diagnostics. Ordinary
// authentication/session writes are outside incident-create effects.
func SnapshotIncidentCreateContent(t testing.TB, db ReplayDatabase) [32]byte {
	t.Helper()
	var content string
	if err := db.queryRow(context.Background(), `SELECT jsonb_build_object(
 'incidents',(SELECT coalesce(jsonb_agg(to_jsonb(i) ORDER BY id),'[]') FROM incidents i),
 'memberships',(SELECT coalesce(jsonb_agg(to_jsonb(m) ORDER BY incident_id,user_id),'[]') FROM incident_memberships m),
 'issued_versions',(SELECT coalesce(jsonb_agg(to_jsonb(v) ORDER BY incident_id,user_id),'[]') FROM incident_membership_versions v),
 'defaults',(SELECT coalesce(jsonb_agg(to_jsonb(p) ORDER BY incident_id),'[]') FROM incident_workbook_preferences p),
 'personal',(SELECT coalesce(jsonb_agg(to_jsonb(p) ORDER BY incident_id,user_id),'[]') FROM user_workbook_preferences p),
 'audit',(SELECT coalesce(jsonb_agg(to_jsonb(a) ORDER BY id),'[]') FROM deployment_admin_audit_events a WHERE event_source='incidents'),
 'audit_projections',(SELECT coalesce(jsonb_agg(to_jsonb(a) ORDER BY audit_event_id),'[]') FROM administrative_audit_projections a WHERE scope_kind='incident'),
 'receipts',(SELECT coalesce(jsonb_agg(to_jsonb(r) ORDER BY id),'[]') FROM route_idempotency r WHERE route_key='incidents.create')
 )::text`).Scan(&content); err != nil {
		t.Fatalf("snapshot incident-create content: %v", err)
	}
	return sha256.Sum256([]byte(content))
}

func CountIncidentCreateSideEffects(
	t testing.TB,
	db ReplayDatabase,
	selector IncidentCreateSelector,
) IncidentCreateSideEffectCounts {
	t.Helper()

	return IncidentCreateSideEffectCounts{
		BootstrapMembershipRows: queryReplayCount(
			t,
			db,
			`SELECT COUNT(*) FROM incident_memberships WHERE incident_id = $1 AND user_id = $2 AND role = 'admin'`,
			selector.IncidentID,
			selector.ActorUserID,
		),
		IncidentRows: queryReplayCount(
			t,
			db,
			`SELECT COUNT(*) FROM incidents WHERE id = $1`,
			selector.IncidentID,
		),
		IncidentWorkbookPreferenceRows: queryReplayCount(
			t,
			db,
			`SELECT COUNT(*) FROM incident_workbook_preferences WHERE incident_id = $1`,
			selector.IncidentID,
		),
		OwnerMutationRows: mutationtest.CountMutationArtifacts(
			t,
			db.mutations,
			mutationtest.MutationSelector{IncidentID: selector.IncidentID.String()},
			mutationtest.MutationOwnerIncidentResource,
			mutationtest.MutationOwnerIncidentMembership,
		),
		RouteIdempotencyRows: queryReplayCount(
			t,
			db,
			`SELECT COUNT(*) FROM route_idempotency WHERE route_key = 'incidents.create' AND actor_user_id::text = $1 AND scope_key = 'actor' AND client_txn_id = $2`,
			selector.ActorUserID.String(),
			selector.ClientTxnID,
		),
		UserWorkbookPreferenceRows: queryReplayCount(
			t,
			db,
			`SELECT COUNT(*) FROM user_workbook_preferences WHERE incident_id = $1 AND user_id = $2`,
			selector.IncidentID,
			selector.ActorUserID,
		),
	}
}

func queryReplayCount(t testing.TB, db ReplayDatabase, query string, args ...any) int {
	t.Helper()

	var count int
	if err := db.queryRow(context.Background(), query, args...).Scan(&count); err != nil {
		t.Fatalf("query replay count: %v", err)
	}
	return count
}

func QueryCount(t testing.TB, db dbport.DB, query string, args ...any) int {
	t.Helper()

	var count int
	if err := db.QueryRow(context.Background(), query, args...).Scan(&count); err != nil {
		t.Fatalf("query count: %v", err)
	}
	return count
}

func SeedMembership(t testing.TB, db dbport.DB, incidentID, userID uuid.UUID, role string, addedByUserID uuid.UUID) {
	t.Helper()
	seedMembership(t, func(query string, args ...any) error {
		_, err := db.Exec(context.Background(), query, args...)
		return err
	}, incidentID, userID, role, addedByUserID)
}

func SeedMembershipSQL(t testing.TB, db *sql.DB, incidentID, userID uuid.UUID, role string, addedByUserID uuid.UUID) {
	t.Helper()
	seedMembership(t, func(query string, args ...any) error {
		_, err := db.ExecContext(context.Background(), query, args...)
		return err
	}, incidentID, userID, role, addedByUserID)
}

// RestoreMembership puts a removed membership back under a newly issued
// version, as adding the member again does in the product. It reports a
// failure instead of ending a test, for fixtures that run without testing.TB.
// The member's Workbook preference object outlives a removal, in the product
// and here, so the restored member has it.
func RestoreMembership(ctx context.Context, db dbport.DB, incidentID, userID uuid.UUID, role string, addedByUserID uuid.UUID) error {
	_, err := db.Exec(ctx, writeMembership, incidentID, userID, role, addedByUserID)
	return err
}

func seedMembership(
	t testing.TB,
	exec func(string, ...any) error,
	incidentID uuid.UUID,
	userID uuid.UUID,
	role string,
	addedByUserID uuid.UUID,
) {
	t.Helper()

	if err := exec(writeMembership, incidentID, userID, role, addedByUserID); err != nil {
		t.Fatalf("seed incident membership: %v", err)
	}
}

const writeMembership = `
WITH issued AS (
    INSERT INTO incident_membership_versions (incident_id, user_id, last_version)
    VALUES ($1, $2, 1)
    ON CONFLICT (incident_id, user_id) DO UPDATE SET last_version =
        incident_membership_versions.last_version + CASE WHEN EXISTS (
            SELECT 1 FROM incident_memberships WHERE incident_id=$1 AND user_id=$2 AND role=$3
        ) THEN 0 ELSE 1 END
    RETURNING last_version
)
INSERT INTO incident_memberships (
    incident_id, user_id, role, joined_at, added_by_user_id,
    updated_at, updated_by_user_id, membership_version
)
SELECT $1, $2, $3, now(), $4, now(), $4, last_version FROM issued
ON CONFLICT (incident_id, user_id) DO UPDATE
SET role = EXCLUDED.role,
    membership_version = EXCLUDED.membership_version,
    updated_at = now(),
    updated_by_user_id = EXCLUDED.updated_by_user_id
`

// SeedIncidentMembershipSQL writes Incidents' rows only: an incident and its
// first admin. A test that needs a usable incident takes the composed
// storesupport fixture of the same name, which adds Workbook's objects.
func SeedIncidentMembershipSQL(t testing.TB, db *sql.DB, userID string, tag string) string {
	t.Helper()

	now := time.Now().UTC()
	incidentKey := norm.NFC.String(strings.TrimSpace(strings.ToUpper(strings.ReplaceAll(tag, "_", "-") + "-" + uuid.NewString()[:8])))
	var incidentID string
	if err := db.QueryRowContext(context.Background(), `
INSERT INTO incidents (
    incident_key, incident_key_canonical, title, status, created_by_user_id, created_at, updated_at, updated_by_user_id
)
VALUES ($1, $2, $3, 'active', $4, $5, $5, $4)
RETURNING id::text
`, incidentKey, incidentKey, "Auth socket "+tag, userID, now).Scan(&incidentID); err != nil {
		t.Fatalf("seed incident: %v", err)
	}
	if _, err := db.ExecContext(context.Background(), `
WITH issued AS (
    INSERT INTO incident_membership_versions (incident_id, user_id, last_version)
    VALUES ($1, $2, 1) RETURNING last_version
)
INSERT INTO incident_memberships (
    incident_id, user_id, role, joined_at, added_by_user_id, updated_at, updated_by_user_id, membership_version
)
SELECT $1, $2, 'admin', $3, $2, $3, $2, last_version FROM issued
`, incidentID, userID, now); err != nil {
		t.Fatalf("seed incident membership: %v", err)
	}
	return incidentID
}
