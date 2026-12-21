package links_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

type referenceAccessProbe struct{ before func() }

func (p referenceAccessProbe) CanReadIncidentTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID) (bool, error) {
	if p.before != nil {
		p.before()
	}
	return true, nil
}

type noReferencePresentations struct{}

func (noReferencePresentations) PresentationForTx(context.Context, pgx.Tx, recordenvelope.Envelope) (links.RecordReferencePresentation, error) {
	return nil, nil
}

type referenceCounterpartProbe struct{ before func() }

func (p referenceCounterpartProbe) DescribeTx(_ context.Context, _ pgx.Tx, _ uuid.UUID, recordIDs []uuid.UUID) (map[uuid.UUID]links.RecordReferenceCounterpart, error) {
	if p.before != nil {
		p.before()
	}
	described := make(map[uuid.UUID]links.RecordReferenceCounterpart, len(recordIDs))
	for _, id := range recordIDs {
		described[id] = links.RecordReferenceCounterpart{DisplayText: "Counterpart " + id.String()}
	}
	return described, nil
}

// TestRecordReferenceReadStopsAtCancellation verifies that the record-reference
// read respects cancellation (Core 01 REQ-01-712): a read whose context ends
// before it starts, while it authorizes, or before its page commits fails with
// the context's error and returns no page.
func TestRecordReferenceReadStopsAtCancellation(t *testing.T) {
	harness := storesupport.StartStore(t, "record-reference-cancellation")
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "reference-cancellation@example.test", DisplayName: "Reference Cancellation"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-reference-cancellation-incident", "IR-REFERENCE-CANCELLATION", "Record reference cancellation")
	ctx := context.Background()
	seedRecord := func(recordType string) uuid.UUID {
		t.Helper()
		id := uuid.New()
		if _, err := harness.DB.Exec(ctx, `INSERT INTO records (record_id, incident_id, record_type, created_by_user_id, updated_by_user_id) VALUES ($1, $2, $3, $4, $4)`, id, incident.ID, recordType, actor.ID); err != nil {
			t.Fatalf("seed %s record: %v", recordType, err)
		}
		return id
	}
	subject := seedRecord("decision")
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for minute := range 3 {
		if _, err := harness.DB.Exec(ctx, `
INSERT INTO record_links (incident_id, src_record_id, dst_record_id, link_type, provenance, owner_user_id, created_by_user_id, decided_at, created_at)
VALUES ($1, $2, $3, 'references_record', 'manual', $4, $4, $5, $5)`, incident.ID, seedRecord("task_request"), subject, actor.ID, start.Add(time.Duration(minute)*time.Minute)); err != nil {
			t.Fatalf("seed link: %v", err)
		}
	}
	read := links.RecordReferenceRead{ActorUserID: actor.ID, IncidentID: incident.ID, RecordID: subject, Incoming: true, Outgoing: true, Limit: 2}
	reader := func(t *testing.T, access referenceAccessProbe, counterparts referenceCounterpartProbe) *links.RecordReferences {
		t.Helper()
		owner, err := links.NewRecordReferences(harness.DB, links.RecordReferenceDependencies{Access: access, Merged: hostidentity.NewSourceFacts(), Presentations: noReferencePresentations{}, Counterparts: counterparts})
		if err != nil {
			t.Fatal(err)
		}
		return owner
	}

	page, err := reader(t, referenceAccessProbe{}, referenceCounterpartProbe{}).List(ctx, read)
	if err != nil || len(page.Items) != 2 || !page.HasMore {
		t.Fatalf("uncancelled read: %d items, has more %t, %v", len(page.Items), page.HasMore, err)
	}
	for _, test := range []struct {
		name  string
		stage func(cancel context.CancelFunc) (referenceAccessProbe, referenceCounterpartProbe)
	}{
		{"before the read starts", func(cancel context.CancelFunc) (referenceAccessProbe, referenceCounterpartProbe) {
			cancel()
			return referenceAccessProbe{}, referenceCounterpartProbe{}
		}},
		{"while the read authorizes", func(cancel context.CancelFunc) (referenceAccessProbe, referenceCounterpartProbe) {
			return referenceAccessProbe{before: cancel}, referenceCounterpartProbe{}
		}},
		{"before the page commits", func(cancel context.CancelFunc) (referenceAccessProbe, referenceCounterpartProbe) {
			return referenceAccessProbe{}, referenceCounterpartProbe{before: cancel}
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			readCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			access, counterparts := test.stage(cancel)
			page, err := reader(t, access, counterparts).List(readCtx, read)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("cancelled read error = %v, want context.Canceled", err)
			}
			if page.Items != nil || page.HasMore || page.LastID != uuid.Nil || !page.LastTime.IsZero() {
				t.Fatalf("cancelled read returned page %#v", page)
			}
		})
	}
}
