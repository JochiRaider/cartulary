package entities_test

import (
	"maps"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	linktest "github.com/JochiRaider/cartulary/internal/modules/links/testsupport"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// exerciseMergeDeletedCounterparts merges an entity that a soft-deleted
// Timeline event still refers to, through a mention or a link. The merge moves
// the reference to the survivor, and its rollback moves it back, whether the
// event is restored before the rollback or after it.
func exerciseMergeDeletedCounterparts(t *testing.T) {
	h := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "merge-deleted-counterparts", TestRouteMode: appserver.TestRouteModeDisabled})
	login, actor := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, h.Server.HTTP.URL)
	incident := uuid.MustParse(appsupport.CreateIncident(t, h.Server, login, map[string]any{"client_txn_id": "merge-deleted-counterparts", "incident_key": "IR-MERGE-DELETED", "title": "Merge deleted counterparts"})["incident_id"].(string))
	for _, kind := range []string{"host", "identity"} {
		for _, test := range []deletedCounterpartLink{
			{name: "incoming link", restoreFirst: true},
			{name: "outgoing field link", outgoing: true, field: "fixture.links.field", restoreFirst: true},
			{name: "link the survivor has", survivorHasIt: true},
			{name: "link beside a live one", besideLive: true},
		} {
			t.Run(kind+" "+test.name, func(t *testing.T) { test.exercise(t, h, login, incident, actor, kind) })
		}
		t.Run(kind+" mention", func(t *testing.T) {
			event, survivor, loser, mention := uuid.New(), uuid.New(), uuid.New(), uuid.New()
			field := "timeline.host_refs"
			for _, id := range []uuid.UUID{survivor, loser} {
				if kind == "host" {
					entitytest.SeedHostRecord(t, h.DB, incident, actor, id, "Counterpart host", id.String(), "", "")
				} else {
					field = "timeline.identity_refs"
					entitytest.SeedIdentityRecord(t, h.DB, incident, actor, id, "Counterpart identity", id.String()+"@example.test", id.String()+"@example.test", id.String())
				}
			}
			timelinetest.SeedTimelineRecord(t, h.DB, incident, actor, event)
			entitytest.SeedResolvedMention(t, h.DB, actor, mention, event, loser, field, kind, "Captured target")
			setMentionHistoryCreationFixture(t, h.DB, mention)
			send := func(method string, record uuid.UUID, action string, body map[string]any) map[string]any {
				t.Helper()
				body["client_txn_id"] = uuid.NewString()
				return httptestx.RequireSuccessData(t, httptestx.DoJSON(t, http.DefaultClient, method, h.Server.HTTP.URL+"/api/v1/records/"+record.String()+action, body, httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value)), http.StatusOK)
			}
			requireTarget := func(want uuid.UUID, wantEventDeleted bool) {
				t.Helper()
				var deleted bool
				if err := h.DB.QueryRow(`SELECT deleted_at IS NOT NULL FROM records WHERE record_id=$1`, event).Scan(&deleted); err != nil {
					t.Fatal(err)
				}
				current := entitytest.LookupMention(t, h.DB, mention)
				if deleted != wantEventDeleted || current.ResolvedRecordID == nil || *current.ResolvedRecordID != want || current.RawText != "Captured target" {
					t.Fatalf("event deleted=%t mention=%#v, want deleted=%t resolved to %s", deleted, current, wantEventDeleted, want)
				}
			}
			send(http.MethodDelete, event, "", map[string]any{"base_row_version": 1})
			requireTarget(loser, true)
			merged := send(http.MethodPost, survivor, "/merge", map[string]any{"loser_record_id": loser.String(), "survivor_base_row_version": 1, "loser_base_row_version": 1})
			requireTarget(survivor, true)
			send(http.MethodPost, survivor, "/rollback", map[string]any{"base_row_version": 2, "target": map[string]any{"kind": "change_set", "change_set_id": merged["change_set_id"]}})
			requireTarget(loser, true)
			// The rollback of the mention advances its deleted source once.
			send(http.MethodPost, event, "/restore", map[string]any{"base_row_version": 3})
			requireTarget(loser, false)
		})
	}
}

// deletedCounterpartLink is a link between the losing entity and a Timeline
// event that is soft-deleted before the merge.
type deletedCounterpartLink struct {
	name          string
	outgoing      bool
	field         string
	survivorHasIt bool
	besideLive    bool
	// restoreFirst restores the event before the merge is rolled back.
	restoreFirst bool
}

// counterpartLink is a link that is not itself deleted. active reports whether
// the active-link view holds it, which needs both endpoints.
type counterpartLink struct {
	src, dst uuid.UUID
	field    string
	active   bool
}

