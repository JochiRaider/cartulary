package links_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	linkfacts "github.com/JochiRaider/cartulary/internal/modules/links/facts"
	linktest "github.com/JochiRaider/cartulary/internal/modules/links/testsupport"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/portabilitysupport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// TestTagTextKeys_Integration proves which two tag labels of a record are one
// for the stored schema. A deleted tag holds no key, and restoring one takes the
// key again.
func TestTagTextKeys_Integration(t *testing.T) {
	f := newTagFixture(t, "tag-text-keys")
	add := func(label, key string) func(context.Context, pgx.Tx) error {
		return func(ctx context.Context, tx pgx.Tx) error {
			_, err := tx.Exec(ctx, `INSERT INTO record_tags(record_id,incident_id,created_by_user_id,tag_name,normalized_tag_name) VALUES ($1,$2,$3,$4,$5)`,
				f.event, f.incident, f.actor, label, key)
			return err
		}
	}
	first := f.tag(t, f.event, "Straße", "strasse", false)
	f.refused(t, "record_tags_label_key_v1_ck", add("Other", "Other"))
	f.refused(t, "record_tags_active_unique_idx", add("STRASSE", "strasse"))
	if _, err := f.db.Exec(t.Context(), `UPDATE record_tags SET deleted_at = now(), deleted_by_user_id = $2 WHERE record_tag_id = $1`, first, f.actor); err != nil {
		t.Fatal(err)
	}
	f.tag(t, f.event, "STRASSE", "strasse", false)
	f.refused(t, "record_tags_active_unique_idx", func(ctx context.Context, tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE record_tags SET deleted_at = NULL, deleted_by_user_id = NULL WHERE record_tag_id = $1`, first)
		return err
	})
	// The writer and the constraint agree on letters newer than the Unicode
	// version of PostgreSQL, on two letters that have one fold, and on a run of
	// marks that is too long to be stream-safe.
	for _, raw := range []string{"\U00016ea0A\u035b\u1acf\u0323", "ꭰ", "E" + strings.Repeat("\u0301", 40), "Cafe\u0301"} {
		label, key, ok := fieldnorm.NormalizeTagLabel(raw)
		if !ok {
			t.Fatalf("label fixture %q", raw)
		}
		f.tag(t, f.event, label, key, false)
	}
	f.refused(t, "record_tags_active_unique_idx", add("Ꭰ", fieldnorm.TextSortKey("Ꭰ")))
}

// TestTimelineTagLabels_Integration covers the relation that proves the tag
// labels of a restored database: it shows deleted tags and the tags of deleted
// records, and only those of Timeline events. An incident bundle keeps them all.
func TestTimelineTagLabels_Integration(t *testing.T) {
	f := newTagFixture(t, "timeline-tag-labels")
	f.tag(t, f.event, "Active", "active", false)
	f.tag(t, f.event, "Deleted", "deleted", true)
	f.tag(t, f.deletedEvent, "Of a deleted event", "of a deleted event", false)
	f.tag(t, f.host, "Of a host", "of a host", false)
	const want = "Active, Deleted, Of a deleted event"
	if labels := f.timelineLabels(t); labels != want {
		t.Fatalf("Timeline tag labels = %q, want %q", labels, want)
	}
	if !f.canonical(t) {
		t.Fatal("canonical tag labels were rejected")
	}
	f.replaceTagsFromBundle(t)
	if labels := f.timelineLabels(t); labels != want {
		t.Fatalf("Timeline tag labels after an import = %q, want %q", labels, want)
	}

	// The key constraint reads a label in NFC, so it admits a decomposed one.
	// The writer never stores it, and the check of a restore finds it.
	f.tag(t, f.deletedEvent, "Cafe\u0301", "café", true)
	if f.canonical(t) {
		t.Fatal("a decomposed label of a deleted tag was accepted")
	}
}

type tagFixture struct {
	db                                         dbport.DB
	actor, incident, event, deletedEvent, host uuid.UUID
}

func newTagFixture(t *testing.T, name string) tagFixture {
	t.Helper()
	db := storesupport.StartStore(t, name).DB
	actor := authstoretest.SeedActor(t, db, authstoretest.ActorAttributes{Email: name + "@example.test", DisplayName: "Tag actor"})
	incident := storesupport.CreateIncidentInStore(t, db, actor, "txn-"+name, "IR-TAG-KEYS", "Tag keys")
	f := tagFixture{db: db, actor: actor.ID, incident: incident.ID, event: uuid.New(), deletedEvent: uuid.New(), host: uuid.New()}
	timelinetest.SeedTimelineRecord(t, db, f.incident, f.actor, f.event)
	timelinetest.SeedTimelineRecord(t, db, f.incident, f.actor, f.deletedEvent)
	entitytest.SeedHostRecord(t, db, f.incident, f.actor, f.host, "Tagged host", "TAGGED-HOST", "", "")
	if _, err := db.Exec(t.Context(), `UPDATE records SET deleted_at = updated_at, deleted_by_user_id = $2 WHERE record_id = $1`, f.deletedEvent, f.actor); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f tagFixture) tag(t *testing.T, record uuid.UUID, label, key string, deleted bool) uuid.UUID {
	t.Helper()
	tag := linktest.Tag{IncidentID: f.incident, RecordID: record, Name: label, NormalizedName: key, CreatedBy: f.actor}
	if deleted {
		// Its deletion is the last change of a deleted tag.
		tag.CreatedAt = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		tag.DeletedAt, tag.DeletedBy = tag.CreatedAt.Add(time.Hour), f.actor
		tag.UpdatedAt = tag.DeletedAt
	}
	return linktest.InsertTag(t, f.db, tag)
}

func (f tagFixture) refused(t *testing.T, constraint string, write func(context.Context, pgx.Tx) error) {
	t.Helper()
	attempt, err := f.db.BeginTx(t.Context(), pgx.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	err = write(t.Context(), attempt)
	if rollbackErr := attempt.Rollback(t.Context()); rollbackErr != nil {
		t.Fatal(rollbackErr)
	}
	var refusal *pgconn.PgError
	if !errors.As(err, &refusal) || refusal.ConstraintName != constraint {
		t.Fatalf("got %v, want a refusal by %s", err, constraint)
	}
}

func (f tagFixture) timelineLabels(t *testing.T) string {
	t.Helper()
	return stringScalarPG(t, f.db, `SELECT string_agg(tag_name, ', ' ORDER BY tag_name) FROM links_timeline_tag_labels_v1`)
}

func (f tagFixture) canonical(t *testing.T) bool {
	t.Helper()
	tx, err := f.db.BeginTx(t.Context(), pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(t.Context()) }()
	valid, err := linkfacts.TimelineTagLabelsAreCanonicalTx(t.Context(), tx)
	if err != nil {
		t.Fatal(err)
	}
	return valid
}

// replaceTagsFromBundle exports the incident's tags, deletes them and imports
// them again.
func (f tagFixture) replaceTagsFromBundle(t *testing.T) {
	t.Helper()
	ctx := t.Context()
	port, err := links.NewIncidentBundleSourcePort()
	if err != nil {
		t.Fatal(err)
	}
	roster := portabilitysupport.ActorRoster{}
	files, err := portabilitysupport.Export(port, ctx, sourceport.ExportContext{
		Query: f.db, IncidentID: f.incident, PortableAttributions: incidentbundles.PortableSourceAttributions(), Actors: roster,
	})
	if err != nil {
		t.Fatal(err)
	}
	bundle := portabilitysupport.MapBundle{}
	for _, file := range files {
		bundle[file.Path] = file.Payload
	}
	actors, err := roster.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	input := sourceport.ImportContext{
		IncidentID: f.incident, ActorUserID: f.actor, BundleVersion: 8, OperationID: "timeline-tag-labels",
		Actors: actors, Preparation: portabilitysupport.NewPreparationStore(),
	}
	prepared, err := port.PrepareImport(ctx, bundle, input)
	if err != nil {
		t.Fatal(err)
	}
	linktest.EraseIncidentAssociations(t, f.db, f.incident)
	tx, err := f.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := port.ApplyImportTx(ctx, tx, prepared, input); err != nil {
		t.Fatal(err)
	}
	if err := port.ValidateImportTx(ctx, tx, prepared, input); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
}
