package entities_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
)

func TestEntityAliasHeadSchemaContract_Integration(t *testing.T) {
	harness := pgtest.Start(t)
	db := harness.BeginRollbackDBT(t, "entity-alias-head-contract")
	ctx := context.Background()

	var udtName string
	if err := db.QueryRow(ctx, `
SELECT udt_name
  FROM information_schema.columns
 WHERE table_schema = 'public'
   AND table_name = 'entity_aliases'
   AND column_name = 'normalized_text'
`).Scan(&udtName); err != nil {
		t.Fatalf("inspect alias type: %v", err)
	}
	if udtName != "text" {
		t.Fatalf("entity_aliases.normalized_text type = %q, want text", udtName)
	}

	actorID, incidentID, recordID := seedAliasHeadHost(t, db)
	// Two aliases of one record are one when their full case folds are equal,
	// and no other pair is: a capital dotted i does not fold to a plain i.
	for _, alias := range []string{"Case Alias", "Straße", "istanbul", "İstanbul"} {
		insertAliasHeadRow(t, db, uuid.New(), incidentID, recordID, actorID, alias)
	}
	for _, alias := range []string{"case alias", "STRASSE", "ISTANBUL"} {
		t.Run("case equivalent alias "+alias, func(t *testing.T) {
			tx, err := db.BeginTx(ctx, pgx.TxOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := tx.Rollback(ctx); err != nil {
					t.Fatalf("roll back rejected alias: %v", err)
				}
			}()
			if _, err := tx.Exec(ctx, `
INSERT INTO public.entity_aliases (
    entity_alias_id, incident_id, record_id, entity_type, raw_text,
    normalized_text, classification, created_by_user_id, created_at, deleted_at
) VALUES ($1, $2, $3, 'host', $4, $4, 'suggestion_only', $5, $6, NULL)
`, uuid.New(), incidentID, recordID, alias, actorID, time.Now().UTC()); err == nil || !strings.Contains(err.Error(), "entity_aliases_record_unique_idx") {
				t.Fatalf("case-equivalent active alias error = %v, want entity_aliases_record_unique_idx", err)
			}
		})
	}

	for name, fixture := range map[string]struct {
		text       string
		constraint string
	}{
		"empty":   {text: "", constraint: "entity_aliases_alias_text_nonempty_ck"},
		"control": {text: "bad\u0085alias", constraint: "entity_aliases_alias_text_controls_ck"},
		"long":    {text: strings.Repeat("x", 257), constraint: "entity_aliases_alias_text_length_ck"},
	} {
		t.Run(name, func(t *testing.T) {
			tx, err := db.BeginTx(ctx, pgx.TxOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := tx.Rollback(ctx); err != nil {
					t.Fatalf("roll back rejected alias: %v", err)
				}
			}()
			_, err = tx.Exec(ctx, `
INSERT INTO public.entity_aliases (
    entity_alias_id, incident_id, record_id, entity_type, raw_text,
    normalized_text, classification, created_by_user_id, created_at, deleted_at
) VALUES ($1, $2, $3, 'host', $4, $4, 'suggestion_only', $5, $6, NULL)
`, uuid.New(), incidentID, recordID, fixture.text, actorID, time.Now().UTC())
			if err == nil || !strings.Contains(err.Error(), fixture.constraint) {
				t.Fatalf("invalid alias error = %v, want %s", err, fixture.constraint)
			}
		})
	}
}

// TestEntityAliasKeyOfADeletedAlias_Integration proves that a deleted alias holds
// no key, and that restoring it takes the key again.
func TestEntityAliasKeyOfADeletedAlias_Integration(t *testing.T) {
	ctx := t.Context()
	db := pgtest.Start(t).BeginRollbackDBT(t, "entity-alias-deleted-key")
	actorID, incidentID, recordID := seedAliasHeadHost(t, db)
	deleted := uuid.New()
	insertAliasHeadRow(t, db, deleted, incidentID, recordID, actorID, "Straße")
	if _, err := db.Exec(ctx, `UPDATE public.entity_aliases SET deleted_at = now() WHERE entity_alias_id = $1`, deleted); err != nil {
		t.Fatal(err)
	}
	insertAliasHeadRow(t, db, uuid.New(), incidentID, recordID, actorID, "STRASSE")
	// The refusal ends the transaction of this test.
	if _, err := db.Exec(ctx, `UPDATE public.entity_aliases SET deleted_at = NULL WHERE entity_alias_id = $1`, deleted); err == nil || !strings.Contains(err.Error(), "entity_aliases_record_unique_idx") {
		t.Fatalf("restore of a deleted alias beside an equal one = %v, want entity_aliases_record_unique_idx", err)
	}
}

func seedAliasHeadHost(t *testing.T, db dbport.DB) (uuid.UUID, uuid.UUID, uuid.UUID) {
	t.Helper()
	actor := authstoretest.SeedActor(t, db, authstoretest.ActorAttributes{Email: "alias-head@example.test", DisplayName: "Alias Head"})
	incidentID := uuid.New()
	if _, err := db.Exec(context.Background(), `
INSERT INTO public.incidents (
    id, incident_key, incident_key_canonical, title, status,
    created_by_user_id, updated_by_user_id
) VALUES ($1, 'IR-ALIAS-HEAD', 'ir-alias-head', 'Alias head contract', 'active', $2, $2)
`, incidentID, actor.ID); err != nil {
		t.Fatalf("seed alias incident: %v", err)
	}
	recordID := uuid.New()
	entitytest.SeedHostRecord(t, db, incidentID, actor.ID, recordID, "Alias Host", "ALIAS-HOST", "", "")
	return actor.ID, incidentID, recordID
}

func insertAliasHeadRow(t *testing.T, db dbport.DB, aliasID uuid.UUID, incidentID uuid.UUID, recordID uuid.UUID, actorID uuid.UUID, text string) {
	t.Helper()
	if _, err := db.Exec(context.Background(), `
INSERT INTO public.entity_aliases (
    entity_alias_id, incident_id, record_id, entity_type, raw_text,
    normalized_text, classification, created_by_user_id, created_at, deleted_at
) VALUES ($1, $2, $3, 'host', $4, $4, 'suggestion_only', $5, $6, NULL)
`, aliasID, incidentID, recordID, text, actorID, time.Now().UTC()); err != nil {
		t.Fatalf("insert alias: %v", err)
	}
}
