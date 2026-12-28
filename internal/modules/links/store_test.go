package links_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	linkfacts "github.com/JochiRaider/cartulary/internal/modules/links/facts"
	"github.com/JochiRaider/cartulary/internal/modules/links/vocabulary"
	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// newStore composes the ordinary storage capability with the entity owner's
// merged facts.
func newStore(t testing.TB) *links.Store {
	t.Helper()
	store, err := links.NewStore(hostidentity.NewSourceFacts())
	if err != nil {
		t.Fatal(err)
	}
	return store
}

// referenceCommand is a whole reference collection command, for tests that
// prepare and apply one in a single step.
type referenceCommand struct {
	IncidentID         uuid.UUID
	SourceRecordID     uuid.UUID
	ActorUserID        uuid.UUID
	FieldKey           string
	LinkType           vocabulary.LinkType
	ExpectedTargetType string
	Actions            []links.ReferenceAction
	Now                time.Time
}

// applyReferences prepares a collection that names its source, as an owner
// that already holds the source does, and applies it.
func applyReferences(ctx context.Context, store *links.Store, tx pgx.Tx, command referenceCommand) (links.CollectionMutationResult, error) {
	prepared, err := store.PrepareReferenceCollectionTx(ctx, tx, links.ReferenceCollection{
		IncidentID: command.IncidentID, SourceRecordID: command.SourceRecordID, FieldKey: command.FieldKey,
		LinkType: command.LinkType, ExpectedTargetType: command.ExpectedTargetType, Actions: command.Actions,
	})
	if err != nil {
		return links.CollectionMutationResult{}, err
	}
	return prepared.ApplyTx(ctx, links.ReferenceCollectionWrite{SourceRecordID: command.SourceRecordID, ActorUserID: command.ActorUserID, Now: command.Now})
}

func TestActiveLinksAndTagsViewsV1Contract(t *testing.T) {
	harness := storesupport.StartStore(t, "saved_view_query-active-links-tags-v1")
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "saved_view_query-views@example.test", DisplayName: "Workbook query Views", DeploymentAdmin: true})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-saved_view_query-active-views-incident", "IR-P8-VIEWS", "Workbook query active view contracts")
	incidentID := incident.ID

	wantLinkColumns := []string{
		"record_link_id",
		"incident_id",
		"src_record_id",
		"src_record_type",
		"dst_record_id",
		"dst_record_type",
		"link_type",
		"provenance",
		"confidence",
		"owner_user_id",
		"decided_at",
		"created_at",
		"deleted_at",
		"deleted_by_user_id",
		"created_by_user_id",
		"field_key",
	}
	if got := columnNamesPG(t, harness.DB, "active_record_links_v1"); !slices.Equal(got, wantLinkColumns) {
		t.Fatalf("active_record_links_v1 columns got %v want %v", got, wantLinkColumns)
	}
	wantTagColumns := []string{
		"record_tag_id",
		"incident_id",
		"record_id",
		"record_type",
		"tag_name",
		"normalized_tag_name",
		"created_by_user_id",
		"created_at",
		"updated_at",
		"deleted_at",
		"deleted_by_user_id",
	}
	if got := columnNamesPG(t, harness.DB, "active_record_tags_v1"); !slices.Equal(got, wantTagColumns) {
		t.Fatalf("active_record_tags_v1 columns got %v want %v", got, wantTagColumns)
	}
	for _, forbidden := range []string{"note", "description", "comment"} {
		if slices.Contains(columnNamesPG(t, harness.DB, "record_links"), forbidden) {
			t.Fatalf("record_links unexpectedly exposes link-local narrative column %q", forbidden)
		}
	}

	src := uuid.New()
	dst := uuid.New()
	fieldDst := uuid.New()
	deletedLinkDst := uuid.New()
	deletedEndpoint := uuid.New()
	taggedRecord := uuid.New()
	deletedTagRecord := uuid.New()
	deletedTagEndpoint := uuid.New()
	for _, recordID := range []uuid.UUID{src, dst, fieldDst, deletedLinkDst, deletedEndpoint, taggedRecord, deletedTagRecord, deletedTagEndpoint} {
		timelinetest.SeedTimelineRecord(t, harness.DB, incidentID, actor.ID, recordID)
	}

	activeLinkID := uuid.New()
	fieldLinkID := uuid.New()
	deletedLinkID := uuid.New()
	endpointDeletedLinkID := uuid.New()
	if _, err := harness.DB.Exec(context.Background(), `
INSERT INTO record_links (record_link_id, incident_id, src_record_id, dst_record_id, link_type, field_key, provenance, owner_user_id, created_by_user_id)
VALUES
    ($1, $2, $3, $4, 'references_record', NULL, 'manual', $11, $11),
    ($5, $2, $3, $6, 'references_record', 'fixture.field_ref', 'manual', $11, $11),
    ($7, $2, $3, $8, 'references_record', NULL, 'manual', $11, $11),
    ($9, $2, $3, $10, 'references_record', NULL, 'manual', $11, $11)
`, activeLinkID, incidentID, src, dst, fieldLinkID, fieldDst, deletedLinkID, deletedLinkDst, endpointDeletedLinkID, deletedEndpoint, actor.ID); err != nil {
		t.Fatalf("seed active view record_links: %v", err)
	}
	if _, err := harness.DB.Exec(context.Background(), `UPDATE record_links SET deleted_at = now(), deleted_by_user_id = $2 WHERE record_link_id = $1`, deletedLinkID, actor.ID); err != nil {
		t.Fatalf("soft-delete link fixture: %v", err)
	}
	envelopetest.SoftDeleteRecord(t, harness.DB, envelopetest.Tombstone{RecordID: deletedEndpoint, DeletedBy: actor.ID})
	if got := storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM active_record_links_v1 WHERE record_link_id IN ($1, $2)`, activeLinkID, fieldLinkID); got != 2 {
		t.Fatalf("active_record_links_v1 did not expose active unfielded and field-key links, got %d", got)
	}
	if got := storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM active_record_links_v1 WHERE record_link_id IN ($1, $2)`, deletedLinkID, endpointDeletedLinkID); got != 0 {
		t.Fatalf("active_record_links_v1 exposed deleted link or deleted endpoint link, got %d", got)
	}
	var fieldKey string
	if err := harness.DB.QueryRow(context.Background(), `SELECT field_key FROM active_record_links_v1 WHERE record_link_id = $1`, fieldLinkID).Scan(&fieldKey); err != nil {
		t.Fatalf("query active link field_key: %v", err)
	}
	if fieldKey != "fixture.field_ref" {
		t.Fatalf("active_record_links_v1 lost field_key: got %q", fieldKey)
	}

	activeTagID := uuid.New()
	deletedTagID := uuid.New()
	endpointDeletedTagID := uuid.New()
	if _, err := harness.DB.Exec(context.Background(), `
INSERT INTO record_tags (record_tag_id, incident_id, record_id, tag_name, normalized_tag_name, created_by_user_id)
VALUES
    ($1, $2, $3, 'Active Tag', 'active tag', $8),
    ($4, $2, $5, 'Deleted Tag', 'deleted tag', $8),
    ($6, $2, $7, 'Endpoint Deleted Tag', 'endpoint deleted tag', $8)
`, activeTagID, incidentID, taggedRecord, deletedTagID, deletedTagRecord, endpointDeletedTagID, deletedTagEndpoint, actor.ID); err != nil {
		t.Fatalf("seed active view record_tags: %v", err)
	}
	if _, err := harness.DB.Exec(context.Background(), `UPDATE record_tags SET deleted_at = now(), deleted_by_user_id = $2 WHERE record_tag_id = $1`, deletedTagID, actor.ID); err != nil {
		t.Fatalf("soft-delete tag fixture: %v", err)
	}
	envelopetest.SoftDeleteRecord(t, harness.DB, envelopetest.Tombstone{RecordID: deletedTagEndpoint, DeletedBy: actor.ID})
	if got := storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM active_record_tags_v1 WHERE record_tag_id = $1`, activeTagID); got != 1 {
		t.Fatalf("active_record_tags_v1 did not expose active tag, got %d", got)
	}
	if got := storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM active_record_tags_v1 WHERE record_tag_id IN ($1, $2)`, deletedTagID, endpointDeletedTagID); got != 0 {
		t.Fatalf("active_record_tags_v1 exposed deleted tag or deleted endpoint tag, got %d", got)
	}
}

