package entities_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
	"time"

	contractentities "github.com/JochiRaider/cartulary/internal/gen/contractentities"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/google/uuid"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"

	assessmenttest "github.com/JochiRaider/cartulary/internal/modules/assessments/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	"github.com/JochiRaider/cartulary/internal/modules/entities/merge"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	linktest "github.com/JochiRaider/cartulary/internal/modules/links/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/platform/querypage"
)

func TestExplicitEntityMerge_Unit(t *testing.T) {
	t.Run("envelope discovery preserves scope before typed source admission", func(t *testing.T) {
		h := storesupport.StartStore(t, "merge-envelope-discovery")
		actor := authstoretest.SeedActor(t, h.DB, authstoretest.ActorAttributes{Email: "merge-envelope@example.test", DisplayName: "Envelope discovery"})
		incident := storesupport.CreateIncidentInStore(t, h.DB, actor, "merge-envelope-incident", "IR-MERGE-ENVELOPE", "Merge envelope discovery")
		left, right, missing := uuid.New(), uuid.New(), uuid.New()
		// No Timeline typed rows: route scope and unsupported-type admission belong
		// to the current envelope, independently of subtype presence.
		envelopetest.SeedRecordEnvelope(t, h.DB, incident.ID, actor.ID, left, "timeline_event")
		envelopetest.SeedRecordEnvelope(t, h.DB, incident.ID, actor.ID, right, "timeline_event")
		store := newEntityTestTimelineBundle(t, h.DB).EntityMergeStore
		for _, id := range []uuid.UUID{left, right} {
			got, err := store.GetMergeRouteIncident(t.Context(), id)
			if err != nil || got != incident.ID {
				t.Fatalf("known envelope incident=%s error=%v", got, err)
			}
		}
		if got, err := store.GetMergeRouteIncident(t.Context(), missing); !errors.Is(err, merge.ErrMergeTargetNotFound) || got != uuid.Nil {
			t.Fatalf("missing envelope incident=%s error=%v", got, err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if got, err := store.GetMergeRouteIncident(ctx, left); !errors.Is(err, context.Canceled) || got != uuid.Nil {
			t.Fatalf("canceled lookup incident=%s error=%v", got, err)
		}
		for _, loser := range []uuid.UUID{right, missing} {
			_, err := store.MergeEntity(t.Context(), actor, left, merge.MergeRequest{LoserRecordID: loser, SurvivorBaseRowVersion: 1, LoserBaseRowVersion: 1, ClientTxnID: "merge-envelope-" + loser.String()}, []byte(loser.String()), "merge-envelope-request", time.Now().UTC())
			if loser == missing {
				if !errors.Is(err, merge.ErrMergeTargetNotFound) {
					t.Fatalf("missing target error=%v", err)
				}
			} else {
				var rejected *merge.MergePreconditionError
				if !errors.As(err, &rejected) || rejected.ReasonCode != "unsupported_record_type" || len(rejected.Details) != 1 || rejected.Details["record_type"] != "timeline_event" {
					t.Fatalf("envelope type admission=%#v", err)
				}
			}
		}
		var untouched bool
		if err := h.DB.QueryRow(t.Context(), `SELECT
 (SELECT count(*) FROM records WHERE record_id=ANY($1::uuid[]) AND row_version=1)=2
 AND NOT EXISTS(SELECT 1 FROM record_revisions WHERE record_id=ANY($1::uuid[]))
 AND NOT EXISTS(SELECT 1 FROM change_sets WHERE incident_id=$2 AND source='entities.records.merge')
 AND NOT EXISTS(SELECT 1 FROM route_idempotency WHERE client_txn_id LIKE 'merge-envelope-%' AND route_key='entities.records.merge')`, []uuid.UUID{left, right}, incident.ID).Scan(&untouched); err != nil {
			t.Fatal(err)
		}
		if !untouched {
			t.Fatal("envelope discovery/rejection mutated retained state")
		}
	})
	t.Run("secondary promotion follows owner normalized scalar order", assertEntityMergeScalarOrdering)
	t.Run("host merge preserves raw mentions, loser lineage, and survivor reuse", func(t *testing.T) {
		harness := storesupport.StartStore(t, "entity_linking-u-4-06-host")
		var mergeAt time.Time
		if err := harness.DB.QueryRow(context.Background(), `SELECT clock_timestamp() + interval '5 minutes'`).Scan(&mergeAt); err != nil {
			t.Fatal(err)
		}
		store := newEntityTestStore(t, harness.DB)
		actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "u406@example.test", DisplayName: "U406"})
		incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-entity_linking-u-4-06-incident", "IR-U406", "Record relationships entity-storage")

		entitytest.SeedHostRecord(t, harness.DB, incident.ID, actor.ID, entitytest.CanonicalHostRecordID, "WS-023", "WS-023", "", "")
		entitytest.SeedHostRecord(t, harness.DB, incident.ID, actor.ID, entitytest.DuplicateHostRecordID, "WS-023 duplicate", "WS-023-DUP", "ws-023.corp.example.test", "")
		entitytest.SeedEntityAlias(t, harness.DB, incident.ID, actor.ID, entitytest.DuplicateHostRecordID, "host", "Workstation 23")
		timelinetest.SeedTimelineRecord(t, harness.DB, incident.ID, actor.ID, timelinetest.RecordID)
		outgoingTargetID := uuid.New()
		outgoingLinkID := uuid.New()
		timelinetest.SeedTimelineRecord(t, harness.DB, incident.ID, actor.ID, outgoingTargetID)
		entitytest.SeedResolvedMention(t, harness.DB, actor.ID, entitytest.HostMentionID, timelinetest.RecordID, entitytest.DuplicateHostRecordID, timelinetest.FieldHostRefs, "host", "WS-023")
		linktest.SeedRecordLink(t, harness.DB, incident.ID, actor.ID, linktest.DuplicateLinkID, timelinetest.RecordID, entitytest.DuplicateHostRecordID, "observed_on_host", "manual", nil)
		linktest.SeedRecordLink(t, harness.DB, incident.ID, actor.ID, outgoingLinkID, entitytest.DuplicateHostRecordID, outgoingTargetID, "references_record", "manual", nil)
		linktest.SeedRecordTag(t, harness.DB, incident.ID, actor.ID, linktest.TagIDSurvivor, entitytest.CanonicalHostRecordID, "critical-host")
		linktest.SeedRecordTag(t, harness.DB, incident.ID, actor.ID, linktest.TagIDLoser, entitytest.DuplicateHostRecordID, "critical-host")
		mergeFixtureCreatedAt := mergeAt.Add(-time.Minute)
		if _, err := harness.DB.Exec(context.Background(), `
UPDATE record_links
   SET decided_at = $1,
       created_at = $1
 WHERE record_link_id IN ($2, $3)
`, mergeFixtureCreatedAt, linktest.DuplicateLinkID, outgoingLinkID); err != nil {
			t.Fatalf("normalize merge link fixture timestamps: %v", err)
		}
		if _, err := harness.DB.Exec(context.Background(), `
UPDATE record_tags
   SET created_at = $1,
       updated_at = $1
 WHERE record_tag_id IN ($2, $3)
`, mergeFixtureCreatedAt, linktest.TagIDSurvivor, linktest.TagIDLoser); err != nil {
			t.Fatalf("normalize merge tag fixture timestamps: %v", err)
		}
		assessmenttest.SeedAssessment(t, harness.DB, incident.ID, actor.ID, assessmenttest.HostAssessmentID, entitytest.DuplicateHostRecordID, "host", "confirmed")
		beforeMention := entitytest.LookupMention(t, harness.DB, entitytest.HostMentionID)

		result, err := newEntityTestTimelineBundle(t, harness.DB).EntityMergeStore.MergeEntity(context.Background(), actor, entitytest.CanonicalHostRecordID, merge.MergeRequest{
			LoserRecordID:          entitytest.DuplicateHostRecordID,
			SurvivorBaseRowVersion: 1,
			LoserBaseRowVersion:    1,
			ClientTxnID:            "txn-entity_linking-u-4-06-merge",
		}, []byte("txn-entity_linking-u-4-06-merge"), "req-merge", mergeAt)
		if err != nil {
			t.Fatalf("merge entity: %v", err)
		}
		if result.SurvivorRecordID != entitytest.CanonicalHostRecordID || result.LoserRecordID != entitytest.DuplicateHostRecordID {
			t.Fatalf("unexpected merge result: %#v", result)
		}
		if result.MergeSummary.RepointedLinkCount != 2 {
			t.Fatalf("expected merge to repoint incoming and outgoing links, got summary %#v", result.MergeSummary)
		}

		mention := entitytest.LookupMention(t, harness.DB, entitytest.HostMentionID)
		entitytest.RequireMentionStatus(t, mention, entitytest.MentionStatusResolved)
		if mention.ResolvedRecordID == nil || *mention.ResolvedRecordID != entitytest.CanonicalHostRecordID {
			t.Fatalf("expected merge to repoint mention resolution to survivor, got %#v", mention)
		}
		entitytest.RequireRawTextPreserved(t, beforeMention.RawText, mention.RawText)
		link := linktest.LookupActiveLink(t, harness.DB, incident.ID, timelinetest.RecordID, entitytest.CanonicalHostRecordID, "observed_on_host")
		linktest.RequireActiveLink(t, link, timelinetest.RecordID, entitytest.CanonicalHostRecordID, "observed_on_host", "manual", nil)
		outgoing := linktest.LookupActiveLink(t, harness.DB, incident.ID, entitytest.CanonicalHostRecordID, outgoingTargetID, "references_record")
		linktest.RequireActiveLink(t, outgoing, entitytest.CanonicalHostRecordID, outgoingTargetID, "references_record", "manual", nil)
		if got := storesupport.QueryCount(t, harness.DB, `
SELECT COUNT(*)
  FROM record_links
 WHERE record_link_id = $1
   AND deleted_at IS NULL
`, outgoingLinkID); got != 0 {
			t.Fatalf("expected loser-sourced active link to disappear, got %d rows", got)
		}
		if got := assessmenttest.LookupAssessmentSubject(t, harness.DB, assessmenttest.HostAssessmentID); got != entitytest.CanonicalHostRecordID {
			t.Fatalf("expected assessment repoint to survivor, got %s", got)
		}
		if got := storesupport.QueryCount(t, harness.DB, `
SELECT COUNT(*)
  FROM record_tags
 WHERE incident_id = $1
   AND record_id = $2
   AND normalized_tag_name = 'critical-host'
   AND deleted_at IS NULL
`, incident.ID, entitytest.CanonicalHostRecordID); got != 1 {
			t.Fatalf("expected one active deduped survivor tag, got %d", got)
		}
		if got := storesupport.QueryCount(t, harness.DB, `
SELECT COUNT(*)
  FROM record_links
 WHERE record_link_id = $1
   AND deleted_at IS NULL
`, linktest.DuplicateLinkID); got != 0 {
			t.Fatalf("expected loser-targeted active link to disappear, got %d rows", got)
		}
		state, mergedInto, rowVersion, _ := entitytest.LookupHostState(t, harness.DB, entitytest.DuplicateHostRecordID)
		if state != "merged" || mergedInto == nil || *mergedInto != entitytest.CanonicalHostRecordID || rowVersion != 2 {
			t.Fatalf("expected loser host lineage state after merge, got state=%s merged_into=%v row_version=%d", state, mergedInto, rowVersion)
		}

		reuse, err := store.CreateHostRow(context.Background(), actor, incident.ID, hostidentity.CreateRequest{
			ClientTxnID: "txn-entity_linking-u-4-06-reuse",
			Values: map[string]string{
				"host.fqdn": "ws-023.corp.example.test",
			},
		}, []byte("txn-entity_linking-u-4-06-reuse"), "req-reuse", mergeAt.Add(time.Minute))
		if err != nil {
			t.Fatalf("post-merge exact-match reuse: %v", err)
		}
		if reuse.RecordID != entitytest.CanonicalHostRecordID {
			t.Fatalf("expected exact-match reuse to carry forward to survivor, got %#v", reuse)
		}
	})

	t.Run("identity merge preserves raw mentions, loser lineage, and survivor reuse", func(t *testing.T) {
		harness := storesupport.StartStore(t, "entity_linking-u-4-06-identity")
		var mergeAt time.Time
		if err := harness.DB.QueryRow(context.Background(), `SELECT clock_timestamp() + interval '5 minutes'`).Scan(&mergeAt); err != nil {
			t.Fatal(err)
		}
		store := newEntityTestStore(t, harness.DB)
		actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "u406-identity@example.test", DisplayName: "U406 Identity"})
		incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-entity_linking-u-4-06-identity-incident", "IR-U406-I", "Record relationships entity-storage identity")

		entitytest.SeedIdentityRecord(t, harness.DB, incident.ID, actor.ID, entitytest.CanonicalIdentityRecordID, "Alex Analyst", "alex.survivor@example.test", "alex.survivor@example.test", "ALEXSURV")
		entitytest.SeedIdentityRecord(t, harness.DB, incident.ID, actor.ID, entitytest.DuplicateIdentityRecordID, "Alex Duplicate", "alex.analyst@example.test", "alex.analyst@example.test", "ALEXA")
		entitytest.SeedEntityAlias(t, harness.DB, incident.ID, actor.ID, entitytest.DuplicateIdentityRecordID, "identity", "Case Owner")
		timelinetest.SeedTimelineRecord(t, harness.DB, incident.ID, actor.ID, timelinetest.RecordID)
		entitytest.SeedResolvedMention(t, harness.DB, actor.ID, entitytest.IdentityMentionID, timelinetest.RecordID, entitytest.DuplicateIdentityRecordID, timelinetest.FieldIdentityRefs, "identity", "Case Owner")
		linktest.SeedRecordLink(t, harness.DB, incident.ID, actor.ID, linktest.DuplicateLinkID, timelinetest.RecordID, entitytest.DuplicateIdentityRecordID, "observed_as_identity", "manual", nil)
		mergeFixtureCreatedAt := mergeAt.Add(-time.Minute)
		if _, err := harness.DB.Exec(context.Background(), `
UPDATE record_links
   SET decided_at = $1,
       created_at = $1
 WHERE record_link_id = $2
`, mergeFixtureCreatedAt, linktest.DuplicateLinkID); err != nil {
			t.Fatalf("normalize merge link fixture timestamps: %v", err)
		}
		assessmenttest.SeedAssessment(t, harness.DB, incident.ID, actor.ID, assessmenttest.IdentityAssessmentID, entitytest.DuplicateIdentityRecordID, "identity", "confirmed")
		beforeMention := entitytest.LookupMention(t, harness.DB, entitytest.IdentityMentionID)

		result, err := newEntityTestTimelineBundle(t, harness.DB).EntityMergeStore.MergeEntity(context.Background(), actor, entitytest.CanonicalIdentityRecordID, merge.MergeRequest{
			LoserRecordID:          entitytest.DuplicateIdentityRecordID,
			SurvivorBaseRowVersion: 1,
			LoserBaseRowVersion:    1,
			ClientTxnID:            "txn-entity_linking-u-4-06-identity-merge",
		}, []byte("txn-entity_linking-u-4-06-identity-merge"), "req-identity-merge", mergeAt)
		if err != nil {
			t.Fatalf("merge identity: %v", err)
		}
		if result.SurvivorRecordID != entitytest.CanonicalIdentityRecordID || result.LoserRecordID != entitytest.DuplicateIdentityRecordID {
			t.Fatalf("unexpected identity merge result: %#v", result)
		}

		mention := entitytest.LookupMention(t, harness.DB, entitytest.IdentityMentionID)
		entitytest.RequireMentionStatus(t, mention, entitytest.MentionStatusResolved)
		if mention.ResolvedRecordID == nil || *mention.ResolvedRecordID != entitytest.CanonicalIdentityRecordID {
			t.Fatalf("expected identity merge to repoint mention resolution to survivor, got %#v", mention)
		}
		entitytest.RequireRawTextPreserved(t, beforeMention.RawText, mention.RawText)
		link := linktest.LookupActiveLink(t, harness.DB, incident.ID, timelinetest.RecordID, entitytest.CanonicalIdentityRecordID, "observed_as_identity")
		linktest.RequireActiveLink(t, link, timelinetest.RecordID, entitytest.CanonicalIdentityRecordID, "observed_as_identity", "manual", nil)
		if got := assessmenttest.LookupAssessmentSubject(t, harness.DB, assessmenttest.IdentityAssessmentID); got != entitytest.CanonicalIdentityRecordID {
			t.Fatalf("expected identity assessment repoint to survivor, got %s", got)
		}

		var (
			state         string
			mergedIntoRaw sql.NullString
			rowVersion    int64
		)
		if err := harness.DB.QueryRow(context.Background(), `
SELECT identity_state, merged_into_record_id::text, row_version
  FROM identities
 WHERE record_id = $1
`, entitytest.DuplicateIdentityRecordID).Scan(&state, &mergedIntoRaw, &rowVersion); err != nil {
			t.Fatalf("lookup loser identity state: %v", err)
		}
		if state != "merged" || !mergedIntoRaw.Valid || mergedIntoRaw.String != entitytest.CanonicalIdentityRecordID.String() || rowVersion != 2 {
			t.Fatalf("expected loser identity lineage after merge, got state=%s merged_into=%v row_version=%d", state, mergedIntoRaw, rowVersion)
		}

		reuse, err := store.CreateIdentityRow(context.Background(), actor, incident.ID, hostidentity.CreateRequest{
			ClientTxnID: "txn-entity_linking-u-4-06-identity-reuse",
			Values: map[string]string{
				"identity.email": "alex.analyst@example.test",
			},
		}, []byte("txn-entity_linking-u-4-06-identity-reuse"), "req-identity-reuse", mergeAt.Add(time.Minute))
		if err != nil {
			t.Fatalf("post-merge identity exact-match reuse: %v", err)
		}
		if reuse.RecordID != entitytest.CanonicalIdentityRecordID {
			t.Fatalf("expected identity exact-match reuse to carry forward to survivor, got %#v", reuse)
		}
	})

	t.Run("host merge exposes carried secondary reusable identifiers", func(t *testing.T) {
		harness := storesupport.StartStore(t, "entity_linking-u-4-06-host-reusable-row")
		var mergeAt time.Time
		if err := harness.DB.QueryRow(context.Background(), `SELECT clock_timestamp() + interval '5 minutes'`).Scan(&mergeAt); err != nil {
			t.Fatal(err)
		}
		store := newEntityTestStore(t, harness.DB)
		actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "u406-host-reusable@example.test", DisplayName: "U406 Host Reusable"})
		incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-entity_linking-u-4-06-host-reusable-incident", "IR-U406-HR", "Record relationships entity-storage host reusable rows")
		survivorID := uuid.New()
		loserID := uuid.New()

		entitytest.SeedHostRecord(t, harness.DB, incident.ID, actor.ID, survivorID, "WS-023", "WS-023", "ws-023.current.example.test", "")
		entitytest.SeedHostRecord(t, harness.DB, incident.ID, actor.ID, loserID, "Legacy WS-023", "LEGACY-WS-023", "legacy-ws-023.example.test", "")

		if _, err := newEntityTestTimelineBundle(t, harness.DB).EntityMergeStore.MergeEntity(context.Background(), actor, survivorID, merge.MergeRequest{
			LoserRecordID:          loserID,
			SurvivorBaseRowVersion: 1,
			LoserBaseRowVersion:    1,
			ClientTxnID:            "txn-entity_linking-u-4-06-host-reusable-merge",
		}, []byte("txn-entity_linking-u-4-06-host-reusable-merge"), "req-host-reusable-merge", mergeAt); err != nil {
			t.Fatalf("merge host reusable identifiers: %v", err)
		}

		page, err := store.QueryHostRowsPage(context.Background(), incident.ID, mustDefaultQueryMeta(t, entitycontract.HostsViewSchemaID), querypage.Window{Limit: 100})
		if err != nil {
			t.Fatalf("query host rows after reusable merge: %v", err)
		}
		survivorRow := requireEntityRow(t, page.Rows, survivorID)
		requireReusableIdentifierItem(t, survivorRow, "host.reusable_identifiers", "fqdn", "legacy-ws-023.example.test")
		requireNoReusableIdentifierItem(t, survivorRow, "host.reusable_identifiers", "fqdn", "ws-023.current.example.test")

		reuse, err := store.CreateHostRow(context.Background(), actor, incident.ID, hostidentity.CreateRequest{
			ClientTxnID: "txn-entity_linking-u-4-06-host-reusable-create",
			Values: map[string]string{
				"host.fqdn": "legacy-ws-023.example.test",
			},
		}, []byte("txn-entity_linking-u-4-06-host-reusable-create"), "req-host-reusable-create", mergeAt.Add(time.Minute))
		if err != nil {
			t.Fatalf("post-merge host reusable exact match: %v", err)
		}
		if reuse.RecordID != survivorID {
			t.Fatalf("expected reusable identifier to match survivor, got %#v", reuse)
		}
		reuseRow := reuse.Payload["row"].(map[string]any)
		requireReusableIdentifierItem(t, reuseRow, "host.reusable_identifiers", "fqdn", "legacy-ws-023.example.test")
	})

	t.Run("identity merge exposes carried secondary reusable identifiers", func(t *testing.T) {
		harness := storesupport.StartStore(t, "entity_linking-u-4-06-identity-reusable-row")
		var mergeAt time.Time
		if err := harness.DB.QueryRow(context.Background(), `SELECT clock_timestamp() + interval '5 minutes'`).Scan(&mergeAt); err != nil {
			t.Fatal(err)
		}
		store := newEntityTestStore(t, harness.DB)
		actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "u406-identity-reusable@example.test", DisplayName: "U406 Identity Reusable"})
		incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-entity_linking-u-4-06-identity-reusable-incident", "IR-U406-IR", "Record relationships entity-storage identity reusable rows")
		survivorID := uuid.New()
		loserID := uuid.New()

		entitytest.SeedIdentityRecord(t, harness.DB, incident.ID, actor.ID, survivorID, "Alex Survivor", "alex.survivor@example.test", "alex.survivor@example.test", "ALEXSURV")
		entitytest.SeedIdentityRecord(t, harness.DB, incident.ID, actor.ID, loserID, "Alex Analyst Legacy", "alex.legacy@example.test", "alex.legacy@example.test", "ALEXLEGACY")

		if _, err := newEntityTestTimelineBundle(t, harness.DB).EntityMergeStore.MergeEntity(context.Background(), actor, survivorID, merge.MergeRequest{
			LoserRecordID:          loserID,
			SurvivorBaseRowVersion: 1,
			LoserBaseRowVersion:    1,
			ClientTxnID:            "txn-entity_linking-u-4-06-identity-reusable-merge",
		}, []byte("txn-entity_linking-u-4-06-identity-reusable-merge"), "req-identity-reusable-merge", mergeAt); err != nil {
			t.Fatalf("merge identity reusable identifiers: %v", err)
		}

		page, err := store.QueryIdentityRowsPage(context.Background(), incident.ID, mustDefaultQueryMeta(t, entitycontract.IdentitiesViewSchemaID), querypage.Window{Limit: 100})
		if err != nil {
			t.Fatalf("query identity rows after reusable merge: %v", err)
		}
		survivorRow := requireEntityRow(t, page.Rows, survivorID)
		requireReusableIdentifierItem(t, survivorRow, "identity.reusable_identifiers", "email", "alex.legacy@example.test")
		requireNoReusableIdentifierItem(t, survivorRow, "identity.reusable_identifiers", "email", "alex.survivor@example.test")

		reuse, err := store.CreateIdentityRow(context.Background(), actor, incident.ID, hostidentity.CreateRequest{
			ClientTxnID: "txn-entity_linking-u-4-06-identity-reusable-create",
			Values: map[string]string{
				"identity.email": "alex.legacy@example.test",
			},
		}, []byte("txn-entity_linking-u-4-06-identity-reusable-create"), "req-identity-reusable-create", mergeAt.Add(time.Minute))
		if err != nil {
			t.Fatalf("post-merge identity reusable exact match: %v", err)
		}
		if reuse.RecordID != survivorID {
			t.Fatalf("expected reusable identifier to match survivor, got %#v", reuse)
		}
		reuseRow := reuse.Payload["row"].(map[string]any)
		requireReusableIdentifierItem(t, reuseRow, "identity.reusable_identifiers", "email", "alex.legacy@example.test")
	})
}

