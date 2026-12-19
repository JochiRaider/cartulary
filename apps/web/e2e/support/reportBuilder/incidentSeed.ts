import assert from "node:assert/strict";
import type { ViewRow } from "@cartulary/protocol-ts/http";
import {
  hostsViewSchemaId,
  identitiesViewSchemaId,
  timelineViewSchemaId,
} from "@cartulary/view-contracts";
import type { Page } from "@playwright/test";
import { csrfHeaders } from "../auth/browserSession";
import { collectionItems } from "../entities/mentions";
import { linkEvidenceToTimeline } from "../evidence/browser";
import { createUploadedEvidenceFixture } from "../evidence/fixtures";
import { createIncident } from "../incidents/fixtures";
import { apiBase } from "../runtime/configuration";
import { uniqueIncidentKey, uniqueTxn } from "../runtime/fixtureIdentity";
import { publicHttpOperation } from "../transport/publicHttpOperationClient";
import { atJsonOrigin } from "../transport/publicJsonClient";
import { createViewRow } from "../workbook/query";
import { type BuilderCorpus, type Dataset, dataset } from "./corpus";
import { type Assigned, bindDeck, digest, template } from "./deckBinding";
import { seedDeck } from "./decks";

export async function uploadImage(
  page: Page,
  corpus: BuilderCorpus,
  incidentId: string,
  dataset: Dataset,
  file: string,
) {
  const name = dataset + "/images/" + file;
  const member = corpus.files.find((m) => m.logical_path === name);
  assert(member?.role === "image", "Missing image " + name);
  const body = corpus.read(name);
  const row = await createUploadedEvidenceFixture(page, incidentId, {
    txnPrefix: "deck-image",
    collectorPartyText: "Report builder analyst",
    title: file,
    filename: file,
    contentType: member.media_type,
    body,
  });
  const handle = await publicHttpOperation({
    operationID: "issueEvidencePreviewHandle",
    body: {},
    headers: await csrfHeaders(page),
    pathParameters: { record_id: row.record_id },
    request: atJsonOrigin(page.request, apiBase),
  });
  assert(handle.ok, "Preview refused for " + file);
  const data = handle.payload.data;
  assert.equal(data.incident_id, incidentId);
  assert.equal(data.record_id, row.record_id);
  assert.equal(data.preview_kind, "image_inline");
  assert.equal(data.content_type, member.media_type);
  assert.equal(data.sha256, digest(body));
  return { incidentId, id: row.record_id, sha256: member.sha256 };
}

function required<T>(map: Map<string, T>, key: string): T {
  const entry = map.get(key);
  assert(entry, "Missing seed record " + key);
  return entry;
}
type Selection = { decks?: string[]; events?: string[]; all?: boolean };
export async function seedIncident(
  page: Page,
  corpus: BuilderCorpus,
  id: Dataset,
  selection: Selection,
) {
  const start = performance.now();
  const data = dataset(corpus, id);
  const templates = (selection.decks ?? []).map((name) => ({
    name,
    ...template(corpus, id, name),
  }));
  const events = new Set(selection.all ? data.events.keys() : selection.events);
  const links = new Map<string, Set<string>>();
  for (const { bindings } of templates) {
    for (const keys of Object.values(bindings.sources))
      for (const k of keys) events.add(k);
    for (const { file, events: attachments } of Object.values(
      bindings.images,
    )) {
      for (const k of attachments) {
        events.add(k);
        const files = links.get(k) ?? new Set<string>();
        files.add(file);
        links.set(k, files);
      }
    }
  }
  const entities = new Set<string>();
  for (const k of events) {
    const event = required(data.events, k);
    for (const end of [...event.hosts, ...event.accounts]) entities.add(end);
  }
  const incidentId = await createIncident(
    page,
    uniqueIncidentKey("RB"),
    id === "story" ? "Incident response story" : "Identity briefing",
  );
  const assigned: Assigned = {
    incidentId,
    events: new Map(),
    images: new Map(),
  };
  const ids = new Map<string, string>();
  for (const k of entities) {
    const { kind, display } = required(data.entities, k);
    const txn = uniqueTxn("rb-" + k);
    const row =
      kind === "host"
        ? await createViewRow(page, incidentId, hostsViewSchemaId, {
            client_txn_id: txn,
            "host.display_name": display,
          })
        : await createViewRow(page, incidentId, identitiesViewSchemaId, {
            client_txn_id: txn,
            "identity.display_name": display,
          });
    ids.set(k, row.record_id);
  }
  const refs = (keys: string[]) => ({
    kind: "collection_actions_v1" as const,
    actions: keys.map((k) => ({
      op: "add_resolved_ref" as const,
      raw_text: required(data.entities, k).display,
      resolved_record_id: required(ids, k),
    })),
  });
  const rows = new Map<string, ViewRow>();
  // Creation order must not determine map numbering.
  for (const k of [...events].reverse()) {
    const { utc, synopsis, hosts, accounts } = required(data.events, k);
    const row = await createViewRow(page, incidentId, timelineViewSchemaId, {
      client_txn_id: uniqueTxn("rb-event-" + k),
      "timeline.activity_synopsis_text": synopsis,
      ...(utc ? { "timeline.activity_utc_text": utc } : {}),
      ...(hosts.length ? { "timeline.host_refs": refs(hosts) } : {}),
      ...(accounts.length ? { "timeline.identity_refs": refs(accounts) } : {}),
    });
    assert.equal(row.cells["timeline.activity_synopsis_text"]?.value, synopsis);
    for (const [field, keys] of [
      ["timeline.host_refs", hosts],
      ["timeline.identity_refs", accounts],
    ] as const)
      assert.deepEqual(
        collectionItems(row, field).map((i) => i.resolved_record_id),
        keys.map((key) => required(ids, key)),
      );
    rows.set(k, row);
    ids.set(k, row.record_id);
    assigned.events.set(k, { incidentId, id: row.record_id, synopsis });
  }
  for (const [key, files] of links) {
    const row = required(rows, key);
    const attachments: string[] = [];
    for (const file of files) {
      if (!assigned.images.has(file))
        assigned.images.set(
          file,
          await uploadImage(page, corpus, incidentId, id, file),
        );
      attachments.push(required(assigned.images, file).id);
    }
    const [first, ...rest] = attachments;
    assert(first);
    const saved = await linkEvidenceToTimeline(
      page,
      row.record_id,
      row.row_version,
      [first, ...rest],
    );
    assert.deepEqual(
      collectionItems(saved, "timeline.attached_evidence_ids")
        .map((i) => i.linked_record_id)
        .sort(),
      attachments.sort(),
    );
    rows.set(key, saved);
  }
  const decks = new Map<string, string>();
  for (const { name, doc, bindings } of templates) {
    const document = bindDeck(doc, bindings, assigned);
    decks.set(
      name,
      await seedDeck(page, incidentId, { title: name, document }),
    );
  }
  return {
    incidentId,
    rows,
    images: assigned.images,
    record: (key: string) => required(ids, key),
    deck: (name: string) => required(decks, name),
    durationMs: Math.round(performance.now() - start),
  };
}