func TestRecordLinkOwnerValidation(t *testing.T) {
	harness := storesupport.StartStore(t, "saved_view_query-link-owner-validation")
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "saved_view_query-validation@example.test", DisplayName: "Workbook query Validation", DeploymentAdmin: true})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-saved_view_query-link-validation-incident", "IR-P8-VALIDATE", "Workbook query link validation")
	src := uuid.New()
	dst := uuid.New()
	replacement := uuid.New()
	superseded := uuid.New()
	host := uuid.New()
	for _, recordID := range []uuid.UUID{src, dst, replacement, superseded} {
		timelinetest.SeedTimelineRecord(t, harness.DB, incident.ID, actor.ID, recordID)
	}
	entitytest.SeedHostRecord(t, harness.DB, incident.ID, actor.ID, host, "Validation Host", "validation-host", "", "")
	foreignIncident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-links-foreign", "IR-LINK-FOREIGN", "Foreign endpoint")
	foreign := uuid.New()
	timelinetest.SeedTimelineRecord(t, harness.DB, foreignIncident.ID, actor.ID, foreign)

	tx, err := harness.DB.BeginTx(context.Background(), pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin validation tx: %v", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()

	store := newStore(t)
	confidence := 100
	nonCanonicalConfidence := 99
	if _, err := store.UpsertLinkCommandTx(context.Background(), tx, links.UpsertLinkCommand{
		IncidentID:  incident.ID,
		SrcRecordID: src,
		DstRecordID: dst,
		LinkType:    vocabulary.LinkType(vocabulary.LinkTypeReferencesRecord),
		Provenance:  vocabulary.LinkProvenance(vocabulary.LinkProvenanceManual),
		Confidence:  &confidence,
		OwnerUserID: actor.ID,
		Now:         time.Now().UTC(),
	}); err == nil {
		t.Fatalf("manual link confidence should be rejected, got %v", err)
	}
	if _, err := store.UpsertLinkCommandTx(context.Background(), tx, links.UpsertLinkCommand{
		IncidentID:  incident.ID,
		SrcRecordID: src,
		DstRecordID: dst,
		LinkType:    vocabulary.LinkType(vocabulary.LinkTypeSupportedBy),
		Provenance:  vocabulary.LinkProvenance(vocabulary.LinkProvenanceAutoMatch),
		Confidence:  &confidence,
		OwnerUserID: actor.ID,
		Now:         time.Now().UTC(),
	}); err == nil {
		t.Fatalf("auto_match on unsupported link type should be rejected, got %v", err)
	}
	if _, err := store.UpsertLinkCommandTx(context.Background(), tx, links.UpsertLinkCommand{
		IncidentID:  incident.ID,
		SrcRecordID: src,
		DstRecordID: src,
		LinkType:    vocabulary.LinkType(vocabulary.LinkTypeReferencesRecord),
		Provenance:  vocabulary.LinkProvenance(vocabulary.LinkProvenanceManual),
		OwnerUserID: actor.ID,
		Now:         time.Now().UTC(),
	}); err == nil {
		t.Fatalf("self-link should be rejected, got %v", err)
	}
	if _, err := store.UpsertLinkCommandTx(context.Background(), tx, links.UpsertLinkCommand{
		IncidentID:  incident.ID,
		SrcRecordID: src,
		DstRecordID: dst,
		LinkType:    vocabulary.LinkType(vocabulary.LinkTypeObservedOnHost),
		Provenance:  vocabulary.LinkProvenance(vocabulary.LinkProvenanceAutoMatch),
		Confidence:  &confidence,
		OwnerUserID: actor.ID,
		Now:         time.Now().UTC(),
	}); err != nil {
		t.Fatalf("valid auto_match observation rejected: %v", err)
	}
	if _, err := store.UpsertLinkCommandTx(context.Background(), tx, links.UpsertLinkCommand{
		IncidentID:  incident.ID,
		SrcRecordID: src,
		DstRecordID: host,
		LinkType:    vocabulary.LinkType(vocabulary.LinkTypeObservedOnHost),
		Provenance:  vocabulary.LinkProvenance(vocabulary.LinkProvenanceAutoMatch),
		Confidence:  &nonCanonicalConfidence,
		OwnerUserID: actor.ID,
		Now:         time.Now().UTC(),
	}); err == nil {
		t.Fatalf("auto_match confidence other than 100 should be rejected, got %v", err)
	}
	supersedesResult, err := store.InsertSupersedesCommandTx(context.Background(), tx, links.InsertSupersedesCommand{
		IncidentID:          incident.ID,
		ReplacementRecordID: replacement,
		SupersededRecordID:  superseded,
		OwnerUserID:         actor.ID,
		Now:                 time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("valid timeline supersedes rejected: %v", err)
	}
	supersedesMutation, ok := supersedesResult.Mutation()
	if !ok || supersedesMutation.OperationKind() != "create" || supersedesResult.LinkType != vocabulary.LinkTypeSupersedes {
		t.Fatalf("supersedes result missing canonical create mutation: %#v", supersedesResult)
	}
	requireCanonicalRecordLinkMutationValue(t, mutationMap(t, supersedesMutation.AfterValue()))
	if _, err := store.InsertSupersedesCommandTx(context.Background(), tx, links.InsertSupersedesCommand{
		IncidentID:          incident.ID,
		ReplacementRecordID: replacement,
		SupersededRecordID:  host,
		OwnerUserID:         actor.ID,
		Now:                 time.Now().UTC(),
	}); err == nil {
		t.Fatalf("mixed-type supersedes should be rejected, got %v", err)
	}
	// The three link commands admit one link tuple and one command identity.
	type linkCommand struct {
		incidentID, src, dst, userID uuid.UUID
		linkType                     vocabulary.LinkType
		now                          time.Time
	}
	valid := linkCommand{incidentID: incident.ID, src: src, dst: dst, userID: actor.ID, linkType: vocabulary.LinkTypeReferencesRecord, now: time.Now().UTC()}
	commands := map[string]func(linkCommand) error{
		"upsert": func(c linkCommand) error {
			_, err := store.UpsertLinkCommandTx(context.Background(), tx, links.UpsertLinkCommand{IncidentID: c.incidentID, SrcRecordID: c.src, DstRecordID: c.dst, LinkType: c.linkType, Provenance: vocabulary.LinkProvenanceManual, OwnerUserID: c.userID, Now: c.now})
			return err
		},
		"supersede": func(c linkCommand) error {
			_, err := store.InsertSupersedesCommandTx(context.Background(), tx, links.InsertSupersedesCommand{IncidentID: c.incidentID, ReplacementRecordID: c.src, SupersededRecordID: c.dst, OwnerUserID: c.userID, Now: c.now})
			return err
		},
		"tombstone": func(c linkCommand) error {
			_, _, err := store.TombstoneActiveLinkCommandTx(context.Background(), tx, links.TombstoneActiveLinkCommand{IncidentID: c.incidentID, SrcRecordID: c.src, DstRecordID: c.dst, LinkType: c.linkType, ActorUserID: c.userID, Now: c.now})
			return err
		},
	}
	for _, refusal := range []struct {
		name, want string
		change     func(*linkCommand)
	}{
		{"no incident", "missing command identity or time", func(c *linkCommand) { c.incidentID = uuid.Nil }},
		{"no user", "missing command identity or time", func(c *linkCommand) { c.userID = uuid.Nil }},
		{"no time", "missing command identity or time", func(c *linkCommand) { c.now = time.Time{} }},
		{"no source", "invalid endpoints", func(c *linkCommand) { c.src = uuid.Nil }},
		{"no target", "invalid endpoints", func(c *linkCommand) { c.dst = uuid.Nil }},
		{"one endpoint twice", "invalid endpoints", func(c *linkCommand) { c.dst = c.src }},
		{"no link type", "unsupported link type", func(c *linkCommand) { c.linkType = vocabulary.LinkTypeInvalid }},
	} {
		for name, send := range commands {
			if name == "supersede" && refusal.name == "no link type" {
				continue // the command fixes its own type
			}
			command := valid
			refusal.change(&command)
			if err := send(command); err == nil || !strings.Contains(err.Error(), refusal.want) {
				t.Errorf("%s with %s = %v, want %q", name, refusal.name, err, refusal.want)
			}
		}
	}
	envelopetest.SoftDeleteRecord(t, tx, envelopetest.Tombstone{RecordID: dst, DeletedBy: actor.ID})
	if _, err := store.UpsertLinkCommandTx(context.Background(), tx, links.UpsertLinkCommand{
		IncidentID:  incident.ID,
		SrcRecordID: src,
		DstRecordID: dst,
		LinkType:    vocabulary.LinkType(vocabulary.LinkTypeReferencesRecord),
		Provenance:  vocabulary.LinkProvenance(vocabulary.LinkProvenanceManual),
		OwnerUserID: actor.ID,
		Now:         time.Now().UTC(),
	}); err == nil {
		t.Fatalf("deleted endpoint should be rejected, got %v", err)
	}

	ctx := context.Background()
	for _, target := range []uuid.UUID{uuid.New(), foreign, dst} {
		if _, err := store.UpsertLinkCommandTx(ctx, tx, links.UpsertLinkCommand{
			IncidentID: incident.ID, SrcRecordID: src, DstRecordID: target,
			LinkType: vocabulary.LinkTypeReferencesRecord, Provenance: vocabulary.LinkProvenanceManual,
			OwnerUserID: actor.ID, Now: time.Now().UTC(),
		}); err == nil {
			t.Fatalf("invalid endpoint %s admitted", target)
		}
		for _, expectedType := range []string{"", "timeline_event"} {
			_, err := store.PrepareReferenceCollectionTx(ctx, tx, links.ReferenceCollection{
				IncidentID: incident.ID, FieldKey: "fixture.targets", LinkType: vocabulary.LinkTypeReferencesRecord,
				ExpectedTargetType: expectedType, Actions: []links.ReferenceAction{links.AddReference(target)},
			})
			var invalid *links.CollectionValidationError
			if !errors.As(err, &invalid) || invalid.Field != "fixture.targets" {
				t.Fatalf("invalid collection endpoint: %v", err)
			}
		}
	}
	if _, err := store.PrepareReferenceCollectionTx(ctx, tx, links.ReferenceCollection{
		IncidentID: incident.ID, FieldKey: "fixture.targets", LinkType: vocabulary.LinkTypeReferencesRecord,
		ExpectedTargetType: "party", Actions: []links.ReferenceAction{links.AddReference(host)},
	}); err == nil {
		t.Fatal("wrong collection endpoint type admitted")
	}
	for _, provenance := range []vocabulary.LinkProvenance{vocabulary.LinkProvenanceImport, vocabulary.LinkProvenanceSystem, vocabulary.LinkProvenanceRollback} {
		if _, err := store.UpsertLinkCommandTx(ctx, tx, links.UpsertLinkCommand{
			IncidentID: incident.ID, SrcRecordID: src, DstRecordID: host,
			LinkType: vocabulary.LinkTypeReferencesRecord, Provenance: provenance,
			OwnerUserID: actor.ID, Now: time.Now().UTC(),
		}); err == nil {
			t.Fatalf("ordinary write admitted retained provenance %s", provenance)
		}
	}
	// A retained inverse needs existing same-incident envelopes, including deleted ones.
	provider := links.RevisionProviderContribution().NonRowTargets[0].RollbackProvider
	target := rollbackcontract.NonRowTarget{
		IncidentID: incident.ID, TargetKind: "record_link", TargetID: supersedesMutation.TargetID(),
		OperationKind: "create", AfterValue: mutationMap(t, supersedesMutation.AfterValue()),
	}
	envelopetest.SoftDeleteRecord(t, tx, envelopetest.Tombstone{RecordID: superseded, DeletedBy: actor.ID})
	// One request describes the valid target beside a foreign and a missing
	// endpoint; each target gets its own answer.
	targets := []rollbackcontract.NonRowTarget{target}
	for _, invalidID := range []uuid.UUID{foreign, uuid.New()} {
		invalid := target
		invalid.AfterValue = mutationMap(t, supersedesMutation.AfterValue())
		invalid.AfterValue["dst_record_id"] = invalidID.String()
		targets = append(targets, invalid)
	}
	described, err := provider.DescribeTargetsTx(ctx, tx, rollbackcontract.DescribeTargetsRequest{Targets: targets})
	if err != nil || len(described) != len(targets) {
		t.Fatalf("describe retained endpoints = %#v, %v", described, err)
	}
	if described[0].Err != nil || len(described[0].Descriptor.AffectedRecordIDs) != 2 {
		t.Fatalf("deleted retained endpoint rejected: %#v", described[0])
	}
	for _, result := range described[1:] {
		if !errors.Is(result.Err, rollbackcontract.ErrTargetNotFound) {
			t.Fatalf("foreign/missing retained endpoint error: %v", result.Err)
		}
	}
	failure := errors.New("injected envelope read failure")
	failingTx := linksReadFailureTx{Tx: tx, err: failure}
	if _, err := store.UpsertLinkCommandTx(ctx, failingTx, links.UpsertLinkCommand{
		IncidentID: incident.ID, SrcRecordID: src, DstRecordID: host,
		LinkType: vocabulary.LinkTypeReferencesRecord, Provenance: vocabulary.LinkProvenanceManual,
		OwnerUserID: actor.ID, Now: time.Now().UTC(),
	}); !errors.Is(err, failure) {
		t.Fatalf("ordinary read failure lost: %v", err)
	}
	if _, err := provider.DescribeTargetsTx(ctx, failingTx, rollbackcontract.DescribeTargetsRequest{Targets: []rollbackcontract.NonRowTarget{target}}); !errors.Is(err, failure) {
		t.Fatalf("inverse read failure lost: %v", err)
	}
}

// linkStatementRecorder records the text and arguments of each statement on
// record_links that a command sends through the transaction.
type linkStatementRecorder struct {
	pgx.Tx
	statements []string
	arguments  [][]any
}

func (r *linkStatementRecorder) record(sql string, args []any) {
	if strings.Contains(sql, "record_links") {
		r.statements = append(r.statements, sql)
		r.arguments = append(r.arguments, args)
	}
}

func (r *linkStatementRecorder) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	r.record(sql, args)
	return r.Tx.Exec(ctx, sql, args...)
}