func (test deletedCounterpartLink) exercise(t *testing.T, h *appsupport.ServerHarness, login authcookietest.AuthCookies, incident, actor uuid.UUID, kind string) {
	hidden, live, survivor, loser := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	linkType := "observed_on_host"
	for _, id := range []uuid.UUID{survivor, loser} {
		if kind == "host" {
			entitytest.SeedHostRecord(t, h.DB, incident, actor, id, "Linked host", id.String(), "", "")
		} else {
			linkType = "observed_as_identity"
			entitytest.SeedIdentityRecord(t, h.DB, incident, actor, id, "Linked identity", id.String()+"@example.test", id.String()+"@example.test", id.String())
		}
	}
	if test.outgoing {
		linkType = "references_record"
	}
	between := func(entity, event uuid.UUID, active bool) counterpartLink {
		if test.outgoing {
			return counterpartLink{src: entity, dst: event, field: test.field, active: active}
		}
		return counterpartLink{src: event, dst: entity, field: test.field, active: active}
	}
	seed := func(link counterpartLink) {
		id := uuid.New()
		linktest.SeedRecordLink(t, h.DB, incident, actor, id, link.src, link.dst, linkType, "manual", nil)
		if _, err := h.DB.Exec(`UPDATE record_links SET field_key=NULLIF($2,'') WHERE record_link_id=$1`, id, link.field); err != nil {
			t.Fatal(err)
		}
	}
	timelinetest.SeedTimelineRecord(t, h.DB, incident, actor, hidden)
	timelinetest.SeedTimelineRecord(t, h.DB, incident, actor, live)
	seed(between(loser, hidden, true))
	if test.survivorHasIt {
		seed(between(survivor, hidden, true))
	}
	if test.besideLive {
		seed(between(loser, live, true))
	}
	current := func() map[uuid.UUID]counterpartLink {
		t.Helper()
		rows, err := h.DB.Query(`
SELECT record_link_id, src_record_id, dst_record_id, COALESCE(field_key, ''),
       record_link_id IN (SELECT record_link_id FROM active_record_links_v1)
  FROM record_links
 WHERE deleted_at IS NULL AND (src_record_id IN ($1, $2) OR dst_record_id IN ($1, $2))`, survivor, loser)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		found := make(map[uuid.UUID]counterpartLink)
		for rows.Next() {
			var id uuid.UUID
			var link counterpartLink
			if err := rows.Scan(&id, &link.src, &link.dst, &link.field, &link.active); err != nil {
				t.Fatal(err)
			}
			found[id] = link
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return found
	}
	// send addresses the record at its current version.
	send := func(method string, record uuid.UUID, action, versionMember string, body map[string]any) map[string]any {
		t.Helper()
		var version int
		if err := h.DB.QueryRow(`SELECT row_version FROM records WHERE record_id=$1`, record).Scan(&version); err != nil {
			t.Fatal(err)
		}
		body[versionMember], body["client_txn_id"] = version, uuid.NewString()
		return httptestx.RequireSuccessData(t, httptestx.DoJSON(t, http.DefaultClient, method, h.Server.HTTP.URL+"/api/v1/records/"+record.String()+action, body, httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value)), http.StatusOK)
	}
	requireMerged := func(eventActive bool) {
		t.Helper()
		want := map[counterpartLink]int{between(survivor, hidden, eventActive): 1}
		if test.besideLive {
			want[between(survivor, live, true)] = 1
		}
		got := make(map[counterpartLink]int)
		for _, link := range current() {
			got[link]++
		}
		if !maps.Equal(got, want) {
			t.Fatalf("links after the merge = %+v, want %+v", got, want)
		}
	}

	original := current()
	send(http.MethodDelete, hidden, "", "base_row_version", map[string]any{})
	beforeMerge := current()
	merged := send(http.MethodPost, survivor, "/merge", "survivor_base_row_version", map[string]any{"loser_record_id": loser.String(), "loser_base_row_version": 1})
	requireMerged(false)
	rollback := func() {
		t.Helper()
		send(http.MethodPost, survivor, "/rollback", "base_row_version", map[string]any{"target": map[string]any{"kind": "change_set", "change_set_id": merged["change_set_id"]}})
	}
	if test.restoreFirst {
		send(http.MethodPost, hidden, "/restore", "base_row_version", map[string]any{})
		requireMerged(true)
		rollback()
	} else {
		rollback()
		if got := current(); !maps.Equal(got, beforeMerge) {
			t.Fatalf("links after the rollback = %+v, want %+v", got, beforeMerge)
		}
		send(http.MethodPost, hidden, "/restore", "base_row_version", map[string]any{})
	}
	if got := current(); !maps.Equal(got, original) {
		t.Fatalf("links after rollback and restore = %+v, want the original %+v", got, original)
	}
}