func assertEntityMergeScalarOrdering(t *testing.T) {
	var corpus struct {
		Cases []struct {
			CaseID string `json:"case_id"`
			Loser  struct {
				Reusable []struct {
					Raw        string `json:"raw_value"`
					Normalized string `json:"normalized_value"`
				} `json:"reusable"`
			} `json:"loser"`
		} `json:"cases"`
	}
	if err := json.Unmarshal([]byte(contractentities.Index["contracts/entities/merge-planning-corpus.v1.json"].JSON), &corpus); err != nil {
		t.Fatal(err)
	}
	for _, entityType := range []string{"host", "identity"} {
		t.Run(entityType, func(t *testing.T) {
			harness := storesupport.StartStore(t, "entity-merge-unicode-order-"+entityType)
			var mergeAt time.Time
			if err := harness.DB.QueryRow(context.Background(), `SELECT clock_timestamp() + interval '5 minutes'`).Scan(&mergeAt); err != nil {
				t.Fatal(err)
			}
			actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "merge-order@example.test", DisplayName: "Merge Order"})
			incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-order-incident", "IR-ORDER", "Merge ordering")
			survivorID, loserID := uuid.New(), uuid.New()
			identifierClass := "hostname"
			for _, id := range []uuid.UUID{survivorID, loserID} {
				if entityType == "host" {
					entitytest.SeedHostRecord(t, harness.DB, incident.ID, actor.ID, id, "Merge participant", "", "", "")
					if _, err := harness.DB.Exec(context.Background(), `UPDATE hosts SET hostname = NULL, fqdn = NULL, aad_device_id = NULL WHERE record_id = $1`, id); err != nil {
						t.Fatal(err)
					}
				} else {
					identifierClass = "sam_account_name"
					entitytest.SeedIdentityRecord(t, harness.DB, incident.ID, actor.ID, id, "Merge participant", "", "", "")
					if _, err := harness.DB.Exec(context.Background(), `UPDATE identities SET upn = NULL, email = NULL, sam_account_name = NULL WHERE record_id = $1`, id); err != nil {
						t.Fatal(err)
					}
				}
			}
			seeded := 0
			for _, test := range corpus.Cases {
				if test.CaseID != "host_scalar_order_not_utf16_or_locale" {
					continue
				}
				for _, value := range test.Loser.Reusable {
					if _, err := harness.DB.Exec(context.Background(), `
INSERT INTO entity_preserved_identifiers (
    incident_id, record_id, entity_type, identifier_type, raw_value,
    normalized_value, classification, created_by_user_id
) VALUES ($1, $2, $3, $4, $5, $6, 'exact_match_reuse', $7)
`, incident.ID, loserID, entityType, identifierClass, value.Raw, value.Normalized, actor.ID); err != nil {
						t.Fatal(err)
					}
					seeded++
				}
			}
			if seeded != 4 {
				t.Fatalf("ordering fixture has %d values, want 4", seeded)
			}
			if _, err := newEntityTestTimelineBundle(t, harness.DB).EntityMergeStore.MergeEntity(context.Background(), actor, survivorID, merge.MergeRequest{
				LoserRecordID: loserID, SurvivorBaseRowVersion: 1, LoserBaseRowVersion: 1, ClientTxnID: "txn-unicode-order",
			}, []byte("txn-unicode-order"), "req-unicode-order", mergeAt); err != nil {
				t.Fatal(err)
			}
			var promoted string
			query := `SELECT hostname FROM hosts WHERE record_id = $1`
			if entityType == "identity" {
				query = `SELECT sam_account_name FROM identities WHERE record_id = $1`
			}
			if err := harness.DB.QueryRow(context.Background(), query, survivorID).Scan(&promoted); err != nil {
				t.Fatal(err)
			}
			if promoted != "z" {
				t.Fatalf("promoted %q, want z before accented, private-use and supplementary scalars", promoted)
			}
		})
	}
}