func (r *linkStatementRecorder) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	r.record(sql, args)
	return r.Tx.Query(ctx, sql, args...)
}

func (r *linkStatementRecorder) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	r.record(sql, args)
	return r.Tx.QueryRow(ctx, sql, args...)
}

type linksReadFailureTx struct {
	pgx.Tx
	err error
}

func (tx linksReadFailureTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, tx.err
}

func (tx linksReadFailureTx) QueryRow(context.Context, string, ...any) pgx.Row {
	return linksReadFailureRow{err: tx.err}
}

type linksReadFailureRow struct{ err error }

func (row linksReadFailureRow) Scan(...any) error { return row.err }

func TestFieldAwareLinkIdentityAndMergeCharacterization(t *testing.T) {
	harness := storesupport.StartStore(t, "links-field-aware-characterization")
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "links-field-aware@example.test", DisplayName: "Links Field Aware", DeploymentAdmin: true})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-links-field-aware-incident", "IR-LINK-FIELD", "Links field identity")
	ctx := context.Background()
	now := time.Date(2026, time.August, 21, 18, 40, 0, 0, time.UTC)
	src := uuid.New()
	dst := uuid.New()
	for _, recordID := range []uuid.UUID{src, dst} {
		timelinetest.SeedTimelineRecord(t, harness.DB, incident.ID, actor.ID, recordID)
	}
	host := uuid.New()
	entitytest.SeedHostRecord(t, harness.DB, incident.ID, actor.ID, host, "Links command host", "links-command-host", "", "")
	tx, err := harness.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin field-aware characterization: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	store := newStore(t)
	fieldA := "fixture.links.field_a"
	fieldB := "fixture.links.field_b"
	fieldAResult, err := applyReferences(ctx, store, tx, referenceCommand{
		IncidentID: incident.ID, SourceRecordID: src, ActorUserID: actor.ID,
		FieldKey: fieldA, LinkType: vocabulary.LinkType(vocabulary.LinkTypeReferencesRecord), ExpectedTargetType: "timeline_event",
		Actions: []links.ReferenceAction{links.AddReference(dst)}, Now: now,
	})
	if err != nil || len(fieldAResult.Mutations()) != 1 {
		t.Fatalf("insert field A link: result=%#v err=%v", fieldAResult, err)
	}
	linkAID := mutationTargetUUID(t, fieldAResult.Mutations()[0])
	replayedA, err := applyReferences(ctx, store, tx, referenceCommand{
		IncidentID: incident.ID, SourceRecordID: src, ActorUserID: actor.ID,
		FieldKey: fieldA, LinkType: vocabulary.LinkType(vocabulary.LinkTypeReferencesRecord), ExpectedTargetType: "timeline_event",
		Actions: []links.ReferenceAction{links.AddReference(dst)}, Now: now.Add(time.Second),
	})
	if err != nil || len(replayedA.Mutations()) != 0 {
		t.Fatalf("same-field replay = (%#v, %v), want no mutation for %s", replayedA, err, linkAID)
	}
	fieldBResult, err := applyReferences(ctx, store, tx, referenceCommand{
		IncidentID: incident.ID, SourceRecordID: src, ActorUserID: actor.ID,
		FieldKey: fieldB, LinkType: vocabulary.LinkType(vocabulary.LinkTypeReferencesRecord), ExpectedTargetType: "timeline_event",
		Actions: []links.ReferenceAction{links.AddReference(dst)}, Now: now,
	})
	if err != nil || len(fieldBResult.Mutations()) != 1 || mutationTargetUUID(t, fieldBResult.Mutations()[0]) == linkAID {
		t.Fatalf("different-field insert = (%#v, %v), want distinct active binding", fieldBResult, err)
	}
	unfielded, err := store.UpsertLinkCommandTx(ctx, tx, links.UpsertLinkCommand{
		IncidentID: incident.ID, SrcRecordID: src, DstRecordID: dst,
		LinkType: vocabulary.LinkType(vocabulary.LinkTypeReferencesRecord), Provenance: vocabulary.LinkProvenance(vocabulary.LinkProvenanceManual),
		OwnerUserID: actor.ID, Now: now,
	})
	unfieldedMutation, unfieldedChanged := unfielded.Mutation()
	if err != nil || !unfieldedChanged || unfieldedMutation.OperationKind() != "create" {
		t.Fatalf("insert null-field link: result=%#v err=%v", unfielded, err)
	}
	replayedUnfielded, err := store.UpsertLinkCommandTx(ctx, tx, links.UpsertLinkCommand{
		IncidentID: incident.ID, SrcRecordID: src, DstRecordID: dst,
		LinkType: vocabulary.LinkType(vocabulary.LinkTypeReferencesRecord), Provenance: vocabulary.LinkProvenance(vocabulary.LinkProvenanceManual),
		OwnerUserID: actor.ID, Now: now.Add(time.Second),
	})
	_, replayedUnfieldedChanged := replayedUnfielded.Mutation()
	if err != nil || replayedUnfieldedChanged || replayedUnfielded.RecordLinkID != unfielded.RecordLinkID {
		t.Fatalf("null-field replay = (%#v, %v), want original %s without mutation", replayedUnfielded, err, unfielded.RecordLinkID)
	}
	// An association is a null-field link: a field reference and an unknown
	// link are both missing, reported by the Links sentinel.
	if association, kind, err := store.LoadAssociationTx(ctx, tx, incident.ID, unfielded.RecordLinkID); err != nil || association.ID != unfielded.RecordLinkID || kind != vocabulary.LinkTypeReferencesRecord {
		t.Fatalf("load association = (%#v, %s, %v), want the null-field link", association, kind, err)
	}
	for name, linkID := range map[string]uuid.UUID{"field reference": linkAID, "unknown link": uuid.New()} {
		if _, _, err := store.LoadAssociationTx(ctx, tx, incident.ID, linkID); !errors.Is(err, links.ErrAssociationNotFound) || errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("load %s association error = %v, want only ErrAssociationNotFound", name, err)
		}
	}
	unfieldedAfter := mutationMap(t, unfieldedMutation.AfterValue())
	requireCanonicalRecordLinkMutationValue(t, unfieldedAfter)
	if unfieldedMutation.BeforeValue() != nil || unfieldedAfter["field_key"] != nil || unfieldedAfter["confidence"] != nil {
		t.Fatalf("unexpected manual create mutation: %#v", unfieldedMutation)
	}

	metadataCreate, err := store.UpsertLinkCommandTx(ctx, tx, links.UpsertLinkCommand{
		IncidentID: incident.ID, SrcRecordID: src, DstRecordID: host,
		LinkType: vocabulary.LinkType(vocabulary.LinkTypeObservedOnHost), Provenance: vocabulary.LinkProvenance(vocabulary.LinkProvenanceManual),
		OwnerUserID: actor.ID, Now: now,
	})
	metadataCreateMutation, metadataCreated := metadataCreate.Mutation()
	if err != nil || !metadataCreated || metadataCreateMutation.OperationKind() != "create" {
		t.Fatalf("create metadata-test link: result=%#v err=%v", metadataCreate, err)
	}
	mutationMap(t, metadataCreateMutation.AfterValue())["provenance"] = "caller_corruption"
	autoConfidence := 100
	metadataPatch, err := store.UpsertLinkCommandTx(ctx, tx, links.UpsertLinkCommand{
		IncidentID: incident.ID, SrcRecordID: src, DstRecordID: host,
		LinkType: vocabulary.LinkType(vocabulary.LinkTypeObservedOnHost), Provenance: vocabulary.LinkProvenance(vocabulary.LinkProvenanceAutoMatch),
		Confidence: &autoConfidence, OwnerUserID: actor.ID, Now: now.Add(time.Second),
	})
	metadataPatchMutation, metadataPatched := metadataPatch.Mutation()
	if err != nil || !metadataPatched || metadataPatchMutation.OperationKind() != "patch" {
		t.Fatalf("patch link metadata: result=%#v err=%v", metadataPatch, err)
	}
	metadataPatchBefore := mutationMap(t, metadataPatchMutation.BeforeValue())
	metadataPatchAfter := mutationMap(t, metadataPatchMutation.AfterValue())
	requireCanonicalRecordLinkMutationValue(t, metadataPatchBefore)
	requireCanonicalRecordLinkMutationValue(t, metadataPatchAfter)
	if metadataPatchBefore["provenance"] != vocabulary.LinkProvenanceManual.String() || metadataPatchAfter["provenance"] != vocabulary.LinkProvenanceAutoMatch.String() || metadataPatchAfter["confidence"] != 100 {
		t.Fatalf("unexpected metadata patch mutation: %#v", metadataPatchMutation)
	}
	metadataPatchAfter["provenance"] = "caller_corruption"
	tombstoned, found, err := store.TombstoneActiveLinkCommandTx(ctx, tx, links.TombstoneActiveLinkCommand{
		IncidentID: incident.ID, SrcRecordID: src, DstRecordID: host,
		LinkType: vocabulary.LinkType(vocabulary.LinkTypeObservedOnHost), ActorUserID: actor.ID, Now: now.Add(2 * time.Second),
	})
	tombstoneMutation, tombstoneChanged := tombstoned.Mutation()
	if err != nil || !found || !tombstoneChanged || tombstoneMutation.OperationKind() != "delete" {
		t.Fatalf("tombstone active link: result=%#v found=%t err=%v", tombstoned, found, err)
	}
	tombstoneBefore := mutationMap(t, tombstoneMutation.BeforeValue())
	tombstoneAfter := mutationMap(t, tombstoneMutation.AfterValue())
	requireCanonicalRecordLinkMutationValue(t, tombstoneBefore)
	requireCanonicalRecordLinkMutationValue(t, tombstoneAfter)
	if tombstoneBefore["provenance"] != vocabulary.LinkProvenanceAutoMatch.String() || tombstoneAfter["deleted_by_user_id"] != actor.ID.String() {
		t.Fatalf("tombstone did not preserve canonical before/after state: %#v", tombstoneMutation)
	}
	absent, found, err := store.TombstoneActiveLinkCommandTx(ctx, tx, links.TombstoneActiveLinkCommand{
		IncidentID: incident.ID, SrcRecordID: src, DstRecordID: host,
		LinkType: vocabulary.LinkType(vocabulary.LinkTypeObservedOnHost), ActorUserID: actor.ID, Now: now.Add(3 * time.Second),
	})
	_, absentChanged := absent.Mutation()
	if err != nil || found || absentChanged {
		t.Fatalf("second tuple tombstone = (%#v, %t, %v), want absent no-op", absent, found, err)
	}

	collectionField := "fixture.links.collection"
	collectionCreate, err := applyReferences(ctx, store, tx, referenceCommand{
		IncidentID: incident.ID, SourceRecordID: src, ActorUserID: actor.ID,
		FieldKey: collectionField, LinkType: vocabulary.LinkType(vocabulary.LinkTypeReferencesRecord), ExpectedTargetType: "timeline_event",
		Actions: []links.ReferenceAction{links.AddReference(dst)}, Now: now.Add(4 * time.Second),
	})
	collectionCreateMutations := collectionCreate.Mutations()
	if err != nil || len(collectionCreateMutations) != 1 {
		t.Fatalf("create collection mutation: result=%#v err=%v", collectionCreate, err)
	}
	requireCanonicalRecordLinkMutationValue(t, mutationMap(t, collectionCreateMutations[0].AfterValue()))
	mutationMap(t, collectionCreateMutations[0].AfterValue())["field_key"] = "caller_corruption"
	collectionDelete, err := applyReferences(ctx, store, tx, referenceCommand{
		IncidentID: incident.ID, SourceRecordID: src, ActorUserID: actor.ID,
		FieldKey: collectionField, LinkType: vocabulary.LinkType(vocabulary.LinkTypeReferencesRecord), ExpectedTargetType: "timeline_event",
		Actions: []links.ReferenceAction{links.RemoveReference(dst)}, Now: now.Add(5 * time.Second),
	})
	collectionDeleteMutations := collectionDelete.Mutations()
	if err != nil || len(collectionDeleteMutations) != 1 || mutationMap(t, collectionDeleteMutations[0].BeforeValue())["field_key"] != collectionField {
		t.Fatalf("delete collection mutation: result=%#v err=%v", collectionDelete, err)
	}
	requireCanonicalRecordLinkMutationValue(t, mutationMap(t, collectionDeleteMutations[0].BeforeValue()))
	requireCanonicalRecordLinkMutationValue(t, mutationMap(t, collectionDeleteMutations[0].AfterValue()))

	tagCreate, err := store.ApplyTagCollectionTx(ctx, tx, links.TagCollectionCommand{
		IncidentID: incident.ID, RecordID: src, ActorUserID: actor.ID, FieldKey: "timeline.tags",
		Actions: []links.TagAction{links.AddTag(links.TagText{RawText: "Café", NormalizedText: "café"})}, Now: now.Add(6 * time.Second),
	})
	tagCreateMutations := tagCreate.Mutations()
	if err != nil || len(tagCreateMutations) != 1 {
		t.Fatalf("create tag mutation: result=%#v err=%v", tagCreate, err)
	}
	createdTag := mutationMap(t, tagCreateMutations[0].AfterValue())
	requireCanonicalRecordTagMutationValue(t, createdTag)
	wantTagTarget := "record_tag:" + src.String() + ":" + createdTag["record_tag_id"].(string)
	if got := tagCreateMutations[0].TargetID(); got != wantTagTarget {
		t.Fatalf("create tag target = %q, want %q", got, wantTagTarget)
	}
	_, tagID, err := links.ParseRecordTagItemRef(tagCreateMutations[0].TargetID())
	if err != nil {
		t.Fatalf("parse tag mutation target: %v", err)
	}
	createdTag["tag_name"] = "caller_corruption"
	tagDelete, err := store.ApplyTagCollectionTx(ctx, tx, links.TagCollectionCommand{
		IncidentID: incident.ID, RecordID: src, ActorUserID: actor.ID, FieldKey: "timeline.tags",
		Actions: []links.TagAction{links.RemoveTag(links.RecordTagRef{RecordID: src, RecordTagID: tagID})}, Now: now.Add(7 * time.Second),
	})
	tagDeleteMutations := tagDelete.Mutations()
	if err != nil || len(tagDeleteMutations) != 1 || mutationMap(t, tagDeleteMutations[0].BeforeValue())["tag_name"] != "Café" {
		t.Fatalf("delete tag mutation: result=%#v err=%v", tagDelete, err)
	}
	requireCanonicalRecordTagMutationValue(t, mutationMap(t, tagDeleteMutations[0].BeforeValue()))
	requireCanonicalRecordTagMutationValue(t, mutationMap(t, tagDeleteMutations[0].AfterValue()))
	if got := tagDeleteMutations[0].TargetID(); got != wantTagTarget {
		t.Fatalf("delete tag target = %q, want %q", got, wantTagTarget)
	}

	t.Run("retained tag inverse uses exact source and canonical restore values", func(t *testing.T) {
		m := tagDeleteMutations[0]
		before, after := mutationMap(t, m.BeforeValue()), mutationMap(t, m.AfterValue())
		target := rollbackcontract.NonRowTarget{
			IncidentID: incident.ID, TargetKind: "record_tag", TargetID: m.TargetID(),
			OperationKind: "delete", BeforeValue: before, AfterValue: after,
		}
		provider := links.RevisionProviderContribution().NonRowTargets[1].RollbackProvider
		reject := func(target rollbackcontract.NonRowTarget, reason error) {
			t.Helper()
			_, err := provider.ApplyInversesTx(ctx, tx, rollbackcontract.ApplyInversesRequest{Targets: []rollbackcontract.NonRowTarget{target}, ActorUserID: actor.ID, Now: now})
			if !errors.Is(err, reason) {
				t.Fatalf("inverse error %v, want %v", err, reason)
			}
		}
		wrongRecord := target
		wrongRecord.TargetID = "record_tag:" + dst.String() + ":" + tagID.String()
		reject(wrongRecord, rollbackcontract.ErrTargetNotReversible)

		before["tag_name"], after["tag_name"] = "Cafe\u0301", "Cafe\u0301"
		reject(target, rollbackcontract.ErrStaleTarget)
		// Simulate a retained row restored before the repair. Even when the
		// complete current row matches, its inverse cannot recreate this label.
		if _, err := tx.Exec(ctx, `UPDATE record_tags SET tag_name=$2 WHERE record_tag_id=$1`, tagID, before["tag_name"]); err != nil {
			t.Fatal(err)
		}
		reject(target, rollbackcontract.ErrTargetNotReversible)
		var stillDeleted bool
		if err := tx.QueryRow(ctx, `SELECT deleted_at IS NOT NULL FROM record_tags WHERE record_tag_id=$1`, tagID).Scan(&stillDeleted); err != nil || !stillDeleted {
			t.Fatalf("rejected inverse changed deletion state: %v", err)
		}
	})

	factReader := linkfacts.FactReader{}
	recordFacts, err := factReader.LoadRecordTx(ctx, tx, incident.ID, src)
	if err != nil {
		t.Fatalf("load record-scoped facts: %v", err)
	}
	if recordFacts.RecordLinks == nil || recordFacts.RecordTags == nil || len(recordFacts.RecordLinks) != 3 || len(recordFacts.RecordTags) != 0 {
		t.Fatalf("record-scoped facts = %#v, want three active outbound links and non-nil empty tags", recordFacts)
	}
	for _, fact := range recordFacts.RecordLinks {
		if fact.LinkType != vocabulary.LinkTypeReferencesRecord || fact.Provenance != vocabulary.LinkProvenanceManual {
			t.Fatalf("record fact lost typed link vocabulary: %#v", fact)
		}
	}
	fieldADelete, err := applyReferences(ctx, store, tx, referenceCommand{
		IncidentID: incident.ID, SourceRecordID: src, ActorUserID: actor.ID,
		FieldKey: fieldA, LinkType: vocabulary.LinkType(vocabulary.LinkTypeReferencesRecord), ExpectedTargetType: "timeline_event",
		Actions: []links.ReferenceAction{links.RemoveReference(dst)}, Now: now.Add(2 * time.Second),
	})
	if err != nil || len(fieldADelete.Mutations()) != 1 || mutationTargetUUID(t, fieldADelete.Mutations()[0]) != linkAID {
		t.Fatalf("tombstone exact field A binding: result=%#v err=%v", fieldADelete, err)
	}
	if _, err := applyReferences(ctx, store, tx, referenceCommand{
		IncidentID: incident.ID, SourceRecordID: src, ActorUserID: actor.ID,
		FieldKey: "fixture.links.foreign", LinkType: vocabulary.LinkType(vocabulary.LinkTypeReferencesRecord), ExpectedTargetType: "timeline_event",
		Actions: []links.ReferenceAction{links.RemoveReference(dst)}, Now: now.Add(3 * time.Second),
	}); err == nil {
		t.Fatal("foreign field removal unexpectedly succeeded")
	}
	var activeA, activeB, activeNull int
	if err := tx.QueryRow(ctx, `
SELECT
    count(*) FILTER (WHERE field_key = $4),
    count(*) FILTER (WHERE field_key = $5),
    count(*) FILTER (WHERE field_key IS NULL)
  FROM record_links
 WHERE incident_id = $1 AND src_record_id = $2 AND dst_record_id = $3
   AND link_type = 'references_record' AND deleted_at IS NULL
`, incident.ID, src, dst, fieldA, fieldB).Scan(&activeA, &activeB, &activeNull); err != nil {
		t.Fatalf("query field-scoped bindings: %v", err)
	}
	if activeA != 0 || activeB != 1 || activeNull != 1 {
		t.Fatalf("active field counts = A:%d B:%d null:%d, want 0/1/1", activeA, activeB, activeNull)
	}

	t.Run("one inverse request applies a shared active identity in order", func(t *testing.T) {
		// Re-adding the field A binding creates a second link with the
		// tombstoned link's active identity. Restoring the first link while
		// the second is active breaks that identity, so the order of the two
		// inverses in one request decides the outcome, as if one at a time.
		readd, err := applyReferences(ctx, store, tx, referenceCommand{
			IncidentID: incident.ID, SourceRecordID: src, ActorUserID: actor.ID,
			FieldKey: fieldA, LinkType: vocabulary.LinkType(vocabulary.LinkTypeReferencesRecord), ExpectedTargetType: "timeline_event",
			Actions: []links.ReferenceAction{links.AddReference(dst)}, Now: now.Add(8 * time.Second),
		})
		if err != nil || len(readd.Mutations()) != 1 || mutationTargetUUID(t, readd.Mutations()[0]) == linkAID {
			t.Fatalf("re-add field A binding: result=%#v err=%v", readd, err)
		}
		targetOf := func(mutation links.Mutation) rollbackcontract.NonRowTarget {
			return rollbackcontract.NonRowTarget{
				IncidentID: incident.ID, TargetKind: mutation.TargetKind(), TargetID: mutation.TargetID(), OperationKind: mutation.OperationKind(),
				BeforeValue: mutationMap(t, mutation.BeforeValue()), AfterValue: mutationMap(t, mutation.AfterValue()),
			}
		}
		restoreA, tombstoneReadd := targetOf(fieldADelete.Mutations()[0]), targetOf(readd.Mutations()[0])
		provider := links.RevisionProviderContribution().NonRowTargets[0].RollbackProvider
		// The inverse of the delete restores a live link, so it leaves a live
		// reference to both endpoints; the inverse of the create leaves a
		// tombstone and none.
		described, err := provider.DescribeTargetsTx(ctx, tx, rollbackcontract.DescribeTargetsRequest{Targets: []rollbackcontract.NonRowTarget{restoreA, tombstoneReadd}})
		if err != nil || len(described) != 2 || described[0].Err != nil || described[1].Err != nil {
			t.Fatalf("describe the two inverses = %#v, %v", described, err)
		}
		if live := described[0].Descriptor.LiveReferenceRecordIDs; len(live) != 2 || !slices.Contains(live, src) || !slices.Contains(live, dst) {
			t.Fatalf("live references of a restored link = %v, want %s and %s", live, src, dst)
		}
		if live := described[1].Descriptor.LiveReferenceRecordIDs; len(live) != 0 {
			t.Fatalf("live references of a tombstoned link = %v, want none", live)
		}
		savepoint, err := tx.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		_, err = provider.ApplyInversesTx(ctx, savepoint, rollbackcontract.ApplyInversesRequest{
			Targets: []rollbackcontract.NonRowTarget{restoreA, tombstoneReadd}, ActorUserID: actor.ID, Now: now.Add(9 * time.Second),
		})
		var conflict *pgconn.PgError
		if !errors.As(err, &conflict) || conflict.ConstraintName != "record_links_active_identity_idx" {
			t.Fatalf("restore before tombstone = %v, want the active identity conflict", err)
		}
		if err := savepoint.Rollback(ctx); err != nil {
			t.Fatal(err)
		}
		results, err := provider.ApplyInversesTx(ctx, tx, rollbackcontract.ApplyInversesRequest{
			Targets: []rollbackcontract.NonRowTarget{tombstoneReadd, restoreA}, ActorUserID: actor.ID, Now: now.Add(9 * time.Second),
		})
		if err != nil || len(results) != 2 || results[0].AfterValue["deleted_at"] == nil || results[1].AfterValue["deleted_at"] != nil {
			t.Fatalf("tombstone before restore = %#v, %v", results, err)
		}
		var activeID uuid.UUID
		if err := tx.QueryRow(ctx, `
SELECT record_link_id FROM record_links
 WHERE incident_id = $1 AND src_record_id = $2 AND dst_record_id = $3
   AND link_type = 'references_record' AND field_key = $4 AND deleted_at IS NULL
`, incident.ID, src, dst, fieldA).Scan(&activeID); err != nil || activeID != linkAID {
			t.Fatalf("active field A binding = %s, %v; want the restored %s", activeID, err, linkAID)
		}
	})

	t.Run("retained refusals keep their precedence", func(t *testing.T) {
		// The provider decodes each entry once. An entry whose target names
		// another link is refused by that decode as not reversible, and an
		// entry of another incident is not found. A stored row that history
		// cannot hold is not reversible, even when it also differs from the
		// entry's after value.
		linkCreate := fieldBResult.Mutations()[0]
		linkID := mutationTargetUUID(t, linkCreate)
		link := rollbackcontract.NonRowTarget{
			IncidentID: incident.ID, TargetKind: linkCreate.TargetKind(), TargetID: linkCreate.TargetID(),
			OperationKind: linkCreate.OperationKind(), AfterValue: mutationMap(t, linkCreate.AfterValue()),
		}
		otherLink, otherIncident := link, link
		otherLink.TargetID = linkAID.String()
		otherIncident.IncidentID = uuid.New()
		tagged, err := store.ApplyTagCollectionTx(ctx, tx, links.TagCollectionCommand{
			IncidentID: incident.ID, RecordID: dst, ActorUserID: actor.ID, FieldKey: "timeline.tags",
			Actions: []links.TagAction{links.AddTag(links.TagText{RawText: "Precedence", NormalizedText: "precedence"})}, Now: now.Add(10 * time.Second),
		})
		if err != nil || len(tagged.Mutations()) != 1 {
			t.Fatalf("add precedence tag: result=%#v err=%v", tagged, err)
		}
		tagCreate := tagged.Mutations()[0]
		tagAfter := mutationMap(t, tagCreate.AfterValue())
		tag := rollbackcontract.NonRowTarget{
			IncidentID: incident.ID, TargetKind: tagCreate.TargetKind(), TargetID: tagCreate.TargetID(),
			OperationKind: tagCreate.OperationKind(), AfterValue: tagAfter,
		}
		otherTagIncident := tag
		otherTagIncident.IncidentID = uuid.New()
		tagID := uuid.MustParse(tagAfter["record_tag_id"].(string))
		tagUpdatedAt, err := time.Parse(time.RFC3339Nano, tagAfter["updated_at"].(string))
		if err != nil {
			t.Fatal(err)
		}
		contribution := links.RevisionProviderContribution()
		requireDescribed := func(linkWant, tagWant []error) {
			t.Helper()
			for kind, check := range []struct {
				targets []rollbackcontract.NonRowTarget
				want    []error
			}{{[]rollbackcontract.NonRowTarget{link, otherLink, otherIncident}, linkWant}, {[]rollbackcontract.NonRowTarget{tag, otherTagIncident}, tagWant}} {
				provider := contribution.NonRowTargets[kind]
				results, err := provider.RollbackProvider.DescribeTargetsTx(ctx, tx, rollbackcontract.DescribeTargetsRequest{Targets: check.targets})
				if err != nil || len(results) != len(check.targets) {
					t.Fatalf("describe %s targets = %#v, %v", provider.TargetKind, results, err)
				}
				for index, result := range results {
					if !errors.Is(result.Err, check.want[index]) {
						t.Fatalf("%s target %d refusal = %v, want %v", provider.TargetKind, index, result.Err, check.want[index])
					}
				}
			}
		}
		notReversible, notFound := rollbackcontract.ErrTargetNotReversible, rollbackcontract.ErrTargetNotFound
		requireDescribed([]error{nil, notReversible, notFound}, []error{nil, notFound})
		// The table admits both values: a manual link with a confidence and a
		// tag updated before it was created.
		if _, err := tx.Exec(ctx, `UPDATE record_links SET confidence = 50 WHERE record_link_id = $1`, linkID); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `UPDATE record_tags SET updated_at = created_at - interval '1 second' WHERE record_tag_id = $1`, tagID); err != nil {
			t.Fatal(err)
		}
		requireDescribed([]error{notReversible, notReversible, notFound}, []error{notReversible, notFound})
		if _, err := tx.Exec(ctx, `UPDATE record_links SET confidence = NULL WHERE record_link_id = $1`, linkID); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `UPDATE record_tags SET updated_at = $2 WHERE record_tag_id = $1`, tagID, tagUpdatedAt); err != nil {
			t.Fatal(err)
		}
		requireDescribed([]error{nil, notReversible, notFound}, []error{nil, notFound})
	})

	t.Run("ensure looks a link up once", func(t *testing.T) {
		// Ensure locks the link the command names with the statement the
		// upsert locks it with, and sends no other statement when it finds
		// one. A link it finds is returned unchanged, with no entry, whatever
		// its provenance and confidence. Only a missing link is admitted and
		// inserted. A malformed command is refused before any read.
		note, other, observed := uuid.New(), uuid.New(), uuid.New()
		for _, recordID := range []uuid.UUID{note, other} {
			timelinetest.SeedTimelineRecord(t, harness.DB, incident.ID, actor.ID, recordID)
		}
		entitytest.SeedHostRecord(t, harness.DB, incident.ID, actor.ID, observed, "Links ensure host", "links-ensure-host", "", "")
		manual := links.UpsertLinkCommand{
			IncidentID: incident.ID, SrcRecordID: note, DstRecordID: other,
			LinkType: vocabulary.LinkTypeReferencesRecord, Provenance: vocabulary.LinkProvenanceManual,
			OwnerUserID: actor.ID, Now: now.Add(20 * time.Second),
		}
		recorded := func(run func(*links.Store, context.Context, pgx.Tx, links.UpsertLinkCommand) (links.RecordLinkCommandResult, error), command links.UpsertLinkCommand) (links.RecordLinkCommandResult, []string, error) {
			t.Helper()
			recorder := &linkStatementRecorder{Tx: tx}
			result, err := run(store, ctx, recorder, command)
			return result, recorder.statements, err
		}
		ensure, upsert := (*links.Store).EnsureAssociationTx, (*links.Store).UpsertLinkCommandTx

		created, createStatements, err := recorded(ensure, manual)
		mutation, changed := created.Mutation()
		if err != nil || !changed || mutation.OperationKind() != "create" || len(createStatements) != 2 ||
			!strings.HasSuffix(strings.TrimSpace(createStatements[0]), "FOR UPDATE") || !strings.HasPrefix(strings.TrimSpace(createStatements[1]), "INSERT INTO record_links") {
			t.Fatalf("ensure a missing link = (%#v, %v), statements %q; want one locked lookup and one insert", created, err, createStatements)
		}
		lookup := createStatements[:1]
		replay := manual
		replay.Now = manual.Now.Add(time.Second)
		for name, run := range map[string]func(*links.Store, context.Context, pgx.Tx, links.UpsertLinkCommand) (links.RecordLinkCommandResult, error){"ensure": ensure, "upsert": upsert} {
			kept, statements, err := recorded(run, replay)
			if _, changed := kept.Mutation(); err != nil || changed || kept.RecordLinkID != created.RecordLinkID || !slices.Equal(statements, lookup) {
				t.Fatalf("%s an existing link = (%#v, %v), statements %q; want it unchanged after the lookup %q", name, kept, err, statements, lookup)
			}
		}

		confidence := 100
		matched, err := store.UpsertLinkCommandTx(ctx, tx, links.UpsertLinkCommand{
			IncidentID: incident.ID, SrcRecordID: note, DstRecordID: observed,
			LinkType: vocabulary.LinkTypeObservedOnHost, Provenance: vocabulary.LinkProvenanceAutoMatch, Confidence: &confidence,
			OwnerUserID: actor.ID, Now: manual.Now,
		})
		if _, changed := matched.Mutation(); err != nil || !changed {
			t.Fatalf("auto-match an observation = (%#v, %v)", matched, err)
		}
		observation := manual
		observation.DstRecordID, observation.LinkType = observed, vocabulary.LinkTypeObservedOnHost
		kept, statements, err := recorded(ensure, observation)
		if _, changed := kept.Mutation(); err != nil || changed || kept.RecordLinkID != matched.RecordLinkID || !slices.Equal(statements, lookup) {
			t.Fatalf("ensure a manual observation over an auto-match = (%#v, %v), statements %q; want the auto-match unchanged", kept, err, statements)
		}
		var provenance string
		var stored *int
		if err := tx.QueryRow(ctx, `SELECT provenance, confidence FROM record_links WHERE record_link_id = $1`, matched.RecordLinkID).Scan(&provenance, &stored); err != nil ||
			provenance != "auto_match" || stored == nil || *stored != 100 {
			t.Fatalf("ensured observation = %s, %v, %v; want auto_match with confidence 100", provenance, stored, err)
		}

		malformed := manual
		malformed.OwnerUserID = uuid.Nil
		if refused, statements, err := recorded(ensure, malformed); err == nil || len(statements) != 0 {
			t.Fatalf("ensure without an owner = (%#v, %v), statements %q; want a refusal before any read", refused, err, statements)
		}
	})
}

func mutationMap(t testing.TB, value any) map[string]any {
	t.Helper()
	if value == nil {
		return nil
	}
	result, ok := value.(map[string]any)
	if !ok {
		t.Fatalf("mutation value type = %T, want map[string]any", value)
	}
	return result
}

func mutationTargetUUID(t testing.TB, mutation links.Mutation) uuid.UUID {
	t.Helper()
	result, err := uuid.Parse(mutation.TargetID())
	if err != nil {
		t.Fatalf("parse mutation target %q: %v", mutation.TargetID(), err)
	}
	return result
}
